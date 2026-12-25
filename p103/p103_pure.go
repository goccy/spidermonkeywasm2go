//go:build !arm64 && !amd64

package p103

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p102"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, j, F, G, k, H, ag, I, l, J, ah, p, K, ai, aj, h int32
	var s, L, N, n, t, q, ak, u, al, am, an, ao, r, ap, aq, O int32
	var P, Q, ar, c, f, as, v, at, au, g, av, w, aw, ax, R, i int32
	var ay, az, aA, S, aB, aC, o, aD, aE, aF, x, aG, d, y, T, z int32
	var U, V, A, B, aH, W, X, aI, Y, e, aJ, Z, C, aa, ab, D int32
	var E, aK, ac, aL, aM int32
	var ad, ae, aN, aO, aP int64
	_, _ = aq, aF
	af = m.G0
	j = af - 32
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if F == 0 {
		goto d
	}
	H = F
e:
	ag = m.G0
	I = 16
	l = ag - I
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l1
	J = l + 8
	ah = m.G0
	p = ah - I
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	K = l + 4
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = m.G0
	h = aj - 32
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(p+12)))
	m.StepsLeft = b - 1
	Fn170(m, h+24, s, ai)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(h)+28))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto f
	}
	n = h + 12
	m.StepsLeft = b - 1
	t = Fn10869(m, 48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	q = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	u = Fn44(m, t+16, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = ad
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = ad
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(h)+24))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn171(m, s, am, L, an)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	if r != 0 {
		goto g
	}
h:
	O = ao
	P = 1
i:
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(J))) = O
	m.G0 = h + 32
	Q = 16
	m.G0 = p + Q
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + Q
	c = ar + 28
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	R = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = R
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	i = j + 8
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if ay < R {
		goto n
	}
o:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	aN = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	aO = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aO
	aB = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if aB < 0 {
		goto p
	}
q:
	if c != l2 {
		goto r
	}
s:
	m.G0 = j + 32
	m.StepsLeft = b
	return
d:
	G = 12
	m.StepsLeft = b - 1
	k = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if k|0 != 0 {
		*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
		*(*int32)(unsafe.Add(a, uint32(k))) = k + 4
		H = k
		goto e
	}
	m.StepsLeft = b - 1
	Fn10870(m, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = N
	P = 0
	goto i
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+16)+4)))
	if ap == 1 {
		goto t
	}
	if r == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
u:
	goto h
t:
	m.StepsLeft = b - 1
	aq = Fn128(m, r+16)
	a = m.M
	b = m.StepsLeft
	goto v
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == f {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(at))) = v
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = f
b:
	goto k
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == g {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(aw))) = w
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
c:
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto o
p:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if aD < 0 {
		goto w
	}
	if o < 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
a:
	goto s
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = base.B2i32(o < 0)
	if o < 0 {
		goto y
	}
	x = l2
z:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if o < 0 {
		goto A
	}
	d = o
B:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = y & 2147483647
	if uint32(T) <= uint32(d) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto D
	}
E:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(X+d))) = uint8(aI)
	goto a
y:
	x = aE
	goto z
F:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d = aG
	goto B
C:
	if 2147483639 <= uint32(d) {
		goto F
	}
	if 0 <= y {
		goto G
	}
	z = T - 1
H:
	U = z << 1
	if uint32(U) < uint32(d) {
		goto I
	}
	V = U
J:
	if 1073741811 < uint32(z) {
		goto K
	}
	A = V&2147483640 + 8
L:
	m.StepsLeft = b - 1
	B = Fn909(m, A)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto M
	}
N:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(W)
	if y < W {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A | -2147483648
	goto a
G:
	z = 10
	goto H
I:
	V = d
	goto J
K:
	A = 2147483640
	goto L
M:
	base.MemoryCopy(m, B, x, d)
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto P
D:
	base.MemoryCopy(m, X, x, d)
	goto E
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 11 <= uint32(e) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(e)
	if e != 0 {
		goto R
	}
S:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(aL)
	goto a
T:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if 2147483639 <= uint32(e) {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if 0 <= Z {
		goto U
	}
	C = aJ&2147483647 - 1
V:
	aa = C << 1
	if uint32(aa) < uint32(e) {
		goto W
	}
	ab = aa
X:
	if 1073741811 < uint32(C) {
		goto Y
	}
	D = ab&2147483640 + 8
Z:
	m.StepsLeft = b - 1
	E = Fn909(m, D)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto aa
	}
ab:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(ac)
	if Z < ac {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D | -2147483648
	goto a
U:
	C = 10
	goto V
W:
	ab = e
	goto X
Y:
	D = 2147483640
	goto Z
aa:
	base.MemoryCopy(m, E, Y, e)
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto ad
R:
	base.MemoryCopy(m, c, Y, e)
	goto S
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, c, V, bH, W, X, an, j, bI, D, Y, bJ, E, u, bK, F int32
	var bL, v, bM, Z, G, ao, w, bN, x, bO, ap, H, aq, ar, k, aa int32
	var bP, bQ, bR, y, as, at, bS, bT, bU, au, av, aw, ax, ay, az, aA int32
	var bV, aB, ab, ac, aC, bW, I, bX, J, bY, aD, bZ, aE, aF, e, b0 int32
	var b1, l, b2, b3, n, z, b4, aG, aH, aI, b5, aJ, aK, aL, b6, aM int32
	var aN, aO, aP, b7, b8, aQ, f, aR, aS, aT, ad, b9, aU, aV, K, ca int32
	var cb, cc, aW, cd, g, ce, o, cf, cg, p, A, ch, aX, aY, aZ, ci int32
	var a0, a1, a2, cj, a3, a4, a5, a6, ck, cl, a7, h, a8, a9, ba, ae int32
	var cm, i, bb, L, cn, co, N, cp, bc, cq, bd, cr, cs, ct, cu, d int32
	var af, cv, B, cw, O, cx, q, r, cy, ag, ah, cz, cA, cB, P, cC int32
	var be, cD, bf, ai, cE, Q, cF, R, S, cG, T, cH, bg, cI, bh, cJ int32
	var U, cK, bi, cL, bj, aj, cM, bk, bl, cN, cO, bm, bn, cP, cQ, bo int32
	var bp, cR, cS, bq, cT, cU, br, bs, cV, cW, cX, cY, bt, bu, bv int32
	var bw, s, bx, by, ak, bz, bA, cZ, C, t, bB, bC, al, bD, bE, c0 int64
	var am, c1, bF float64
	_, _, _, _, _, _, _ = bJ, bL, bY, cp, cw, cH, cK
	bG = m.G0
	c = bG - 96
	m.G0 = c
	if l1 != 0 {
		goto h
	}
	V = 8637704
i:
	bw = *(*int64)(unsafe.Add(a, uint32(V)))
	if bw&-4294967296 == -489626271744 {
		goto j
	}
	m.StepsLeft = b - 1
	bH = Fn5996(m, l0, V)
	a = m.M
	b = m.StepsLeft
	W = bH
k:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = W
	X = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = X
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = an
	if W == 0 {
		goto l
	}
	j = c + 72
	bI = m.G0
	D = bI - 16
	m.G0 = D
	m.StepsLeft = b - 1
	Y = Fn1103(m, l0, c+92)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	if Y == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bJ = Fn40(m, j, Y)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	Fn159(m, D+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + 16
	E = 0
	u = 8582264
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	bL = base.B2i32(F < E)
	if F < E {
		goto o
	}
	v = j
p:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F < E {
		goto q
	}
	Z = F
r:
	m.StepsLeft = b - 1
	G = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	if uint32(G) < uint32(Z) {
		goto s
	}
	ao = Z
t:
	w = v + ao
	bN = m.G0
	x = bN - 16
	m.G0 = x
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(bO)
	ap = x + 4
	H = u + G
	if u == H {
		goto a
	}
	aq = H - u
	if w-v < aq {
		goto a
	}
	ar = 1
	k = w
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq+v-ar == k {
		goto a
	}
	aa = k - 1
	bP = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(H-ar))))
	m.StepsLeft = b - 1
	bR = Fn174(m, bP, bQ)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		k = aa
		goto c
	}
	y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = y + H
	if u != as-1 {
		goto v
	}
	au = k + y - 1
	av = k
w:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ap))) = au
	aw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.G0 = x + 16
	ax = aw - v
	if aw == w {
		goto x
	}
	ay = ax
y:
	if G != 0 {
		goto z
	}
	az = ax
A:
	if az != 0 {
		goto B
	}
	ac = c + 60
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+11)) = uint8(aC)
	base.MemoryCopy(m, ac, int32(8637756), aC)
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(c+61))) = uint8(bW)
	I = c + 72
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	bY = base.B2i32(J < 0)
	if J < 0 {
		goto C
	}
	aD = I
D:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J < 0 {
		goto E
	}
	aE = J
F:
	m.StepsLeft = b - 1
	Fn614(m, ac, aD, aE)
	a = m.M
	b = m.StepsLeft
	aF = 32
	e = c + aF
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1208))
	s = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	b1 = m.G0
	l = b1 - aF
	m.G0 = l
	if uint64(s) <= 4294967295 {
		goto G
	}
	if 10000000000 <= uint64(s) {
		goto H
	}
	ak = s
	n = l
I:
	bz = 100000000
	bA = base.I64_div_u_s(ak, bz)
	z = 1
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bA)<<(uint(z)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(b4)
	aG = base.I32_wrap_i64(ak - bA*bz)
	aH = 1000000
	aI = base.I32_div_u_s(aG, aH)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<(uint(z)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(b5)
	aJ = aG - aI*aH
	aK = 10000
	aL = base.I32_div_u_s(aJ, aK)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<(uint(z)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(b6)
	aM = aJ - aL*aK
	aN = 65535
	aO = 100
	aP = base.I32_div_u_s(aM&aN, aO)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<(uint(z)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(b7)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32((aM-aP*aO)&aN<<(uint(z)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(b8)
	aQ = n + 10
J:
	f = aQ - l
	if uint32(f) < 2147483639 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = l2 + 16
	goto i
j:
	W = base.I32_wrap_i64(bw)
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	m.G0 = c + 96
	m.StepsLeft = b
	return bt
l:
	bt = 0
	bu = an
	bv = X
	goto d
m:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto n
e:
	bs = c + 72
	cV = int32(*(*int8)(unsafe.Add(a, uint32(bs)+11)))
	if cV < 0 {
		goto L
	}
M:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bt = br
	bu = cY
	bv = cX
	goto d
o:
	v = bK
	goto p
q:
	Z = bM
	goto r
s:
	ao = G
	goto t
a:
	au = w
	av = w
	goto w
v:
	at = 2
	bS = int32(*(*int8)(unsafe.Add(a, uint32(k+y-at))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(as-at))))
	m.StepsLeft = b - 1
	bU = Fn174(m, bS, bT)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		y = y - 1
		goto u
	}
	k = aa
	goto c
x:
	ay = -1
	goto y
z:
	az = ay
	goto A
B:
	aA = 0
	bV = m.G0
	aB = 16
	ab = bV - aB
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aA
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8481896, 1, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aB
	br = E
	goto e
C:
	aD = bX
	goto D
E:
	aE = bZ
	goto F
N:
	aU = c + 48
	aV = 0
	m.StepsLeft = b - 1
	K = Fn616(m, e, aV, 8539854)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ca
	cZ = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = cZ
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aV
	cb = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if cb < 0 {
		goto O
	}
P:
	if uint32(l1) < 2 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if C&-4294967296 == -523986010112 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if uint64(C) <= 18446743536838639615 {
		goto Q
	}
	aW = 24
	m.StepsLeft = b - 1
	cd = Fn1672(m, l0, l2+aW, c+aW)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		goto R
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bF = c1
S:
	g = c + 12
	t = base.I64_trunc_sat_f64_u(bF)
	ce = m.G0
	o = ce - 32
	m.G0 = o
	if uint64(t) <= 4294967295 {
		goto T
	}
	if 10000000000 <= uint64(t) {
		goto U
	}
	al = t
	p = o
V:
	bD = 100000000
	bE = base.I64_div_u_s(al, bD)
	A = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bE)<<(uint(A)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ch)
	aX = base.I32_wrap_i64(al - bE*bD)
	aY = 1000000
	aZ = base.I32_div_u_s(aX, aY)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<(uint(A)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ci)
	a0 = aX - aZ*aY
	a1 = 10000
	a2 = base.I32_div_u_s(a0, a1)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<(uint(A)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(cj)
	a3 = a0 - a2*a1
	a4 = 65535
	a5 = 100
	a6 = base.I32_div_u_s(a3&a4, a5)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<(uint(A)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32((a3-a6*a5)&a4<<(uint(A)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(cl)
	a7 = p + 10
W:
	h = a7 - o
	if uint32(h) < 2147483639 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	b2 = Fn622(m, l, base.I32_wrap_i64(s))
	a = m.M
	b = m.StepsLeft
	aQ = b2
	goto J
H:
	bx = 10000000000
	by = base.I64_div_u_s(s, bx)
	m.StepsLeft = b - 1
	b3 = Fn622(m, l, base.I32_wrap_i64(by))
	a = m.M
	b = m.StepsLeft
	ak = s - by*bx
	n = b3
	goto I
K:
	if uint32(f) <= 10 {
		goto Y
	}
	aR = 2147483640
	aS = f & aR
	m.StepsLeft = b - 1
	aT = Fn909(m, aS+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS - aR
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	ad = aT
Z:
	if f != 0 {
		goto aa
	}
ab:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+f))) = uint8(b9)
	m.G0 = l + 32
	goto N
Y:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(f)
	ad = e
	goto Z
aa:
	base.MemoryCopy(m, ad, l, f)
	goto ab
O:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	goto P
f:
	bp = c + 48
	cR = int32(*(*int8)(unsafe.Add(a, uint32(bp)+11)))
	if cR < 0 {
		goto ac
	}
ad:
	bq = c + 60
	cT = int32(*(*int8)(unsafe.Add(a, uint32(bq)+11)))
	if cT < 0 {
		goto ae
	}
af:
	br = bo
	goto e
R:
	bo = 0
	goto f
b:
	d = c + 48
	af = 8539784
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	cw = base.B2i32(B < 0)
	if B < 0 {
		goto ag
	}
	O = 10
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B < 0 {
		goto ai
	}
	q = B
aj:
	m.StepsLeft = b - 1
	r = Fn1018(m, af)
	a = m.M
	b = m.StepsLeft
	if uint32(O-q) < uint32(r) {
		goto ak
	}
	if r != 0 {
		goto al
	}
g:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	cC = Fn138(m, c+60, d, c+24, c+32)
	a = m.M
	b = m.StepsLeft
	if cC == P {
		goto am
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	Q = c + 12
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+11)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cE)
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(R)
	S = c + 32
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	T = int32(*(*int8)(unsafe.Add(a, uint32(S)+11)))
	cH = base.B2i32(T < R)
	if T < R {
		goto an
	}
	bg = S
ao:
	cI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T < R {
		goto ap
	}
	bh = T
aq:
	m.StepsLeft = b - 1
	Fn614(m, Q, bg, bh)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	cK = base.B2i32(U < 0)
	if U < 0 {
		goto ar
	}
	bi = Q
as:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U < 0 {
		goto at
	}
	bj = U
au:
	m.StepsLeft = b - 1
	aj = Fn5980(m, l0, bi, bj, 0)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		goto av
	}
aw:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	bl = c + 12
	cN = int32(*(*int8)(unsafe.Add(a, uint32(bl)+11)))
	if cN < bk {
		goto ax
	}
ay:
	bm = base.B2i32(aj != bk)
az:
	bn = c + 32
	cP = int32(*(*int8)(unsafe.Add(a, uint32(bn)+11)))
	if cP < 0 {
		goto aA
	}
aB:
	bo = bm
	goto f
Q:
	if uint64(C) < 18446743528248705024 {
		goto aC
	}
	am = base.F64_convert_i32_s(base.I32_wrap_i64(C))
aD:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = am
	bF = am
	goto S
aC:
	am = base.F64_reinterpret_i64(C)
	goto aD
aE:
	i = c + 32
	bb = 0
	m.StepsLeft = b - 1
	L = Fn616(m, g, bb, 8582551)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cn
	c0 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i))) = c0
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bb
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	N = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	cp = base.B2i32(N < 0)
	if N < 0 {
		goto aF
	}
	bc = i
aG:
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if N < 0 {
		goto aH
	}
	bd = N
aI:
	m.StepsLeft = b - 1
	Fn614(m, c+48, bc, bd)
	a = m.M
	b = m.StepsLeft
	cr = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if cr < 0 {
		goto aJ
	}
aK:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if ct < 0 {
		goto aL
	}
aM:
	goto b
T:
	m.StepsLeft = b - 1
	cf = Fn622(m, o, base.I32_wrap_i64(t))
	a = m.M
	b = m.StepsLeft
	a7 = cf
	goto W
U:
	bB = 10000000000
	bC = base.I64_div_u_s(t, bB)
	m.StepsLeft = b - 1
	cg = Fn622(m, o, base.I32_wrap_i64(bC))
	a = m.M
	b = m.StepsLeft
	al = t - bC*bB
	p = cg
	goto V
X:
	if uint32(h) <= 10 {
		goto aN
	}
	a8 = 2147483640
	a9 = h & a8
	m.StepsLeft = b - 1
	ba = Fn909(m, a9+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a9 - a8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	ae = ba
aO:
	if h != 0 {
		goto aP
	}
aQ:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+h))) = uint8(cm)
	m.G0 = o + 32
	goto aE
aN:
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(h)
	ae = g
	goto aO
aP:
	base.MemoryCopy(m, ae, o, h)
	goto aQ
aF:
	bc = co
	goto aG
aH:
	bd = cq
	goto aI
aJ:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto aM
ag:
	O = cv&2147483647 - 1
	goto ah
ai:
	q = cx
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn613(m, d, O, r+q-O, q, q, r, af)
	a = m.M
	b = m.StepsLeft
	goto g
al:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if B < 0 {
		goto aR
	}
	ag = d
aS:
	if r != 0 {
		goto aT
	}
aU:
	ah = r + q
	cz = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if cz < 0 {
		goto aV
	}
	cA = ah & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(cA)
aW:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+ag))) = uint8(cB)
	goto g
aR:
	ag = cy
	goto aS
aT:
	base.MemoryCopy(m, ag+q, af, r)
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	goto aW
am:
	be = 0
	cD = m.G0
	bf = 16
	ai = cD - bf
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = be
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8531246, 1, be)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + bf
	bm = P
	goto az
an:
	bg = cG
	goto ao
ap:
	bh = cI
	goto aq
ar:
	bi = cJ
	goto as
at:
	bj = cL
	goto au
av:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aj) | -489626271744
	goto aw
ax:
	cO = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto ay
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto aB
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	goto af
L:
	cW = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	Fn1062(m, cW)
	a = m.M
	b = m.StepsLeft
	goto M
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	b := m.M
	var u, n, c, h, i, j, v, B, C, o, D, p, w, x, E, k int32
	var y, q, z, F, r, G, s, H, t, f, l, I, A, g int32
	var e, a int64
	if l2 == 0 {
		goto d
	}
	u = l2 - 7
	if uint32(u) <= uint32(l2) {
		goto h
	}
	n = 0
i:
	c = 0
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	i = base.I32_extend8_s(h)
	if 0 <= i {
		goto k
	}
	e = 1103806595072
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[1]))))
	switch D - 2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		a = e
	}
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = a | base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 1
	m.StepsLeft = d
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = d
	return
h:
	n = u
	goto i
b:
	if uint32(g) < uint32(l2) {
		c = g
		goto j
	}
	goto d
e:
	if uint32(l2) <= uint32(f) {
		g = f
		goto b
	}
	l = f
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(l1+l))))
	if I < 0 {
		g = l
		goto b
	}
	A = l + 1
	if l2 != A {
		l = A
		goto o
	}
	goto d
p:
	g = c + 1
	goto b
k:
	if ((l1+3)&-4-l1-c)&3 != 0 {
		goto p
	}
	if uint32(n) <= uint32(c) {
		f = c
		goto e
	}
	j = c
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = l1 + j
	B = *(*int32)(unsafe.Add(b, uint32(v+4)))
	C = *(*int32)(unsafe.Add(b, uint32(v)))
	if (B|C)&-2139062144 != 0 {
		f = j
		goto e
	}
	o = j + 8
	if uint32(o) < uint32(n) {
		j = o
		goto q
	}
	f = o
	goto e
f:
	g = t + 1
	goto b
c:
	s = c + 2
	if uint32(l2) <= uint32(s) {
		a = 0
		goto a
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(l1+s))))
	if H <= -65 {
		t = s
		goto f
	}
	a = 2203318222848
	goto a
r:
	q = int32(*(*int8)(unsafe.Add(b, uint32(l1+x))))
	switch h - 240 {
	case 0:
		goto s
	default:
	case 4:
		goto t
	}
	if 2 < uint32((i+15)&255) {
		a = e
		goto a
	}
	if q < -64 {
		goto g
	}
	a = e
	goto a
u:
	k = int32(*(*int8)(unsafe.Add(b, uint32(l1+w))))
	y = h - 224
	if y != 0 {
		goto v
	}
	if k&-32 == -96 {
		goto c
	}
	a = e
	goto a
w:
	E = int32(*(*int8)(unsafe.Add(b, uint32(l1+p))))
	if -65 < E {
		a = e
		goto a
	}
	t = p
	goto f
n:
	x = c + 1
	if uint32(x) < uint32(l2) {
		goto r
	}
	a = 0
	goto a
m:
	w = c + 1
	if uint32(w) < uint32(l2) {
		goto u
	}
	a = 0
	goto a
l:
	p = c + 1
	if uint32(p) < uint32(l2) {
		goto w
	}
	a = 0
	goto a
x:
	if 12 <= uint32((i+31)&255) {
		goto y
	}
	if k < -64 {
		goto c
	}
	a = e
	goto a
z:
	if -97 < k {
		a = e
		goto a
	}
	goto c
v:
	if y == 13 {
		goto z
	}
	goto x
y:
	if i&-2 != -18 {
		a = e
		goto a
	}
	if k < -64 {
		goto c
	}
	a = e
	goto a
g:
	z = c + 2
	if uint32(l2) <= uint32(z) {
		goto A
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(l1+z))))
	if -65 < F {
		goto B
	}
	r = c + 3
	if uint32(l2) <= uint32(r) {
		a = 0
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(l1+r))))
	if G < -64 {
		t = r
		goto f
	}
	a = 3302829850624
	goto a
t:
	if -113 < q {
		a = e
		goto a
	}
	goto g
s:
	if uint32((q+112)&255) < 48 {
		goto g
	}
	a = e
	goto a
A:
	a = 0
	goto a
B:
	a = 2203318222848
	goto a
}
func Fn514(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	a := m.M
	var F, ae, af, ag, ah, ai, aj, G, H, I, u, v, h, d, w, J int32
	var ak, K, al, c, e, L, N, x, i, O, P, y, Q, R, z, S int32
	var T, U, V, j, b, k, l, A, W, X, Y, Z, n, o, p, q int32
	var r, s, t, f, B, aa, am, ab, C, an, ac, ao, ad, ap, D, E int32
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+42)))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+40)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	H = base.B2i32(F == ae)
	I = af
	u = aj
	v = F
	h = ah
	d = ag
	w = ai
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if I&1 != 0 {
		goto e
	}
f:
	if w == 2 {
		goto c
	}
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+40)) = uint16(ak)
	if w&1 != 0 {
		goto g
	}
	if d == G {
		goto c
	}
	K = d + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = K
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	c = K
	e = al
h:
	if e&63488 == 55296 {
		goto i
	}
	P = 0
	y = e & 65535
	if uint32(y) < 128 {
		goto j
	}
	Q = y
	R = P
k:
	T = Q
	U = c
	V = R
l:
	j = h
	b = T
	k = U
	l = V
m:
	A = b&63 | -128
	W = int32(uint32(b) >> 6)
	if uint32(b) <= 2047 {
		goto n
	}
	Y = int32(uint32(b) >> 12)
	Z = W&63 | -128
	if uint32(b) <= 65535 {
		goto o
	}
	n = Z
	o = Y&63 | -128
	p = int32(uint32(b)>>18) | 240
	q = A << 24
	r = j
	s = k
	t = l
	f = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1
	B = 255
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p&B | (n&B<<16 | q | o&B<<8)
	aa = 0
	H = aa
	I = 1
	u = f
	v = aa
	h = r
	d = s
	w = t
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
	m.StepsLeft = g
	return
p:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v + ad
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v+(l1+12)))))
	D = ap
	E = ad
	goto b
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if am == 1 {
		goto r
	}
s:
	D = l1
	E = 0
	goto b
e:
	if u != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto f
t:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = u - J
	if H&J == 0 {
		goto p
	}
	goto u
c:
	goto q
v:
	S = 1023
	T = i&S | e&S<<10 + 65536
	U = x
	V = N
	goto l
j:
	z = 0
	n = z
	o = z
	p = y
	q = z
	r = h
	s = c
	t = P
	f = 1
	goto a
g:
	c = d
	e = h
	goto h
i:
	L = 65533
	N = 0
	if base.B2i32(c == G)|base.B2i32(56319 < uint32(e&65535)) != 0 {
		Q = L
		R = N
		goto k
	}
	x = c + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = x
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 64511 < uint32((i - -8192)&65535) {
		goto v
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+42)) = uint16(i)
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+40)) = uint16(O)
	j = i
	b = L
	k = x
	l = O
	goto m
n:
	X = 0
	n = X
	o = A
	p = W | 192
	q = X
	r = j
	s = k
	t = l
	f = 2
	goto a
o:
	n = A
	o = Z
	p = Y | 224
	q = 0
	r = j
	s = k
	t = l
	f = 3
	goto a
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ab == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ab - 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if C != an {
		ac = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = C + ac
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C)+32)))
		D = ao
		E = ac
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto s
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var L, N, O, P, be, bf, bg, Q, p, bh, bi, bj, R, bk, bl, q int32
	var bm, S, T, U, V, bn, bo, r, bp, W, X, Y, Z, bq, br, s int32
	var bs, aa, ab, ac, t, bt, ad, ae, af, ag, bu, bv, g, bw, ah, ai int32
	var aj, bx, ak, al, am, an, by, bz, u, bA, ao, ap, aq, h, bB, ar int32
	var as, at, bC, au, av, aw, ax, bD, bE, d, bF, ay, az, aA, bG, aB int32
	var aC, aD, bH, aE, aF, aG, aH, bI, bJ, c, aI, aJ, aK, v, aL, i int32
	var aM, w, bK, aN, aO, aP, x, y, z, bL, aQ, aR, aS, aT, A, aU int32
	var j, B, bM, aV, aW, aX, C, D, bN, aY, aZ, a0, a1, E, a2, k int32
	var F, bO, a3, a4, a5, G, H, bP, a6, a7, a8, l, a9, e, f, ba int32
	var bb, I, n, bc, J, o, bd, bQ, K int32
	L = base.I32_rotl(l4-2, int32(31))
	if L != 4 {
		goto e
	}
	N = l2 - l1
	if N <= 9 {
		goto f
	}
g:
	if uint32(l3) <= 999999 {
		goto h
	}
	if uint32(l3) <= 99999999 {
		goto i
	}
	u = base.I32_div_u_s(l3, int32(100000000))
	if uint32(l3) <= 999999999 {
		goto j
	}
	d = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(d)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bF)
	ay = l3 - u*100000000
	az = 1000000
	aA = base.I32_div_u_s(ay, az)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(d)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bG)
	aB = ay - aA*az
	aC = 10000
	aD = base.I32_div_u_s(aB, aC)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(d)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(bH)
	aE = aB - aD*aC
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(d)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(bI)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(d)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(bJ)
	c = l1 + 10
a:
	aI = c
	aJ = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	m.StepsLeft = b
	return
l:
	if uint32(l3) < uint32(l4) {
		I = 1
		goto c
	}
	l = l4 * l4
	a9 = l * l
	e = l3
	f = 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(l) {
		goto n
	}
	if uint32(e) < uint32(l*l4) {
		goto o
	}
	if uint32(e) < uint32(a9) {
		I = f
		goto c
	}
	ba = f + 4
	bb = base.I32_div_u_s(e, a9)
	if uint32(l4) <= uint32(bb) {
		e = bb
		f = ba
		goto m
	}
	I = ba - 3
c:
	n = I
d:
	if l2-l1 < n {
		goto p
	}
	bc = l1 + n
	J = bc - 1
	o = l3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = base.I32_div_u_s(o, l4)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o-bd*l4)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bQ)
	if uint32(l4) <= uint32(o) {
		J = J - 1
		o = bd
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	m.StepsLeft = b
	return
r:
	a1 = int32(uint32(35-base.I32_clz(l3|1)) >> 2)
	if l2-l1 < a1 {
		goto s
	}
	E = a1 + l1
	if uint32(l3) < 257 {
		goto t
	}
	a2 = E
	k = l3
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = a2 - 2
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1&510)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bO)
	a3 = int32(uint32(k) >> 8)
	if 65791 < uint32(k) {
		a2 = F
		k = a3
		goto u
	}
	a4 = F
	a5 = a3
v:
	G = a4 - 1
	H = a5
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bP)
	a6 = int32(uint32(H) >> 4)
	if a6 != 0 {
		G = G - 1
		H = a6
		goto w
	}
	a7 = E
	a8 = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	K = a7
	goto b
y:
	aT = base.I32_div_u_s(34-base.I32_clz(l3|1), int32(3))
	if l2-l1 < aT {
		goto z
	}
	A = aT + l1
	if uint32(l3) < 65 {
		goto A
	}
	aU = A
	j = l3
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aU - 2
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1&126)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(bM)
	aV = int32(uint32(j) >> 6)
	if 4159 < uint32(j) {
		aU = B
		j = aV
		goto B
	}
	aW = B
	aX = aV
C:
	C = aW - 1
	D = aX
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D&7)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bN)
	aY = int32(uint32(D) >> 3)
	if aY != 0 {
		C = C - 1
		D = aY
		goto D
	}
	aZ = A
	a0 = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0
	K = aZ
	goto b
F:
	aK = 32 - base.I32_clz(l3|1)
	if l2-l1 < aK {
		goto G
	}
	v = aK + l1
	if uint32(l3) < 17 {
		goto H
	}
	aL = v
	i = l3
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	w = aL - aM
	bK = *(*int32)(unsafe.Add(a, uint32(i<<2&60)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	aN = int32(uint32(i) >> (uint(aM) % 32))
	if 271 < uint32(i) {
		aL = w
		i = aN
		goto I
	}
	aO = w
	aP = aN
J:
	x = aO - 1
	y = aP
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&z)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bL)
	aQ = int32(uint32(y) >> (uint(z) % 32))
	if aQ != 0 {
		x = x - z
		y = aQ
		goto K
	}
	aR = v
	aS = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	K = aR
	goto b
e:
	switch L {
	case 0:
		goto F
	default:
		goto l
	case 3:
		goto y
	case 7:
		goto r
	}
f:
	O = 1
	P = int32(uint32((32-base.I32_clz(l3|O))*1233) >> 12)
	be = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[9])))
	if N < P-base.B2i32(uint32(l3) < uint32(be))+O {
		aI = l2
		aJ = 61
		goto k
	}
	goto g
h:
	if uint32(l3) <= 9999 {
		goto M
	}
	q = base.I32_div_u_s(l3, int32(10000))
	if uint32(l3) <= 99999 {
		goto N
	}
	r = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(r)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bp)
	W = l3 - q*10000
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(r)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bq)
	br = int32(*(*uint16)(unsafe.Add(a, uint32((W-Z*Y)&X<<(uint(r)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(br)
	c = l1 + 6
	goto a
M:
	if uint32(l3) <= 99 {
		goto O
	}
	Q = l3 & 65535
	p = base.I32_div_u_s(Q, int32(100))
	if uint32(l3) <= 999 {
		goto P
	}
	R = 1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(R)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32((l3-p*100)&65535<<(uint(R)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bl)
	c = l1 + 4
	goto a
O:
	if !(uint32(l3) <= 9) {
		bg = int32(*(*uint16)(unsafe.Add(a, uint32(l3<<1)+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bg)
		c = l1 + 2
		goto a
	}
	bf = l3 | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bf)
	c = l1 + 1
	goto a
P:
	bh = p | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bh)
	bi = base.I32_rem_u_s(Q, int32(100))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bj)
	c = l1 + 3
	goto a
N:
	bm = q | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bm)
	S = base.I32_rem_u_s(l3, int32(10000))
	T = 100
	U = base.I32_div_u_s(S, T)
	V = 1
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(V)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bn)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32((S-U*T)&65535<<(uint(V)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(bo)
	c = l1 + 5
	goto a
i:
	s = base.I32_div_u_s(l3, int32(1000000))
	if !(uint32(l3) <= 9999999) {
		g = 1
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(g)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bw)
		ah = l3 - s*1000000
		ai = 10000
		aj = base.I32_div_u_s(ah, ai)
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(g)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bx)
		ak = ah - aj*ai
		al = 65535
		am = 100
		an = base.I32_div_u_s(ak&al, am)
		by = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(g)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(by)
		bz = int32(*(*uint16)(unsafe.Add(a, uint32((ak-an*am)&al<<(uint(g)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(bz)
		c = l1 + 8
		goto a
	}
	bs = s + 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bs)
	aa = base.I32_rem_u_s(l3, int32(1000000))
	ab = 10000
	ac = base.I32_div_u_s(aa, ab)
	t = 1
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(t)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bt)
	ad = aa - ac*ab
	ae = 65535
	af = 100
	ag = base.I32_div_u_s(ad&ae, af)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(t)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(bu)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((ad-ag*af)&ae<<(uint(t)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(bv)
	c = l1 + 7
	goto a
j:
	bA = u | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bA)
	ao = base.I32_rem_u_s(l3, int32(100000000))
	ap = 1000000
	aq = base.I32_div_u_s(ao, ap)
	h = 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(h)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bB)
	ar = ao - aq*ap
	as = 10000
	at = base.I32_div_u_s(ar, as)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(h)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(bC)
	au = ar - at*as
	av = 65535
	aw = 100
	ax = base.I32_div_u_s(au&av, aw)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(h)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32((au-ax*aw)&av<<(uint(h)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+7)) = uint16(bE)
	c = l1 + 9
	goto a
G:
	aR = l2
	aS = 61
	goto L
H:
	aO = v
	aP = l3
	goto J
z:
	aZ = l2
	a0 = 61
	goto E
A:
	aW = A
	aX = l3
	goto C
s:
	a7 = l2
	a8 = 61
	goto x
t:
	a4 = E
	a5 = l3
	goto v
n:
	n = f - 2
	goto d
o:
	n = f - 1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.StepsLeft = b
	return
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, i, C, D, j, E, o, F, p, G, H, I, J, q, r int32
	var k, K, L, N, O, s, t, P, Q, R, S, T, U, V, W, X int32
	var Y, u, v, w, x, Z, f, aa, ab, l int32
	var ac, y, ad, e, n, g int64
	var ae, d, h, z, A float64
	B = m.G0
	b = B - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if j == 25358736 {
		goto g
	}
	if base.B2i32(j != 25454128)&base.B2i32(j != 25454104) != 0 {
		goto c
	}
	o = 1
	y = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if base.I32_wrap_i64(y)&o != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(uint64(y)>>5) & 134217727
	l = o
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return l
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(E-4))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	l = 1
	goto d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	p = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	q = b + 44
	r = b + 24
	k = b + 8
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if s != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	P = Fn6978(m, l0, l1, r, q, k)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if P != 0 {
		goto e
	}
	f = 0
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	l = f
	goto d
e:
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if e&-4294967296 == -541165879296 {
		goto j
	}
	if uint64(e) < 18446743528248705024 {
		d = base.F64_reinterpret_i64(e)
		goto f
	}
	if uint64(e) <= 18446743536838639615 {
		d = base.F64_convert_i32_s(base.I32_wrap_i64(e))
		goto f
	}
	x = 0
	m.StepsLeft = c - 1
	Z = Fn1672(m, l0, k, b+16)
	a = m.M
	c = m.StepsLeft
	if Z == x {
		f = x
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = ae
f:
	n = 0
	if base.F64_eq(d, float64(0)) != 0 {
		g = n
		goto b
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto k
	}
	h = base.F64_add(base.F64_trunc(d), float64(0))
l:
	if base.F64_le(h, float64(0)) != 0 {
		g = n
		goto b
	}
	z = float64(9.007199254740991e+15)
	if base.F64_gt(h, z) != 0 {
		goto m
	}
	A = h
n:
	g = base.I64_trunc_sat_f64_u(A)
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
o:
	f = 1
	goto a
p:
	m.StepsLeft = c - 1
	U = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, r, q, k)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if U != 0 {
		goto e
	}
	f = 0
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto p
	}
	goto i
j:
	u = base.I32_wrap_i64(e)
	v = 0
	if v < u {
		goto q
	}
	w = v
r:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(w)
	goto o
q:
	w = u
	goto r
k:
	if base.F64_eq(d, d) != 0 {
		h = d
		goto l
	}
	g = n
	goto b
m:
	A = z
	goto n
}
func Fn1172(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, p, q, r, s, t, u, v, w, x, f, y, e, g, z int32
	var A, h, i, B, C, D, E, F int32
	var G, j, H, I, k, J, K, l, L, N, n, O, P, o, Q int64
	_, _ = r, F
	c = m.G0
	b = c + -64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = d - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+4, 8538215)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8402742
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if t == 0 {
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(b)+24))
		H = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if j == H {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8578750
	I = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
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
		k = *(*int64)(unsafe.Add(a, uint32(b)+24))
		J = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if k == J {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8578233
	K = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if x == 0 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(b)+24))
		L = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if l == L {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		e = y
		g = f << 3
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8413418
			N = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
			z = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if A == 0 {
			} else {
				n = *(*int64)(unsafe.Add(a, uint32(b)+24))
				O = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if n == O {
				} else {
					*(*int64)(unsafe.Add(a, uint32(e))) = n
				}
			}
			h = 8
			i = g - h
			if i != 0 {
				e = e + h
				g = i
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8478208
	P = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if C == 0 {
	} else {
		o = *(*int64)(unsafe.Add(a, uint32(b)+24))
		Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if o == Q {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+112)) = o
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = d - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+124, 8487487)
	a = m.M
	d = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, K, b, l, i, L, d, n, f, e, N, O, P, o, Q, p int32
	var q, r, s, R, t, S, T, U, j, u, v, w, x, V, y, W int32
	var X, Y, z, A, Z, aa, ab, B, g, C, D, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, E, F, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, k, aB, aC, aD, aE, G, H, I int32
	var J, aF int64
	_, _ = ag, av
	h = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	l = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	i = b + 56
	L = m.G0
	d = L - 16
	m.G0 = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if n == l {
		goto c
	}
	f = n
d:
	switch f - 2 {
	case 0:
		e = h
		goto a
	default:
	case 3:
		goto e
	case 7:
		goto f
	case 11:
		goto g
	case 15:
		goto h
	case 19:
		goto i
	case 23:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if j != 0 {
		goto l
	}
	G = x
	H = w
	I = h
m:
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	m.G0 = b + 96
	m.StepsLeft = c
	return I
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = *(*int32)(unsafe.Add(a, uint32(N)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O+56)))
	o = *(*int32)(unsafe.Add(a, uint32(P+e<<2)+876))
	if o != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	p = Fn5434(m, l0, f)
	a = m.M
	c = m.StepsLeft
	q = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if p == 0 {
		goto o
	}
	s = d + 12
p:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	t = 0
	m.StepsLeft = c - 1
	S = Fn1633(m, l0, f, base.B2i32(R != t), s, t)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = S
	u = U
	v = T
q:
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	m.G0 = d + 16
	goto k
e:
	e = 1
	goto a
j:
	e = 6
	goto a
i:
	e = 5
	goto a
h:
	e = 4
	goto a
g:
	e = 3
	goto a
f:
	e = 2
	goto a
c:
	f = 2
	goto d
o:
	j = 0
	u = r
	v = q
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	s = d + 12
	goto p
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	y = 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	J = base.I64_extend_i32_u(l1) | -515396075520
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+88))
	z = 48
	A = l0 + z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i | 4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	ab = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	B = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	g = b + 36
	C = b + z
	D = b + y
	m.StepsLeft = c - 1
	ac = Fn7000(m, l0, g, C, b+72, D)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ac != 0 {
		goto r
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	k = 0
b:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = aE
	H = aD
	I = k
	goto m
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+1976))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 56 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	aq = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	E = b + 48
	F = b + 52
	m.StepsLeft = c - 1
	ar = Fn7000(m, l0, g, E, b+72, F)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if ar != 0 {
		goto u
	}
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	k = 0
	goto b
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		goto t
	}
	m.StepsLeft = c - 1
	ag = Fn1070(m, D, l0, g, C)
	a = m.M
	c = m.StepsLeft
	goto s
w:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = aA
	goto b
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == 0 {
		goto w
	}
	m.StepsLeft = c - 1
	av = Fn1070(m, F, l0, g, E)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var av, b, A, o, B, g, k, C, D, l, p, aw, s, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, e, E, h, F, aH, aI, G, t, u int32
	var v, H, aJ, aK, aL, aM, aN, I, aO, aP, J, n, aQ, aR, K, L int32
	var aS, i, N, aT, aU, aV, aW, aX, aY, f, w, aZ, O, a0, P, x int32
	var a1, a2, Q, R, a3, a4, S, a5, T, U, a6, a7, V, a8, j, a9 int32
	var ba, bb, bc, W, X, y, Y, bd, be, Z, bf, aa, bg, ab, ac, ad int32
	var ae, af, bh, d, ag, bi, bj, ah, ai, bk, bl, bm, bn, bo, aj, ak int32
	var al, bp, q, bq, br, bs, bt, am, r, bu, bv, bw, bx, an, ao, ap int32
	var aq, by, ar, as, z, bz, bA, bB, at, bC, au int64
	av = m.G0
	b = av - 80
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(B+48)))
	if aq&-4294967296 == -498216206336 {
		goto i
	}
	g = B
j:
	by = int64(*(*uint32)(unsafe.Add(a, uint32(g+52))))
	if by<<32 == -541165879296 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622642
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	m.G0 = b + 80
	m.StepsLeft = c
	return an
d:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = r
	ao = bx
	ap = bw
	goto h
l:
	am = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, am, 1)
	a = m.M
	c = m.StepsLeft
	r = am
	goto d
i:
	g = base.I32_wrap_i64(aq)
	goto j
k:
	ar = *(*int64)(unsafe.Add(a, uint32(g+56)))
	if ar&-4294967296 == -523986010112 {
		goto m
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	k = 5
	C = b + 32
	D = g + 56
	as = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(as) < 18446743571198377984 {
		goto c
	}
	l = base.I32_wrap_i64(as)
	p = l & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if aw != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if ax == 0 {
		goto c
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(ay)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if az == 1 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[12])))
	m.StepsLeft = c - 1
	Fn3508(m, aE, l, aG)
	a = m.M
	c = m.StepsLeft
c:
	z = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(D))) = z
	if uint64(z) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if E != g {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(k) < uint32(h) {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	G = aI + h
	if uint32(G) < uint32(k) {
		goto e
	}
	t = 6
	u = G
q:
	if uint32(k) < uint32(h) {
		goto r
	}
	v = h
s:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = v
	if uint32(t) < uint32(u) {
		goto t
	}
	H = t
u:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = H - v
v:
	I = 48
	aO = *(*int32)(unsafe.Add(a, uint32(g+I)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C | 4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25380716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(J+32)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	K = aR & I
	if K != 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aS&48 != 0 {
		j = n
		goto f
	}
	i = n
	N = L
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU != 25437567 {
		j = i
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+672))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aY {
		j = i
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if f == 0 {
		goto b
	}
	w = f & -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aZ != 0 {
		goto b
	}
	O = w - -64
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(f)>>6)&16380-256)))))
	P = int32(uint32(f) >> 3)
	if int32(uint32(a0)>>(uint(P)%32))&1 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if a1 != 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a5 == 1 {
		goto b
	}
	T = 1
	U = P&131071 + T
	a6 = 0
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(U)>>3)&32764-256)))))
	if int32(uint32(a7)>>(uint(U)%32))&T == a6 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
b:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if a8&48 == 0 {
		i = f
		N = V
		goto x
	}
	j = f
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if ba&48 == 0 {
		goto z
	}
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = j
	X = bc + 16
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	bz = *(*int64)(unsafe.Add(a, uint32(X)+16))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(base.B2i32(K == y))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	if l1 != 0 {
		goto C
	}
	Y = 8637704
D:
	m.StepsLeft = c - 1
	bd = Fn2064(m, b+32, l0, aO, Y)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		r = y
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Z = be + 24
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bf - 1
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(aa) | -541165879296
	if aa == 0 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	r = 1
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	an = 1
	ao = A
	ap = o
	goto h
n:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC+172)))
	if aB != aD {
		goto c
	}
	goto o
G:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto v
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aJ != 1 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aK != 0 {
		goto a
	}
	if E != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aM) < uint32(aN) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto a
p:
	F = 6
	if uint32(F) < uint32(h) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+196))
	t = F
	u = aH + h
	goto q
r:
	v = k
	goto s
t:
	H = u
	goto u
H:
	m.StepsLeft = c - 1
	aL = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if aL == 0 {
		goto G
	}
	goto I
w:
	W = n
	X = J + 16
	goto B
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Q = 7
	R = f & Q
	if R == Q {
		goto J
	}
	S = R
K:
	m.StepsLeft = c - 1
	Fn3508(m, a2, f&-8, S)
	a = m.M
	c = m.StepsLeft
	goto b
J:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[12])))
	S = a4
	goto K
z:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bb == 25436536 {
		goto l
	}
	goto A
C:
	Y = l2 + 16
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bA = *(*int64)(unsafe.Add(a, uint32(ab+40)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(bA)
	ac = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = 16
	bB = *(*int64)(unsafe.Add(a, uint32(ab+ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ae = b + 48
	af = b + ad
	bh = m.G0
	d = bh - 80
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ag != 0 {
		goto L
	}
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(af)))
	if ak == 0 {
		q = aj
		goto g
	}
	al = ak + 16
	au = *(*int64)(unsafe.Add(a, uint32(al)))
	if au&25 != 8 {
		q = aj
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(al))) = au&4294967278 | -541165879280
	m.StepsLeft = c - 1
	bp = Fn1951(m, l0, af, ae)
	a = m.M
	c = m.StepsLeft
	q = bp
g:
	m.G0 = d + 80
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if q == 0 {
		r = y
		goto d
	}
	goto F
L:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ag) | -498216206336
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	at = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bj
	bC = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bC
	ai = d + 16
	m.StepsLeft = c - 1
	bk = Fn5157(m, l0, ai, 8637704, d+24, ai, ah)
	a = m.M
	c = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	q = bk
	goto g
}
func Fn2064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, e, aa, r, ab, ac, ad, j, ae, af, ag, ah, F, G, H, ai int32
	var I, k, n, aj, s, ak, al, am, an, ao, ap, aq, ar, as, at, c int32
	var o, f, J, t, h, K, au, av, L, u, v, w, N, aw, ax, ay int32
	var az, aA, aB, aC, x, aD, O, aE, P, Q, aF, R, l, p, aG, y int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, d, q, g, S, z, i int32
	var T, aR, aS, U, A, B, C, V, aT, aU, aV, aW, aX, W int32
	var aY, X, D, Y, E int64
	Z = m.G0
	e = Z - 16
	m.G0 = e
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aa == 1 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	R = Q + l2<<3
	Y = *(*int64)(unsafe.Add(a, uint32(R)))
	if uint64(Y) < 18446743571198377984 {
		goto a
	}
	l = base.I32_wrap_i64(Y)
	p = l & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if aG != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if aH == 0 {
		goto a
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aJ == 1 {
		goto k
	}
l:
	aO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, aO, l, aQ)
	a = m.M
	b = m.StepsLeft
a:
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(R))) = E
	if uint64(E) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if d == 0 {
		goto c
	}
	q = 1
	g = int32(uint32(aF)>>21) + l2
	S = *(*int32)(unsafe.Add(a, uint32(d)+188))
	z = P | q
	if S != z {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(g) < uint32(i) {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+196))
	U = aS + i
	if uint32(U) < uint32(g) {
		goto e
	}
	A = g + q
	B = U
n:
	if uint32(g) < uint32(i) {
		goto o
	}
	C = i
p:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = C
	if uint32(A) < uint32(B) {
		goto q
	}
	V = A
r:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = V - C
c:
	W = 1
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = j
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + 52
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aY
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	F = Fn1079(m, ah, l1, e+8)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(H-16)))
	I = H + l2<<3
	X = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(X) < 18446743571198377984 {
		goto b
	}
	k = base.I32_wrap_i64(X)
	n = k & -1048576
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if ak == 0 {
		goto b
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(al)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if am == 1 {
		goto t
	}
u:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, ar, k, at)
	a = m.M
	b = m.StepsLeft
b:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = D
	if uint64(D) < 18446743571198377984 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&-1048576)))
	if c == 0 {
		goto d
	}
	o = 1
	f = int32(uint32(ai)>>21) + l2
	J = *(*int32)(unsafe.Add(a, uint32(c)+188))
	t = G | o
	if J != t {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(f) < uint32(h) {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+196))
	L = av + h
	if uint32(L) < uint32(f) {
		goto f
	}
	u = f + o
	v = L
w:
	if uint32(f) < uint32(h) {
		goto x
	}
	w = h
y:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = w
	if uint32(u) < uint32(v) {
		goto z
	}
	N = u
A:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = N - w
d:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = r
	if r != 0 {
		goto B
	}
	O = 0
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = O
	if x != 0 {
		goto D
	}
E:
	if F != 0 {
		goto c
	}
	W = 0
	goto s
t:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+68))
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	if ao != aq {
		goto b
	}
	goto u
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aw != 1 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if ax != 0 {
		goto g
	}
	if J != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = t
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(az) < uint32(aA) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
g:
	goto d
v:
	K = f + o
	if uint32(K) < uint32(h) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+196))
	u = K
	v = au + h
	goto w
x:
	w = f
	goto y
z:
	N = v
	goto A
H:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	ay = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto H
	}
	goto G
B:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	O = aD
	goto C
D:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = aE - 1
	goto E
k:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if aL != aN {
		goto a
	}
	goto l
e:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aT != 1 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if aU != 0 {
		goto h
	}
	if S != 0 {
		goto I
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = z
	aW = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aW) < uint32(aX) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
h:
	goto c
m:
	T = g + q
	if uint32(T) < uint32(i) {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+196))
	A = T
	B = aR + i
	goto n
o:
	C = g
	goto p
q:
	V = B
	goto r
J:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	aV = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto J
	}
	goto i
	goto i
}
func Fn2165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, f, ab, ac, ad, J, ae, af, ag, k, ah, ai, aj, ak, al int32
	var o, am, an, ao, ap, aq, ar, K, l, v, as, at, w, au, x, av int32
	var L, aw, ax, ay, az, aA, y, N, O, aB, aC, aD, aE, aF, p, q int32
	var aG, g, aH, aI, r, n, aJ, aK, z, aL, aM, P, aN, Q, s, A int32
	var aO, aP, R, aQ, aR, aS, S, aT, c, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, T, a2, U, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var e, h, B, C, bf, D, bg, E, V, bh, F, W, bi, bj, t, G int32
	var bk, bl, bm int32
	var u, H, X, bn, bo, Y, I, bp, i, j, Z int64
	_, _, _ = af, ai, bk
	aa = m.G0
	d = aa - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	if f != 0 {
		goto j
	}
k:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = u & -4294967296
	if H != -498216206336 {
		goto l
	}
	o = base.I32_wrap_i64(u)
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 25380952 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	K = ar | 4
	l = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if as&16 == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if at&8 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if x == 0 {
		y = w
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if av == 0 {
		y = w
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if L == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	ay = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, ax, K, l)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	y = aA
f:
	N = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if N != 0 {
		l = N
		goto m
	}
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+1836))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	p = d + 24
	q = 0
	aG = m.G0
	g = aG - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(q)
	m.StepsLeft = b - 1
	aH = Fn6859(m, l0, o, aF, g+12, g)
	a = m.M
	b = m.StepsLeft
	if aH == q {
		s = q
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aI == 0 {
		goto o
	}
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	r = base.I32_wrap_i64(X)
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(X)>>32))&255 - 3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if r&24 != 0 {
		s = q
		goto d
	}
	z = int32(uint32(r) >> 8)
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	P = int32(uint32(aM)>>6) & 31
	if uint32(z) < uint32(P) {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = aN + (z-P)<<3
s:
	bo = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bo
g:
	s = 1
d:
	m.G0 = g + 16
	if s == 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if Y&-4294967296 != -498216206336 {
		goto a
	}
	A = base.I32_wrap_i64(Y)
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(R != 25515568)&base.B2i32(R != 25515592) != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aQ&96 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if aR != 1021 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o+16)))
	h = aS
h:
	B = 0
	if h == B {
		t = B
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C&1024 != 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C&16 == 0 {
		goto u
	}
	E = h
	V = C
v:
	bh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if V&64 != 0 {
		goto w
	}
	F = bh
x:
	if F != 0 {
		goto y
	}
	W = 2
z:
	m.StepsLeft = b - 1
	bi = Fn327(m, W, bf)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = base.I64_extend_i32_u(base.B2i32(bi == bj)) | -515396075520
A:
	*(*int64)(unsafe.Add(a, uint32(l2))) = Z
	t = 1
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G != 0 {
		goto B
	}
C:
	m.G0 = d + 32
	m.StepsLeft = b
	return t
j:
	ab = 8506935
	ac = 8529768
	ad = d + 16
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ae) <= uint32(J) {
		goto D
	}
E:
	af = 4
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	k = ag + J*40
	ah = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(ab))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+4)), uint32(ac))
	ai = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(ad))
	aj = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+32)), uint32(aj))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+24)), uint32(ah))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	al = ak + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(al))
	goto k
D:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto E
a:
	aT = m.G0
	c = aT - 16
	m.G0 = c
	I = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if I&-4294967296 == -498216206336 {
		goto F
	}
	i = I
G:
	j = i & -4294967296
	if j != -541165879296 {
		goto H
	}
	m.StepsLeft = b - 1
	aY = Fn1778(m, l0, base.I32_wrap_i64(i), 0)
	a = m.M
	b = m.StepsLeft
	e = aY
b:
	m.G0 = c + 16
	h = e
	goto h
I:
	if u&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8529768
	*(*int32)(unsafe.Add(a, uint32(d))) = 8494651
	if H == -532575944704 {
		goto J
	}
	S = 8529440
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d, 1)
	a = m.M
	b = m.StepsLeft
	t = 0
	goto e
l:
	if H != -489626271744 {
		goto I
	}
	h = base.I32_wrap_i64(u)
	goto h
L:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(O)
	m.StepsLeft = b - 1
	aB = Fn6859(m, l0, l, K, d+20, d+24)
	a = m.M
	b = m.StepsLeft
	if aB == O {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aC != 0 {
		goto a
	}
	goto n
c:
	goto L
o:
	*(*int64)(unsafe.Add(a, uint32(p))) = -523986010112
	goto g
q:
	m.StepsLeft = b - 1
	aK = Fn6155(m, n, r, p)
	a = m.M
	b = m.StepsLeft
	s = aK
	goto d
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = *(*int64)(unsafe.Add(a, uint32(aJ+r<<3)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bn
	goto g
r:
	Q = n + z<<3 + 16
	goto s
J:
	S = 8480040
	goto K
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[10])))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+1300))
	e = be
	goto b
N:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	e = 0
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	m.StepsLeft = b - 1
	aV = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto N
	}
	bp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	i = bp
	goto G
O:
	if uint64(i) <= 18446743528248705023 {
		goto P
	}
	if j <= -493921239041 {
		goto Q
	}
	if j != -493921239040 {
		goto R
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3
	m.StepsLeft = b - 1
	a4 = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	e = a4
	goto b
H:
	if j != -489626271744 {
		goto O
	}
	e = base.I32_wrap_i64(i)
	goto b
P:
	m.StepsLeft = b - 1
	aZ = Fn1790(m, l0, base.F64_reinterpret_i64(i), 10)
	a = m.M
	b = m.StepsLeft
	e = aZ
	goto b
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[10])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+2112))
	e = a9
	goto b
Q:
	if j == -532575944704 {
		goto M
	}
	if j != -515396075520 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	if base.I32_wrap_i64(i) != 0 {
		goto S
	}
	T = 544
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+T)))
	e = a2
	goto b
S:
	T = 1876
	goto T
R:
	if j != -485331304448 {
		goto i
	}
	U = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, U)
	a = m.M
	b = m.StepsLeft
	e = U
	goto b
t:
	Z = -515396075519
	goto A
u:
	m.StepsLeft = b - 1
	D = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		t = B
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	E = D
	V = bg
	goto v
w:
	F = E + 8
	goto x
y:
	W = F
	goto z
B:
	bk = 8
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	bm = bl - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+8)), uint32(bm))
	goto C
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, d, h, l, A, n, i, B, C, D, o, E, F, G, H, I int32
	var J, p, q, e, f, K, j, L, N, O, P, Q, R, S, T, U int32
	var V, W, r, X, Y, Z, s, aa, t, b, ab, ac, u, k, ad, ae int32
	var af, ag, v, w, ah, ai, aj, ak, g, al, am, an, ao, ap, aq, x int32
	var y, ar int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = A&15 - 1
	i = *(*int32)(unsafe.Add(a, uint32(l)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if B&8 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i+n<<2)+44))
	o = D
f:
	if o&-228 != 4 {
		goto g
	}
	p = h
h:
	q = p + 16
	y = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(y) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(y)
	f = e & -1048576
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+32))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if L == 0 {
		goto a
	}
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(N)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if O == 1 {
		goto i
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[12])))
	m.StepsLeft = c - 1
	Fn3508(m, T, e, V)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(l2) | -541165879296
	x = 1
k:
	m.G0 = d + 16
	m.StepsLeft = c
	return x
l:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	r = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(l2) | -541165879296
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+1000))
	s = d + 8
	aa = m.G0
	t = 48
	b = aa - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + t
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	u = b + 24
	k = b + 44
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	v = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	ah = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, k, s, u, b+12)
	a = m.M
	c = m.StepsLeft
	if ah != 0 {
		goto d
	}
	g = 0
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = b + 48
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	x = g
	goto k
e:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i+n<<1)+36)))
	o = C
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+1000))
	m.StepsLeft = c - 1
	Fn6986(m, d, h, G)
	a = m.M
	c = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&4 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = J
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+68))
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R+172)))
	if Q != S {
		goto a
	}
	goto j
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj == 0 {
		g = 1
		goto b
	}
	m.StepsLeft = c - 1
	ak = Fn1070(m, b+12, l0, l1, k)
	a = m.M
	c = m.StepsLeft
	g = ak
	goto b
c:
	m.StepsLeft = c - 1
	ai = Fn7013(m, l0, l1, k, s, u, b+12)
	a = m.M
	c = m.StepsLeft
	if ai != 0 {
		goto d
	}
	g = 0
	goto b
}
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, C, X, D, E, F, d, h, G, n, H, o, I, J, p int32
	var Y, K, q, r, s, L, N, O, P, Z, e, t, u, v, w, Q int32
	var R, x, S, y, aa, f, i, ab, z, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, T int32
	var j, U, an, ao, ap, aq, A, B, ar, as, k, l, at, au, av, g int64
	var V, aw int64
	W = m.G0
	b = W - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_wrap_i64(j)
	if j&-4294967296 == -485331304448 {
		goto h
	}
	D = -1640531527
	E = (base.I32_wrap_i64(int64(uint64(j)>>32)) ^ base.I32_rotl(C*D, int32(5))) * D
i:
	F = E * -1640531527
	if uint32(F) <= 1 {
		goto j
	}
	d = F & -2
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	G = base.I32_wrap_i64(U) & 255
	n = int32(uint32(d) >> (uint(G) % 32))
	H = 2
	o = h + n<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	I = 32 - G
	J = h + int32(1)<<(uint(I)%32)<<(uint(H)%32) + n<<4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto m
	}
	if p&-2 != d {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(J)))
	if ao != j {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = ap
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	y = base.I32_wrap_i64(g)
	if y == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(g)>>32)))))
	if uint32(aa) < 2 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if uint64(V) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(V)
	i = f & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if ab != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if ac == 0 {
		goto a
	}
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ad)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ae == 1 {
		goto n
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[12])))
	m.StepsLeft = c - 1
	Fn3508(m, aj, f, al)
	a = m.M
	c = m.StepsLeft
a:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aw
	T = 1
o:
	m.G0 = b + 32
	m.StepsLeft = c
	return T
h:
	X = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = X
	goto i
j:
	d = -2
	goto k
b:
	m.StepsLeft = c - 1
	am = Fn2443(m, l0, b+8, l2, l3)
	a = m.M
	c = m.StepsLeft
	T = am
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = an
	goto d
c:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	K = -1
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	q = h
	r = p
	s = 1
	L = n
	N = o
	O = 0
	A = U
	B = aq
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = b + 8
	if O != 0 {
		e = q
		t = P
		k = A
		l = B
		u = 1
		goto f
	}
	if r == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = r | 1
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Z
	t = b + 24
	k = as
	l = B
	u = 0
f:
	v = (s + L) & int32(int64(K<<(uint(I)%32))^int64(K))
	w = e + v<<2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if e != 0 {
		goto r
	}
	Q = 0
s:
	R = e + Q<<2 + v<<4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		goto t
	}
	S = t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	av = *(*int64)(unsafe.Add(a, uint32(S)))
	g = av
	goto d
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	e = q
	t = P
	k = A
	l = ar
	u = 1
	goto f
r:
	Q = int32(1) << (uint(32-base.I32_wrap_i64(k)&255) % 32)
	goto s
g:
	q = e
	r = x
	s = s + 1
	L = v
	N = w
	O = u
	A = k
	B = l
	goto p
t:
	if x&-2 != d {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(R)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	if at != au {
		goto g
	}
	S = b + 24
	goto u
n:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if ag != ai {
		goto a
	}
	goto e
	goto e
}
func Fn2432(m *base.Module, l0 int32, l1 int32) {
	var Z uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, aa, l, w, n, ab, g, h, ac, i, o, p, D, c, E int32
	var F, ad, G, ae, H, I, af, x, J, q, r, d, K, ag, ah, ai int32
	var aj, ak, al, am, s, an, ao, y, f, ap, aq, z, L, N, O, ar int32
	var P, Q, R, j, as, t, S, T, at, U, au, V, W, av, A, X int32
	var aw, ax, k, u, ay int32
	var B, v, Y int64
	C = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto f
	}
	l = C
g:
	w = e + l<<2
	n = w + l<<4
	if e == 0 {
		i = w
		o = C
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(ab) {
		goto h
	}
	g = e + 4
	h = l<<2 + e + 16
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(h) {
		i = h
		o = g
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ac) < 2 {
		g = g + 4
		h = h + 16
		goto i
	}
	i = h
	o = g
c:
	if i != n {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	l = int32(1) << (uint(32-aa) % 32)
	goto g
h:
	i = w
	o = e
	goto c
j:
	p = i
	D = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int64)(unsafe.Add(a, uint32(p)))
	c = base.I32_wrap_i64(B)
	E = 3
	F = base.I32_wrap_i64(int64(uint64(B)>>32)) & E
	if F != E {
		x = F
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ad == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c-8)))
	x = af & 3
d:
	v = *(*int64)(unsafe.Add(a, uint32(p)+8))
	J = x | c
	q = 6
	Y = B & -4294967296
	if Y != -485331304448 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap != -1 {
		j = q
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aq
o:
	if z == 0 {
		j = q
		goto b
	}
	L = 7
	N = J & L
	if N == L {
		goto p
	}
	R = N
q:
	j = R | z
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(v&4294967295 == 0)|base.B2i32(uint64(v) < 18446743571198377984) != 0 {
		goto r
	}
	t = base.I32_wrap_i64(v)
	S = 3
	T = base.I32_wrap_i64(int64(uint64(v)>>32)) & S
	if T != S {
		A = T
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if at == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(t-8)))
	A = av & 3
e:
	X = t | A
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, as, J, j, X)
	a = m.M
	b = m.StepsLeft
	k = p + 16
	u = D + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(k) {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) < 2 {
		k = k + 16
		u = u + 4
		goto u
	}
v:
	if k != n {
		p = k
		D = u
		goto l
	}
	goto k
m:
	G = 7
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[14])))
	if uint32(G) <= uint32(H) {
		goto w
	}
	I = H
x:
	x = I
	goto d
w:
	I = G
	goto x
n:
	if Y != -498216206336 {
		j = q
		goto b
	}
	r = 0
	if c == r {
		f = r
		goto a
	}
	d = c
y:
	Z++
	if Z&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if ag&48 != 0 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai != 25437567 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+672))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if ak == am {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if s == 0 {
		f = r
		goto a
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if an&1 != 0 {
		goto C
	}
	y = s
D:
	if y != 0 {
		d = y
		goto y
	}
	f = r
a:
	if f != c {
		z = f
		goto o
	}
	j = q
	goto b
z:
	f = d
	goto a
A:
	f = d
	goto a
B:
	f = d
	goto a
C:
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	y = ao & -8
	goto D
p:
	O = 7
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[12])))
	if uint32(O) <= uint32(P) {
		goto E
	}
	Q = P
F:
	R = Q
	goto q
E:
	Q = O
	goto F
r:
	X = 6
	goto t
s:
	U = 7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[14])))
	if uint32(U) <= uint32(V) {
		goto G
	}
	W = V
H:
	A = W
	goto e
G:
	W = U
	goto H
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var x uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, W, aF, aG, aH, aI, aJ, aK, aL, aM, j, aN, e, aO, aP, X int32
	var Y, z, k, aQ, d, A, Z, B, aa, aR, ab, C, D, ac, E, aS int32
	var aT, aU, aV, ad, ae, af, F, ag, aW, aX, l, c, aY, aZ, a0, ah int32
	var ai, n, G, H, a1, a2, aj, a3, ak, a4, al, h, f, am, I, a5 int32
	var a6, a7, a8, an, g, ao, J, a9, ba, bb, bc, ap, K, o, aq, ar int32
	var L, bd, N, O, be, P, bf, Q, as, at, au, av, p, bg, q, r int32
	var aw, ax, R, S, bh, ay, az, bi, bj, bk, aA, bl, bm, aB, aC, s int32
	var T, i, U, bn, V, bo, bp, t, bq, br, u, bs int32
	var v, aD, aE, w int64
	_, _, _, _ = aO, aP, aV, aW
	y = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+968))
	if aI == y {
		goto e
	}
f:
	if int64(1)<<(uint(base.I64_extend_i32_u(l2))%64)&19993770695056 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aL != 5 {
		goto b
	}
	if 45 <= uint32(l2) {
		goto g
	}
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1+l2<<2)+212))))
	if aM == 0 {
		goto b
	}
	j = W + 832
	v = 0
	aN = m.G0
	e = aN - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	m.StepsLeft = b - 1
	aO = Fn3480(m, W+5632, e)
	a = m.M
	b = m.StepsLeft
	aP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+3188)), base.Ui32(int32(1))))
	X = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if X != 0 {
		goto h
	}
i:
	aW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+3188)), base.Ui32(int32(1))))
	m.G0 = e + 32
b:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+576)))
	if aX != 0 {
		goto j
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	ah = base.B2i32(aY == l) | (base.B2i32(l1 != aZ) | base.B2i32(a0 != l2&255))
	if ah != 0 {
		goto k
	}
	ai = c + 4460
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	if ah == 0 {
		goto m
	}
	o = y
n:
	if 45 <= uint32(l2) {
		goto o
	}
	aq = l1 + l2<<2
	ar = 0
	L = *(*int32)(unsafe.Add(a, uint32(aq)+572))
	if L != 0 {
		goto p
	}
	N = ar
q:
	O = *(*int32)(unsafe.Add(a, uint32(aq+752)))
	if O != 0 {
		goto r
	}
	P = ar
s:
	if o != 0 {
		goto t
	}
	Q = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = N
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 1
	if P != 0 {
		goto c
	}
	if Q != 0 {
		goto v
	}
	as = 3
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = as
c:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(l0)+552)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if au == 3 {
		goto a
	}
	av = l0 + 524
	p = au
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(p) {
		goto y
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+572)))
	if bg != 0 {
		goto z
	}
	q = av + p<<3
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = r
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[18]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = ax
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[19]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = R
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = S
	if S&65535 != R {
		goto A
	}
	ay = int32(uint32(S) >> 16)
	az = ay + ax
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(az)
	bi = *(*int32)(unsafe.Add(a, uint32(r+ay)))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = bi
	if az&65535 != 4096 {
		goto a
	}
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(bk)
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aA != bl {
		goto B
	}
	aB = 0
C:
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	aC = 3
	s = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if uint32(s) <= uint32(aC) {
		goto D
	}
	T = s
E:
	i = s
	U = av + s<<3
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == T {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if bn == 0 {
		goto H
	}
	if i != 3 {
		p = i
		goto x
	}
a:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+576)) = uint8(bo)
	m.StepsLeft = b
	return
o:
	br = m.G0
	u = br - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = l2
	m.StepsLeft = b - 1
	bs = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = m.G0
	t = bp - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = l2
	m.StepsLeft = b - 1
	bq = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bq
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+581)))
	if aJ != 0 {
		goto I
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+581)) = uint8(aK)
	goto f
J:
	m.StepsLeft = b - 1
	Fn10874(m, A, 45)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+108))
	z = Y
K:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aQ == 5 {
		goto L
	}
M:
	ag = z + 4
	if ag != Y+X<<2 {
		z = ag
		goto K
	}
	goto i
L:
	d = 0
N:
	x++
	if x&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = d & 255
	if 45 <= uint32(A) {
		goto J
	}
	Z = 2
	B = A << (uint(Z) % 32)
	aa = k + 212 + B
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if aR != Z {
		goto d
	}
	ab = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa))), uint32(ab))
	C = B + (k + 752)
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == ab {
		goto d
	}
	ac = B + (k + 572)
	E = *(*int32)(unsafe.Add(a, uint32(ac)))
	if E == 0 {
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
P:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
d:
	aD = base.I64_extend_i32_u(d)
	aV = base.B2i32(63 < uint32(d))
	if 63 < uint32(d) {
		goto Q
	}
	aE = 63
R:
	if 63 < uint32(d) {
		goto S
	}
	ad = 63
T:
	ae = d
	w = aD
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == aE {
		goto V
	}
	af = ae + 1
	if int64(2)<<(uint(w)%64)&34634276256694 == 0 {
		ae = af
		w = w + 1
		goto U
	}
	F = af
W:
	if F != 64 {
		d = F
		goto N
	}
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(ac))) = D
	goto P
Q:
	aE = aD
	goto R
S:
	ad = d
	goto T
V:
	F = ad + 1
	goto W
k:
	ai = l
	goto l
m:
	n = y
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = l0 + n
	H = n + c
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(G+4))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = a2
	aj = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(G+aj))) = a3
	ak = n + aj
	if ak != 516 {
		n = ak
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	al = 1
	h = 0
	f = c + 4468
	am = int32(uint32(a4)>>(uint(al)%32)) + al
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		goto Z
	}
	g = h
aa:
	ao = am - 1
	if ao != 0 {
		h = g
		f = f + 4
		am = ao
		goto Y
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if J == 0 {
		goto ab
	}
	if g != 0 {
		goto ac
	}
	ap = J
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = 0
	K = ap
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = K
	o = K
	goto n
Z:
	if h != 0 {
		goto af
	}
	an = I
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	g = an
	goto aa
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a5
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	an = a8
	goto ag
ab:
	K = g
	goto ae
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a9
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	ap = bc
	goto ad
p:
	bd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = bd
	goto q
r:
	be = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = be
	goto s
t:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Q = bf
	goto u
v:
	as = 2
	goto w
G:
	m.StepsLeft = b - 1
	Fn10874(m, T, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, p, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(bh)
	goto a
B:
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = bm
	goto C
D:
	T = aC
	goto E
H:
	V = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = V
	if V != 3 {
		i = V
		U = U + 8
		goto F
	}
	goto a
	goto a
}
func Fn2611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, r, W, f, g, u, E, X, F, G, h, H, Y, I, o, d int32
	var v, J, Z, w, p, e, x, i, K, j, L, N, O, P, y, s int32
	var Q, q, k, aa, z, ab, c, ac, ad, A, l, R, ae, n, S, B int32
	var t, C, T, D, af, U int32
	V = m.G0
	r = V - 16
	m.G0 = r
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W == 0 {
		goto b
	}
	f = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = u + (0-u)&7 + l1
	if uint32(E) < uint32(u) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(X) < uint32(E) {
		goto c
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if h != 0 {
		goto h
	}
	I = G
i:
	if I != 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	c = g
a:
	m.G0 = r + 16
	if c == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ac + (ad - c)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if n == 0 {
		B = l0
		goto d
	}
	if n != 0 {
		goto l
	}
m:
	B = l0
d:
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	T = (0-C)&7 + C
	D = l1 + T
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(af) < uint32(D))|base.B2i32(uint32(D) < uint32(C)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	U = T
o:
	m.StepsLeft = b
	return U
b:
	O = 0
	if 2147483631 < uint32(l1) {
		c = O
		goto a
	}
	P = l1 + 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y) < uint32(P) {
		q = P
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(s) <= 1048575 {
		goto p
	}
	q = (int32(uint32(s)>>3) + 1048575) & 1072693248
e:
	m.StepsLeft = b - 1
	k = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = aa + q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(ab) < uint32(z) {
		goto q
	}
r:
	c = k
	goto a
c:
	o = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = v + (0-v)&7 + l1
	if uint32(J) < uint32(v) {
		o = d
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(Z) < uint32(J) {
		o = d
		goto f
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if e == w {
		c = d
		goto a
	}
	if p != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	if e != 0 {
		goto t
	}
u:
	c = d
	goto a
h:
	if h != 0 {
		goto v
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	I = Y
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if H != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn2133(m, H)
	a = m.M
	b = m.StepsLeft
	goto y
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x != 0 {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if j == 0 {
		goto A
	}
	if j != 0 {
		goto B
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	c = d
	goto a
z:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	if i == 0 {
		goto g
	}
	if i != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	c = d
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if K != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn2133(m, K)
	a = m.M
	b = m.StepsLeft
	goto F
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	c = d
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 16
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if L != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto g
G:
	m.StepsLeft = b - 1
	Fn2133(m, L)
	a = m.M
	b = m.StepsLeft
	goto H
t:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if N != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto u
I:
	m.StepsLeft = b - 1
	Fn2133(m, N)
	a = m.M
	b = m.StepsLeft
	goto J
p:
	if uint32(s) < uint32(y) {
		goto K
	}
	Q = s
L:
	q = Q
	goto e
K:
	Q = y
	goto L
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	goto r
j:
	m.StepsLeft = b
	return 0
k:
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	if l != 0 {
		goto M
	}
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = ae
	goto d
M:
	if l != 0 {
		goto O
	}
P:
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 16
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if R != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2133(m, R)
	a = m.M
	b = m.StepsLeft
	goto R
l:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 16
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if S != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto m
S:
	m.StepsLeft = b - 1
	Fn2133(m, S)
	a = m.M
	b = m.StepsLeft
	goto T
n:
	U = 0
	goto o
}
func Fn2679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var G, d, p, q, a, H, r, f, I, l, n, s, g, t, u, J int32
	var K, L, h, N, O, v, w, o, P, Q, R, i, S, T, x, U int32
	var V, j, W, X, Y, y, z, Z, A, aa, ab, k, ac, ad, B, C int32
	var D, E, ae, F, e int32
	G = m.G0
	d = G - 128
	m.G0 = d
	p = 126
	if l4 == p {
		goto g
	}
	if uint32((l4-17)&255) < 2 {
		goto h
	}
	r = l4
i:
	f = r
d:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(I)+8))
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l)+33)))
	if n&8|base.B2i32(l1 != 536870925) == 0 {
		goto j
	}
	g = 1
	t = f & 255
	if t == 126 {
		e = g
		goto b
	}
	if uint32((f-56)&255) <= 15 {
		goto k
	}
	if uint32((f-73)&255) <= 5 {
		goto l
	}
	B = 28
	if uint32((f-B)&255) < uint32(B) {
		goto e
	}
	C = 0
	switch f&255 - 25 {
	case 0, 1, 2, 68, 69, 70, 80, 81:
		goto e
	default:
		e = C
	case 47:
		goto m
	}
b:
	m.G0 = d + 128
	m.StepsLeft = c
	return e
g:
	if l1 <= 537002839 {
		goto n
	}
	switch l1 - 537003151 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7:
		goto c
	case 8:
		goto p
	default:
	}
	if l1 == 537002840 {
		goto q
	}
	if l1 != 537003535 {
		goto c
	}
	a = 25398120
a:
	if a == 0 {
		f = p
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	f = H
	goto d
r:
	a = 25398056
	goto a
f:
	a = q
	goto a
c:
	q = 0
	goto f
s:
	if l1 == 537002652 {
		goto r
	}
	goto c
t:
	a = 25398160
	goto a
u:
	a = 25398152
	goto a
v:
	a = 25398144
	goto a
w:
	a = 25398136
	goto a
x:
	a = 25398128
	goto a
y:
	a = 25398112
	goto a
z:
	a = 25398104
	goto a
A:
	a = 25398096
	goto a
B:
	a = 25398088
	goto a
C:
	a = 25398080
	goto a
D:
	a = 25398072
	goto a
E:
	a = 25398064
	goto a
F:
	a = 25398048
	goto a
G:
	a = 25398040
	goto a
H:
	a = 25398032
	goto a
I:
	a = 25398024
	goto a
J:
	a = 25398016
	goto a
K:
	a = 25398008
	goto a
L:
	a = 25398000
	goto a
M:
	a = 25397992
	goto a
N:
	a = 25397984
	goto a
O:
	a = 25397976
	goto a
P:
	a = 25397968
	goto a
Q:
	a = 25397960
	goto a
R:
	a = 25397952
	goto a
S:
	a = 25397944
	goto a
T:
	a = 25397936
	goto a
U:
	a = 25397928
	goto a
V:
	a = 25397920
	goto a
W:
	a = 25397912
	goto a
X:
	a = 25397904
	goto a
Y:
	a = 25397896
	goto a
Z:
	a = 25397888
	goto a
aa:
	a = 25397880
	goto a
ab:
	a = 25397872
	goto a
ac:
	a = 25397864
	goto a
ad:
	a = 25397856
	goto a
p:
	a = 25397848
	goto a
o:
	a = 25397840
	goto a
ae:
	a = 25397832
	goto a
af:
	a = 25397824
	goto a
ag:
	a = 25397816
	goto a
ah:
	a = 25397808
	goto a
q:
	a = 25397800
	goto a
ai:
	a = 25397792
	goto a
aj:
	a = 25397784
	goto a
ak:
	a = 25397776
	goto a
al:
	a = 25397768
	goto a
am:
	a = 25397760
	goto a
an:
	a = 25397752
	goto a
ao:
	a = 25397744
	goto a
ap:
	a = 25397736
	goto a
aq:
	a = 25397728
	goto a
ar:
	a = 25397720
	goto a
n:
	switch l1 - 536870934 {
	case 0:
		goto E
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto c
	case 4:
		goto D
	case 7:
		goto ap
	case 18:
		goto ao
	case 20:
		goto an
	case 23:
		goto O
	case 34:
		goto am
	case 38:
		goto al
	case 53:
		goto ak
	case 57:
		goto aj
	case 58:
		goto C
	case 61:
		goto ai
	case 89:
		goto ah
	case 98:
		goto L
	case 111:
		goto P
	case 112:
		goto N
	case 114:
		q = 25397712
		goto f
	case 118:
		goto ag
	case 128:
		goto af
	case 136:
		goto B
	case 142:
		goto A
	case 185:
		goto K
	case 186:
		goto Q
	case 197:
		goto ad
	case 199:
		goto J
	case 230:
		goto z
	case 252:
		goto y
	case 288:
		goto ac
	case 303:
		goto aq
	case 332:
		goto I
	case 344:
		goto H
	case 346:
		goto G
	case 350:
		goto F
	case 374:
		goto ab
	case 387:
		goto x
	case 401:
		goto v
	case 408:
		goto w
	case 415:
		goto M
	case 417:
		goto aa
	case 418:
		goto u
	case 422:
		goto Z
	case 423:
		goto Y
	case 447:
		goto ar
	case 448:
		goto X
	case 451:
		goto W
	case 470:
		goto V
	case 475:
		goto U
	case 477:
		goto T
	case 489:
		goto S
	case 491:
		goto R
	case 502:
		goto t
	case 508:
		goto ae
	default:
		goto s
	}
h:
	r = 126
	goto i
j:
	s = 0
	m.StepsLeft = c - 1
	Fn11114(m, l0, 179, s, 1)
	b = m.M
	c = m.StepsLeft
	e = s
	goto b
k:
	u = t - 58
	if u != 0 {
		goto as
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+916)))
	w = 6
	o = 1
	if base.B2i32(v&w != w)&base.B2i32(uint32(o) < uint32(int32(uint32(v)>>(uint(o)%32))&3-o)) != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = 8422721
	m.StepsLeft = c - 1
	Fn2623(m, l0, l2, 276, d - -64)
	b = m.M
	c = m.StepsLeft
	e = 0
	goto b
at:
	if n&64 == 0 {
		goto au
	}
av:
	switch f&255 - 63 {
	case 0:
		goto aw
	default:
		e = g
		goto b
	case 4:
		goto ax
	}
as:
	if u != 13 {
		goto at
	}
	if l3 != 0 {
		goto ay
	}
	if n&64 == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = 8524572
	K = 0
	L = m.G0
	h = L - 16
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = l2
	*(*uint8)(unsafe.Add(b, uint32(h)+8)) = uint8(K)
	m.StepsLeft = c - 1
	N = Fn2739(m, l0, h+4, 276, h+12)
	b = m.M
	c = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if 3 <= uint32(O) {
		goto aB
	}
	m.G0 = h + 16
	if N != 0 {
		e = g
		goto b
	}
	e = 0
	goto b
ay:
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = 8524572
	m.StepsLeft = c - 1
	Fn2623(m, l0, l2, 276, d+48)
	b = m.M
	c = m.StepsLeft
	e = 0
	goto b
az:
	J = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if J&256 == 0 {
		e = g
		goto b
	}
	goto aA
aB:
	*(*int32)(unsafe.Add(b, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
au:
	P = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if P&256 == 0 {
		e = g
		goto b
	}
	goto av
ax:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8533813
	x = 16
	U = 0
	V = m.G0
	j = V - x
	m.G0 = j
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = d + x
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = l2
	*(*uint8)(unsafe.Add(b, uint32(j)+8)) = uint8(U)
	m.StepsLeft = c - 1
	W = Fn2739(m, l0, j+4, 276, j+12)
	b = m.M
	c = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(j)+8)))
	if 3 <= uint32(X) {
		goto aC
	}
	m.G0 = j + 16
	e = W
	goto b
aw:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8424367
	Q = 0
	R = m.G0
	i = R - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = l2
	*(*uint8)(unsafe.Add(b, uint32(i)+8)) = uint8(Q)
	m.StepsLeft = c - 1
	S = Fn2739(m, l0, i+4, 276, i+12)
	b = m.M
	c = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if !(3 <= uint32(T)) {
		m.G0 = i + 16
		e = S
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(b, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if n&64 == 0 {
		goto aD
	}
aE:
	y = 255
	z = (f&y - 25) & y
	if uint32(z) <= 81 {
		goto aF
	}
	A = 0
aG:
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = A
	aa = 0
	ab = m.G0
	k = ab - 16
	m.G0 = k
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = d + 80
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = l2
	*(*uint8)(unsafe.Add(b, uint32(k)+8)) = uint8(aa)
	m.StepsLeft = c - 1
	ac = Fn2739(m, l0, k+4, 276, k+12)
	b = m.M
	c = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if 3 <= uint32(ad) {
		goto aH
	}
	m.G0 = k + 16
	if ac != 0 {
		e = g
		goto b
	}
	e = 0
	goto b
aD:
	Y = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if Y&256 == 0 {
		e = g
		goto b
	}
	goto aE
aF:
	Z = *(*int32)(unsafe.Add(b, uint32(z<<2)+uint32(_consts[24])))
	A = Z
	goto aG
aH:
	*(*int32)(unsafe.Add(b, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 8477580
	m.StepsLeft = c - 1
	Fn2623(m, l0, l2, 276, d+112)
	b = m.M
	c = m.StepsLeft
	e = C
	goto b
e:
	D = 255
	E = (f&D - 25) & D
	if uint32(E) <= 81 {
		goto aI
	}
	F = 0
aJ:
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = F
	m.StepsLeft = c - 1
	Fn2623(m, l0, l2, 236, d+96)
	b = m.M
	c = m.StepsLeft
	e = 0
	goto b
aI:
	ae = *(*int32)(unsafe.Add(b, uint32(E<<2)+uint32(_consts[24])))
	F = ae
	goto aJ
}
func Fn2717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, e, V, aG, c, v, aH, d, g, aI, W, X, l, Y, p, Z int32
	var w, aa, x, ab, ac, y, aJ, aK, ad, z, ae, A, B, af, ag, aL int32
	var j, C, D, E, F, ah, ai, G, aM, aj, ak, al, am, n, aN, aO int32
	var an, ao, ap, aP, aq, ar, H, I, as, aQ, at, J, K, L, au, aR int32
	var aS, aT, aU, aV, aW, av, aX, aY, aZ, N, a0, a1, a2, h, a3, a4 int32
	var a5, a6, O, a7, aw, a8, a9, i, ax, ba, ay, bb, bc, az, bd, be int32
	var bf, aA, bg, q, bh, bi, r, P, Q, R, bj, bk, S, bl, bm, f int32
	var bn, aB, bo, bp, o, bq, br, aC, bs, bt, k int32
	var aD, bu, bv, bw, T, U, bx, by, s, t, bz, u, aE, bA int64
	aF = m.G0
	e = aF - 32
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+92)))
	if aG != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return k
n:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+73)) = uint8(bt)
	k = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(a9)+104))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ax == ba {
		goto p
	}
	az = ax
q:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bd+az<<2))) = l2
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = be + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = *(*int64)(unsafe.Add(a, uint32(l0+bf<<5+628)))
	if l2 == 536870925 {
		goto r
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(bh) <= 23 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Q = (0-P)&7 + P
	R = Q + 24
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(bj) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	if Q != 0 {
		f = Q
		goto g
	}
f:
	m.StepsLeft = b - 1
	bk = Fn2611(m, q, 24)
	a = m.M
	b = m.StepsLeft
	S = bk
u:
	if S != 0 {
		f = S
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+73)) = uint8(bm)
	k = 0
	goto a
h:
	k = 0
	goto a
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+92)))
	if a7 == 0 {
		goto o
	}
	aw = 0
	m.StepsLeft = b - 1
	a8 = Fn2726(m, O+60, O, e+4, l2, aw, l3, aw)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto e
	}
	goto h
m:
	c = e + 4
	v = 0
	aH = m.G0
	d = aH - 16
	g = *(*int32)(unsafe.Add(a, uint32(V+60)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+392)))
	if aI != 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = ak << 4
	if ak != 0 {
		goto w
	}
x:
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aP)
	aq = al + g + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aR == 1 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aT == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aV) < 2 {
		goto b
	}
z:
	if l4 != 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if aX&1 == 0 {
		goto B
	}
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	N = Fn3183(m, aZ+240, l2)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	a2 = m.G0
	h = a2 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(a3)
	m.StepsLeft = b - 1
	a4 = Fn2739(m, l0, h+4, 214, h+12)
	a = m.M
	b = m.StepsLeft
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if 3 <= uint32(a5) {
		goto E
	}
	m.G0 = h + 16
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto h
	}
F:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(a6)
	goto e
c:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	goto i
d:
	H = base.I32_wrap_i64(int64(uint64(u) >> 32))
	I = base.I32_wrap_i64(u)
	if I == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1 < uint32(aQ) {
		goto H
	}
	at = 0
I:
	J = I
	K = H
	L = at
	goto c
v:
	W = -2
	X = l2 * -1640531527
	if uint32(X) <= 1 {
		goto J
	}
	l = X & W
K:
	Y = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p == Y {
		J = v
		K = v
		L = Y
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(g)))
	Z = base.I32_wrap_i64(aD) & 255
	w = int32(uint32(l) >> (uint(Z) % 32))
	aa = 2
	x = p + w<<(uint(aa)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	ab = 32 - Z
	ac = p + int32(1)<<(uint(ab)%32)<<(uint(aa)%32) + w<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto L
	}
	if y&-2 != l {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if l2 != aJ {
		goto j
	}
	bv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	u = bv
	goto d
J:
	l = W
	goto K
L:
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	u = bu
	goto d
j:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aK)
	ad = -1
	bw = *(*int64)(unsafe.Add(a, uint32(d)))
	z = p
	ae = w
	A = 1
	B = y
	af = x
	ag = v
	T = aD
	U = bw
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		j = z
		C = d
		s = T
		t = U
		D = 1
		goto k
	}
	if B == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = B | 1
	by = *(*int64)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = aL
	C = d + 8
	s = by
	t = U
	D = 0
k:
	E = (ae + A) & int32(int64(ad<<(uint(ab)%32))^int64(ad))
	F = j + E<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	if j != 0 {
		goto O
	}
	ah = 0
P:
	ai = j + ah<<2 + E<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto Q
	}
	aj = C
R:
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	bz = *(*int64)(unsafe.Add(a, uint32(aj)))
	u = bz
	goto d
N:
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	j = z
	C = d
	s = T
	t = bx
	D = 1
	goto k
O:
	ah = int32(1) << (uint(32-base.I32_wrap_i64(s)&255) % 32)
	goto P
l:
	z = j
	ae = E
	A = A + 1
	B = G
	af = F
	ag = D
	T = s
	U = t
	goto M
Q:
	if G&-2 != l {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if l2 != aM {
		goto l
	}
	aj = d + 8
	goto R
w:
	am = al
	n = g + 8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN == l2 {
		goto T
	}
	ao = 16
	ap = am - ao
	if ap != 0 {
		am = ap
		n = n + ao
		goto S
	}
	goto x
T:
	aO = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	goto i
G:
	as = 0
	J = as
	K = H
	L = as
	goto c
H:
	at = I
	goto I
y:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if aS != 0 {
		goto z
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto a
B:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(av)+33)))
	if aY&64 == 0 {
		goto F
	}
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+73)) = uint8(a1)
	k = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ay = 3
	m.StepsLeft = b - 1
	bb = Fn11094(m, i, 2, ay, ay, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = bc
	goto q
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(aA)+168))
	*(*int32)(unsafe.Add(a, uint32(aA)+168)) = bg + 1
	goto s
g:
	bn = 1030
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bn)
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = aE
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bp = bo & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bp)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bA = int64(uint64(aE) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(bA)
	bq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(bq))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = f + 12
	br = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = br + aC
	k = aC
	goto a
t:
	m.StepsLeft = b - 1
	bi = Fn2612(m, q, 24)
	a = m.M
	b = m.StepsLeft
	S = bi
	goto u
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, d, E, F, r, ak, s, al, am, G, H, I, an, J, K, t int32
	var ao, ap, f, L, N, aq, O, P, u, ar, as, k, Q, R, at, e int32
	var S, T, U, l, n, au, av, o, v, V, W, aw, ax, ay, w, az int32
	var g, X, Y, aA, aB, Z, aa, h, x, aC, ab, aD, aE, aF, aG, aH int32
	var i, aI, aJ, ac, aK, ad, ae, af, p, aL, aM, q, y, z, A, aN int32
	var aO, B, aP, aQ, c, aR, aS, ag, aT, C, aU, j, ah, aV, aW, D int32
	var aX, aY int32
	var aZ, ai int64
	aj = m.G0
	d = aj - 16
	m.G0 = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	F = int32(uint32(E)>>1) & 3
	if F == 2 {
		goto e
	}
	if l3 != 0 {
		goto k
	}
	r = 0
l:
	ak = r | E&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(ak)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if s == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+916)))
	am = al&249 | r
	*(*uint8)(unsafe.Add(a, uint32(s)+916)) = uint8(am)
e:
	G = l0 + 948
	H = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if H != 0 {
		goto m
	}
	t = 0
	m.StepsLeft = b - 1
	ao = Fn3324(m, G, d+15, t)
	a = m.M
	b = m.StepsLeft
	if ao == t {
		j = t
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	f = ap
n:
	if f != 101 {
		k = f
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if L != 0 {
		goto o
	}
	u = 0
	m.StepsLeft = b - 1
	ar = Fn3324(m, G, d+15, u)
	a = m.M
	b = m.StepsLeft
	if ar == u {
		j = u
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	k = as
f:
	Q = base.B2i32(f == 101)
	if uint32((k-56)&255) < 16 {
		goto g
	}
	R = k & 255
	if uint32(R-73) < 6 {
		goto g
	}
	if R != 17 {
		goto p
	}
g:
	at = m.G0
	e = at - 32
	m.G0 = e
	S = l0 + 624
	T = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = T << 5
	l = S + U
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((n-17)&255) <= 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aB = Fn3364(m, n&255)
	a = m.M
	b = m.StepsLeft
	Z = n
	aa = U
	h = aB
r:
	x = *(*int32)(unsafe.Add(a, uint32(l0+aa+628)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if aD&1 == 0 {
		goto s
	}
t:
	if h == 536871040 {
		goto u
	}
	if h != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432773
	m.StepsLeft = b - 1
	aF = Fn2688(m, l0, x, 171, e)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto c
	}
	i = 536870925
d:
	m.G0 = e + 32
	if i == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ae = aI
	af = i
w:
	aZ = *(*int64)(unsafe.Add(a, uint32(l0+ae<<5+628)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(aL) <= 27 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = (0-y)&7 + y
	A = z + 28
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(aN) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	if z != 0 {
		c = z
		goto j
	}
i:
	m.StepsLeft = b - 1
	aO = Fn2611(m, p, 28)
	a = m.M
	b = m.StepsLeft
	B = aO
y:
	if B != 0 {
		c = B
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+73)) = uint8(aQ)
	j = 0
a:
	ah = F << 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	aW = ah | aV&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(aW)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if D != 0 {
		goto z
	}
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
k:
	r = 2
	goto l
m:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = H - I
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = (an + I) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(K)
	f = K
	goto n
o:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L - N
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	O = (aq + N) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(P)
	k = P
	goto f
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aJ + ac
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = (aK - ac) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ad
	ae = ad
	af = 0
	goto w
B:
	m.StepsLeft = b - 1
	Fn10874(m, v, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&-268435456 == 268435456 {
		goto C
	}
	w = o & -268238848
	if w != 537001984 {
		goto D
	}
	g = 2
b:
	if g != av-au {
		goto E
	}
	X = n
F:
	Y = T << 5
	aA = *(*int32)(unsafe.Add(a, uint32(S+Y)+16))
	Z = X
	aa = Y
	h = aA
	goto r
C:
	v = o & 268435455
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+276))
	if uint32(W) <= uint32(v) {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(V)+272))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g = ay
	goto b
G:
	g = 3
	goto b
D:
	if w == 536936448 {
		g = 1
		goto b
	}
	if w != 536870912 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(o&65535*12)+uint32(_consts[25])))
	g = az
	goto b
E:
	X = 126
	goto F
c:
	i = 0
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8482065
	m.StepsLeft = b - 1
	aH = Fn2688(m, l0, x, 171, e+16)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		i = 536871040
		goto d
	}
	goto c
h:
	m.StepsLeft = b - 1
	aG = Fn2679(m, l0, h, x, Q, Z&255)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto c
	}
	i = h
	goto d
s:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+33)))
	if aE&64 == 0 {
		goto h
	}
	goto t
v:
	j = 0
	goto a
j:
	aR = 1047
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aR)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+17)) = ai
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ag = aS & -8
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ag)
	if l2 != 0 {
		goto H
	}
I:
	C = 0
	m.StepsLeft = b - 1
	aU = Fn2683(m, l0, c, l1, C, Q, af, C, base.B2i32(f == 101), l3, C)
	a = m.M
	b = m.StepsLeft
	j = aU
	goto a
x:
	m.StepsLeft = b - 1
	aM = Fn2612(m, p, 28)
	a = m.M
	b = m.StepsLeft
	B = aM
	goto y
H:
	aT = ag | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aT)
	goto I
z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+916)))
	aY = aX&249 | ah
	*(*uint8)(unsafe.Add(a, uint32(D)+916)) = uint8(aY)
	goto A
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, w, x, y, I, z, J, A, l, K, B, n, h, L, N int32
	var i, o, p, q, O, P, r, Q, R, e, S, f, T, U, V, C int32
	var W, X, Y, D, Z, aa, ab, ac, ad, ae, j, af, ag, k, s, t int32
	var u, ah, ai, v, aj, ak, c, al, am, an, ao, g int32
	var ap, E, aq, ar, F, as, at, G int64
	H = m.G0
	d = H - 32
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = l0 + w<<5
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+624)))
	if uint32((y-17)&255) <= 1 {
		goto f
	}
	z = (y - 25) & 255
	if uint32(z) <= 81 {
		goto g
	}
	A = 0
h:
	l = A
i:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if K == 1109 {
		goto j
	}
	n = l0 + 628
	ap = *(*int64)(unsafe.Add(a, uint32(n+w<<5)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(L) <= 23 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = (0-o)&7 + o
	q = p + 24
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(O) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	if p != 0 {
		e = p
		goto c
	}
b:
	m.StepsLeft = b - 1
	P = Fn2611(m, h, 24)
	a = m.M
	b = m.StepsLeft
	r = P
l:
	if r != 0 {
		e = r
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+73)) = uint8(R)
	g = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
f:
	I = *(*int32)(unsafe.Add(a, uint32(x+624)+16))
	l = I
	goto i
g:
	J = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[26])))
	A = J
	goto h
j:
	B = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 177, B, 1)
	a = m.M
	b = m.StepsLeft
	g = B
	goto a
c:
	S = 1032
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(S)
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ap
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	U = T & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = *(*int64)(unsafe.Add(a, uint32(n+V<<5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(C)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if W != C {
		goto m
	}
	F = E
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	af = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(af) <= 23 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = (0-s)&7 + s
	u = t + 24
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(ah) < uint32(u))|base.B2i32(uint32(u) < uint32(s)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	if t != 0 {
		c = t
		goto e
	}
d:
	m.StepsLeft = b - 1
	ai = Fn2611(m, j, 24)
	a = m.M
	b = m.StepsLeft
	v = ai
p:
	if v != 0 {
		c = v
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+73)) = uint8(ak)
	c = 0
e:
	if l2 != 0 {
		goto q
	}
	if c == 0 {
		g = f
		goto a
	}
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	am = 1017
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(am)
	G = at
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ao = an & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = G | F&-4294967296
	g = c
	goto a
k:
	m.StepsLeft = b - 1
	N = Fn2612(m, h, 24)
	a = m.M
	b = m.StepsLeft
	r = N
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+160))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	aq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aq
	m.StepsLeft = b - 1
	ad = Fn3150(m, Y, X, l, 1, Z, ab, d)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		g = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ar = *(*int64)(unsafe.Add(a, uint32(n+ae<<5)))
	F = ar
	goto n
o:
	m.StepsLeft = b - 1
	ag = Fn2612(m, j, 24)
	a = m.M
	b = m.StepsLeft
	v = ag
	goto p
q:
	if c == 0 {
		g = f
		goto a
	}
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	al = 1021
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(al)
	G = as
	goto r
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, e, n, o, Z, p, q, aa, r, ab, ac, s, t, ad, u int32
	var f, v, w, g, x, y, z, A, ae, B, af, C, D, ag, ah, h int32
	var ai, i, aj, E, F, ak, G, H, al, I, am, an, J, K, ao, L int32
	var N, O, ap, aq, P, Q, ar, R, j, k, S, as, l, T, U, V int32
	var W, at, au, X, d int32
	Y = m.G0
	c = Y - 16
	m.G0 = c
	e = l0 + 936
	n = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if n != 0 {
		goto d
	}
	q = c + 12
	m.StepsLeft = b - 1
	aa = Fn3341(m, e, q, 1)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto b
	}
	r = q
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ab == 16 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	s = 1
	t = ac + s
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = t
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	u = (ad - s) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = u
	f = l0 + 624
	v = l0 + 756
	w = l0 + 752
	g = t
	x = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
	A = c + 13
	m.StepsLeft = b - 1
	ae = Fn3341(m, e, A, 1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto b
	}
	B = A
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af == 9 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + h
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = (ai - h) & 3
	i = 0
	m.StepsLeft = b - 1
	aj = Fn2781(m, l0, i, l1, h, l3)
	a = m.M
	b = m.StepsLeft
	if aj == i {
		d = i
		goto a
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if E != 0 {
		goto k
	}
	H = c + 14
	m.StepsLeft = b - 1
	al = Fn3341(m, e, H, 1)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto b
	}
	I = H
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am != 3 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if N != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ap = Fn3341(m, e, c+11, 1)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	P = 1
	Q = aq + P
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = (ar - P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = R
	j = Q
	k = R
	S = c + 11
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if as != 16 {
		g = j
		x = k
		goto f
	}
	l = j
	T = k
q:
	if l != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	at = Fn3341(m, e, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto s
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	X = au
t:
	if X&255 == 16 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
s:
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	d = 0
	goto a
d:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = n - o
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p = (Z + o) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = p
	r = l0 + p<<5 + 624
	goto e
c:
	d = 1
	goto a
g:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g - y
	z = (x + y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = z
	B = f + z<<5
	goto h
i:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	D = 0
	m.StepsLeft = b - 1
	ag = Fn2781(m, l0, D, l1, C, l3)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto j
	}
	d = D
	goto a
k:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E - F
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	G = (ak + F) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = G
	I = f + G<<5
	goto l
m:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	J = 1
	K = an + J
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = (ao - J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = L
	l = K
	T = L
	goto q
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j = N
	k = O
	S = f + (O+1)&3<<5
	goto p
o:
	d = 0
	goto a
r:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = l - U
	V = (T + U) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+V<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(W)
	X = W
	goto t
}
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, ae, o, af, ag, f, G, ah, ai, aj, d, ak, al, H int32
	var I, i, h, e, k, am, l, an, n, ao, p, ap, q, J, r, y int32
	var K, L, s, z, aq, A, t, B, C, j, N, ar, O, as, at, D int32
	var P, Q, R, S, T, au, av, U, V, u, W, X, aw, ax, ay, az int32
	var Y, aA, aB, aC, Z, aD, aE, g, aF, E, aa, v, w, aG, aH, ab int32
	var aI, F, aJ, x, aK int32
	_ = aq
	ac = m.G0
	c = ac - 96
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn3183(m, ad+240, ae)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	I = d + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	i = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(i)+532))
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(h) < uint32(e) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G0
	x = aJ - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	m.StepsLeft = b - 1
	aK = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = aK
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+73)) = uint8(ag)
	goto b
a:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 20 <= uint32(G) {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn2623(m, l0, ah, ai, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+73)) = uint8(al)
	goto a
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(N) <= uint32(j) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	O = ar + j
	as = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = *(*int32)(unsafe.Add(a, uint32(as+j<<2)))
	D = f - at
	if j != 0 {
		goto m
	}
	S = 1073741823
	if uint32(D-S) < 3221225472 {
		u = S
		goto d
	}
	T = 1073741823
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	U = av + D
	if uint32(T) <= uint32(U) {
		goto n
	}
	V = U
o:
	u = V
d:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	W = c + 85
	m.StepsLeft = b - 1
	Fn11121(m, W, 8406691, c - -64, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	X = c + 74
	m.StepsLeft = b - 1
	Fn11121(m, X, 8406691, c+48, 10, 11)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l6)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	m.StepsLeft = b - 1
	az = Fn1116(m, d, ay, ax, O, u, aw, c+32)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != 0 {
		goto q
	}
	F = E
r:
	if F != I {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, p, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, n, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, l, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(k+h<<2)))
	if uint32(am) <= uint32(f) {
		goto y
	}
	q = H
z:
	J = e - 2
	if uint32(J) <= uint32(q) {
		goto A
	}
	r = q
	y = J
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = int32(uint32(y-r)>>(uint(K)%32)) + r
	s = L + K
	if uint32(e) <= uint32(s) {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+s<<2)))
	aq = base.B2i32(uint32(f) < uint32(z))
	if uint32(f) < uint32(z) {
		goto C
	}
	A = y
D:
	if uint32(f) < uint32(z) {
		goto E
	}
	t = s
F:
	if uint32(t) < uint32(A) {
		r = t
		y = A
		goto B
	}
	B = t
G:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = B
	C = B
e:
	j = C
	goto c
y:
	l = h + 1
	if uint32(e) <= uint32(l) {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(f) < uint32(an) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = l
	n = h + 2
	if uint32(e) <= uint32(n) {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(f) < uint32(ao) {
		C = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = n
	p = h + 3
	if uint32(e) <= uint32(p) {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+p<<2)))
	if uint32(f) < uint32(ap) {
		C = n
		goto e
	}
	q = p
	goto z
H:
	j = h
	goto c
A:
	B = q
	goto G
C:
	A = L
	goto D
E:
	t = r
	goto F
m:
	P = 1073741823
	Q = D + 1
	if uint32(P) <= uint32(Q) {
		goto I
	}
	R = Q
J:
	u = R
	goto d
I:
	R = P
	goto J
n:
	V = T
	goto o
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 20 <= uint32(Y) {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	aB = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	aC = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	Z = 16
	aD = 0
	aE = m.G0
	g = aE - Z
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c + Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aD)
	m.StepsLeft = b - 1
	Fn2771(m, l0, d, g+4, aB, g+12)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if !(3 <= uint32(aF)) {
		m.G0 = g + 16
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if w != 0 {
		goto L
	}
M:
	ab = v + 4
	if uint32(ab) < uint32(E+aa<<2) {
		v = ab
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	F = aI
	goto r
L:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	if aG&1 != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto O
s:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, d, E, F, r, ak, s, al, am, G, H, I, an, J, K, t int32
	var ao, ap, f, L, N, aq, O, P, u, ar, as, k, Q, R, at, e int32
	var S, T, U, l, n, au, av, o, v, V, W, aw, ax, ay, w, az int32
	var g, X, Y, aA, aB, Z, aa, h, x, aC, ab, aD, aE, aF, aG, aH int32
	var i, aI, aJ, ac, aK, ad, ae, af, p, aL, aM, q, y, z, A, aN int32
	var aO, B, aP, aQ, c, aR, aS, ag, aT, C, aU, j, ah, aV, aW, D int32
	var aX, aY int32
	var aZ, ai int64
	aj = m.G0
	d = aj - 16
	m.G0 = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	F = int32(uint32(E)>>1) & 3
	if F == 2 {
		goto e
	}
	if l3 != 0 {
		goto k
	}
	r = 0
l:
	ak = r | E&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(ak)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if s == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+916)))
	am = al&249 | r
	*(*uint8)(unsafe.Add(a, uint32(s)+916)) = uint8(am)
e:
	G = l0 + 948
	H = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if H != 0 {
		goto m
	}
	t = 0
	m.StepsLeft = b - 1
	ao = Fn3351(m, G, d+15, t)
	a = m.M
	b = m.StepsLeft
	if ao == t {
		j = t
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	f = ap
n:
	if f != 101 {
		k = f
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if L != 0 {
		goto o
	}
	u = 0
	m.StepsLeft = b - 1
	ar = Fn3351(m, G, d+15, u)
	a = m.M
	b = m.StepsLeft
	if ar == u {
		j = u
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	k = as
f:
	Q = base.B2i32(f == 101)
	if uint32((k-56)&255) < 16 {
		goto g
	}
	R = k & 255
	if uint32(R-73) < 6 {
		goto g
	}
	if R != 17 {
		goto p
	}
g:
	at = m.G0
	e = at - 32
	m.G0 = e
	S = l0 + 624
	T = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = T << 5
	l = S + U
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((n-17)&255) <= 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aB = Fn3364(m, n&255)
	a = m.M
	b = m.StepsLeft
	Z = n
	aa = U
	h = aB
r:
	x = *(*int32)(unsafe.Add(a, uint32(l0+aa+628)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if aD&1 == 0 {
		goto s
	}
t:
	if h == 536871040 {
		goto u
	}
	if h != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432773
	m.StepsLeft = b - 1
	aF = Fn2688(m, l0, x, 171, e)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto c
	}
	i = 536870925
d:
	m.G0 = e + 32
	if i == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ae = aI
	af = i
w:
	aZ = *(*int64)(unsafe.Add(a, uint32(l0+ae<<5+628)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(aL) <= 27 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = (0-y)&7 + y
	A = z + 28
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(aN) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	if z != 0 {
		c = z
		goto j
	}
i:
	m.StepsLeft = b - 1
	aO = Fn2611(m, p, 28)
	a = m.M
	b = m.StepsLeft
	B = aO
y:
	if B != 0 {
		c = B
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+73)) = uint8(aQ)
	j = 0
a:
	ah = F << 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	aW = ah | aV&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(aW)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if D != 0 {
		goto z
	}
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
k:
	r = 2
	goto l
m:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = H - I
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = (an + I) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(K)
	f = K
	goto n
o:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L - N
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	O = (aq + N) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(P)
	k = P
	goto f
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aJ + ac
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = (aK - ac) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ad
	ae = ad
	af = 0
	goto w
B:
	m.StepsLeft = b - 1
	Fn10874(m, v, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&-268435456 == 268435456 {
		goto C
	}
	w = o & -268238848
	if w != 537001984 {
		goto D
	}
	g = 2
b:
	if g != av-au {
		goto E
	}
	X = n
F:
	Y = T << 5
	aA = *(*int32)(unsafe.Add(a, uint32(S+Y)+16))
	Z = X
	aa = Y
	h = aA
	goto r
C:
	v = o & 268435455
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+276))
	if uint32(W) <= uint32(v) {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(V)+272))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g = ay
	goto b
G:
	g = 3
	goto b
D:
	if w == 536936448 {
		g = 1
		goto b
	}
	if w != 536870912 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(o&65535*12)+uint32(_consts[25])))
	g = az
	goto b
E:
	X = 126
	goto F
c:
	i = 0
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8482065
	m.StepsLeft = b - 1
	aH = Fn2688(m, l0, x, 171, e+16)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		i = 536871040
		goto d
	}
	goto c
h:
	m.StepsLeft = b - 1
	aG = Fn2679(m, l0, h, x, Q, Z&255)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto c
	}
	i = h
	goto d
s:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+33)))
	if aE&64 == 0 {
		goto h
	}
	goto t
v:
	j = 0
	goto a
j:
	aR = 1047
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aR)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+17)) = ai
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ag = aS & -8
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ag)
	if l2 != 0 {
		goto H
	}
I:
	C = 0
	m.StepsLeft = b - 1
	aU = Fn2868(m, l0, c, l1, C, Q, af, C, base.B2i32(f == 101), l3, C)
	a = m.M
	b = m.StepsLeft
	j = aU
	goto a
x:
	m.StepsLeft = b - 1
	aM = Fn2612(m, p, 28)
	a = m.M
	b = m.StepsLeft
	B = aM
	goto y
H:
	aT = ag | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aT)
	goto I
z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+916)))
	aY = aX&249 | ah
	*(*uint8)(unsafe.Add(a, uint32(D)+916)) = uint8(aY)
	goto A
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, e, n, o, Z, p, q, aa, r, ab, ac, s, t, ad, u int32
	var f, v, w, g, x, y, z, A, ae, B, af, C, D, ag, ah, h int32
	var ai, i, aj, E, F, ak, G, H, al, I, am, an, J, K, ao, L int32
	var N, O, ap, aq, P, Q, ar, R, j, k, S, as, l, T, U, V int32
	var W, at, au, X, d int32
	Y = m.G0
	c = Y - 16
	m.G0 = c
	e = l0 + 936
	n = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if n != 0 {
		goto d
	}
	q = c + 12
	m.StepsLeft = b - 1
	aa = Fn3359(m, e, q, 1)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto b
	}
	r = q
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ab == 16 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	s = 1
	t = ac + s
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = t
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	u = (ad - s) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = u
	f = l0 + 624
	v = l0 + 756
	w = l0 + 752
	g = t
	x = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
	A = c + 13
	m.StepsLeft = b - 1
	ae = Fn3359(m, e, A, 1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto b
	}
	B = A
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af == 9 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + h
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = (ai - h) & 3
	i = 0
	m.StepsLeft = b - 1
	aj = Fn2907(m, l0, i, l1, h, l3)
	a = m.M
	b = m.StepsLeft
	if aj == i {
		d = i
		goto a
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if E != 0 {
		goto k
	}
	H = c + 14
	m.StepsLeft = b - 1
	al = Fn3359(m, e, H, 1)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto b
	}
	I = H
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am != 3 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if N != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ap = Fn3359(m, e, c+11, 1)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	P = 1
	Q = aq + P
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = (ar - P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = R
	j = Q
	k = R
	S = c + 11
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if as != 16 {
		g = j
		x = k
		goto f
	}
	l = j
	T = k
q:
	if l != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	at = Fn3359(m, e, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto s
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	X = au
t:
	if X&255 == 16 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
s:
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	d = 0
	goto a
d:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = n - o
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p = (Z + o) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = p
	r = l0 + p<<5 + 624
	goto e
c:
	d = 1
	goto a
g:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g - y
	z = (x + y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = z
	B = f + z<<5
	goto h
i:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	D = 0
	m.StepsLeft = b - 1
	ag = Fn2907(m, l0, D, l1, C, l3)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto j
	}
	d = D
	goto a
k:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E - F
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	G = (ak + F) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = G
	I = f + G<<5
	goto l
m:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	J = 1
	K = an + J
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = (ao - J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = L
	l = K
	T = L
	goto q
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j = N
	k = O
	S = f + (O+1)&3<<5
	goto p
o:
	d = 0
	goto a
r:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = l - U
	V = (T + U) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+V<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(W)
	X = W
	goto t
}
func Fn2994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, E, F, G, s, H, t, I, J, K, L, N, e, O int32
	var u, f, g, d, v, P, Q, R, w, S, h, T, U, V, W, X int32
	var i, Y, j, x, y, Z, aa, ab, z, ac, ad, ae, k, af, l, A int32
	var ag, ah, ai, B, aj, ak, al, n, am, o, C, an, ao, ap, D, aq int32
	var ar, as, p, at, au, av int32
	switch l1 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if 65536 <= uint32(l1) {
		goto f
	}
	g = l1
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = d + 3
	if v < 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(P-d) <= 2 {
		goto h
	}
	w = v
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = S + d
	T = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(g)
	U = 227
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+d)+1)))
	i = V - X
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(i) <= uint32(Y) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
c:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+74)) = uint8(av)
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = o + 1
	if C < 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == an {
		goto j
	}
	D = C
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 226
	*(*uint8)(unsafe.Add(a, uint32(aq+o))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	p = as - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	at = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(p) <= uint32(at) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p
	m.StepsLeft = b
	return 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = j + 1
	if x < 0 {
		goto b
	}
	y = l0 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == Z {
		goto l
	}
	z = x
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = 226
	*(*uint8)(unsafe.Add(a, uint32(ac+j))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	k = ae - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = k
	af = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(af) < uint32(k) {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = l + 1
	if A < 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == ag {
		goto p
	}
	B = A
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = 226
	*(*uint8)(unsafe.Add(a, uint32(aj+l))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	n = al - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = n
	am = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(n) <= uint32(am) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = n
	m.StepsLeft = b
	return 1
f:
	q = l1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = c + 3
	if r < 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(E-c) <= 2 {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = H + c
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(I)
	J = 65507
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L+c)+1)))
	e = K - N
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = e
	O = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(O) < uint32(e) {
		goto u
	}
v:
	u = 65535
	f = q - u
	if uint32(u) < uint32(f) {
		q = f
		goto r
	}
	g = f
	goto g
s:
	m.StepsLeft = b - 1
	F = Fn11124(m, l0+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = G + 3
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	goto v
h:
	m.StepsLeft = b - 1
	Q = Fn11124(m, l0+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = R + 3
	goto i
l:
	m.StepsLeft = b - 1
	aa = Fn11124(m, y, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = ab + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = k
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn11124(m, y, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = ai + 1
	goto q
j:
	m.StepsLeft = b - 1
	ao = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = ap + 1
	goto k
}
func Fn3043(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, o, p, C, D, E, q, g, F, G, H, I, J, K int32
	var L, h, r, d, s, N, O, t, i, P, Q, R, S, T, U, V int32
	var j, u, e, v, W, X, w, k, Y, Z, aa, ab, ac, ad, ae, l int32
	var x, f, y, af, ag, z, n, ah, ai, aj, ak, al int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if A == 0 {
	} else {
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
		if B == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+248))
			o = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+248)) = o
			if c == o {
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if p != c+44 {
					m.StepsLeft = b - 1
					Fn1062(m, p)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(C))) = D
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if E != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		if q != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
			F = *(*int32)(unsafe.Add(a, uint32(g)+140))
			G = *(*int32)(unsafe.Add(a, uint32(g)+144))
			*(*int32)(unsafe.Add(a, uint32(F+G<<2))) = q
			H = *(*int32)(unsafe.Add(a, uint32(g)+144))
			*(*int32)(unsafe.Add(a, uint32(g)+144)) = H + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
		} else {
		}
		I = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		J = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		*(*int32)(unsafe.Add(a, uint32(I))) = J
	} else {
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if K != 0 {
		L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
		if L == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			r = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+176)) = r
			if h == r {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(h)+12))
				*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
				if d != 0 {
					s = *(*int32)(unsafe.Add(a, uint32(d)+32))
					if s != d+44 {
						m.StepsLeft = b - 1
						Fn1062(m, s)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					N = *(*int32)(unsafe.Add(a, uint32(d)))
					O = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(N))) = O
					m.StepsLeft = b - 1
					Fn1062(m, d)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
		t = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		if t != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			P = *(*int32)(unsafe.Add(a, uint32(i)+140))
			Q = *(*int32)(unsafe.Add(a, uint32(i)+144))
			*(*int32)(unsafe.Add(a, uint32(P+Q<<2))) = t
			R = *(*int32)(unsafe.Add(a, uint32(i)+144))
			*(*int32)(unsafe.Add(a, uint32(i)+144)) = R + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
		} else {
		}
		S = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		*(*int32)(unsafe.Add(a, uint32(S))) = T
	} else {
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if U != 0 {
		V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
		if V == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			u = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = u
			if j == u {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(j)+12))
				*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
				if e != 0 {
					v = *(*int32)(unsafe.Add(a, uint32(e)+32))
					if v != e+44 {
						m.StepsLeft = b - 1
						Fn1062(m, v)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					W = *(*int32)(unsafe.Add(a, uint32(e)))
					X = *(*int32)(unsafe.Add(a, uint32(e)+4))
					*(*int32)(unsafe.Add(a, uint32(W))) = X
					m.StepsLeft = b - 1
					Fn1062(m, e)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
		w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		if w != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			Y = *(*int32)(unsafe.Add(a, uint32(k)+140))
			Z = *(*int32)(unsafe.Add(a, uint32(k)+144))
			*(*int32)(unsafe.Add(a, uint32(Y+Z<<2))) = w
			aa = *(*int32)(unsafe.Add(a, uint32(k)+144))
			*(*int32)(unsafe.Add(a, uint32(k)+144)) = aa + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		} else {
		}
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	} else {
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad != 0 {
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
		if ae == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			x = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
			if l == x {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l)+12))
				*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
				if f != 0 {
					y = *(*int32)(unsafe.Add(a, uint32(f)+32))
					if y != f+44 {
						m.StepsLeft = b - 1
						Fn1062(m, y)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					af = *(*int32)(unsafe.Add(a, uint32(f)))
					ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
					*(*int32)(unsafe.Add(a, uint32(af))) = ag
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, l)
				a = m.M
				b = m.StepsLeft
			}
		}
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if z != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			ah = *(*int32)(unsafe.Add(a, uint32(n)+140))
			ai = *(*int32)(unsafe.Add(a, uint32(n)+144))
			*(*int32)(unsafe.Add(a, uint32(ah+ai<<2))) = z
			aj = *(*int32)(unsafe.Add(a, uint32(n)+144))
			*(*int32)(unsafe.Add(a, uint32(n)+144)) = aj + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		} else {
		}
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(ak))) = al
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, as, g, T, at, au, U, V, av, c, j, k, x, W, y, f int32
	var aw, X, ax, ay, l, e, n, z, az, A, B, aA, aB, aC, aD, aE int32
	var aF, aG, aH, o, C, aI, D, p, Y, q, r, aJ, Z, aa, E, aK int32
	var F, G, aL, aM, aN, aO, aP, aQ, aR, aS, s, H, aT, I, J, aU int32
	var t, u, aV, K, ab, ac, aW, ad, L, N, h, aX, ae, O, aY, af int32
	var P, ag, aZ, ah, ai, a0, aj, d, ak, a1, a2, a3, a4, a5, al, a6 int32
	var a7, a8, a9, Q, am, an, ba, ao, bb, bc, ap, bd, be, R, bf, S int32
	var aq, bg, v, bh, ar, bi, w, bj int32
	var bk, bl int64
	_ = ba
	i = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if i != 0 {
		goto l
	}
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i == av {
		goto n
	}
	ae = i
o:
	O = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = O
	if O == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	af = 12
	P = aY + O*af
	*(*int32)(unsafe.Add(a, uint32(P-4))) = -1
	*(*int32)(unsafe.Add(a, uint32(P-8))) = l3
	*(*int32)(unsafe.Add(a, uint32(P-af))) = l2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ag == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ah = 12
	ai = aZ + ag*ah - ah
r:
	a0 = 153
	aj = ai + 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = d + 5
	if ak < 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(a3-d) <= 4 {
		goto t
	}
	al = ak
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = al
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if a6&1 != 0 {
		goto v
	}
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(a8+d))) = uint8(a0)
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if Q != -1 {
		goto x
	}
	an = 0
y:
	*(*int32)(unsafe.Add(a, uint32(d+a9)+1)) = an
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	ba = 25498184
	ao = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	if 0 <= ao {
		ap = ao
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+d)+1)))
	ap = bc + 2
z:
	bd = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	R = bd + (be - ap)
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = R
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(bf) < uint32(R) {
		goto A
	}
B:
	S = 1
g:
	m.StepsLeft = b
	return S
q:
	ar = 0
	bi = m.G0
	w = bi - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	m.StepsLeft = b - 1
	bj = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bj
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aq = 0
	bg = m.G0
	v = bg - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	m.StepsLeft = b - 1
	bh = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bh
	base.Wasm_trap_unreachable()
	for {
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = as
	T = i * 12
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if l2 == at {
		goto D
	}
E:
	U = 12
	V = T - U
	if V != 0 {
		g = g + U
		T = V
		goto C
	}
	goto m
D:
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au == l3 {
		ai = g
		goto r
	}
	goto E
n:
	c = l0 + 124
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == l0+140 {
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto G
	}
	if uint32(k) <= 89478485 {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&1 != 0 {
		goto I
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+74)) = uint8(ay)
	h = 0
a:
	if h == 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ae = aX
	goto o
b:
	e = l * 12
	m.StepsLeft = b - 1
	n = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if l0+140 == j {
		goto K
	}
	if n == 0 {
		goto L
	}
	I = j
	J = n
M:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 0 {
		goto N
	}
	t = J
	u = I
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aV
	bl = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bl
	K = 12
	ab = u + K
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ab) < uint32(ac+aW*K) {
		t = t + K
		u = ab
		goto O
	}
	ad = ac
P:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	L = J
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	N = 1
i:
	h = N
	goto a
F:
	l = 5
	goto b
G:
	l = 1
	goto b
H:
	x = 1
	W = k * 24
	l = k<<(uint(x)%32) | base.B2i32(11 < uint32(x<<(uint(0-base.I32_clz(W-x))%32)-W))
	goto b
I:
	f = y & -2
	if f != 0 {
		goto Q
	}
R:
	h = 0
	goto a
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+160))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = aw + X
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = ax - X
	goto R
K:
	if n == 0 {
		goto S
	}
	D = j
	p = n
T:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y == 0 {
		L = p
		goto h
	}
	q = p
	r = D
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aJ
	bk = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bk
	Z = 12
	aa = r + Z
	if uint32(aa) < uint32(D+Y*12) {
		q = q + Z
		r = aa
		goto U
	}
	L = p
	goto h
S:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&1 == 0 {
		goto V
	}
	A = 0
	B = z & -2
	aA = *(*int32)(unsafe.Add(a, uint32(B)+112))
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+968))
	if aE != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aA+832)
	a = m.M
	b = m.StepsLeft
	switch A {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+73)) = uint8(az)
	h = 0
	goto a
Z:
	if C == 0 {
		N = A
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = aI
	p = C
	goto T
j:
	goto Z
c:
	C = 0
	goto j
d:
	if o != 0 {
		C = o
		goto j
	}
	if B == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, B)
	a = m.M
	b = m.StepsLeft
	goto c
W:
	m.StepsLeft = b - 1
	aH = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	o = aH
	goto d
Y:
	m.StepsLeft = b - 1
	aG = Fn1064(m, A, e)
	a = m.M
	b = m.StepsLeft
	o = aG
	goto d
X:
	m.StepsLeft = b - 1
	aF = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	o = aF
	goto d
L:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&1 == 0 {
		goto aa
	}
	F = 0
	G = E & -2
	aL = *(*int32)(unsafe.Add(a, uint32(G)+112))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+968))
	if aP != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, aL+832)
	a = m.M
	b = m.StepsLeft
	switch F {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+73)) = uint8(aK)
	h = 0
	goto a
ae:
	if H == 0 {
		N = F
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = aT
	J = H
	goto M
k:
	goto ae
e:
	H = 0
	goto k
f:
	if s != 0 {
		H = s
		goto k
	}
	if G == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, G)
	a = m.M
	b = m.StepsLeft
	goto e
ab:
	m.StepsLeft = b - 1
	aS = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	s = aS
	goto f
ad:
	m.StepsLeft = b - 1
	aR = Fn1064(m, F, e)
	a = m.M
	b = m.StepsLeft
	s = aR
	goto f
ac:
	m.StepsLeft = b - 1
	aQ = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	s = aQ
	goto f
N:
	ad = I
	goto P
J:
	m.StepsLeft = b
	return 0
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+74)) = uint8(a2)
	S = 0
	goto g
t:
	m.StepsLeft = b - 1
	a4 = Fn2959(m, l1+12, 5)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		al = a5 + 5
		goto u
	}
	S = 0
	goto g
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	*(*int32)(unsafe.Add(a, uint32(l1)+300)) = a7 + 1
	goto w
af:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
x:
	am = Q - d
	if base.B2i32(am < Q) != base.B2i32(0 < d) {
		goto af
	}
	an = am
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = R
	goto B
}
func Fn3193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, U, e, q, A, V, W, X, B, Y, Z, aa, r, ab, ac int32
	var f, ad, s, C, ae, af, ag, D, ah, ai, E, aj, F, c, G, j int32
	var l, ak, al, am, an, H, ao, ap, aq, t, ar, as, at, au, I, av int32
	var aw, ax, u, ay, d, az, k, aA, n, J, aB, aC, aD, aE, aF, K int32
	var v, aG, aH, aI, L, N, aJ, w, o, aK, aL, x, aM, y, O, aN int32
	var h, z, P, aO, aP, aQ, aR, aS, Q, aT, aU, R, S, aV, g, p int32
	var aW, aX int32
	i = 0
	m.StepsLeft = b - 1
	T = Fn3192(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if T == i {
		g = i
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = q + 1
	if A < 0 {
		p = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q == V {
		goto h
	}
	B = A
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = 228
	*(*uint8)(unsafe.Add(a, uint32(Y+q))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(e)+184))
	r = aa + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(r) <= uint32(ab) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = r
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ad = Fn3016(m, f)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		g = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = s + 1
	if C < 0 {
		p = f
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s == ae {
		goto j
	}
	D = C
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = 89
	*(*uint8)(unsafe.Add(a, uint32(ah+s))) = uint8(ai)
	E = *(*int32)(unsafe.Add(a, uint32(f)+184))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(E) <= uint32(aj) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(4 <= uint32(F-3))&base.B2i32(F != 9) != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = c + 12
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = j + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak == 0 {
		goto l
	}
	if l < 0 {
		p = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == as {
		goto m
	}
	I = l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = 228
	*(*uint8)(unsafe.Add(a, uint32(av+j))) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+184))
	u = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = u
	ay = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(u) <= uint32(ay) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = u
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az != 0 {
		goto o
	}
	k = 90
p:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	J = n + 5
	if J < 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aD-n) <= 4 {
		goto r
	}
	K = J
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	v = k << 3
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[31]))))
	if aG&1 != 0 {
		goto t
	}
u:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = aI + n
	*(*int32)(unsafe.Add(a, uint32(L)+1)) = aA
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(k)
	N = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[32]))))
	if 0 <= N {
		o = N
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+n)+1)))
	if 3 <= uint32(k-131) {
		goto v
	}
	o = w + 3
d:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+184))
	x = aK + (aL - o)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = x
	aM = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(aM) < uint32(x) {
		goto w
	}
x:
	y = 1
g:
	if y == 0 {
		g = i
		goto a
	}
	O = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aN != O {
		g = O
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	P = z + 1
	if P < 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z == aQ {
		goto z
	}
	Q = P
A:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = 231
	*(*uint8)(unsafe.Add(a, uint32(aT+z))) = uint8(aU)
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(h)+184))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(S) <= uint32(aV) {
		g = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = S
	g = R
a:
	m.StepsLeft = b
	return g
b:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+74)) = uint8(aX)
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	W = Fn11124(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		g = i
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = X + 1
	goto i
j:
	m.StepsLeft = b - 1
	af = Fn11124(m, f+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		g = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = ag + 1
	goto k
l:
	if l < 0 {
		p = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == al {
		goto B
	}
	H = l
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = 229
	*(*uint8)(unsafe.Add(a, uint32(ao+j))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+184))
	t = aq + 2
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = t
	ar = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(t) <= uint32(ar) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = t
	goto c
B:
	m.StepsLeft = b - 1
	am = Fn11124(m, G, 1, 128)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		g = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = an + 1
	goto C
m:
	m.StepsLeft = b - 1
	at = Fn11124(m, G, 1, 128)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		g = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = au + 1
	goto n
o:
	k = 76
	goto p
q:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+74)) = uint8(aC)
	y = 0
	goto g
r:
	m.StepsLeft = b - 1
	aE = Fn2959(m, d+12, 5)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
		K = aF + 5
		goto s
	}
	y = 0
	goto g
t:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = aH + 1
	goto u
v:
	if k == 227 {
		o = w
		goto d
	}
	o = w + 2
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = x
	goto x
y:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+74)) = uint8(aP)
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	aR = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		g = 0
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Q = aS + 1
	goto A
}
func Fn3254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, c, s, t, u, v, l, V, n, o, h, g, W int32
	var w, p, x, y, z, X, i, j, q, A, B, d, e, C, D, r int32
	var Y, E, F, G, f, Z, H, aa, I, k, J, K, L, N, ab, ac int32
	var ad, O, P, Q, ae, af, ag, ah int32
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+548)))
	if R == 1 {
		goto d
	}
e:
	m.StepsLeft = b
	return 1
f:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+73)) = uint8(ah)
	m.StepsLeft = b
	return 0
d:
	if 65536 <= uint32(l1+32768) {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+528)))
	if T == 0 {
		goto i
	}
j:
	c = l0 + 4
	s = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if l1 < s {
		goto k
	}
	t = s
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if l1 < u {
		goto m
	}
	v = l1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = v
	l = int32(uint32(l1)>>15)&65536 + l1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if l < V {
		goto c
	}
	n = l + 32
	o = int32(uint32(n) >> 5)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(o) <= uint32(h) {
		goto o
	}
	g = o - h
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(W-h) < uint32(g) {
		goto p
	}
	H = h
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 2
	k = aa + H<<(uint(I)%32)
	J = k + g<<(uint(I)%32)
	K = k + 4
	if uint32(K) < uint32(J) {
		goto r
	}
	L = K
s:
	N = (L+(k^-1))&-4 + 4
	if N != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = n & -32
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab + g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+528)))
	if ac == 0 {
		goto f
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ad + int32(uint32(l)>>3)&536870908
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = int32(1) << (uint(l1) % 32)
	if P&Q != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = int32(int64(Q) | int64(P))
	goto e
h:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+548)) = uint8(S)
	m.StepsLeft = b
	return 1
i:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+528)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 549755813888
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	goto j
k:
	t = l1
	goto l
m:
	v = u
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = n & -32
	goto c
p:
	if g != 1 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == l0+16 {
		d = i
		e = 256
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		d = i
		e = 1
		goto b
	}
	if 268435455 < uint32(j) {
		f = 0
		goto a
	}
	q = 1
	A = 3
	B = j << (uint(A) % 32)
	d = i
	e = j<<(uint(q)%32) | base.B2i32(uint32(A) < uint32(q<<(uint(0-base.I32_clz(B-q))%32)-B))
b:
	C = e << 2
	if l0+16 == d {
		goto x
	}
	F = 0
	m.StepsLeft = b - 1
	G = Fn1064(m, d, C)
	a = m.M
	b = m.StepsLeft
	if G == F {
		f = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = G
y:
	f = 1
a:
	if f == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Z
	goto q
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = w + g
	if base.B2i32(uint32(p) < uint32(w))|base.B2i32(268435455 < uint32(p)) != 0 {
		f = 0
		goto a
	}
	x = 0
	y = 2
	z = (x - base.I32_clz(p<<(uint(y)%32)-1)) & 31
	if uint32(z) < uint32(y) {
		f = x
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	d = X
	e = int32(uint32(int32(1)<<(uint(z)%32)) >> 2)
	goto b
x:
	D = 0
	m.StepsLeft = b - 1
	r = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	if r == D {
		f = D
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = Y << 2
	if E != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto y
z:
	base.MemoryCopy(m, r, d, E)
	goto A
r:
	L = J
	goto s
t:
	base.MemoryFill(m, k, int32(0), N)
	goto u
v:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+548)) = uint8(ae)
	m.StepsLeft = b
	return 1
}
func Fn3408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var am uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, bp, bq, O, an, br, g, bs, bt, bu, bv, bw, dM, bx, ao, ap int32
	var by, dN, dO, bz, aq, u, ar, q, as, dP, bA, P, bB, bC, dQ, dR int32
	var bD, bE, Q, bF, bG, bH, B, bI, bJ, dS, bK, dT, at, au, bL, R int32
	var v, bM, dU, bN, bO, C, bP, dV, i, bQ, bR, dW, bS, av, aw, ax int32
	var S, T, D, bT, dX, ay, az, aA, dY, bU, dZ, bV, bW, bX, d0, n int32
	var bY, aB, U, bZ, d1, b0, b1, V, d2, b2, b3, b4, b5, aC, aD, aE int32
	var b6, aF, d3, aG, W, d4, aH, aI, d5, d6, d7, b7, d8, s, d9, b8 int32
	var c, ea, eb, ec, ed, ee, ef, eg, eh, ei, b9, ca, ej, cb, cc, E int32
	var cd, ek, j, ce, cf, el, cg, aJ, aK, aL, X, Y, F, ch, em, aM int32
	var aN, aO, en, ci, eo, cj, ck, cl, cm, w, p, cn, ep, co, cp, G int32
	var k, cq, cr, eq, cs, aP, aQ, aR, Z, aa, H, ct, er, aS, aT, aU int32
	var es, cu, et, cv, cw, cx, cy, cz, eu, cA, cB, I, cC, ev, h, ew int32
	var cD, cE, ex, cF, aV, aW, aX, ab, ac, J, cG, ey, aY, aZ, a0, ez int32
	var cH, eA, cI, cJ, cK, eB, o, cL, a1, ad, cM, eC, cN, cO, ae, eD int32
	var cP, cQ, cR, cS, a2, a3, a4, cT, a5, eE, a6, af, eF, a7, a8, eG int32
	var cU, eH, t, eI, cV, d, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, cW int32
	var cX, eS, cY, cZ, K, l, c0, c1, eT, c2, a9, ba, bb, ag, ah, L int32
	var c3, eU, bc, bd, be, eV, c4, eW, c5, c6, c7, c8, c9, da, db, dc int32
	var eX, dd, bf, bg, de, eY, eZ, df, bh, x, bi, r, bj, e0, dg, ai int32
	var dh, di, e1, e2, dj, dk, aj, dl, dm, dn, N, do, dp, e3, dq, e4 int32
	var bk, dr, y, ds, e5, dt, du, e6, e7, dv, e8, e9, dw, fa, fb, fc int32
	var fd, bl, fe, ff, dx, fg, dy, fh, dz, dA, fi, fj, dB, fk, fl, dC int32
	var fm, fn, fo, fp, bm, fq, fr, dD, fs, z, A, dE, dF, dG, dH, ak int32
	var ft, bn, dI, fu, dJ, fv, fw, fx, dK, fy, fz, dL, fA, al, fB int32
	var e, f int64
	_, _, _, _, _, _, _, _, _ = d4, eF, fe, fg, fq, fs, fu, fv, fz
	bo = 16
	if uint32(l1) <= uint32(bo) {
		goto r
	}
	bp = l1
s:
	bq = bp + 15
	O = bq & -16
	if O != 0 {
		goto t
	}
	an = 0
u:
	br = 5
	if uint32(br) <= uint32(an) {
		goto v
	}
	g = 0
w:
	bs = 7
	if uint32(g) < 32 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(g)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fA = m.G0
	al = fA - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(al))) = dI
	m.StepsLeft = b - 1
	fB = Fn10873(m, 8584077, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = fB
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b
	return dL
r:
	bp = bo
	goto s
t:
	an = 32 - base.I32_clz(O-1)
	goto u
v:
	g = an - br
	goto w
i:
	if au == 0 {
		goto z
	}
	z = au
A:
	A = z & -16384
	dE = A | int32(uint32(z)>>7)&124
	dF = 1
	dG = 4
	dH = int32(uint32(z) >> (uint(dG) % 32))
	ak = dF << (uint(dH) % 32)
	ft = *(*int32)(unsafe.Add(a, uint32(dE)+128))
	*(*int32)(unsafe.Add(a, uint32(dE)+128)) = int32(int64(ak) | int64(ft))
	bn = dH&1023 + int32(uint32(bq)>>(uint(dG)%32)) - dF
	dI = int32(uint32(bn) >> 5)
	if 1024 <= uint32(bn) {
		goto y
	}
	fu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(A+dI<<2)+256)), base.Ui32(int32(1)<<(uint(bn)%32))))
	if l2 == 0 {
		goto c
	}
	dJ = int32(uint32(z)>>9) & 31
	fv = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(A+dJ<<2)+384)), base.Ui32(ak)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+512)))
	if fw == 0 {
		goto B
	}
C:
	if l3 == 0 {
		goto c
	}
	dK = A + dJ<<2
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dK)))))
	if fy&ak != 0 {
		goto c
	}
	fz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dK))), base.Ui32(ak)))
c:
	dL = z
	goto h
D:
	m.StepsLeft = b - 1
	Fn10874(m, bI, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn10874(m, u, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bt = -1
	bu = bt << (uint(g) % 32)
	if l2 != 0 {
		goto J
	}
	bv = 96
K:
	bw = l0 + bv
	dM = *(*int32)(unsafe.Add(a, uint32(bw)+68))
	bx = bu & dM
	if bx != 0 {
		goto L
	}
	ao = -1
M:
	if uint32(bs) < uint32(ao) {
		goto N
	}
	ap = ao
O:
	if l2|base.B2i32(ap != -1) == 0 {
		goto P
	}
	u = ap
	ar = bw
Q:
	if u == -1 {
		goto R
	}
	if 17 <= uint32(u) {
		goto I
	}
	q = *(*int32)(unsafe.Add(a, uint32(ar+u<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if dP == 1 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O + as
	m.StepsLeft = b - 1
	Fn3415(m, ar, q, u)
	a = m.M
	b = m.StepsLeft
	at = as
j:
	au = at
	goto i
J:
	bv = 24
	goto K
L:
	ao = base.I32_ctz(bx)
	goto M
N:
	ap = bt
	goto O
P:
	by = 0
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if dN != 1 {
		at = by
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bz = dO & bu
	if bz != 0 {
		goto U
	}
	aq = -1
V:
	if uint32(bs) < uint32(aq) {
		at = by
		goto j
	}
	u = aq
	ar = l0 + 24
	goto Q
U:
	aq = base.I32_ctz(bz)
	goto V
R:
	au = 0
	goto i
S:
	bA = as + 4095
	P = bA & -4096
	if P == 0 {
		goto H
	}
	bB = q & -4096
	if bB == P {
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, _consts[34]))
	dQ = base.I32_rem_u_s(P, bC)
	if dQ != 0 {
		goto F
	}
	dR = base.I32_rem_u_s(bB-P, bC)
	if dR != 0 {
		goto E
	}
	bD = q & -1048576
	bE = 12
	Q = int32(uint32(bA-bD) >> (uint(bE) % 32))
	bF = int32(uint32(q)>>(uint(bE)%32)) & 255
	if Q != bF {
		goto W
	}
X:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(dT)
	goto T
W:
	bG = 256
	if uint32(Q) <= uint32(bG) {
		goto Y
	}
	bH = Q
Z:
	B = Q
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(uint32(B) >> 5)
	if B == bH {
		goto D
	}
	bJ = bD + 160 + bI<<2
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dS & base.I32_rotl(int32(-2), B)
	bK = B + 1
	if bF != bK {
		B = bK
		goto aa
	}
	goto X
Y:
	bH = bG
	goto Z
z:
	if l2 == 0 {
		goto ab
	}
	cm = 7
	w = l0 + 16
	p = l0 + 24
	if uint32(g) < 32 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(g)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if y == 0 {
		dL = 0
		goto h
	}
	z = y
	goto A
k:
	fh = m.G1
	dz = 40
	*(*int32)(unsafe.Add(a, uint32(fh+dz))) = dy
	dA = 8530256
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi+dz)))
	m.StepsLeft = b - 1
	dB = Fn927(m, fj)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, _consts[35]))
	if fk < 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	fl = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dC = fl
af:
	fm = *(*int32)(unsafe.Add(a, _consts[36]))
	fn = *(*int32)(unsafe.Add(a, _consts[37]))
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if fo == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	fp = Fn1018(m, dA)
	a = m.M
	b = m.StepsLeft
	bm = 25925896
	m.StepsLeft = b - 1
	fq = Fn985(m, dA, fp, 1, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bm)
	a = m.M
	b = m.StepsLeft
ag:
	m.StepsLeft = b - 1
	fr = Fn1018(m, dB)
	a = m.M
	b = m.StepsLeft
	dD = 25925896
	m.StepsLeft = b - 1
	fs = Fn985(m, dB, fr, 1, dD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = fn
	*(*int32)(unsafe.Add(a, _consts[36])) = fm
	if base.B2i32(dC == 0) == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e5 = m.G1
	dt = 40
	*(*int32)(unsafe.Add(a, uint32(e5+dt))) = ds
	du = 8530192
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+dt)))
	m.StepsLeft = b - 1
	dv = Fn927(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e8 < 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	e9 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dw = e9
ak:
	fa = *(*int32)(unsafe.Add(a, _consts[36]))
	fb = *(*int32)(unsafe.Add(a, _consts[37]))
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if fc == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	fd = Fn1018(m, du)
	a = m.M
	b = m.StepsLeft
	bl = 25925896
	m.StepsLeft = b - 1
	fe = Fn985(m, du, fd, 1, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bl)
	a = m.M
	b = m.StepsLeft
al:
	m.StepsLeft = b - 1
	ff = Fn1018(m, dv)
	a = m.M
	b = m.StepsLeft
	dx = 25925896
	m.StepsLeft = b - 1
	fg = Fn985(m, dv, ff, 1, dx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = fb
	*(*int32)(unsafe.Add(a, _consts[36])) = fa
	if base.B2i32(dw == 0) == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ad
a:
	c8 = 7
	if uint32(g) < 32 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(g)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bL = 7
	R = l0 + 20
	v = l0 + 96
	if uint32(g) < 32 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(g)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if uint32(C) <= uint32(bL) {
		goto a
	}
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if d0 != 0 {
		goto as
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if d5 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	d7 = Fn3430(m, l0, 0, l3)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		goto a
	}
	b7 = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if d8 != 0 {
		y = b7
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d9 = m.G0
	b8 = 176
	c = d9 - b8
	m.G0 = c
	m.StepsLeft = b - 1
	ea = Fn3481(m, s+4544)
	a = m.M
	b = m.StepsLeft
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = e
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = e
	m.StepsLeft = b - 1
	ec = Fn3480(m, eb, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = e
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	m.StepsLeft = b - 1
	ee = Fn3480(m, ed, c - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	m.StepsLeft = b - 1
	ef = Fn3480(m, s+4616, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	m.StepsLeft = b - 1
	eg = Fn3480(m, s+4800, c+32)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	eh = Fn3480(m, s+4864, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	ei = Fn3480(m, s+4928, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + b8
	if (ei|(eh|(eg|(ef|(ee|(ec|ea))))))&1 == 0 {
		y = b7
		goto b
	}
m:
	b9 = 7
	if uint32(g) < 32 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(g)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bM = l0 + 184
	dU = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	bN = -1
	bO = dU & (bN << (uint(g) % 32))
	if bO != 0 {
		goto av
	}
	C = bN
aw:
	if uint32(C) <= uint32(bL) {
		goto ax
	}
ay:
	goto aq
av:
	C = base.I32_ctz(bO)
	goto aw
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(bM+C<<2)))
	if bP != 0 {
		goto az
	}
	i = 0
aA:
	m.StepsLeft = b - 1
	Fn3404(m, bM, C, i)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if bQ == 0 {
		goto aB
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	bS = -2
	av = dW & bS
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(aw&bS)+16)) = aw&1 | i
aC:
	ax = 0
	S = i + 200
	T = v
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(S)))
	if D != 0 {
		goto aE
	}
aF:
	bV = 4
	bW = ax + 1
	if bW != 17 {
		ax = bW
		S = S + bV
		T = T + bV
		goto aD
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = bX
	goto ay
az:
	dV = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	i = dV & -2
	goto aA
aB:
	bR = i | 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	goto aC
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT == 0 {
		goto aG
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ay = -2
	az = dX & ay
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	dY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(az))) = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = az
	bU = dY & ay
	*(*int32)(unsafe.Add(a, uint32(bU))) = aA
	*(*int32)(unsafe.Add(a, uint32(aA&ay)+4)) = aA&1 | bU
aH:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+68))
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = int32(int64(dZ) | int64(int32(1)<<(uint(ax)%32)))
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(T))) = D
	goto aH
aI:
	dy = bY
	goto k
as:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bY = Fn1044(m, n+6328)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	bZ = U & 128
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	b0 = U & 15
	if b0 == aB {
		aD = aB
		aE = aB
		goto d
	}
	b1 = m.G1
	V = b1 + 52
	d2 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	if d2 != b2&1073741823 {
		aH = 63
		goto e
	}
	if U&3 != 1 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	if b3 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = b3 - 1
	aI = 0
aJ:
	if aI == 0 {
		goto m
	}
	ds = aI
	goto l
e:
	aI = aH
	goto aJ
d:
	b6 = n + 6332
aK:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	d3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(b6))), base.Ui32(aF), base.Ui32(aD)))
	if aF != d3 {
		goto aK
	}
	aG = 0
	if base.B2i32(b0 == aG)|base.B2i32(bZ == aG) == aG {
		goto aL
	}
aM:
	W = 0
	if base.B2i32(d1 == W)&base.B2i32(W <= aF) != 0 {
		aH = W
		goto e
	}
	d4 = base.AtomicNotify(m, b6, int32(0), int32(1))
	aH = W
	goto e
n:
	if bZ != 0 {
		goto aN
	}
aO:
	b4 = b2 << 1 & (U << 29) >> 31 & 2147483647
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC
	if aC == b1+124 {
		aD = b4
		aE = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aC-4))) = b5
	aD = b4
	aE = V
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = n + 6344
	goto aO
aL:
	*(*int32)(unsafe.Add(a, uint32(aE)+80)) = 0
	goto aM
at:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+299)) = uint8(d6)
	goto m
aP:
	if base.B2i32(uint32(E) <= uint32(b9)) == 0 {
		goto ar
	}
	goto a
au:
	ca = l0 + 184
	ej = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	cb = -1
	cc = ej & (cb << (uint(g) % 32))
	if cc != 0 {
		goto aQ
	}
	E = cb
aR:
	if uint32(E) <= uint32(b9) {
		goto aS
	}
aT:
	goto aP
aQ:
	E = base.I32_ctz(cc)
	goto aR
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(ca+E<<2)))
	if cd != 0 {
		goto aU
	}
	j = 0
aV:
	m.StepsLeft = b - 1
	Fn3404(m, ca, E, j)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if ce == 0 {
		goto aW
	}
	el = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	cg = -2
	aJ = el & cg
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK&cg)+16)) = aK&1 | j
aX:
	aL = 0
	X = j + 200
	Y = v
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(X)))
	if F != 0 {
		goto aZ
	}
a0:
	cj = 4
	ck = aL + 1
	if ck != 17 {
		aL = ck
		X = X + cj
		Y = Y + cj
		goto aY
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+272)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(j)+268)) = cl
	goto aT
aU:
	ek = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	j = ek & -2
	goto aV
aW:
	cf = j | 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	goto aX
aZ:
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ch == 0 {
		goto a1
	}
	em = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aM = -2
	aN = em & aM
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	en = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(aN))) = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aN
	ci = en & aM
	*(*int32)(unsafe.Add(a, uint32(ci))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO&aM)+4)) = aO&1 | ci
a2:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(v)+68))
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = int32(int64(eo) | int64(int32(1)<<(uint(aL)%32)))
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(Y))) = F
	goto a2
a3:
	if uint32(G) <= uint32(cm) {
		goto a
	}
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = 7
	if uint32(g) < 32 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(g)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cn = l0 + 184
	ep = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	co = -1
	cp = ep & (co << (uint(g) % 32))
	if cp != 0 {
		goto a6
	}
	G = co
a7:
	if uint32(G) <= uint32(cm) {
		goto a8
	}
a9:
	goto a3
a6:
	G = base.I32_ctz(cp)
	goto a7
a8:
	k = *(*int32)(unsafe.Add(a, uint32(cn+G<<2)))
	m.StepsLeft = b - 1
	Fn3404(m, cn, G, k)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if cq == 0 {
		goto ba
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	cs = -2
	aP = eq & cs
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ&cs)+16)) = aQ&1 | k
bb:
	aR = 0
	Z = k + 200
	aa = p
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(Z)))
	if H != 0 {
		goto bd
	}
be:
	cv = 4
	cw = aR + 1
	if cw != 17 {
		aR = cw
		Z = Z + cv
		aa = aa + cv
		goto bc
	}
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+272)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(k)+268)) = cx
	goto a9
ba:
	cr = k | 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	goto bb
bd:
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ct == 0 {
		goto bf
	}
	er = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aS = -2
	aT = er & aS
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	es = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aT
	cu = es & aS
	*(*int32)(unsafe.Add(a, uint32(cu))) = aU
	*(*int32)(unsafe.Add(a, uint32(aU&aS)+4)) = aU&1 | cu
bg:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	et = *(*int32)(unsafe.Add(a, uint32(p)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = int32(int64(et) | int64(int32(1)<<(uint(aR)%32)))
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(aa))) = H
	goto bg
bh:
	if uint32(I) <= uint32(cy) {
		goto a
	}
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if eB != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	eG = Fn3430(m, l0, 1, l3)
	a = m.M
	b = m.StepsLeft
	if eG != 0 {
		goto a
	}
	cU = 0
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if eH != 0 {
		y = cU
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eI = m.G0
	cV = 176
	d = eI - cV
	m.G0 = d
	m.StepsLeft = b - 1
	eJ = Fn3481(m, t+4544)
	a = m.M
	b = m.StepsLeft
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = f
	m.StepsLeft = b - 1
	eL = Fn3480(m, eK, d+80)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = f
	m.StepsLeft = b - 1
	eN = Fn3480(m, eM, d - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f
	m.StepsLeft = b - 1
	eO = Fn3480(m, t+4616, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	m.StepsLeft = b - 1
	eP = Fn3480(m, t+4800, d+32)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	m.StepsLeft = b - 1
	eQ = Fn3480(m, t+4864, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	eR = Fn3480(m, t+4928, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + cV
	if (eR|(eQ|(eP|(eO|(eN|(eL|eJ))))))&1 == 0 {
		y = cU
		goto b
	}
bj:
	cW = 7
	if uint32(g) < 32 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(g)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	cz = l0 + 184
	eu = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	cA = -1
	cB = eu & (cA << (uint(g) % 32))
	if cB != 0 {
		goto bl
	}
	I = cA
bm:
	if uint32(I) <= uint32(cy) {
		goto bn
	}
bo:
	goto bh
bl:
	I = base.I32_ctz(cB)
	goto bm
bn:
	cC = *(*int32)(unsafe.Add(a, uint32(cz+I<<2)))
	if cC != 0 {
		goto bp
	}
	h = 0
bq:
	m.StepsLeft = b - 1
	Fn3404(m, cz, I, h)
	a = m.M
	b = m.StepsLeft
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+157)) = uint8(ew)
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if cD == 0 {
		goto br
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	cF = -2
	aV = ex & cF
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW&cF)+16)) = aW&1 | h
bs:
	aX = 0
	ab = h + 200
	ac = p
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(ab)))
	if J != 0 {
		goto bu
	}
bv:
	cI = 4
	cJ = aX + 1
	if cJ != 17 {
		aX = cJ
		ab = ab + cI
		ac = ac + cI
		goto bt
	}
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = cK
	goto bo
bp:
	ev = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	h = ev & -2
	goto bq
br:
	cE = h | 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	goto bs
bu:
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cG == 0 {
		goto bw
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aY = -2
	aZ = ey & aY
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ez = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aZ
	cH = ez & aY
	*(*int32)(unsafe.Add(a, uint32(cH))) = a0
	*(*int32)(unsafe.Add(a, uint32(a0&aY)+4)) = a0&1 | cH
bx:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(p)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = int32(int64(eA) | int64(int32(1)<<(uint(aX)%32)))
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(ac))) = J
	goto bx
bi:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cL = Fn1044(m, o+6328)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		dy = cL
		goto k
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	cM = ad & 128
	eC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	cN = ad & 15
	if cN == a1 {
		a3 = a1
		a4 = a1
		goto f
	}
	cO = m.G1
	ae = cO + 52
	eD = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	if eD != cP&1073741823 {
		a7 = 63
		goto g
	}
	if ad&3 != 1 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if cQ == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45]))) = cQ - 1
	a8 = 0
by:
	if a8 == 0 {
		goto bj
	}
	ds = a8
	goto l
g:
	a8 = a7
	goto by
f:
	cT = o + 6332
bz:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	eE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cT))), base.Ui32(a5), base.Ui32(a3)))
	if a5 != eE {
		goto bz
	}
	a6 = 0
	if base.B2i32(cN == a6)|base.B2i32(cM == a6) == a6 {
		goto bA
	}
bB:
	af = 0
	if base.B2i32(eC == af)&base.B2i32(af <= a5) != 0 {
		a7 = af
		goto g
	}
	eF = base.AtomicNotify(m, cT, int32(0), int32(1))
	a7 = af
	goto g
o:
	if cM != 0 {
		goto bC
	}
bD:
	cR = cP << 1 & (ad << 29) >> 31 & 2147483647
	cS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	if a2 == cO+124 {
		a3 = cR
		a4 = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a2-4))) = cS
	a3 = cR
	a4 = ae
	goto f
bC:
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = o + 6344
	goto bD
bA:
	*(*int32)(unsafe.Add(a, uint32(a4)+80)) = 0
	goto bB
bE:
	if base.B2i32(uint32(K) <= uint32(cW)) == 0 {
		goto a4
	}
	goto a
bk:
	cX = l0 + 184
	eS = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	cY = -1
	cZ = eS & (cY << (uint(g) % 32))
	if cZ != 0 {
		goto bF
	}
	K = cY
bG:
	if uint32(K) <= uint32(cW) {
		goto bH
	}
bI:
	goto bE
bF:
	K = base.I32_ctz(cZ)
	goto bG
bH:
	l = *(*int32)(unsafe.Add(a, uint32(cX+K<<2)))
	m.StepsLeft = b - 1
	Fn3404(m, cX, K, l)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c0 == 0 {
		goto bJ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	c2 = -2
	a9 = eT & c2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba&c2)+16)) = ba&1 | l
bK:
	bb = 0
	ag = l + 200
	ah = p
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(ag)))
	if L != 0 {
		goto bM
	}
bN:
	c5 = 4
	c6 = bb + 1
	if c6 != 17 {
		bb = c6
		ag = ag + c5
		ah = ah + c5
		goto bL
	}
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+272)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = c7
	goto bI
bJ:
	c1 = l | 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	goto bK
bM:
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c3 == 0 {
		goto bO
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	bc = -2
	bd = eU & bc
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(bd))) = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bd
	c4 = eV & bc
	*(*int32)(unsafe.Add(a, uint32(c4))) = be
	*(*int32)(unsafe.Add(a, uint32(be&bc)+4)) = be&1 | c4
bP:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(p)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = int32(int64(eW) | int64(int32(1)<<(uint(bb)%32)))
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(ah))) = L
	goto bP
p:
	y = dr
	goto b
bQ:
	m.StepsLeft = b - 1
	Fn10874(m, do, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn10874(m, x, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	c9 = -1
	da = c9 << (uint(g) % 32)
	if l2 != 0 {
		goto bW
	}
	db = 96
bX:
	dc = l0 + db
	eX = *(*int32)(unsafe.Add(a, uint32(dc)+68))
	dd = da & eX
	if dd != 0 {
		goto bY
	}
	bf = -1
bZ:
	if uint32(c8) < uint32(bf) {
		goto b0
	}
	bg = bf
b1:
	if l2|base.B2i32(bg != -1) == 0 {
		goto b2
	}
	x = bg
	bi = dc
b3:
	if x == -1 {
		goto b4
	}
	if 17 <= uint32(x) {
		goto bV
	}
	r = *(*int32)(unsafe.Add(a, uint32(bi+x<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if e0 == 1 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O + bj
	m.StepsLeft = b - 1
	Fn3415(m, bi, r, x)
	a = m.M
	b = m.StepsLeft
	bk = bj
q:
	dr = bk
	goto p
bW:
	db = 24
	goto bX
bY:
	bf = base.I32_ctz(dd)
	goto bZ
b0:
	bg = c9
	goto b1
b2:
	de = 0
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if eY != 1 {
		bk = de
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	df = eZ & da
	if df != 0 {
		goto b7
	}
	bh = -1
b8:
	if uint32(c8) < uint32(bh) {
		bk = de
		goto q
	}
	x = bh
	bi = l0 + 24
	goto b3
b7:
	bh = base.I32_ctz(df)
	goto b8
b4:
	dr = 0
	goto p
b5:
	dg = bj + 4095
	ai = dg & -4096
	if ai == 0 {
		goto bU
	}
	dh = r & -4096
	if dh == ai {
		goto bT
	}
	di = *(*int32)(unsafe.Add(a, _consts[34]))
	e1 = base.I32_rem_u_s(ai, di)
	if e1 != 0 {
		goto bS
	}
	e2 = base.I32_rem_u_s(dh-ai, di)
	if e2 != 0 {
		goto bR
	}
	dj = r & -1048576
	dk = 12
	aj = int32(uint32(dg-dj) >> (uint(dk) % 32))
	dl = int32(uint32(r)>>(uint(dk)%32)) & 255
	if aj != dl {
		goto b9
	}
ca:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(e4)
	goto b6
b9:
	dm = 256
	if uint32(aj) <= uint32(dm) {
		goto cb
	}
	dn = aj
cc:
	N = aj
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(uint32(N) >> 5)
	if N == dn {
		goto bQ
	}
	dp = dj + 160 + do<<2
	e3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = e3 & base.I32_rotl(int32(-2), N)
	dq = N + 1
	if dl != dq {
		N = dq
		goto cd
	}
	goto ca
cb:
	dn = dm
	goto cc
aj:
	dw = 0
	goto ak
am:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto an
ae:
	dC = 0
	goto af
ah:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ai
B:
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+512)) = uint8(fx)
	goto C
}
func Fn3443(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, r, s, E, t, F, u, i, G, j, k, c, d, v, g int32
	var H, l, n, e, f, w, I, o, J, x, h, p, y, K, z, A int32
	var L, B, C int32
	var N, O int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	if q == 0 {
	} else {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))))
		r = int32(4) << (uint(32-D) % 32)
		if r == 0 {
		} else {
			base.MemoryFill(m, q, int32(0), r)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if s != 0 {
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))))
		t = int32(4) << (uint(32-E) % 32)
		if t != 0 {
			base.MemoryFill(m, s, int32(0), t)
		} else {
		}
		F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
		u = F
	} else {
		u = 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = i
	N = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = N&-256 + 286
	base.MemoryFill(m, l0+16448, i, int32(144))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))))
	j = G + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = uint16(j)
	if j != j&65535 {
		k = -16384
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = l0 + k
			d = 0
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = d
			v = k + 128
			if v != 0 {
				k = v
				continue
			}
			break
			break
		}
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if g == 0 {
	} else {
		H = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))))
		l = H + 1
		*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = uint16(l)
		if l&65535 == l {
		} else {
			n = -20480
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				e = n + g
				f = 0
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = f
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = f
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = f
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = f
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = f
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = f
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = f
				w = n + 160
				if w != 0 {
					n = w
					continue
				}
				break
				break
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = I + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	if o != 0 {
		J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))))
		x = int32(1) << (uint(32-J) % 32)
		h = o
		p = x<<2 + o + 16
		y = x
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			K = *(*int32)(unsafe.Add(a, uint32(h)))
			if uint32(K) < 2 {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(p)))
				if z == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, z)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(h))) = 0
			A = y - 1
			if A != 0 {
				h = h + 4
				p = p + 48
				y = A
				continue
			}
			break
			break
		}
		L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
		B = L
	} else {
		B = 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74]))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = C
	O = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = O&-256 + 286
	m.StepsLeft = b
	return
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var r uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bg, c, s, bh, d, t, j, ac, bi, ad, ae, k, bj, af, ag int32
	var ah, ai, u, v, w, x, y, bk, z, l, bl, A, B, bm, C, aj int32
	var bn, bo, bp, bq, ak, br, bs, al, bt, D, am, bu, bv, an, bw, ao int32
	var bx, e, E, n, ap, by, aq, ar, o, bz, as, at, au, av, F, G int32
	var H, I, J, bA, K, p, bB, L, N, bC, aw, O, ax, bD, bE, bF int32
	var bG, ay, bH, bI, az, bJ, bK, bL, q, bM, aA, bN, bO, aB, aC, bP int32
	var f, bQ, bR, aD, P, Q, bS, aE, bT, bU, aF, aG, bV, g, bW, bX int32
	var aH, R, S, bY, aI, bZ, b0, b1, b2, b3, b4, b5, b6, aJ, b7, b8 int32
	var aK, b9, ca, aL, cb, cc, cd, ce, T, cf, cg, aM, ch, aN, ci, cj int32
	var aO, ck, cl, aP, cm, cn, co, cp, U, cq, cr, aQ, cs int32
	var aR, aS, aT, aU, ct, cu, cv, aV, aW, aX, aY, V, aZ, a0, cw, a1 int64
	var a2, h, W, a3, a4, a5, a6, X, a7, a8, cx, a9, ba, i, Y, bb int64
	var bc, bd int64
	var be, Z, bf, aa float64
	_, _, _, _, _, _ = bl, bB, cf, ch, cq, cs
	ab = 0
	bg = m.G0
	c = bg - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ab {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bh != 0 {
		goto p
	}
	D = s
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 2 < uint32(D) {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bu&1|am != 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bw
	ao = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx != 0 {
		goto r
	}
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.StepsLeft = b - 1
	Fn3491(m, l0, bK+840, l1)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+28))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(s != 0)
h:
	aN = 8530256
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci+40)))
	m.StepsLeft = b - 1
	aO = Fn927(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, _consts[35]))
	if ck < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cl = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aP = cl
v:
	cm = *(*int32)(unsafe.Add(a, _consts[36]))
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
	co = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if co == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cp = Fn1018(m, aN)
	a = m.M
	b = m.StepsLeft
	U = 25925896
	m.StepsLeft = b - 1
	cq = Fn985(m, aN, cp, 1, U)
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
w:
	m.StepsLeft = b - 1
	cr = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	aQ = 25925896
	m.StepsLeft = b - 1
	cs = Fn985(m, aO, cr, 1, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = cn
	*(*int32)(unsafe.Add(a, _consts[36])) = cm
	if base.B2i32(aP == 0) == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = 8530192
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+40)))
	m.StepsLeft = b - 1
	aK = Fn927(m, b8)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, _consts[35]))
	if b9 < 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ca = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aL = ca
A:
	cb = *(*int32)(unsafe.Add(a, _consts[36]))
	cc = *(*int32)(unsafe.Add(a, _consts[37]))
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cd == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ce = Fn1018(m, aJ)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	cf = Fn985(m, aJ, ce, 1, T)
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
B:
	m.StepsLeft = b - 1
	cg = Fn1018(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = 25925896
	m.StepsLeft = b - 1
	ch = Fn985(m, aK, cg, 1, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = cc
	*(*int32)(unsafe.Add(a, _consts[36])) = cb
	if base.B2i32(aL == 0) == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch b4 {
	case 0:
		goto t
	default:
		goto f
	case 4:
		goto a
	}
F:
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b3+40))) = az
	goto h
G:
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b2+40))) = N
	goto i
H:
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b1+40))) = al
	goto h
I:
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b0+40))) = B
	goto i
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = j & 128
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = j & 15
	if ad == t {
		v = t
		w = t
		goto b
	}
	ae = m.G1
	k = ae + 52
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bj != af&1073741823 {
		A = 63
		goto c
	}
	if j&3 != 1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag - 1
	B = 0
J:
	if B != 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bm != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	al = Fn1044(m, bs)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = bt
	goto q
c:
	B = A
	goto J
b:
	x = d + 4
M:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(y), base.Ui32(v)))
	if y != bk {
		goto M
	}
	z = 0
	if base.B2i32(ad == z)|base.B2i32(ac == z) == z {
		goto N
	}
O:
	l = 0
	if base.B2i32(bi == l)&base.B2i32(l <= y) != 0 {
		A = l
		goto c
	}
	bl = base.AtomicNotify(m, x, int32(0), int32(1))
	A = l
	goto c
j:
	if ac != 0 {
		goto P
	}
Q:
	ah = af << 1 & (j << 29) >> 31 & 2147483647
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ai))) = u
	if u == ae+124 {
		v = ah
		w = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = ai
	v = ah
	w = k
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = d + 16
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
	goto O
K:
	C = 0
	aj = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+C)))
	bp = *(*int32)(unsafe.Add(a, _consts[75]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+324))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, bo)
	a = m.M
	b = m.StepsLeft
	ak = aj + 1
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ak) < uint32(br) {
		C = C + 4
		aj = ak
		goto R
	}
	goto L
g:
	if D == 4 {
		goto a
	}
	if am != 0 {
		goto S
	}
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, _consts[75]))
	a6 = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	aF = bU + 328
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bV = m.G0
	g = bV - 32
	m.G0 = g
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	if X == a6 {
		goto U
	}
	a7 = 0
	if a7 < X {
		goto V
	}
	a8 = a7
W:
	bf = base.F64_div(base.F64_convert_i64_u(a8), float64(1e+09))
	aa = float64(1000)
	cx = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(bf, aa), aa), aa)), int64(1000000000))
	m.StepsLeft = b - 1
	bX = Fn914(m, 25349928, g+16)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if 1000000000 <= aH {
		goto Y
	}
	R = aH + base.I32_wrap_i64(cx)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	a9 = base.I64_trunc_sat_f64_s(bf)
	ba = *(*int64)(unsafe.Add(a, uint32(g)+16))
	i = ba + a9
	S = base.B2i32(a9 < 0) ^ base.B2i32(i < ba)
	if 1000000000 <= R {
		goto Z
	}
	if S != 0 {
		goto k
	}
	bd = i
aa:
	*(*int64)(unsafe.Add(a, uint32(g))) = bd
	m.StepsLeft = b - 1
	aI = Fn1039(m, aF, aG, g)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto l
	}
	if aI != 73 {
		goto ab
	}
l:
	m.G0 = g + 32
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bZ != 4 {
		goto T
	}
	goto a
r:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = n & 128
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = n & 15
	if aq == E {
		G = E
		H = E
		goto d
	}
	ar = m.G1
	o = ar + 52
	bz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bz != as&1073741823 {
		L = 63
		goto e
	}
	if n&3 != 1 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if at == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at - 1
	N = 0
ac:
	if N != 0 {
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bC != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	az = Fn1044(m, bI)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto F
	}
	goto s
e:
	N = L
	goto ac
d:
	I = e + 4
af:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	bA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(J), base.Ui32(G)))
	if J != bA {
		goto af
	}
	K = 0
	if base.B2i32(aq == K)|base.B2i32(ap == K) == K {
		goto ag
	}
ah:
	p = 0
	if base.B2i32(by == p)&base.B2i32(p <= J) != 0 {
		L = p
		goto e
	}
	bB = base.AtomicNotify(m, I, int32(0), int32(1))
	L = p
	goto e
m:
	if ap != 0 {
		goto ai
	}
aj:
	au = as << 1 & (n << 29) >> 31 & 2147483647
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	if F == ar+124 {
		G = au
		H = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F-4))) = av
	G = au
	H = o
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = e + 16
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = 0
	goto ah
ad:
	aw = 0
	O = aw
	ax = aw
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+O)))
	bF = *(*int32)(unsafe.Add(a, _consts[75]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+324))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	ay = ax + 1
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ay) < uint32(bH) {
		O = O + 4
		ax = ay
		goto ak
	}
	goto ae
S:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G0
	q = bL - 16
	m.G0 = q
	bM = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	aA = Fn918(m, bM, 1, q+8)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aT = 1000000000
	aU = base.I64_div_u_s(aS, aT)
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	ct = aS - aU*aT
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ct)
an:
	m.G0 = q + 16
	cu = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	cv = *(*int64)(unsafe.Add(a, uint32(c)))
	aV = cu + cv*1000000000
	if uint64(aR) <= uint64(aV) {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, _consts[75]))
	aW = 9223372036854775807
	aX = aR - aV
	if uint64(aW) <= uint64(aX) {
		goto ao
	}
	aY = aX
ap:
	*(*int64)(unsafe.Add(a, uint32(c))) = aY
	aB = bO + 328
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bP = m.G0
	f = bP - 32
	m.G0 = f
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	if V == 9223372036854775807 {
		goto aq
	}
	aZ = 0
	if aZ < V {
		goto ar
	}
	a0 = aZ
as:
	be = base.F64_div(base.F64_convert_i64_u(a0), float64(1e+09))
	Z = float64(1000)
	cw = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(be, Z), Z), Z)), int64(1000000000))
	m.StepsLeft = b - 1
	bR = Fn914(m, 25349928, f+16)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto at
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 1000000000 <= aD {
		goto au
	}
	P = aD + base.I32_wrap_i64(cw)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	a1 = base.I64_trunc_sat_f64_s(be)
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	h = a2 + a1
	Q = base.B2i32(a1 < 0) ^ base.B2i32(h < a2)
	if 1000000000 <= P {
		goto av
	}
	if Q != 0 {
		goto n
	}
	a5 = h
aw:
	*(*int64)(unsafe.Add(a, uint32(f))) = a5
	m.StepsLeft = b - 1
	aE = Fn1039(m, aB, aC, f)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto o
	}
	if aE != 73 {
		goto ax
	}
o:
	m.G0 = f + 32
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bT != 4 {
		goto al
	}
	goto a
am:
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(bN+40))) = aA
	goto an
ao:
	aY = aW
	goto ap
ax:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	bQ = Fn1040(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	a0 = V
	goto as
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P - 1000000000
	W = h + 1
	bS = base.B2i32(W < h)
	if Q|bS != 0 {
		goto n
	}
	if W < h {
		goto ay
	}
	a3 = W
az:
	if Q != 0 {
		goto aA
	}
	a4 = a3
aB:
	a5 = a4
	goto aw
ay:
	a3 = 0
	goto az
aA:
	a4 = 1
	goto aB
ab:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	bW = Fn1040(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a8 = X
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R - 1000000000
	Y = i + 1
	bY = base.B2i32(Y < i)
	if S|bY != 0 {
		goto k
	}
	if Y < i {
		goto aC
	}
	bb = Y
aD:
	if S != 0 {
		goto aE
	}
	bc = bb
aF:
	bd = bc
	goto aa
aC:
	bb = 0
	goto aD
aE:
	bc = 1
	goto aF
z:
	aL = 0
	goto A
C:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto D
u:
	aP = 0
	goto v
x:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn3511(m *base.Module, l0 int32) {
	var al uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, A, c, an, ao, ap, aq, ar, as, at, au, av, B, o, e, C int32
	var f, D, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, E int32
	var F, aJ, aK, G, aL, aM, H, aN, aO, aP, aQ, p, aR, aS, I, aT int32
	var aU, i, aV, J, K, L, q, aW, N, g, O, h, P, j, Q, R int32
	var S, aX, T, aY, U, V, aZ, W, X, a0, r, k, Y, a1, Z, aa int32
	var l, a2, ab, ac, ad, ae, s, t, u, af, v, a3, w, n, a4, x int32
	var y, a5, ag, ah, a6, a7, ai, a8, a9, aj, ba, bb, bc, bd, z, be int32
	var bf, ak, bg int32
	var d int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = an, ap, ar, as, at, au, av, aR, aT, aV, a0, a4, be, bg
	am = m.G0
	A = 176
	c = am - A
	m.G0 = c
	m.StepsLeft = b - 1
	an = Fn3481(m, l0+4544)
	a = m.M
	b = m.StepsLeft
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = d
	m.StepsLeft = b - 1
	ap = Fn3480(m, ao, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d
	m.StepsLeft = b - 1
	ar = Fn3480(m, aq, c - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	m.StepsLeft = b - 1
	as = Fn3480(m, l0+4616, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	m.StepsLeft = b - 1
	at = Fn3480(m, l0+4800, c+32)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	au = Fn3480(m, l0+4864, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	m.StepsLeft = b - 1
	av = Fn3480(m, l0+4928, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + A
	m.StepsLeft = b - 1
	B = Fn1044(m, l0+4472)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto h
	}
	aI = m.G1
	E = 40
	*(*int32)(unsafe.Add(a, uint32(aI+E))) = B
	F = 8530256
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+E)))
	m.StepsLeft = b - 1
	G = Fn927(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, _consts[35]))
	if aL < 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aM = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	H = aM
j:
	aN = *(*int32)(unsafe.Add(a, _consts[36]))
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if aP == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aQ = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	p = 25925896
	m.StepsLeft = b - 1
	aR = Fn985(m, F, aQ, 1, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, p)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	aS = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	I = 25925896
	m.StepsLeft = b - 1
	aT = Fn985(m, G, aS, 1, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = aO
	*(*int32)(unsafe.Add(a, _consts[36])) = aN
	if base.B2i32(H == 0) == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if aU == 1 {
		goto n
	}
o:
	r = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	Y = k & 128
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	Z = k & 15
	if Z == r {
		t = r
		u = r
		goto a
	}
	aa = m.G1
	l = aa + 52
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if a2 != ab&1073741823 {
		x = 63
		goto b
	}
	if k&3 != 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if ac == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = ac - 1
	y = 0
p:
	if y == 0 {
		goto q
	}
	a5 = m.G1
	ag = 40
	*(*int32)(unsafe.Add(a, uint32(a5+ag))) = y
	ah = 8530192
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+ag)))
	m.StepsLeft = b - 1
	ai = Fn927(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a8 < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a9 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aj = a9
s:
	ba = *(*int32)(unsafe.Add(a, _consts[36]))
	bb = *(*int32)(unsafe.Add(a, _consts[37]))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bc == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bd = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	z = 25925896
	m.StepsLeft = b - 1
	be = Fn985(m, ah, bd, 1, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, z)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	bf = Fn1018(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = 25925896
	m.StepsLeft = b - 1
	bg = Fn985(m, ai, bf, 1, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = bb
	*(*int32)(unsafe.Add(a, _consts[36])) = ba
	if base.B2i32(aj == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2936))
	if o == 0 {
		goto c
	}
	e = o
	C = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if e == C {
		goto B
	}
C:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D != 0 {
		goto D
	}
E:
	if f == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+2940))
	*(*int32)(unsafe.Add(a, uint32(l0)+2940)) = aC - 1
	aD = *(*int32)(unsafe.Add(a, _consts[81]))
	aE = base.I32_rem_u_s(e, aD)
	if aE != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, _consts[34]))
	aG = base.I32_rem_u_s(int32(1048576), aF)
	if aG != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2936))
	e = f
	C = aH
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+2936)) = f
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2940))
	*(*int32)(unsafe.Add(a, uint32(l0)+2940)) = aw - 1
	ax = *(*int32)(unsafe.Add(a, _consts[81]))
	ay = base.I32_rem_u_s(e, ax)
	if ay != 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	aA = base.I32_rem_u_s(int32(1048576), az)
	if aA != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	H = 0
	goto j
l:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+4020)), base.Ui32(int32(1))))
	J = *(*int32)(unsafe.Add(a, uint32(i)+944))
	if J != 0 {
		goto G
	}
H:
	a0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+4020)), base.Ui32(int32(1))))
	goto o
G:
	K = *(*int32)(unsafe.Add(a, uint32(i)+940))
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	q = K
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(aW)+944))
	if N == 0 {
		goto e
	}
	g = N
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = g + 16192
	h = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	j = h - P
	Q = P << (uint(j&30) % 32)
	R = int32(uint32(j)>>5) << 2
	S = *(*int32)(unsafe.Add(a, uint32(g+16224+R)))
	if Q&S == 0 {
		goto L
	}
M:
	T = int32(1) << (uint(h) % 32)
	if T&S != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O+int32(uint32(j)>>3)&536870908)))
	if aY&T == 0 {
		goto f
	}
	V = h
N:
	if L == 0 {
		goto O
	}
	aZ = base.I32_rem_u_s(g+16384+V<<12, L)
	if aZ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto H
e:
	X = q + 4
	if X != K+J<<2 {
		q = X
		goto I
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto Q
g:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if W == 0 {
		goto e
	}
	g = W
	goto J
L:
	aX = *(*int32)(unsafe.Add(a, uint32(O+R)))
	if aX&Q != 0 {
		V = j
		goto N
	}
	goto M
f:
	U = h + 2
	if U != 253 {
		h = U
		goto K
	}
	goto g
b:
	y = x
	goto p
a:
	af = l0 + 4476
R:
	al++
	if al&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	a3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(v), base.Ui32(t)))
	if v != a3 {
		goto R
	}
	w = 0
	if base.B2i32(Z == w)|base.B2i32(Y == w) == w {
		goto S
	}
T:
	n = 0
	if base.B2i32(a1 == n)&base.B2i32(n <= v) != 0 {
		x = n
		goto b
	}
	a4 = base.AtomicNotify(m, af, int32(0), int32(1))
	x = n
	goto b
d:
	if Y != 0 {
		goto U
	}
V:
	ad = ab << 1 & (k << 29) >> 31 & 2147483647
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	if s == aa+124 {
		t = ad
		u = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s-4))) = ae
	t = ad
	u = l
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = l0 + 4488
	goto V
S:
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = 0
	goto T
q:
	m.StepsLeft = b
	return
r:
	aj = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn3732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var aY uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aZ, c, ah, i, ai, y, z, a0, A, a1, aj, ak, B, C, f int32
	var al, D, E, F, am, a2, a3, q, a4, an, G, H, ao, h, k, a5 int32
	var a6, a7, a8, a9, I, ap, ba, J, aq, ar, d, l, r, bb, bc, as int32
	var bd, at, K, au, be, av, bf, bg, L, s, N, bh, bi, n, O, bj int32
	var aw, P, Q, ax, bk, ay, R, bl, az, bm, bn, aA, bo, bp, bq, e int32
	var o, t, br, bs, aB, bt, aC, S, aD, bu, aE, bv, bw, T, u, U int32
	var bx, by, p, V, bz, aF, aG, bA, bB, g, W, v, aH, bC, aI, aJ int32
	var w, bD, aK, aL, aM, aN, X, Y, Z, aa, ab, bE, ac, x, bF, ad int32
	var ae, bG, aO, aP, bH, bI, aQ, bJ, bK, aR, bL, bM, bN, bO, af, bP int32
	var bQ, aS, bR, bS, aT, aU, bT, bU, aV, bV, bW, aW, bX, bY, bZ, b0 int32
	var ag, b1, b2, aX, b3 int32
	_, _, _, _, _, _, _, _, _, _ = a5, a6, a7, a8, a9, bF, bP, bR, b1, b3
	j = 0
	aZ = m.G0
	c = aZ - 272
	m.G0 = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if l2 == j {
		h = j
		k = j
		goto a
	}
	if ah != 1 {
		goto h
	}
	f = l2
	al = j
	D = c + 144
	E = j
	F = c + 16
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	a3 = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a3)
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4 & an
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	G = E + an
	H = al + 4096
	if am == q {
		h = H
		k = G
		goto a
	}
	ao = 4
	if uint32(E) < 31 {
		f = am
		al = H
		D = D + ao
		E = G
		F = F + ao
		goto i
	}
	h = H
	k = G
a:
	a5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l1)+28)), base.Ui32(h)))
	a6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l1)+20)), base.Ui32(h)))
	a7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+2668)), base.Ui32(h)))
	a8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+2660)), base.Ui32(h)))
	a9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l1)+32)), base.Ui32(h)))
	I = l0 + 4472
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	m.StepsLeft = b - 1
	ap = Fn1044(m, I)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto j
	}
	bG = m.G1
	aO = 40
	*(*int32)(unsafe.Add(a, uint32(bG+aO))) = ap
	aP = 8530256
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aO)))
	m.StepsLeft = b - 1
	aQ = Fn927(m, bI)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if bJ < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bK = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aR = bK
l:
	bL = *(*int32)(unsafe.Add(a, _consts[36]))
	bM = *(*int32)(unsafe.Add(a, _consts[37]))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if bN == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bO = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	af = 25925896
	m.StepsLeft = b - 1
	bP = Fn985(m, aP, bO, 1, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, af)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	bQ = Fn1018(m, aQ)
	a = m.M
	b = m.StepsLeft
	aS = 25925896
	m.StepsLeft = b - 1
	bR = Fn985(m, aQ, bQ, 1, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = bM
	*(*int32)(unsafe.Add(a, _consts[36])) = bL
	if base.B2i32(aR == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = l2
	ai = j
	y = c + 144
	z = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a0)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1 & aj
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	B = z + aj
	C = ai + 4096
	if ak == A {
		h = C
		k = B
		goto a
	}
	if uint32(z) < 31 {
		i = ak
		ai = C
		y = y + 4
		z = B
		goto p
	}
	h = C
	k = B
	goto a
q:
	bS = m.G1
	aT = 40
	*(*int32)(unsafe.Add(a, uint32(bS+aT))) = ae
	aU = 8530192
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT+aT)))
	m.StepsLeft = b - 1
	aV = Fn927(m, bU)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, _consts[35]))
	if bV < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bW = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aW = bW
s:
	bX = *(*int32)(unsafe.Add(a, _consts[36]))
	bY = *(*int32)(unsafe.Add(a, _consts[37]))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bZ == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	b0 = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	b1 = Fn985(m, aU, b0, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ag)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	b2 = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = 25925896
	m.StepsLeft = b - 1
	b3 = Fn985(m, aV, b2, 1, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = bY
	*(*int32)(unsafe.Add(a, _consts[36])) = bX
	if base.B2i32(aW == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ba)
	if k != 0 {
		goto w
	}
	g = I
x:
	W = 0
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = v & 128
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = v & 15
	if aI == W {
		Y = W
		Z = W
		goto b
	}
	aJ = m.G1
	w = aJ + 52
	bD = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bD != aK&1073741823 {
		ad = 63
		goto c
	}
	if v&3 != 1 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aL == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aL - 1
	ae = 0
y:
	if ae != 0 {
		goto q
	}
z:
	m.G0 = c + 272
	m.StepsLeft = b
	return
w:
	if ah != 1 {
		goto A
	}
	P = c + 16
	Q = c + 144
	ax = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+2900))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+2904))
	if bl == R {
		goto C
	}
	aA = R
D:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+2896))
	*(*int32)(unsafe.Add(a, uint32(bo+aA<<2))) = bk
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2900))
	*(*int32)(unsafe.Add(a, uint32(l0)+2900)) = bp + 1
	if R != 0 {
		goto g
	}
	bq = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+2908)), uint32(bq))
g:
	e = ay & -1048576
	o = ay&1044480 - 16384
	t = int32(uint32(o) >> 17)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if br == 1 {
		goto E
	}
	if 1044481 <= uint32(o) {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	S = 1
	aD = aC + S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aD
	bu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bu + S
	aE = e + t<<2
	bv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[84]))) = int32(int64(bv) | int64(S<<(uint(int32(uint32(o)>>12))%32)))
	if aC == 0 {
		goto G
	}
	if aD == 252 {
		goto H
	}
d:
	aF = 4
	aG = ax - 1
	if aG != 0 {
		P = P + aF
		Q = Q + aF
		ax = aG
		goto B
	}
I:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bA == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = bB
	goto x
A:
	J = c + 144
	aq = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	d = ar & -1048576
	l = ar&1044480 - 16384
	r = int32(uint32(l) >> 17)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bb == 1 {
		goto K
	}
	if 1044481 <= uint32(l) {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	K = 1
	au = at + K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = au
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = be + K
	av = d + r<<2
	bf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[84]))) = int32(int64(bf) | int64(K<<(uint(int32(uint32(l)>>12))%32)))
	if at == 0 {
		goto M
	}
	if au == 252 {
		goto N
	}
e:
	aw = aq - 1
	if aw != 0 {
		J = J + 4
		aq = aw
		goto J
	}
	goto I
L:
	m.StepsLeft = b - 1
	Fn10874(m, r, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn10874(m, r, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if 1044481 <= uint32(l) {
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	as = bc + r<<2
	bd = *(*int32)(unsafe.Add(a, uint32(as)+964))
	*(*int32)(unsafe.Add(a, uint32(as)+964)) = int32(int64(bd) | int64(int32(1)<<(uint(int32(uint32(l)>>12))%32)))
	goto e
M:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	L = Fn3473(m, bg+952, d)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(s)+944))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	if N != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(s)+944)) = L
	bh = *(*int32)(unsafe.Add(a, uint32(s)+948))
	*(*int32)(unsafe.Add(a, uint32(s)+948)) = bh + 1
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	goto Q
N:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	n = Fn3473(m, bi+944, d)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(n))) = -8391460049216894069
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1953789045
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2936))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	if O != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+2936)) = n
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+2940))
	*(*int32)(unsafe.Add(a, uint32(l0)+2940)) = bj + 1
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = n
	goto S
C:
	az = 3
	m.StepsLeft = b - 1
	bm = Fn11080(m, l0+2896, 1, 4, 2, az, az, 268435455)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+2900))
	aA = bn
	goto D
F:
	m.StepsLeft = b - 1
	Fn10874(m, t, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn10874(m, t, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if 1044481 <= uint32(o) {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aB = bs + t<<2
	bt = *(*int32)(unsafe.Add(a, uint32(aB)+964))
	*(*int32)(unsafe.Add(a, uint32(aB)+964)) = int32(int64(bt) | int64(int32(1)<<(uint(int32(uint32(o)>>12))%32)))
	goto d
G:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	T = Fn3473(m, bw+952, e)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	U = *(*int32)(unsafe.Add(a, uint32(u)+944))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	if U != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(u)+944)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(u)+948))
	*(*int32)(unsafe.Add(a, uint32(u)+948)) = bx + 1
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = T
	goto V
H:
	by = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	p = Fn3473(m, by+944, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(p))) = -8391460049216894069
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1953789045
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2936))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	if V != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+2936)) = p
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+2940))
	*(*int32)(unsafe.Add(a, uint32(l0)+2940)) = bz + 1
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = p
	goto X
c:
	ae = ad
	goto y
b:
	aa = g + 4
Y:
	aY++
	if aY&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(ab), base.Ui32(Y)))
	if ab != bE {
		goto Y
	}
	ac = 0
	if base.B2i32(aI == ac)|base.B2i32(aH == ac) == ac {
		goto Z
	}
aa:
	x = 0
	if base.B2i32(bC == x)&base.B2i32(x <= ab) != 0 {
		ad = x
		goto c
	}
	bF = base.AtomicNotify(m, aa, int32(0), int32(1))
	ad = x
	goto c
f:
	if aH != 0 {
		goto ab
	}
ac:
	aM = aK << 1 & (v << 29) >> 31 & 2147483647
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(aN))) = X
	if X == aJ+124 {
		Y = aM
		Z = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X-4))) = aN
	Y = aM
	Z = w
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = g + 16
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = 0
	goto aa
k:
	aR = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
r:
	aW = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, W, d, o, z, X, p, q, i, r, A, c, Y, B, j, k int32
	var Z, C, s, D, t, E, aa, ab, u, g, F, ac, ad, ae, G, af int32
	var H, I, ag, J, v, ah, K, w, ai, l, e, aj, L, N, ak, al int32
	var am, an, ao, n, ap, O, aq, ar, P, as, Q, x, at, R, y, au int32
	var f, av int32
	var aw, S, T, U, V, ax, ay, az, aA int64
	_ = av
	h = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == h {
		f = h
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[18]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[85]))))
	q = l2 + 4
	i = z
	r = h
	A = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if i == c {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
i:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	j = Fn3819(m, c, l0, l3, X)
	a = m.M
	b = m.StepsLeft
	if p == j {
		u = B
		goto b
	}
	k = p - j
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == Z {
		goto j
	}
	s = 1
	D = int32(uint32(k+s) >> (uint(s) % 32))
	if k&s == 0 {
		u = D
		goto b
	}
	t = q + D<<2
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if E == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c
c:
	if j != 0 {
		l = r
		goto d
	}
	H = r + 1
	if H != 32 {
		l = H
		goto d
	}
	I = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = q + ag<<1&-4
	v = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if v != 0 {
		goto l
	}
	w = I
m:
	ai = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+32))
	m.StepsLeft = b - 1
	Fn3732(m, o, ai, w)
	a = m.M
	b = m.StepsLeft
	l = I
d:
	e = j + A
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	S = aw - base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(l4))) = S
	if 0 < S {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if aj&1 != 0 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if L == 1 {
		f = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if N == 0 {
		goto f
	}
	ak = 0
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if al == ak {
		goto f
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(am)
f:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if an != 0 {
		f = e
		goto a
	}
	if L == 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P != 0 {
		i = P
		r = l
		A = e
		goto g
	}
	if l == 0 {
		f = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = l2 + as<<1&-4
	x = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if x == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)+8))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	y = at
q:
	au = *(*int32)(unsafe.Add(a, uint32(y&-1048576)+32))
	m.StepsLeft = b - 1
	Fn3732(m, o, au, y)
	a = m.M
	b = m.StepsLeft
	f = e
a:
	av = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+2292)), base.Ui32(f)))
	m.G0 = d + 16
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto i
b:
	g = q + u<<2
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ae
t:
	af = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	goto c
j:
	C = 1
	u = int32(uint32(k)>>(uint(C)%32)) + C
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	G = c
	goto t
l:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	w = ah
	goto m
n:
	ao = m.G0
	n = ao - 16
	m.G0 = n
	ap = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	O = Fn918(m, ap, 1, n+8)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	T = *(*int64)(unsafe.Add(a, uint32(n)+8))
	U = 1000000000
	V = base.I64_div_u_s(T, U)
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	ax = T - V*U
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(ax)
v:
	m.G0 = n + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if ar != 0 {
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	az = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(ay) <= uint64(az+aA*1000000000) {
		f = e
		goto a
	}
	goto o
u:
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq+40))) = O
	goto v
p:
	y = 0
	goto q
}
func Fn3735(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, w, o, x, p, y, z, Z, A, B, f, i, q, j, r, C int32
	var b, D, aa, ab, E, F, G, ac, ad, s, H, I, g, ae, J, af int32
	var h, ag, K, e, L, N, ah, ai, aj, ak, O, k, l, n, P, Q int32
	var R, S, al, T, t, am, an, u, U, V, W, X, Y int32
	var d int64
	v = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[18]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[19]))))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == p&65535 {
		goto e
	}
	A = p
	B = x
f:
	f = l0
	i = A
	q = B
	j = 64
	r = v
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = q & 65535
	b = l0 + C
	D = b&-1048576 | 64
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(b)>>6)&16380-256)))))
	E = int32(uint32(b) >> 3)
	if int32(uint32(ab)>>(uint(E)%32))&1 == aa {
		goto h
	}
i:
	s = C & 4095
	if s != j&65535 {
		goto j
	}
	I = f
k:
	k = I
	l = s + 56
	n = r + 1
l:
	P = q + o
	Q = 65535
	R = P & Q
	if base.B2i32(4095 < uint32(R))|base.B2i32(R != i&Q) == 0 {
		goto m
	}
	T = i
	t = P
n:
	if t&65535 != 4096 {
		f = k
		i = T
		q = t
		j = l
		r = n
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am & -2
	if l&65535 != 4096 {
		u = k
		U = l
		V = n
		goto b
	}
	X = k
	Y = n
o:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	m.StepsLeft = c
	return Y
b:
	W = 4040
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(U)
	X = l0 | W
	Y = V
	goto o
p:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an & -2
	u = l0
	U = 64
	V = v
	goto b
e:
	y = int32(uint32(p) >> 16)
	z = o + y
	if z&65535 == 4096 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	A = Z
	B = z
	goto f
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&3 == 0 {
		goto r
	}
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	if e == L {
		goto c
	}
	N = 1
	ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(N)))
	if ah&2147483647 != N {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == 0 {
		goto a
	}
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if ak < aj {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
a:
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
c:
	d = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	k = f
	l = j
	n = r
	goto l
h:
	F = 1
	G = E&131071 + F
	ac = 0
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(G)>>3)&32764-256)))))
	if int32(uint32(ad)>>(uint(G)%32))&F == ac {
		goto q
	}
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j)
	H = s - 56
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(H)
	I = H&65535 + l0
	goto k
r:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ae != 0 {
		goto t
	}
	h = g
u:
	if h&3 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ag == 0 {
		goto d
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+37)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
d:
	m.StepsLeft = c - 1
	Fn4973(m, b, l1)
	a = m.M
	c = m.StepsLeft
	goto s
t:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+38)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = af
	goto u
m:
	S = int32(uint32(i) >> 16)
	al = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	T = al
	t = o + S
	goto n
}
func Fn3761(m *base.Module, l0 int32) {
	var ar uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, as, e, at, o, au, E, av, aw, F, c, p, ax, G, h, H int32
	var i, ay, I, J, az, K, j, L, d, N, aA, aB, aC, aD, f, O int32
	var aE, aF, aG, P, Q, q, R, r, S, s, k, T, aH, U, V, l int32
	var aI, W, X, Y, Z, t, u, v, aa, w, aJ, x, n, aK, y, z int32
	var ab, ac, g, aL, aM, aN, ad, ae, aO, af, ag, A, aP, aQ, aR, ah int32
	var ai, aS, aT, aj, aU, aV, ak, aW, aX, aY, aZ, B, a0, a1, al, a2 int32
	var a3, am, an, a4, a5, ao, a6, a7, ap, a8, a9, ba, bb, C, bc, bd int32
	var aq, be int32
	var bf int64
	_, _, _, _, _ = aK, a0, a2, bc, be
	D = 0
	as = m.G0
	e = as - 32
	m.G0 = e
	at = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(at+160)))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(D)
	av = 259
	*(*uint16)(unsafe.Add(a, uint32(e)+29)) = uint16(av)
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25400140
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	F = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if F == D {
		goto c
	}
	c = F
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	if p != 0 {
		goto h
	}
	K = 0
i:
	*(*int64)(unsafe.Add(a, uint32(c)+1844)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2320)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+1848)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1840)) = j
	bf = *(*int64)(unsafe.Add(a, uint32(c)+1832))
	*(*int64)(unsafe.Add(a, uint32(c)+1832)) = bf&-256 + 286
	L = *(*int32)(unsafe.Add(a, uint32(c)+1740))
	if L == j {
		goto d
	}
	d = L
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+20))))
	if aA&255 != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	O = Fn1044(m, f+5328)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+1740))
	if aG == d {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = -2
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(q&R)+4)) = r | q&S
	*(*int32)(unsafe.Add(a, uint32(r&R)+8)) = q | r&S
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	s = 0
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	T = k & 128
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	U = k & 15
	if U == s {
		u = s
		v = s
		goto a
	}
	V = m.G1
	l = V + 52
	aI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	if aI != W&1073741823 {
		y = 63
		goto b
	}
	if k&3 != 1 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	if X == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))) = X - 1
	z = 0
o:
	if z != 0 {
		goto p
	}
q:
	if N&1 != 0 {
		goto d
	}
	ab = N & -2
	if ab != 0 {
		d = ab
		goto j
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+1748))
	if ac != 0 {
		goto r
	}
	af = 0
s:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1748)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+1744)) = af
	A = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if A == ag {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if aP == aQ {
		c = A
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = au
	m.G0 = e + 32
	m.StepsLeft = b
	return
p:
	a3 = m.G1
	am = 40
	*(*int32)(unsafe.Add(a, uint32(a3+am))) = z
	an = 8530192
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+am)))
	m.StepsLeft = b - 1
	ao = Fn927(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a6 < 0 {
		goto t
	}
	m.StepsLeft = b - 1
	a7 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ap = a7
u:
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
	a9 = *(*int32)(unsafe.Add(a, _consts[37]))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ba == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bb = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	C = 25925896
	m.StepsLeft = b - 1
	bc = Fn985(m, an, bb, 1, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, C)
	a = m.M
	b = m.StepsLeft
v:
	m.StepsLeft = b - 1
	bd = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	aq = 25925896
	m.StepsLeft = b - 1
	be = Fn985(m, ao, bd, 1, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = a9
	*(*int32)(unsafe.Add(a, _consts[36])) = a8
	if base.B2i32(ap == 0) == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aR = m.G1
	ah = 40
	*(*int32)(unsafe.Add(a, uint32(aR+ah))) = O
	ai = 8530256
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS+ah)))
	m.StepsLeft = b - 1
	aj = Fn927(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, _consts[35]))
	if aU < 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aV = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ak = aV
z:
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	aX = *(*int32)(unsafe.Add(a, _consts[37]))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if aY == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aZ = Fn1018(m, ai)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	a0 = Fn985(m, ai, aZ, 1, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, B)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	a1 = Fn1018(m, aj)
	a = m.M
	b = m.StepsLeft
	al = 25925896
	m.StepsLeft = b - 1
	a2 = Fn985(m, aj, a1, 1, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = aX
	*(*int32)(unsafe.Add(a, _consts[36])) = aW
	if base.B2i32(ak == 0) == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	G = int32(1) << (uint(32-ax) % 32)
	h = p
	H = G
	i = p + G<<2 + 16
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ay) < 2 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if i == I {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	J = H - 1
	if J != 0 {
		h = h + 4
		H = J
		i = i + 24
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	K = az
	goto i
k:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, d, e+4)
	a = m.M
	b = m.StepsLeft
	aD = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+20)), uint32(aD))
	goto q
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&1 != 0 {
		goto E
	}
	Q = P & -2
F:
	*(*int32)(unsafe.Add(a, uint32(c)+1740)) = Q
	goto n
E:
	Q = 0
	goto F
b:
	z = y
	goto o
a:
	aa = f + 5332
G:
	ar++
	if ar&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	aJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(w), base.Ui32(u)))
	if w != aJ {
		goto G
	}
	x = 0
	if base.B2i32(U == x)|base.B2i32(T == x) == x {
		goto H
	}
I:
	n = 0
	if base.B2i32(aH == n)&base.B2i32(n <= w) != 0 {
		y = n
		goto b
	}
	aK = base.AtomicNotify(m, aa, int32(0), int32(1))
	y = n
	goto b
e:
	if T != 0 {
		goto J
	}
K:
	Y = W << 1 & (k << 29) >> 31 & 2147483647
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	if t == V+124 {
		u = Y
		v = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t-4))) = Z
	u = Y
	v = l
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = f + 5344
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = 0
	goto I
r:
	g = ac
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, g, e+4)
	a = m.M
	b = m.StepsLeft
	aN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+20)), uint32(aN))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad&1 != 0 {
		goto M
	}
	ae = ad & -2
	if ae != 0 {
		g = ae
		goto L
	}
M:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+1748))
	af = aO
	goto s
y:
	ak = 0
	goto z
B:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto C
t:
	ap = 0
	goto u
w:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto x
}
func Fn3776(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, B, c, C, av, aw, D, E, ax, k, F, G, ay, l, n, H int32
	var I, d, J, az, g, K, L, aA, N, aB, O, aC, P, h, Q, aD int32
	var R, S, T, U, V, e, f, W, X, Y, Z, o, i, aa, p, ab int32
	var ac, ad, q, ae, af, r, ag, ah, s, t, u, v, ai, aj, w, aE int32
	var aF, aG, aH, ak, al, aI, x, y, am, an, ao, aJ, j, aK, ap, aq int32
	var aL, z, aM, aN, aO int32
	var aP, ar, as, at, aQ, A int64
	_ = aO
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if au != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = aP + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = 32 - aw
	E = int32(1) << (uint(D) % 32)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax != 0 {
		goto c
	}
	k = 0
d:
	if uint32(C+av) < uint32(int32(uint32(k*3)>>2)) {
		goto a
	}
	F = 2
	if uint32(C) < uint32(int32(uint32(k)>>(uint(F)%32))) {
		goto e
	}
	G = E
f:
	m.StepsLeft = b - 1
	ay = Fn3768(m, c, G)
	a = m.M
	b = m.StepsLeft
	if ay != 2 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar + 256
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == l {
		goto a
	}
	H = 32 - base.I32_wrap_i64(ar)&255
	I = int32(1) << (uint(H) % 32)
	if 2 <= uint32(H) {
		goto g
	}
	h = n
	Q = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD & -2
	R = Q - 1
	if R != 0 {
		h = h + 4
		Q = R
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	T = base.I32_wrap_i64(as) & 255
	U = 32 - T
	V = T
	e = S
	f = l
	W = U
	X = int32(1) << (uint(U) % 32)
	at = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 2
	Z = f << (uint(Y) % 32)
	o = e + Z
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = 0
	if base.B2i32(uint32(Y) <= uint32(i))&base.B2i32(i&1 == aa) == aa {
		goto k
	}
	p = int32(uint32(i) >> (uint(V) % 32))
	ab = e + p<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac&1 != 0 {
		goto l
	}
	s = p
	t = ac
	u = ab
m:
	if s != f {
		goto n
	}
	ak = i
	al = t
o:
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	*(*int32)(unsafe.Add(a, uint32(u))) = ak | 1
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = aI
	y = f
	A = aQ
p:
	if x == 0 {
		goto a
	}
	am = base.I32_wrap_i64(A) & 255
	an = 32 - am
	ao = int32(1) << (uint(an) % 32)
	if uint32(y) < uint32(ao) {
		V = am
		e = x
		f = y
		W = an
		X = ao
		at = A
		goto j
	}
a:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aJ != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = aK << 2
	if 12 <= uint32(ap) {
		goto q
	}
	z = 4
r:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aM == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if int32(uint32(z)>>(uint(32-aN)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aO = Fn3768(m, j, z)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	k = E
	goto d
e:
	G = F << (uint(D) % 32)
	goto f
g:
	d = n
	J = I & -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(d))) = az & g
	K = 4
	L = d + K
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA & g
	N = d + 8
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB & g
	O = d + 12
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aC & g
	P = J - K
	if P != 0 {
		d = d + 16
		J = P
		goto s
	}
	goto i
k:
	x = e
	y = f + 1
	A = at
	goto p
l:
	ad = -1
	q = 1
	ae = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	r = (q + ae) & int32(int64(ad<<(uint(W)%32))^int64(ad))
	ag = e + r<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&af != 0 {
		q = q + af
		ae = r
		goto t
	}
	s = r
	t = ah
	u = ag
	goto m
n:
	v = 2
	ai = e + X<<(uint(v)%32)
	aj = ai + s<<(uint(v)%32)
	w = ai + Z
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if uint32(v) <= uint32(t) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = aH
	al = aG
	goto o
u:
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	goto v
q:
	aq = 1
	aL = base.I32_div_u_s(ap|2, int32(3))
	z = aq << (uint(0-base.I32_clz(aL-aq)) % 32)
	goto r
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, c, au, d, z, h, A, e, B, i, C, j, D, E, F, G int32
	var av, H, I, J, K, L, k, l, n, N, O, aw, P, Q, R, S int32
	var T, U, ax, f, V, ay, az, W, X, o, Y, aA, Z, g, p, aa int32
	var q, r, ab, ac, ad, ae, af, s, t, ag, u, v, w, aB, ah, ai int32
	var x, aC, aj, ak, aD, al, am, an, aE, ao, ap, aF, y, aq, ar, aG int32
	var aH, as int64
	at = m.G0
	c = at - 16
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if au == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = -2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = h * -480352335
	if uint32(A) <= 1 {
		goto d
	}
	e = A & z
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	i = int32(uint32(e) >> (uint(B) % 32))
	C = d + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto a
	}
	D = 32 - B
	if d != 0 {
		goto f
	}
	E = 0
g:
	F = d + E<<2
	if e == j&-2 {
		goto h
	}
i:
	H = -1
	I = int32(int64(H<<(uint(D)%32)) ^ int64(H))
	J = I & (i + 1)
	K = d + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto a
	}
	k = 2
	l = L
	n = J
	N = K
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto k
	}
l:
	P = (k + n) & I
	Q = d + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		k = k + 1
		l = R
		n = P
		N = Q
		goto j
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	e = z
	goto e
f:
	E = int32(1) << (uint(D) % 32)
	goto g
b:
	if uint32(S) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = aH
	ax = m.G0
	f = ax - 16
	m.G0 = f
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	V = base.I32_wrap_i64(as)
	ay = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn2560(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	X = 32 - W
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = -2
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = aA * -480352335
	if uint32(Z) <= 1 {
		goto m
	}
	g = Z & Y
n:
	p = int32(uint32(g) >> (uint(W) % 32))
	aa = 2
	q = o + p<<(uint(aa)%32)
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) < uint32(aa) {
		goto o
	}
	ac = -1
	ad = p
	ae = q
	af = r
	s = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af | t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = (ad + s) & int32(int64(ac<<(uint(X)%32))^int64(ac))
	v = ag + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(w) {
		ad = u
		ae = v
		af = w
		s = s + t
		goto p
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ah = v
	ai = w
	x = ag + int32(1)<<(uint(32-aB)%32)<<2 + u<<3
q:
	if ai == 1 {
		goto r
	}
	ak = g
s:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 1
	am = aD + al
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ao = 32 - aE
	ap = al << (uint(ao) % 32)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF != 0 {
		goto t
	}
	y = 0
u:
	if uint32(am+an) < uint32(int32(uint32(y*3)>>2)) {
		goto c
	}
	aq = 2
	if uint32(an) < uint32(int32(uint32(y)>>(uint(aq)%32))) {
		goto v
	}
	ar = ap
w:
	m.StepsLeft = b - 1
	aG = Fn3862(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	if aG != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3866(m, l0)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 16
	goto a
h:
	G = F + i<<3
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if av == h {
		S = j
		T = C
		U = G
		goto b
	}
	goto i
k:
	O = F + n<<3
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw == h {
		S = l
		T = N
		U = O
		goto b
	}
	goto l
m:
	g = Y
	goto n
o:
	if o != 0 {
		goto x
	}
	ab = 0
y:
	ah = q
	ai = r
	x = o + ab<<2 + p<<3
	goto q
x:
	ab = int32(1) << (uint(X) % 32)
	goto y
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC - aj
	ak = g | aj
	goto s
t:
	y = ap
	goto u
v:
	ar = aq << (uint(ao) % 32)
	goto w
}
func Fn3943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, bk, bl, c, G, H, q, I, bm, ae, g, af, h, bn, J, r int32
	var K, s, l, ag, ah, ai, aj, ak, t, al, bo, L, am, an, ao, bp int32
	var bq, ap, aq, N, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, ar, u, as, at, n, au, av, aw int32
	var ax, d, ay, az, aA, O, v, bL, w, bM, bN, x, P, Q, R, bO int32
	var bP, S, i, bQ, bR, bS, aB, bT, aC, bU, bV, aD, aE, aF, aG, aH int32
	var aI, T, bW, bX, bY, aJ, y, aK, aL, o, aM, aN, aO, aP, e, aQ int32
	var aR, aS, U, z, bZ, A, b0, b1, B, V, W, X, b2, b3, Y, j int32
	var b4, b5, b6, aT, b7, aU, b8, b9, aV, aW, aX, aY, aZ, a0, ca, cb int32
	var cc, a1, C, a2, a3, p, a4, a5, a6, a7, f, a8, a9, ba, Z, D int32
	var cd, E, ce, cf, F, aa, ab, ac, cg, ch, ad, k, ci, cj, ck, bb int32
	var cl, bc, cm, cn, bd, be, bf, bg, bh, bi, co, cp, cq int32
	var cr int64
	bj = l1
	bk = l2
	bl = m.G0
	c = bl - 16
	m.G0 = c
	G = l0 + 72
	if l10 != 0 {
		goto l
	}
	H = G
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = q + 48
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bm-ae) < uint32(I) {
		goto n
	}
	ap = ae
	aq = q
o:
	if l11 != 0 {
		goto p
	}
	N = G
q:
	br = 59
	*(*uint8)(unsafe.Add(a, uint32(ap+aq))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(bs+bt+2))) = uint16(bj)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(bu+bv+4))) = uint16(bk)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bw+bx+8))) = l3
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(by+bz+12))) = l4
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bA+bB+16))) = l5
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bC+bD+20))) = l6
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bE+bF+24))) = l7
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bG+bH+28))) = l8
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bI+bJ+32))) = l9
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ar = bK + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	if u&1 != 0 {
		goto r
	}
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ar << (uint(aG) % 32)
	if uint32(u) < 4294967294 {
		goto s
	}
	aH = 0
t:
	aI = aH
u:
	if l12 != 0 {
		goto v
	}
	T = G
w:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bW+bX+36))) = aI
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aJ = bY + 40
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	if y&1 != 0 {
		goto x
	}
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ << (uint(aY) % 32)
	if uint32(y) < 4294967294 {
		goto y
	}
	aZ = 0
z:
	a0 = aZ
A:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(ca+cb+40))) = a0
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1 = cc + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	C = *(*int32)(unsafe.Add(a, uint32(T)))
	if C&1 != 0 {
		goto B
	}
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 << (uint(bg) % 32)
	if uint32(C) < 4294967294 {
		goto C
	}
	bh = 0
D:
	bi = bh
E:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(co+cp+44))) = bi
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cq + 48
	m.G0 = c + 16
	m.StepsLeft = b
	return
l:
	H = l10
	goto m
n:
	g = l0 + 32
	af = 1024
	if uint32(I) < uint32(af) {
		h = af
		goto b
	}
	if uint32(I) <= 1048576 {
		h = int32(1) << (uint(0-base.I32_clz(q+47)) % 32)
		goto b
	}
	h = (q + 1048623) & -1048576
b:
	bn = m.G0
	J = bn - 32
	m.G0 = J
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = r - K
	if uint32(s) < uint32(h) {
		goto F
	}
	if uint32(s) <= uint32(h) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h + K
a:
	m.G0 = J + 32
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = bq
	aq = bp
	goto o
G:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	l = h - s
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= uint32(ag-r) {
		goto H
	}
	if h < 0 {
		goto G
	}
	ah = ag - K
	ai = ah << 1
	if uint32(h) < uint32(ai) {
		goto I
	}
	aj = h
J:
	if 1073741823 <= uint32(ah) {
		goto K
	}
	ak = aj
L:
	m.StepsLeft = b - 1
	t = Fn3894(m, J+12, ak, s, l0+48)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = al + l
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = bo + (L - am)
	ao = am - L
	if ao != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	cr = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cr
	goto a
H:
	if l != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r + l
	goto a
Q:
	base.MemoryFill(m, r, int32(0), l)
	goto R
I:
	aj = ai
	goto J
K:
	ak = 2147483647
	goto L
M:
	base.MemoryFill(m, al, int32(0), l)
	goto N
O:
	base.MemoryCopy(m, an, L, ao)
	goto P
p:
	N = l11
	goto q
r:
	as = int32(uint32(u) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = c + 8
	n = l0 + 56
	au = c + 4
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if av == 0 {
		goto S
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
		goto T
	}
	if ax <= ay {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		d = aA
		goto c
	}
	O = d
	v = d + 4
d:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(bM) <= 23 {
		goto V
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Q = (0-P)&7 + P
	R = Q + 24
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bO) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	if Q != 0 {
		i = Q
		goto W
	}
e:
	m.StepsLeft = b - 1
	bP = Fn2611(m, w, 24)
	a = m.M
	b = m.StepsLeft
	S = bP
X:
	if S == 0 {
		goto Y
	}
	i = S
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if aB != 0 {
		goto Z
	}
	aC = i
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bU, aC)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bV + aD
	aE = i
	aF = aD
ab:
	*(*uint8)(unsafe.Add(a, uint32(at)+4)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(at))) = aE
	aI = as
	goto u
Y:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aw = l0 + 60
	O = aw
	v = aw
	goto d
T:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az != 0 {
		d = az
		goto c
	}
	O = d
	v = d
	goto d
U:
	aE = d
	aF = 0
	goto ab
V:
	m.StepsLeft = b - 1
	bN = Fn2612(m, w, 24)
	a = m.M
	b = m.StepsLeft
	S = bN
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = bT
	goto aa
s:
	aH = int32(uint32(u) >> (uint(aG) % 32))
	goto t
v:
	T = l12
	goto w
x:
	aK = int32(uint32(y) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = c + 8
	o = l0 + 56
	aM = c + 4
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aN == 0 {
		goto ac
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
		goto ad
	}
	if aP <= aQ {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aS != 0 {
		e = aS
		goto f
	}
	U = e
	z = e + 4
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(b0) <= 23 {
		goto af
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = (0-V)&7 + V
	X = W + 24
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(b2) < uint32(X))|base.B2i32(uint32(X) < uint32(V)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = X
	if W != 0 {
		j = W
		goto ag
	}
h:
	m.StepsLeft = b - 1
	b3 = Fn2611(m, A, 24)
	a = m.M
	b = m.StepsLeft
	Y = b3
ah:
	if Y == 0 {
		goto ai
	}
	j = Y
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b5
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if aT != 0 {
		goto aj
	}
	aU = j
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	Fn3977(m, b8, aU)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b9 + aV
	aW = j
	aX = aV
al:
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(aL))) = aW
	a0 = aK
	goto A
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aO = l0 + 60
	U = aO
	z = aO
	goto g
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR != 0 {
		e = aR
		goto f
	}
	U = e
	z = e
	goto g
ae:
	aW = e
	aX = 0
	goto al
af:
	m.StepsLeft = b - 1
	b1 = Fn2612(m, A, 24)
	a = m.M
	b = m.StepsLeft
	Y = b1
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	aU = b7
	goto ak
y:
	aZ = int32(uint32(y) >> (uint(aY) % 32))
	goto z
B:
	a2 = int32(uint32(C) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	a3 = c + 8
	p = l0 + 56
	a4 = c + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a5 == 0 {
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a7 < a8 {
		goto an
	}
	if a7 <= a8 {
		goto ao
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ba != 0 {
		f = ba
		goto i
	}
	Z = f
	D = f + 4
j:
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	E = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(ce) <= 23 {
		goto ap
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ab = (0-aa)&7 + aa
	ac = ab + 24
	cg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cg) < uint32(ac))|base.B2i32(uint32(ac) < uint32(aa)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ac
	if ab != 0 {
		k = ab
		goto aq
	}
k:
	m.StepsLeft = b - 1
	ch = Fn2611(m, E, 24)
	a = m.M
	b = m.StepsLeft
	ad = ch
ar:
	if ad == 0 {
		goto as
	}
	k = ad
aq:
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if bb != 0 {
		goto at
	}
	bc = k
au:
	cm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn3977(m, cm, bc)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cn + bd
	be = k
	bf = bd
av:
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(a3))) = be
	bi = a2
	goto E
as:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a6 = l0 + 60
	Z = a6
	D = a6
	goto j
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 != 0 {
		f = a9
		goto i
	}
	Z = f
	D = f
	goto j
ao:
	be = f
	bf = 0
	goto av
ap:
	m.StepsLeft = b - 1
	cf = Fn2612(m, E, 24)
	a = m.M
	b = m.StepsLeft
	ad = cf
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	bc = cl
	goto au
C:
	bh = int32(uint32(C) >> (uint(bg) % 32))
	goto D
}
func Fn4065(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, I, J, f, K, b, h, j, s, L, t, u, N, v, O, k int32
	var P, w, Q, R, S, T, U, V, l, x, W, n, X, y, Y, z int32
	var Z, aa, ab, g, ac, c, i, o, A, ad, B, C, ae, D, af, p int32
	var ag, E, ah, ai, aj, ak, al, am, q, F, an, r, ao, G, ap, H int32
	var aq, ar, as, at, au int32
	e = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(K)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(s) <= uint32(j) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(e) <= uint32(L) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if w&3 != 0 {
		goto c
	}
	Q = w | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	m.StepsLeft = d - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, f, l0)
	a = m.M
	d = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	U = T&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(U)
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	y = l | X&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(y)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	z = (l|Y)&8 | y&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(z)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	aa = z&239 | (l|Z)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	g = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	i = *(*int32)(unsafe.Add(a, uint32(c)+104))
	o = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = o
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(A) <= uint32(o) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(e) <= uint32(ad) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if E&3 == 0 {
		goto i
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	G = q | ao&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(G)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	H = (q|ap)&8 | G&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(H)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	ar = H&239 | (q|aq)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at)+19)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(au)
	m.G0 = e
	m.StepsLeft = d
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t != 0 {
		goto k
	}
l:
	k = 1
e:
	if uint32(s) <= uint32(j) {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+92+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if uint32(P) < uint32(e) {
		goto g
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto c
k:
	u = 2
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = *(*int32)(unsafe.Add(a, uint32(N)+568))
	if v == 0 {
		k = u
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+296))
	if O != v {
		k = u
		goto e
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	goto n
a:
	m.G0 = e
	m.StepsLeft = d
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if B != 0 {
		goto o
	}
p:
	p = 1
f:
	if uint32(A) <= uint32(o) {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+92+p<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	if uint32(ag) < uint32(e) {
		goto h
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto a
o:
	C = 2
	ae = *(*int32)(unsafe.Add(a, uint32(c)+112))
	D = *(*int32)(unsafe.Add(a, uint32(ae)+568))
	if D == 0 {
		p = C
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)+296))
	if af != D {
		p = C
		goto f
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	goto r
i:
	ah = E | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.StepsLeft = d - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, g, l0)
	a = m.M
	d = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	al = ak&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(al)
	goto j
}
func Fn4086(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, k, Z, aa, l, r, s, t, ab, ac, u, H, I, J, g int32
	var K, ad, n, ae, af, L, ag, v, N, w, O, ah, P, o, Q, p int32
	var x, ai, y, aj, h, z, e, A, ak, q, B, al, R, am, an, ao int32
	var ap, aq, ar, as, S, T, at, c, C, au, av, d, D, aw, ax, U int32
	var E, i, f, ay, F, G, az, V, aA, aB, aC, aD, aE, aF, aG, W int32
	var X int32
	if l1 != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.StepsLeft = b
	return
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = p & x
	*(*int32)(unsafe.Add(a, uint32(ax+U<<2))) = Q
	E = U
	i = o
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = ay & x
	if E == F {
		goto h
	}
	G = F << 2
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = G + az
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if aA != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = i
	W = F
	X = f
j:
	E = W
	i = X
	goto b
k:
	av = m.G0
	d = av - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	D = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, D, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	aw = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn973(m, aw, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = D
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G0
	c = at - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8398187
	C = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, C, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	au = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn973(m, au, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = C
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 1073741823 < uint32(l1) {
		goto c
	}
	j = l1 << 2
	if j < 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(Z) < uint32(j) {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = (0-r)&7 + r
	t = s + j
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ab) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	if s != 0 {
		H = s
		goto m
	}
d:
	m.StepsLeft = b - 1
	ac = Fn2611(m, k, j)
	a = m.M
	b = m.StepsLeft
	u = ac
n:
	if u == 0 {
		goto k
	}
	H = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = l1 & 3
	J = 0
	if 4 <= uint32(l1) {
		goto o
	}
	N = J
p:
	w = N << 2
	O = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ah+w))) = 0
	P = O - 1
	if P != 0 {
		w = w + 4
		O = P
		goto q
	}
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto a
	}
	Q = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	x = l1 - 1
	if l1&x == 0 {
		goto g
	}
	if uint32(l1) <= uint32(p) {
		goto s
	}
	y = p
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aj+y<<2))) = Q
	h = o
	z = y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l1) <= uint32(A) {
		goto u
	}
	q = A
v:
	if z == q {
		goto w
	}
	B = q << 2
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = B + al
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if am != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	S = e
	T = q
y:
	h = S
	z = T
	goto e
l:
	m.StepsLeft = b - 1
	aa = Fn2612(m, k, j)
	a = m.M
	b = m.StepsLeft
	u = aa
	goto n
o:
	g = 12
	K = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(ad+g-12))) = n
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ae+g-8))) = n
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(af+g-L))) = n
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag+g))) = n
	v = K + L
	if l1&1073741820 != v {
		g = g + 16
		K = v
		goto z
	}
	if I == 0 {
		goto r
	}
	N = v
	goto p
s:
	ai = base.I32_rem_u_s(p, l1)
	y = ai
	goto t
u:
	ak = base.I32_rem_u_s(A, l1)
	q = ak
	goto v
w:
	h = e
	goto e
x:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+B)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+B)))
	*(*int32)(unsafe.Add(a, uint32(as))) = e
	S = h
	T = z
	goto y
h:
	i = f
	goto b
i:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+G)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+G)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = f
	W = E
	X = i
	goto j
}
func Fn4484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, Z, aa, h, x, ab, ac, ad, y, ae, z, af, ag, i int32
	var A, B, ah, ai, aj, j, C, ak, al, am, D, an, E, ao, ap, k int32
	var F, G, aq, g, l, H, I, ar, J, K, n, L, o, N, p, as int32
	var O, q, P, at, au, r, Q, av, aw, ax, R, ay, S, T, az, d int32
	var s, aA, aB, e, t, aC, aD, f, u, aE int32
	var U, V, aF, v, W, aG, w int64
	X = m.G0
	c = X - 16
	m.G0 = c
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+43)))
	if Y&4 == 0 {
		goto b
	}
	if l2 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(af) <= uint32(z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = ag
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = i + A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah&A != 0 {
		i = B
		goto g
	}
b:
	if l3 != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ao) <= uint32(E) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = ap
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = k + F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aq&F != 0 {
		k = G
		goto i
	}
j:
	if uint32(l5) < uint32(l4) {
		goto k
	}
	g = 0
l:
	if uint32(g) < uint32(l4) {
		goto m
	}
	q = g
n:
	if uint32(q) < uint32(l5) {
		goto o
	}
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aD = m.G0
	f = aD - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8532761
	u = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, u, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aE = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn973(m, aE, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = u
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aB = m.G0
	e = aB - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8532761
	t = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, t, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	aC = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn973(m, aC, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = t
	base.Wasm_trap_unreachable()
	for {
	}
s:
	az = m.G0
	d = az - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8532761
	s = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, s, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	aA = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn973(m, aA, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = s
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aa) <= uint32(Z) {
		goto a
	}
	h = c + 4
	m.StepsLeft = b - 1
	Fn4698(m, h, l0)
	a = m.M
	b = m.StepsLeft
	x = 0
	m.StepsLeft = b - 1
	ab = Fn4941(m, l0, h, x)
	a = m.M
	b = m.StepsLeft
	if ab == x {
		goto t
	}
u:
	m.StepsLeft = b - 1
	U = Fn4943(m, l0, c+4, 0)
	a = m.M
	b = m.StepsLeft
	if U&-4294967296 != -498216206336 {
		goto b
	}
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(U)
	goto b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ac == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn4942(m, l0, l7)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto s
	}
	y = 0
	m.StepsLeft = b - 1
	ae = Fn4941(m, l0, h, y)
	a = m.M
	b = m.StepsLeft
	if ae == y {
		goto b
	}
	goto u
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aj) <= uint32(ai) {
		goto a
	}
	j = c + 4
	m.StepsLeft = b - 1
	Fn4698(m, j, l0)
	a = m.M
	b = m.StepsLeft
	C = 0
	m.StepsLeft = b - 1
	ak = Fn4941(m, l0, j, C)
	a = m.M
	b = m.StepsLeft
	if ak == C {
		goto v
	}
w:
	m.StepsLeft = b - 1
	aF = Fn4943(m, l0, c+4, 0)
	a = m.M
	b = m.StepsLeft
	v = aF
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	goto j
v:
	V = -523986010112
	al = *(*int32)(unsafe.Add(a, uint32(l7)))
	if al == 0 {
		v = V
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn4942(m, l0, l7)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto r
	}
	D = 0
	m.StepsLeft = b - 1
	an = Fn4941(m, l0, j, D)
	a = m.M
	b = m.StepsLeft
	if an == D {
		v = V
		goto c
	}
	goto w
k:
	g = l4
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(H) < uint32(l) {
		goto x
	}
	I = H
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = g
	K = ar
	n = l
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == I {
		goto a
	}
	L = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	o = K
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	p = o + N
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if as&N != 0 {
		o = p
		goto A
	}
	O = J + 1
	if O != l4 {
		J = O
		K = p
		n = L
		goto z
	}
	q = l4
	goto n
x:
	I = l
	goto y
o:
	P = l5 - q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(au) <= uint32(at) {
		goto a
	}
	r = c + 4
	m.StepsLeft = b - 1
	Fn4698(m, r, l0)
	a = m.M
	b = m.StepsLeft
	Q = 0
	m.StepsLeft = b - 1
	av = Fn4941(m, l0, r, Q)
	a = m.M
	b = m.StepsLeft
	if av == Q {
		goto C
	}
d:
	m.StepsLeft = b - 1
	aG = Fn4943(m, l0, c+4, 0)
	a = m.M
	b = m.StepsLeft
	w = aG
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 8
	*(*int64)(unsafe.Add(a, uint32(S))) = w
	T = P - 1
	if T != 0 {
		P = T
		goto B
	}
	goto p
C:
	W = -523986010112
	aw = *(*int32)(unsafe.Add(a, uint32(l7)))
	if aw == 0 {
		w = W
		goto e
	}
	m.StepsLeft = b - 1
	ax = Fn4942(m, l0, l7)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto q
	}
	R = 0
	m.StepsLeft = b - 1
	ay = Fn4941(m, l0, r, R)
	a = m.M
	b = m.StepsLeft
	if ay == R {
		w = W
		goto e
	}
	goto d
	goto d
}
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, g, aD, n, A, h, W, aE, o, aF, p, B, d, X, Y int32
	var C, aG, Z, aH, aa, q, D, aI, ab, ac, E, ad, ae, F, af, i int32
	var ag, aJ, aK, r, G, H, I, aL, aM, J, e, K, f, aN, ah, s int32
	var L, aO, ai, aj, N, ak, al, O, am, j, aP, aQ, an, ao, aR, aS int32
	var aT, ap, t, P, aU, aq, ar, Q, as, at, R, au, k, aV, aW, av int32
	var aw, aX, ax, ay, az, S, l, T, u, aY, aA, aB, aZ, a0, U, a1 int32
	var a2, a3, v, a4, aC, a5, w, a6, a7, x, a8, a9, y, ba, bb, z int32
	var bc int32
	_ = aF
	V = 0
	c = l0 + 60
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto k
	}
	d = V
l:
	X = l1 & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	C = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	if uint32(aG) < 600 {
		goto m
	}
	Z = Y + 1400
n:
	m.StepsLeft = b
	return Z
o:
	bb = m.G0
	z = bb - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	m.StepsLeft = b - 1
	bc = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bc
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a9 = m.G0
	y = a9 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y))) = l - 1
	m.StepsLeft = b - 1
	ba = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = ba
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a7 = m.G0
	x = a7 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	m.StepsLeft = b - 1
	a8 = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = a8
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aC = 0
	a5 = m.G0
	w = a5 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	m.StepsLeft = b - 1
	a6 = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = a6
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a3 = m.G0
	v = a3 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	m.StepsLeft = b - 1
	a4 = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = a4
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(g+1) <= uint32(aH) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa != 4 {
		goto t
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = aI << 2
	if ab != 0 {
		goto v
	}
w:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	i = ac
a:
	if i != 0 {
		goto e
	}
	m.StepsLeft = b
	return 0
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	n = V
	A = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(uint32(A-n)>>1) + n
	if uint32(g) <= uint32(h) {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(aD+h<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	o = aE & 536870911
	if l2 == o {
		Z = W
		goto n
	}
	aF = base.B2i32(uint32(l2) < uint32(o))
	if uint32(l2) < uint32(o) {
		goto y
	}
	p = A
z:
	if uint32(l2) < uint32(o) {
		goto A
	}
	B = h + 1
B:
	if p != B {
		n = B
		A = p
		goto x
	}
	d = p
	goto l
y:
	p = h
	goto z
A:
	B = n
	goto B
e:
	ag = l0 + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aJ) <= 23 {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = (0-G)&7 + G
	I = H + 24
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aL) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	if H != 0 {
		e = H
		goto g
	}
f:
	m.StepsLeft = b - 1
	aM = Fn2611(m, ag, 24)
	a = m.M
	b = m.StepsLeft
	J = aM
D:
	if J != 0 {
		e = J
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	af = Fn1064(m, aa, F<<2)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	i = 1
	goto a
F:
	E = 1
	ad = 3
	ae = q << (uint(ad) % 32)
	F = q<<(uint(E)%32) | base.B2i32(uint32(ad) < uint32(E<<(uint(0-base.I32_clz(ae-E))%32)-ae))
	goto h
t:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		F = 1
		goto h
	}
	if uint32(q) <= 268435455 {
		goto F
	}
	i = 0
	goto a
u:
	i = 0
	goto a
v:
	base.MemoryCopy(m, D, int32(4), ab)
	goto w
E:
	i = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2 & 536870911
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == d {
		goto G
	}
	if f == 0 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K+f<<2-4)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aT == f {
		goto H
	}
	av = K
	aw = f
I:
	*(*int32)(unsafe.Add(a, uint32(aw<<2+av))) = aS
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = 1
	ay = aX + ax
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ay
	az = f - ax
	if uint32(d) < uint32(az) {
		goto J
	}
	U = ay
K:
	if uint32(U) <= uint32(d) {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a1+d<<2))) = e
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93]))) = a2 + 1
	m.StepsLeft = b
	return e
C:
	m.StepsLeft = b - 1
	aK = Fn2612(m, ag, 24)
	a = m.M
	b = m.StepsLeft
	J = aK
	goto D
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aN == d {
		goto L
	}
	an = K
	ao = d
M:
	*(*int32)(unsafe.Add(a, uint32(an+ao<<2))) = e
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aR + 1
	goto d
L:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 4 {
		goto N
	}
	m.StepsLeft = b - 1
	L = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = aO << 2
	if ai != 0 {
		goto P
	}
Q:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	j = aj
b:
	if j == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	an = aQ
	ao = aP
	goto M
i:
	m.StepsLeft = b - 1
	am = Fn1064(m, ah, O<<2)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	j = 1
	goto b
S:
	N = 1
	ak = 3
	al = s << (uint(ak) % 32)
	O = s<<(uint(N)%32) | base.B2i32(uint32(ak) < uint32(N<<(uint(0-base.I32_clz(al-N))%32)-al))
	goto i
N:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		O = 1
		goto i
	}
	if uint32(s) <= 268435455 {
		goto S
	}
	j = 0
	goto b
O:
	j = 0
	goto b
P:
	base.MemoryCopy(m, L, int32(4), ai)
	goto Q
R:
	j = 0
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 4 {
		goto T
	}
	m.StepsLeft = b - 1
	P = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = aU << 2
	if aq != 0 {
		goto V
	}
W:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	k = ar
c:
	if k == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = aV
	aw = aW
	goto I
j:
	m.StepsLeft = b - 1
	au = Fn1064(m, ap, R<<2)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	k = 1
	goto c
Y:
	Q = 1
	as = 3
	at = t << (uint(as) % 32)
	R = t<<(uint(Q)%32) | base.B2i32(uint32(as) < uint32(Q<<(uint(0-base.I32_clz(at-Q))%32)-at))
	goto j
T:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 0 {
		R = 1
		goto j
	}
	if uint32(t) <= 268435455 {
		goto Y
	}
	k = 0
	goto c
U:
	k = 0
	goto c
V:
	base.MemoryCopy(m, P, int32(4), aq)
	goto W
X:
	k = 0
	goto c
J:
	S = f<<2 - 4
	l = az
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = l - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(u) <= uint32(T) {
		goto p
	}
	if uint32(u) <= uint32(l) {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = aY + S
	aB = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(aA-aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ
	if uint32(d) < uint32(T) {
		S = S - aB
		l = T
		goto Z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	U = a0
	goto K
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, L, b, N, q, O, P, Q, R, S, i, T, U, V, j, W int32
	var X, k, Y, Z, aa, r, s, ab, ac, e, ad, ae, af, l, t, u int32
	var ag, ah, v, w, x, d, ai, aj, n, ak, al, am, an, o, ao, ap int32
	var y, z, aq, ar, as, A, B, C, at, au, av, aw, ax, ay, az, D int32
	var E, F, f, aA, aB int32
	var g, aC, G, H, aD, p, I, J, K, aE int64
	h = 0
	L = m.G0
	b = L - 128
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 32 | 4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	q = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = c - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4, b+48)
	a = m.M
	c = m.StepsLeft
	if Q == h {
		f = h
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if R == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if af&80 != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	t = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + 52
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	G = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l) | G
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 100
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	w = 8
	x = b + w
	d = b + 80
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(ai-16))) = aD
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(aj-w))) = p
	if p&-4294967296 != G {
		goto c
	}
	n = base.I32_wrap_i64(p)
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+6)))
	if an&2 == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(x)))
	if I&-4294967296 != -498216206336 {
		goto a
	}
	o = base.I32_wrap_i64(I)
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	y = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(y != 25515568)&base.B2i32(y != 25515592) != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(o+16)))
	if J&96 != 0 {
		goto a
	}
	z = base.I32_wrap_i64(J)
	if z&128|base.B2i32(z&7 == 6) != 0 {
		goto a
	}
	K = int64(*(*uint32)(unsafe.Add(a, uint32(o+32))))
	if K == 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(K))+8)))
	if aq&14 == 0 {
		goto c
	}
a:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(n+56)))
	A = *(*int32)(unsafe.Add(a, uint32(as)+840))
	if A != 0 {
		goto i
	}
	B = n
j:
	*(*int64)(unsafe.Add(a, uint32(ar-8))) = base.I64_extend_i32_u(B) | -498216206336
c:
	m.StepsLeft = c - 1
	C = Fn5155(m, l1, d, 0, 3)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto k
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = az
	E = ay
	F = C
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	f = F
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	m.G0 = b + 128
	m.StepsLeft = c
	return f
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1 + 12
	i = b + 88
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if j != 1 {
		goto n
	}
	m.StepsLeft = c - 1
	W = Fn5002(m, l1, l2, i)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		e = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = X
o:
	if k == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	r = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ab = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, i, l3, l4, l5)
	a = m.M
	c = m.StepsLeft
	e = ab
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	f = e
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	k = j
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
	e = 1
	goto d
e:
	m.StepsLeft = c - 1
	ac = Fn6978(m, l1, i, l3, l4, l5)
	a = m.M
	c = m.StepsLeft
	e = ac
	goto d
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aC
	f = 1
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
	D = u
	E = t
	F = 1
	goto m
i:
	B = A
	goto j
k:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int64)(unsafe.Add(a, uint32(at-16)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aE
	goto l
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, w, aa, x, ab, y, z, ac, A, ad, n, ae, o, af int32
	var B, C, D, ag, e, E, ah, ai, F, aj, ak, G, al, am, an, ao int32
	var d, h, H, I, ap, j, p, J, q, aq, f, r, K, L, ar, s int32
	var as, N, at, t, au, O, P, av, i, aw, ax, ay, az, Q, aA, aB int32
	var aC, aD, aE, R, S, k, aF, aG, aH, u, aI, aJ, T, aK, aL, aM int32
	var aN, U, V, aO, aP, W, v, aQ, aR, aS, aT, g, aU, X int32
	var l int64
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	w = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = w
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = base.B2i32(uint32(aa) <= uint32(w))
	if x == 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if y != 0 {
		goto k
	}
l:
	n = 1
d:
	if x == 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1304)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+1304)) = uint8(B)
	C = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, C, B)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(D < 2)|base.B2i32(D == 3) == 0 {
		goto o
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(o)+1304)) = uint8(af)
	g = C
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aU - X
	m.G0 = c + 32
	m.StepsLeft = b
	return g & X
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25436380
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ah == E {
		goto q
	}
	F = 1
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	m.StepsLeft = b - 1
	G = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, F, F, c+29)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(G)
	if G != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if al&1 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < am {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an == 2 {
		goto r
	}
	ao = m.G0
	d = ao - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = h & 7
	if H == 0 {
		goto s
	}
	I = 1
	if h&I != 0 {
		l = base.I64_extend_i32_u(int32(uint32(h)>>(uint(I)%32))) | -541165879296
		goto c
	}
	if H != 4 {
		l = -523986010112
		goto c
	}
	l = base.I64_extend_i32_u(h&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	m.StepsLeft = b - 1
	j = Fn6046(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	p = 0
	if j == p {
		i = p
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J&16 == 0 {
		goto t
	}
	f = j
	r = J
u:
	K = f + 8
	L = r & 64
	if r&1024 != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L != 0 {
		goto w
	}
	t = at
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t + au<<1
	O = d + 28
	m.StepsLeft = b - 1
	Fn6418(m, O, l0, d+20)
	a = m.M
	b = m.StepsLeft
	P = O
y:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	i = av
f:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	m.G0 = d + 32
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn11038(m, l0, 125, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
a:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ay == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aA == 1 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	g = aT
	goto b
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ab) < uint32(c) {
		goto e
	}
	goto j
k:
	z = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(a, uint32(ac)+568))
	if A == 0 {
		n = z
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)+296))
	if ad != A {
		n = z
		goto d
	}
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+92+n<<2)))
	if uint32(ae) < uint32(c) {
		goto e
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto p
q:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ai)
	goto a
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	l = base.I64_extend_i32_u(h) | -489626271744
	goto c
t:
	m.StepsLeft = b - 1
	q = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		i = p
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	f = q
	r = aq
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L != 0 {
		goto B
	}
	s = ar
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + as
	N = d + 28
	m.StepsLeft = b - 1
	Fn6424(m, N, l0, d+20)
	a = m.M
	b = m.StepsLeft
	P = N
	goto y
B:
	s = K
	goto C
w:
	t = K
	goto x
z:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	g = az
	goto b
A:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto D
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aD != 0 {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + R
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + R
	k = c + 20
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	u = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if u != 1 {
		goto F
	}
	m.StepsLeft = b - 1
	aI = Fn5002(m, l0, l1, k)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		v = S
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = aJ
G:
	if T == 0 {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if U == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aO = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, l2, l3)
	a = m.M
	b = m.StepsLeft
	W = aO
I:
	v = W
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	g = v
	goto b
D:
	g = 0
	goto b
E:
	g = 1
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	T = u
	goto G
H:
	v = 1
	goto g
h:
	m.StepsLeft = b - 1
	aP = Fn7006(m, l0, k, l2, l3)
	a = m.M
	b = m.StepsLeft
	W = aP
	goto I
}
func Fn5165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var br uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, c, L, N, bt, O, az, P, bu, bv, bw, Q, bx, by, w, bz int32
	var bA, aA, bB, bC, h, aB, bD, aC, i, aD, bE, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, R, aM, j, aN, S, p, x, T, aO, U, aP, aQ, q int32
	var V, y, r, bF, z, A, bG, bH, W, bI, bJ, aR, B, X, Y, Z int32
	var s, aa, t, bK, C, D, bL, bM, aS, bN, ab, ac, E, ad, bO, bP int32
	var aT, bQ, aU, ae, aV, bR, af, aW, aX, bS, F, aY, bT, bU, bV, d int32
	var bW, bX, bY, aZ, bZ, b0, b1, e, b2, G, a0, u, f, b3, ag, a1 int32
	var ah, b4, b5, b6, ai, b7, b8, H, b9, ca, a2, cb, cc, k, aj, cd int32
	var ce, a3, cf, a4, ak, al, cg, am, a5, ch, ci, an, cj, a6, ck, cl int32
	var cm, cn, a7, co, cp, v, cq, ao, a8, ap, cr, cs, ct, aq, cu, cv int32
	var I, cw, cx, a9, cy, cz, l, ba, ar, cA, bb, as, bc, cB, cC, bd int32
	var n, be, cD, cE, cF, bf, cG, bg, J, cH, cI, cJ, g, bh, bi, at int32
	var cK, au, bj, av, cL, cM, cN, aw, cO, cP, K, cQ, cR, bk, cS, cT int32
	var o, bl, ax, cU, bm, ay, bn, cV, cW, bo, cX, cY, cZ, c0, bp, bq int32
	var c1 int64
	bs = m.G0
	c = bs - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if L != 0 {
		goto t
	}
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
t:
	N = L & -4
	switch L & 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)+24))
	h = bC
d:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aB == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	i = aC
	aD = aC + 33
y:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = bE + i
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	aG = 2
	aH = int32(uint32(aF)>>(uint(aG)%32)) & 3
	if aH != 0 {
		goto z
	}
	aI = i
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = aF & 3
	if aK != 0 {
		goto B
	}
	aL = i
C:
	R = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aJ == R {
		goto D
	}
	aM = 4
	j = (aJ - R) >> (uint(aM) % 32)
	aN = i + R
	if aN != 0 {
		goto E
	}
	S = aM
F:
	if S != 0 {
		goto G
	}
	p = 4
H:
	x = l2 - aD
	T = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if T != 0 {
		goto I
	}
	s = 0
	aa = j
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(aa-s)>>1) + s
	if uint32(j) <= uint32(t) {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p+t<<4)+4))
	if uint32(x) < uint32(bK) {
		goto K
	}
	C = t
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) < uint32(s) {
		goto o
	}
	if uint32(j) <= uint32(C) {
		goto b
	}
	D = p + C<<4
	bL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(bL+bM) <= uint32(x) {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if bN != -1 {
		goto b
	}
o:
	ab = t + 1
	ac = aa
N:
	if uint32(ab) < uint32(ac) {
		s = ab
		aa = ac
		goto J
	}
	E = 0
p:
	if E == 0 {
		goto O
	}
	af = E
P:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 4
	aX = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bS != af {
		goto q
	}
	bp = aW
	bq = aX
Q:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(N)+60))
	az = O & 3
	if 2 <= uint32(az) {
		goto R
	}
	Q = O & -4
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if bx&1 != 0 {
		goto S
	}
	w = Q
T:
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if bz&1 != 0 {
		goto U
	}
	aA = w
V:
	bB = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	h = bB
	goto d
v:
	bt = *(*int32)(unsafe.Add(a, uint32(N)+8))
	h = bt
	goto d
W:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if az == 3 {
		goto W
	}
	P = O & -4
	bu = 0
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if bv&1 == bu {
		h = P
		goto d
	}
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	h = bw & -8
	goto d
S:
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	w = by & -8
	goto T
U:
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	aA = bA & -8
	goto V
x:
	bD = *(*int32)(unsafe.Add(a, 8))
	i = bD
	aD = 0
	goto y
z:
	aI = aE - aH<<(uint(aG)%32)
	goto A
B:
	aL = aE - aK<<2
	goto C
D:
	E = 0
	goto p
E:
	S = aN
	goto F
G:
	p = S
	goto H
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aO = T + 8
	if aO != 0 {
		goto X
	}
	U = 4
Y:
	if U != 0 {
		goto Z
	}
	aP = 4
aa:
	aQ = 0
	q = aQ
	V = j
	y = aQ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(uint32(V-q)>>1) + q
	if uint32(j) <= uint32(r) {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p+r<<4)+4))
	if uint32(x) < uint32(bF) {
		goto ac
	}
	z = r
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(q) {
		B = y
		goto h
	}
	if uint32(j) <= uint32(z) {
		goto b
	}
	A = p + z<<4
	bG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(x) < uint32(bG+bH) {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aR != -1 {
		z = aR
		goto ad
	}
	B = y
h:
	X = r + 1
	Y = V
	Z = B
af:
	if uint32(X) < uint32(Y) {
		q = X
		V = Y
		y = Z
		goto ab
	}
	E = Z
	goto p
X:
	U = aO
	goto Y
Z:
	aP = U
	goto aa
ac:
	X = q
	Y = r
	Z = y
	goto af
ae:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if W == -1 {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bI) <= uint32(W) {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aP+W<<2)))
	B = bJ & -8
	goto h
ag:
	B = 0
	goto h
K:
	ab = s
	ac = t
	goto N
M:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aS != -1 {
		C = aS
		goto L
	}
	goto o
O:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if ad == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bQ) <= uint32(aT) {
		goto n
	}
	aU = ad + 8
	if aU != 0 {
		goto ah
	}
	ae = 4
ai:
	if ae != 0 {
		goto aj
	}
	aV = 4
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(aT<<2+aV)))
	af = bR & -8
	goto P
ah:
	ae = aU
	goto ai
aj:
	aV = ae
	goto ak
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5166(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	switch aY - 9 {
	case 0, 3:
		goto r
	default:
	case 4:
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bW == 0 {
		aZ = aY
		goto am
	}
r:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c1 = *(*int64)(unsafe.Add(a, uint32(bX+16)))
	*(*uint32)(unsafe.Add(a, uint32(l1)+24)) = uint32(c1)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	aZ = bY
am:
	if aZ&254 != 12 {
		goto an
	}
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	if base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584)))|base.B2i32(e == 25511464) != 0 {
		goto ap
	}
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b2
ap:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if G == 0 {
		goto i
	}
	a0 = 3
	u = G & a0
	if u != a0 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 == 0 {
		goto j
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if co == 16 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
i:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cX != cY {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = c0
	bq = cZ
	goto Q
al:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	if base.B2i32(d == 25511560)|base.B2i32(d == 25511672)|(base.B2i32(d == 25511648)|base.B2i32(d == 25511608))|(base.B2i32(d == 25511536)|base.B2i32(d == 25511512)|(base.B2i32(d == 25511488)|base.B2i32(d == 25511584)))|base.B2i32(d == 25511464) != 0 {
		goto r
	}
	goto ao
c:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bi == 0 {
		goto j
	}
	at = G & -4
	switch u {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	cT = *(*int32)(unsafe.Add(a, uint32(at)+24))
	o = cT
e:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bl&3 == 2 {
		goto at
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if ax == 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cU == 0 {
		goto c
	}
	bm = ax + 8
	if bm != 0 {
		goto au
	}
	ay = 4
av:
	if ay != 0 {
		goto aw
	}
	bn = 4
ax:
	cV = *(*int32)(unsafe.Add(a, uint32(bn)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV&-8)+12))
	bo = cW
ay:
	if bo != bi {
		goto i
	}
	goto j
l:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = cp
s:
	br++
	if br&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch u {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = cz
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ba&3 == 2 {
		goto aB
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if ar == 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cA == 0 {
		goto c
	}
	bb = ar + 8
	if bb != 0 {
		goto aC
	}
	as = 4
aD:
	if as != 0 {
		goto aE
	}
	bc = 4
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(bc)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB&-8)+12))
	bd = cC
aG:
	if bd == v {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = *(*int32)(unsafe.Add(a, uint32(be)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE != 25511608 {
		J = n
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if cF&2 == 0 {
		J = n
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n+32)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if base.B2i32(cG == 8)|base.B2i32(v != bf) != 0 {
		J = n
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bg
	J = bg
m:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cH&254 == 12 {
		goto aH
	}
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bh
	v = bh
	goto s
aq:
	f = G & -4
	switch u {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	k = cc
g:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if aj == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)+52))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cf) <= uint32(a3) {
		goto c
	}
	a4 = aj + 8
	if a4 != 0 {
		goto aL
	}
	ak = 4
aM:
	if ak != 0 {
		goto aN
	}
	al = 4
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(al+a3<<2)))
	am = cg & -8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if a5 == 0 {
		goto aP
	}
	if a5&254 != 10 {
		goto a
	}
	a6 = am
aQ:
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if ck == 0 {
		goto a
	}
aR:
	switch u {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cm != 0 {
		goto a
	}
	goto l
aK:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a1 = ag & 3
	if 2 <= uint32(a1) {
		goto aU
	}
	ai = ag & -4
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if b7&1 != 0 {
		goto aV
	}
	H = ai
aW:
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if b9&1 != 0 {
		goto aX
	}
	a2 = H
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	k = cb
	goto g
aJ:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = b3
	goto g
aU:
	if a1 == 3 {
		goto k
	}
	ah = ag & -4
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if b5&1 == b4 {
		k = ah
		goto g
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	k = b6 & -8
	goto g
aV:
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	H = b8 & -8
	goto aW
aX:
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	a2 = ca & -8
	goto aY
aL:
	ak = a4
	goto aM
aN:
	al = ak
	goto aO
aP:
	ch = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if ch != 0 {
		goto aR
	}
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	an = ci & -8
	if an == 0 {
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if 254 <= uint32((cj-7)&255) {
		a6 = an
		goto aQ
	}
	goto a
aS:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cn&4 == 0 {
		goto l
	}
	goto a
aT:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if cl&4 == 0 {
		goto l
	}
	goto a
aA:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a8 = ao & 3
	if 2 <= uint32(a8) {
		goto aZ
	}
	aq = ao & -4
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if cu&1 != 0 {
		goto a0
	}
	I = aq
a1:
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if cw&1 != 0 {
		goto a2
	}
	a9 = I
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(a9+32)))
	l = cy
	goto f
az:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = cq
	goto f
aZ:
	if a8 == 3 {
		goto k
	}
	ap = ao & -4
	cr = 0
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if cs&1 == cr {
		l = ap
		goto f
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	l = ct & -8
	goto f
a0:
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	I = cv & -8
	goto a1
a2:
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	a9 = cx & -8
	goto a3
aB:
	bd = ba & -4
	goto aG
aC:
	as = bb
	goto aD
aE:
	bc = as
	goto aF
aH:
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	g = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if base.B2i32(g == 25511560)|base.B2i32(g == 25511672)|(base.B2i32(g == 25511648)|base.B2i32(g == 25511608))|(base.B2i32(g == 25511536)|base.B2i32(g == 25511512)|(base.B2i32(g == 25511488)|base.B2i32(g == 25511584)))|base.B2i32(g == 25511464) != 0 {
		goto s
	}
	goto aI
as:
	au = *(*int32)(unsafe.Add(a, uint32(at)+60))
	bj = au & 3
	if 2 <= uint32(bj) {
		goto a4
	}
	aw = au & -4
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if cO&1 != 0 {
		goto a5
	}
	K = aw
a6:
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if cQ&1 != 0 {
		goto a7
	}
	bk = K
a8:
	cS = *(*int32)(unsafe.Add(a, uint32(bk+32)))
	o = cS
	goto e
ar:
	cK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	o = cK
	goto e
a4:
	if bj == 3 {
		goto k
	}
	av = au & -4
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	if cM&1 == cL {
		o = av
		goto e
	}
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	o = cN & -8
	goto e
a5:
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	K = cP & -8
	goto a6
a7:
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	bk = cR & -8
	goto a8
at:
	bo = bl & -4
	goto ay
au:
	ay = bm
	goto av
aw:
	bn = ay
	goto ax
}
func Fn5248(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, t, u, k, v, L, l, N, O, P, Q, R, S, T, U, w int32
	var V, n, x, W, y, X, z, o, Y, Z, aa, ab, ac, ad, ae, h int32
	var p, b, e, A, B, af, C, ag, ah, i, ai, aj, q, ak, D, al int32
	var am, f, an, j, r, ao, E, ap, aq, ar, as, F, at, au, G, av int32
	var H, I, aw, ax, J, g int32
	var d, s int64
	K = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if K != 1 {
		goto i
	}
	t = 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = k & t
	if v == 0 {
		g = t
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+41)))
	if L&192 != 0 {
		goto j
	}
	l = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+548))
	if O != 0 {
		g = l
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 1 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T != 0 {
		g = l
		goto a
	}
l:
	if v == 3 {
		goto m
	}
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k&-4)+124))))
	w = U
n:
	V = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(w) <= uint32(V) {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	x = *(*int32)(unsafe.Add(a, uint32(n)+2308))
	if x == 0 {
		goto p
	}
	i = x
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+160)))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+160)) = uint8(aj)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ak&3 != 0 {
		goto r
	}
	f = q
s:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j&3 == 0 {
		goto t
	}
u:
	H = 0
v:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(H))
b:
	J = 3
w:
	*(*uint8)(unsafe.Add(a, uint32(i)+160)) = uint8(ai)
	g = J
a:
	m.StepsLeft = c
	return g
i:
	m.StepsLeft = c
	return 1
j:
	m.StepsLeft = c
	return 1
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(R) <= uint32(S) {
		goto l
	}
	g = l
	goto a
m:
	w = int32(uint32(k) >> 2)
	goto n
o:
	m.StepsLeft = c
	return 2
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1308)))
	m.StepsLeft = c - 1
	y = Fn1061(m, 168)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		b = y
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = 0
	o = 168
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+968))
	if ab != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3511(m, X+832)
	a = m.M
	c = m.StepsLeft
	switch z {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if C == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+2308))
	i = ah
	goto q
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	s = 27
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	B = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	af = (W ^ -1) & A
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(n)+2308)) = b
	C = b
	goto f
B:
	if p != 0 {
		b = p
		goto e
	}
	C = 0
	goto f
g:
	goto B
c:
	p = 0
	goto g
d:
	if h != 0 {
		p = h
		goto g
	}
	if l0 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto c
x:
	m.StepsLeft = c - 1
	ae = Fn1061(m, o)
	a = m.M
	c = m.StepsLeft
	h = ae
	goto d
z:
	m.StepsLeft = c - 1
	ad = Fn1064(m, z, o)
	a = m.M
	c = m.StepsLeft
	h = ad
	goto d
y:
	m.StepsLeft = c - 1
	ac = Fn1063(m, o, 1)
	a = m.M
	c = m.StepsLeft
	h = ac
	goto d
A:
	m.StepsLeft = c
	return 0
r:
	D = 0
	m.StepsLeft = c - 1
	al = Fn4972(m, q, l0)
	a = m.M
	c = m.StepsLeft
	if al == D {
		J = D
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = am
	goto s
h:
	aw = *(*int32)(unsafe.Add(a, uint32(I)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ax))
	goto b
t:
	r = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if r != 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if G != 0 {
		I = G
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if av != 0 {
		H = 8
		goto v
	}
	goto u
C:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ao != 0 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if F != 0 {
		I = F
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(au))
	goto b
D:
	E = *(*int32)(unsafe.Add(a, uint32(an)+776))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+252))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+112))
	as = aq + ar
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(as))
	goto b
}
func Fn5355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, c, t, I, u, v, J, w, K, aw, L, h, x, N, y int32
	var n, ax, ay, az, aA, o, O, P, aB, aC, Q, R, aD, S, T, aE int32
	var p, i, j, aF, d, k, aG, z, U, V, aH, W, X, aI, A, aJ int32
	var l, Y, B, Z, aa, aK, aL, ab, aM, aN, aO, aP, f, aQ, C, ac int32
	var ad, aR, ae, aS, D, af, ag, aT, aU, ah, ai, aV, q, E, aj, aW int32
	var F, aX, g, ak, r, al, aY, G, am, aZ, an, ao, ap, a0, H, aq int32
	var a1, ar, as, at, a2, a3, au, a4, av, a5, a6, a7 int32
	var a8 int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto e
	}
	s = l1 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) < 3 {
		goto j
	}
	t = c
k:
	if t != 0 {
		goto l
	}
	I = 4
m:
	u = 0
	v = e<<2 + 11
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = u + e - 1
	if J < 0 {
		goto o
	}
	if uint32(e) <= uint32(J) {
		goto p
	}
	w = u - 1
	K = v - 4
	aw = *(*int32)(unsafe.Add(a, uint32(v+I-15)))
	if aw == 0 {
		u = w
		v = K
		goto n
	}
	if w == -1 {
		goto e
	}
	L = w + e + 1
	if uint32(L) < 3 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = -8
	y = (e<<2 + 7) & N
	n = K & N
	ax = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if ax == 0 {
		goto r
	}
	if c&1048575 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	aA = Fn3412(m, x+996, c, n, 1)
	a = m.M
	b = m.StepsLeft
	i = aA
a:
	if i != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b
	return l1
j:
	t = s
	goto k
l:
	I = t
	goto m
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = a6 & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(a7))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	goto e
q:
	if uint32(e) < 3 {
		goto f
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if al != 0 {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if ap != 0 {
		goto x
	}
y:
	at = l1 & -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a2 == 0 {
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	au = a3 & -4
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	av = a4 + 996
	if c&1048575 == 0 {
		goto B
	}
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c&-1048576|int32(uint32(c)>>17)&4)+192))))
	if int32(uint32(a5)>>(uint(int32(uint32(c)>>14))%32))&1 == 0 {
		goto C
	}
b:
	*(*int64)(unsafe.Add(a, uint32(s))) = a8
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	goto f
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if aF != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aX = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	g = aX
g:
	if g == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ak = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ak))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ak
	m.StepsLeft = b
	return g
r:
	m.StepsLeft = b - 1
	ay = Fn3412(m, x+996, c, n, 0)
	a = m.M
	b = m.StepsLeft
	i = ay
	goto a
F:
	if uint32(n) < uint32(y) {
		goto G
	}
	o = (n + 7) & -8
	if 1024 < uint32(o) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = O + o
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aB) < uint32(P) {
		goto H
	}
	S = O
	T = P
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	p = S
J:
	if p == 0 {
		goto K
	}
	if y != 0 {
		goto L
	}
M:
	i = p
	goto a
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+8)))
	if az != 2 {
		goto F
	}
	goto t
G:
	i = c
	goto a
h:
	m.StepsLeft = b - 1
	aE = Fn3406(m, x+996, o, 1)
	a = m.M
	b = m.StepsLeft
	p = aE
	goto J
H:
	m.StepsLeft = b - 1
	aC = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if aC != 99 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = Q + o
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aD) < uint32(R) {
		goto h
	}
	S = Q
	T = R
	goto I
K:
	i = 0
	goto a
L:
	base.MemoryCopy(m, p, c, y)
	goto M
D:
	d = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	U = z + 24
	if uint32(U) <= uint32(aG) {
		goto N
	}
	A = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Y = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if Y == 99 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aM != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aN+832, Y)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, _consts[97]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+aO))))
	if aP != 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = C + 8
	ad = C + 24
	if uint32(ad) <= uint32(aQ) {
		goto P
	}
	m.StepsLeft = b - 1
	aS = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if aS != 99 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	af = D + 8
	ag = D + 24
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aT) < uint32(ag) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	*(*int32)(unsafe.Add(a, uint32(D))) = A | d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = aU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	if ah != 200 {
		q = af
		goto d
	}
	ai = af
Q:
	E = f
	aj = ai
R:
	aW = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = d
	F = aj
i:
	g = F
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	V = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = d | V
	aH = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	W = aH + V
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = W
	X = z + 8
	if W != 200 {
		g = X
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = d
	g = X
	goto g
d:
	F = q
	goto i
O:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = B + 8
	aa = B + 24
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(aK) < uint32(aa) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	*(*int32)(unsafe.Add(a, uint32(B))) = A | d
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab
	if ab != 200 {
		q = Z
		goto d
	}
	E = l
	aj = Z
	goto R
S:
	F = 0
	goto i
c:
	m.StepsLeft = b - 1
	aV = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	q = aV
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(C))) = A | d
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = aR + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	if ae == 200 {
		ai = ac
		goto Q
	}
	q = ac
	goto d
E:
	m.StepsLeft = b
	return 0
v:
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	G = aY
	am = al << 2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(c-aZ) <= 1048575 {
		goto b
	}
	an = 4
	ao = am - an
	if ao != 0 {
		G = G + an
		am = ao
		goto T
	}
	goto w
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+80))
	H = a0
	aq = ap << 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(c-a1) <= 1048575 {
		goto b
	}
	ar = 4
	as = aq - ar
	if as != 0 {
		H = H + ar
		aq = as
		goto U
	}
	goto y
z:
	au = at + 32
	goto A
B:
	m.StepsLeft = b - 1
	Fn3416(m, av, c)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	m.StepsLeft = b - 1
	Fn3417(m, av, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, ay, H, f, c, g, I, q, r, e, J, K, L, s, N, O int32
	var h, t, P, Q, u, R, S, v, i, T, U, V, W, X, Y, Z int32
	var aa, az, ab, w, ac, j, x, aA, ad, aB, k, l, ae, af, n, aC int32
	var y, ag, z, A, ah, ai, aj, ak, B, al, C, am, D, o, an, ao int32
	var p, aD, E, ap, F, G, aq, ar, as, at int32
	var au, av, aw, ax int64
	_, _ = aC, aD
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1 < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[11])) = 8595808
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(b, _consts[11])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ay = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(ay) < uint32(d) {
		goto b
	}
	H = 0
	f = base.I32_clz(l1)
	c = l1 << (uint(f) % 32)
	g = base.I32_clz(c)
	if g != 0 {
		goto c
	}
	I = H
d:
	q = int32(int64(I) | int64(int32(int64(c)^int64(int32(-1)))<<(uint(g)%32)))
	r = c << (uint(g) % 32)
	e = int32(uint32(r) >> 16)
	J = base.I32_div_u_s(q, e)
	K = r & 65535
	L = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if L != 0 {
		goto e
	}
	s = 4
f:
	N = int32(-1) << (uint(g) % 32)
	O = int32(uint32(N) >> 16)
	h = J
	t = q - J*e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(h) <= 65535)&base.B2i32(uint32(h*K) <= uint32(t<<16|O)) == 0 {
		goto h
	}
	u = h
i:
	R = q<<16 | O - u*r
	S = base.I32_div_u_s(R, e)
	v = R - S*e
	i = S
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(i) <= 65535)&base.B2i32(uint32(i*K) <= uint32(v<<16|N&65535)) == 0 {
		goto k
	}
	V = i
l:
	W = V + u<<16
	X = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		goto m
	}
	ak = d<<2 - 4
	B = X + ak
	al = 0
	C = ak + s
	am = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = base.I64_extend_i32_u(al)
	ax = aw * base.I64_extend_i32_u(W)
	D = *(*int32)(unsafe.Add(b, uint32(B)))
	o = D + base.I32_wrap_i64(ax)
	an = base.I32_wrap_i64(int64(uint64(ax)>>32) + aw + base.I64_extend_i32_u(base.B2i32(uint32(o) < uint32(D))))
	ao = an + 1
	p = D - ao*c
	aD = base.B2i32(uint32(o) < uint32(p))
	if uint32(o) < uint32(p) {
		goto o
	}
	E = ao
p:
	if uint32(o) < uint32(p) {
		goto q
	}
	ap = 0
r:
	F = ap + p
	if uint32(c) <= uint32(F) {
		goto s
	}
	G = F
	aq = E
t:
	*(*int32)(unsafe.Add(b, uint32(C))) = aq
	ar = 4
	as = am - 1
	if as != 0 {
		B = B - ar
		al = G
		C = C - ar
		am = as
		goto n
	}
	at = G
u:
	m.StepsLeft = a
	return int32(uint32(at) >> (uint(f) % 32))
c:
	I = int32(base.Ui32(int32(-1)) >> (uint(H-g) % 32))
	goto d
e:
	s = L
	goto f
h:
	P = h - 1
	Q = e + t
	if uint32(Q) < 65536 {
		h = P
		t = Q
		goto g
	}
	u = P
	goto i
k:
	T = i - 1
	U = v + e
	if uint32(U) < 65536 {
		v = U
		i = T
		goto j
	}
	V = T
	goto l
m:
	Y = d << 2
	Z = X + Y
	aa = 4
	az = *(*int32)(unsafe.Add(b, uint32(Z-aa)))
	ab = 32 - f
	w = Y + s - aa
	ac = int32(uint32(az) >> (uint(ab) % 32))
	j = Z - 8
	x = d
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(j+4)))
	ad = aA << (uint(f) % 32)
	if x != 1 {
		goto w
	}
	k = ad
x:
	au = base.I64_extend_i32_u(ac)
	av = au * base.I64_extend_i32_u(W)
	l = k + base.I32_wrap_i64(av)
	ae = base.I32_wrap_i64(int64(uint64(av)>>32) + au + base.I64_extend_i32_u(base.B2i32(uint32(l) < uint32(k))))
	af = ae + 1
	n = k - af*c
	aC = base.B2i32(uint32(l) < uint32(n))
	if uint32(l) < uint32(n) {
		goto y
	}
	y = af
z:
	if uint32(l) < uint32(n) {
		goto A
	}
	ag = 0
B:
	z = ag + n
	if uint32(c) <= uint32(z) {
		goto C
	}
	A = z
	ah = y
D:
	*(*int32)(unsafe.Add(b, uint32(w))) = ah
	ai = 4
	aj = x - 1
	if aj != 0 {
		w = w - ai
		ac = A
		j = j - ai
		x = aj
		goto v
	}
	at = A
	goto u
w:
	aB = *(*int32)(unsafe.Add(b, uint32(j)))
	k = int32(int64(int32(uint32(aB)>>(uint(ab)%32))) | int64(ad))
	goto x
y:
	y = ae
	goto z
A:
	ag = c
	goto B
C:
	A = z - c
	ah = y + 1
	goto D
o:
	E = an
	goto p
q:
	ap = c
	goto r
s:
	G = F - c
	aq = E + 1
	goto t
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, d, L, aq, q, ar, N, as, e, at, O, au, y, av, P int32
	var j, r, aw, Q, R, ax, l, ay, z, n, az, A, S, T, aA, U int32
	var V, aB, aC, aD, c, W, aE, X, s, k, aF, Y, Z, aG, aa, ab int32
	var aH, ac, ad, ae, B, af, f, C, aI, D, t, E, aJ, g, F, ag int32
	var h, G, u, ah, v, o, aK, H, ai, aL, aj, aM, I, ak, al, p int32
	var am, w, an, J, aN, ao, aO, aP, aQ, ap, aR, x int32
	K = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if d == K {
		x = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	switch aq {
	case 0:
		x = i
		goto a
	case 1:
		goto i
	default:
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ar + N
	m.StepsLeft = b - 1
	Fn11038(m, l0, 695, 0, N)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = as - 1
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8615356
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return x
n:
	e = q & 31
	if e != 0 {
		goto o
	}
	y = K
p:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	P = 0
	j = int32(uint32(q) >> 5)
	r = j + d + y
	if 32769 <= uint32(r) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1313)))
	if uint32(P) < uint32(ay) {
		goto r
	}
	m.StepsLeft = b - 1
	aD = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = aD
c:
	if c != 0 {
		goto s
	}
t:
	af = 0
u:
	f = af
d:
	if f == 0 {
		x = P
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(C) < uint32(j) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) < 3 {
		goto v
	}
	D = aI
w:
	if D != 0 {
		goto x
	}
	t = 4
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	g = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(g) < 3 {
		goto z
	}
	F = aJ
A:
	if uint32(q) < 32 {
		goto g
	}
	ag = j << 2
	if ag == 0 {
		goto g
	}
	base.MemoryFill(m, t, int32(0), ag)
g:
	if F != 0 {
		goto B
	}
	h = 4
C:
	G = C - j
	u = t + j<<2
	if e == 0 {
		goto D
	}
	if g == 0 {
		goto l
	}
	if uint32(G) < uint32(g) {
		goto b
	}
	v = 32 - e
	o = g - 1
	aK = *(*int32)(unsafe.Add(a, uint32(h+o<<2)))
	if o == 0 {
		goto h
	}
	if o&1 != 0 {
		goto E
	}
	I = o
F:
	if g == 2 {
		goto h
	}
	ak = 2
	al = I << (uint(ak) % 32)
	p = al + h - 8
	am = I
	w = al + j<<(uint(ak)%32) + t - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	J = 8
	aN = *(*int32)(unsafe.Add(a, uint32(p+J)))
	ao = p + an
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(w+an))) = int32(int64(aN<<(uint(e)%32)) | int64(int32(uint32(aO)>>(uint(v)%32))))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(w))) = int32(int64(aP<<(uint(e)%32)) | int64(int32(uint32(aQ)>>(uint(v)%32))))
	ap = am - 2
	if ap != 0 {
		p = p - J
		am = ap
		w = w - J
		goto G
	}
h:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aR << (uint(e) % 32)
	if y == 0 {
		goto e
	}
	if uint32(G) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u+d<<2))) = int32(uint32(aK) >> (uint(v) % 32))
e:
	x = f
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(q) < 1048577 {
		goto n
	}
	goto j
o:
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(d) < 3 {
		goto H
	}
	O = at
I:
	au = *(*int32)(unsafe.Add(a, uint32(d<<2+O-4)))
	y = base.B2i32(int32(uint32(au)>>(uint(32-e)%32)) != 0)
	goto p
H:
	O = i + 8
	goto I
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aw + Q
	R = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, R)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ax - Q
	f = R
	goto d
r:
	z = l + 1424
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	S = A + 24
	if !(uint32(S) <= uint32(az)) {
		m.StepsLeft = b - 1
		aC = Fn3395(m, l0, 1, 42, 16, z)
		a = m.M
		b = m.StepsLeft
		c = aC
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = z | T
	aA = *(*int32)(unsafe.Add(a, uint32(l)+1440))
	U = aA + T
	*(*int32)(unsafe.Add(a, uint32(l)+1440)) = U
	V = A + 8
	if U != 200 {
		c = V
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1432)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = z
	c = V
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if int32(uint32(av&8)>>3) != 0 {
		goto J
	}
	W = 0
K:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(W))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	if uint32(r) < 3 {
		af = c
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	X = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	s = (r<<2 + 7) & 524280
	if base.B2i32(X == 0)|base.B2i32(1024 < uint32(s)) != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = Y + s
	if uint32(aF) < uint32(Z) {
		goto L
	}
	ac = Y
	ad = Z
M:
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	f = c
	goto d
J:
	W = 8
	goto K
f:
	m.StepsLeft = b - 1
	ae = Fn3406(m, aE+996, s, base.B2i32(X != 0))
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(B))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	goto t
L:
	m.StepsLeft = b - 1
	aG = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if aG != 99 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = aa + s
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(aH) < uint32(ab) {
		goto f
	}
	ac = aa
	ad = ab
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	f = c
	goto d
v:
	D = f + 8
	goto w
x:
	t = D
	goto y
z:
	F = E + 8
	goto A
B:
	h = F
	goto C
D:
	if uint32(G) < uint32(d) {
		goto b
	}
	if g != d {
		goto m
	}
	ah = d << 2
	if ah == 0 {
		goto e
	}
	base.MemoryCopy(m, u, h, ah)
	goto e
E:
	H = 2
	ai = o << (uint(H) % 32)
	aL = *(*int32)(unsafe.Add(a, uint32(ai+h)))
	aj = g - H
	aM = *(*int32)(unsafe.Add(a, uint32(h+aj<<(uint(H)%32))))
	*(*int32)(unsafe.Add(a, uint32(u+ai))) = int32(int64(aL<<(uint(e)%32)) | int64(int32(uint32(aM)>>(uint(v)%32))))
	I = aj
	goto F
}
func Fn5653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aY, f, g, aZ, U, z, A, q, a0, h, B, a1, r, i, j int32
	var c, C, a2, a3, a4, a5, a6, a7, a8, a9, V, k, ba, bb, d, bc int32
	var l, W, D, X, s, Y, Z, aa, ab, E, ac, ad, ae, bd, af, ag int32
	var ah, ai, aj, F, G, H, ak, be, al, am, an, I, J, ao, bf, bg int32
	var ap, aq, bh, bi, t, bj, bk, ar, as, n, bl, bm, e, bn, o, at int32
	var K, au, u, av, aw, ax, ay, L, az, aA, aB, bo, aC, aD, aE, aF int32
	var aG, N, O, P, aH, bp, aI, aJ, aK, Q, R, aL, bq, br, aM, aN int32
	var bs, bt, v, bu, bv, aO, w, aP, p, x, aQ, bw, aR, aS, bx, aT int32
	var aU, aV, by, S, bz, bA, bB, bC, aW, aX, bD, T, bE, bF, bG int32
	var bH int64
	_, _, _, _ = bj, bu, bB, bG
	y = 0
	aY = m.G0
	f = aY - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g != 0 {
		goto i
	}
	U = y
j:
	z = U << 2
	A = g + z
	q = A + z
	if g == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1 < uint32(a0) {
		r = g
		i = A
		goto c
	}
	h = g + 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = h + z
	if uint32(q) <= uint32(B) {
		r = h
		i = B
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(a1) < 2 {
		h = h + 4
		goto l
	}
	r = h
	i = B
c:
	if i != q {
		goto m
	}
	aR = y
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aS == 0 {
		goto o
	}
	aU = aS << 2
	if 12 <= uint32(aU) {
		goto p
	}
	S = 4
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bz == 0 {
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(S)>>(uint(32-bA)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bB = Fn5655(m, l0, S)
	a = m.M
	b = m.StepsLeft
d:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aR == 0 {
		goto e
	}
	aW = bC << 2
	if 12 <= uint32(aW) {
		goto r
	}
	T = 4
s:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bE == 0 {
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(T)>>(uint(32-bF)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bG = Fn5655(m, l0, T)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return
i:
	U = int32(1) << (uint(32-aZ) % 32)
	goto j
k:
	r = 0
	i = A
	goto c
m:
	j = r
	c = i
	C = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a3)
	if a2 == 0 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 8487296)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a8)
	if a7 != 0 {
		w = C
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a9&1 != 0 {
		goto v
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as == ar {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(as&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if bl != 1 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)+156))
	if c == bm {
		goto w
	}
	e = n + 128
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bn == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = -2
	K = *(*int32)(unsafe.Add(a, uint32(f+12)))
	au = K * -480352335
	if uint32(au) <= 1 {
		goto x
	}
	u = au & at
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aw = int32(uint32(u) >> (uint(av) % 32))
	ax = aw << 2
	ay = o + ax
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if L == 0 {
		goto a
	}
	az = 32 - av
	if o != 0 {
		goto z
	}
	aA = 0
A:
	aB = o + aA<<2
	if u == L&-2 {
		goto B
	}
C:
	aC = -1
	aD = int32(int64(aC<<(uint(az)%32)) ^ int64(aC))
	aE = aD & (aw + 1)
	aF = o + aE<<2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto a
	}
	N = 2
	O = aG
	P = aE
	aH = aF
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == O&-2 {
		goto E
	}
F:
	aI = (N + P) & aD
	aJ = o + aI<<2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 0 {
		N = N + 1
		O = aK
		P = aI
		aH = aJ
		goto D
	}
a:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bv - aO
	w = aO
f:
	aP = 4
	p = c + aP
	x = j + aP
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(p) {
		goto H
	}
	aQ = 4
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bw) < 2 {
		p = p + aQ
		x = x + aQ
		goto G
	}
H:
	if p != q {
		j = x
		c = p
		C = w
		goto t
	}
	aR = w
	goto n
u:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a4)
	w = C
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(V&-1048576)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if ba != 1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if c == bb {
		goto I
	}
	d = k + 128
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bc == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = -2
	D = *(*int32)(unsafe.Add(a, uint32(f+8)))
	X = D * -480352335
	if uint32(X) <= 1 {
		goto J
	}
	s = X & W
K:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = int32(uint32(s) >> (uint(Y) % 32))
	aa = Z << 2
	ab = l + aa
	E = *(*int32)(unsafe.Add(a, uint32(ab)))
	if E == 0 {
		goto b
	}
	ac = 32 - Y
	if l != 0 {
		goto L
	}
	ad = 0
M:
	ae = l + ad<<2
	if s == E&-2 {
		goto N
	}
O:
	af = -1
	ag = int32(int64(af<<(uint(ac)%32)) ^ int64(af))
	ah = ag & (Z + 1)
	ai = l + ah<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto b
	}
	F = 2
	G = aj
	H = ah
	ak = ai
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == G&-2 {
		goto Q
	}
R:
	al = (F + H) & ag
	am = l + al<<2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		F = F + 1
		G = an
		H = al
		ak = am
		goto P
	}
b:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bk + 1
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = 0
	goto b
J:
	s = W
	goto K
L:
	ad = int32(1) << (uint(ac) % 32)
	goto M
g:
	if uint32(I) < 2 {
		goto b
	}
	if I&1 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
T:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = 1
	aq = bg - ap
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi != 0 {
		goto U
	}
	t = 0
V:
	if base.B2i32(uint32(t) < 5)|base.B2i32(uint32(int32(uint32(t)>>2)) < uint32(aq)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bj = Fn1135(m, d, int32(uint32(t)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
N:
	bd = *(*int32)(unsafe.Add(a, uint32(aa+ae)))
	if bd == D {
		I = E
		J = ab
		goto g
	}
	goto O
Q:
	be = *(*int32)(unsafe.Add(a, uint32(ae+H<<2)))
	if be == D {
		I = G
		J = ak
		goto g
	}
	goto R
S:
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf + ao
	goto T
U:
	t = ap << (uint(32-bh) % 32)
	goto V
w:
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = 0
	goto a
x:
	u = at
	goto y
z:
	aA = int32(1) << (uint(az) % 32)
	goto A
h:
	if uint32(Q) < 2 {
		goto a
	}
	if Q&1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
X:
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = 1
	aN = br - aM
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aN
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bt != 0 {
		goto Y
	}
	v = 0
Z:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(aN)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn1135(m, e, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
B:
	bo = *(*int32)(unsafe.Add(a, uint32(ax+aB)))
	if bo == K {
		Q = L
		R = ay
		goto h
	}
	goto C
E:
	bp = *(*int32)(unsafe.Add(a, uint32(aB+P<<2)))
	if bp == K {
		Q = O
		R = aH
		goto h
	}
	goto F
W:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq + aL
	goto X
Y:
	v = aM << (uint(32-bs) % 32)
	goto Z
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH&-256 + 286
	goto d
p:
	aV = 1
	by = base.I32_div_u_s(aU|2, int32(3))
	S = aV << (uint(0-base.I32_clz(by-aV)) % 32)
	goto q
r:
	aX = 1
	bD = base.I32_div_u_s(aW|2, int32(3))
	T = aX << (uint(0-base.I32_clz(bD-aX)) % 32)
	goto s
}
func Fn5686(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, J, z, l, u, n, K, g, h, L, i, o, N, O, v int32
	var A, d, e, j, P, Q, B, R, S, T, C, U, V, W, X, Y int32
	var Z, aa, ab, D, E, ac, k, p, ad, ae, af, q, w, ag, r, F int32
	var x, ah, f, s, ai, y, aj, ak, al, am, an, ao, ap, aq, ar, G int32
	var H, as, t, at int32
	I = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if I != 0 {
		goto f
	}
	H = 0
	as = m.G0
	t = as - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	m.StepsLeft = b - 1
	at = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = at
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	z = int32(1) << (uint(32-J) % 32)
	if c != 0 {
		goto g
	}
	l = 0
h:
	u = c + l<<2
	n = u + l*12
	if c == 0 {
		i = u
		o = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(K) {
		i = u
		o = c
		goto c
	}
	g = c + 4
	h = l<<2 + c + 12
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(h) {
		i = h
		o = g
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(L) < 2 {
		g = g + 4
		h = h + 12
		goto i
	}
	i = h
	o = g
c:
	if i != n {
		goto j
	}
	q = c
	w = z
k:
	if q != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+420)) = 0
	m.StepsLeft = b
	return
g:
	l = z
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	v = i
	A = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto b
	}
	j = e & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e-8)))
	B = Q & -4
p:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if S == 0 {
		goto b
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(T)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+32))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if U == 1 {
		goto q
	}
r:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, Z, e, ab)
	a = m.M
	b = m.StepsLeft
b:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = O + 996
	if d&1048575 == D {
		goto s
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d&-1048576|int32(uint32(d)>>17)&4)+192))))
	if int32(uint32(ac)>>(uint(int32(uint32(d)>>14))%32))&1 == 0 {
		goto t
	}
d:
	k = v + 12
	p = A + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(k) {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ad) < 2 {
		k = k + 12
		p = p + 4
		goto u
	}
v:
	if k != n {
		v = k
		A = p
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	q = af
	w = int32(1) << (uint(32-ae) % 32)
	goto k
o:
	B = j + 32
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X+172)))
	if W != Y {
		goto b
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn3416(m, E, d)
	a = m.M
	b = m.StepsLeft
	goto d
t:
	m.StepsLeft = b - 1
	Fn3417(m, E, d)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	ag = m.G1
	r = q
	F = w
	x = q + w<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ah) < 2 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
		goto a
	}
	s = f & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if aj == 0 {
		goto a
	}
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ak)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if al == 1 {
		goto x
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, ap, f, ar)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	G = F - 1
	if G != 0 {
		r = r + 4
		F = G
		x = x + 12
		goto w
	}
	goto m
x:
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if an != ao {
		goto a
	}
	goto e
	goto e
}
func Fn5906(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, A, c, B, av, aw, C, D, ax, k, E, F, ay, G, l, H int32
	var I, d, J, az, g, K, L, aA, N, aB, O, aC, P, h, Q, aD int32
	var R, S, T, U, V, e, f, W, X, Y, Z, n, i, aa, o, ab int32
	var ac, ad, p, ae, af, q, ag, ah, r, s, t, u, ai, aj, v, aE int32
	var aF, aG, aH, ak, al, aI, w, x, am, an, ao, aJ, j, aK, ap, aq int32
	var aL, y, aM, aN, aO int32
	var aP, ar, as, at, aQ, z int64
	_ = aO
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if au != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = aP + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = 32 - aw
	D = int32(1) << (uint(C) % 32)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax != 0 {
		goto c
	}
	k = 0
d:
	if uint32(B+av) < uint32(int32(uint32(k*3)>>2)) {
		goto a
	}
	E = 2
	if uint32(B) < uint32(int32(uint32(k)>>(uint(E)%32))) {
		goto e
	}
	F = D
f:
	m.StepsLeft = b - 1
	ay = Fn3768(m, c, F)
	a = m.M
	b = m.StepsLeft
	if ay != 2 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar + 256
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == G {
		goto a
	}
	H = 32 - base.I32_wrap_i64(ar)&255
	I = int32(1) << (uint(H) % 32)
	if 2 <= uint32(H) {
		goto g
	}
	h = l
	Q = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD & -2
	R = Q - 1
	if R != 0 {
		h = h + 4
		Q = R
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	T = base.I32_wrap_i64(as) & 255
	U = 32 - T
	V = T
	e = S
	f = 0
	W = U
	X = int32(1) << (uint(U) % 32)
	at = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 2
	Z = f << (uint(Y) % 32)
	n = e + Z
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = 0
	if base.B2i32(uint32(Y) <= uint32(i))&base.B2i32(i&1 == aa) == aa {
		goto k
	}
	o = int32(uint32(i) >> (uint(V) % 32))
	ab = e + o<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac&1 != 0 {
		goto l
	}
	r = o
	s = ac
	t = ab
m:
	if r != f {
		goto n
	}
	ak = i
	al = s
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(t))) = ak | 1
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aI
	x = f
	z = aQ
p:
	if w == 0 {
		goto a
	}
	am = base.I32_wrap_i64(z) & 255
	an = 32 - am
	ao = int32(1) << (uint(an) % 32)
	if uint32(x) < uint32(ao) {
		V = am
		e = w
		f = x
		W = an
		X = ao
		at = z
		goto j
	}
a:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aJ != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = aK << 2
	if 12 <= uint32(ap) {
		goto q
	}
	y = 4
r:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aM == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if int32(uint32(y)>>(uint(32-aN)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aO = Fn3768(m, j, y)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	k = D
	goto d
e:
	F = E << (uint(C) % 32)
	goto f
g:
	d = l
	J = I & -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(d))) = az & g
	K = 4
	L = d + K
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA & g
	N = d + 8
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB & g
	O = d + 12
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aC & g
	P = J - K
	if P != 0 {
		d = d + 16
		J = P
		goto s
	}
	goto i
k:
	w = e
	x = f + 1
	z = at
	goto p
l:
	ad = -1
	p = 1
	ae = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	q = (p + ae) & int32(int64(ad<<(uint(W)%32))^int64(ad))
	ag = e + q<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&af != 0 {
		p = p + af
		ae = q
		goto t
	}
	r = q
	s = ah
	t = ag
	goto m
n:
	u = 2
	ai = e + X<<(uint(u)%32)
	aj = ai + r<<(uint(u)%32)
	v = ai + Z
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if uint32(u) <= uint32(s) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = aH
	al = aG
	goto o
u:
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	goto v
q:
	aq = 1
	aL = base.I32_div_u_s(ap|2, int32(3))
	y = aq << (uint(0-base.I32_clz(aL-aq)) % 32)
	goto r
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, l, ah, c, n, ai, d, f, z, o, A, p, B, C, D, g int32
	var E, aj, q, F, ak, G, H, I, al, r, J, am, K, L, an, ao int32
	var s, h, e, ap, aq, ar, N, O, as, at, P, au, Q, R, av, t int32
	var u, aw, ax, S, i, ay, T, j, az, aA, aB, U, V, aC, aD, W int32
	var aE, X, Y, aF, v, w, aG, aH, Z, aa, ab, aI, aJ, ac, ad, ae int32
	var x, af, k, ag, aK, aL int32
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y&16 == 0 {
		goto d
	}
	c = l2
	n = y
e:
	if n&8 == 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&32 != 0 {
		goto h
	}
	p = c
	B = f
i:
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = *(*int32)(unsafe.Add(a, uint32(C)+256))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if I == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+80))
	r = al
	J = I << 2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(D-am) <= 1048575 {
		goto b
	}
	K = 4
	L = J - K
	if L != 0 {
		r = r + K
		J = L
		goto l
	}
c:
	if f&1024 != 0 {
		goto m
	}
	ab = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ab
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&64 != 0 {
		goto o
	}
	ac = aI
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&32 != 0 {
		goto q
	}
	k = c
	ag = ad
r:
	aK = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if aK != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	l = Fn5955(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l)))
		c = l
		n = ah
		goto e
	}
	m.StepsLeft = b
	return 0
f:
	ai = n | 16384
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ai))
	goto g
h:
	z = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A&32 != 0 {
		z = o
		goto u
	}
	p = o
	B = A
	goto i
v:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if f&1024 == 0 {
		goto x
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if ay != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 103079215104
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1 | T
	j = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if d != 0 {
		goto y
	}
	v = j
	w = 0
z:
	if w != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	m.StepsLeft = b
	return aa
j:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = aj
	F = E << 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(D-ak) <= 1048575 {
		goto b
	}
	G = 4
	H = F - G
	if H != 0 {
		q = q + G
		F = H
		goto C
	}
	goto k
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if an == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return i
E:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 103079215104
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1 | s
	h = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	e = ao << (uint(s) % 32)
	if e != 0 {
		goto F
	}
	t = h
	u = 0
G:
	if u != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	i = 1
	goto a
F:
	if uint32(e) < 25 {
		goto J
	}
	m.StepsLeft = b - 1
	ap = Fn5970(m, l0+20, e)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = aq
	O = ar
L:
	if e != 0 {
		goto M
	}
N:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = as + e
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if at == 0 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == 0 {
		i = 0
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = P
	u = av << 1
	goto G
K:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if au == 0 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != Q {
		goto P
	}
Q:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R)
	i = R
	goto a
J:
	N = h
	O = 0
	goto L
M:
	base.MemoryFill(m, N+O, int32(0), e)
	goto N
O:
	i = 0
	goto a
P:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto Q
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&64 != 0 {
		goto R
	}
	S = aw
S:
	base.MemoryCopy(m, t, S, u)
	goto I
R:
	S = c + 8
	goto S
y:
	if uint32(d) < 25 {
		goto T
	}
	m.StepsLeft = b - 1
	az = Fn11124(m, l0+20, d, 32)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = aA
	V = aB
V:
	if d != 0 {
		goto W
	}
X:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aC + d
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aD == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == 0 {
		m.StepsLeft = b
		return 0
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = W
	w = aF
	goto z
U:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aE == 0 {
		goto Y
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != X {
		goto Z
	}
aa:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	m.StepsLeft = b
	return Y
T:
	U = j
	V = 0
	goto V
W:
	base.MemoryFill(m, V+U, int32(0), d)
	goto X
Y:
	m.StepsLeft = b
	return 0
Z:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto aa
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&64 != 0 {
		goto ab
	}
	Z = aG
ac:
	base.MemoryCopy(m, v, Z, w)
	goto B
ab:
	Z = c + 8
	goto ac
m:
	ab = 1
	goto n
o:
	ac = c + 8
	goto p
q:
	ae = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if af&32 != 0 {
		ae = x
		goto ad
	}
	k = x
	ag = af
	goto r
s:
	aL = ag | 32768
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(aL))
	goto t
}
func Fn6319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var o, A, B, C, D, E, F, G, H, i int64
	var q float64
	var j, ap, aq float32
	var ar, as, I, f, at, au, J, av, aw, ax, ay, c, K, az, aA, L int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, k, N, O, P, r, aK, Q int32
	var aL, R, aM, s, t, S, T, g, aN, aO, U, aP, aQ, aR, aS, d int32
	var V, aT, aU, W, aV, aW, aX, aY, aZ, a0, a1, a2, a3, l, X, Y int32
	var Z, u, a4, aa, a5, ab, a6, v, w, ac, ad, h, a7, a8, ae, a9 int32
	var ba, bb, bc, e, af, bd, be, ag, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, n, ah, ai, aj, x, bo, ak, bp, al, y, am, an, p, bq, ao int32
	var z int32
	o = -1
	if 18446743536838639615 < uint64(l3) {
		i = o
		goto e
	}
	if uint64(l3) < 18446743528248705024 {
		goto g
	}
	q = base.F64_convert_i32_s(base.I32_wrap_i64(l3))
h:
	j = base.F32_demote_f64(q)
	if base.F64_ne(q, base.F64_promote_f32(j)) != 0 {
		i = o
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar-16))))
	if as&8 != 0 {
		goto i
	}
	if base.F32_eq(j, float32(0)) != 0 {
		goto j
	}
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ad != 0 {
		goto k
	}
	h = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7-16))))
	if a8&8 != 0 {
		e = h
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if E&-4294967296 == -515396075520 {
		e = h
		goto b
	}
	ae = base.I32_wrap_i64(E)
	if ae == 0 {
		e = h
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if base.B2i32(F&8 == 0) == 0 {
		goto l
	}
	if F&16 == 0 {
		e = h
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a9 != 0 {
		e = h
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ba != 0 {
		e = h
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bb != 0 {
		e = 1
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	e = base.B2i32(bc != 0)
b:
	af = e
m:
	if af != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd-16))))
	if be&8 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 25489056 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bi == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+8))))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	if base.B2i32(uint32(n) < 25493792)|base.B2i32(25494656 <= uint32(n)) != 0 {
		goto n
	}
	ah = 25494368
	if uint32(n) < uint32(ah) {
		goto o
	}
	ai = ah
p:
	if uint32(n) < 25494080 {
		goto q
	}
	aj = ai
r:
	x = base.I32_div_s(n-aj, int32(24))
	if base.B2i32(14 < uint32(x))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(x)%32))&1 == 0) != 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[98])))
	ak = bo
t:
	bp = base.I32_div_u_s(bk-bl, ak)
	al = bp
u:
	if uint32(al) < uint32(l2) {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if G&-4294967296 != -523986010112 {
		goto v
	}
	y = 0
w:
	am = 2
	an = y + l1<<(uint(am)%32)
	p = an
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if bq == base.I32_reinterpret_f32(j) {
		z = p
		goto y
	}
	ao = p + 4
	if uint32(ao) < uint32(an+(l2-l1)<<(uint(am)%32)) {
		p = ao
		goto x
	}
	z = 0
y:
	if z != 0 {
		goto z
	}
	H = -1
A:
	i = H
e:
	m.StepsLeft = b
	return i
a:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = base.F64_reinterpret_i64(l3)
	goto h
i:
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I != 0 {
		goto B
	}
	f = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at-16))))
	if au&8 != 0 {
		c = f
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if A&-4294967296 == -515396075520 {
		c = f
		goto c
	}
	J = base.I32_wrap_i64(A)
	if J == 0 {
		c = f
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(J+40)))
	if base.B2i32(B&8 == 0) == 0 {
		goto C
	}
	if B&16 == 0 {
		c = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if av != 0 {
		c = f
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aw != 0 {
		c = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ax != 0 {
		c = 1
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ay != 0)
c:
	K = c
D:
	if K != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az-16))))
	if aA&8 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 25489056 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aE == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)+8))))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto E
	}
	N = 25494368
	if uint32(k) < uint32(N) {
		goto F
	}
	O = N
G:
	if uint32(k) < 25494080 {
		goto H
	}
	P = O
I:
	r = base.I32_div_s(k-P, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[98])))
	Q = aK
K:
	aL = base.I32_div_u_s(aG-aH, Q)
	R = aL
L:
	if uint32(R) < uint32(l2) {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	s = aM + l1<<2
	t = l1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*float32)(unsafe.Add(a, uint32(s)))
	if base.F32_ne(j, ap) != 0 {
		goto N
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(t)
B:
	R = I
	goto L
C:
	K = 1
	goto D
J:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Q = 1
	goto K
F:
	O = 25494080
	goto G
H:
	P = 25493792
	goto I
N:
	S = t + 1
	if l2 != S {
		s = s + 4
		t = S
		goto M
	}
	i = o
	goto e
j:
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if T != 0 {
		goto O
	}
	g = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN-16))))
	if aO&8 != 0 {
		d = g
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if C&-4294967296 == -515396075520 {
		d = g
		goto d
	}
	U = base.I32_wrap_i64(C)
	if U == 0 {
		d = g
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(U+40)))
	if base.B2i32(D&8 == 0) == 0 {
		goto P
	}
	if D&16 == 0 {
		d = g
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aP != 0 {
		d = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aQ != 0 {
		d = g
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aR != 0 {
		d = 1
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(aS != 0)
d:
	V = d
Q:
	if V != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT-16))))
	if aU&8 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 25489056 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aY == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W+16)))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto R
	}
	X = 25494368
	if uint32(l) < uint32(X) {
		goto S
	}
	Y = X
T:
	if uint32(l) < 25494080 {
		goto U
	}
	Z = Y
V:
	u = base.I32_div_s(l-Z, int32(24))
	if base.B2i32(14 < uint32(u))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(u)%32))&1 == 0) != 0 {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[98])))
	aa = a4
X:
	a5 = base.I32_div_u_s(a0-a1, aa)
	ab = a5
Y:
	if uint32(ab) < uint32(l2) {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	v = a6 + l1<<2
	w = l1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*float32)(unsafe.Add(a, uint32(v)))
	if base.F32_ne(j, aq) != 0 {
		goto aa
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(w)
O:
	ab = T
	goto Y
P:
	V = 1
	goto Q
W:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aa = 1
	goto X
S:
	Y = 25494080
	goto T
U:
	Z = 25493792
	goto V
aa:
	ac = w + 1
	if l2 != ac {
		v = v + 4
		w = ac
		goto Z
	}
	i = o
	goto e
k:
	al = ad
	goto u
l:
	af = 1
	goto m
s:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ak = 1
	goto t
o:
	ai = 25494080
	goto p
q:
	aj = 25493792
	goto r
v:
	y = base.I32_wrap_i64(G)
	goto w
z:
	H = base.I64_extend_i32_s((z - y) >> 2)
	goto A
}
func Fn6320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var o, z, A, B, C, D, E, F, ao, G, j int64
	var f, ap, aq float64
	var ar, as, H, g, at, au, I, av, aw, ax, ay, c, J, az, aA, K int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, k, L, N, O, q, aK, P int32
	var aL, Q, aM, r, s, R, S, h, aN, aO, T, aP, aQ, aR, aS, d int32
	var U, aT, aU, V, aV, aW, aX, aY, aZ, a0, a1, a2, a3, l, W, X int32
	var Y, t, a4, Z, a5, aa, a6, u, v, ab, ac, i, a7, a8, ad, a9 int32
	var ba, bb, bc, e, ae, bd, be, af, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, n, ag, ah, ai, w, bo, aj, bp, ak, x, al, am, p, an, y int32
	o = -1
	if 18446743536838639615 < uint64(l3) {
		j = o
		goto e
	}
	if uint64(l3) < 18446743528248705024 {
		goto g
	}
	f = base.F64_convert_i32_s(base.I32_wrap_i64(l3))
h:
	if base.F64_ne(f, f) != 0 {
		j = o
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar-16))))
	if as&8 != 0 {
		goto i
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto j
	}
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ac != 0 {
		goto k
	}
	i = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7-16))))
	if a8&8 != 0 {
		e = i
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if D&-4294967296 == -515396075520 {
		e = i
		goto b
	}
	ad = base.I32_wrap_i64(D)
	if ad == 0 {
		e = i
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(ad+40)))
	if base.B2i32(E&8 == 0) == 0 {
		goto l
	}
	if E&16 == 0 {
		e = i
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a9 != 0 {
		e = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ba != 0 {
		e = i
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bb != 0 {
		e = 1
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	e = base.B2i32(bc != 0)
b:
	ae = e
m:
	if ae != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd-16))))
	if be&8 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 25489056 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bi == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+8))))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	if base.B2i32(uint32(n) < 25493792)|base.B2i32(25494656 <= uint32(n)) != 0 {
		goto n
	}
	ag = 25494368
	if uint32(n) < uint32(ag) {
		goto o
	}
	ah = ag
p:
	if uint32(n) < 25494080 {
		goto q
	}
	ai = ah
r:
	w = base.I32_div_s(n-ai, int32(24))
	if base.B2i32(14 < uint32(w))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(w)%32))&1 == 0) != 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[98])))
	aj = bo
t:
	bp = base.I32_div_u_s(bk-bl, aj)
	ak = bp
u:
	if uint32(ak) < uint32(l2) {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if F&-4294967296 != -523986010112 {
		goto v
	}
	x = 0
w:
	al = 3
	am = x + l1<<(uint(al)%32)
	p = am
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int64)(unsafe.Add(a, uint32(p)))
	if ao == base.I64_reinterpret_f64(f) {
		y = p
		goto y
	}
	an = p + 8
	if uint32(an) < uint32(am+(l2-l1)<<(uint(al)%32)) {
		p = an
		goto x
	}
	y = 0
y:
	if y != 0 {
		goto z
	}
	G = -1
A:
	j = G
e:
	m.StepsLeft = b
	return j
a:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = base.F64_reinterpret_i64(l3)
	goto h
i:
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if H != 0 {
		goto B
	}
	g = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at-16))))
	if au&8 != 0 {
		c = g
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if z&-4294967296 == -515396075520 {
		c = g
		goto c
	}
	I = base.I32_wrap_i64(z)
	if I == 0 {
		c = g
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(I+40)))
	if base.B2i32(A&8 == 0) == 0 {
		goto C
	}
	if A&16 == 0 {
		c = g
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if av != 0 {
		c = g
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aw != 0 {
		c = g
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ax != 0 {
		c = 1
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ay != 0)
c:
	J = c
D:
	if J != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az-16))))
	if aA&8 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 25489056 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aE == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K+16)))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)+8))))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto E
	}
	L = 25494368
	if uint32(k) < uint32(L) {
		goto F
	}
	N = L
G:
	if uint32(k) < 25494080 {
		goto H
	}
	O = N
I:
	q = base.I32_div_s(k-O, int32(24))
	if base.B2i32(14 < uint32(q))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(q)%32))&1 == 0) != 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[98])))
	P = aK
K:
	aL = base.I32_div_u_s(aG-aH, P)
	Q = aL
L:
	if uint32(Q) < uint32(l2) {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	r = aM + l1<<3
	s = l1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_ne(f, ap) != 0 {
		goto N
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(s)
B:
	Q = H
	goto L
C:
	J = 1
	goto D
J:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
E:
	P = 1
	goto K
F:
	N = 25494080
	goto G
H:
	O = 25493792
	goto I
N:
	R = s + 1
	if l2 != R {
		r = r + 8
		s = R
		goto M
	}
	j = o
	goto e
j:
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if S != 0 {
		goto O
	}
	h = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN-16))))
	if aO&8 != 0 {
		d = h
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if B&-4294967296 == -515396075520 {
		d = h
		goto d
	}
	T = base.I32_wrap_i64(B)
	if T == 0 {
		d = h
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(T+40)))
	if base.B2i32(C&8 == 0) == 0 {
		goto P
	}
	if C&16 == 0 {
		d = h
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aP != 0 {
		d = h
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aQ != 0 {
		d = h
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aR != 0 {
		d = 1
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(aS != 0)
d:
	U = d
Q:
	if U != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT-16))))
	if aU&8 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 25489056 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aY == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(V+16)))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto R
	}
	W = 25494368
	if uint32(l) < uint32(W) {
		goto S
	}
	X = W
T:
	if uint32(l) < 25494080 {
		goto U
	}
	Y = X
V:
	t = base.I32_div_s(l-Y, int32(24))
	if base.B2i32(14 < uint32(t))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(t)%32))&1 == 0) != 0 {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[98])))
	Z = a4
X:
	a5 = base.I32_div_u_s(a0-a1, Z)
	aa = a5
Y:
	if uint32(aa) < uint32(l2) {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	u = a6 + l1<<3
	v = l1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_ne(f, aq) != 0 {
		goto aa
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(v)
O:
	aa = S
	goto Y
P:
	U = 1
	goto Q
W:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Z = 1
	goto X
S:
	X = 25494080
	goto T
U:
	Y = 25493792
	goto V
aa:
	ab = v + 1
	if l2 != ab {
		u = u + 8
		v = ab
		goto Z
	}
	j = o
	goto e
k:
	ak = ac
	goto u
l:
	ae = 1
	goto m
s:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = 1
	goto t
o:
	ah = 25494080
	goto p
q:
	ai = 25493792
	goto r
v:
	x = base.I32_wrap_i64(F)
	goto w
z:
	G = base.I64_extend_i32_s((y - x) >> 3)
	goto A
}
func Fn6451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, N, b, O, r, P, Q, R, k, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, s, t, af, u, v, ag, i, ah, d, w int32
	var ai, x, aj, ak, al, am, y, z, an, ao, ap, l, A, aq, ar, B int32
	var n, C, D, as, at, au, E, F, G, H, av, j, aw, e, I, J int32
	var o, K, p, ax, L, ay, q, az, aA, aB, aC int32
	var f, aD, aE, aF, h int64
	_, _ = S, aA
	g = 0
	N = m.G0
	b = N - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(r)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P+56)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+836))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+198)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+173)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+170)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(k)
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[99]))))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = T
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = aD
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+13))
	*(*int32)(unsafe.Add(a, uint32(b)+157)) = W
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint16)(unsafe.Add(a, uint32(b)+161)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+25)))
	*(*uint16)(unsafe.Add(a, uint32(b)+169)) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+171)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(g)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = aE
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 52
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0 + 184
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s + 7456
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(s)+568))
	if t != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(r)+296))
		if af == t {
			u = 1
		} else {
			u = 2
		}
		v = u
	} else {
		v = 2
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+v<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	i = 0
	ah = m.G0
	d = ah - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 25380828
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(i)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = i
	w = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	x = 25396552
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = 25398364
	m.StepsLeft = c - 1
	aj = Fn2963(m, l0, b+32, l0+1044, d+72, d, l2, 12, i, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if y != 0 {
		m.StepsLeft = c - 1
		Fn1062(m, y)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	} else {
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if z != 0 {
		m.StepsLeft = c - 1
		Fn1062(m, z)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 25380828
	an = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if uint32(ap) < 3 {
		l = *(*int32)(unsafe.Add(a, uint32(d)+108))
		if l == 0 {
		} else {
			A = 1
			aq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(A)))
			if aq != A {
			} else {
				m.StepsLeft = c - 1
				ar = Fn1119(m, l)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn1062(m, ar)
				a = m.M
				c = m.StepsLeft
			}
		}
		B = *(*int32)(unsafe.Add(a, uint32(d)+80))
		if B != 4 {
			m.StepsLeft = c - 1
			Fn1062(m, B)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		m.G0 = d + 128
		if aj != 0 {
			n = ak
		} else {
			n = 0
		}
		C = l0 + 16
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
		D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 20
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
		if n != 0 {
			m.StepsLeft = c - 1
			as = Fn5159(m, l0, b+28, b+16, l3)
			a = m.M
			c = m.StepsLeft
			at = *(*int32)(unsafe.Add(a, uint32(b)+20))
			au = *(*int32)(unsafe.Add(a, uint32(b)+24))
			E = au
			F = at
			G = as
		} else {
			E = D
			F = C
			G = g
		}
		*(*int32)(unsafe.Add(a, uint32(F))) = E
		H = *(*int32)(unsafe.Add(a, uint32(b)+136))
		if H != 0 {
			av = *(*int32)(unsafe.Add(a, uint32(b)+140))
			m.StepsLeft = c - 1
			Fn3111(m, b+32, H, av)
			a = m.M
			c = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
		} else {
		}
		j = b + 32
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+84)))
		if aw != 1 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(j)+80))
			if e == 0 {
			} else {
				m.StepsLeft = c - 1
				Fn3108(m, e+560)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn3108(m, e+280)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn3109(m, e)
				a = m.M
				c = m.StepsLeft
				I = *(*int32)(unsafe.Add(a, uint32(e)+140))
				if I != e+152 {
					m.StepsLeft = c - 1
					Fn1062(m, I)
					a = m.M
					c = m.StepsLeft
				} else {
				}
				J = *(*int32)(unsafe.Add(a, uint32(e)))
				if J != e+12 {
					m.StepsLeft = c - 1
					Fn1062(m, J)
					a = m.M
					c = m.StepsLeft
				} else {
				}
				m.StepsLeft = c - 1
				Fn1062(m, e)
				a = m.M
				c = m.StepsLeft
			}
		}
		o = *(*int32)(unsafe.Add(a, uint32(j)+60))
		K = *(*int32)(unsafe.Add(a, uint32(j)+64))
		if K != 0 {
			p = o
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				m.StepsLeft = c - 1
				ax = Fn3110(m, p)
				a = m.M
				c = m.StepsLeft
				L = 52
				if uint32(ax+L) < uint32(o+K*52) {
					p = p + L
					continue
				}
				break
				break
			}
			ay = *(*int32)(unsafe.Add(a, uint32(j)+60))
			q = ay
		} else {
			q = o
		}
		if q != 52 {
			m.StepsLeft = c - 1
			Fn1062(m, q)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+56)))
		if az != 0 {
			m.StepsLeft = c - 1
			aA = Fn3110(m, b+36)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
		aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(aB))) = aC
		m.G0 = b + 208
		m.StepsLeft = c
		return G
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, c, u, aI, bU, aJ, aK, bV, l, bW, bX, I, aL, aM, q, aN int32
	var bY, aO, bZ, J, b0, K, g, r, L, b1, aP, aQ, b2, aR, h, aS int32
	var i, aT, aU, aV, N, O, w, x, P, aW, Q, R, y, z, S, aX int32
	var A, T, B, C, U, aY, V, aZ, j, n, k, s, b3, W, D, E int32
	var X, a0, Y, a1, a2, Z, F, aa, G, a3, a4, a5, ab, ac, H, a6 int32
	var ad, a7, a8, ae, o, p, b4, b5, a9, b6, ba, b7, d, b8, bb, bc int32
	var b9, af, bd, ca, ag, be, cb, ah, bf, cc, ai, bg, cd, aj, bh, ce int32
	var ak, bi, cf, al, bj, cg, am, bk, ch, an, bl, ci, bm, bn, bo, cj int32
	var bp, e, ck, bq, br, cl, ao, bs, cm, ap, bt, cn, aq, bu, co, ar int32
	var bv, cp, as, bw, cq, at, bx, cr, au, by, cs, av, bz, ct, aw, bA int32
	var cu, bB, bC, f, cv, bD, bE, cw, ax, bF, cx, ay, bG, cy, az, bH int32
	var cz, aA, bI, cA, aB, bJ, cB, aC, bK, cC, aD, bL, cD, aE, bM, cE int32
	var aF, bN, cF, bO, bP, bQ, bR, cG, aG, cH, cI, cJ, bS, aH, cK, cL int32
	var cM, t int32
	var v int64
	_ = cK
	bT = m.G0
	c = bT - 96
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if u == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)+160))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(u)+160)) = bU + aJ
	if uint32(l1-aJ) < 821 {
		goto m
	}
	aK = 0
n:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+160))
	*(*int32)(unsafe.Add(a, uint32(u)+160)) = bV - 1
	l = aK
o:
	if l == 0 {
		goto g
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l)+10)))
	*(*uint16)(unsafe.Add(a, uint32(l3)+48)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bX
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	if uint32(I) < 11 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8587472
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(l1-1) < 821 {
		goto q
	}
	aI = 0
r:
	l = aI
	goto o
q:
	aI = l1*12 + 25501600
	goto r
m:
	aK = l1*12 + 25501600
	goto n
d:
	m.G0 = c + 96
	m.StepsLeft = b
	return t
g:
	bR = 1
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cG != 0 {
		t = bR
		goto d
	}
	m.StepsLeft = b - 1
	aG = Fn1061(m, 62)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	cJ = m.G0
	bS = 16
	aH = cJ - bS
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c
	m.StepsLeft = b - 1
	cK = Fn996(m, aG, 62, 8533005, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bS
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	cM = cL | 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+28)) = uint8(cM)
	t = bR
	goto d
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bQ
	t = 1
	goto d
u:
	f = c + 8
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+86)))
	if cv&1 == 0 {
		goto a
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if bD == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bE != 0 {
		goto v
	}
	ax = bD
w:
	if uint32(ax) < 2 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bF != 0 {
		goto x
	}
	ay = ax
y:
	if uint32(ay) < 3 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bG != 0 {
		goto z
	}
	az = ay
A:
	if uint32(az) < 4 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bH != 0 {
		goto B
	}
	aA = az
C:
	if uint32(aA) < 5 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bI != 0 {
		goto D
	}
	aB = aA
E:
	if uint32(aB) < 6 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bJ != 0 {
		goto F
	}
	aC = aB
G:
	if uint32(aC) < 7 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bK != 0 {
		goto H
	}
	aD = aC
I:
	if uint32(aD) < 8 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bL != 0 {
		goto J
	}
	aE = aD
K:
	if uint32(aE) < 9 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bM != 0 {
		goto L
	}
	aF = aE
M:
	if uint32(aF) < 10 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bN != 0 {
		goto N
	}
	bO = aF
O:
	if 10 < uint32(bO) {
		goto P
	}
a:
	t = q
	goto d
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(cj)+73)) = uint8(bp)
	e = c + 8
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+86)))
	if ck&bp == 0 {
		goto b
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if bq == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if br != 0 {
		goto R
	}
	ao = bq
S:
	if uint32(ao) < 2 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bs != 0 {
		goto T
	}
	ap = ao
U:
	if uint32(ap) < 3 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bt != 0 {
		goto V
	}
	aq = ap
W:
	if uint32(aq) < 4 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bu != 0 {
		goto X
	}
	ar = aq
Y:
	if uint32(ar) < 5 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bv != 0 {
		goto Z
	}
	as = ar
aa:
	if uint32(as) < 6 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bw != 0 {
		goto ab
	}
	at = as
ac:
	if uint32(at) < 7 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bx != 0 {
		goto ad
	}
	au = at
ae:
	if uint32(au) < 8 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if by != 0 {
		goto af
	}
	av = au
ag:
	if uint32(av) < 9 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bz != 0 {
		goto ah
	}
	aw = av
ai:
	if uint32(aw) < 10 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bA != 0 {
		goto aj
	}
	bB = aw
ak:
	if 10 < uint32(bB) {
		goto al
	}
b:
	t = q
	goto d
p:
	if I == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aL == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, aL)
	a = m.M
	b = m.StepsLeft
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(q)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	aN = c + 8
	m.StepsLeft = b - 1
	bY = Fn6545(m, aN, l0, I, l2, l4)
	a = m.M
	b = m.StepsLeft
	if bY == q {
		goto u
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+92)))
	if uint32(aO*3) <= uint32(aM) {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8593579
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	J = Fn1061(m, bZ+(aM+aO*-3)+1)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto Q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = 0
	g = J
	r = b0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 123 {
		goto an
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	aP = b1 - 48
	aQ = aP & 255
	if 9 < uint32(aQ) {
		goto i
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+92)))
	if uint32(b2) <= uint32(aQ) {
		goto ao
	}
	aR = aP << 2 & 1020
	h = *(*int32)(unsafe.Add(a, uint32(aN|4+aR)))
	aS = aR + (c + 52)
	i = *(*int32)(unsafe.Add(a, uint32(aS)))
	if (g^h)&3 != 0 {
		goto ap
	}
	aT = 0
	aU = base.B2i32(i != aT)
	if h&3 == aT {
		goto aq
	}
	if i == 0 {
		goto ar
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aV)
	if aV == 0 {
		goto as
	}
	N = 1
	O = g + N
	w = i - N
	x = 0
	P = h + N
	if base.B2i32(P&3 == x)|base.B2i32(w == x) == x {
		goto at
	}
	j = w
	n = P
	k = O
	s = base.B2i32(w != x)
f:
	if s == 0 {
		ae = k
		goto j
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if b3 == 0 {
		goto au
	}
	if uint32(j) < 4 {
		F = j
		aa = n
		G = k
		goto k
	}
	W = j
	D = n
	E = k
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = -2139062144
	if (16843008-X|X)&a0 != a0 {
		a3 = W
		a4 = D
		a5 = E
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	Y = 4
	a1 = E + Y
	a2 = D + Y
	Z = W - Y
	if 3 < uint32(Z) {
		W = Z
		D = a2
		E = a1
		goto av
	}
	F = Z
	aa = a2
	G = a1
k:
	if F == 0 {
		ae = G
		goto j
	}
	a3 = F
	a4 = aa
	a5 = G
aw:
	ab = a3
	ac = a4
	H = a5
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a6)
	if a6 == 0 {
		goto ay
	}
	ad = 1
	a7 = H + ad
	a8 = ab - ad
	if a8 != 0 {
		ab = a8
		ac = ac + ad
		H = a7
		goto ax
	}
	ae = a7
j:
	o = 0
	p = ae
e:
	if o != 0 {
		goto az
	}
aA:
	b4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	K = K + 1
	g = g + b4
	r = r + 3
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(L)
	bo = 1
	g = g + bo
	r = r + bo
	goto h
aB:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8615782
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8615831
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+92)))
	if K != b5 {
		goto aB
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	ba = 1
	b7 = b6 | ba
	*(*uint8)(unsafe.Add(a, uint32(l3)+28)) = uint8(b7)
	d = c + 8
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+86)))
	if b8&ba == a9 {
		goto c
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if bb == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bc != 0 {
		goto aD
	}
	af = bb
aE:
	if uint32(af) < 2 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd != 0 {
		goto aF
	}
	ag = af
aG:
	if uint32(ag) < 3 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if be != 0 {
		goto aH
	}
	ah = ag
aI:
	if uint32(ah) < 4 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bf != 0 {
		goto aJ
	}
	ai = ah
aK:
	if uint32(ai) < 5 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bg != 0 {
		goto aL
	}
	aj = ai
aM:
	if uint32(aj) < 6 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bh != 0 {
		goto aN
	}
	ak = aj
aO:
	if uint32(ak) < 7 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bi != 0 {
		goto aP
	}
	al = ak
aQ:
	if uint32(al) < 8 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bj != 0 {
		goto aR
	}
	am = al
aS:
	if uint32(am) < 9 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bk != 0 {
		goto aT
	}
	an = am
aU:
	if uint32(an) < 10 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bl != 0 {
		goto aV
	}
	bm = an
aW:
	if 10 < uint32(bm) {
		goto aX
	}
c:
	goto g
an:
	if L == 0 {
		goto aC
	}
	goto i
ap:
	F = i
	aa = h
	G = g
	goto k
aq:
	j = i
	n = h
	k = g
	s = aU
	goto f
ar:
	j = i
	n = h
	k = g
	s = aU
	goto f
as:
	o = i
	p = g
	goto e
at:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aW)
	if aW == 0 {
		o = w
		p = O
		goto e
	}
	Q = 2
	R = g + Q
	y = i - Q
	z = 0
	S = h + Q
	if base.B2i32(S&3 == z)|base.B2i32(y == z) != z {
		j = y
		n = S
		k = R
		s = base.B2i32(y != z)
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aX)
	if aX == 0 {
		o = y
		p = R
		goto e
	}
	A = 3
	T = g + A
	B = i - A
	C = 0
	U = h + A
	if base.B2i32(U&A == C)|base.B2i32(B == C) != C {
		j = B
		n = U
		k = T
		s = base.B2i32(B != C)
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aY)
	if aY == 0 {
		o = B
		p = T
		goto e
	}
	V = 4
	aZ = i - V
	j = aZ
	n = h + V
	k = g + V
	s = base.B2i32(aZ != 0)
	goto f
au:
	o = j
	p = k
	goto e
ay:
	o = ab
	p = H
	goto e
az:
	base.MemoryFill(m, p, int32(0), o)
	goto aA
aX:
	bn = 10
	m.StepsLeft = b - 1
	Fn10874(m, bn, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	af = b9
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	ag = ca
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	ah = cb
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	ai = cc
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	aj = cd
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	ak = ce
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	al = cf
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	am = cg
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	an = ch
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	bm = ci
	goto aW
al:
	bC = 10
	m.StepsLeft = b - 1
	Fn10874(m, bC, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	ao = cl
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	ap = cm
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	aq = cn
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	co = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	ar = co
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	as = cp
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	at = cq
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	au = cr
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	av = cs
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	aw = ct
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	bB = cu
	goto ak
P:
	bP = 10
	m.StepsLeft = b - 1
	Fn10874(m, bP, bP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	ax = cw
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	ay = cx
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	az = cy
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aA = cz
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aB = cA
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aC = cB
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aD = cC
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aE = cD
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aF = cE
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	bO = cF
	goto O
s:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(cH)+73)) = uint8(cI)
	t = 0
	goto d
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, f, av, aw, ax, ay, H, I, J, e, K, az, aA, aB, aC, t int32
	var o, aD, aE, L, N, c, k, aF, d, aG, O, aH, aI, aJ, aK, l int32
	var P, Q, h, p, aL, R, aM, S, aN, aO, T, aP, U, u, v, w int32
	var V, W, X, Y, aQ, x, aR, Z, aS, aT, aa, y, z, A, ab, ac int32
	var ad, ae, q, n, aU, aV, aW, af, ag, ah, B, aX, i, j, aY, g int32
	var r, aZ, ai, aj, C, a0, ak, al, a1, am, an, D, a2, ao, ap, E int32
	var s, aq, F, G, a3, a4, a5, a6, a7, ar, as int32
	var at int64
	au = m.G0
	f = au - 16
	m.G0 = f
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+96))
	J = H + 92
	if I != J {
		goto j
	}
k:
	as = 1
l:
	m.G0 = f + 16
	m.StepsLeft = b
	return as
j:
	e = I
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if az != aA {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	aC = aB & 175
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(aC)
	t = e + 40
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(L) <= uint32(o) {
		goto a
	}
	N = 2
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = t + o<<(uint(N)%32)
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	d = aF & -2
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	O = aG & 8
	if O == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH&8 == 0 {
		goto h
	}
	if d == c {
		goto c
	}
d:
	ar = k + 4
	if uint32(ar) < uint32(t+L<<(uint(N)%32)) {
		k = ar
		goto p
	}
a:
	if K != J {
		e = K
		goto m
	}
	goto k
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = *(*int32)(unsafe.Add(a, uint32(t+o<<2-4)))
	if aD == aE&-2 {
		goto a
	}
	goto o
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	af = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if uint32(af) < 2 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&8 == 0 {
		goto q
	}
	i = ag
	j = c
r:
	if i&512 == 0 {
		F = j
		goto i
	}
	if i&2048 != 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i&64 != 0 {
		goto t
	}
	g = aY
u:
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i&1024 != 0 {
		goto v
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	am = (a1 + 208) & 255
	if uint32(r) < 2 {
		s = am
		goto f
	}
	an = am
	D = g + 2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ao = an*10 + (a2+208)&255
	ap = D + 2
	if uint32(ap) < uint32(g+r<<1) {
		an = ao
		D = ap
		goto w
	}
	E = ao
x:
	if E < 0 {
		F = j
		goto i
	}
	s = E
f:
	aq = 1
	F = s<<(uint(aq)%32) | aq
i:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(G)
	m.StepsLeft = b - 1
	a3 = Fn6859(m, l0, af, F, f+12, f)
	a = m.M
	b = m.StepsLeft
	if a3 == G {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a4 == 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(at&2 != 0)|base.B2i32(254 <= uint32((base.I32_wrap_i64(int64(uint64(at)>>32))-5)&255)) != 0 {
		goto a
	}
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 | 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	a7 = a6 | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(a7)
	goto a
h:
	if d == c {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aI != aJ {
		goto d
	}
	if O != 0 {
		goto y
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	P = 1024
	Q = l & P
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&P == 0 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p&64 != 0 {
		goto B
	}
	x = aQ
C:
	if Q != 0 {
		goto D
	}
	if h == 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&64 != 0 {
		goto F
	}
	aa = aT
G:
	y = aa
	z = h - 1
	A = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ad = base.B2i32(ab == ac)
	if ab != ac {
		q = ad
		goto g
	}
	ae = 1
	if z != 0 {
		y = y + 2
		z = z - ae
		A = A + ae
		goto H
	}
	q = ad
g:
	n = q
b:
	if n == 0 {
		goto d
	}
	goto c
y:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aK&8 != 0 {
		goto d
	}
	goto z
A:
	if Q == 0 {
		goto I
	}
	if h == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&64 != 0 {
		goto K
	}
	T = aO
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p&64 != 0 {
		goto M
	}
	U = aP
N:
	u = U
	v = h - 1
	w = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = base.B2i32(V == W)
	if V != W {
		q = X
		goto g
	}
	Y = 1
	if v != 0 {
		u = u + 2
		v = v - Y
		w = w + Y
		goto O
	}
	q = X
	goto g
I:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p&64 != 0 {
		goto P
	}
	R = aL
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&64 != 0 {
		goto R
	}
	S = aM
S:
	m.StepsLeft = b - 1
	aN = Fn1011(m, R, S, h<<1)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(aN == 0)
	goto b
P:
	R = d + 8
	goto Q
R:
	S = c + 8
	goto S
J:
	n = 1
	goto b
K:
	T = c + 8
	goto L
M:
	U = d + 8
	goto N
B:
	x = d + 8
	goto C
D:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&64 != 0 {
		goto T
	}
	Z = aR
U:
	m.StepsLeft = b - 1
	aS = Fn1011(m, x, Z, h)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(aS == 0)
	goto b
T:
	Z = c + 8
	goto U
E:
	n = 1
	goto b
F:
	aa = c + 8
	goto G
q:
	ah = 0
	m.StepsLeft = b - 1
	B = Fn6706(m, l0, c)
	a = m.M
	b = m.StepsLeft
	if B == ah {
		as = ah
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	i = aX
	j = B
	goto r
s:
	s = int32(uint32(i) >> 16)
	goto f
t:
	g = j + 8
	goto u
v:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ai = (aZ - 48) & 255
	if uint32(r) < 2 {
		s = ai
		goto f
	}
	aj = ai
	C = g + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = aj*10 + (a0-48)&255
	al = C + 1
	if uint32(al) < uint32(g+r) {
		aj = ak
		C = al
		goto V
	}
	E = ak
	goto x
}
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, q, r, U, V, s, t, j, u, g, v, h, w, k, x int32
	var y, l, d, n, o, z, A, B, C, D, i, f, p, E, F, G int32
	var H, I, J, K, L, N, O, P, e int32
	var Q, R, S int64
	T = m.G0
	c = T - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch q {
	case 0, 1, 2, 3, 4, 6:
		goto d
	case 5:
		goto c
	default:
	}
	r = q - 7
	if 4 <= uint32(r&255) {
		goto e
	}
	switch r {
	case 0:
		goto c
	default:
	case 2:
		goto f
	case 3:
		goto g
	}
d:
	j = 1
	u = l3 << (uint(j) % 32)
	g = u & 65534
	v = 16
	h = int32(uint32(u) >> (uint(v) % 32))
	w = (l3+l4)<<(uint(j)%32) - j
	k = int32(uint32(w) >> (uint(v) % 32))
	if h == k {
		goto h
	}
	l = 0
	if l <= l4 {
		goto i
	}
j:
	if l1 == 0 {
		e = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	e = l
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8603167
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8602913
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch U - 1 {
	case 0, 1, 2, 3, 5, 7, 8, 9:
		goto k
	case 4, 6:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	if s != 0 {
		goto n
	}
	t = 0
o:
	e = t
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto m
n:
	t = s + l3<<1
	goto o
h:
	m.StepsLeft = b - 1
	x = Fn6903(m, l0, l1, l2, h)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto p
	}
	y = 0
q:
	e = y
	goto a
p:
	y = x + g
	goto q
r:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	n = Fn6903(m, l0, l1, c, h)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto s
	}
	z = g
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 0 {
		goto u
	}
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if B != 0 {
		goto w
	}
x:
	if n == 0 {
		goto b
	}
	C = 1
	D = w&65535 + C
	i = h + C
	f = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(k) {
		goto z
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	I = Fn6903(m, l0, l1, c, k)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		goto B
	}
C:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if O == P {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
i:
	m.StepsLeft = b - 1
	d = Fn1061(m, l4<<1)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto r
	}
	goto j
s:
	o = 65536 - g
	if o != 0 {
		goto D
	}
E:
	z = d + o
	goto t
D:
	base.MemoryCopy(m, d, n+g, o)
	goto E
u:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto x
z:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	p = Fn6903(m, l0, l1, c, i)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto F
	}
	F = f
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		goto H
	}
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if H != 0 {
		goto J
	}
K:
	if p != 0 {
		i = i + 1
		f = F
		goto y
	}
	goto b
F:
	E = 65536
	base.MemoryCopy(m, f, p, E)
	F = f + E
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 0
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto K
A:
	if D != 0 {
		goto L
	}
M:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto N
	}
O:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if K != 0 {
		goto P
	}
Q:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
	if L == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
L:
	base.MemoryCopy(m, f, I, D)
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	e = d
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	goto C
}
func Fn6916(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, au, c, f, av, l, aw, ax, ay, d, B, e, h, az, aA, C int32
	var n, D, aB, E, F, o, G, p, H, aC, I, J, q, K, r, L int32
	var aD, N, O, P, aE, Q, R, aF, aG, S, T, s, U, V, t, g int32
	var aH, aI, W, u, X, aJ, Y, Z, v, aa, w, ab, aK, ac, ad, x int32
	var ae, y, af, aL, ag, ah, ai, aM, aj, ak, aN, aO, al, am, an, i int32
	var ao, aP, aQ, aR, j, ap, aS, aT int32
	var aq, aU, ar, aV, aW, as, z, A, at int64
	k = 0
	aq = 0
	au = m.G0
	c = au - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[18]))))
	l = f & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = b - 1
	ay = Fn3419(m, aw+996, ax)
	a = m.M
	b = m.StepsLeft
	ar = aU + base.I64_extend_i32_u(ay)
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d&3 == k {
		B = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
		e = c + 8
		h = c + 12
		m.StepsLeft = b - 1
		az = m.T0[l1].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		b = m.StepsLeft
		aA = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = az + aA
		C = *(*int32)(unsafe.Add(a, uint32(d)+56))
		if C != 0 {
			n = C
			D = k
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				m.StepsLeft = b - 1
				aB = m.T0[l1].(func(*base.Module, int32) int32)(m, n)
				a = m.M
				b = m.StepsLeft
				E = aB + D
				F = *(*int32)(unsafe.Add(a, uint32(n)))
				if F != 0 {
					n = F
					D = E
					continue
				}
				break
				break
			}
			o = E
		} else {
			o = k
		}
		G = *(*int32)(unsafe.Add(a, uint32(d)+64))
		if G != 0 {
			p = G
			H = o
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				m.StepsLeft = b - 1
				aC = m.T0[l1].(func(*base.Module, int32) int32)(m, p)
				a = m.M
				b = m.StepsLeft
				I = aC + H
				J = *(*int32)(unsafe.Add(a, uint32(p)))
				if J != 0 {
					p = J
					H = I
					continue
				}
				break
				break
			}
			q = I
		} else {
			q = o
		}
		K = *(*int32)(unsafe.Add(a, uint32(d)+72))
		if K != 0 {
			r = K
			L = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				m.StepsLeft = b - 1
				aD = m.T0[l1].(func(*base.Module, int32) int32)(m, r)
				a = m.M
				b = m.StepsLeft
				N = aD + L
				O = *(*int32)(unsafe.Add(a, uint32(r)))
				if O != 0 {
					r = O
					L = N
					continue
				}
				break
				break
			}
			P = N
		} else {
			P = q
		}
		aE = *(*int32)(unsafe.Add(a, uint32(e)))
		Q = aE + P
		*(*int32)(unsafe.Add(a, uint32(e))) = Q
		R = *(*int32)(unsafe.Add(a, uint32(d)+108))
		if R == 4 {
			S = 0
			T = Q
		} else {
			m.StepsLeft = b - 1
			aF = m.T0[l1].(func(*base.Module, int32) int32)(m, R)
			a = m.M
			b = m.StepsLeft
			aG = *(*int32)(unsafe.Add(a, uint32(e)))
			S = aF
			T = aG
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = S + T
		s = *(*int32)(unsafe.Add(a, uint32(d)+40))
		if s == 0 {
		} else {
			U = *(*int32)(unsafe.Add(a, uint32(s+12)))
			if U == 0 {
			} else {
				V = *(*int32)(unsafe.Add(a, uint32(s+8)))
				t = V
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					g = *(*int32)(unsafe.Add(a, uint32(t)))
					if d+48 != g {
						m.StepsLeft = b - 1
						aH = m.T0[l1].(func(*base.Module, int32) int32)(m, g)
						a = m.M
						b = m.StepsLeft
						aI = *(*int32)(unsafe.Add(a, uint32(h)))
						*(*int32)(unsafe.Add(a, uint32(h))) = aH + aI
					} else {
					}
					W = *(*int32)(unsafe.Add(a, uint32(g)+8))
					if W == 0 {
						v = 0
					} else {
						u = W
						X = 0
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							m.StepsLeft = b - 1
							aJ = m.T0[l1].(func(*base.Module, int32) int32)(m, u)
							a = m.M
							b = m.StepsLeft
							Y = aJ + X
							Z = *(*int32)(unsafe.Add(a, uint32(u)))
							if Z != 0 {
								u = Z
								X = Y
								continue
							}
							break
							break
						}
						v = Y
					}
					aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
					if aa != 0 {
						w = aa
						ab = v
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							m.StepsLeft = b - 1
							aK = m.T0[l1].(func(*base.Module, int32) int32)(m, w)
							a = m.M
							b = m.StepsLeft
							ac = aK + ab
							ad = *(*int32)(unsafe.Add(a, uint32(w)))
							if ad != 0 {
								w = ad
								ab = ac
								continue
							}
							break
							break
						}
						x = ac
					} else {
						x = v
					}
					ae = *(*int32)(unsafe.Add(a, uint32(g)+24))
					if ae != 0 {
						y = ae
						af = x
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							m.StepsLeft = b - 1
							aL = m.T0[l1].(func(*base.Module, int32) int32)(m, y)
							a = m.M
							b = m.StepsLeft
							ag = aL + af
							ah = *(*int32)(unsafe.Add(a, uint32(y)))
							if ah != 0 {
								y = ah
								af = ag
								continue
							}
							break
							break
						}
						ai = ag
					} else {
						ai = x
					}
					aM = *(*int32)(unsafe.Add(a, uint32(e)))
					aj = aM + ai
					*(*int32)(unsafe.Add(a, uint32(e))) = aj
					ak = *(*int32)(unsafe.Add(a, uint32(g)+60))
					if ak == 4 {
						al = 0
						am = aj
					} else {
						m.StepsLeft = b - 1
						aN = m.T0[l1].(func(*base.Module, int32) int32)(m, ak)
						a = m.M
						b = m.StepsLeft
						aO = *(*int32)(unsafe.Add(a, uint32(e)))
						al = aN
						am = aO
					}
					*(*int32)(unsafe.Add(a, uint32(e))) = al + am
					an = t + 4
					if an != V+U<<2 {
						t = an
						continue
					}
					break
					break
				}
			}
		}
		aV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
		aW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
		as = 0
		i = *(*int32)(unsafe.Add(a, uint32(f)+4))
		if i&3 != 0 {
			j = i
			z = aq
		} else {
			ao = *(*int32)(unsafe.Add(a, uint32(i)+24))
			if ao == 0 {
				j = i
				z = aq
			} else {
				aP = *(*int32)(unsafe.Add(a, uint32(l)+32))
				m.StepsLeft = b - 1
				aQ = Fn3419(m, aP+996, ao)
				a = m.M
				b = m.StepsLeft
				aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
				j = aR
				z = base.I64_extend_i32_u(aQ)
			}
		}
		if j&3 != 0 {
			A = as
		} else {
			ap = *(*int32)(unsafe.Add(a, uint32(j)+28))
			if ap == 0 {
				A = as
			} else {
				aS = *(*int32)(unsafe.Add(a, uint32(l)+32))
				m.StepsLeft = b - 1
				aT = Fn3419(m, aS+996, ap)
				a = m.M
				b = m.StepsLeft
				A = base.I64_extend_i32_u(aT)
			}
		}
		at = A + (aV + (ar + aW) + z)
	} else {
		at = ar
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return at
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var az, o, H, aA, f, b, aB, I, aC, J, e, aD, aE, K, L, q int32
	var aF, k, N, O, P, r, Q, aG, aH, R, S, aI, s, T, p, U int32
	var V, t, u, W, X, aJ, Y, Z, aa, ab, ac, v, ad, w, x, ae int32
	var af, ag, ah, aK, ai, aj, ak, y, al, l, n, z, am, aL, aM, an int32
	var aN, aO, A, B, ao, aP, C, aQ, D, ap, E, aR, F, aq, ar, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, G, a0, c, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, as, at, au, g, h, av, i, j, a9, ba, bb, aw, ax, bc int32
	var bd, ay int64
	az = m.G0
	o = az - 16
	m.G0 = o
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f = aA & 15
	if f == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aB&64 != 0 {
		goto m
	}
n:
	ar = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aS == l3 {
		g = b
		h = ar
		goto a
	}
	if f == 1 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == l3 {
		av = b
		goto f
	}
	if uint32(f) < 3 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU == l3 {
		au = b
		goto g
	}
	if f == 3 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l3 == aV {
		goto o
	}
	if uint32(f) < 5 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aW == l3 {
		at = b
		goto h
	}
	if f == 5 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l3 == aX {
		goto p
	}
	if uint32(f) < 7 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY == l3 {
		as = b
		goto i
	}
	if f == 7 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aZ != l3 {
		goto b
	}
	i = b
	j = 7
d:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a9&8 != 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+j<<2)+44))
	aw = bb
r:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(ax)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ax)
s:
	m.G0 = o + 16
	m.StepsLeft = d
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto s
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if I == 0 {
		goto t
	}
	e = I
u:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 != aD {
		goto v
	}
	K = e
w:
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 0 {
		A = L
		goto j
	}
	goto c
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+1100))
	if 2 <= aP {
		goto x
	}
y:
	goto n
t:
	m.StepsLeft = d - 1
	aC = Fn5470(m, b, l2)
	a = m.M
	d = m.StepsLeft
	if aC == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J == 0 {
		goto k
	}
	e = J
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
j:
	B = A & -8
	if B == 0 {
		goto c
	}
	ao = A & 7
	if base.B2i32(b == B)&base.B2i32(uint32(f) <= uint32(ao)) != 0 {
		goto c
	}
	i = B
	j = ao
	goto d
A:
	q = o + 8
	aF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aF == 0 {
		goto B
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	O = 32 - N
	if k != 0 {
		goto C
	}
	P = 0
D:
	r = k + P<<2
	Q = l3 & 7
	if Q != 0 {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = 192
	if aH&R == R {
		goto F
	}
	S = 20
G:
	aI = *(*int32)(unsafe.Add(a, uint32(l3+S)))
	s = aI
l:
	T = s * -1640531527
	if uint32(T) <= 1 {
		goto H
	}
	p = T & -2
I:
	U = int32(uint32(p) >> (uint(N) % 32))
	V = U << 2
	t = r + V
	u = V + k
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if W == 0 {
		l = t
		n = u
		goto e
	}
	if p == W&-2 {
		goto J
	}
K:
	Y = -1
	Z = int32(int64(Y<<(uint(O)%32)) ^ int64(Y))
	aa = Z & (U + 1)
	ab = aa << 2
	ac = r + ab
	v = ab + k
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if ad == 0 {
		l = ac
		n = v
		goto e
	}
	w = 2
	x = ac
	ae = ad
	af = v
	ag = aa
L:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if p == ae&-2 {
		goto M
	}
N:
	ai = (w + ag) & Z
	aj = ai << 2
	ak = r + aj
	y = aj + k
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al != 0 {
		w = w + 1
		x = ak
		ae = al
		af = y
		ag = ai
		goto L
	}
	l = ak
	n = y
e:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q))) = l
O:
	bd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bd
	ay = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	z = base.I32_wrap_i64(ay)
	if z == 0 {
		goto z
	}
	am = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= uint32(aL) {
		goto P
	}
	an = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(aN) < 2 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aO
	goto j
v:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aE != l3 {
		goto A
	}
	K = e + 8
	goto w
B:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto O
C:
	P = int32(1) << (uint(O) % 32)
	goto D
E:
	if Q != 4 {
		s = l3 * -1640531527
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3^4)+8))
	s = aG
	goto l
F:
	S = 28
	goto G
H:
	p = -2
	goto I
J:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X&-8+X&7<<2)+4))
	if aJ == l3 {
		l = t
		n = u
		goto e
	}
	goto K
M:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = *(*int32)(unsafe.Add(a, uint32(ah&-8+ah&7<<2)+4))
	if aK == l3 {
		l = x
		n = af
		goto e
	}
	goto N
P:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	an = aM
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+1100)) = 0
	C = l2 + 1104
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+1104))
	if C == aQ {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(l2)+1120)) = -523986010112
	E = l2 + 1128
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+1128))
	if E == aR {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+1140)) = 0
	goto y
R:
	*(*int64)(unsafe.Add(a, uint32(l2)+1120)) = -523986010112
	D = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(l2)+1104)) = D + 3936
	ap = *(*int32)(unsafe.Add(a, uint32(D)+3940))
	*(*int32)(unsafe.Add(a, uint32(l2)+1108)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+3940)) = C
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+1140)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(l2)+1128)) = F + 3816
	aq = *(*int32)(unsafe.Add(a, uint32(F)+3820))
	*(*int32)(unsafe.Add(a, uint32(l2)+1132)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+3820)) = E
	goto U
f:
	i = av
	j = 1
	goto d
a:
	i = g
	j = h
	goto d
g:
	g = au
	h = 2
	goto a
h:
	g = at
	h = 4
	goto a
i:
	g = as
	h = 6
	goto a
b:
	G = b
V:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a0&16 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(G)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 == l3 {
		g = c
		h = ar
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a2 == l3 {
		av = c
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3 == l3 {
		au = c
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l3 == a4 {
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a5 == l3 {
		at = c
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l3 == a6 {
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a7 == l3 {
		as = c
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if a8 != l3 {
		G = c
		goto V
	}
	g = c
	h = 7
	goto a
o:
	i = b
	j = 3
	goto d
p:
	i = b
	j = 5
	goto d
W:
	g = c
	h = 3
	goto a
X:
	g = c
	h = 5
	goto a
q:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1)+36)))
	aw = ba
	goto r
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, an, v, j, w, d, ao, x, y, ap, aq, z, A, ar, k int32
	var B, C, as, D, E, F, G, H, g, I, J, K, l, L, N, O int32
	var n, P, o, p, Q, at, R, S, T, h, au, av, U, V, W, X int32
	var Y, i, Z, aa, ab, q, ac, ad, ae, r, af, s, t, ag, aw, ah int32
	var e, f, ax, ai, ay, aj, az, ak, aA, aB, al, aC, aD, u int32
	am = m.G0
	c = am - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	m.StepsLeft = b - 1
	Fn6981(m, c+16, c+28, c+12)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if an != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(h) <= 1 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	m.StepsLeft = b - 1
	av = Fn1135(m, l2, int32(1)<<(uint(32-au)%32))
	a = m.M
	b = m.StepsLeft
	if av == 2 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	V = 32 - U
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = int32(uint32(h) >> (uint(U) % 32))
	Y = 2
	i = W + X<<(uint(Y)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(Z) < uint32(Y) {
		goto e
	}
	ab = -1
	q = 1
	ac = i
	ad = X
	ae = Z
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae | r
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = (q + ad) & int32(int64(ab<<(uint(V)%32))^int64(ab))
	t = af + s<<2
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(r) < uint32(ag) {
		q = q + r
		ac = t
		ad = s
		ae = ag
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ah = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + int32(1)<<(uint(32-aw)%32)<<(uint(ah)%32) + s<<(uint(ah)%32)
	e = t
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ax))) = l3
	ai = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ay + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj == az {
		goto g
	}
	al = aj
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aC+al<<2))) = l3
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD + 1
	u = ai
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto c
d:
	v = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(v) < uint32(w) {
		u = v
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(d) <= 1 {
		goto a
	}
	if w == 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	z = 32 - aq
	A = int32(1) << (uint(z) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar != 0 {
		goto j
	}
	k = 0
k:
	if uint32(y+ap) < uint32(int32(uint32(k*3)>>2)) {
		e = j
		f = d
		goto b
	}
	B = 2
	if uint32(y) < uint32(int32(uint32(k)>>(uint(B)%32))) {
		goto l
	}
	C = A
m:
	m.StepsLeft = b - 1
	as = Fn1135(m, l2, C)
	a = m.M
	b = m.StepsLeft
	if as == 2 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	E = 32 - D
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = int32(uint32(d) >> (uint(D) % 32))
	H = 2
	g = F + G<<(uint(H)%32)
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(I) < uint32(H) {
		goto n
	}
	K = -1
	l = 1
	L = g
	N = G
	O = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = O | n
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = (l + N) & int32(int64(K<<(uint(E)%32))^int64(K))
	p = P + o<<2
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(n) < uint32(Q) {
		l = l + n
		L = p
		N = o
		O = Q
		goto o
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	R = 2
	S = p
	T = P + int32(1)<<(uint(32-at)%32)<<(uint(R)%32) + o<<(uint(R)%32)
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	e = S
	f = d
	goto b
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ao - x
	e = j
	f = d | x
	goto b
j:
	k = A
	goto k
l:
	C = B << (uint(z) % 32)
	goto m
n:
	if F != 0 {
		goto q
	}
	J = 0
r:
	S = g
	T = g + J<<2
	goto p
q:
	J = int32(1) << (uint(E) % 32)
	goto r
e:
	if W != 0 {
		goto s
	}
	aa = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i + aa<<2
	e = i
	f = h
	goto b
s:
	aa = int32(1) << (uint(V) % 32)
	goto t
g:
	ak = 3
	m.StepsLeft = b - 1
	aA = Fn11080(m, l1, 1, 4, 2, ak, ak, 268435455)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = aB
	goto h
}
func Fn7153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, d, e, c, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, h, af, ag, r, ah, O, s, P, Q, R int32
	var i, j, k, l, t, ai, n, S, aj, ak, al, T, am, an, ao, U int32
	var o, V, ap, aq, ar, W, as, u, X, Y, Z, at, aa, au, av, aw int32
	var ab, ac, v, ax, f, ay, p, az, ad, aA, q, aB int32
	var aC int64
	ae = m.G0
	g = ae - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == c {
		h = e
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	x = c + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	y = w & 255
	if 0 <= w {
		goto d
	}
	if x == e {
		h = e
		goto a
	}
	z = y & 127
	A = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	B = c + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	C = A & 255
	if 0 <= A {
		goto e
	}
	if B == e {
		h = e
		goto a
	}
	D = C<<7&16256 | z
	E = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	F = c + 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	G = E & 255
	if 0 <= E {
		goto f
	}
	if F == e {
		h = e
		goto a
	}
	H = G<<14&2080768 | D
	I = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	J = c + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	K = I & 255
	if 0 <= I {
		goto g
	}
	if J == e {
		h = e
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	N = c + 5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	if 15 < uint32(L) {
		h = N
		goto a
	}
	l = K<<21&266338304 | L<<28 | H
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if uint32(ai) <= uint32(l) {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+36))
	U = *(*int32)(unsafe.Add(a, uint32(ao+l<<2)))
	if an|U&67108864 == 0 {
		goto j
	}
	u = U & 16777215
	X = *(*int32)(unsafe.Add(a, uint32(t)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if uint32(Y) <= uint32(u) {
		goto k
	}
	Z = l0 + 16
	at = *(*int32)(unsafe.Add(a, uint32(X)+20))
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(at+u<<2))))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa == au {
		goto l
	}
	ab = aa
m:
	ac = 1
	v = ab + ac
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	if v == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(ax+v<<3-8))) = aC<<9 | 200
	f = ac
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
n:
	ad = 0
	aA = m.G0
	q = aA - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	m.StepsLeft = b - 1
	aB = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = aB
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ay = m.G0
	p = ay - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	m.StepsLeft = b - 1
	az = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = az
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = int32(int64(j<<(uint(i)%32)) | int64(k))
	goto h
a:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8400252
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + h - af
	r = 0
	ah = m.G0
	O = 16
	s = ah - O
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	m.StepsLeft = b - 1
	P = Fn5133(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + O
	if P == 0 {
		f = r
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if R == 0 {
		f = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	f = r
	goto b
d:
	i = 0
	j = y
	k = 0
	goto c
e:
	i = 7
	j = C
	k = z
	goto c
f:
	i = 14
	j = G
	k = D
	goto c
g:
	i = 21
	j = K
	k = H
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if S != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	T = aj + ak - al
p:
	m.StepsLeft = b - 1
	am = Fn7050(m, n, T, 8516997)
	a = m.M
	b = m.StepsLeft
	f = am
	goto b
o:
	T = S
	goto p
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if V != 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	W = ap + aq - ar
r:
	m.StepsLeft = b - 1
	as = Fn7050(m, o, W, 8471932)
	a = m.M
	b = m.StepsLeft
	f = as
	goto b
q:
	W = V
	goto r
l:
	m.StepsLeft = b - 1
	av = Fn11044(m, Z, 1, 64)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ab = aw
		goto m
	}
	f = 0
	goto b
}
func Fn7160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, f, h, g, i, c, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, l, n, o, j, as, x, U, at, au, av int32
	var d, p, V, aw, ax, ay, W, az, aA, aB, X, aC, q, y, Y, aD int32
	var z, aE, Z, A, aF, e, aa, r, aG, ab, aH, aI, aJ, aK, aL, aM int32
	var ac, ad, aN, aO, s, ae, aP, aQ, aR, af, aS, t, ag, u, ah, aT int32
	var aU, aV, ai, aW, aj, ak, aX, aY, aZ, al, am, B, a0, k, a1, v int32
	var a2, an, a3, w, a4 int32
	var ao, a5, C, ap, aq int64
	ar = m.G0
	f = ar - 32
	m.G0 = f
	h = 8400648
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if i == c {
		d = h
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	E = c + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	F = D & 255
	if 0 <= D {
		goto g
	}
	if i == E {
		d = h
		goto a
	}
	G = F & 127
	H = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	I = c + 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	J = H & 255
	if 0 <= H {
		goto h
	}
	if i == I {
		d = h
		goto a
	}
	K = J<<7&16256 | G
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	N = c + 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	O = L & 255
	if 0 <= L {
		goto i
	}
	if i == N {
		d = h
		goto a
	}
	P = O<<14&2080768 | K
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	R = c + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	S = Q & 255
	if 0 <= Q {
		goto j
	}
	if i == R {
		d = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c + 5
	if 15 < uint32(T) {
		d = h
		goto a
	}
	j = S<<21&266338304 | T<<28 | P
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(as)+32))
	U = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(U) <= uint32(j) {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at+j<<2)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+15)))
	if av == 3 {
		q = j
		y = U
		Y = x
		goto m
	}
	d = 8507291
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if V != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	W = aw + ax - ay
o:
	m.StepsLeft = b - 1
	az = Fn7050(m, p, W, d)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		k = 0
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(X)+24))
	q = aA
	y = aC
	Y = X
m:
	if uint32(y) <= uint32(q) {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	z = *(*int32)(unsafe.Add(a, uint32(aD+q<<2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if aE != 3 {
		goto q
	}
	ao = 254
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 510
	Z = 0
	A = f + 24
	aF = m.G0
	e = aF - 32
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if aa != 0 {
		goto r
	}
f:
	ag = 0
	m.StepsLeft = b - 1
	Fn10874(m, ag, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	an = 0
	a3 = m.G0
	w = a3 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	m.StepsLeft = b - 1
	a4 = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = a4
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a1 = m.G0
	v = a1 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	m.StepsLeft = b - 1
	a2 = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = a2
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return k
c:
	j = int32(int64(n<<(uint(l)%32)) | int64(o))
	goto k
g:
	l = 0
	n = F
	o = 0
	goto c
h:
	l = 7
	n = J
	o = G
	goto c
i:
	l = 14
	n = O
	o = K
	goto c
j:
	l = 21
	n = S
	o = P
	goto c
l:
	d = 8517077
	goto a
n:
	W = V
	goto o
t:
	if t == 0 {
		k = Z
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(237 < uint64(aq&510))|base.I32_wrap_i64(aq&1) == 0 {
		goto u
	}
	aj = l0 + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ak == aX {
		goto v
	}
	al = ak
w:
	am = 1
	B = al + am
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	if B == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(a0+B<<3-8))) = base.I64_extend_i32_u(z)<<9 | 200
	k = am
	goto b
d:
	m.G0 = e + 32
	goto t
e:
	C = *(*int64)(unsafe.Add(a, uint32(A)))
	if C&510 == 256 {
		t = 1
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ae == 0 {
		goto x
	}
	af = ae
y:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = ap
	m.StepsLeft = b - 1
	aS = Fn7388(m, s, aO, af, e+8, e)
	a = m.M
	b = m.StepsLeft
	t = aS
	goto d
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	ab = aG + aa<<4
	aH = *(*int32)(unsafe.Add(a, uint32(ab-8)))
	if r == aH {
		goto z
	}
	if r == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int64)(unsafe.Add(a, uint32(aM+r<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = a5
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac - 1
	goto e
A:
	if r != 0 {
		goto B
	}
	ad = 8485692
C:
	m.StepsLeft = b - 1
	aN = Fn7124(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto e
	}
	t = 0
	goto d
z:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ab-4))))
	if aI != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 256
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aK+1) <= uint32(aJ) {
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto e
	}
	t = 0
	goto d
B:
	ad = 8484990
	goto C
x:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	af = aP + aQ - aR
	goto y
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ah != 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = aT + aU - aV
E:
	m.StepsLeft = b - 1
	aW = Fn7050(m, u, ai, 8514500)
	a = m.M
	b = m.StepsLeft
	k = aW
	goto b
D:
	ai = ah
	goto E
v:
	m.StepsLeft = b - 1
	aY = Fn11044(m, aj, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		k = Z
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = aZ
	goto w
}
func Fn7360(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, E, F, G, r, H, I, J, e, K, L, N, s, O, P int32
	var Q, f, R, S, T, t, U, V, W, g, X, Y, Z, u, aa, ab int32
	var ac, h, ad, ae, af, v, ag, ah, ai, i, aj, ak, al, w, am, an int32
	var ao, j, ap, aq, ar, x, as, at, au, k, av, aw, ax, y, ay, az int32
	var aA, l, aB, aC, aD, z, aE, aF, aG, n, aH, aI, aJ, A, aK, aL int32
	var aM, o, aN, aO, aP, B, aQ, aR, C, aS, p, aT, aU, aV, D, aW int32
	var aX, aY, c int32
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == E {
		goto c
	}
	r = q
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(r+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K == e {
		goto e
	}
	s = e
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(s+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R == f {
		goto g
	}
	t = f
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(t+U))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = W + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == g {
		goto i
	}
	u = g
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aa))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad == h {
		goto k
	}
	v = h
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(v+ag))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == i {
		goto m
	}
	w = i
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(w+am))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == j {
		goto o
	}
	x = j
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(x+as))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = au + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == k {
		goto q
	}
	y = k
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(y+ay))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = aA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aB == l {
		goto s
	}
	z = l
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(z+aE))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = aG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH == n {
		goto u
	}
	A = n
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(A+aK))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = aM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN == o {
		goto w
	}
	B = o
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aQ))) = uint8(aR)
	C = 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = aS + C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aT == p {
		goto y
	}
	D = p
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(D+aW))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY + 1
	c = C
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	F = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = G
	goto d
e:
	m.StepsLeft = b - 1
	L = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		c = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = N
	goto f
g:
	m.StepsLeft = b - 1
	S = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = T
	goto h
i:
	m.StepsLeft = b - 1
	Y = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		c = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = Z
	goto j
k:
	m.StepsLeft = b - 1
	ae = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = af
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		c = d
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = al
	goto n
o:
	m.StepsLeft = b - 1
	aq = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = ar
	goto p
q:
	m.StepsLeft = b - 1
	aw = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		c = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = ax
	goto r
s:
	m.StepsLeft = b - 1
	aC = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = aD
	goto t
u:
	m.StepsLeft = b - 1
	aI = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		c = d
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = aJ
	goto v
w:
	m.StepsLeft = b - 1
	aO = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = aP
	goto x
y:
	m.StepsLeft = b - 1
	aU = Fn11088(m, l0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = aV
	goto z
}
func Fn7378(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, f, v, w, n, h, d, c, e, x, y, z, A, B, C int32
	var D, i, E, F, o, p, G, H, I, J, K, L, j, k, N, O int32
	var P, Q, R, S, T, U, l, V, W, X, q, Y, Z, aa, r, ab int32
	var ac, ad, s, ae, ak, af, ag, al, ah, ai, t int32
	var aj int64
	u = 2
	if 536870911 < uint32(l0) {
		t = u
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, _consts[100]))
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	f = Fn1061(m, l0<<3)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		t = u
		goto a
	}
	if l0 == 0 {
		goto b
	}
	v = l0 & 7
	w = l0 << 2
	n = f + w
	if uint32(l0) < 8 {
		goto c
	}
	h = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = f + h
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	e = n + h
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	x = 4
	*(*int32)(unsafe.Add(a, uint32(d+x))) = c
	*(*int32)(unsafe.Add(a, uint32(e+x))) = c
	y = 8
	*(*int32)(unsafe.Add(a, uint32(d+y))) = c
	*(*int32)(unsafe.Add(a, uint32(e+y))) = c
	z = 12
	*(*int32)(unsafe.Add(a, uint32(d+z))) = c
	*(*int32)(unsafe.Add(a, uint32(e+z))) = c
	A = 16
	*(*int32)(unsafe.Add(a, uint32(d+A))) = c
	*(*int32)(unsafe.Add(a, uint32(e+A))) = c
	B = 20
	*(*int32)(unsafe.Add(a, uint32(d+B))) = c
	*(*int32)(unsafe.Add(a, uint32(e+B))) = c
	C = 24
	*(*int32)(unsafe.Add(a, uint32(d+C))) = c
	*(*int32)(unsafe.Add(a, uint32(e+C))) = c
	D = 28
	*(*int32)(unsafe.Add(a, uint32(d+D))) = c
	*(*int32)(unsafe.Add(a, uint32(e+D))) = c
	i = h + 32
	if w&2147483616 != i {
		h = i
		goto d
	}
	if v == 0 {
		goto b
	}
	E = n + i
	F = f + i
e:
	o = F
	p = E
	G = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	I = 4
	J = G - 1
	if J != 0 {
		o = o + I
		p = p + I
		G = J
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, _consts[101])) = f
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	if uint32(l0) < 2 {
		goto g
	}
	K = base.I32_clz(l0 - 1)
h:
	*(*int64)(unsafe.Add(a, _consts[100])) = base.I64_extend_i32_u(K) | aj&-256 + 256
	if g != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	t = 1
a:
	m.StepsLeft = b
	return t
c:
	E = n
	F = f
	goto e
g:
	K = 32
	goto h
i:
	L = int32(1) << (uint(32-base.I32_wrap_i64(aj)&255) % 32)
	j = g
	k = g + L<<2
	N = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(O) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ah = 4
	ai = N + 1
	if ai != L {
		j = j + ah
		k = k + ah
		N = ai
		goto k
	}
	goto j
l:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	Q = 32 - P
	R = *(*int32)(unsafe.Add(a, _consts[101]))
	S = O & -2
	T = int32(uint32(S) >> (uint(P) % 32))
	U = 2
	l = R + T<<(uint(U)%32)
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(V) < uint32(U) {
		goto n
	}
	X = -1
	q = 1
	Y = T
	Z = l
	aa = V
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa | r
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	ac = (q + Y) & int32(int64(X<<(uint(Q)%32))^int64(X))
	ad = ac << 2
	s = ab + ad
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(r) < uint32(ae) {
		q = q + r
		Y = ac
		Z = s
		aa = ae
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	af = s
	ag = ab + int32(1)<<(uint(32-ak)%32)<<2 + ad
p:
	*(*int32)(unsafe.Add(a, uint32(af))) = S
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = al
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto m
n:
	if R != 0 {
		goto q
	}
	W = 0
r:
	af = l
	ag = l + W<<2
	goto p
q:
	W = int32(1) << (uint(Q) % 32)
	goto r
}
func Fn7388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, l, e, n, G, j, p, w, q, H, I, ak, al, J, am int32
	var an, ao, ap, aq, ar, d, x, K, L, f, r, s, as, at, N, O int32
	var P, au, y, Q, R, g, t, u, av, S, z, A, T, aw, B, C int32
	var ax, U, D, V, W, X, E int32
	var h, i, Y, Z, aa, ab, o, k, ac, ad, ae, af, F, ag, v, ah int64
	var ai int64
	aj = m.G0
	c = aj - 80
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	if h == i {
		E = 1
		goto e
	}
	Y = 510
	Z = h & Y
	aa = 237
	ab = i & Y
	if base.B2i32(uint64(aa) < uint64(Z))|base.B2i32(uint64(aa) < uint64(ab)) == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint64(Z) < 238 {
		goto o
	}
	L = int32(uint32(base.I32_wrap_i64(h)) >> 1)
p:
	switch L&255 - 111 {
	case 0:
		N = K
		O = l1 + 32
		goto f
	default:
		f = 0
	case 8:
		goto q
	case 9:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	}
c:
	m.StepsLeft = b - 1
	r = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn1061(m, r+1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto g
	}
	if r != 0 {
		goto x
	}
y:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(r+s))) = uint8(as)
	y = s
	Q = K
z:
	if uint64(ab) < 238 {
		goto A
	}
	R = int32(uint32(base.I32_wrap_i64(i)) >> 1)
B:
	switch R&255 - 111 {
	case 0:
		goto C
	default:
		g = 0
	case 8:
		goto D
	case 9:
		goto E
	case 12:
		goto F
	case 13:
		goto G
	case 14:
		goto H
	case 15:
		goto I
	case 16:
		goto J
	}
d:
	m.StepsLeft = b - 1
	t = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn1061(m, t+1)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto h
	}
	if t != 0 {
		goto K
	}
L:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(u+t))) = uint8(av)
	z = u
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	A = 16
	T = c + A
	aw = m.G0
	B = aw - A
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = T
	m.StepsLeft = b - 1
	C = Fn5133(m, 8452000, T)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + A
	if C != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
g:
	E = 0
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return E
f:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = h
	m.StepsLeft = b - 1
	P = Fn7385(m, c+40, N)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	y = P
	Q = au
	goto z
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	N = at
	O = l1 + 32
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	l = c + 48
	e = 1
	o = *(*int64)(unsafe.Add(a, uint32(c+56)))
	k = *(*int64)(unsafe.Add(a, uint32(l)))
	if o == k {
		d = e
		goto a
	}
	ac = 1
	ad = 0
	if base.B2i32(base.B2i32(o&ac == ad) == 0)&base.B2i32(k&ac == ad) != 0 {
		goto b
	}
	ae = o & 510
	if ae != 200 {
		goto Q
	}
	v = k & 510
	n = base.I32_wrap_i64(int64(uint64(o) >> 9))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	switch G - 2 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	if base.B2i32(G == 1)&base.B2i32(v == 224) != 0 {
		d = e
		goto a
	}
	if v != 200 {
		goto b
	}
i:
	j = base.I32_wrap_i64(int64(uint64(k) >> 9))
	if n == j {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if p != 0 {
		goto T
	}
U:
	q = n
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = base.B2i32(j == q)
	if j == q {
		d = H
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if I != 0 {
		q = I
		goto V
	}
	d = H
a:
	x = d
j:
	if x == 0 {
		goto P
	}
	E = 1
	goto e
k:
	x = base.B2i32(uint64(F-218) < 4)
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = 0
	goto a
W:
	m.StepsLeft = b - 1
	ar = Fn4354(m, l)
	a = m.M
	b = m.StepsLeft
	if ar == 2 {
		d = e
		goto a
	}
	goto b
X:
	m.StepsLeft = b - 1
	aq = Fn4354(m, l)
	a = m.M
	b = m.StepsLeft
	if aq != 3 {
		goto b
	}
	d = e
	goto a
Y:
	m.StepsLeft = b - 1
	ap = Fn4354(m, l)
	a = m.M
	b = m.StepsLeft
	if ap != 1 {
		goto b
	}
	d = e
	goto a
Z:
	m.StepsLeft = b - 1
	ao = Fn4354(m, l)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto b
	}
	d = e
	goto a
Q:
	af = 510
	F = k & af
	if base.B2i32((o^k)&af == 0)&base.B2i32(F != 200) != 0 {
		d = e
		goto a
	}
	ag = int64(uint64(ae-212) >> 1)
	if 10 < uint64(ag) {
		goto b
	}
	switch base.I32_wrap_i64(ag) - 2 {
	case 0:
		goto k
	case 1:
		goto aa
	case 2, 3, 4:
		goto b
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto W
	default:
	}
	goto k
aa:
	if F != 220 {
		goto b
	}
	d = e
	goto a
S:
	ai = v - 200
	if 20 < uint64(ai) {
		goto b
	}
	switch base.I32_wrap_i64(ai) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto b
	case 11, 17, 19:
		d = e
		goto a
	default:
		goto i
	}
R:
	ah = v - 200
	if 20 < uint64(ah) {
		goto b
	}
	switch base.I32_wrap_i64(ah) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto b
	case 13, 17, 19:
		d = e
		goto a
	default:
		goto i
	}
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak != n {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al != j {
		goto l
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(j)+12)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(am) <= uint32(J) {
		d = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(p+J<<2)+12))
	x = base.B2i32(an == w)
	goto j
T:
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w != 0 {
		goto ab
	}
	goto U
t:
	f = 8575914
	goto c
u:
	f = 8577980
	goto c
s:
	f = 8573949
	goto c
v:
	f = 8575879
	goto c
w:
	f = 8577944
	goto c
q:
	f = 8574876
	goto c
r:
	f = 8573820
	goto c
o:
	L = 111
	goto p
x:
	base.MemoryCopy(m, s, f, r)
	goto y
C:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	m.StepsLeft = b - 1
	S = Fn7385(m, c+32, Q)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto h
	}
	z = S
	goto M
G:
	g = 8575914
	goto d
H:
	g = 8577980
	goto d
F:
	g = 8573949
	goto d
I:
	g = 8575879
	goto d
J:
	g = 8577944
	goto d
D:
	g = 8574876
	goto d
E:
	g = 8573820
	goto d
A:
	R = 111
	goto B
K:
	base.MemoryCopy(m, u, g, t)
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	ax = m.G0
	U = 16
	D = ax - U
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	m.StepsLeft = b - 1
	V = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + U
	if V == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if X == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn7586(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, l, u, n, v, i, d, e, w, h, x, y, z, j, A int32
	var B, f, C, D, E, F, o, G, H, I, J, K, k, L, N, g int32
	var p, O, P, q, Q, R, S, T, U, V, r, W, X, s, Y, Z int64
	var aa, ab, ac, ad, ae int64
	t = m.G0
	b = t - 144
	m.G0 = b
	l = b + 96
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	Fn5502(m, l, u)
	a = m.M
	c = m.StepsLeft
	n = b + 104
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(v)
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	O = int64(*(*uint16)(unsafe.Add(a, uint32(n))))
	if p^5764607523034259824|(O^75) == 0 {
		d = 25529328
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	i = b + 136
	q = int64(*(*uint16)(unsafe.Add(a, uint32(i))))
	if P^4827858800541198458|(q^78) == 0 {
		d = 25529348
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	R = int64(*(*uint16)(unsafe.Add(a, uint32(i))))
	if Q^5188146770730838138|(R^75) == 0 {
		d = 25529368
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	T = int64(*(*uint16)(unsafe.Add(a, uint32(i))))
	if S^5980780305148045434|(T^71) == 0 {
		d = 25529388
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if U^6052837899185973370|(q^87) != 0 {
		e = l
		goto e
	}
	d = 25529408
a:
	e = d + 10
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(w)
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+87)) = h
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	W = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	x = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(x)
	X = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	y = *(*int32)(unsafe.Add(a, uint32(b)+135))
	*(*int32)(unsafe.Add(a, uint32(b)+39)) = y
	m.StepsLeft = c - 1
	z = Fn7587(m, l0, h, b+48, b+32, b+80)
	a = m.M
	c = m.StepsLeft
	if z == h {
		g = 0
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+71)) = j
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(A)
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	B = *(*int32)(unsafe.Add(a, uint32(b)+135))
	*(*int32)(unsafe.Add(a, uint32(b)+7)) = B
	m.StepsLeft = c - 1
	f = Fn7587(m, l0, 1, b+16, b, b - -64)
	a = m.M
	c = m.StepsLeft
	if f == j {
		g = f
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+90)))
	if C == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	if D == 0 {
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(E)
	aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if F != 0 {
		goto d
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+137)) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(b)+135)) = uint16(o)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if G != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+131)) = 0
d:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+88))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b+136))))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if base.I64_extend_i32_u(H^I)&65535|(ab^ac) == 0 {
		goto f
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(K)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	g = f
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return g
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+2)) = k
	L = 28261
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(L)
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(k)
	N = 16967
	*(*uint16)(unsafe.Add(a, uint32(l1)+7)) = uint16(N)
	g = f
	goto b
f:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(J)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	g = f
	goto b
}
func Fn7589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cG, c, cH, aF, S, aG, aH, l, C, ag, cI, D, O, K, cJ, aI int32
	var aJ, T, ah, cK, aK, aL, cL, aM, U, ai, cM, aN, aO, aP, x, j int32
	var cN, cO, cP, cQ, cR, aQ, ab, aR, k, d, aS, cS, cT, cU, aT, cV int32
	var cW, cX, aU, aV, aW, cY, aX, ac, aY, y, cZ, aZ, c0, a0, z, E int32
	var aj, c1, i, P, n, c2, a1, a2, ak, al, am, c3, a3, an, a4, a5 int32
	var ao, ap, a6, c4, a7, a8, a9, ba, bb, bc, p, q, c5, bd, c6, be int32
	var c7, bf, c8, bg, c9, da, db, dc, bh, bi, dd, bj, aq, ar, as, de int32
	var bk, at, bl, bm, au, av, bn, df, bo, bp, bq, br, bs, bt, r, s int32
	var dg, bu, dh, bv, di, bw, dj, bx, dk, dl, dm, dn, by, bz, bA, A int32
	var g, do, dp, dq, dr, ds, bB, bC, aw, bD, ax, bE, bF, ay, az, bG int32
	var dt, bH, bI, bJ, bK, bL, bM, t, u, du, bN, dv, bO, dw, bP, dx int32
	var bQ, dy, dz, dA, dB, bR, bS, f, e, bT, dC, dD, dE, dF, bU, bV int32
	var dG, dH, bW, bX, bY, dI, dJ, dK, dL, bZ, b0, o, dM, b1, dN, dO int32
	var b2, dP, b3, b4, dQ, V, dR, aA, b5, dS, b6, b7, b8, F, dT, b9 int32
	var ca, dU, W, cb, dV, dW, cc, cd, Q, ce, cf, cg, dX, dY, R, ad int32
	var dZ, h, d0, d1, d2, ch, d3, d4, d5, d6, d7, ci, cj, B, X, d8 int32
	var d9, ck, cl, aB, cm, cn, co, cp, cq, ea, cr, cs, eb, ct, ec, aC int32
	var cu, ed, ee, cv, ef, cw, eg, cx, Y int32
	var eh, Z, ae, v, G, aD, cy, L, H, ei, cz, cA, ej, aa, af, w int64
	var I, aE, cB, N, J, ek, cC, cD, cE, cF, el int64
	_, _ = cS, cW
	cG = m.G0
	c = cG - 96
	m.G0 = c
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF&64 != 0 {
		goto q
	}
	S = cH
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF&1024 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	if S != 0 {
		goto t
	}
	a0 = 2
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a0
	ej = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ej
	z = c + 56
	E = c + 24
	aj = 0
	c1 = m.G0
	i = c1 - 16
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(E)))
	af = int64(uint64(aa) >> 32)
	P = base.I32_wrap_i64(af)
	n = base.I32_wrap_i64(aa)
	if af != 2 {
		goto v
	}
	if uint64(aa) < 8589934592 {
		goto f
	}
	ak = 2
w:
	al = ak << 1
	am = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(am+n))))
	if 26 <= uint32((c3-97)&65535) {
		goto f
	}
	a3 = am + 2
	if al != a3 {
		am = a3
		goto x
	}
	an = al - 2
	a4 = 14
	if an&a4 == a4 {
		goto y
	}
	a5 = 1
	ao = n
	ap = i
	a6 = 0 - (int32(uint32(an)>>(uint(a5)%32))+a5)&7
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(c4)
	a7 = 1
	a8 = ap + a7
	a9 = ao + 2
	ba = a6 + a7
	if ba != 0 {
		ao = a9
		ap = a8
		a6 = ba
		goto z
	}
	bb = a9
	bc = a8
A:
	if 14 <= uint32(an) {
		goto B
	}
C:
	bi = ak + base.B2i32(af != 2)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = P - bi
	bA = bi
D:
	*(*int32)(unsafe.Add(a, uint32(E))) = n + bA<<1
	w = *(*int64)(unsafe.Add(a, uint32(E)))
	I = int64(uint64(w) >> 32)
	A = base.I32_wrap_i64(I)
	g = base.I32_wrap_i64(w)
	if w&-4294967296 != 17179869184 {
		goto E
	}
F:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 25 < uint32((dp-65)&65535) {
		f = g
		e = A
		N = w
		J = I
		goto d
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 25 < uint32((dq-97)&65535) {
		f = g
		e = A
		N = w
		J = I
		goto d
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if 25 < uint32((dr-97)&65535) {
		f = g
		e = A
		N = w
		J = I
		goto d
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if 25 < uint32((ds-97)&65535) {
		f = g
		e = A
		N = w
		J = I
		goto d
	}
	bB = i | 3
	bC = 4
	if uint32(bC) <= uint32(A) {
		goto G
	}
	aw = A
H:
	bD = aw << 1
	ax = bD - 2
	bE = 14
	if ax&bE == bE {
		goto I
	}
	bF = 1
	ay = g
	az = bB
	bG = (int32(uint32(ax)>>(uint(bF)%32)) + bF) & 7
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dt)
	bH = 1
	bI = az + bH
	bJ = ay + 2
	bK = bG - bH
	if bK != 0 {
		ay = bJ
		az = bI
		bG = bK
		goto J
	}
	bL = bJ
	bM = bI
K:
	if 14 <= uint32(ax) {
		goto L
	}
M:
	bS = aw + base.B2i32(I != 4)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A - bS
	*(*int32)(unsafe.Add(a, uint32(E))) = g + bS<<1
	aE = *(*int64)(unsafe.Add(a, uint32(E)))
	cB = int64(uint64(aE) >> 32)
	f = base.I32_wrap_i64(aE)
	e = base.I32_wrap_i64(cB)
	N = aE
	J = cB
d:
	if J != 2 {
		goto N
	}
O:
	if uint32(e) < 2 {
		o = e
		goto a
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 25 < uint32((dC-65)&65535) {
		o = e
		goto a
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 25 < uint32((dD-65)&65535) {
		o = e
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(dF)
	bU = e - 2
	if uint32(bU) <= uint32(e) {
		goto P
	}
	bV = 0
Q:
	o = bV - base.B2i32(e != 2)
a:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(dM)
	ek = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(z))) = ek
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+17)) = uint16(b1)
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(dN)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(z)+19)) = uint8(b1)
k:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if dO != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8601833
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = l1 + 8
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	if S != 0 {
		goto S
	}
	aH = 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aH
	eh = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eh
	l = c + 56
	C = c + 32
	ag = 0
	cI = m.G0
	D = cI - 16
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(C)))
	ae = int64(uint64(Z) >> 32)
	O = base.I32_wrap_i64(ae)
	K = base.I32_wrap_i64(Z)
	if ae != 2 {
		goto U
	}
	if uint64(Z) < 8589934592 {
		goto i
	}
	T = 2
V:
	ah = ag
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(K+ah))))
	if 26 <= uint32((cK-97)&255) {
		goto i
	}
	aK = ah + 1
	if aK != T {
		ah = aK
		goto W
	}
	if T != 0 {
		goto X
	}
Y:
	aL = T + base.B2i32(ae != 2)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O - aL
	aP = aL
Z:
	*(*int32)(unsafe.Add(a, uint32(C))) = K + aP
	v = *(*int64)(unsafe.Add(a, uint32(C)))
	G = int64(uint64(v) >> 32)
	x = base.I32_wrap_i64(G)
	j = base.I32_wrap_i64(v)
	if v&-4294967296 != 17179869184 {
		goto aa
	}
ab:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 25 < uint32((cO-65)&255) {
		k = j
		d = x
		L = v
		H = G
		goto e
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 25 < uint32((cP-97)&255) {
		k = j
		d = x
		L = v
		H = G
		goto e
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 25 < uint32((cQ-97)&255) {
		k = j
		d = x
		L = v
		H = G
		goto e
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if 25 < uint32((cR-97)&255) {
		k = j
		d = x
		L = v
		H = G
		goto e
	}
	aQ = 4
	if uint32(aQ) <= uint32(x) {
		goto ac
	}
	ab = x
ad:
	if ab != 0 {
		goto ae
	}
af:
	aR = ab + base.B2i32(G != 4)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = x - aR
	*(*int32)(unsafe.Add(a, uint32(C))) = j + aR
	aD = *(*int64)(unsafe.Add(a, uint32(C)))
	cy = int64(uint64(aD) >> 32)
	k = base.I32_wrap_i64(aD)
	d = base.I32_wrap_i64(cy)
	L = aD
	H = cy
e:
	if H != 2 {
		goto ag
	}
ah:
	cS = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		y = d
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 25 < uint32((cT-65)&255) {
		y = d
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 26 <= uint32((cU-65)&255) {
		y = d
		goto b
	}
	if uint32(d) < 2 {
		goto ai
	}
	aT = 2
aj:
	ac = aT
	aY = 2
ak:
	if ac != 0 {
		goto al
	}
am:
	y = d - ac - base.B2i32(aY != d)
b:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(cZ)
	ei = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ei
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(aZ)
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aZ)
l:
	goto k
S:
	aH = S
	goto T
i:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(l))) = cA
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(l))) = cz
	goto l
an:
	if ae != 3 {
		goto ao
	}
ap:
	aM = 3
	if uint32(aM) <= uint32(O) {
		goto aq
	}
	U = O
ar:
	ai = ag
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(K+ai))))
	if uint32((cM-97)&255) < 26 {
		goto at
	}
	goto i
U:
	if uint64(Z) < 12884901888 {
		goto m
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if cJ != 45 {
		goto an
	}
	aI = 2
	if uint32(aI) <= uint32(O) {
		goto au
	}
	aJ = O
av:
	T = aJ
	goto V
au:
	aJ = aI
	goto av
X:
	base.MemoryCopy(m, D, K, T)
	goto Y
ao:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	if cL != 45 {
		goto m
	}
	goto ap
aq:
	U = aM
	goto ar
aw:
	if U != 0 {
		goto ax
	}
ay:
	aO = U + base.B2i32(17179869183 < uint64(Z))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O - aO
	aP = aO
	goto Z
at:
	aN = ai + 1
	if aN != U {
		ai = aN
		goto as
	}
	goto aw
ax:
	base.MemoryCopy(m, D, K, U)
	goto ay
aa:
	if uint64(v) < 21474836480 {
		k = j
		d = x
		L = v
		H = G
		goto e
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cN != 45 {
		k = j
		d = x
		L = v
		H = G
		goto e
	}
	goto ab
ac:
	ab = aQ
	goto ad
ae:
	base.MemoryCopy(m, D|3, j, ab)
	goto af
az:
	if H != 3 {
		goto aA
	}
aB:
	cW = base.B2i32(uint32(d) < 3)
	if uint32(d) < 3 {
		y = d
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aU = 48
	aV = 255
	aW = 9
	if base.B2i32(uint32(aW) < uint32((cX-aU)&aV))|base.B2i32(uint32(aW) < uint32((aS-aU)&aV)) != 0 {
		y = d
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((cY-48)&255) {
		y = d
		goto b
	}
	if uint32(d) < 3 {
		goto aC
	}
	aX = 3
aD:
	ac = aX
	aY = 3
	goto ak
ag:
	if uint64(L) < 12884901888 {
		y = d
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aS != 45 {
		goto az
	}
	goto ah
ai:
	aT = d
	goto aj
aA:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if cV != 45 {
		y = d
		goto b
	}
	goto aB
aC:
	aX = d
	goto aD
al:
	base.MemoryCopy(m, D|7, k, ac)
	goto am
t:
	a0 = S
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(z))) = cC
	goto k
aE:
	if af != 3 {
		goto aF
	}
aG:
	bj = 3
	if uint32(bj) <= uint32(P) {
		goto aH
	}
	aq = P
aI:
	ar = aq << 1
	as = aj
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(as+n))))
	if 26 <= uint32((de-97)&65535) {
		goto f
	}
	bk = as + 2
	if ar != bk {
		as = bk
		goto aJ
	}
	at = ar - 2
	bl = 14
	if at&bl == bl {
		goto aK
	}
	bm = 1
	au = n
	av = i
	bn = (int32(uint32(at)>>(uint(bm)%32)) + bm) & 7
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(df)
	bo = 1
	bp = av + bo
	bq = au + 2
	br = bn - bo
	if br != 0 {
		au = bq
		av = bp
		bn = br
		goto aL
	}
	bs = bq
	bt = bp
aM:
	if 14 <= uint32(at) {
		goto aN
	}
aO:
	bz = aq + base.B2i32(17179869183 < uint64(aa))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = P - bz
	bA = bz
	goto D
v:
	if uint64(aa) < 12884901888 {
		goto f
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if c2 != 45 {
		goto aE
	}
	a1 = 2
	if uint32(a1) <= uint32(P) {
		goto aP
	}
	a2 = P
aQ:
	ak = a2
	goto w
aP:
	a2 = a1
	goto aQ
y:
	bb = n
	bc = i
	goto A
B:
	p = bb
	q = bc
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(c5)
	bd = 2
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+bd))))
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(c6)
	be = 4
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+be))))
	*(*uint8)(unsafe.Add(a, uint32(q+bd))) = uint8(c7)
	bf = 6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+bf))))
	*(*uint8)(unsafe.Add(a, uint32(q+3))) = uint8(c8)
	bg = 8
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+bg))))
	*(*uint8)(unsafe.Add(a, uint32(q+be))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(p+10))))
	*(*uint8)(unsafe.Add(a, uint32(q+5))) = uint8(da)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	*(*uint8)(unsafe.Add(a, uint32(q+bf))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(p+14))))
	*(*uint8)(unsafe.Add(a, uint32(q+7))) = uint8(dc)
	bh = p + 16
	if bh != n+al {
		p = bh
		q = q + bg
		goto aR
	}
	goto C
aF:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if dd != 45 {
		goto f
	}
	goto aG
aH:
	aq = bj
	goto aI
aK:
	bs = n
	bt = i
	goto aM
aN:
	r = bs
	s = bt
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dg)
	bu = 2
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(r+bu))))
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(dh)
	bv = 4
	di = int32(*(*uint8)(unsafe.Add(a, uint32(r+bv))))
	*(*uint8)(unsafe.Add(a, uint32(s+bu))) = uint8(di)
	bw = 6
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(r+bw))))
	*(*uint8)(unsafe.Add(a, uint32(s+3))) = uint8(dj)
	bx = 8
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r+bx))))
	*(*uint8)(unsafe.Add(a, uint32(s+bv))) = uint8(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(r+10))))
	*(*uint8)(unsafe.Add(a, uint32(s+5))) = uint8(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(r+12))))
	*(*uint8)(unsafe.Add(a, uint32(s+bw))) = uint8(dm)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(r+14))))
	*(*uint8)(unsafe.Add(a, uint32(s+7))) = uint8(dn)
	by = r + 16
	if by != n+ar {
		r = by
		s = s + bx
		goto aS
	}
	goto aO
E:
	if uint64(w) < 21474836480 {
		f = g
		e = A
		N = w
		J = I
		goto d
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if do != 45 {
		f = g
		e = A
		N = w
		J = I
		goto d
	}
	goto F
G:
	aw = bC
	goto H
I:
	bL = g
	bM = bB
	goto K
L:
	t = bL
	u = bM
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(du)
	bN = 2
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(t+bN))))
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(dv)
	bO = 4
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(t+bO))))
	*(*uint8)(unsafe.Add(a, uint32(u+bN))) = uint8(dw)
	bP = 6
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(t+bP))))
	*(*uint8)(unsafe.Add(a, uint32(u+3))) = uint8(dx)
	bQ = 8
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(t+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(u+bO))) = uint8(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(t+10))))
	*(*uint8)(unsafe.Add(a, uint32(u+5))) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(t+12))))
	*(*uint8)(unsafe.Add(a, uint32(u+bP))) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(t+14))))
	*(*uint8)(unsafe.Add(a, uint32(u+7))) = uint8(dB)
	bR = t + 16
	if bR != g+bD {
		t = bR
		u = u + bQ
		goto aT
	}
	goto M
aU:
	if J != 3 {
		goto aV
	}
	if uint32(e) < 3 {
		o = e
		goto a
	}
aW:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	bW = 48
	bX = 65535
	bY = 9
	if base.B2i32(uint32(bY) < uint32((dH-bW)&bX))|base.B2i32(uint32(bY) < uint32((bT-bW)&bX)) != 0 {
		o = e
		goto a
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((dI-48)&65535) {
		o = e
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(dK)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(dL)
	bZ = e - 3
	if uint32(bZ) <= uint32(e) {
		goto aX
	}
	b0 = 0
aY:
	o = b0 - base.B2i32(e != 3)
	goto a
N:
	if uint64(N) < 12884901888 {
		o = e
		goto a
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bT != 45 {
		goto aU
	}
	goto O
P:
	bV = bU
	goto Q
aV:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if dG != 45 {
		o = e
		goto a
	}
	if 2 < uint32(e) {
		goto aW
	}
	o = e
	goto a
aX:
	b0 = bZ
	goto aY
g:
	m.G0 = c + 96
	m.StepsLeft = b
	return Y
n:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = 0
	goto g
o:
	cx = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, cx, 1)
	a = m.M
	b = m.StepsLeft
	Y = cx
	goto g
aZ:
	switch cb - 2 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	case 4:
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+59))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	dR = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+51)) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(c)+43)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(dQ)
	if b4&255 != 0 {
		goto a1
	}
	if V != 0 {
		goto a2
	}
	b8 = c + 42
a3:
	F = b8
a4:
	if b3 != 0 {
		goto a5
	}
	ca = F
a6:
	dU = ca - (c + 40)
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(dU)
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = W
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn2448(m, c+56, c+8)
	a = m.M
	b = m.StepsLeft
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if cb != 0 {
		goto aZ
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if dV != 0 {
		goto a7
	}
	cc = W
	cd = 0
a8:
	m.StepsLeft = b - 1
	Q = Fn10778(m, cc, cd, c+40, c+92)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ce {
		goto a9
	}
	m.StepsLeft = b - 1
	cf = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	cg = 8465092
	dX = *(*int32)(unsafe.Add(a, uint32(Q)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+92))
	m.StepsLeft = b - 1
	R = m.T0[dY].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	ad = 0
	dZ = m.G0
	h = dZ - 48
	m.G0 = h
	if 0|base.B2i32(R == ad) != 0 {
		B = ad
		goto h
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if d0 == 0 {
		B = ad
		goto h
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if d1 == 0 {
		B = ad
		goto h
	}
	m.StepsLeft = b - 1
	d2 = Fn1018(m, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ch = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cg
	cF = base.I64_extend_i32_u(R) | base.I64_extend_i32_u(ch)<<32
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cF
	el = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = el
	*(*int64)(unsafe.Add(a, uint32(h))) = cF
	m.StepsLeft = b - 1
	Fn8650(m, h+36, h+8, h)
	a = m.M
	b = m.StepsLeft
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if d3 == 1 {
		goto ba
	}
	m.StepsLeft = b - 1
	d5 = Fn8657(m, R, ch)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		cj = R
		goto p
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if d7&1 != 0 {
		goto bb
	}
	ci = 0
bc:
	B = ci
h:
	m.G0 = h + 48
	if B != 0 {
		goto bd
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	m.StepsLeft = b - 1
	m.T0[ee].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	cv = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, cv, 1)
	a = m.M
	b = m.StepsLeft
	Y = cv
	goto g
a1:
	aA = c + 40
	if V != 0 {
		goto be
	}
	b5 = 2
bf:
	dS = 45
	*(*uint8)(unsafe.Add(a, uint32(aA+b5))) = uint8(dS)
	if V != 0 {
		goto bg
	}
	b6 = 3
bh:
	*(*int32)(unsafe.Add(a, uint32(b6+aA))) = b4
	if V != 0 {
		goto bi
	}
	b7 = 7
bj:
	F = b7 + aA
	goto a4
be:
	b5 = 3
	goto bf
bg:
	b6 = 4
	goto bh
bi:
	b7 = 8
	goto bj
a2:
	b8 = c + 43
	goto a3
a5:
	*(*uint8)(unsafe.Add(a, uint32(F)+3)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(b3)
	dT = 45
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(dT)
	if b2 != 0 {
		goto bk
	}
	b9 = F + 3
bl:
	ca = b9
	goto a6
bk:
	b9 = F + 4
	goto bl
a7:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(dW)
	cE = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cc = base.I32_wrap_i64(int64(uint64(cE) >> 32))
	cd = base.I32_wrap_i64(cE)
	goto a8
a9:
	if ce != 7 {
		goto o
	}
	goto n
p:
	B = cj
	goto h
ba:
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cj = d4
	goto p
bb:
	ci = d6
	goto bc
bd:
	m.StepsLeft = b - 1
	X = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	if uint32(X) <= 2 {
		goto bm
	}
	if uint32(X) < 1073741823 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ea + cr
	cs = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, cs)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eb - cr
	cu = cs
bn:
	Y = cu
	goto g
j:
	cu = aC
	goto bn
c:
	m.StepsLeft = b - 1
	ec = Fn5977(m, l0, B, X, 0)
	a = m.M
	b = m.StepsLeft
	aC = ec
	goto j
bo:
	ct = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[104])))
	if ct != 0 {
		aC = ct
		goto j
	}
	goto c
bm:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X == 0 {
		goto bo
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[105])))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if X == 1 {
		goto bp
	}
	if base.I32_extend8_s(aB) < 0 {
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[106]))))
	if cm == 255 {
		goto c
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	if cn < 0 {
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[106]))))
	if co == 255 {
		goto c
	}
	cp = cl + cm<<8 + co<<2
bq:
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq == 0 {
		goto c
	}
	aC = cq
	goto j
bp:
	cp = cl + aB<<2 + 16384
	goto bq
a0:
	if l0 != 0 {
		goto br
	}
bs:
	Y = W
	goto g
br:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ef + cw
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eg - cw
	goto bs
}
func Fn7639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, G, b, H, n, I, o, J, K, p, L, N, O, h, P, q int32
	var Q, R, S, e, r, s, T, i, t, U, j, u, v, w, x, y int32
	var V, W, X, Y, z, k, A, f, B, C, Z, l, D, d int32
	var E, F int64
	g = 0
	G = m.G0
	b = G - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	m.StepsLeft = c - 1
	H = Fn7641(m, l0, l1, 8492283, b+108)
	a = m.M
	c = m.StepsLeft
	if H == g {
		d = g
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if n != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Fn7642(m, b+104, K)
	a = m.M
	c = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if p != 0 {
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	m.StepsLeft = c - 1
	P = Fn7641(m, l0, l1, 8521460, b+100)
	a = m.M
	c = m.StepsLeft
	if P == h {
		d = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if q != 0 {
		goto f
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	r = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	s = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Fn7643(m, b+15, T)
	a = m.M
	c = m.StepsLeft
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	t = base.B2i32(i == e)
	if t|t == e {
		goto g
	}
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(i)
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Fn7644(m, b+15, U)
	a = m.M
	c = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	u = 0
	v = base.B2i32(j == u)
	if v|v == u {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(j)
	m.StepsLeft = c - 1
	w = Fn2203(m, 0, b+24)
	a = m.M
	c = m.StepsLeft
	x = w & 1
	if x != 0 {
		goto k
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if y != 0 {
		goto l
	}
	Y = 3
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l2)+1)) = 3223600
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if z != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A != 0 {
		goto o
	}
	l = k
p:
	if l != s {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r != D {
		goto s
	}
t:
	d = base.B2i32(x == 0)
a:
	m.G0 = b + 112
	m.StepsLeft = c
	return d
d:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+109)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+1)) = uint16(I)
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	*(*uint8)(unsafe.Add(a, uint32(l2+3))) = uint8(J)
	d = o
	goto a
e:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+105)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+1)) = uint16(L)
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(p)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+107))))
	*(*uint8)(unsafe.Add(a, uint32(l2+3))) = uint8(O)
	d = 1
	goto a
f:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+101)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+1)) = uint16(Q)
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(q)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	*(*uint8)(unsafe.Add(a, uint32(l2+3))) = uint8(S)
	d = 1
	goto a
g:
	base.MemoryCopy(m, b+24|1, b+16, i)
	goto h
i:
	base.MemoryCopy(m, b+34, b+16, j)
	goto j
k:
	switch w&254 - 2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	case 4:
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto c
u:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto b
w:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto b
v:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto b
l:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+39)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+1)) = uint16(V)
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(y)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+41))))
	*(*uint8)(unsafe.Add(a, uint32(l2+3))) = uint8(X)
	goto c
m:
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
	goto n
o:
	f = k
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if B != 0 {
		goto y
	}
z:
	C = f + 4
	if uint32(C) < uint32(k+A<<2) {
		f = C
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = Z
	goto p
y:
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto z
q:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto r
s:
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	goto t
}
func Fn7641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, b, T, U, k, e, y, V, W, X, d, l, z, n, A, o int32
	var B, p, C, q, D, E, F, r, G, H, I, s, Y, J, g, Z int32
	var K, aa, h, t, u, L, N, O, v, P, i, Q, R, j, f, ab int32
	var w, x int32
	S = m.G0
	b = S - 48
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Fn7645(m, b+28, T, l2)
	a = m.M
	c = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if U == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return x
a:
	x = 1
	goto c
h:
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l3+3))) = uint8(k)
	goto a
d:
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(w)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l3+3))) = uint8(w)
	goto a
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if 25 < uint32((y&223-65)&255) {
		goto f
	}
	if e == 1 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if 26 <= uint32((V&223-65)&255) {
		goto f
	}
	d = 2
j:
	if base.B2i32(e != d)&base.B2i32(uint32(e-d) < 5) == 0 {
		goto k
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(z)
	if d != 0 {
		goto l
	}
m:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if uint32((n-97)&255) < 26 {
		goto n
	}
	A = n
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(A)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if uint32((o-97)&255) < 26 {
		goto p
	}
	B = o
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(B)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32((p-97)&255) < 26 {
		goto r
	}
	C = p
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(C)
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	m.StepsLeft = c - 1
	F = Fn10035(m, b+12, b+44)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q < r {
		goto t
	}
	I = 16
	s = E | D<<(uint(I)%32)
	*(*uint16)(unsafe.Add(a, uint32(b)+17)) = uint16(s)
	Y = int32(uint32(s) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(Y)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(J)
	g = 0
	Z = *(*int32)(unsafe.Add(a, uint32(F)+76))
	if Z != J {
		j = g
		f = g
		goto e
	}
	K = F + 4
	m.StepsLeft = c - 1
	aa = Fn1018(m, K)
	a = m.M
	c = m.StepsLeft
	if aa != d {
		j = g
		f = g
		goto e
	}
	h = 0
	if d == h {
		i = h
		goto g
	}
	t = K
	u = b + 17
	L = d
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto v
	}
	i = N - O
g:
	if i != 0 {
		goto w
	}
	Q = d
x:
	if i != 0 {
		goto y
	}
	R = s
z:
	j = Q
	f = R
e:
	*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(j)
	ab = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l3+3))) = uint8(ab)
	goto a
f:
	if 9 < uint32((y-48)&255) {
		goto d
	}
	if e == 1 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if 9 < uint32((W-48)&255) {
		goto d
	}
	if uint32(e) <= 2 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	if 10 <= uint32((X-48)&255) {
		goto d
	}
	d = 3
	goto j
k:
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l3+3))) = uint8(l)
	goto a
l:
	base.MemoryCopy(m, b+24, b+32, d)
	goto m
n:
	A = n - 32
	goto o
p:
	B = o - 32
	goto q
r:
	C = p - 32
	goto s
t:
	if r == 1 {
		goto A
	}
	if r == 7 {
		goto B
	}
	H = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, H, 1)
	a = m.M
	c = m.StepsLeft
	x = H
	goto c
A:
	G = 0
	j = G
	f = G
	goto e
B:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto c
v:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto u
	}
	i = h
	goto g
w:
	Q = h
	goto x
y:
	R = 0
	goto z
}
func Fn7696(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, w, x, h, y, z, A, B, C, D, E, F, G, H, i int32
	var I, J, K, L, j, k, e, l, c, N, n, o, O, P, p, Q int32
	var q, f, r, s, t, R, S, T, u, U, d, V, W int32
	var X int64
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
	if 0 < g {
		goto c
	}
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if 0 <= h {
		goto e
	}
f:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if C == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = B
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+72)) = uint8(base.B2i32(H == 1))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	switch i {
	case 0, 1:
		goto a
	case 2:
		goto i
	case 3:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8601105
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if w == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = v
	goto d
k:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(x)
	goto l
e:
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if z == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = y
	goto f
m:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+32)) = uint8(A)
	goto n
g:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(D)
	goto h
o:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8595523
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8595438
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	switch u {
	case 0:
		d = u
		goto b
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8593106
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if 45 <= uint32(j) {
		goto p
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if uint32((k-45)&255) <= 209 {
		goto o
	}
	e = l1 + 111
	l = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[107])))
	m.StepsLeft = b - 1
	c = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto t
	}
	n = k
u:
	if n != 255 {
		goto v
	}
	t = c
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = base.I64_extend_i32_u(e) | base.I64_extend_i32_u(t)<<32
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if S != 0 {
		goto a
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+68)) = uint8(T)
	goto a
i:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+110)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(l1)+108)) = uint16(I)
	X = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = base.I64_extend_i32_u(l1+108) | 12884901888
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if K != 0 {
		goto a
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(L)
	goto a
t:
	if c != 0 {
		goto x
	}
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	n = N
	goto u
x:
	base.MemoryCopy(m, e, l, c)
	goto y
v:
	o = c + e
	O = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	p = c + 5
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	q = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[107])))
	m.StepsLeft = b - 1
	f = Fn1018(m, q)
	a = m.M
	b = m.StepsLeft
	r = 0
	s = base.B2i32(f == r)
	if s|s == r {
		goto z
	}
A:
	t = f + p
	goto w
z:
	base.MemoryCopy(m, e+p, q, f)
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l1)+100)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = W
	m.StepsLeft = b
	return
q:
	d = 1
	goto b
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	switch U {
	case 0:
		d = 3
		goto b
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8583685
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d = 2
	goto b
B:
	d = 4
	goto b
}
func Fn8320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, i, c, r, b, I, j, s, t, k, u, v, w, l, n, g int32
	var x, o, p, y, d, z, A, e, B, C, D, E, F, f, h, G int32
	var q int32
	H = m.G0
	i = H - 16
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = c + 4
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(r) {
		goto c
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = I + c<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 9 < uint32((s-48)&65535) {
		goto c
	}
	t = b - c
	if uint32(t) <= uint32(b) {
		goto f
	}
	k = 0
g:
	if k == 1 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	if 9 < uint32((u-48)&65535) {
		goto c
	}
	if k == 2 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if 9 < uint32((v-48)&65535) {
		goto c
	}
	if k == 3 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	if 9 < uint32((w-48)&65535) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	l = 15
	n = 10
	*(*int32)(unsafe.Add(a, uint32(l0))) = ((s&l*n+u&l)*n+v&l)*n + w&l
	return
a:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = c + 1
	if uint32(b) < uint32(g) {
		goto d
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x+c<<1))))
	switch o - 43 {
	case 0:
		p = i + 14
		goto e
	default:
	case 2:
		goto h
	}
	p = i + 16
e:
	if p-(i+14) == 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	y = c + 7
	if uint32(b) < uint32(y) {
		goto b
	}
	if uint32(b) <= uint32(g) {
		goto a
	}
	d = x + g<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((z-48)&65535) {
		goto b
	}
	A = b - g
	if uint32(A) <= uint32(b) {
		goto i
	}
	e = 0
j:
	if e == 1 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if 9 < uint32((B-48)&65535) {
		goto b
	}
	if e == 2 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if 9 < uint32((C-48)&65535) {
		goto b
	}
	if e == 3 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	if 9 < uint32((D-48)&65535) {
		goto b
	}
	if e == 4 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	if 9 < uint32((E-48)&65535) {
		goto b
	}
	if e == 5 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	if 9 < uint32((F-48)&65535) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	f = 15
	h = 10
	G = ((((z&f*h+B&f)*h+C&f)*h+D&f)*h+E&f)*h + F&f
	if o != 43 {
		goto k
	}
	q = G
l:
	if q|base.B2i32(o == 43) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	return
f:
	k = t
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3289944948736
	return
h:
	p = i + 15
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3285649981440
	return
i:
	e = A
	goto j
k:
	q = 0 - G
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3281355014144
	return
}
func Fn8432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ao, c, ap, aq, ar, as, P, Q, e, R, f, S, s, at, au int32
	var k, av, t, aw, ax, g, d, T, u, U, ay, V, az, aA, W, v int32
	var X, w, x, y, l, Y, z, A, B, Z, C, D, E, n, aa, F int32
	var G, ab, aB, aC, aD, ac, o, H, ad, ae, I, h, p, af, ag, i int32
	var ah, J, aE, aF, q, aG, K, aH, aI, j, r, ai, L, aj, aJ, ak int32
	var aK, aL, al, aM, am, aN, aO, N, an int32
	O = 0
	ao = m.G0
	c = ao - 48
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O < ap {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32, int32))(m, c+24, l2, l4)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < as {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if P <= 0 {
		goto a
	}
	Q = P
	e = O
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(av+e<<2)))
	if 0 <= t {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = k
	d = ax + t&2147483647
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if T != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(az+e<<2)))
	W = aA
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if base.B2i32(v == 0)|base.B2i32(v != X) != 0 {
		z = v
		A = X
		goto d
	}
	w = d + 1
	x = 8446391
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if l == 0 {
		z = l
		A = y
		goto d
	}
	Y = 1
	if l == y {
		w = w + Y
		x = x + Y
		goto k
	}
	z = l
	A = y
d:
	if z-A != 0 {
		goto l
	}
	ab = 0
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32, int32))(m, c, l2, l4)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aD {
		goto a
	}
	ac = 2
	o = ab << (uint(ac) % 32)
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111]))) = H
	ad = H << (uint(ac) % 32)
	if ad == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112]))) = ae
	if ae == 0 {
		goto o
	}
p:
	if 0 < H {
		goto q
	}
r:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	N = aO
s:
	an = e + 1
	if an < N {
		Q = N
		e = an
		goto f
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(R+e<<1))))
	if !(s < S) {
		au = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		d = au + s - S
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	d = at + s
	goto b
h:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = k
	d = aw + t
	goto b
i:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(T+e<<1))))
	U = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if U <= u {
		goto t
	}
	V = u
u:
	W = V | 1610612736
	goto j
t:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+28))
	V = ay + (u - U)
	goto u
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if base.B2i32(B == 0)|base.B2i32(B != Z) != 0 {
		F = B
		G = Z
		goto e
	}
	C = d + 1
	D = 8446358
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if n == 0 {
		F = n
		G = E
		goto e
	}
	aa = 1
	if n == E {
		C = C + aa
		D = D + aa
		goto v
	}
	F = n
	G = E
e:
	if F-G != 0 {
		N = Q
		goto s
	}
	ab = 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112]))) = 25542640
	goto p
q:
	I = 0
	h = I
	p = I
	af = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag != 0 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aG+h)))
	if 0 <= K {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = q
	r = aI + K&2147483647
c:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+h)))
	al = aL
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = al
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(aM+h))) = r
	am = af + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am < aN {
		h = h + 4
		p = p + 2
		af = am
		goto w
	}
	goto r
x:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+20))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(ag+p))))
	if !(J < ah) {
		aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		r = aF + J - ah
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	r = aE + J
	goto c
y:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = q
	r = aH + K
	goto c
z:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(ai+p))))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aj <= L {
		goto B
	}
	ak = L
C:
	al = ak | 1610612736
	goto A
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ak = aJ + (L - aj)
	goto C
}
func Fn8607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, c, aa, g, G, i, H, ab, I, r, ac, s, d, t, j, k int32
	var u, J, l, e, n, ad, K, h, L, f, v, w, N, x, y, z int32
	var O, A, P, o, B, p, q, C, ae, D, Q, R, af, S, ag, T int32
	var U, V, E, W, F, X, ah, Y int32
	_ = ad
	Z = m.G0
	c = Z - 464
	m.G0 = c
	if l6 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < aa {
		goto a
	}
	g = 0
	if base.B2i32(l0 == g)&base.B2i32(g < l1)|(base.B2i32(l3 == g)|base.B2i32(l2 <= g)|base.B2i32(l1 < g)) != 0 {
		goto d
	}
	if uint32(l1) < 2 {
		goto a
	}
	G = l2 + 31
	i = int32(uint32(G) >> 5)
	H = 0
	if base.B2i32(l5 == H)&base.B2i32(9 <= uint32(l1)) == H {
		goto e
	}
	ag = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(ag)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 14
	T = c + 16
	*(*int32)(unsafe.Add(b, uint32(c))) = T
	if 225 <= uint32(l2) {
		goto f
	}
	F = T
g:
	X = 0
	m.StepsLeft = a - 1
	Fn8608(m, l0, X, l1, l2, l3, l4, F, F+i<<5)
	b = m.M
	a = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ah == X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)))
	if Y == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, Y)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 464
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 1
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 7
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 7
	goto a
e:
	ab = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 7
	I = c + 16
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	if 225 <= uint32(l2) {
		goto j
	}
	s = I
k:
	d = 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = l0 + l2*d
	j = 0
	if 9 <= uint32(d) {
		goto m
	}
	v = d
	w = j
	N = j
n:
	x = w
	y = N
	z = l0 + l2*w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, t, z)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		goto p
	}
	if O < 0 {
		o = x
		B = y
		goto b
	}
	A = y
q:
	P = x + 1
	if v != P {
		x = P
		y = A
		z = l2 + z
		goto o
	}
	o = v
	B = A
b:
	if B&255 != 0 {
		goto r
	}
	p = o ^ -1
s:
	if p < 0 {
		goto t
	}
	q = p + 1
u:
	if d <= q {
		goto c
	}
	C = 0
	ae = base.B2i32(l2 == C)
	if ae == C {
		goto v
	}
w:
	D = l0 + l2*q
	Q = (d - q) * l2
	if Q != 0 {
		goto x
	}
y:
	if l2 == C {
		goto c
	}
	base.MemoryCopy(m, D, s, l2)
c:
	R = d + 1
	if R != l1 {
		d = R
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if af == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	if S == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, S)
	b = m.M
	a = m.StepsLeft
	goto a
j:
	m.StepsLeft = a - 1
	r = Fn1061(m, G&-32)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto i
	}
	ac = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(ac)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	s = r
	goto k
m:
	k = d
	u = j
	J = j
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.I32_div_s(k+u, int32(2))
	m.StepsLeft = a - 1
	e = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, t, l0+l*l2)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto A
	}
	n = 1
B:
	ad = base.B2i32(e < 0)
	if e < 0 {
		goto C
	}
	K = k
D:
	if e != 0 {
		goto E
	}
	h = k
F:
	if e < 0 {
		goto G
	}
	L = l
H:
	if e != 0 {
		goto I
	}
	f = l + 1
J:
	if 8 < h-f {
		k = h
		u = f
		J = n
		goto z
	}
	if h <= f {
		o = f
		B = n
		goto b
	}
	v = h
	w = f
	N = n
	goto n
A:
	n = J
	goto B
C:
	K = l
	goto D
E:
	h = K
	goto F
G:
	L = u
	goto H
I:
	f = L
	goto J
p:
	A = 1
	goto q
r:
	p = o - 1
	goto s
t:
	q = p ^ -1
	goto u
v:
	base.MemoryCopy(m, s, t, l2)
	goto w
x:
	base.MemoryCopy(m, l2+D, D, Q)
	goto y
f:
	U = i << 6
	if U == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	V = Fn1061(m, U)
	b = m.M
	a = m.StepsLeft
	if V == 0 {
		goto h
	}
	E = V
L:
	W = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(W)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i << (uint(W) % 32)
	*(*int32)(unsafe.Add(b, uint32(c))) = E
	F = E
	goto g
K:
	E = 25542640
	goto L
}
func Fn8647(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, i, w, x, ab, g, y, ac, j, z, ad, A, B, d int32
	var C, D, k, E, F, ae, l, G, af, n, H, ag, I, J, e, K int32
	var L, o, N, O, ah, p, P, ai, q, Q, aj, R, S, f, T, U int32
	var r, V, W, ak, h, s, X, al, t, Y, am, Z, aa int32
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	if u != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, u)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[114])) = 0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, _consts[115]))
	if c == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 0 < v {
			i = 0
			w = v
			x = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
				g = *(*int32)(unsafe.Add(a, uint32(ab+i)))
				if g != 0 {
					y = *(*int32)(unsafe.Add(a, uint32(g)+16))
					if y != 0 {
						m.StepsLeft = b - 1
						Fn8591(m, y)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if g != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, g)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					ac = *(*int32)(unsafe.Add(a, uint32(c)))
					j = ac
				} else {
					j = w
				}
				z = x + 1
				if z < j {
					i = i + 4
					w = j
					x = z
					continue
				}
				break
				break
			}
		} else {
		}
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		if ad == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = B
	d = *(*int32)(unsafe.Add(a, _consts[116]))
	if d == B {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		if 0 < C {
			D = 0
			k = D
			E = C
			F = D
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
				l = *(*int32)(unsafe.Add(a, uint32(ae+k)))
				G = 0
				if base.B2i32(l == G)|base.B2i32(l == 25542640) == G {
					m.StepsLeft = b - 1
					Fn1062(m, l)
					a = m.M
					b = m.StepsLeft
					af = *(*int32)(unsafe.Add(a, uint32(d)))
					n = af
				} else {
					n = E
				}
				H = F + 1
				if H < n {
					k = k + 4
					E = n
					F = H
					continue
				}
				break
				break
			}
		} else {
		}
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
		if ag == 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if I == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, I)
				a = m.M
				b = m.StepsLeft
			}
		}
		if d == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = J
	e = *(*int32)(unsafe.Add(a, _consts[117]))
	if e == J {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(e)))
		if 0 < K {
			L = 0
			o = L
			N = K
			O = L
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
				p = *(*int32)(unsafe.Add(a, uint32(ah+o)))
				P = 0
				if base.B2i32(p == P)|base.B2i32(p == 25542640) == P {
					m.StepsLeft = b - 1
					Fn1062(m, p)
					a = m.M
					b = m.StepsLeft
					ai = *(*int32)(unsafe.Add(a, uint32(e)))
					q = ai
				} else {
					q = N
				}
				Q = O + 1
				if Q < q {
					o = o + 4
					N = q
					O = Q
					continue
				}
				break
				break
			}
		} else {
		}
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
		if aj == 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if R == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, R)
				a = m.M
				b = m.StepsLeft
			}
		}
		if e == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = S
	f = *(*int32)(unsafe.Add(a, _consts[118]))
	if f == S {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(f)))
		if 0 < T {
			U = 0
			r = U
			V = T
			W = U
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
				h = *(*int32)(unsafe.Add(a, uint32(ak+r)))
				if h != 0 {
					s = *(*int32)(unsafe.Add(a, uint32(h)))
					X = 0
					if base.B2i32(s == X)|base.B2i32(s == 25542640) == X {
						m.StepsLeft = b - 1
						Fn1062(m, s)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if h != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, h)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					al = *(*int32)(unsafe.Add(a, uint32(f)))
					t = al
				} else {
					t = V
				}
				Y = W + 1
				if Y < t {
					r = r + 4
					V = t
					W = Y
					continue
				}
				break
				break
			}
		} else {
		}
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
		if am == 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
			if Z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Z)
				a = m.M
				b = m.StepsLeft
			}
		}
		if f == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(aa)
	*(*int32)(unsafe.Add(a, _consts[118])) = aa
	m.StepsLeft = b
	return 1
}
func Fn8734(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var j, k, l, n, o, p, q, r, s, b, t, h, d, x float64
	var y, u, z, A, B, i, e, c, a, f, v, C, w int32
	j = float64(-1.23456789e+08)
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		i = 4756
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(g, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[121]))))
	B = int32(*(*uint16)(unsafe.Add(g, uint32(int32(uint32(l0)>>4)&126+A<<1)+uint32(_consts[120]))))
	i = l0&31 + B<<2
c:
	e = int32(*(*uint16)(unsafe.Add(g, uint32(i<<1)+uint32(_consts[120]))))
	if uint32(e) < 64 {
		h = j
		goto d
	}
	c = int32(uint32(e) >> 6)
	if uint32(e) <= 703 {
		d = base.F64_convert_i32_u(c - 1)
		goto a
	}
	if uint32(e) <= 1343 {
		d = base.F64_convert_i32_u(c - 11)
		goto a
	}
	if uint32(e) <= 11263 {
		d = base.F64_convert_i32_u(c - 21)
		goto a
	}
	if uint32(e) <= 30719 {
		d = base.F64_div(base.F64_convert_i32_s(int32(uint32(c)>>4)-12), base.F64_convert_i32_u(c&15+1))
		goto a
	}
	if uint32(e) <= 49151 {
		goto g
	}
	if uint32(e) <= 51455 {
		goto h
	}
	w = 1
	t = base.F64_convert_i32_u(c<<(uint(w)%32)&6 | w)
	if uint32(e) <= 52991 {
		d = base.F64_div(t, base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(c-804)>>2))%32)))
		goto a
	}
	if 54015 < uint32(e) {
		h = j
		goto d
	}
	h = base.F64_div(t, base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(c-828)>>2))%32)))
d:
	d = h
a:
	x = *(*float64)(unsafe.Add(g, uint32(l1)))
	return base.F64_eq(d, x)
e:
	y = int32(*(*uint16)(unsafe.Add(g, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[120]))))
	i = l0&31 + y<<2
	goto c
f:
	if uint32(l0) < 56320 {
		goto i
	}
	u = 0
j:
	z = int32(*(*uint16)(unsafe.Add(g, uint32(int32(uint32(l0)>>4)&268435454+u)+uint32(_consts[120]))))
	i = l0&31 + z<<2
	goto c
i:
	u = 640
	goto j
g:
	k = base.F64_convert_i32_u(int32(uint32(c)>>5) - 14)
	a = c & 31
	if uint32(a) < 2 {
		goto k
	}
	l = base.F64_mul(k, float64(10000))
	if uint32(a) < 6 {
		b = l
		f = a - 2
		goto b
	}
	n = base.F64_mul(l, float64(10000))
	if uint32(a) < 10 {
		b = n
		f = a - 6
		goto b
	}
	o = base.F64_mul(n, float64(10000))
	if uint32(a) < 14 {
		b = o
		f = a - 10
		goto b
	}
	p = base.F64_mul(o, float64(10000))
	if uint32(a) < 18 {
		b = p
		f = a - 14
		goto b
	}
	q = base.F64_mul(p, float64(10000))
	if uint32(a) < 22 {
		b = q
		f = a - 18
		goto b
	}
	r = base.F64_mul(q, float64(10000))
	if uint32(a) < 26 {
		b = r
		f = a - 22
		goto b
	}
	s = base.F64_mul(r, float64(10000))
	if uint32(a) < 30 {
		b = s
		f = a - 26
		goto b
	}
	b = base.F64_mul(s, float64(10000))
	f = a - 30
b:
	switch f - 1 {
	case 0:
	case 1:
		goto l
	case 2:
		goto m
	default:
		h = b
		goto d
	}
	d = base.F64_mul(b, float64(10))
	goto a
l:
	d = base.F64_mul(b, float64(100))
	goto a
m:
	d = base.F64_mul(b, float64(1000))
	goto a
k:
	b = k
	f = a + 2
	goto b
h:
	v = 2
	C = *(*int32)(unsafe.Add(g, uint32(c&3<<(uint(v)%32))+uint32(_consts[122])))
	d = base.F64_convert_i32_u(C * (int32(uint32(c)>>(uint(v)%32)) - 191))
	goto a
}
func Fn8745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, I, i, y, J, z, aj, ak, al, A, am, j, k, K, an int32
	var l, L, N, B, ao, n, o, O, p, P, Q, g, f, R, ap, S int32
	var T, aq, U, C, ar, V, W, X, D, q, Y, as, Z, d, c, aa int32
	var ab, r, E, ac, F, at, au, av, G, aw, s, t, ad, ax, u, ae int32
	var af, H, ay, v, w, ag, x, ah, ai int32
	_, _ = ao, ay
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	e = h & 255
	if 0 <= h {
		goto d
	}
	g = 1
	f = 65533
	if l2 == g {
		d = g
		c = f
		goto a
	}
	if 4294967264 <= uint32(h) {
		goto e
	}
	if uint32(h) < 4294967234 {
		d = g
		c = f
		goto a
	}
	q = g
	Y = e & 31
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	Z = (as ^ -128) & 255
	if 63 < uint32(Z) {
		d = q
		c = f
		goto a
	}
	d = q + 1
	c = Y<<6 | Z
a:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab == aa {
		goto g
	}
	F = ab
h:
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, F, c)
	a = m.M
	b = m.StepsLeft
	ah = av
i:
	if ah != 0 {
		goto j
	}
	ai = aa - d
k:
	m.StepsLeft = b
	return ai
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 0 {
		goto l
	}
	z = I
m:
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, z, e)
	a = m.M
	b = m.StepsLeft
	P = al
n:
	if P != 0 {
		goto o
	}
	Q = -1
p:
	m.StepsLeft = b
	return Q
q:
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if e < am {
		p = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = j - 1
	K = 2
	if base.B2i32(j == K)|base.B2i32(j < K) != 0 {
		p = k
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(A+j<<2-8)))
	if an <= e {
		p = k
		goto b
	}
	l = int32(uint32(k) >> 1)
	L = k
	N = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+l<<2)))
	ao = base.B2i32(e < B)
	if e < B {
		goto s
	}
	n = l
t:
	if e < B {
		goto u
	}
	o = L
v:
	O = int32(uint32(n+o) >> 1)
	if n != O {
		l = O
		L = o
		N = n
		goto r
	}
	p = o
b:
	P = p & 1
	goto n
l:
	i = l0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if y == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if J == 0 {
		i = y + 4
		goto w
	}
	z = J
	goto m
s:
	n = N
	goto t
u:
	o = l
	goto v
o:
	Q = 1
	goto p
e:
	if uint32(h) <= 4294967279 {
		goto x
	}
	if 4294967284 < uint32(h) {
		d = g
		c = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(T)>>4))+uint32(_consts[123]))))
	U = e - 240
	if int32(uint32(aq)>>(uint(U)%32))&1 == 0 {
		d = g
		c = f
		goto a
	}
	C = 2
	if l2 == C {
		d = C
		c = f
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	V = ar ^ -128
	if 63 < uint32(V&255) {
		d = C
		c = f
		goto a
	}
	W = V
	X = T&63 | U<<6
	D = 3
y:
	if D == l2 {
		goto z
	}
	q = D
	Y = W&255 | X<<6
	goto f
x:
	R = e & 15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[124]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if int32(uint32(ap)>>(uint(int32(uint32(S)>>5))%32))&1 == 0 {
		d = g
		c = f
		goto a
	}
	W = S & 63
	X = R
	D = 2
	goto y
z:
	d = l2
	c = f
	goto a
A:
	if 1114112 <= c {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if c < aw {
		x = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = s - 1
	ad = 2
	if base.B2i32(s == ad)|base.B2i32(s < ad) != 0 {
		x = t
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(G+s<<2-8)))
	if ax <= c {
		x = t
		goto c
	}
	u = int32(uint32(t) >> 1)
	ae = 0
	af = t
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+u<<2)))
	ay = base.B2i32(c < H)
	if c < H {
		goto D
	}
	v = u
E:
	if c < H {
		goto F
	}
	w = af
G:
	ag = int32(uint32(v+w) >> 1)
	if v != ag {
		u = ag
		ae = v
		af = w
		goto C
	}
	x = w
c:
	ah = x & 1
	goto i
g:
	r = l0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if E == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if ac == 0 {
		r = E + 4
		goto H
	}
	F = ac
	goto h
B:
	m.StepsLeft = b
	return 0 - d
D:
	v = ae
	goto E
F:
	w = u
	goto G
j:
	ai = d
	goto k
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, c, f, ad, ae, h, af, ag, ah, q, r, ai, s, aH, i, j int32
	var t, aj, ak, u, v, w, k, al, x, y, am, z, A, B, aI, aJ int32
	var an, C, ao, ap, D, E, aq, ar, F, aK, aL, l, G, H, as, at int32
	var I, J, K, n, au, L, N, av, O, P, Q, aw, aM, ax, ay, az int32
	var R, aA, S, T, g, U, aN, o, V, aB, aC, W, X, Y, p, aD int32
	var Z, aa, aE, ab, ac, aF, aO, d, aG int32
	e = -1
	if l3 == 0 {
		d = e
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c == 0 {
		d = e
		goto b
	}
	f = l1 & 268435455
	switch int32(uint32(l1)>>28) - 2 {
	case 0:
		goto f
	default:
		d = e
	case 2:
		goto g
	case 3:
		goto h
	}
b:
	m.StepsLeft = b
	return d
a:
	aG = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	m.StepsLeft = b
	return aG
g:
	if f == 0 {
		d = e
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = ay + f<<2
	R = *(*int32)(unsafe.Add(a, uint32(az)))
	if R <= 0 {
		goto a
	}
	aA = az + 4
	S = R
	T = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(uint32(S+T) >> 1)
	U = *(*int32)(unsafe.Add(a, uint32(aA+g<<2)))
	if 0 <= U {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = aN + U&2147483647
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(V == 0)|base.B2i32(V != aB) != 0 {
		Z = V
		aa = aB
		goto c
	}
	aC = 1
	W = c + aC
	X = o + aC
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if p == 0 {
		Z = p
		aa = Y
		goto c
	}
	aD = 1
	if p == Y {
		W = W + aD
		X = X + aD
		goto l
	}
	Z = p
	aa = Y
c:
	aE = Z - aa
	if aE < 0 {
		goto m
	}
	if aE == 0 {
		goto n
	}
	ab = S
	ac = g + 1
o:
	if ac < ab {
		S = ab
		T = ac
		goto i
	}
	goto a
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = aJ + f<<1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if C == 0 {
		goto a
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = C
	E = ao
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = D + E
	ar = an + 2 + aq&-2
	F = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if F < ap {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = aL + F + (ao - ap)
r:
	G = int32(uint32(aq) >> 1)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(H == 0)|base.B2i32(H != as) != 0 {
		L = H
		N = as
		goto d
	}
	at = 1
	I = c + at
	J = l + at
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if n == 0 {
		L = n
		N = K
		goto d
	}
	au = 1
	if n == K {
		I = I + au
		J = J + au
		goto s
	}
	L = n
	N = K
d:
	av = L - N
	if av < 0 {
		goto t
	}
	if av == 0 {
		goto u
	}
	O = D
	P = G + 1
v:
	if O <= P {
		goto a
	}
	D = O
	E = P
	goto p
f:
	if f == 0 {
		d = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = ad + f<<2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if h == 0 {
		goto a
	}
	af = ae + 2
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = h
	r = ag
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = q + r
	s = int32(*(*uint16)(unsafe.Add(a, uint32(af+ai&-2))))
	if s < ah {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = aH + s + (ag - ah)
y:
	j = int32(uint32(ai) >> 1)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(t == 0)|base.B2i32(t != aj) != 0 {
		x = t
		y = aj
		goto e
	}
	ak = 1
	u = c + ak
	v = i + ak
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if k == 0 {
		x = k
		y = w
		goto e
	}
	al = 1
	if k == w {
		u = u + al
		v = v + al
		goto z
	}
	x = k
	y = w
e:
	am = x - y
	if am < 0 {
		goto A
	}
	if am == 0 {
		goto B
	}
	z = q
	A = j + 1
C:
	if A < z {
		q = z
		r = A
		goto w
	}
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	B = 1
	aI = *(*int32)(unsafe.Add(a, uint32(af+h<<(uint(B)%32)+(h^-1)&B<<(uint(B)%32)+j<<2)))
	m.StepsLeft = b
	return aI
x:
	i = s + ad
	goto y
A:
	z = j
	A = r
	goto C
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(ar+C<<1))))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aw <= Q {
		goto D
	}
	ax = Q
E:
	m.StepsLeft = b
	return ax | 1610612736
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = aK + F
	goto r
t:
	O = G
	P = E
	goto v
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ax = aM + (Q - aw)
	goto E
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	aF = 2
	aO = *(*int32)(unsafe.Add(a, uint32(aA+R<<(uint(aF)%32)+g<<(uint(aF)%32))))
	d = aO
	goto b
j:
	o = U + ay
	goto k
m:
	ab = g
	ac = T
	goto o
}
func Fn8946(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, D, E, k, c, l, g, F, n, G, H, o, I, p int32
	var q, r, J, s, K, L, t, N, u, O, v, e, w, x, P, f int32
	var Q, R, S, T, h, i, U, V, W, y, j, z, X int32
	var A int64
	_, _, _ = H, P, T
	B = m.G0
	d = B - 80
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < C {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if D == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	if z <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
a:
	X = *(*int32)(unsafe.Add(a, _consts[129]))
	m.G0 = d + 80
	m.StepsLeft = b
	return X
d:
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(E)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		j = k
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = 4953
	*(*int32)(unsafe.Add(a, _consts[128])) = 1363
	m.StepsLeft = b - 1
	c = Fn1061(m, 192)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(F)
	n = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 25862680
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25861336
	G = 264
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 9
	m.StepsLeft = b - 1
	H = Fn8750(m, c+8, d+12, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 25863228
	o = *(*int32)(unsafe.Add(a, _consts[130]))
	if o == g {
		goto f
	}
	p = o
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25543456
	r = 4
	m.StepsLeft = b - 1
	Fn8478(m, c+96, p+r)
	a = m.M
	b = m.StepsLeft
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(J)
	s = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if K&r == q {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = L - 4
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = O - 4
	if v == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25861336
	*(*int32)(unsafe.Add(a, uint32(c))) = 25861200
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	e = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	P = Fn9051(m, c, e, d+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[129])) = c
	m.StepsLeft = b - 1
	f = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, f, l0)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 0 {
		j = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	if i != 0 {
		goto l
	}
	y = h
m:
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	j = y
c:
	*(*int32)(unsafe.Add(a, _consts[126])) = j
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	l = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, _consts[126])) = l
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	m.StepsLeft = b - 1
	I = Fn8475(m, d+76)
	a = m.M
	b = m.StepsLeft
	p = I
	goto g
h:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+76)) = uint16(w)
	x = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e))) = 25861108
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 1
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f))) = 25861020
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = W
	goto m
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ae, c, af, h, l, G, ag, f, H, ah, ai, d, t, u, I int32
	var v, w, n, J, x, aj, ak, o, al, K, L, N, O, P, am, Q int32
	var an, ao, y, ap, R, aq, ar, as, S, z, A, at, au, av, aw, ax int32
	var p, ay, i, az, T, aA, aB, aC, aD, aE, aF, q, B, aG, e, aH int32
	var U, aI, j, V, r, aJ, W, X, aK, Y, g int32
	var C, Z, aa, ab, aL, ac, s int64
	var D, ad, E, k float64
	F = 0
	ae = m.G0
	c = ae - 80
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < af {
		g = F
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = 5111
	*(*int32)(unsafe.Add(a, _consts[128])) = 1363
	m.StepsLeft = b - 1
	f = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
k:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	g = L
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b - 1
	O = Fn8593(m, N, l1)
	a = m.M
	b = m.StepsLeft
	P = 0
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P < am {
		g = P
		goto a
	}
	if O != 0 {
		g = O
		goto a
	}
	C = base.I64_extend_i32_s(l1) - 1
	Z = C * 365
	if 0 < l1 {
		goto l
	}
	y = 0 - l1
	ap = base.I32_div_u_s(y, int32(400))
	R = -1
	aq = base.I32_div_u_s(y, int32(100))
	aa = base.I64_extend_i32_s(1721422-int32(uint32(y)>>2)) + base.I64_extend_i32_s(ap^R) + Z
	ab = base.I64_extend_i32_s(aq ^ R)
m:
	if l1&3 != 0 {
		z = 0
		goto d
	}
	ar = base.I32_rem_s(l1, int32(100))
	if ar != 0 {
		z = 12
		goto d
	}
	as = base.I32_rem_s(l1, int32(400))
	if as != 0 {
		goto n
	}
	S = 12
o:
	z = S
d:
	aL = int64(*(*int16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[131]))))
	D = base.F64_mul(base.F64_convert_i64_s(aL+(aa-ab)-2440585), float64(8.64e+07))
	if h != 0 {
		goto p
	}
	ad = base.F64_add(D, float64(-2.88e+07))
q:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ac
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ac
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(p)
	s = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25866148
	m.StepsLeft = b - 1
	E = Fn9161(m, c+8, c+76, float64(4.71238898038469), float64(365.242191), 1)
	a = m.M
	b = m.StepsLeft
	ay = m.G0
	i = ay - 16
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p < az {
		k = float64(0)
		goto b
	}
	if h != 0 {
		goto r
	}
	k = base.F64_floor(base.F64_div(base.F64_add(E, float64(2.88e+07)), float64(8.64e+07)))
b:
	m.G0 = i + 16
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aF {
		g = p
		goto a
	}
	if base.F64_lt(k, float64(-2.147483648e+09))|base.F64_gt(k, float64(2.147483647e+09)) != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = base.I32_trunc_sat_f64_s(k)
	aG = m.G0
	e = aG - 32
	m.G0 = e
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aH {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = 5111
	*(*int32)(unsafe.Add(a, _consts[128])) = 1363
	m.StepsLeft = b - 1
	j = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
e:
	m.G0 = e + 32
	X = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK <= X {
		goto w
	}
	Y = X
x:
	g = Y
	goto a
i:
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	N = ag
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	H = 0
	ah = 3
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai <= H {
		goto y
	}
z:
	o = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al <= 0 {
		N = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K != 0 {
		goto A
	}
B:
	if f != 25542640 {
		goto C
	}
D:
	goto k
y:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	u = t * 12
	if u == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		goto G
	}
	w = v
H:
	n = w
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 0
	J = n + 12
	if uint32(J) < uint32(u+w) {
		n = J
		goto I
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(t), float32(0.5)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < ak {
		goto g
	}
	o = d
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	o = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto z
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto g
F:
	I = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	w = I
	goto H
A:
	m.StepsLeft = b - 1
	Fn8591(m, K)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto D
l:
	Q = base.I32_wrap_i64(C)
	an = base.I32_div_u_s(Q, int32(400))
	ao = base.I32_div_u_s(Q, int32(100))
	aa = base.I64_extend_i32_u(an) + (Z + int64(uint64(C)>>2)&1073741823) + 1721423
	ab = base.I64_extend_i32_u(ao)
	goto m
n:
	S = 0
	goto o
p:
	A = 0
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+24))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, h, D, A, c+8, c+76, l2)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < av {
		g = A
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = base.F64_sub(D, base.F64_convert_i32_s(aw+ax))
	goto q
r:
	T = 0
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, h, E, T, i+12, i+8, l2)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < aC {
		k = float64(0)
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = base.F64_floor(base.F64_div(base.F64_add(E, base.F64_convert_i32_s(aD+aE)), float64(8.64e+07)))
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	g = p
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	m.StepsLeft = b - 1
	Fn8594(m, e+28, W, e+16, e+12, 0, l2)
	a = m.M
	b = m.StepsLeft
	goto e
t:
	aI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = aI
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25866080
	V = 0
	m.StepsLeft = b - 1
	r = Fn8588(m, 5112, 4746, V, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aJ <= V {
		W = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25866080
	if r != 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto v
J:
	m.StepsLeft = b - 1
	Fn8591(m, r)
	a = m.M
	b = m.StepsLeft
	goto K
w:
	Y = B
	goto x
}
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, J, az, i, aA, o, K, L, aB, p, N, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, O, aO, j, P, q, aP, aQ, c int32
	var aR, aS, r, Q, R, S, aT, s, aU, T, aV, aW, U, aX, t, aY int32
	var aZ, a0, a1, a2, a3, d, a4, a5, u, V, W, X, a6, v, a7, Y int32
	var a8, a9, Z, ba, w, bb, bc, bd, be, bf, e, bg, bh, x, aa, ab int32
	var ac, bi, y, bj, ad, bk, bl, ae, bm, z, bn, bo, bp, bq, h, br int32
	var af, bs, A, bt, bu, ag, k, ah, ai, aj, ak, al, am, an, bv, ao int32
	var bw, B, bx int32
	var C, by, l, bz, bA, D, bB, bC, E, bD, bE, F, G, ap, aq, n int64
	var H, ar int64
	var bF, I, g, as, at, au, av, aw, ax float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch aM - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 4:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 27
a:
	m.StepsLeft = b
	return
f:
	if l1 != f {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ay == 1 {
		goto l
	}
m:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = C
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = C
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if aA == 1 {
		goto n
	}
	by = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = by
b:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(aI)
	bF = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(l1)+24)) = bF
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aL
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if J != 25542640 {
		goto o
	}
p:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(az)
	goto m
o:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto p
n:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto q
	}
	p = i
	N = 0
r:
	if p == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+48))
	base.MemoryCopy(m, N, aC, p)
	goto b
q:
	K = 1
	m.StepsLeft = b - 1
	L = Fn1063(m, K, o)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = L
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = aB
	N = L
	goto r
i:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if bv == 1 {
		goto s
	}
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = B
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(B)
	if 9223372036854775809 <= uint64(n) {
		goto u
	}
	if n == 0 {
		goto a
	}
	ar = n
v:
	m.StepsLeft = b - 1
	Fn9518(m, l1, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if br == 1 {
		goto w
	}
x:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = A
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(A)
	if h == -2147483648 {
		goto y
	}
	if h < 0 {
		goto z
	}
	if h == 0 {
		goto a
	}
	ag = h
A:
	k = ag
	ah = 64
	ap = 0
	ai = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 10
	ak = base.I32_div_u_s(k, aj)
	aq = base.I64_extend_i32_u(k-ak*aj)<<60 | int64(uint64(ap)>>4)
	al = ah - 4
	am = ai + 1
	if 9 < uint32(k) {
		k = ak
		ah = al
		ap = aq
		ai = am
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = int64(uint64(aq) >> (uint(base.I64_extend_i32_u(al)) % 64))
	an = am
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = an
	m.StepsLeft = b - 1
	Fn9517(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	I = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aN == 1 {
		goto D
	}
E:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(j)
	if base.I64_reinterpret_f64(I) < l {
		goto F
	}
	q = j
	g = I
G:
	if base.F64_ne(g, g) != 0 {
		goto H
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto I
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto J
	}
K:
	bf = m.G0
	e = bf - 80
	m.G0 = e
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if bg != 0 {
		goto L
	}
M:
	m.G0 = e + 80
	m.StepsLeft = b
	return
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if O != 25542640 {
		goto N
	}
O:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(aO)
	goto E
N:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto O
F:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(P)
	q = P
	g = base.F64_neg(I)
	goto G
H:
	aP = q | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(aP)
	aQ = m.G0
	c = aQ - 80
	m.G0 = c
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if aR != 0 {
		goto P
	}
Q:
	m.G0 = c + 80
	m.StepsLeft = b
	return
P:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_ne(as, float64(0)) != 0 {
		goto R
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	aV = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
c:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aW == 1 {
		goto S
	}
T:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = D
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = D
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn9531(m, l1, c+32, aY, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+57)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1 + aS
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 18
	r = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = r
	bz = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bz
	at = base.F64_abs(as)
	Q = 0
	R = c + 28
	S = c + 24
	m.StepsLeft = b - 1
	aT = Fn10887(m, at, Q, Q, c+16, R, S)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	bA = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	s = 0
	m.StepsLeft = b - 1
	Fn10875(m, at, s, s, c+8, R, S)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(r+aU))) = uint8(s)
	goto c
S:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if U != 25542640 {
		goto U
	}
V:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(aX)
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto V
I:
	a2 = q | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(a2)
	a3 = m.G0
	d = a3 - 80
	m.G0 = d
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if a4 != 0 {
		goto W
	}
X:
	m.G0 = d + 80
	m.StepsLeft = b
	return
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	au = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_ne(au, float64(0)) != 0 {
		goto Y
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	a8 = 48
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
d:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if a9 == 1 {
		goto Z
	}
aa:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = E
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = E
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn9531(m, l1, d+32, bb, bc)
	a = m.M
	b = m.StepsLeft
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+57)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be + a5
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 18
	u = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = u
	bB = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bB
	av = base.F64_abs(au)
	V = 0
	W = d + 28
	X = d + 24
	m.StepsLeft = b - 1
	a6 = Fn10887(m, av, V, V, d+16, W, X)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = u
	bC = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	v = 0
	m.StepsLeft = b - 1
	Fn10875(m, av, v, v, d+8, W, X)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*uint8)(unsafe.Add(a, uint32(u+a7))) = uint8(v)
	goto d
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if Z != 25542640 {
		goto ab
	}
ac:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(ba)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto ac
J:
	m.StepsLeft = b - 1
	Fn9530(m, l1, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, l1)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_ne(aw, float64(0)) != 0 {
		goto ad
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	bk = 48
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
e:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if bl == 1 {
		goto ae
	}
af:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = z
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = F
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = F
	bn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn9531(m, l1, e+32, bn, bo)
	a = m.M
	b = m.StepsLeft
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+57)) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bq + bh
	goto M
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 18
	x = e + 32
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = x
	bD = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bD
	ax = base.F64_abs(aw)
	aa = 0
	ab = e + 28
	ac = e + 24
	m.StepsLeft = b - 1
	bi = Fn10887(m, ax, aa, aa, e+16, ab, ac)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = x
	bE = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bE
	y = 0
	m.StepsLeft = b - 1
	Fn10875(m, ax, y, y, e+8, ab, ac)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*uint8)(unsafe.Add(a, uint32(x+bj))) = uint8(y)
	goto e
ae:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ae != 25542640 {
		goto ag
	}
ah:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(bm)
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto ah
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if af != 25542640 {
		goto ai
	}
aj:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(bs)
	goto x
ai:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto aj
y:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 142929835592
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bt)
	an = 10
	goto C
z:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bu)
	ag = 0 - h
	goto A
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ao != 25542640 {
		goto ak
	}
al:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(bw)
	goto t
ak:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto al
u:
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bx)
	ar = 0 - n
	goto v
}
func Fn9552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, z, q, A, B, j, C, D, E, F, d, c, G, g, H int32
	var k, e, I, J, h, l, K, r, s, n, L, N, t, O, P, u int32
	var Q, R, o, i, v, p, S, w, T, U, V int32
	var W, X, Y, x, Z, aa, ab, ac, ad, ae, af, ag int64
	_, _, _ = A, O, Q
	if l0 == l2 {
		goto f
	}
	f = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = z
	W = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = X
	q = 28
	m.StepsLeft = b - 1
	A = Fn8750(m, l2+q, l0+q, f)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = B
	j = 96
	base.MemoryCopy(m, l2+j, l0+j, j)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+196))
	*(*int64)(unsafe.Add(a, uint32(l2)+196)) = Y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+208)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+216)) = uint8(D)
	E = base.B2i32(l0 == l2)
	if E == f {
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l2)+236)) = N
	t = 244
	m.StepsLeft = b - 1
	O = Fn8750(m, l2+t, l0+t, 0)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l2)+332)) = P
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+324))
	*(*int64)(unsafe.Add(a, uint32(l2)+324)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+316))
	*(*int64)(unsafe.Add(a, uint32(l2)+316)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+308))
	*(*int64)(unsafe.Add(a, uint32(l2)+308)) = af
	u = 336
	m.StepsLeft = b - 1
	Q = Fn9504(m, l2+u, l0+u)
	a = m.M
	b = m.StepsLeft
	if l0 == l2 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+384))
	if 0 < R {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if o <= 0 {
		goto b
	}
	i = o << 3
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto b
	}
	p = v
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if S == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	if w == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
c:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = p
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	base.MemoryCopy(m, p, U, i)
a:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+400)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+400)) = uint8(V)
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+392))
	*(*int64)(unsafe.Add(a, uint32(l2)+392)) = ag
	m.StepsLeft = b
	return
f:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+400)) = uint8(y)
	m.StepsLeft = b
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l2)+224)) = F
	d = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if d == 0 {
		n = f
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		n = f
		goto d
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	g = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	x = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aa
	H = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = H
	k = base.I32_wrap_i64(x)
	if k < 35 {
		goto k
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, k+12)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto e
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	ab = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ab
	h = e
l:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	ac = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r == 0 {
		goto e
	}
	s = 12
	base.MemoryCopy(m, h+s, l+s, r)
e:
	n = c
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+228)) = n
	L = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l2)+232)) = L
	goto h
k:
	h = g
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+384)) = 7
	goto a
i:
	p = 25542640
	goto j
}
func Fn9909(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, g, l, T, n, U, aE, h, o, V, p, W, q, r, i, aF int32
	var X, aG, s, aH, aI, t, c, u, Y, Z, v, aa, ab, aJ, w, ac int32
	var aK, x, ad, aL, ae, y, d, z, af, ag, A, ah, ai, aM, B, aj int32
	var aN, C, ak, aO, al, aP, j, D, am, E, an, F, G, k, aQ, ao int32
	var aR, H, aS, aT, I, e, J, ap, aq, K, ar, as, aU, L, at, aV int32
	var N, au, aW, av, O, f, P, aw, ax, Q, ay, az, aX, R, aA, aY int32
	var S, aB, aZ, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = 25543456
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+488)))
	if aD != 2 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+512))
		if g == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(g)+8))
			T = 0
			if base.B2i32(l == T)|base.B2i32(l == 25542640) == T {
				m.StepsLeft = b - 1
				Fn1062(m, l)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			n = *(*int32)(unsafe.Add(a, uint32(g)+4))
			U = 0
			if base.B2i32(n == U)|base.B2i32(n == 25542640) == U {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = 25543456
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+428)))
	if aE != 2 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+452))
		if h == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(h)+8))
			V = 0
			if base.B2i32(o == V)|base.B2i32(o == 25542640) == V {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			p = *(*int32)(unsafe.Add(a, uint32(h)+4))
			W = 0
			if base.B2i32(p == W)|base.B2i32(p == 25542640) == W {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if q != 0 {
		if q != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 0
	} else {
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if r != 0 {
		if r != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, r)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if i == 0 {
	} else {
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
		if aF == 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(i)))
			if X == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, X)
				a = m.M
				b = m.StepsLeft
			}
		}
		if i == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		}
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	switch aG - 1 {
	case 0, 1:
		s = *(*int32)(unsafe.Add(a, uint32(l0)+356))
		if s == 0 {
		} else {
			aH = *(*int32)(unsafe.Add(a, uint32(s)))
			aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
			m.StepsLeft = b - 1
			m.T0[aI].(func(*base.Module, int32))(m, s)
			a = m.M
			b = m.StepsLeft
		}
	default:
	}
	t = l0 + 268
	*(*int32)(unsafe.Add(a, uint32(t))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if c != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+52))
		Y = 0
		if base.B2i32(u == Y)|base.B2i32(u == 25542640) == Y {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < Z {
			v = 0
			aa = Z
			ab = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
				w = *(*int32)(unsafe.Add(a, uint32(aJ+v)))
				ac = 0
				if base.B2i32(w == ac)|base.B2i32(w == 25542640) == ac {
					m.StepsLeft = b - 1
					Fn1062(m, w)
					a = m.M
					b = m.StepsLeft
					aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
					x = aK
				} else {
					x = aa
				}
				ad = ab + 1
				if ad < x {
					v = v + 4
					aa = x
					ab = ad
					continue
				}
				break
				break
			}
		} else {
		}
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if aL == 0 {
		} else {
			ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if ae == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ae)
				a = m.M
				b = m.StepsLeft
			}
		}
		if c != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	} else {
	}
	y = l0 + 256
	*(*int32)(unsafe.Add(a, uint32(y))) = 25879776
	d = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if d != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(d)+52))
		af = 0
		if base.B2i32(z == af)|base.B2i32(z == 25542640) == af {
			m.StepsLeft = b - 1
			Fn1062(m, z)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if 0 < ag {
			A = 0
			ah = ag
			ai = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
				B = *(*int32)(unsafe.Add(a, uint32(aM+A)))
				aj = 0
				if base.B2i32(B == aj)|base.B2i32(B == 25542640) == aj {
					m.StepsLeft = b - 1
					Fn1062(m, B)
					a = m.M
					b = m.StepsLeft
					aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
					C = aN
				} else {
					C = ah
				}
				ak = ai + 1
				if ak < C {
					A = A + 4
					ah = C
					ai = ak
					continue
				}
				break
				break
			}
		} else {
		}
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		if aO == 0 {
		} else {
			al = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if al == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, al)
				a = m.M
				b = m.StepsLeft
			}
		}
		if d != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 25543456
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if aP != 2 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
		if j == 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(j)+8))
			am = 0
			if base.B2i32(D == am)|base.B2i32(D == 25542640) == am {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			E = *(*int32)(unsafe.Add(a, uint32(j)+4))
			an = 0
			if base.B2i32(E == an)|base.B2i32(E == 25542640) == an {
				m.StepsLeft = b - 1
				Fn1062(m, E)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if F != 0 {
		if F != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, F)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	} else {
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if G != 0 {
		if G != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, G)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if k == 0 {
	} else {
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
		if aQ == 0 {
		} else {
			ao = *(*int32)(unsafe.Add(a, uint32(k)))
			if ao == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ao)
				a = m.M
				b = m.StepsLeft
			}
		}
		if k == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		}
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	switch aR - 1 {
	case 0, 1:
		H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		if H == 0 {
		} else {
			aS = *(*int32)(unsafe.Add(a, uint32(H)))
			aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
			m.StepsLeft = b - 1
			m.T0[aT].(func(*base.Module, int32))(m, H)
			a = m.M
			b = m.StepsLeft
		}
	default:
	}
	I = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(I))) = 25879776
	e = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if e != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(e)+52))
		ap = 0
		if base.B2i32(J == ap)|base.B2i32(J == 25542640) == ap {
			m.StepsLeft = b - 1
			Fn1062(m, J)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if 0 < aq {
			K = 0
			ar = aq
			as = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
				L = *(*int32)(unsafe.Add(a, uint32(aU+K)))
				at = 0
				if base.B2i32(L == at)|base.B2i32(L == 25542640) == at {
					m.StepsLeft = b - 1
					Fn1062(m, L)
					a = m.M
					b = m.StepsLeft
					aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
					N = aV
				} else {
					N = ar
				}
				au = as + 1
				if au < N {
					K = K + 4
					ar = N
					as = au
					continue
				}
				break
				break
			}
		} else {
		}
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
		if aW == 0 {
		} else {
			av = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if av == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, av)
				a = m.M
				b = m.StepsLeft
			}
		}
		if e != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	} else {
	}
	O = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(O))) = 25879776
	f = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if f != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(f)+52))
		aw = 0
		if base.B2i32(P == aw)|base.B2i32(P == 25542640) == aw {
			m.StepsLeft = b - 1
			Fn1062(m, P)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
		if 0 < ax {
			Q = 0
			ay = ax
			az = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
				R = *(*int32)(unsafe.Add(a, uint32(aX+Q)))
				aA = 0
				if base.B2i32(R == aA)|base.B2i32(R == 25542640) == aA {
					m.StepsLeft = b - 1
					Fn1062(m, R)
					a = m.M
					b = m.StepsLeft
					aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
					S = aY
				} else {
					S = ay
				}
				aB = az + 1
				if aB < S {
					Q = Q + 4
					ay = S
					az = aB
					continue
				}
				break
				break
			}
		} else {
		}
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
		if aZ == 0 {
		} else {
			aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
			if aC == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aC)
				a = m.M
				b = m.StepsLeft
			}
		}
		if f != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn10194(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, j, ag, A, ah, ai, k, aj, B, r, s, ak, C, al int32
	var am, D, d, g, E, l, an, ao, ap, f, e, h, t, aq, ar, n int32
	var F, u, v, G, H, as, at, p, au, av, I, aw, ax, ay, az, J int32
	var K, aA, aB, aC, aD, aE, aF, aG, L, aH, N, aI, O, aJ, P, Q int32
	var w, o, q, R, S, i, T, U, aK, aL, V, aM, aN, x, W, X int64
	var Y, y, z, Z, aa, aO, ab, ac, ad int64
	_ = aC
	ae = m.G0
	c = ae - 208
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < af {
		goto a
	}
	if l1 == int64(-9223372036854775807-1) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if P < 0 {
		goto e
	}
	Q = P >> 5
f:
	m.StepsLeft = b - 1
	Fn10211(m, l2, l1, l3, Q, 0, l4)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 208
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	j = Fn11024(m, l0+128, l4, 25895896)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ag {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	k = m.T0[ai].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B = aj - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	if B == 0 {
		goto g
	}
h:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25872676
	m.StepsLeft = b - 1
	d = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if d == D {
		goto j
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(g)
	E = 34
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 132
	l = c + 180
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967291705032713
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = E
	an = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn9895(m, an, 8574330, l)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if ao == g {
		goto k
	}
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if az == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if J == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	K = c + 24
	m.StepsLeft = b - 1
	Fn9337(m, K, d)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, K, l3, c+8, l4)
	a = m.M
	b = m.StepsLeft
m:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, c+24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25837860
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aF&4 == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	L = aG - 4
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aH - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	O = aI - 4
	if O == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if r != 0 {
		goto n
	}
	s = j
o:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if r != 0 {
		goto p
	}
	C = 4
q:
	al = *(*int32)(unsafe.Add(a, uint32(ak+C)))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	goto h
n:
	s = r
	goto o
p:
	C = 12
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto m
k:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ap)
	q = 0
	f = *(*int32)(unsafe.Add(a, uint32(c+120)))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e <= 16 {
		goto r
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aq == 0 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if e <= n {
		goto t
	}
	F = e << 1
	m.StepsLeft = b - 1
	u = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if n != 0 {
		goto u
	}
v:
	G = e - n
	if G != 0 {
		goto w
	}
x:
	if v != 25542640 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	H = F
A:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = H
t:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at <= 0 {
		goto b
	}
	p = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p+f+9))))
	*(*uint8)(unsafe.Add(a, uint32(au+p))) = uint8(av)
	I = p + 1
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if I < aw {
		p = I
		goto B
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	goto l
r:
	if e <= 0 {
		goto C
	}
	R = base.I64_extend_i32_u(e)
	S = R & 3
	if 4 <= uint32(e) {
		goto D
	}
	Y = q
	y = q
E:
	t = base.I32_wrap_i64(y) + f + 9
	z = y << 2
	Z = Y
	aa = S
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = aO<<(uint(z)%64) | Z
	ac = aa - 1
	if ac != 0 {
		t = t + 1
		z = z + 4
		Z = ab
		aa = ac
		goto F
	}
	ad = ab
G:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ad
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	goto b
D:
	h = f + 12
	i = 0
	T = q
	U = q
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	V = 4
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = aK<<(uint(i)%64) | T | aL<<(uint(i+V)%64) | aM<<(uint(i+8)%64) | aN<<(uint(i+12)%64)
	W = U + V
	X = i + 16
	if R<<2&8589934576 != X {
		h = h + 4
		i = X
		T = x
		U = W
		goto H
	}
	if S == 0 {
		ad = x
		goto G
	}
	Y = x
	y = W
	goto E
s:
	m.StepsLeft = b - 1
	ar = Fn1063(m, 1, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	H = e
	goto A
u:
	base.MemoryCopy(m, u, v, n)
	goto v
w:
	base.MemoryFill(m, n+u, int32(0), G)
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto z
e:
	Q = aJ
	goto f
}
func Fn10213(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, aA, k, b0, r, T, b1, aB, b2, aC, aD, U, y, aE, b3, V int32
	var aF, g, z, aG, b4, b5, aH, aI, W, b6, aJ, b7, b8, aK, aL, b9 int32
	var ca, aM, aN, aO, aP, cb, aQ, l, cc, s, X, cd, aR, ce, aS, aT int32
	var Y, A, aU, cf, Z, aV, h, B, aW, cg, ch, aX, aY, aa, ci, aZ int32
	var a0, a1, ab, ac, ad, a2, cj, ae, i, a3, c, af, ck, cl, cm, ag int32
	var cn, co, cp, ah, ai, a4, a5, a6, cq, cr, f, t, j int32
	var a7, n, C, a8, D, aj, a9, ak, ba, bb, bc, E, al, bd, am, be int64
	var bf, d, bg, F, an, bh, bi, cs, bj, G, bk, bl, bm, ao, ct, ap int64
	var bn, H, bo, bp, cu, bq, br, u, bs, o, I, bt, J, aq, bu, ar int64
	var bv, bw, bx, K, as, by, at, bz, bA, e, bB, L, au, bC, bD, cv int64
	var bE, N, bF, bG, bH, av, cw, aw, bI, O, bJ, bK, cx, p, P, bL int64
	var ax, bM, ay, bN, bO, bP, az, cy, cz, cA int64
	var Q, bQ, v, bR, bS, q, R, bT, w, bU, bV, S, bW, x, bX, bY float64
	_, _, _ = b2, ce, cj
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bZ != 0 {
		goto o
	}
	if 9218868437227405313 <= uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto p
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto q
	}
	q = l1
r:
	if base.F64_eq(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	if base.F64_ne(base.F64_floor(q), q) != 0 {
		goto t
	}
u:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aO != 0 {
		j = aO
		goto b
	}
	R = base.F64_add(q, float64(0.5))
	if uint64(base.I64_reinterpret_f64(R)&9223372036854775807) <= 9218868437227405312 {
		goto v
	}
	u = 0
w:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cb != 0 {
		goto x
	}
	if u < 0 {
		goto y
	}
	p = u
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < a0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	f = cr
a:
	t = f
c:
	j = t
b:
	m.StepsLeft = b
	return j
o:
	aA = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 2 <= uint32(r) {
		goto B
	}
	G = a7
C:
	Q = base.F64_add(base.F64_mul(l1, base.F64_convert_i64_s(G)), float64(0.5))
	if uint64(base.I64_reinterpret_f64(Q)&9223372036854775807) <= 9218868437227405312 {
		goto D
	}
	bm = 0
E:
	if r == 0 {
		g = aA
		goto d
	}
	U = k
	ao = 18014398509481984
	y = 0
	aE = aA
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	ct = *(*int64)(unsafe.Add(a, uint32(b3)))
	ap = base.I64_rem_s(ct*bm, G)
	bn = G - ap
	if bn < ap {
		goto G
	}
	H = ap
H:
	if ao <= H {
		bo = ao
		V = aE
		goto e
	}
	if base.B2i32(H == 0) == 0 {
		bo = H
		V = y
		goto e
	}
	g = y
d:
	z = g + 1
	if uint32(r) <= uint32(z) {
		W = g
		goto f
	}
	aG = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(k+z<<(uint(aG)%32))))
	bp = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k+g<<(uint(aG)%32))))
	cu = *(*int64)(unsafe.Add(a, uint32(b5)))
	if bp != cu {
		W = g
		goto f
	}
	bS = base.F64_mul(l1, base.F64_convert_i64_s(bp))
	if base.F64_ge(bS, float64(2)) != 0 {
		goto I
	}
	aH = g
J:
	if base.F64_lt(bS, float64(0.5)) != 0 {
		goto K
	}
	aI = aH
L:
	W = aI
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(k+W<<2)))
	m.StepsLeft = b
	return b6
B:
	n = a7
	T = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k+T<<2)))
	C = *(*int64)(unsafe.Add(a, uint32(b1)))
	if base.I32_wrap_i64(C|n)&1 != 0 {
		goto N
	}
	D = n
	aj = C
	a9 = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	ba = a9 + ak
	bb = aj >> (uint(ak) % 64)
	bc = D >> (uint(ak) % 64)
	if (aj|D)&2 == 0 {
		D = bc
		aj = bb
		a9 = ba
		goto O
	}
	E = bc
	al = bb
	bd = ba
	aB = base.B2i32(D&2 == 0)
P:
	if aB != 0 {
		goto Q
	}
	am = 0 - al
R:
	if base.B2i32(am == 0) == 0 {
		goto S
	}
	bi = E
T:
	cs = base.I64_div_s(n, bi<<(uint(bd)%64))
	bj = cs * C
	aC = T + 1
	if aC != r {
		n = bj
		T = aC
		goto M
	}
	G = bj
	goto C
N:
	a8 = 0
	E = n
	al = C
	bd = a8
	aB = base.B2i32(n&1 == a8)
	goto P
Q:
	am = E
	goto R
S:
	be = E
	bf = al
	d = am
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	if d&bg == 0 {
		d = d >> (uint(bg) % 64)
		goto g
	}
	b2 = base.B2i32(0 < d)
	if 0 < d {
		goto U
	}
	F = be
V:
	if 0 < d {
		goto W
	}
	an = 0 - d
X:
	bh = F - an
	if bh != 0 {
		be = F
		bf = an
		d = bh
		goto g
	}
	bi = F
	goto T
U:
	F = d
	goto V
W:
	an = bf
	goto X
D:
	bQ = float64(-1.8014398509481984e+16)
	if base.F64_lt(Q, bQ) != 0 {
		v = bQ
		goto h
	}
	if base.F64_gt(Q, float64(1.8014398509481984e+16)) == 0 {
		v = Q
		goto h
	}
	v = float64(1.8014398509481984e+16)
h:
	aD = base.F64_lt(v, float64(0))
	if aD != 0 {
		goto Y
	}
	bR = v
Z:
	bk = base.I64_trunc_sat_f64_s(base.F64_floor(bR))
	if aD != 0 {
		goto aa
	}
	bl = bk
ab:
	bm = bl
	goto E
Y:
	bR = base.F64_neg(v)
	goto Z
aa:
	bl = 0 - bk
	goto ab
ac:
	g = V
	goto d
e:
	aF = y + 1
	if r != aF {
		U = U + 4
		ao = bo
		y = aF
		aE = V
		goto F
	}
	goto ac
G:
	H = bn
	goto H
I:
	aH = z
	goto J
K:
	aI = z
	goto L
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aJ != 0 {
		j = aJ
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+176))
	m.StepsLeft = b
	return b8
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aK != 0 {
		j = aK
		goto b
	}
	q = base.F64_neg(l1)
	goto r
s:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aL != 0 {
		j = aL
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+172))
	m.StepsLeft = b
	return ca
t:
	if base.F64_lt(q, float64(1)) != 0 {
		goto ad
	}
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aN != 0 {
		j = aN
		goto b
	}
	goto u
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aM != 0 {
		j = aM
		goto b
	}
	goto ae
v:
	bT = float64(-1.8014398509481984e+16)
	if base.F64_lt(R, bT) != 0 {
		w = bT
		goto i
	}
	if base.F64_gt(R, float64(1.8014398509481984e+16)) == 0 {
		w = R
		goto i
	}
	w = float64(1.8014398509481984e+16)
i:
	aP = base.F64_lt(w, float64(0))
	if aP != 0 {
		goto af
	}
	bU = w
ag:
	bq = base.I64_trunc_sat_f64_s(base.F64_floor(bU))
	if aP != 0 {
		goto ah
	}
	br = bq
ai:
	u = br
	goto w
af:
	bU = base.F64_neg(w)
	goto ag
ah:
	br = 0 - bq
	goto ai
x:
	bV = base.F64_convert_i64_s(u)
	aQ = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = *(*int64)(unsafe.Add(a, uint32(cc)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 2 <= uint32(s) {
		goto aj
	}
	N = bs
ak:
	S = base.F64_add(base.F64_mul(bV, base.F64_convert_i64_s(N)), float64(0.5))
	if uint64(base.I64_reinterpret_f64(S)&9223372036854775807) <= 9218868437227405312 {
		goto al
	}
	bH = 0
am:
	if s == 0 {
		h = aQ
		goto j
	}
	Y = l
	av = 18014398509481984
	A = 0
	aU = aQ
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	cw = *(*int64)(unsafe.Add(a, uint32(cf)))
	aw = base.I64_rem_s(cw*bH, N)
	bI = N - aw
	if bI < aw {
		goto ao
	}
	O = aw
ap:
	if av <= O {
		bJ = av
		Z = aU
		goto k
	}
	if base.B2i32(O == 0) == 0 {
		bJ = O
		Z = A
		goto k
	}
	h = A
j:
	B = h + 1
	if uint32(s) <= uint32(B) {
		aa = h
		goto l
	}
	aW = 2
	cg = *(*int32)(unsafe.Add(a, uint32(l+B<<(uint(aW)%32))))
	bK = *(*int64)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(l+h<<(uint(aW)%32))))
	cx = *(*int64)(unsafe.Add(a, uint32(ch)))
	if bK != cx {
		aa = h
		goto l
	}
	bY = base.F64_mul(bV, base.F64_convert_i64_s(bK))
	if base.F64_ge(bY, float64(2)) != 0 {
		goto aq
	}
	aX = h
ar:
	if base.F64_lt(bY, float64(0.5)) != 0 {
		goto as
	}
	aY = aX
at:
	aa = aY
l:
	ci = *(*int32)(unsafe.Add(a, uint32(l+aa<<2)))
	t = ci
	goto c
aj:
	o = bs
	X = 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l+X<<2)))
	I = *(*int64)(unsafe.Add(a, uint32(cd)))
	if base.I32_wrap_i64(I|o)&1 != 0 {
		goto av
	}
	J = o
	aq = I
	bu = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	bv = bu + ar
	bw = aq >> (uint(ar) % 64)
	bx = J >> (uint(ar) % 64)
	if (aq|J)&2 == 0 {
		J = bx
		aq = bw
		bu = bv
		goto aw
	}
	K = bx
	as = bw
	by = bv
	aR = base.B2i32(J&2 == 0)
ax:
	if aR != 0 {
		goto ay
	}
	at = 0 - as
az:
	if base.B2i32(at == 0) == 0 {
		goto aA
	}
	bD = K
aB:
	cv = base.I64_div_s(o, bD<<(uint(by)%64))
	bE = cv * I
	aS = X + 1
	if aS != s {
		o = bE
		X = aS
		goto au
	}
	N = bE
	goto ak
av:
	bt = 0
	K = o
	as = I
	by = bt
	aR = base.B2i32(o&1 == bt)
	goto ax
ay:
	at = K
	goto az
aA:
	bz = K
	bA = as
	e = at
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	if e&bB == 0 {
		e = e >> (uint(bB) % 64)
		goto m
	}
	ce = base.B2i32(0 < e)
	if 0 < e {
		goto aC
	}
	L = bz
aD:
	if 0 < e {
		goto aE
	}
	au = 0 - e
aF:
	bC = L - au
	if bC != 0 {
		bz = L
		bA = au
		e = bC
		goto m
	}
	bD = L
	goto aB
aC:
	L = e
	goto aD
aE:
	au = bA
	goto aF
al:
	bW = float64(-1.8014398509481984e+16)
	if base.F64_lt(S, bW) != 0 {
		x = bW
		goto n
	}
	if base.F64_gt(S, float64(1.8014398509481984e+16)) == 0 {
		x = S
		goto n
	}
	x = float64(1.8014398509481984e+16)
n:
	aT = base.F64_lt(x, float64(0))
	if aT != 0 {
		goto aG
	}
	bX = x
aH:
	bF = base.I64_trunc_sat_f64_s(base.F64_floor(bX))
	if aT != 0 {
		goto aI
	}
	bG = bF
aJ:
	bH = bG
	goto am
aG:
	bX = base.F64_neg(x)
	goto aH
aI:
	bG = 0 - bF
	goto aJ
aK:
	h = Z
	goto j
k:
	aV = A + 1
	if s != aV {
		Y = Y + 4
		av = bJ
		A = aV
		aU = Z
		goto an
	}
	goto aK
ao:
	O = bI
	goto ap
aq:
	aX = B
	goto ar
as:
	aY = B
	goto at
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aZ != 0 {
		f = aZ
		goto a
	}
	p = 0 - u
	goto z
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ab = 0
	ac = a0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(uint32(ab+ac) >> 1)
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+ad<<2)))
	P = *(*int64)(unsafe.Add(a, uint32(a2)))
	if P == p {
		f = a2
		goto a
	}
	cj = base.B2i32(p < P)
	if p < P {
		goto aM
	}
	ae = ad + 1
aN:
	if p < P {
		goto aO
	}
	i = ac
aP:
	if ae < i {
		ab = ae
		ac = i
		goto aL
	}
	a3 = 0
	if i == a3 {
		t = a3
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(a1+i<<2-4)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if af != 0 {
		goto aQ
	}
aR:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ag == 0 {
		f = c
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+56))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		f = c
		goto a
	}
aS:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if ah&1 != 0 {
		goto aT
	}
	ax = 1
aU:
	if 2 <= uint32(ah) {
		goto aV
	}
	az = ax
aW:
	cy = base.I64_rem_s(p, az)
	if cy != 0 {
		f = c
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(c)))
	cA = base.I64_rem_s(cz, az)
	if cA == 0 {
		f = c
		goto a
	}
	if i == 1 {
		t = 0
		goto c
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if a6 == a5 {
		f = a5
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a6+i<<2-8)))
	t = cq
	goto c
aM:
	ae = ab
	goto aN
aO:
	i = ad
	goto aP
aQ:
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+56))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto aS
	}
	goto aR
aT:
	ax = bL
	goto aU
aV:
	ai = ah
	bM = ax
	ay = bL
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = ay * ay
	if ai&2 != 0 {
		goto aY
	}
	bO = 1
aZ:
	bP = bO * bM
	a4 = ai & 65535
	if 3 < uint32(a4) {
		ai = int32(uint32(a4) >> 1)
		bM = bP
		ay = bN
		goto aX
	}
	az = bP
	goto aW
aY:
	bO = bN
	goto aZ
}
func Fn10248(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, B, b, C, D, k, u, l, E, F, v, w, n, f, g, G int32
	var o, H, I, J, h, K, L, x, j, p, N, O, P, y, Q, q int32
	var r, R, s, S, T, U, i, V, W, z, X, Y, Z, A int32
	var d, aa, ab int64
	var e float64
	_ = Q
	t = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l5)))
	if t < C {
	} else {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
		if D == 0 {
			m.StepsLeft = c - 1
			Fn10236(m, l0, l1, l2, l3, l4, l5)
			a = m.M
			c = m.StepsLeft
		} else {
			d = 0
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
			k = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25882208
			*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(k)
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
			*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(k)
			if base.I64_reinterpret_f64(l1) < d {
				u = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(u)
				e = base.F64_neg(l1)
				l = u
			} else {
				e = l1
				l = t
			}
			if base.F64_ne(e, e) != 0 {
				E = l | 4
				*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(E)
			} else {
				if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
					F = l | 2
					*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(F)
				} else {
					if base.F64_eq(e, float64(0)) != 0 {
					} else {
						v = b + 8
						m.StepsLeft = c - 1
						Fn9530(m, v, e)
						a = m.M
						c = m.StepsLeft
						m.StepsLeft = c - 1
						Fn9517(m, v)
						a = m.M
						c = m.StepsLeft
					}
				}
			}
			m.StepsLeft = c - 1
			Fn9521(m, b+8, -20, 4, 0, l5)
			a = m.M
			c = m.StepsLeft
			w = *(*int32)(unsafe.Add(a, uint32(b)+48))
			n = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if w < n {
				f = w
			} else {
				f = n
			}
			if f < 0 {
				g = f - n
				G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
				if G == 1 {
					o = 0
					if g < o {
						h = o
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						if H <= g {
							h = o
						} else {
							I = *(*int32)(unsafe.Add(a, uint32(b)+56))
							J = int32(*(*uint8)(unsafe.Add(a, uint32(I+g))))
							h = J
						}
					}
				} else {
					if 15 < uint32(g) {
						h = 0
					} else {
						aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
						h = base.I32_wrap_i64(int64(uint64(aa)>>(uint(base.I64_extend_i32_u(g<<2))%64))) & 15
					}
				}
				K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				m.StepsLeft = c - 1
				Fn10211(m, K, base.I64_extend8_s(base.I64_extend_i32_u(h)), l2, L+l3, l4, l5)
				a = m.M
				c = m.StepsLeft
				x = f + 1
				if x == 0 {
				} else {
					j = x
					p = f<<2 + 4
					for {
						c--
						if c < 0 {
							c = base.StepsOut(m, c)
						}
						N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
						if N != 0 {
							O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
							P = 32
							*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(P)
							y = 0
							m.StepsLeft = c - 1
							Q = Fn8759(m, l2, l3+O, y, b+78, y, 1)
							a = m.M
							c = m.StepsLeft
						} else {
						}
						q = *(*int32)(unsafe.Add(a, uint32(b)+16))
						r = j - q
						R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
						if R == 1 {
							s = 0
							if r < s {
								i = s
							} else {
								S = *(*int32)(unsafe.Add(a, uint32(b)+20))
								if S <= r {
									i = s
								} else {
									T = *(*int32)(unsafe.Add(a, uint32(b)+56))
									U = int32(*(*uint8)(unsafe.Add(a, uint32(T-q+j))))
									i = U
								}
							}
						} else {
							if 15 < uint32(r) {
								i = 0
							} else {
								ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
								i = base.I32_wrap_i64(int64(uint64(ab)>>(uint(base.I64_extend_i32_u(p-q<<2))%64))) & 15
							}
						}
						V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						m.StepsLeft = c - 1
						Fn10211(m, V, base.I64_extend8_s(base.I64_extend_i32_u(i)), l2, W+l3, l4, l5)
						a = m.M
						c = m.StepsLeft
						z = j + 1
						if z != 0 {
							j = z
							p = p + 4
							continue
						}
						break
						break
					}
				}
			} else {
				X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				m.StepsLeft = c - 1
				Fn10211(m, X, 0, l2, Y+l3, l4, l5)
				a = m.M
				c = m.StepsLeft
			}
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25882208
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
			if Z != 1 {
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(b)+56))
				if A == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, A)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return
}
func Fn10403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, ap, aq, q, ar, v, f, r, as, at, w, x, y, z int32
	var au, W, av, aw, i, j, ax, A, B, e, ay, k, C, X, D, Y int32
	var E, az, c, aA, aB, Z, aC, s, aa, aD, F, G, aE, l, H, ab int32
	var I, ac, aF, aG, aH, ad, aI, t, ae, aJ, J, K, aK, n, L, af int32
	var N, ag, aL, aM, ah, aN, u, ai, aO, O, P, aP, o, Q, aj, R int32
	var ak, aQ, aR, al, S, T, aS, am, aT, aU, an, U, V, aV, ao, aW int32
	var p int32
	g = 0
	h = m.G0
	d = h + -64
	m.G0 = d
	m.StepsLeft = b - 1
	ap = Fn9121(m, l1)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < aq {
		p = g
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25902544
	m.StepsLeft = b - 1
	Fn8478(m, h+-40, l0+4)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < ar {
		e = g
		goto f
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = v
	m.StepsLeft = b - 1
	Fn9128(m, ap, h+-56, h+-8, h+-4)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(d)+56))
	r = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if r <= v {
		goto i
	}
	if f == 0 {
		A = r
		B = g
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = at - 1
	x = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	if w != 0 {
		i = r
		j = x
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != 0 {
		goto k
	}
	z = f
l:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if y != 0 {
		goto m
	}
	W = 4
n:
	av = *(*int32)(unsafe.Add(a, uint32(au+W)))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i = aw
	j = x
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		A = i
		B = j
		goto g
	}
	if i <= 0 {
		e = j
		goto f
	}
	A = i
	B = j
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	e = B
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25902544
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ay != 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = 0
	if base.B2i32(C == X)|base.B2i32(C == 25542640) == X {
		goto o
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = 0
	if base.B2i32(D == Y)|base.B2i32(D == 25542640) == Y {
		goto q
	}
r:
	if k == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	E = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < az {
		p = E
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 564)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = aU - 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	if an == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	p = E
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return p
i:
	if f == 0 {
		i = r
		j = g
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = as
	x = f
	goto j
k:
	z = y
	goto l
m:
	W = 12
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 25543456
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = 25901288
	Z = c + 316
	aC = m.G0
	s = aC - 32
	m.G0 = s
	aa = *(*int32)(unsafe.Add(a, _consts[130]))
	if aa == 0 {
		goto v
	}
	F = aa
w:
	if Z == F {
		goto x
	}
	G = c + 320
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aE != 2 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if l == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = 0
	if base.B2i32(H == ab)|base.B2i32(H == 25542640) == ab {
		goto y
	}
z:
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = 0
	if base.B2i32(I == ac)|base.B2i32(I == 25542640) == ac {
		goto A
	}
B:
	if l == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
c:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aF)
	m.StepsLeft = b - 1
	Fn8478(m, G, F+4)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = s + 32
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 25543456
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+356)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25837860
	ad = c + 492
	aI = m.G0
	t = aI - 32
	m.G0 = t
	ae = *(*int32)(unsafe.Add(a, _consts[130]))
	if ae == 0 {
		goto C
	}
	J = ae
D:
	if ad == J {
		goto E
	}
	K = c + 496
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aK != 2 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = 0
	if base.B2i32(L == af)|base.B2i32(L == 25542640) == af {
		goto F
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = 0
	if base.B2i32(N == ag)|base.B2i32(N == 25542640) == ag {
		goto H
	}
I:
	if n == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aL)
	m.StepsLeft = b - 1
	Fn8478(m, K, J+4)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = t + 32
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+532)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 25543456
	ah = c + 528
	aN = m.G0
	u = aN - 32
	m.G0 = u
	ai = *(*int32)(unsafe.Add(a, _consts[130]))
	if ai == 0 {
		goto J
	}
	O = ai
K:
	if ah == O {
		goto L
	}
	P = c + 532
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aP != 2 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if o == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = 0
	if base.B2i32(Q == aj)|base.B2i32(Q == 25542640) == aj {
		goto M
	}
N:
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = 0
	if base.B2i32(R == ak)|base.B2i32(R == 25542640) == ak {
		goto O
	}
P:
	if o == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
e:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aQ)
	m.StepsLeft = b - 1
	Fn8478(m, P, O+4)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = u + 32
	m.StepsLeft = b - 1
	Fn10404(m, c, e+16)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = aR - 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	if al != 0 {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != 0 {
		goto R
	}
	T = e
S:
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if S != 0 {
		goto T
	}
	am = 4
U:
	aT = *(*int32)(unsafe.Add(a, uint32(aS+am)))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	p = c
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	m.StepsLeft = b - 1
	aD = Fn8475(m, s+28)
	a = m.M
	b = m.StepsLeft
	F = aD
	goto w
y:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	m.StepsLeft = b - 1
	aJ = Fn8475(m, t+28)
	a = m.M
	b = m.StepsLeft
	J = aJ
	goto D
F:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	m.StepsLeft = b - 1
	aO = Fn8475(m, u+28)
	a = m.M
	b = m.StepsLeft
	O = aO
	goto K
M:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	p = c
	goto a
R:
	T = S
	goto S
T:
	am = 12
	goto U
t:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U != 0 {
		goto V
	}
	V = e
W:
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if U != 0 {
		goto X
	}
	ao = 4
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+ao)))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	goto u
V:
	V = U
	goto W
X:
	ao = 12
	goto Y
}
func Fn10466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, E, d, p, q, r, s, t, h, i, j, e, F, G, H, u int32
	var I, v, J, w, K, L, N, x, O, y, P, z, f, c, k, g int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var l, ag, ah, A, B, ai, aj, C, ak, al, am, D int32
	var n int64
	var an float64
	_, _, _, _, _ = F, S, V, Y, ab
	o = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	m.StepsLeft = b - 1
	p = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	if p != 0 {
		q = 648
	} else {
		q = o
	}
	m.StepsLeft = b - 1
	Fn8478(m, l0+8, p+q+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	if r != 0 {
		t = 648
	} else {
		t = s
	}
	h = 4
	m.StepsLeft = b - 1
	Fn8478(m, l0+44, r+t+h)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 1099511627776
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = n
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(i)
	j = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25903172
	e = 0
	m.StepsLeft = b - 1
	F = Fn8750(m, l0+92, l1, e)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 25543456
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = j
	m.StepsLeft = b - 1
	Fn8478(m, l0+288, l2+h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = n
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if G&h == e {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		u = H - 4
		I = *(*int32)(unsafe.Add(a, uint32(u)))
		v = I - 1
		*(*int32)(unsafe.Add(a, uint32(u))) = v
		if v != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+172))
			w = J - 4
			if w == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, w)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if L&4 == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+236))
		x = N - 4
		O = *(*int32)(unsafe.Add(a, uint32(x)))
		y = O - 1
		*(*int32)(unsafe.Add(a, uint32(x))) = y
		if y != 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+236))
			z = P - 4
			if z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, z)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	f = l0 + 284
	c = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = 0
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	g = d + 12
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, c, g)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, c, g)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+108))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 2, c, g)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+108))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, c, g)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac <= k {
		m.StepsLeft = b - 1
		ad = Fn10589(m, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		ae = Fn8961(m, ad, f, l3)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ae
	} else {
	}
	m.StepsLeft = b - 1
	af = Fn10403(m, f, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = af
	m.StepsLeft = b - 1
	Fn10463(m, l0, f, l3)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(l)))
		ah = *(*int32)(unsafe.Add(a, uint32(ag)+208))
		m.StepsLeft = b - 1
		A = m.T0[ah].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(l0)+352)) = uint8(A)
		if A != 0 {
			B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			ai = *(*int32)(unsafe.Add(a, uint32(B)))
			aj = *(*int32)(unsafe.Add(a, uint32(ai)+212))
			m.StepsLeft = b - 1
			an = m.T0[aj].(func(*base.Module, int32) float64)(m, B)
			a = m.M
			b = m.StepsLeft
			*(*float64)(unsafe.Add(a, uint32(l0)+328)) = an
			C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			ak = *(*int32)(unsafe.Add(a, uint32(C)))
			al = *(*int32)(unsafe.Add(a, uint32(ak)+216))
			m.StepsLeft = b - 1
			am = m.T0[al].(func(*base.Module, int32) int32)(m, C)
			a = m.M
			b = m.StepsLeft
			D = am
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+328)) = 4503599627370496
			D = -1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+340)) = D
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return l0
}
func Fn10531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aN, f, aO, V, p, aP, q, W, aQ, h, x, g, aR, aS, aT int32
	var y, X, aU, z, A, Y, Z, aa, ab, ac, ad, B, i, C, ae, aV int32
	var D, E, af, ag, j, r, ah, s, aW, F, ai, l, aj, t, aX, G int32
	var ak, aY, H, al, u, aZ, am, an, ao, ap, a0, e, aq, ar, I, k int32
	var as, at, d, au, a1, a2, av, J, aw, ax, K, ay, n, L, az, N int32
	var O, aA, a3, a4, aB, aC, aD, a5, a6, a7, aE, aF, aG, aH, a8, a9 int32
	var c, P, Q, aI, R, S, v, aJ, T, ba, bb, w, aK, aL, aM, o int32
	var bc, bd int32
	_ = aV
	U = 0
	aN = m.G0
	f = aN - 32
	m.G0 = f
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U < aO {
		o = l2
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	p = base.I32_extend16_s(V)
	if V&17 != 0 {
		q = 0
		goto e
	}
	if p&2 != 0 {
		q = l1 + 6
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aP
e:
	W = -2
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p < 0 {
		goto o
	}
	h = p >> 5
p:
	if h <= 0 {
		j = W
		goto b
	}
	x = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(g) <= 255 {
		goto r
	}
	if uint32(g) < 8206 {
		goto f
	}
	if uint32(g) <= 12336 {
		goto s
	}
	if 264 < uint32((g+706)&65535) {
		goto f
	}
	y = base.B2i32(uint32((g+443)&65535) < 65275)
g:
	if y != 0 {
		j = W
		goto b
	}
f:
	X = x + 2
	if uint32(X) < uint32(q+h<<1) {
		x = X
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p&2 != 0 {
		goto t
	}
	z = aU
u:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if A == 48 {
		goto v
	}
	if 8 < uint32((A-49)&65535) {
		j = -1
		goto b
	}
	aa = A - 48
	if h == 1 {
		j = aa
		goto b
	}
	ab = 0
	ac = aa
w:
	ad = ab
	B = z + 2
	i = ac
	C = h - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto y
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if 9 < uint32((ae-48)&65535) {
		goto z
	}
	aV = base.B2i32(214748363 < i)
	if 214748363 < i {
		goto A
	}
	D = i*10 + ae - 48
B:
	if 214748363 < i {
		goto C
	}
	E = ad
D:
	af = C - 1
	if af != 0 {
		ad = E
		B = B + 2
		i = D
		C = af
		goto x
	}
	if E&255 != 0 {
		goto E
	}
	ag = D
F:
	j = ag
b:
	r = j
h:
	if -1 <= r {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	o = l2
d:
	if o == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = f + 32
	m.StepsLeft = b
	return
o:
	h = aQ
	goto p
r:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[134]))))
	y = aR & 1
	goto g
s:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+-8192)>>5))+uint32(_consts[135]))))
	aT = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[136])))
	y = int32(uint32(aT)>>(uint(g)%32)) & 1
	goto g
t:
	z = l1 + 6
	goto u
v:
	Y = 1
	Z = 0
	if h != Y {
		ab = Y
		ac = Z
		goto w
	}
	j = Z
	goto b
y:
	r = -1
	goto h
z:
	r = -1
	goto h
A:
	D = i
	goto B
C:
	E = 1
	goto D
E:
	ag = -2
	goto F
G:
	ah = U
	s = l2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	ai = base.I32_extend16_s(F)
	if ai < 0 {
		goto I
	}
	l = ai >> 5
J:
	aj = 0
	if aj < l {
		goto K
	}
	t = aj
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F&2 != 0 {
		goto M
	}
	G = aX
N:
	ak = G + l>>31&l<<1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	al = base.I32_extend16_s(H)
	if al < 0 {
		goto O
	}
	u = al >> 5
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if H&2 != 0 {
		goto Q
	}
	am = aZ
R:
	an = 1
	ao = H & an
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = ah
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto S
	}
	I = 0
T:
	k = ap + I<<4
	as = I
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	d = as + at
	au = k + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	switch a1 - at {
	case 0:
		goto j
	default:
		k = au
		as = d
		goto U
	case 4:
		goto V
	}
W:
	o = s
	goto d
I:
	l = aW
	goto J
K:
	t = l
	goto L
M:
	G = l1 + 6
	goto N
O:
	u = aY
	goto P
Q:
	am = l0 + 126
	goto R
j:
	goto W
X:
	if base.B2i32(l2 == 0)|s != 0 {
		aF = s
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	m.StepsLeft = b - 1
	aE = m.T0[a7].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		aF = aE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto i
S:
	aq = *(*int32)(unsafe.Add(a, uint32(ap+e<<4)+12))
	if e < aq {
		goto Y
	}
	ar = e
Z:
	I = ar
	goto T
Y:
	ar = aq
	goto Z
V:
	if base.B2i32(d-1 < -1)|base.B2i32(0 < a0) != 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if a2 == 8 {
		goto aa
	}
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(k+42))))
	if r != a5 {
		e = d
		goto a
	}
c:
	goto X
aa:
	if F&an != 0 {
		goto ab
	}
	if ao != 0 {
		e = d
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(k+40))))
	J = *(*int32)(unsafe.Add(a, uint32(k+36)))
	if J < u {
		goto ac
	}
	aw = u
ad:
	ax = 0
	if ax <= J {
		goto ae
	}
	K = ax
af:
	ay = u - K
	if av < ay {
		goto ag
	}
	n = ay
ah:
	if G == 0 {
		goto ai
	}
	if n < t {
		goto aj
	}
	L = t
ak:
	if L <= 0 {
		goto l
	}
	az = am + K<<1
	if az == ak {
		goto l
	}
	N = ak
	O = az
	aA = L + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if a3 != a4 {
		e = d
		goto a
	}
	aB = 2
	aC = 1
	aD = aA - aC
	if aC < aD {
		N = N + aB
		O = O + aB
		aA = aD
		goto al
	}
l:
	if n != t {
		e = d
		goto a
	}
	goto c
ab:
	if ao == 0 {
		e = d
		goto a
	}
	goto c
ac:
	aw = J
	goto ad
ae:
	K = aw
	goto af
ag:
	n = av
	goto ah
ai:
	if n != 0 {
		e = d
		goto a
	}
	goto c
aj:
	L = n
	goto ak
k:
	m.StepsLeft = b - 1
	Fn10525(m, l0, d, aF, l3)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if aG == 0 {
		goto am
	}
	aK = aG
an:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL
	aM = 0
	m.StepsLeft = b - 1
	Fn8594(m, f+28, aK, f+16, f+12, aM, l3)
	a = m.M
	b = m.StepsLeft
	ah = d
	s = aM
	goto H
am:
	aH = 0
	a8 = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a9 <= aH {
		goto ao
	}
ap:
	w = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = w
	aK = w
	goto an
ao:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	P = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	Q = P * 12
	if Q == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	R = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		goto as
	}
	S = R
at:
	v = S
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 0
	aJ = v + 12
	if uint32(aJ) < uint32(Q+S) {
		v = aJ
		goto au
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(P), float32(0.5)))
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T < bb {
		goto n
	}
	w = c
	goto m
aq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	w = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto ap
as:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto n
ar:
	aI = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	S = aI
	goto at
}
func Fn10578(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, t, u, h, v, w, j, f, x, y, z, k, A, l int32
	var B, n, C, D, i, E, F, g, G, H, I, o, J, p, K, q int32
	var L int32
	var d, e int64
	_, _, _, _ = v, x, E, G
	r = m.G0
	b = r - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	if s == 0 {
		*(*int32)(unsafe.Add(a, _consts[128])) = 1363
		*(*int32)(unsafe.Add(a, _consts[138])) = 1
		*(*int32)(unsafe.Add(a, _consts[139])) = 1364
		t = 2
		*(*uint16)(unsafe.Add(a, _consts[140])) = uint16(t)
		u = 25958020
		h = 25837860
		*(*int32)(unsafe.Add(a, _consts[141])) = h
		v = 25958016
		*(*int32)(unsafe.Add(a, _consts[142])) = 25906288
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25906428
		w = 104
		*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(w)
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		j = 4
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
		f = 0
		m.StepsLeft = c - 1
		x = Fn8750(m, u, b+16, f)
		a = m.M
		c = m.StepsLeft
		d = 0
		*(*int64)(unsafe.Add(a, _consts[143])) = d
		*(*int32)(unsafe.Add(a, _consts[142])) = 25903012
		*(*int64)(unsafe.Add(a, _consts[144])) = d
		*(*int64)(unsafe.Add(a, _consts[145])) = d
		*(*int64)(unsafe.Add(a, _consts[146])) = d
		*(*int64)(unsafe.Add(a, _consts[147])) = d
		*(*int32)(unsafe.Add(a, _consts[148])) = 3600000
		*(*int64)(unsafe.Add(a, _consts[149])) = 4294967297
		*(*int64)(unsafe.Add(a, _consts[150])) = d
		*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(f)
		*(*uint16)(unsafe.Add(a, _consts[152])) = uint16(f)
		*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		if y&j == f {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(b)+32))
			k = z - 4
			A = *(*int32)(unsafe.Add(a, uint32(k)))
			l = A - 1
			*(*int32)(unsafe.Add(a, uint32(k))) = l
			if l != 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(b)+32))
				n = B - 4
				if n == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, n)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25906428
		C = 2
		*(*uint16)(unsafe.Add(a, _consts[154])) = uint16(C)
		D = 25957884
		i = 25837860
		*(*int32)(unsafe.Add(a, _consts[155])) = i
		E = 25957880
		*(*int32)(unsafe.Add(a, _consts[156])) = 25906288
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25906352
		F = 360
		*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(F)
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 12
		g = 0
		m.StepsLeft = c - 1
		G = Fn8750(m, D, b+16, g)
		a = m.M
		c = m.StepsLeft
		e = 0
		*(*int64)(unsafe.Add(a, _consts[157])) = e
		*(*int32)(unsafe.Add(a, _consts[156])) = 25903012
		*(*int64)(unsafe.Add(a, _consts[158])) = e
		*(*int64)(unsafe.Add(a, _consts[159])) = e
		*(*int64)(unsafe.Add(a, _consts[160])) = e
		*(*int64)(unsafe.Add(a, _consts[161])) = e
		*(*int32)(unsafe.Add(a, _consts[162])) = 3600000
		*(*int64)(unsafe.Add(a, _consts[163])) = 4294967297
		*(*int64)(unsafe.Add(a, _consts[164])) = e
		*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(g)
		*(*uint16)(unsafe.Add(a, _consts[166])) = uint16(g)
		*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		if H&4 == g {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(b)+32))
			o = I - 4
			J = *(*int32)(unsafe.Add(a, uint32(o)))
			p = J - 1
			*(*int32)(unsafe.Add(a, uint32(o))) = p
			if p != 0 {
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(b)+32))
				q = K - 4
				if q == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, q)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25906352
		L = 1
		*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(L)
	} else {
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return 25957880
}
func Fn10881(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, e, f, h, r, A, i, B, al, C, s, t, d, D, j, E int32
	var am, F, an, k, ao, ap, G, aq, ar, H, I, J, K, L, as, N int32
	var O, P, l, n, Q, R, u, S, T, g, U, at, V, W, X, Y int32
	var o, Z, v, aa, au, av, aw, ab, w, ac, ad, x, ax, ae, y, p int32
	var af, ay, az, ag, z, ah, ai, q, aj, ak int32
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if f < e {
		goto b
	}
	N = c
	O = e
	P = f
c:
	l = base.I32_extend16_s(N)
	n = base.I32_extend16_s(O)
	Q = l + n
	R = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	u = base.I32_extend16_s(P)
	S = R + u
	if S < Q {
		goto d
	}
	T = S
e:
	if T-n < 128 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = e - f
	if 128 < h+c {
		goto g
	}
	if 0 < c {
		goto h
	}
	H = c
	I = e
i:
	J = h << 2
	if J != 0 {
		goto j
	}
k:
	K = I - h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(K)
	L = H + h
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(L)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	N = L
	O = K
	P = as
	goto c
h:
	if c&3 == 0 {
		goto l
	}
	r = 2
	A = c & 3
	i = l0 + c<<(uint(r)%32)
	B = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i+(e<<(uint(r)%32)-f<<(uint(r)%32))))) = al
	C = B - 1
	if C != 0 {
		i = i - 4
		B = C
		goto m
	}
	s = c - A
n:
	if 4 <= uint32(c) {
		goto o
	}
p:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	H = ar
	I = aq
	goto i
l:
	s = c
	goto n
o:
	t = 2
	d = s<<(uint(t)%32) + l0 - 12
	D = s + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = d + (e<<(uint(t)%32) - f<<(uint(t)%32))
	E = 12
	am = *(*int32)(unsafe.Add(a, uint32(d+E)))
	*(*int32)(unsafe.Add(a, uint32(j+E))) = am
	F = 8
	an = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(j+F))) = an
	k = 4
	ao = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(j+k))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	G = D - k
	if k < G {
		d = d - 16
		D = G
		goto q
	}
	goto p
j:
	base.MemoryFill(m, l0+4, int32(0), J)
	goto k
d:
	T = Q
	goto e
f:
	g = u - n
	if l < g {
		goto r
	}
	V = R
s:
	if base.I32_extend16_s(V) <= 0 {
		q = g
		goto a
	}
	W = 2
	X = l0 + (u<<(uint(W)%32) - n<<(uint(W)%32))
	Y = 0
	o = 4
	Z = Y
	v = Y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = o + X
	au = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	av = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if g+v < av {
		goto u
	}
	ab = 0
v:
	w = au + (ab + Z)
	*(*int32)(unsafe.Add(a, uint32(aa))) = w & 268435455
	ac = int32(uint32(w) >> 28)
	ad = o + 4
	x = v + 1
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if x < ax {
		o = ad
		Z = ac
		v = x
		goto t
	}
	ae = g + x
	if uint32(w) < 268435456 {
		q = ae
		goto a
	}
	y = ae
	p = ad + X
	af = ac
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if y < ay {
		goto x
	}
	ag = 0
y:
	z = ag + af
	ah = 268435455
	*(*int32)(unsafe.Add(a, uint32(p))) = z & ah
	ai = y + 1
	if uint32(ah) < uint32(z) {
		y = ai
		p = p + 4
		af = int32(uint32(z) >> 28)
		goto w
	}
	q = ai
a:
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if aj < q {
		goto z
	}
	ak = aj
A:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ak)
	m.StepsLeft = b
	return
r:
	U = (g - l) << 2
	if U != 0 {
		goto B
	}
C:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	V = at
	goto s
B:
	base.MemoryFill(m, l0+l<<2+4, int32(0), U)
	goto C
u:
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aw
	goto v
x:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = az
	goto y
z:
	ak = q
	goto A
}
func Fn11122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, af, o, ag, ah, f, G, ai, aj, ak, d, al, am, H int32
	var I, j, h, e, k, an, l, ao, n, ap, p, aq, q, J, r, y int32
	var K, L, s, z, ar, A, t, B, C, i, N, as, O, at, P, D int32
	var Q, R, S, T, U, au, av, V, W, u, X, Y, aw, ax, ay, az int32
	var Z, aA, aB, aC, aa, aD, aE, g, aF, E, ab, v, w, aG, aH, ac int32
	var aI, F, aJ, x, aK int32
	_ = ar
	ad = m.G0
	c = ad - 96
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn3183(m, ae+240, af)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	I = d + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	j = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(j)+532))
	e = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(h) < uint32(e) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G0
	x = aJ - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	m.StepsLeft = b - 1
	aK = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = aK
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+73)) = uint8(ah)
	goto b
a:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 20 <= uint32(G) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	ak = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn2623(m, l0, ai, aj, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+73)) = uint8(am)
	goto a
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(N) <= uint32(i) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	O = as + i
	at = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	P = *(*int32)(unsafe.Add(a, uint32(at+i<<2)))
	m.StepsLeft = b - 1
	D = Fn3281(m, l0+24, i, f, P, f-P, l0+l7)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto m
	}
	T = 1073741823
	if uint32(D-T) < 3221225472 {
		u = T
		goto d
	}
	U = 1073741823
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	V = av + D
	if uint32(U) <= uint32(V) {
		goto n
	}
	W = V
o:
	u = W
d:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	X = c + 85
	m.StepsLeft = b - 1
	Fn11121(m, X, 8406691, c - -64, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	Y = c + 74
	m.StepsLeft = b - 1
	Fn11121(m, Y, 8406691, c+48, 10, 11)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l6)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	m.StepsLeft = b - 1
	az = Fn1116(m, d, ay, ax, O, u, aw, c+32)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab != 0 {
		goto q
	}
	F = E
r:
	if F != I {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, p, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, n, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, l, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(k+h<<2)))
	if uint32(an) <= uint32(f) {
		goto y
	}
	q = H
z:
	J = e - 2
	if uint32(J) <= uint32(q) {
		goto A
	}
	r = q
	y = J
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = int32(uint32(y-r)>>(uint(K)%32)) + r
	s = L + K
	if uint32(e) <= uint32(s) {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+s<<2)))
	ar = base.B2i32(uint32(f) < uint32(z))
	if uint32(f) < uint32(z) {
		goto C
	}
	A = y
D:
	if uint32(f) < uint32(z) {
		goto E
	}
	t = s
F:
	if uint32(t) < uint32(A) {
		r = t
		y = A
		goto B
	}
	B = t
G:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = B
	C = B
e:
	i = C
	goto c
y:
	l = h + 1
	if uint32(e) <= uint32(l) {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(f) < uint32(ao) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = l
	n = h + 2
	if uint32(e) <= uint32(n) {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(f) < uint32(ap) {
		C = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = n
	p = h + 3
	if uint32(e) <= uint32(p) {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k+p<<2)))
	if uint32(f) < uint32(aq) {
		C = n
		goto e
	}
	q = p
	goto z
H:
	i = h
	goto c
A:
	B = q
	goto G
C:
	A = L
	goto D
E:
	t = r
	goto F
m:
	Q = 1073741823
	R = D + 1
	if uint32(Q) <= uint32(R) {
		goto I
	}
	S = R
J:
	u = S
	goto d
I:
	S = Q
	goto J
n:
	W = U
	goto o
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 20 <= uint32(Z) {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	aB = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	aC = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	aa = 16
	aD = 0
	aE = m.G0
	g = aE - aa
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c + aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aD)
	m.StepsLeft = b - 1
	Fn2771(m, l0, d, g+4, aB, g+12)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if !(3 <= uint32(aF)) {
		m.G0 = g + 16
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if w != 0 {
		goto L
	}
M:
	ac = v + 4
	if uint32(ac) < uint32(E+ab<<2) {
		v = ac
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	F = aI
	goto r
L:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	if aG&1 != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto O
s:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto t
}
