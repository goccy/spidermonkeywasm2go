//go:build !arm64 && !amd64

package p121

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p120"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn89(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, f, e, E, o, p, g, h, F, q, G, H, r, s int32
	var t, d, u, i, j, v, w, x, k, l, I, y, J, K, z, n int32
	var A, L, N, O, P int32
	var B int64
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = D - f
	if uint32(e) < uint32(l1) {
		goto b
	}
	if uint32(e) <= uint32(l1) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(E-f) {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = G - H
	s = r << 1
	if uint32(l1) < uint32(s) {
		goto e
	}
	t = l1
f:
	if 1073741823 <= uint32(r) {
		goto g
	}
	d = t
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	if d != 0 {
		goto i
	}
	j = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + j
	v = e + j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	w = l1 - e
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = w
	l = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + x
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = K - z
	A = J - n
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	m.StepsLeft = b - 1
	Fn161(m, l0, c)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	o = l1 - e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o
	h = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + o
		goto a
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	q = 1
	g = g - q
	h = h + q
	goto o
d:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = s
	goto f
g:
	d = 2147483647
	goto h
i:
	u = 0
	m.StepsLeft = b - 1
	i = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if i|base.B2i32(d == u) != u {
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		j = i
		goto j
	}
	m.StepsLeft = b - 1
	Fn10870(m, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(I)
	y = 1
	k = k - y
	l = l + y
	goto k
m:
	base.MemoryCopy(m, A, z, n)
	goto n
}
func Fn96(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, u, aN, E, aO, aw, aP, ax, Q, R, v, S, aQ, w, aR, F int32
	var aS, d, e, aT, T, U, aU, aV, aW, V, aX, x, aY, G, aZ, f int32
	var g, a0, W, X, a1, a2, a3, Y, a4, y, a5, H, a6, h, i, a7 int32
	var Z, aa, a8, a9, ba, ab, bb, z, bc, I, bd, j, k, be, ac, ad int32
	var bf, bg, bh, ae, bi, A, bj, J, bk, l, n, bl, af, ag, bm, bn int32
	var bo, ah, bp, B, bq, K, br, o, p, bs, ai, aj, bt, bu, bv, ak int32
	var bw, C, bx, L, by, q, r, bz, al, am, bA, bB, bC, ay, N, bD int32
	var az, an, bE, bF, D, bG, O, bH, s, t, bI, ao, ap, bJ, bK, bL int32
	var bM, c, aA, bN, aB, bO, aq, aC, bP, ar, P, bQ, bR, as, aD, aE int32
	var at, au, aF, aG, aH, av, aI, aJ, aK, bS, aL int32
	_, _, _, _, _, _, _, _, _, _, _ = aO, aR, aY, a5, bc, bj, bq, bx, bE, bG, bR
	aM = m.G0
	u = aM - 16
	m.G0 = u
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	aO = base.B2i32(E < 0)
	if E < 0 {
		goto j
	}
	aw = E
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E < 0 {
		goto l
	}
	ax = l0
m:
	Q = ax
	R = aw
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto o
	}
	m.G0 = u + 16
	m.StepsLeft = b
	return
j:
	aw = aN
	goto k
l:
	ax = aP
	goto m
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch v - 8 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto b
	case 4:
		goto s
	case 5:
		goto t
	default:
	}
	if v != 92 {
		goto u
	}
	V = 8539786
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	aY = base.B2i32(x < 0)
	if x < 0 {
		goto v
	}
	G = 10
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x < 0 {
		goto x
	}
	f = x
y:
	m.StepsLeft = b - 1
	g = Fn1018(m, V)
	a = m.M
	b = m.StepsLeft
	if uint32(G-f) < uint32(g) {
		goto z
	}
	if g != 0 {
		goto A
	}
a:
	aL = 1
	Q = Q + aL
	R = R - aL
	goto n
b:
	if uint32(v) <= 31 {
		goto B
	}
	bM = base.I32_extend8_s(v)
	c = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if 0 <= c {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = bO & 2147483647
	aC = aq - 1
	if aB != aC {
		goto D
	}
	if 2147483639 <= uint32(aq) {
		goto E
	}
	ar = aq
	P = aC
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = base.B2i32(c < 0)
	if c < 0 {
		goto G
	}
	as = 10
H:
	aD = as << 1
	if uint32(aD) < uint32(ar) {
		goto I
	}
	aE = aD
J:
	if 1073741811 < uint32(as) {
		goto K
	}
	at = aE&2147483640 + 8
L:
	m.StepsLeft = b - 1
	au = Fn909(m, at)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P != 0 {
		goto M
	}
N:
	if c < 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at | -2147483648
	aH = au
	av = P
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = av + 1
	aI = aH
	aJ = av
R:
	aK = aI + aJ
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(aK)+1)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bM)
	goto a
s:
	ak = 8498136
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	bx = base.B2i32(C < 0)
	if C < 0 {
		goto S
	}
	L = 10
T:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C < 0 {
		goto U
	}
	q = C
V:
	m.StepsLeft = b - 1
	r = Fn1018(m, ak)
	a = m.M
	b = m.StepsLeft
	if uint32(L-q) < uint32(r) {
		goto W
	}
	if r != 0 {
		goto X
	}
c:
	goto a
p:
	ah = 8535695
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	bq = base.B2i32(B < 0)
	if B < 0 {
		goto Y
	}
	K = 10
Z:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B < 0 {
		goto aa
	}
	o = B
ab:
	m.StepsLeft = b - 1
	p = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	if uint32(K-o) < uint32(p) {
		goto ac
	}
	if p != 0 {
		goto ad
	}
d:
	goto a
q:
	ae = 8430647
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	bj = base.B2i32(A < 0)
	if A < 0 {
		goto ae
	}
	J = 10
af:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A < 0 {
		goto ag
	}
	l = A
ah:
	m.StepsLeft = b - 1
	n = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	if uint32(J-l) < uint32(n) {
		goto ai
	}
	if n != 0 {
		goto aj
	}
e:
	goto a
t:
	ab = 8465210
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	bc = base.B2i32(z < 0)
	if z < 0 {
		goto ak
	}
	I = 10
al:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z < 0 {
		goto am
	}
	j = z
an:
	m.StepsLeft = b - 1
	k = Fn1018(m, ab)
	a = m.M
	b = m.StepsLeft
	if uint32(I-j) < uint32(k) {
		goto ao
	}
	if k != 0 {
		goto ap
	}
f:
	goto a
r:
	Y = 8477507
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	a5 = base.B2i32(y < 0)
	if y < 0 {
		goto aq
	}
	H = 10
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y < 0 {
		goto as
	}
	h = y
at:
	m.StepsLeft = b - 1
	i = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	if uint32(H-h) < uint32(i) {
		goto au
	}
	if i != 0 {
		goto av
	}
g:
	goto a
u:
	if v != 34 {
		goto b
	}
	S = 8627929
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	aR = base.B2i32(w < 0)
	if w < 0 {
		goto aw
	}
	F = 10
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w < 0 {
		goto ay
	}
	d = w
az:
	m.StepsLeft = b - 1
	e = Fn1018(m, S)
	a = m.M
	b = m.StepsLeft
	if uint32(F-d) < uint32(e) {
		goto aA
	}
	if e != 0 {
		goto aB
	}
h:
	goto a
aw:
	F = aQ&2147483647 - 1
	goto ax
ay:
	d = aS
	goto az
aA:
	m.StepsLeft = b - 1
	Fn613(m, l1, F, e+d-F, d, d, e, S)
	a = m.M
	b = m.StepsLeft
	goto h
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < 0 {
		goto aC
	}
	T = l1
aD:
	if e != 0 {
		goto aE
	}
aF:
	U = e + d
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if aU < 0 {
		goto aG
	}
	aV = U & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(aV)
aH:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(U+T))) = uint8(aW)
	goto h
aC:
	T = aT
	goto aD
aE:
	base.MemoryCopy(m, T+d, S, e)
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	goto aH
v:
	G = aX&2147483647 - 1
	goto w
x:
	f = aZ
	goto y
z:
	m.StepsLeft = b - 1
	Fn613(m, l1, G, g+f-G, f, f, g, V)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x < 0 {
		goto aI
	}
	W = l1
aJ:
	if g != 0 {
		goto aK
	}
aL:
	X = g + f
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if a1 < 0 {
		goto aM
	}
	a2 = X & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(a2)
aN:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+W))) = uint8(a3)
	goto a
aI:
	W = a0
	goto aJ
aK:
	base.MemoryCopy(m, W+f, V, g)
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	goto aN
aq:
	H = a4&2147483647 - 1
	goto ar
as:
	h = a6
	goto at
au:
	m.StepsLeft = b - 1
	Fn613(m, l1, H, i+h-H, h, h, i, Y)
	a = m.M
	b = m.StepsLeft
	goto g
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y < 0 {
		goto aO
	}
	Z = l1
aP:
	if i != 0 {
		goto aQ
	}
aR:
	aa = i + h
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if a8 < 0 {
		goto aS
	}
	a9 = aa & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(a9)
aT:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+Z))) = uint8(ba)
	goto g
aO:
	Z = a7
	goto aP
aQ:
	base.MemoryCopy(m, Z+h, Y, i)
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa
	goto aT
ak:
	I = bb&2147483647 - 1
	goto al
am:
	j = bd
	goto an
ao:
	m.StepsLeft = b - 1
	Fn613(m, l1, I, k+j-I, j, j, k, ab)
	a = m.M
	b = m.StepsLeft
	goto f
ap:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < 0 {
		goto aU
	}
	ac = l1
aV:
	if k != 0 {
		goto aW
	}
aX:
	ad = k + j
	bf = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if bf < 0 {
		goto aY
	}
	bg = ad & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(bg)
aZ:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ac))) = uint8(bh)
	goto f
aU:
	ac = be
	goto aV
aW:
	base.MemoryCopy(m, ac+j, ab, k)
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	goto aZ
ae:
	J = bi&2147483647 - 1
	goto af
ag:
	l = bk
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn613(m, l1, J, n+l-J, l, l, n, ae)
	a = m.M
	b = m.StepsLeft
	goto e
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A < 0 {
		goto a0
	}
	af = l1
a1:
	if n != 0 {
		goto a2
	}
a3:
	ag = n + l
	bm = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if bm < 0 {
		goto a4
	}
	bn = ag & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(bn)
a5:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+af))) = uint8(bo)
	goto e
a0:
	af = bl
	goto a1
a2:
	base.MemoryCopy(m, af+l, ae, n)
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ag
	goto a5
Y:
	K = bp&2147483647 - 1
	goto Z
aa:
	o = br
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn613(m, l1, K, p+o-K, o, o, p, ah)
	a = m.M
	b = m.StepsLeft
	goto d
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B < 0 {
		goto a6
	}
	ai = l1
a7:
	if p != 0 {
		goto a8
	}
a9:
	aj = p + o
	bt = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if bt < 0 {
		goto ba
	}
	bu = aj & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(bu)
bb:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+ai))) = uint8(bv)
	goto d
a6:
	ai = bs
	goto a7
a8:
	base.MemoryCopy(m, ai+o, ah, p)
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	goto bb
S:
	L = bw&2147483647 - 1
	goto T
U:
	q = by
	goto V
W:
	m.StepsLeft = b - 1
	Fn613(m, l1, L, r+q-L, q, q, r, ak)
	a = m.M
	b = m.StepsLeft
	goto c
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < 0 {
		goto bc
	}
	al = l1
bd:
	if r != 0 {
		goto be
	}
bf:
	am = r + q
	bA = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if bA < 0 {
		goto bg
	}
	bB = am & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(bB)
bh:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(am+al))) = uint8(bC)
	goto c
bc:
	al = bz
	goto bd
be:
	base.MemoryCopy(m, al+q, ak, r)
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	goto bh
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	ay = 8
	N = u + ay
	bD = m.G0
	az = 16
	an = bD - az
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = u
	m.StepsLeft = b - 1
	bE = Fn996(m, N, ay, 8401501, u)
	a = m.M
	b = m.StepsLeft
	m.G0 = an + az
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	bG = base.B2i32(D < 0)
	if D < 0 {
		goto bi
	}
	O = 10
bj:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D < 0 {
		goto bk
	}
	s = D
bl:
	m.StepsLeft = b - 1
	t = Fn1018(m, N)
	a = m.M
	b = m.StepsLeft
	if uint32(O-s) < uint32(t) {
		goto bm
	}
	if t != 0 {
		goto bn
	}
i:
	goto a
bi:
	O = bF&2147483647 - 1
	goto bj
bk:
	s = bH
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn613(m, l1, O, t+s-O, s, s, t, N)
	a = m.M
	b = m.StepsLeft
	goto i
bn:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < 0 {
		goto bo
	}
	ao = l1
bp:
	if t != 0 {
		goto bq
	}
br:
	ap = t + s
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if bJ < 0 {
		goto bs
	}
	bK = ap & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(bK)
bt:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+ao))) = uint8(bL)
	goto i
bo:
	ao = bI
	goto bp
bq:
	base.MemoryCopy(m, ao+s, N, t)
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	goto bt
E:
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aA = 10
	if c == aA {
		ar = 11
		P = aA
		goto F
	}
	bN = (c + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(bN)
	aI = l1
	aJ = c
	goto R
D:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = bP
	av = aB
	goto Q
G:
	as = bQ&2147483647 - 1
	goto H
I:
	aE = ar
	goto J
K:
	at = 2147483640
	goto L
M:
	if c < 0 {
		goto bu
	}
	aG = l1
bv:
	base.MemoryCopy(m, au, aG, P)
	goto N
bu:
	aG = aF
	goto bv
O:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn98(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, f, d, p, q, r, i, j, k, s, e, g, l, h, t int32
	var n int32
	var u int64
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 | 1
	f = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8637672
	d = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == i {
		j = l0 + 40
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e = k
		g = j
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if uint32(k+s<<3) <= uint32(e) {
				break
			}
			u = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*int64)(unsafe.Add(a, uint32(g))) = u
			l = 8
			e = e + l
			g = g + l
			continue
			break
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 56
	t = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != b+24 {
		m.StepsLeft = c - 1
		Fn1062(m, n)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8637788
	m.G0 = b + 96
	m.StepsLeft = c
	return l0
}
func Fn113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, h, A, d, B, k, i, n, e, C, f, D, o, j, p, q int32
	var c, l, E, F, g, r, s, G, H, t, u, v, w, x, y int32
	_ = A
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
	A = base.B2i32(h < 0)
	if h < 0 {
		goto c
	}
	d = l0
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h < 0 {
		goto e
	}
	k = h
f:
	m.StepsLeft = a - 1
	i = Fn1018(m, l1)
	b = m.M
	a = m.StepsLeft
	if uint32(i) < uint32(k) {
		goto g
	}
	n = k
h:
	e = d + n
	C = m.G0
	f = C - 16
	m.G0 = f
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+15)) = uint8(D)
	o = f + 4
	j = l1 + i
	if l1 == j {
		goto a
	}
	p = j - l1
	if e-d < p {
		goto a
	}
	q = 1
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p+d-q == c {
		goto a
	}
	l = c - 1
	E = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	F = int32(*(*int8)(unsafe.Add(b, uint32(j-q))))
	if base.B2i32(E == F) == 0 {
		c = l
		goto b
	}
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = g + j
	if l1 != r-1 {
		goto j
	}
	t = c + g - 1
	u = c
k:
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(b, uint32(o))) = t
	v = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.G0 = f + 16
	w = v - d
	if v == e {
		goto l
	}
	x = w
m:
	if i != 0 {
		goto n
	}
	y = w
o:
	m.StepsLeft = a
	return y
c:
	d = z
	goto d
e:
	k = B
	goto f
g:
	n = i
	goto h
a:
	t = e
	u = e
	goto k
j:
	s = 2
	G = int32(*(*int8)(unsafe.Add(b, uint32(c+g-s))))
	H = int32(*(*int8)(unsafe.Add(b, uint32(r-s))))
	if G == H {
		g = g - 1
		goto i
	}
	c = l
	goto b
l:
	x = -1
	goto m
n:
	y = x
	goto o
}
func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var q, i, e, j, r, k, d, s, f, l, n, o, p, t int32
	var g, u, v int64
	var a, h float64
	q = m.G0
	i = 16
	e = q - i
	m.G0 = e
	if l1 != 0 {
		j = l2 + i
	} else {
		j = 8637704
	}
	m.StepsLeft = c - 1
	g = Fn104(m, l0, j, 2)
	b = m.M
	c = m.StepsLeft
	if base.B2i32(g == 0) == 0 {
		*(*int32)(unsafe.Add(b, uint32(e)+12)) = l2
		r = m.G0
		k = 16
		d = r - k
		m.G0 = d
		*(*int64)(unsafe.Add(b, uint32(d)+8)) = -523986010112
		s = m.G0
		f = s - k
		m.G0 = f
		a = base.F64_convert_i64_u(g)
		if base.I64_reinterpret_f64(a) != int64(-9223372036854775807-1) {
			l = 0
			if base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(a)&9223372036854775807))|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == l)|base.F64_ne(a, base.F64_trunc(a))) != 0 {
				n = 0
			} else {
				*(*int32)(unsafe.Add(b, uint32(f+12))) = base.I32_trunc_sat_f64_s(a)
				n = 1
			}
			o = n
		} else {
			o = 0
		}
		if o != 0 {
			u = int64(*(*uint32)(unsafe.Add(b, uint32(f)+12)))
			h = base.F64_reinterpret_i64(u | -541165879296)
		} else {
			if base.F64_eq(a, a) != 0 {
				h = a
			} else {
				h = math.Float64frombits(uint64(0x7ff8000000000000))
			}
		}
		*(*float64)(unsafe.Add(b, uint32(d+8))) = h
		p = 16
		m.G0 = f + p
		t = *(*int32)(unsafe.Add(b, uint32(e+12)))
		v = *(*int64)(unsafe.Add(b, uint32(d)+8))
		*(*int64)(unsafe.Add(b, uint32(t))) = v
		m.G0 = d + p
	} else {
	}
	m.G0 = e + 16
	m.StepsLeft = c
	return base.B2i32(g != 0)
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var h, i, j, k, l, n, o, p, q, r int64
	var b, s, A, c, t, B, d, u, C, e, v, w, D, f, x, E int32
	var g, y, F, z, G int32
	h = base.I64_extend_i32_s(l0)
	i = h<<3 + 21
	j = 33
	k = base.I64_div_s(i, j)
	l = h*365 + k + (i-k*j)>>63 + 226530
	if 1502 < l0 {
		if 2489 <= uint32(l0) {
			b = 39
		} else {
			b = 0
		}
		s = b + 19
		A = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[0])))
		if A < l0 {
			c = s
		} else {
			c = b
		}
		t = c + 10
		B = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[0])))
		if B < l0 {
			d = t
		} else {
			d = c
		}
		u = d + 5
		C = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[0])))
		if C < l0 {
			e = u
		} else {
			e = d
		}
		v = 2
		w = e + v
		D = *(*int32)(unsafe.Add(a, uint32(w<<(uint(v)%32))+uint32(_consts[0])))
		if D < l0 {
			f = w
		} else {
			f = e
		}
		x = f + 1
		E = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[0])))
		if E < l0 {
			g = x
		} else {
			g = f
		}
		y = g + 1
		F = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[0])))
		if F < l0 {
			z = y
		} else {
			z = g
		}
		G = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[0])))
		n = l - base.I64_extend_i32_u(base.B2i32(G == l0-1))
	} else {
		n = l
	}
	o = 255
	p = base.I64_extend_i32_u(l1) & o
	q = 31
	if uint32(l1&255) < 8 {
		r = p*q - q
	} else {
		r = p*30 - 24
	}
	return n + (base.I64_extend_i32_u(l2)&o + r) - 1
}
func Fn241(m *base.Module) {
	var n uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, q, e, r, d, f, g, s, h, i, j, t, k, l int32
	var u, v, w, x int32
	_, _, _ = s, t, x
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[1]))))
	if p != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = 25925644
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 15
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c
	q = m.G0
	e = q - 16
	m.G0 = e
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[1]))))
	d = r
b:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = d & 4
	g = d & 3
	switch g - 1 {
	case 0:
		goto f
	case 1, 2:
		goto g
	default:
	}
c:
	m.G0 = e + 16
	goto e
h:
	l = 0
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = l
	*(*uint8)(unsafe.Add(b, uint32(e)+12)) = uint8(base.B2i32(g == 2))
	u = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, c+8, e+8)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(e)+8))
	w = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(b, _consts[1])), base.Ui32(v)))
	if w&4 == l {
		goto c
	}
	x = base.AtomicNotify(m, int32(25925640), int32(0), int32(2147483647))
	goto c
g:
	k = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[1])), base.Ui32(d), base.Ui32(f|1)))
	if d != k {
		d = k
		goto b
	}
	goto h
f:
	if f != 0 {
		goto i
	}
	h = 1
	i = d | 4
	j = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[1])), base.Ui32(h), base.Ui32(i)))
	if j != h {
		d = j
		goto b
	}
	t = base.AtomicWait32(m, int32(25925640), int32(0), i, int64(-1))
	goto a
i:
	s = base.AtomicWait32(m, int32(25925640), int32(0), d, int64(-1))
	goto a
}
func Fn280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, g, e, h, q, c, r, s, t, u, v, i, w, x, y int32
	var j, k, l, d, z, A, B, C, D, E, F, G, H, f, n int32
	o = 0
	p = m.G0
	g = 16
	e = p - g
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 29
	h = 8
	q = m.G0
	c = q - g
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 25124589, 9)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	m.StepsLeft = b - 1
	v = Fn253(m, c+h, 25124598, 4, l0+h, 43)
	a = m.M
	b = m.StepsLeft
	i = 6
	m.StepsLeft = b - 1
	w = Fn253(m, v, 25124602, i, l0+20, 44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn253(m, w, 25124608, 11, l0, 45)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn253(m, x, 25124619, i, e+12, 46)
	a = m.M
	b = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	l = 1
	if k&l|base.B2i32(j != l) != 0 {
		f = j | k
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(y)))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		if z&128 == 0 {
			A = *(*int32)(unsafe.Add(a, uint32(d)))
			B = *(*int32)(unsafe.Add(a, uint32(d)+4))
			C = *(*int32)(unsafe.Add(a, uint32(B)+12))
			m.StepsLeft = b - 1
			D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 21519902, 2)
			a = m.M
			b = m.StepsLeft
			f = D
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(d)))
			F = *(*int32)(unsafe.Add(a, uint32(d)+4))
			G = *(*int32)(unsafe.Add(a, uint32(F)+12))
			m.StepsLeft = b - 1
			H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 21519899, 1)
			a = m.M
			b = m.StepsLeft
			f = H
		}
	}
	n = 16
	m.G0 = c + n
	m.G0 = e + n
	m.StepsLeft = b
	return f & 1
}
func Fn299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, n, g, o, p, q, r, s, t, u, H, I, v, h, w int32
	var x, y, z, A, J, i, B, C, D, K, j, L int32
	var d, e, E, k, f, l, F int64
	G = m.G0
	c = G - 32
	m.G0 = c
	n = 20
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 1000 <= uint64(d) {
		g = n
		e = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			o = c + 12 + g
			p = 4
			E = 10000
			k = base.I64_div_u_s(e, E)
			q = base.I32_wrap_i64(e - k*E)
			r = 65535
			s = 100
			t = base.I32_div_u_s(q&r, s)
			u = 1
			H = int32(*(*uint16)(unsafe.Add(b, uint32(t<<(uint(u)%32))+uint32(_consts[3]))))
			*(*uint16)(unsafe.Add(b, uint32(o-p))) = uint16(H)
			I = int32(*(*uint16)(unsafe.Add(b, uint32((q-t*s)&r<<(uint(u)%32))+uint32(_consts[3]))))
			*(*uint16)(unsafe.Add(b, uint32(o-2))) = uint16(I)
			v = g - p
			if 9999999 < uint64(e) {
				g = v
				e = k
				continue
			}
			break
			break
		}
		h = v
		f = k
	} else {
		h = n
		f = d
	}
	if 9 < uint64(f) {
		w = h - 2
		x = base.I32_wrap_i64(f)
		y = 65535
		z = 100
		A = base.I32_div_u_s(x&y, z)
		J = int32(*(*uint16)(unsafe.Add(b, uint32((x-A*z)&y<<1)+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(b, uint32(w+(c+12)))) = uint16(J)
		i = w
		l = base.I64_extend_i32_u(A)
	} else {
		i = h
		l = f
	}
	F = 0
	B = 0
	if base.B2i32(base.B2i32(d == F) == B)&base.B2i32(l == F) == B {
		C = 1
		D = i - C
		K = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(l)<<(uint(C)%32))+uint32(_consts[4]))))
		*(*uint8)(unsafe.Add(b, uint32(D+(c+12)))) = uint8(K)
		j = D
	} else {
		j = i
	}
	m.StepsLeft = a - 1
	L = Fn255(m, l1, 1, 0, c+12+j, 20-j)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return L
}
func Fn329(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var f, o, p, b, q, H, c, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, r, s, g, h, t, i, u, v, e, w int32
	var x, Y, Z, y, aa, ab, j, k, z, A, B, l, C, D, ac, E int32
	var F, n, G int32
	f = 0
	o = l1 << 1
	p = o & 2147483616
	if p == f {
		goto a
	}
	b = l0
	q = p
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	c = 128
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if base.B2i32(uint32(H) < uint32(c))&base.B2i32(uint32(I) < uint32(c))&base.B2i32(uint32(J) < uint32(c))&base.B2i32(uint32(K) < uint32(c))&base.B2i32(uint32(L) < uint32(c))&base.B2i32(uint32(N) < uint32(c))&base.B2i32(uint32(O) < uint32(c))&base.B2i32(uint32(P) < uint32(c))&base.B2i32(uint32(Q) < uint32(c))&base.B2i32(uint32(R) < uint32(c))&base.B2i32(uint32(S) < uint32(c))&base.B2i32(uint32(T) < uint32(c))&base.B2i32(uint32(U) < uint32(c))&base.B2i32(uint32(V) < uint32(c))&base.B2i32(uint32(W) < uint32(c))&base.B2i32(uint32(X) < uint32(c)) != 0 {
		goto d
	}
	m.StepsLeft = d
	return 0
a:
	g = o & 30
	if g != 0 {
		goto e
	}
	G = 1
f:
	m.StepsLeft = d
	return G
d:
	r = 32
	s = q - r
	if s != 0 {
		b = b + r
		q = s
		goto c
	}
	goto a
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0+l1&1073741808<<1))))
	if g == 2 {
		n = h
		goto b
	}
	t = 1
	i = int32(uint32(g-2) >> (uint(t) % 32))
	u = 3
	v = i & u
	if uint32(u) <= uint32(i-t) {
		goto g
	}
	z = h
	A = f
h:
	B = 1
	l = l1<<(uint(B)%32)&2147483616 + A<<(uint(B)%32) + l0 + 2
	C = z
	D = v
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	E = ac | C
	F = D - 1
	if F != 0 {
		l = l + 2
		C = E
		D = F
		goto i
	}
	n = E
b:
	G = base.B2i32(uint32(n&65535) < 128)
	goto f
g:
	e = l1<<1&2147483616 + l0 + 8
	w = h
	x = f
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e-2))))
	y = 4
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e-y))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e-6))))
	j = Y | (Z | (aa | (ab | w)))
	k = x + y
	if i&2147483644 != k {
		e = e + 8
		w = j
		x = k
		goto j
	}
	if v == 0 {
		n = j
		goto b
	}
	z = j
	A = k
	goto h
}
func Fn331(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, j, k, e, q, n, b, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, f, g, ar, as, Q, R int32
	var r, s, S, T, o, U, t, V, u, p, at, i, v, au, d, l int32
	var av, h int32
	var W, X, Y, Z int64
	aa = m.G0
	j = aa - 16
	m.G0 = j
	k = l0
	e = l1
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = e & -16
	if q != 0 {
		goto e
	}
f:
	R = e & 15
	if R != 0 {
		goto g
	}
	l = 1
b:
	m.G0 = j + 16
	m.StepsLeft = c
	return l
h:
	av = m.G0
	h = av - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	Z = 154618822656
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+8) | Z
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h+12) | Z
	m.StepsLeft = c - 1
	Fn197(m, 8389145, h+16, 21522108)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = 21522124
	au = m.G0
	d = au - 32
	m.G0 = d
	if uint32(i) <= uint32(e) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	X = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | X
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | X
	m.StepsLeft = c - 1
	Fn197(m, 8389200, d+16, v)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = 0
	if V&254 != 194 {
		l = u
		goto b
	}
	p = t + 1
	if p == e {
		l = u
		goto b
	}
	if uint32(e) <= uint32(p) {
		goto h
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(k+p))))
	if -64 <= at {
		l = u
		goto b
	}
	i = t + 2
	if uint32(i) <= uint32(e) {
		goto k
	}
	goto i
e:
	n = 0
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = k + n
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if base.B2i32(0 <= base.I32_extend8_s(ab|(ac|(ad|(ae|(af|(ag|(ah|(ai|(aj|(ak|(al|(am|(an|(ao|(ap|aq)))))))))))))))) == 0 {
		goto m
	}
	Q = n + 16
	if q != Q {
		n = Q
		goto l
	}
	goto f
m:
	w = j + 8
	x = 0
	y = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if y < x {
		f = y
		g = x
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if z < 0 {
		f = z
		g = 1
		goto a
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if A < 0 {
		f = A
		g = 2
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if B < 0 {
		f = B
		g = 3
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if C < 0 {
		f = C
		g = 4
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	if D < 0 {
		f = D
		g = 5
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	if E < 0 {
		f = E
		g = 6
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	if F < 0 {
		f = F
		g = 7
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	if G < 0 {
		f = G
		g = 8
		goto a
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	if H < 0 {
		f = H
		g = 9
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+10)))
	if I < 0 {
		f = I
		g = 10
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if J < 0 {
		f = J
		g = 11
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+12)))
	if K < 0 {
		f = K
		g = 12
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+13)))
	if L < 0 {
		f = L
		g = 13
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+14)))
	if N < 0 {
		f = N
		g = 14
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	P = O >> 31
	f = P & O
	g = P & 15
a:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(f)
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	t = ar + n
	V = as
	goto c
g:
	r = k + e&2147483632
	s = q
	S = R
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if T < 0 {
		t = s
		V = T
		goto c
	}
	o = 1
	U = S - o
	if U != 0 {
		r = r + o
		s = s + o
		S = U
		goto n
	}
	l = o
	goto b
k:
	k = k + i
	e = e - i
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	Y = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | Y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | Y
	m.StepsLeft = c - 1
	Fn197(m, 8389257, d+16, v)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.B2i32(uint32(i) <= uint32(e))|base.B2i32(uint32(e) < uint32(e)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	W = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | W
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | W
	m.StepsLeft = c - 1
	Fn197(m, 8389105, d+16, v)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, o, f, g, p, h, q, r, s, t, u, v, i, w int32
	var c, j, x, z, A, B, C, k, l, y int32
	d = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	switch n - 2 {
	case 0:
		goto a
	case 1:
		goto e
	default:
		c = d
		j = l0
	}
b:
	x = j + c<<4
	z = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if z != l1&255 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(x)+1)))
	if A == l2&255 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
g:
	switch n - 2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		k = l0
		l = 1
	}
c:
	if uint32(c) < uint32(l) {
		goto j
	}
	m.StepsLeft = a - 1
	Fn301(m, 21519933, 43, 22689104)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch o {
	case 0:
		goto a
	case 1:
		c = d
		j = e
		goto b
	default:
	}
	f = o
	g = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(uint32(f) >> 1)
	h = p + g
	q = e + h<<4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if r != l1&255 {
		t = l1
		u = r
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(q)+1)))
	if s != l2&255 {
		t = l2
		u = s
		goto d
	}
	i = h
l:
	w = f - p
	if 1 < uint32(w) {
		f = w
		g = i
		goto k
	}
	c = i
	j = e
	goto b
d:
	if uint32(t&255) < uint32(u) {
		goto m
	}
	v = h
n:
	i = v
	goto l
m:
	v = g
	goto n
f:
	m.StepsLeft = a
	return 0
h:
	k = 4
	l = 0
	goto c
i:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = C
	l = B
	goto c
j:
	y = 4
	m.StepsLeft = a
	return k + c<<(uint(y)%32) + y
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, B, f, C, h, d, D, g, j, E, q, F, e, k, r, G int32
	var s, l, n, H, b, t, I, o, u, v, w, J, i int32
	var x, y, z, A int64
	p = 0
	B = m.G0
	f = B - 16
	m.G0 = f
	if l2 == p {
		i = p
		goto a
	}
	C = m.G1
	h = l1
	d = l2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	m.StepsLeft = c - 1
	j = Fn921(m, 2, g+8, 1, g+4)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = F
e:
	m.G0 = g + 16
	if e == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	G = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(G)
	if e == 0 {
		goto g
	}
	if uint32(d) < uint32(e) {
		goto h
	}
	s = h + e
	l = d - e
i:
	if l != 0 {
		h = s
		d = l
		goto c
	}
	i = 0
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return i
b:
	A = *(*int64)(unsafe.Add(a, uint32(t)))
	if A&255 == 4 {
		i = 0
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 3 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	i = 1
	goto a
h:
	n = 25335892
	H = m.G0
	b = H - 32
	m.G0 = b
	if uint32(e) <= uint32(d) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	y = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+12) | y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+8) | y
	m.StepsLeft = c - 1
	Fn197(m, 8389200, b+16, n)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G1
	if j == 76 {
		goto m
	}
	q = j
n:
	*(*int32)(unsafe.Add(a, uint32(E+40))) = q
	e = -1
	goto e
m:
	q = 8
	goto n
f:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(k)
	r = *(*int32)(unsafe.Add(a, uint32(C+40)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	if r == 27 {
		s = h
		l = d
		goto i
	}
	t = f + 8
	goto b
g:
	t = 25335608
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	z = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+12) | z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+8) | z
	m.StepsLeft = c - 1
	Fn197(m, 8389257, b+16, n)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if base.B2i32(uint32(e) <= uint32(d))|base.B2i32(uint32(d) < uint32(d)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+12) | x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+8) | x
	m.StepsLeft = c - 1
	Fn197(m, 8389105, b+16, n)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = *(*int32)(unsafe.Add(a, uint32(o+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if J != 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	goto k
p:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, u)
	a = m.M
	c = m.StepsLeft
	goto q
r:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto s
}
func Fn611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, r, e, s, c, t, l, f, n, o, h, i, p, q, g int32
	var j, u, v, w int32
	_ = r
	if l1 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	r = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	e = 10
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < 0 {
		goto f
	}
	c = d
g:
	if uint32(l1) <= uint32(e-c) {
		goto h
	}
	f = l1 + c
	if 2147483639 <= uint32(f) {
		goto c
	}
	n = e << 1
	if uint32(n) < uint32(f) {
		goto i
	}
	o = n
j:
	if 1073741811 < uint32(e) {
		goto k
	}
	h = o&2147483640 + 8
l:
	m.StepsLeft = b - 1
	i = Fn909(m, h)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto m
	}
n:
	if d < 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h | -2147483648
	g = f
	j = i
q:
	if l1 != 0 {
		goto r
	}
s:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if u < 0 {
		goto t
	}
	v = g & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(v)
u:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(g+j))) = uint8(w)
	goto b
d:
	e = k&2147483647 - 1
	goto e
f:
	c = s
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k < 0 {
		goto v
	}
	l = l0
w:
	g = l1 + c
	j = l
	goto q
v:
	l = t
	goto w
i:
	o = f
	goto j
k:
	h = 2147483640
	goto l
m:
	if d < 0 {
		goto x
	}
	q = l0
y:
	base.MemoryCopy(m, i, q, c)
	goto n
x:
	q = p
	goto y
o:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto p
r:
	base.MemoryFill(m, c+j, int32(0), l1)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto u
}
func Fn615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, k, x, l, y, e, n, z, f, d, A, B, g, o, p int32
	var h, i, q, r, s, j, t, u, v, C int32
	_ = B
	w = l1
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if 0 <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = y & 2147483647
	n = e - 1
	if l != n {
		goto b
	}
	if 2147483639 <= uint32(e) {
		goto c
	}
	f = e
	d = n
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = base.B2i32(c < 0)
	if c < 0 {
		goto e
	}
	g = 10
f:
	o = g << 1
	if uint32(o) < uint32(f) {
		goto g
	}
	p = o
h:
	if 1073741811 < uint32(g) {
		goto i
	}
	h = p&2147483640 + 8
j:
	m.StepsLeft = b - 1
	i = Fn909(m, h)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto k
	}
l:
	if c < 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h | -2147483648
	s = i
	j = d
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	t = s
	u = j
p:
	v = t + u
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(w)
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = 10
	if c == k {
		f = 11
		d = k
		goto d
	}
	x = (c + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(x)
	t = l0
	u = c
	goto p
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = z
	j = l
	goto o
e:
	g = A&2147483647 - 1
	goto f
g:
	p = f
	goto h
i:
	h = 2147483640
	goto j
k:
	if c < 0 {
		goto q
	}
	r = l0
r:
	base.MemoryCopy(m, i, r, d)
	goto l
q:
	r = q
	goto r
m:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, t, N, u, v, w, x, O, g, h, d, P, Q, i, j int32
	var R, y, S, z, k, T, A, U, l, B, V, C, D, W, E, X int32
	var Y, Z, aa, F, G, n, e, o, ab, ac, p, q, ad, H, ae, I int32
	var r, af, J, ag, s, K, ah, f int32
	_, _ = S, ae
	L = m.G0
	c = L - 32
	m.G0 = c
	t = -1
	if l1 == t {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	w = 1
	x = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if base.B2i32(v&w == x)|base.B2i32(O != w) == x {
		goto g
	}
	if v&1 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(V)
	C = -1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = c + 20
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, D, W, c+19, E, c+12, c+24, c+32, E)
	a = m.M
	b = m.StepsLeft
	switch Z - 1 {
	case 0, 1:
		f = C
		goto a
	case 2:
		goto h
	default:
	}
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(F) <= uint32(c+24) {
		goto b
	}
	G = F - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	n = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = -1
	if n == o {
		s = o
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ab < 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ac = Fn1027(m, e)
	a = m.M
	b = m.StepsLeft
	p = ac
j:
	q = 0
	ad = base.B2i32(p == q)
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H == q {
		goto k
	}
	r = H
l:
	af = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if uint32(af-8) < uint32(r) {
		goto m
	}
n:
	if p == q {
		s = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn1028(m, e)
	a = m.M
	b = m.StepsLeft
	K = -1
o:
	if K != -1 {
		goto e
	}
	f = C
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if N != 0 {
		f = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(base.B2i32(u != -1))
	f = u
	goto a
b:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	f = l1
	goto a
g:
	g = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == g {
		l = g
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if P < 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Q = Fn1027(m, d)
	a = m.M
	b = m.StepsLeft
	i = Q
q:
	j = 0
	R = base.B2i32(i == j)
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == j {
		goto r
	}
	k = y
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(T-8) < uint32(k) {
		goto t
	}
u:
	if i == j {
		l = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn1028(m, d)
	a = m.M
	b = m.StepsLeft
	B = -1
v:
	if B == -1 {
		f = g
		goto a
	}
	goto b
d:
	B = l
	goto v
p:
	i = 0
	goto q
t:
	A = k - 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(h)
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U & -17
	if R == 0 {
		goto w
	}
x:
	l = h & 255
	goto d
r:
	m.StepsLeft = b - 1
	S = Fn980(m, d)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 0 {
		goto u
	}
	k = z
	goto s
w:
	m.StepsLeft = b - 1
	Fn1028(m, d)
	a = m.M
	b = m.StepsLeft
	goto x
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 25
	goto e
c:
	K = s
	goto o
i:
	p = 0
	goto j
m:
	J = r - 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(n)
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag & -17
	if ad == 0 {
		goto y
	}
z:
	s = n & 255
	goto c
k:
	m.StepsLeft = b - 1
	ae = Fn980(m, e)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 0 {
		goto n
	}
	r = I
	goto l
y:
	m.StepsLeft = b - 1
	Fn1028(m, e)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, w, R, x, y, z, A, S, f, c, B, T, i, U, j int32
	var V, W, X, k, l, Y, Z, aa, ab, ac, ad, C, n, h, o, ae int32
	var D, E, af, F, p, ag, G, H, ah, I, ai, aj, ak, al, J, K int32
	var q, e, r, am, an, s, t, ao, L, ap, N, u, aq, O, ar, v int32
	var P, as, g int32
	_, _ = ac, ap
	Q = m.G0
	d = Q - 32
	m.G0 = d
	w = -1
	if l1 == w {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	z = 1
	A = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if base.B2i32(y&z == A)|base.B2i32(S != z) == A {
		goto j
	}
	if y&1 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	G = -1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = d + 20
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, H, ah, d+16, I, d+12, d+24, d+32, I)
	a = m.M
	b = m.StepsLeft
	switch ak - 1 {
	case 0, 1:
		g = G
		goto a
	case 2:
		goto k
	default:
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(J) <= uint32(d+24) {
		goto b
	}
	K = J - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	q = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = -1
	if q == r {
		v = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if am < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	an = Fn1027(m, e)
	a = m.M
	b = m.StepsLeft
	s = an
m:
	t = 0
	ao = base.B2i32(s == t)
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L == t {
		goto n
	}
	u = L
o:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if uint32(aq-8) < uint32(u) {
		goto p
	}
q:
	if s == t {
		v = r
		goto c
	}
	m.StepsLeft = b - 1
	Fn1028(m, e)
	a = m.M
	b = m.StepsLeft
	P = -1
r:
	if P != -1 {
		goto d
	}
	g = G
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if R != 0 {
		g = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(base.B2i32(x != -1))
	g = x
	goto a
b:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	g = l1
	goto a
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = 0
	T = m.G0
	i = T - 16
	m.G0 = i
	U = m.G1
	j = U + 52
	V = *(*int32)(unsafe.Add(a, uint32(j)+92))
	W = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if W < B {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn1027(m, c)
	a = m.M
	b = m.StepsLeft
	k = X
t:
	l = 0
	Y = base.B2i32(k == l)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if Z <= l {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 0 {
		goto w
	}
	C = B
x:
	n = -1
	if base.B2i32(f == n)|C != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn963(m, i+12, f)
	a = m.M
	b = m.StepsLeft
	if h < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(ae+h-8) <= uint32(o) {
		goto y
	}
e:
	if Y == 0 {
		F = n
		goto f
	}
	p = n
g:
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = V
	m.G0 = i + 16
	if p == -1 {
		g = -1
		goto a
	}
	goto b
s:
	k = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn983(m, c)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	ac = Fn980(m, c)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = base.B2i32(ad == 0)
	goto x
f:
	m.StepsLeft = b - 1
	Fn1028(m, c)
	a = m.M
	b = m.StepsLeft
	p = F
	goto g
y:
	if uint32(f) <= 127 {
		goto z
	}
	E = o - h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, E, i+12, h)
h:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af & -17
	if k == l {
		p = f
		goto g
	}
	F = f
	goto f
z:
	D = o - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(f)
	goto h
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 25
	goto d
c:
	P = v
	goto r
l:
	s = 0
	goto m
p:
	O = u - 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ar & -17
	if ao == 0 {
		goto A
	}
B:
	v = q & 255
	goto c
n:
	m.StepsLeft = b - 1
	ap = Fn980(m, e)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N == 0 {
		goto q
	}
	u = N
	goto o
A:
	m.StepsLeft = b - 1
	Fn1028(m, e)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, A, g, B, r, C, D, i, E, e, F, G, j, s, H int32
	var I, k, l, J, K, t, L, N, u, O, d, P, Q, R, S, T int32
	var U, v, V, c, W, n, w, x, X, Y, Z, y, aa, ab int32
	var o int64
	var ac float64
	var p, q, h float32
	_ = I
	z = m.G0
	f = z - 16
	m.G0 = f
	if l0 != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	h = float32(0)
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
d:
	A = m.G1
	g = A + 40
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	C = base.AtomicLoad32_8u(m, int32(25946740), r)
	if C&1 != 0 {
		goto b
	}
	D = 25946740
	i = 0
	E = m.G0
	e = E - 32
	m.G0 = e
	F = base.AtomicLoad32_8u(m, D, i)
	if F == i {
		goto e
	}
	t = i
f:
	m.G0 = e + 32
	if t == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = L
	N = 25946740
	u = 0
	O = m.G0
	d = O - 48
	m.G0 = d
	P = 1
	base.AtomicStore32_8(m, N, u, P)
	m.StepsLeft = b - 1
	Q = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if Q == u {
		goto g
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
	v = f + 12
	V = m.G0
	c = V - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = o
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = base.I64_extend_i32_s(W - n)
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(w-n) <= o) != 0 {
		goto h
	}
	x = n + base.I32_wrap_i64(o)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = x
	m.StepsLeft = b - 1
	ac = Fn1057(m, c, 0, 1)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto j
	}
k:
	m.G0 = c + 128
	p = base.F32_demote_f64(ac)
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ab == l1 {
		h = p
		goto a
	}
	q = float32(0)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	h = q
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	G = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto n
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if j&2 != 0 {
		goto o
	}
	l = j
p:
	if l != 1 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	K = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto m
	}
	t = base.B2i32(l != 1)
	goto f
o:
	s = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = s | 4
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(H)
	m.StepsLeft = b - 1
	I = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if k&2 != 0 {
		s = k
		goto s
	}
	l = k
	goto p
q:
	J = 2
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(J)
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	S = 1
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(S)
	m.StepsLeft = b - 1
	T = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto u
	}
	if R&4 != 0 {
		goto v
	}
w:
	m.G0 = d + 48
	goto b
v:
	m.StepsLeft = b - 1
	U = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto t
	}
	goto w
h:
	x = w
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(v))) = X + (l0 + (Y - Z))
	goto k
x:
	if y != 68 {
		h = p
		goto a
	}
	q = p
	goto c
l:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aa == l1 {
		goto x
	}
	q = float32(0)
	goto c
}
func Fn863(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bQ, bR, Z, bS, t, bT, bU, aa, aY, bV, bW, ab, ac, bX, bY, aZ int32
	var bZ, b0, ad, b1, u, b2, b3, ae, a0, b4, b5, af, ag, b6, b7, a1 int32
	var a2, a3, a4, a5, J, b8, b9, a6, ah, a7, ca, a8, cb, c, cc, cd int32
	var ce, cf, cg, ch, a9, ai, e, ci, ba, v, cj, K, ck, aj, bb, cl int32
	var cm, cn, ak, bc, al, f, co, bd, w, cp, L, cq, am, be, cr, cs int32
	var ct, an, bf, ao, g, cu, bg, x, cv, N, cw, ap, bh, cx, cy, cz int32
	var aq, bi, ar, h, cA, bj, y, cB, O, cC, as, bk, cD, cE, cF, at int32
	var bl, au, i, cG, bm, z, cH, P, cI, av, bn, cJ, cK, cL, aw, bo int32
	var ax, j, cM, bp, A, cN, Q, cO, ay, bq, cP, cQ, cR, az, br, aA int32
	var k, cS, bs, B, cT, R, cU, aB, bt, cV, cW, cX, aC, bu, aD, l int32
	var cY, bv, C, cZ, S, c0, aE, bw, c1, c2, c3, aF, bx, aG, n, c4 int32
	var by, D, c5, T, c6, aH, bz, c7, c8, c9, aI, bA, aJ, o, da, bB int32
	var E, db, U, dc, aK, bC, dd, de, df, aL, bD, aM, p, dg, bE, F int32
	var dh, V, di, aN, bF, dj, dk, dl, aO, bG, aP, q, dm, bH, G, dn int32
	var W, do, aQ, bI, dp, dq, dr, aR, bJ, aS, r, ds, bK, H, dt, X int32
	var du, aT, bL, dv, dw, dx, aU, bM, aV, s, dy, bN, I, dz, Y, dA int32
	var aW, bO, dB, dC, dD, aX, dE, bP, dF, d, dG, dH, dI, dJ, dK, dL int32
	var dM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bW, b5, b8, cj, cp, cv, cB, cH, cN, cT, cZ, c5, db, dh, dn, dt
	_ = dz
	bQ = base.AtomicLoad32_8u(m, int32(25947012), int32(0))
	if bQ&1 != 0 {
		goto a
	}
	bR = 25947012
	Z = 0
	bS = m.G0
	t = bS - 32
	m.G0 = t
	bT = base.AtomicLoad32_8u(m, bR, Z)
	if bT == Z {
		goto d
	}
	aZ = Z
e:
	m.G0 = t + 32
	if aZ == 0 {
		goto a
	}
	bZ = base.AtomicLoad32_8u(m, int32(25947496), int32(0))
	if bZ&1 != 0 {
		goto b
	}
	b0 = 25947496
	ad = 0
	b1 = m.G0
	u = b1 - 32
	m.G0 = u
	b2 = base.AtomicLoad32_8u(m, b0, ad)
	if b2 == ad {
		goto f
	}
	a1 = ad
g:
	m.G0 = u + 32
	if a1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a2 == 0 {
		goto h
	}
	a4 = a2
i:
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a5 == 32 {
		goto j
	}
	a6 = a4
	ah = a5
k:
	*(*int32)(unsafe.Add(a, _consts[10])) = ah + 1
	a7 = a6 + ah<<2
	*(*int32)(unsafe.Add(a, uint32(a7+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = 190
l:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	ca = 25947496
	a8 = 0
	cb = m.G0
	c = cb - 48
	m.G0 = c
	cc = 1
	base.AtomicStore32_8(m, ca, a8, cc)
	m.StepsLeft = b - 1
	cd = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cd == a8 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, c+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dM = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b
	return dM
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, t+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	bU = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto o
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if aa&2 != 0 {
		goto p
	}
	ac = aa
q:
	if ac != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	bY = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto n
	}
	aZ = base.B2i32(ac != 1)
	goto e
p:
	aY = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = aY | 4
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(bV)
	m.StepsLeft = b - 1
	bW = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if ab&2 != 0 {
		aY = ab
		goto t
	}
	ac = ab
	goto q
r:
	bX = 2
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(bX)
	goto s
b:
	a9 = 25947328
	ai = 25348700
	m.StepsLeft = b - 1
	e = Fn1025(m, ai)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	ba = 1
	v = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	cj = base.B2i32(v < 0)
	if v < 0 {
		goto u
	}
	K = ba
v:
	if uint32(e) <= uint32(K) {
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, _consts[13]))
	if v < 0 {
		goto x
	}
	ak = v
y:
	m.StepsLeft = b - 1
	Fn620(m, a9, K, e-K, ak, 0, ak, e, ai)
	a = m.M
	b = m.StepsLeft
z:
	bc = 25947340
	al = 25348728
	m.StepsLeft = b - 1
	f = Fn1025(m, al)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	bd = 1
	w = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	cp = base.B2i32(w < 0)
	if w < 0 {
		goto A
	}
	L = bd
B:
	if uint32(f) <= uint32(L) {
		goto C
	}
	ct = *(*int32)(unsafe.Add(a, _consts[16]))
	if w < 0 {
		goto D
	}
	an = w
E:
	m.StepsLeft = b - 1
	Fn620(m, bc, L, f-L, an, 0, an, f, al)
	a = m.M
	b = m.StepsLeft
F:
	bf = 25947352
	ao = 25348756
	m.StepsLeft = b - 1
	g = Fn1025(m, ao)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, _consts[17]))
	bg = 1
	x = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	cv = base.B2i32(x < 0)
	if x < 0 {
		goto G
	}
	N = bg
H:
	if uint32(g) <= uint32(N) {
		goto I
	}
	cz = *(*int32)(unsafe.Add(a, _consts[19]))
	if x < 0 {
		goto J
	}
	aq = x
K:
	m.StepsLeft = b - 1
	Fn620(m, bf, N, g-N, aq, 0, aq, g, ao)
	a = m.M
	b = m.StepsLeft
L:
	bi = 25947364
	ar = 25348788
	m.StepsLeft = b - 1
	h = Fn1025(m, ar)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, _consts[20]))
	bj = 1
	y = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	cB = base.B2i32(y < 0)
	if y < 0 {
		goto M
	}
	O = bj
N:
	if uint32(h) <= uint32(O) {
		goto O
	}
	cF = *(*int32)(unsafe.Add(a, _consts[22]))
	if y < 0 {
		goto P
	}
	at = y
Q:
	m.StepsLeft = b - 1
	Fn620(m, bi, O, h-O, at, 0, at, h, ar)
	a = m.M
	b = m.StepsLeft
R:
	bl = 25947376
	au = 25348828
	m.StepsLeft = b - 1
	i = Fn1025(m, au)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, _consts[23]))
	bm = 1
	z = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	cH = base.B2i32(z < 0)
	if z < 0 {
		goto S
	}
	P = bm
T:
	if uint32(i) <= uint32(P) {
		goto U
	}
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	if z < 0 {
		goto V
	}
	aw = z
W:
	m.StepsLeft = b - 1
	Fn620(m, bl, P, i-P, aw, 0, aw, i, au)
	a = m.M
	b = m.StepsLeft
X:
	bo = 25947388
	ax = 25348864
	m.StepsLeft = b - 1
	j = Fn1025(m, ax)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, _consts[26]))
	bp = 1
	A = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	cN = base.B2i32(A < 0)
	if A < 0 {
		goto Y
	}
	Q = bp
Z:
	if uint32(j) <= uint32(Q) {
		goto aa
	}
	cR = *(*int32)(unsafe.Add(a, _consts[28]))
	if A < 0 {
		goto ab
	}
	az = A
ac:
	m.StepsLeft = b - 1
	Fn620(m, bo, Q, j-Q, az, 0, az, j, ax)
	a = m.M
	b = m.StepsLeft
ad:
	br = 25947400
	aA = 25348892
	m.StepsLeft = b - 1
	k = Fn1025(m, aA)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, _consts[29]))
	bs = 1
	B = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	cT = base.B2i32(B < 0)
	if B < 0 {
		goto ae
	}
	R = bs
af:
	if uint32(k) <= uint32(R) {
		goto ag
	}
	cX = *(*int32)(unsafe.Add(a, _consts[31]))
	if B < 0 {
		goto ah
	}
	aC = B
ai:
	m.StepsLeft = b - 1
	Fn620(m, br, R, k-R, aC, 0, aC, k, aA)
	a = m.M
	b = m.StepsLeft
aj:
	bu = 25947412
	aD = 25348928
	m.StepsLeft = b - 1
	l = Fn1025(m, aD)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, _consts[32]))
	bv = 1
	C = int32(*(*int8)(unsafe.Add(a, _consts[33])))
	cZ = base.B2i32(C < 0)
	if C < 0 {
		goto ak
	}
	S = bv
al:
	if uint32(l) <= uint32(S) {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[34]))
	if C < 0 {
		goto an
	}
	aF = C
ao:
	m.StepsLeft = b - 1
	Fn620(m, bu, S, l-S, aF, 0, aF, l, aD)
	a = m.M
	b = m.StepsLeft
ap:
	bx = 25947424
	aG = 25348944
	m.StepsLeft = b - 1
	n = Fn1025(m, aG)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, _consts[35]))
	by = 1
	D = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	c5 = base.B2i32(D < 0)
	if D < 0 {
		goto aq
	}
	T = by
ar:
	if uint32(n) <= uint32(T) {
		goto as
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[37]))
	if D < 0 {
		goto at
	}
	aI = D
au:
	m.StepsLeft = b - 1
	Fn620(m, bx, T, n-T, aI, 0, aI, n, aG)
	a = m.M
	b = m.StepsLeft
av:
	bA = 25947436
	aJ = 25348960
	m.StepsLeft = b - 1
	o = Fn1025(m, aJ)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, _consts[38]))
	bB = 1
	E = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	db = base.B2i32(E < 0)
	if E < 0 {
		goto aw
	}
	U = bB
ax:
	if uint32(o) <= uint32(U) {
		goto ay
	}
	df = *(*int32)(unsafe.Add(a, _consts[40]))
	if E < 0 {
		goto az
	}
	aL = E
aA:
	m.StepsLeft = b - 1
	Fn620(m, bA, U, o-U, aL, 0, aL, o, aJ)
	a = m.M
	b = m.StepsLeft
aB:
	bD = 25947448
	aM = 25348976
	m.StepsLeft = b - 1
	p = Fn1025(m, aM)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, _consts[41]))
	bE = 1
	F = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	dh = base.B2i32(F < 0)
	if F < 0 {
		goto aC
	}
	V = bE
aD:
	if uint32(p) <= uint32(V) {
		goto aE
	}
	dl = *(*int32)(unsafe.Add(a, _consts[43]))
	if F < 0 {
		goto aF
	}
	aO = F
aG:
	m.StepsLeft = b - 1
	Fn620(m, bD, V, p-V, aO, 0, aO, p, aM)
	a = m.M
	b = m.StepsLeft
aH:
	bG = 25947460
	aP = 25348992
	m.StepsLeft = b - 1
	q = Fn1025(m, aP)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, _consts[44]))
	bH = 1
	G = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	dn = base.B2i32(G < 0)
	if G < 0 {
		goto aI
	}
	W = bH
aJ:
	if uint32(q) <= uint32(W) {
		goto aK
	}
	dr = *(*int32)(unsafe.Add(a, _consts[46]))
	if G < 0 {
		goto aL
	}
	aR = G
aM:
	m.StepsLeft = b - 1
	Fn620(m, bG, W, q-W, aR, 0, aR, q, aP)
	a = m.M
	b = m.StepsLeft
aN:
	bJ = 25947472
	aS = 25349008
	m.StepsLeft = b - 1
	r = Fn1025(m, aS)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[47]))
	bK = 1
	H = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	dt = base.B2i32(H < 0)
	if H < 0 {
		goto aO
	}
	X = bK
aP:
	if uint32(r) <= uint32(X) {
		goto aQ
	}
	dx = *(*int32)(unsafe.Add(a, _consts[49]))
	if H < 0 {
		goto aR
	}
	aU = H
aS:
	m.StepsLeft = b - 1
	Fn620(m, bJ, X, r-X, aU, 0, aU, r, aS)
	a = m.M
	b = m.StepsLeft
aT:
	bM = 25947484
	aV = 25349024
	m.StepsLeft = b - 1
	s = Fn1025(m, aV)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, _consts[50]))
	bN = 1
	I = int32(*(*int8)(unsafe.Add(a, _consts[51])))
	dz = base.B2i32(I < 0)
	if I < 0 {
		goto aU
	}
	Y = bN
aV:
	if uint32(s) <= uint32(Y) {
		goto aW
	}
	dD = *(*int32)(unsafe.Add(a, _consts[52]))
	if I < 0 {
		goto aX
	}
	aX = I
aY:
	m.StepsLeft = b - 1
	Fn620(m, bM, Y, s-Y, aX, 0, aX, s, aV)
	a = m.M
	b = m.StepsLeft
aZ:
	*(*int32)(unsafe.Add(a, _consts[7])) = 25947328
	dE = 25947012
	bP = 0
	dF = m.G0
	d = dF - 48
	m.G0 = d
	dG = 1
	base.AtomicStore32_8(m, dE, bP, dG)
	m.StepsLeft = b - 1
	dH = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dH == bP {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(u))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, u+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	b3 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto a2
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if ae&2 != 0 {
		goto a3
	}
	ag = ae
a4:
	if ag != 1 {
		goto a5
	}
a6:
	m.StepsLeft = b - 1
	b7 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto a1
	}
	a1 = base.B2i32(ag != 1)
	goto g
a3:
	a0 = ae
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = a0 | 4
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(b4)
	m.StepsLeft = b - 1
	b5 = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if af&2 != 0 {
		a0 = af
		goto a7
	}
	ag = af
	goto a4
a5:
	b6 = 2
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(b6)
	goto a6
h:
	a3 = 25948596
	*(*int32)(unsafe.Add(a, _consts[9])) = a3
	a4 = a3
	goto i
j:
	m.StepsLeft = b - 1
	J = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto l
	}
	b8 = 25948588
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	*(*int32)(unsafe.Add(a, _consts[9])) = J
	a6 = J
	ah = 0
	goto k
a8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, c+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	cf = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(cf)
	m.StepsLeft = b - 1
	cg = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		goto a9
	}
	if ce&4 != 0 {
		goto ba
	}
bb:
	m.G0 = c + 48
	goto b
ba:
	m.StepsLeft = b - 1
	ch = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		goto a8
	}
	goto bb
u:
	K = ci&2147483647 - ba
	goto v
w:
	ck = *(*int32)(unsafe.Add(a, _consts[54]))
	if v < 0 {
		goto bc
	}
	aj = a9
bd:
	bb = e << 2
	if bb != 0 {
		goto be
	}
bf:
	cl = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	if cl < 0 {
		goto bg
	}
	cm = e & 127
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(cm)
bh:
	*(*int32)(unsafe.Add(a, uint32(aj+e<<2))) = 0
	goto z
bc:
	aj = ck
	goto bd
be:
	base.MemoryCopy(m, aj, ai, bb)
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[13])) = e
	goto bh
x:
	ak = cn
	goto y
A:
	L = co&2147483647 - bd
	goto B
C:
	cq = *(*int32)(unsafe.Add(a, _consts[55]))
	if w < 0 {
		goto bi
	}
	am = bc
bj:
	be = f << 2
	if be != 0 {
		goto bk
	}
bl:
	cr = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if cr < 0 {
		goto bm
	}
	cs = f & 127
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(cs)
bn:
	*(*int32)(unsafe.Add(a, uint32(am+f<<2))) = 0
	goto F
bi:
	am = cq
	goto bj
bk:
	base.MemoryCopy(m, am, al, be)
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[16])) = f
	goto bn
D:
	an = ct
	goto E
G:
	N = cu&2147483647 - bg
	goto H
I:
	cw = *(*int32)(unsafe.Add(a, _consts[56]))
	if x < 0 {
		goto bo
	}
	ap = bf
bp:
	bh = g << 2
	if bh != 0 {
		goto bq
	}
br:
	cx = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	if cx < 0 {
		goto bs
	}
	cy = g & 127
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(cy)
bt:
	*(*int32)(unsafe.Add(a, uint32(ap+g<<2))) = 0
	goto L
bo:
	ap = cw
	goto bp
bq:
	base.MemoryCopy(m, ap, ao, bh)
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	goto bt
J:
	aq = cz
	goto K
M:
	O = cA&2147483647 - bj
	goto N
O:
	cC = *(*int32)(unsafe.Add(a, _consts[57]))
	if y < 0 {
		goto bu
	}
	as = bi
bv:
	bk = h << 2
	if bk != 0 {
		goto bw
	}
bx:
	cD = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	if cD < 0 {
		goto by
	}
	cE = h & 127
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(cE)
bz:
	*(*int32)(unsafe.Add(a, uint32(as+h<<2))) = 0
	goto R
bu:
	as = cC
	goto bv
bw:
	base.MemoryCopy(m, as, ar, bk)
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[22])) = h
	goto bz
P:
	at = cF
	goto Q
S:
	P = cG&2147483647 - bm
	goto T
U:
	cI = *(*int32)(unsafe.Add(a, _consts[58]))
	if z < 0 {
		goto bA
	}
	av = bl
bB:
	bn = i << 2
	if bn != 0 {
		goto bC
	}
bD:
	cJ = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if cJ < 0 {
		goto bE
	}
	cK = i & 127
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(cK)
bF:
	*(*int32)(unsafe.Add(a, uint32(av+i<<2))) = 0
	goto X
bA:
	av = cI
	goto bB
bC:
	base.MemoryCopy(m, av, au, bn)
	goto bD
bE:
	*(*int32)(unsafe.Add(a, _consts[25])) = i
	goto bF
V:
	aw = cL
	goto W
Y:
	Q = cM&2147483647 - bp
	goto Z
aa:
	cO = *(*int32)(unsafe.Add(a, _consts[59]))
	if A < 0 {
		goto bG
	}
	ay = bo
bH:
	bq = j << 2
	if bq != 0 {
		goto bI
	}
bJ:
	cP = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	if cP < 0 {
		goto bK
	}
	cQ = j & 127
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(cQ)
bL:
	*(*int32)(unsafe.Add(a, uint32(ay+j<<2))) = 0
	goto ad
bG:
	ay = cO
	goto bH
bI:
	base.MemoryCopy(m, ay, ax, bq)
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	goto bL
ab:
	az = cR
	goto ac
ae:
	R = cS&2147483647 - bs
	goto af
ag:
	cU = *(*int32)(unsafe.Add(a, _consts[60]))
	if B < 0 {
		goto bM
	}
	aB = br
bN:
	bt = k << 2
	if bt != 0 {
		goto bO
	}
bP:
	cV = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	if cV < 0 {
		goto bQ
	}
	cW = k & 127
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(cW)
bR:
	*(*int32)(unsafe.Add(a, uint32(aB+k<<2))) = 0
	goto aj
bM:
	aB = cU
	goto bN
bO:
	base.MemoryCopy(m, aB, aA, bt)
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, _consts[31])) = k
	goto bR
ah:
	aC = cX
	goto ai
ak:
	S = cY&2147483647 - bv
	goto al
am:
	c0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if C < 0 {
		goto bS
	}
	aE = bu
bT:
	bw = l << 2
	if bw != 0 {
		goto bU
	}
bV:
	c1 = int32(*(*int8)(unsafe.Add(a, _consts[33])))
	if c1 < 0 {
		goto bW
	}
	c2 = l & 127
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(c2)
bX:
	*(*int32)(unsafe.Add(a, uint32(aE+l<<2))) = 0
	goto ap
bS:
	aE = c0
	goto bT
bU:
	base.MemoryCopy(m, aE, aD, bw)
	goto bV
bW:
	*(*int32)(unsafe.Add(a, _consts[34])) = l
	goto bX
an:
	aF = c3
	goto ao
aq:
	T = c4&2147483647 - by
	goto ar
as:
	c6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if D < 0 {
		goto bY
	}
	aH = bx
bZ:
	bz = n << 2
	if bz != 0 {
		goto b0
	}
b1:
	c7 = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	if c7 < 0 {
		goto b2
	}
	c8 = n & 127
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(c8)
b3:
	*(*int32)(unsafe.Add(a, uint32(aH+n<<2))) = 0
	goto av
bY:
	aH = c6
	goto bZ
b0:
	base.MemoryCopy(m, aH, aG, bz)
	goto b1
b2:
	*(*int32)(unsafe.Add(a, _consts[37])) = n
	goto b3
at:
	aI = c9
	goto au
aw:
	U = da&2147483647 - bB
	goto ax
ay:
	dc = *(*int32)(unsafe.Add(a, _consts[63]))
	if E < 0 {
		goto b4
	}
	aK = bA
b5:
	bC = o << 2
	if bC != 0 {
		goto b6
	}
b7:
	dd = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	if dd < 0 {
		goto b8
	}
	de = o & 127
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(de)
b9:
	*(*int32)(unsafe.Add(a, uint32(aK+o<<2))) = 0
	goto aB
b4:
	aK = dc
	goto b5
b6:
	base.MemoryCopy(m, aK, aJ, bC)
	goto b7
b8:
	*(*int32)(unsafe.Add(a, _consts[40])) = o
	goto b9
az:
	aL = df
	goto aA
aC:
	V = dg&2147483647 - bE
	goto aD
aE:
	di = *(*int32)(unsafe.Add(a, _consts[64]))
	if F < 0 {
		goto ca
	}
	aN = bD
cb:
	bF = p << 2
	if bF != 0 {
		goto cc
	}
cd:
	dj = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	if dj < 0 {
		goto ce
	}
	dk = p & 127
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(dk)
cf:
	*(*int32)(unsafe.Add(a, uint32(aN+p<<2))) = 0
	goto aH
ca:
	aN = di
	goto cb
cc:
	base.MemoryCopy(m, aN, aM, bF)
	goto cd
ce:
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	goto cf
aF:
	aO = dl
	goto aG
aI:
	W = dm&2147483647 - bH
	goto aJ
aK:
	do = *(*int32)(unsafe.Add(a, _consts[65]))
	if G < 0 {
		goto cg
	}
	aQ = bG
ch:
	bI = q << 2
	if bI != 0 {
		goto ci
	}
cj:
	dp = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	if dp < 0 {
		goto ck
	}
	dq = q & 127
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(dq)
cl:
	*(*int32)(unsafe.Add(a, uint32(aQ+q<<2))) = 0
	goto aN
cg:
	aQ = do
	goto ch
ci:
	base.MemoryCopy(m, aQ, aP, bI)
	goto cj
ck:
	*(*int32)(unsafe.Add(a, _consts[46])) = q
	goto cl
aL:
	aR = dr
	goto aM
aO:
	X = ds&2147483647 - bK
	goto aP
aQ:
	du = *(*int32)(unsafe.Add(a, _consts[66]))
	if H < 0 {
		goto cm
	}
	aT = bJ
cn:
	bL = r << 2
	if bL != 0 {
		goto co
	}
cp:
	dv = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	if dv < 0 {
		goto cq
	}
	dw = r & 127
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(dw)
cr:
	*(*int32)(unsafe.Add(a, uint32(aT+r<<2))) = 0
	goto aT
cm:
	aT = du
	goto cn
co:
	base.MemoryCopy(m, aT, aS, bL)
	goto cp
cq:
	*(*int32)(unsafe.Add(a, _consts[49])) = r
	goto cr
aR:
	aU = dx
	goto aS
aU:
	Y = dy&2147483647 - bN
	goto aV
aW:
	dA = *(*int32)(unsafe.Add(a, _consts[67]))
	if I < 0 {
		goto cs
	}
	aW = bM
ct:
	bO = s << 2
	if bO != 0 {
		goto cu
	}
cv:
	dB = int32(*(*int8)(unsafe.Add(a, _consts[51])))
	if dB < 0 {
		goto cw
	}
	dC = s & 127
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(dC)
cx:
	*(*int32)(unsafe.Add(a, uint32(aW+s<<2))) = 0
	goto aZ
cs:
	aW = dA
	goto ct
cu:
	base.MemoryCopy(m, aW, aV, bO)
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[52])) = s
	goto cx
aX:
	aX = dD
	goto aY
cy:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	dJ = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(dJ)
	m.StepsLeft = b - 1
	dK = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dK != 0 {
		goto cz
	}
	if dI&4 != 0 {
		goto cA
	}
c:
	m.G0 = d + 48
	goto a
cA:
	m.StepsLeft = b - 1
	dL = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		goto cy
	}
	goto c
	goto c
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, q, c, r, H, s, t, I, J, e, u, K, L, k, v, d int32
	var f, l, w, x, N, O, g, P, y, i, z, A, Q, B, C, R int32
	var D, S, n, T, h, E, U, F, V, W, j, o, X, p int32
	G = m.G0
	q = 16
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = H - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = m.G0
	e = J - q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	u = Fn921(m, I, c, t, e+12)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = L
d:
	m.G0 = e + 16
	v = l2 + s
	if k != v {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + X
	p = l2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
c:
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(K+40))) = u
	k = -1
	goto d
e:
	d = k
	f = c
	l = t
	w = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = base.B2i32(uint32(g) < uint32(d))
	if uint32(g) < uint32(d) {
		goto i
	}
	y = 0
j:
	i = f + y
	if uint32(g) < uint32(d) {
		goto k
	}
	z = 0
l:
	A = d - z
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + Q
	if uint32(g) < uint32(d) {
		goto m
	}
	B = 4
n:
	C = f + B
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = R - A
	D = w - d
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = l - P
	T = m.G0
	h = T - 16
	m.G0 = h
	E = -1
	if n < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	F = Fn921(m, S, i, n, h+12)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = W
b:
	m.G0 = h + 16
	if D != j {
		d = j
		f = i
		l = n
		w = D
		goto g
	}
	goto f
h:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N | 32
	if l == 2 {
		p = x
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = l2 - O
	goto a
i:
	y = 8
	goto j
k:
	z = g
	goto l
m:
	B = 12
	goto n
o:
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(U+40))) = 28
	j = E
	goto b
p:
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = F
	j = E
	goto b
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	var a, b, c, d, e int32
	if l0&3 != 0 {
		e = -28
	} else {
		a = 0
		b = base.AtomicWait32(m, l0, a, l1, l2)
		if b == 2 {
			c = -73
		} else {
			c = a
		}
		if b == 1 {
			d = -6
		} else {
			d = c
		}
		e = d
	}
	return e
}
func Fn1047(m *base.Module) {
	var c uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, d, e, E, p, q, r, F, G, f, H, I, J, j, K, s int32
	var g, L, t, u, v, w, k, N, O, x, y, P, Q, h, l, z int32
	var A, n, R, o, S, i, T, B, C int32
	_, _, _ = H, K, P
	D = m.G0
	d = D - 16
	m.G0 = d
g:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, _consts[68]))
	switch e&2147483647 - 2147483646 {
	case 0:
		p = 6
		goto d
	case 1:
		goto h
	default:
	}
	E = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[68])), base.Ui32(e), base.Ui32(e+1)))
	if E != e {
		goto g
	}
	q = 0
i:
	if q != 10 {
		goto b
	}
	r = -100
j:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, _consts[68]))
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[69]))
	if G != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	H = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d)+12)), base.Ui32(f), base.Ui32(f)))
	I = *(*int32)(unsafe.Add(b, _consts[68]))
	if I == f {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[69]))
	if J != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	K = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d)+12)), base.Ui32(j), base.Ui32(j)))
	s = r + 2
	if s != 0 {
		r = s
		goto j
	}
a:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	switch g&2147483647 - 2147483646 {
	case 0:
		t = 6
		goto e
	case 1:
		goto k
	default:
	}
	L = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[68])), base.Ui32(g), base.Ui32(g+1)))
	if L != g {
		goto a
	}
	u = 0
l:
	if u != 10 {
		goto b
	}
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, _consts[68]))
	w = 2147483647
	if v&w != w {
		goto c
	}
n:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, _consts[69]))
	N = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[69])), base.Ui32(k), base.Ui32(k+1)))
	if k != N {
		goto n
	}
	O = 25949408
	x = -1
	y = 0
	P = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[68])), base.Ui32(v), base.Ui32(x)))
	Q = m.G0
	h = Q - 32
	m.G0 = h
	m.StepsLeft = a - 1
	Fn1036(m, 1, h+12)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn1031(m, O, x, -1)
	b = m.M
	a = m.StepsLeft
	z = y - l
	if l&-17 == -27 {
		goto o
	}
	A = y
p:
	if l != -73 {
		goto q
	}
	n = z
r:
	R = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn1036(m, R, 0)
	b = m.M
	a = m.StepsLeft
	m.G0 = h + 32
s:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, _consts[69]))
	S = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[69])), base.Ui32(o), base.Ui32(o-1)))
	if o != S {
		goto s
	}
	if n == 0 {
		goto c
	}
	if n != 27 {
		goto b
	}
c:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, _consts[68]))
	switch i&2147483647 - 2147483646 {
	case 0:
		B = 6
		goto f
	case 1:
		goto t
	default:
	}
	T = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[68])), base.Ui32(i), base.Ui32(i+1)))
	if T != i {
		goto c
	}
	C = 0
u:
	if C == 10 {
		goto m
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	q = p
	goto i
h:
	p = 10
	goto d
e:
	u = t
	goto l
k:
	t = 10
	goto e
o:
	A = z
	goto p
q:
	n = A
	goto r
f:
	C = B
	goto u
t:
	B = 10
	goto f
}
func Fn1078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f int64
	var d, g, n, o, p, q, J, r, s, t, u, K, v, e, h, L int32
	var N, w, x, O, P, y, Q, z, A, R, S, i, T, c, U, B int32
	var j, C, D, E, k, V, W, F, X, Y, G, Z, aa, ab, ac, H int32
	var l, ad, ae, af, I, ag, ah, ai int32
	_ = ad
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(f)
	g = d & -1048576
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 3
	p = base.I32_wrap_i64(int64(uint64(f)>>32)) & o
	if p == o {
		goto c
	}
	if n != 0 {
		goto a
	}
	t = p
d:
	u = g - -64
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(d)>>6)&16380-256)))))
	v = int32(uint32(d) >> 3)
	if int32(uint32(K)>>(uint(v)%32))&1 != 0 {
		goto a
	}
	e = d | t
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if L != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == 1 {
		goto a
	}
	z = 1
	A = v&131071 + z
	R = 0
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(A)>>3)&32764-256)))))
	if int32(uint32(S)>>(uint(A)%32))&z == R {
		goto a
	}
	i = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	U = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if B != 0 {
		goto f
	}
	E = i
g:
	k = e & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(e&-8-8)))
	F = W & -4
i:
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y != 1 {
		goto j
	}
	H = E
k:
	if H == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto b
	}
	ad = 8
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	af = ae - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(af))
b:
	m.G0 = c + 16
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	ai = Fn1079(m, ah, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ai
c:
	if n != 0 {
		goto a
	}
	q = 7
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	r = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[70])))
	if uint32(q) <= uint32(r) {
		goto l
	}
	s = r
m:
	t = s
	goto d
l:
	s = q
	goto m
e:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = 7
	x = e & w
	if x == w {
		goto n
	}
	y = x
o:
	m.StepsLeft = b - 1
	Fn3508(m, N, d&-8, y)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[71])))
	y = P
	goto o
f:
	j = *(*int32)(unsafe.Add(a, uint32(B)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if j != 0 {
		goto p
	}
q:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(D)
	E = D
	goto g
p:
	C = 0
	m.StepsLeft = b - 1
	Fn1154(m, j, 8495374, C, c+8, 31, C)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	I = 0
	m.StepsLeft = b - 1
	Fn10874(m, I, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = k + 32
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+3444))
	if Z == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+3440))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn3524(m, ab, e)
	a = m.M
	b = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	H = ac
	goto k
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, n, o, p, q, f, g, r, s, t, u, v, w, x, h int32
	var y, i, z, A, B, j, C, D, k, E, l, F, G, H, e, I int32
	d = l3
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c == 0 {
		goto a
	}
	if c != 97 {
		goto f
	}
	k = 1
g:
	m.StepsLeft = b
	return k
h:
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	I = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = I
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
a:
	d = d + 8
	goto e
b:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = i
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G + 1
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = E
	goto b
f:
	if 97 <= uint32(c) {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n+56)))
	p = *(*int32)(unsafe.Add(a, uint32(o+c<<3)))
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn6631(m, l0, c)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[73])))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto k
	}
l:
	if c != 47 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+43)))
	if w != 1 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+45)))
	if A == 0 {
		goto m
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != C {
		l = j
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn1084(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto j
	}
	k = 0
	goto g
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if r&128 != 0 {
		goto a
	}
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)+1900))
	if i == B {
		goto a
	}
	goto d
	goto d
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, A int64
	var l, B, n, o, p, c, b, d, q, r, C, D, s, t, E, F int32
	var e, f, G, u, H, I, J, v, w, x, y, i, j, K, L, z int32
	var N, g int32
	h = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	l = base.B2i32(h&4 == 0) & base.B2i32(uint32(l1) < uint32(int32(uint32(base.I32_wrap_i64(h))>>5)))
	if l != 0 {
		goto d
	}
e:
	return l
f:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	n = B + l1<<3
	o = n + 16
	k = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if k&-4294967296 != -506806140928 {
		g = o
		goto a
	}
	p = base.I32_wrap_i64(k)
	if uint32(p) < 15 {
		g = o
		goto a
	}
	if h&16 == 0 {
		goto g
	}
	c = p - 14
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = 48
	if q&r == r {
		goto h
	}
	s = 1023
	t = int32(uint32(q)>>11) & s
	if t != s {
		j = t
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		i = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = G&15 - 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H&8 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+u<<2)+44))
	v = J
j:
	w = int32(uint32(v) >> 8)
	if w == 16777215 {
		i = e
		goto c
	}
	x = w + 1
	if uint32(e) < uint32(x) {
		goto k
	}
	y = e
l:
	i = y
c:
	j = i
b:
	if uint32(j) <= uint32(c) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = int32(uint32(L)>>6) & 31
	if uint32(c) < uint32(z) {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = N + (c-z)<<3
a:
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
	goto e
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C-12)))
	j = D
	goto b
i:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f+u<<1)+36)))
	v = I
	goto j
k:
	y = x
	goto l
m:
	g = b + c<<3 + 16
	goto a
}
func Fn1206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g int64
	var b, o, f, p, v, w, q, h, i, j, r, x, y, z, A, B int32
	var C, s, D, E, d, t, F, G, H, I, J, k, u, K, L, N int32
	var l, O, P, Q, e, n, R int32
	_, _ = E, O
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0+l1<<3+16))) = g
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o != l0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(l1) < uint32(f) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+196))
	q = w + f
	if uint32(q) < uint32(l1) {
		goto b
	}
	h = l1 + 1
	i = q
e:
	if uint32(l1) < uint32(f) {
		goto f
	}
	j = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	if uint32(h) < uint32(i) {
		goto h
	}
	r = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r - j
	m.StepsLeft = c
	return
j:
	Q = m.G0
	e = Q - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	n = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, n, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	R = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	Fn973(m, R, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = n
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if x != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if y != 0 {
		goto a
	}
	if o != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(b)+172))
	B = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(A) < uint32(B) {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if C == 0 {
		goto m
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	t = *(*int32)(unsafe.Add(a, uint32(d)+144))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+968))
	if G == 3 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if H != 99 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = J - 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) <= uint32(k) {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = L - -1048576
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	l = *(*int32)(unsafe.Add(a, uint32(N)+68))
	O = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l)+1260)), base.Ui32(int32(1))))
	P = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+1276)), uint32(P))
	m.StepsLeft = c - 1
	Fn7353(m, l)
	a = m.M
	c = m.StepsLeft
c:
	goto a
d:
	p = l1 + 1
	if uint32(p) < uint32(f) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+196))
	h = p
	i = v + f
	goto e
f:
	j = l1
	goto g
h:
	r = i
	goto i
k:
	m.StepsLeft = c - 1
	z = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto j
	}
	goto l
m:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(s)
	D = *(*int32)(unsafe.Add(a, uint32(b)+252))
	E = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+2284)), base.Ui32(s)))
	goto n
o:
	m.StepsLeft = c - 1
	Fn10874(m, k, u)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, Q, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 499, c+4)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 4
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1237(m, l0, c+28, c+4, c+19)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	Q = int64(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q&4294967295 | -541165879296
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, Q, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 501, c+4)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 4
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1244(m, l0, c+28, c+4, c+18)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	Q = int64(*(*int16)(unsafe.Add(a, uint32(c)+18)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q&4294967295 | -541165879296
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, f, A, B, g, n, C, o, h, D, E, F, G, H, p int32
	var I, d, J, q, r, K, L, s, i, t, N, u, O, P, Q, R int32
	var e, v, w, j int32
	var k, x, y, l int64
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(k)
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	n = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == n)&base.B2i32(g != 25358416) == n {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if G&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn5044(m, l0, 498, 504, c+4)
	a = m.M
	b = m.StepsLeft
	j = H
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
c:
	p = c + 4
	I = m.G0
	d = I - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J - 16
	y = *(*int64)(unsafe.Add(a, uint32(q)))
	if y&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	j = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	o = Fn1249(m, l0, c+28, c+4, c+16)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	j = o
	goto d
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h < 0 {
		goto j
	}
	x = base.I64_extend_i32_u(h) | -541165879296
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = x
	goto i
j:
	x = base.I64_reinterpret_f64(base.F64_convert_i32_u(h))
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, d+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	r = base.I32_wrap_i64(y)
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto l
	}
	goto g
m:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	l = *(*int64)(unsafe.Add(a, uint32(N-8)))
	if 18446743528248705024 <= uint64(l) {
		goto o
	}
	u = 0
p:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	e = 8477382
	goto a
t:
	e = 8534366
	goto a
u:
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto a
v:
	e = 8411591
	goto a
x:
	e = 8479425
	goto a
w:
	e = 8493787
	goto a
q:
	e = 8480040
	goto a
r:
	e = 8529440
	goto a
o:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto p
}
func Fn1261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, f, A, B, g, n, C, o, D, E, F, G, H, p, I int32
	var d, J, q, r, K, L, s, h, t, N, u, O, P, Q, R, e int32
	var v, w, i int32
	var j, x, k int64
	var l float32
	var y float64
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	n = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == n)&base.B2i32(g != 25358416) == n {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if G&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn5044(m, l0, 498, 508, c+4)
	a = m.M
	b = m.StepsLeft
	i = H
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	p = c + 4
	I = m.G0
	d = I - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	o = Fn1249(m, l0, c+28, c+4, c+16)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	i = o
	goto d
h:
	l = *(*float32)(unsafe.Add(a, uint32(c)+16))
	if base.F32_eq(l, l) != 0 {
		goto j
	}
	y = math.Float64frombits(uint64(0x7ff8000000000000))
k:
	*(*float64)(unsafe.Add(a, uint32(l2))) = y
	goto i
j:
	y = base.F64_promote_f32(l)
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, d+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	r = base.I32_wrap_i64(x)
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto l
	}
	goto g
m:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	k = *(*int64)(unsafe.Add(a, uint32(N-8)))
	if 18446743528248705024 <= uint64(k) {
		goto o
	}
	u = 0
p:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	e = 8477382
	goto a
t:
	e = 8534366
	goto a
u:
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto a
v:
	e = 8411591
	goto a
x:
	e = 8479425
	goto a
w:
	e = 8493787
	goto a
q:
	e = 8480040
	goto a
r:
	e = 8529440
	goto a
o:
	u = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto p
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, f, B, C, g, n, o, D, p, E, F, G, H, I, q int32
	var J, d, K, r, s, L, N, t, h, u, O, v, P, Q, R, S int32
	var e, w, x, i int32
	var j, y, k int64
	var l, z float64
	A = m.G0
	c = A - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	n = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == n)&base.B2i32(g != 25358416) == n {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if H&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn5044(m, l0, 498, 509, c+12)
	a = m.M
	b = m.StepsLeft
	i = I
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
c:
	q = c + 12
	J = m.G0
	d = J - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = K - 16
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	if y&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	o = 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + o
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	m.StepsLeft = b - 1
	p = Fn1254(m, l0, c+44, c+o, c+24)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	i = p
	goto d
h:
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ne(l, l) != 0 {
		goto j
	}
	z = l
k:
	*(*float64)(unsafe.Add(a, uint32(l2))) = z
	goto i
j:
	z = math.Float64frombits(uint64(0x7ff8000000000000))
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	u = Fn5683(m, l0, s, d+28)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	s = base.I32_wrap_i64(y)
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(t == 25515568)|base.B2i32(t == 25515592) != 0 {
		goto l
	}
	goto g
m:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	k = *(*int64)(unsafe.Add(a, uint32(O-8)))
	if 18446743528248705024 <= uint64(k) {
		goto o
	}
	v = 0
p:
	switch v {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	e = 8477382
	goto a
t:
	e = 8534366
	goto a
u:
	P = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = S
	goto a
v:
	e = 8411591
	goto a
x:
	e = 8479425
	goto a
w:
	e = 8493787
	goto a
q:
	e = 8480040
	goto a
r:
	e = 8529440
	goto a
o:
	v = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto p
}
func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, y, b, k, g, z, c, l, h, e, A, B, C, n, D, o int32
	var p, q, r, E, s, F, G, H, i, t, u, I, J, K, L, v int32
	var N, w, x, O, P, Q, R, S, T, U, V, W, X, j, Y, Z int32
	f = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	g = b + 4
	z = m.G0
	c = z - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == k {
		goto c
	}
	h = l
d:
	switch h - 2 {
	case 0:
		e = f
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
	*(*int32)(unsafe.Add(a, _consts[72])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	if i == 0 {
		j = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+448))
	v = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	w = b + 28
	x = b + 12
	m.StepsLeft = d - 1
	O = Fn6838(m, l0, w, x, l3, 1)
	a = m.M
	d = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if O == 0 {
		j = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[74])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	m.StepsLeft = d - 1
	V = Fn1456(m, l0, w, x, l1, l2, l3)
	a = m.M
	d = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	j = V
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	m.G0 = b + 32
	m.StepsLeft = d
	return j
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	n = *(*int32)(unsafe.Add(a, uint32(C+e<<2)+876))
	if n != 0 {
		goto l
	}
	m.StepsLeft = d - 1
	o = Fn5434(m, l0, h)
	a = m.M
	d = m.StepsLeft
	p = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if o == 0 {
		goto m
	}
	r = c + 12
n:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	s = 0
	m.StepsLeft = d - 1
	F = Fn1633(m, l0, h, base.B2i32(E != s), r, s)
	a = m.M
	d = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = F
	t = H
	u = G
o:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	m.G0 = c + 16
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
	h = 2
	goto d
m:
	i = 0
	t = q
	u = p
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 20
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	r = c + 12
	goto n
}
func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, q, r, s, t, j, u, v, w, x, y, k, f, e int32
	var l, n, o, g, h, z, p int32
	c = l2 - l1
	i = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if q == 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(w-d) < uint32(c) {
		goto c
	}
	k = d
d:
	f = k + c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if uint32(f) < uint32(d) {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	e = 1
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto h
	}
	n = 2
i:
	o = d<<1 + n
	if uint32(c) <= 15 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn316(m, e, c, o, f-d)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return 1
e:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(r) < uint32(c+d) {
		goto k
	}
	j = d
l:
	if c != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + c
	goto a
k:
	m.StepsLeft = b - 1
	s = Fn1105(m, i, c)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		j = t
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, u+j, l1, c)
	goto n
c:
	m.StepsLeft = b - 1
	x = Fn1106(m, i, c)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		k = y
		goto d
	}
	m.StepsLeft = b
	return 0
f:
	e = l1
	goto g
h:
	n = l
	goto i
j:
	if l1 == l2 {
		goto a
	}
	g = o
	h = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	p = h + 1
	if uint32(p) < uint32(c+e) {
		g = g + 2
		h = p
		goto o
	}
	goto a
	goto a
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, f, Y, Z, aa, v, ab, ac, ad, h, ae, af, ag, ah, ai int32
	var i, aj, ak, al, am, g, w, x, an, ao, y, ap, z, aq, A, B int32
	var ar, C, D, j, E, as, F, G, k, H, at, au, l, av, n, I int32
	var o, aw, p, J, ax, ay, az, K, aA, d, aB, L, N, aC, aD, O int32
	var q, P, aE, Q, aF, aG, aH, aI, e, R, S, r, s, aJ, aK, aL int32
	var t, T, U, V, W, u int64
	_, _, _ = ac, af, aJ
	X = m.G0
	c = X - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(t)
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 25377296 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if ay&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn5044(m, l0, 801, 809, c+12)
	a = m.M
	b = m.StepsLeft
	r = az
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s != 0 {
		goto i
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return r
f:
	Y = 8506844
	Z = 8464659
	aa = c + 24
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ab) <= uint32(v) {
		goto k
	}
l:
	ac = 4
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	h = ad + v*40
	ae = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(Y))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+4)), uint32(Z))
	af = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(aa))
	ag = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+32)), uint32(ag))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+24)), uint32(ae))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ai = ah + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(ai))
	goto g
k:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
d:
	K = c + 12
	aA = m.G0
	d = aA - 32
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aB - 16
	W = *(*int64)(unsafe.Add(a, uint32(L)))
	if W&-4294967296 == -498216206336 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	q = Fn6416(m, l0, 1, L, 25355324)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 32
	r = 0
	goto e
h:
	am = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if am == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	m.StepsLeft = b - 1
	Fn1618(m, c+28, l0)
	a = m.M
	b = m.StepsLeft
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	r = 1
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	g = c + 28
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w+32)))
	if x == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(w+24)))
	m.StepsLeft = b - 1
	Fn1918(m, an, x)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 32
	T = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ao+y))) = T
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(ap+48))) = T
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(z+56)))
	A = y - aq
	B = int32(4) << (uint(A) % 32)
	if B != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C - -64)))
	if D == 0 {
		goto s
	}
	j = D
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = -541165879296
	*(*int64)(unsafe.Add(a, uint32(j+40))) = U
	*(*int64)(unsafe.Add(a, uint32(j+32))) = U
	E = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if E != 0 {
		j = E
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	F = as + 16
u:
	G = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if G != 0 {
		goto v
	}
w:
	if uint32(A) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn1629(m, g, l0, 31)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if au < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	l = l0 + 1104
	av = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if l == av {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	o = l0 + 1128
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if o == aw {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
b:
	goto p
q:
	ar = *(*int32)(unsafe.Add(a, uint32(z+16)))
	base.MemoryFill(m, ar, int32(0), B)
	goto r
s:
	F = C + 16
	goto u
v:
	k = G
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = -541165879296
	*(*int64)(unsafe.Add(a, uint32(k+40))) = V
	*(*int64)(unsafe.Add(a, uint32(k+32))) = V
	H = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if H != 0 {
		k = H
		goto B
	}
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = n + 3936
	I = *(*int32)(unsafe.Add(a, uint32(n)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = I
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3940)) = l
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = p + 3816
	J = *(*int32)(unsafe.Add(a, uint32(p)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = J
	*(*int32)(unsafe.Add(a, uint32(J))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+3820)) = o
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	P = Fn5683(m, l0, N, d+28)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto D
	}
E:
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	if R == S {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	N = base.I32_wrap_i64(W)
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	O = *(*int32)(unsafe.Add(a, uint32(aD)))
	if base.B2i32(O == 25515568)|base.B2i32(O == 25515592) != 0 {
		goto C
	}
	goto n
D:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	u = *(*int64)(unsafe.Add(a, uint32(aE-8)))
	if 18446743528248705024 <= uint64(u) {
		goto F
	}
	Q = 0
G:
	switch Q {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto H
	case 6:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	case 12:
		goto L
	case 13:
		goto M
	case 14:
		goto N
	case 15:
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto E
J:
	e = 8477382
	goto a
K:
	e = 8534366
	goto a
L:
	aF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	e = aI
	goto a
M:
	e = 8411591
	goto a
O:
	e = 8479425
	goto a
N:
	e = 8493787
	goto a
H:
	e = 8480040
	goto a
I:
	e = 8529440
	goto a
F:
	Q = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto G
i:
	aJ = 8
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	aL = aK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(aL))
	goto j
}
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, b, Q, f, s, t, g, R, S, T, U, V, W, X, u, Y int32
	var Z, v, w, h, x, aa, ab, e, d, y, ac, ad, z, A, ae, k int32
	var B, i, C, l, n, D, E, F, af, G, H, I, J, o, p, q int32
	var ag, K, L, r, N, ah, j, O, ai, aj int32
	var ak int64
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = b + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	t = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g&7 != 4 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g&-8)+4))
	j = base.B2i32(ah == 9)
a:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(j)
	O = 1
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = b + 32
	m.StepsLeft = c
	return O
f:
	R = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if R != 0 {
		goto h
	}
	v = g
	w = f
i:
	h = *(*int32)(unsafe.Add(a, uint32(w+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	x = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if aa == x {
		j = x
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ab == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	y = d & 7
	if y != 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 192
	if ad&z == z {
		goto l
	}
	A = 20
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d+A)))
	k = ae
b:
	B = k * -1640531527
	if uint32(B) <= 1 {
		goto n
	}
	i = B & -2
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	l = int32(uint32(i) >> (uint(C) % 32))
	n = *(*int32)(unsafe.Add(a, uint32(e+l<<2)))
	if n == 0 {
		goto c
	}
	D = 32 - C
	if e != 0 {
		goto p
	}
	E = 0
q:
	F = e + E<<2
	if i == n&-2 {
		goto r
	}
s:
	G = -1
	H = int32(int64(G<<(uint(D)%32)) ^ int64(G))
	I = H & (l + 1)
	J = *(*int32)(unsafe.Add(a, uint32(e+I<<2)))
	if J == 0 {
		goto c
	}
	o = 2
	p = J
	q = I
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == p&-2 {
		goto u
	}
d:
	K = (o + q) & H
	L = *(*int32)(unsafe.Add(a, uint32(e+K<<2)))
	if L != 0 {
		o = o + 1
		p = L
		q = K
		goto t
	}
c:
	r = 0
e:
	N = base.B2i32(1 < uint32(r))
v:
	j = N
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[74])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+1772))
	if g == U {
		j = 0
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	m.StepsLeft = c - 1
	V = Fn6979(m, l1, b+28)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	u = 0
	if V == u {
		O = u
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = Y
	w = Z
	goto i
j:
	N = 0
	goto v
k:
	if y != 4 {
		k = d * -1640531527
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	k = ac
	goto b
l:
	A = 28
	goto m
n:
	i = -2
	goto o
p:
	E = int32(1) << (uint(D) % 32)
	goto q
r:
	af = *(*int32)(unsafe.Add(a, uint32(F+l*12)))
	if af == d {
		r = n
		goto e
	}
	goto s
u:
	ag = *(*int32)(unsafe.Add(a, uint32(F+q*12)))
	if ag == d {
		r = p
		goto e
	}
	goto d
	goto d
}
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, P, f, s, t, g, Q, R, S, T, U, V, W, u, X int32
	var Y, v, w, h, Z, aa, e, d, x, ab, ac, y, z, ad, j, A int32
	var i, B, k, l, C, D, E, ae, F, G, H, I, n, o, p, af int32
	var J, K, q, L, ag, r, N, ah, ai int32
	var aj int64
	O = m.G0
	b = O - 32
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = b + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	t = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g&7 != 4 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g&-8)+4))
	if ag != 9 {
		goto a
	}
	r = 10
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	N = 1
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = b + 32
	m.StepsLeft = c
	return N
a:
	r = 0
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if Q != 0 {
		goto i
	}
	v = g
	w = f
j:
	h = *(*int32)(unsafe.Add(a, uint32(w+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aa == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	x = d & 7
	if x != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	y = 192
	if ac&y == y {
		goto m
	}
	z = 20
n:
	ad = *(*int32)(unsafe.Add(a, uint32(d+z)))
	j = ad
c:
	A = j * -1640531527
	if uint32(A) <= 1 {
		goto o
	}
	i = A & -2
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	k = int32(uint32(i) >> (uint(B) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	if l == 0 {
		goto d
	}
	C = 32 - B
	if e != 0 {
		goto q
	}
	D = 0
r:
	E = e + D<<2
	if i == l&-2 {
		goto s
	}
t:
	F = -1
	G = int32(int64(F<<(uint(C)%32)) ^ int64(F))
	H = G & (k + 1)
	I = *(*int32)(unsafe.Add(a, uint32(e+H<<2)))
	if I == 0 {
		goto d
	}
	n = 2
	o = I
	p = H
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == o&-2 {
		goto v
	}
e:
	J = (n + p) & G
	K = *(*int32)(unsafe.Add(a, uint32(e+J<<2)))
	if K != 0 {
		n = n + 1
		o = K
		p = J
		goto u
	}
d:
	q = 0
f:
	L = base.B2i32(1 < uint32(q))
w:
	if L == 0 {
		goto a
	}
	r = 10
	goto b
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+1772))
	if g == T {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aj)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	m.StepsLeft = c - 1
	U = Fn6979(m, l1, b+28)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	u = 0
	if U == u {
		N = u
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = X
	w = Y
	goto j
k:
	L = 0
	goto w
l:
	if x != 4 {
		j = d * -1640531527
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	j = ab
	goto c
m:
	z = 28
	goto n
o:
	i = -2
	goto p
q:
	D = int32(1) << (uint(C) % 32)
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(E+k*12)))
	if ae == d {
		q = l
		goto f
	}
	goto t
v:
	af = *(*int32)(unsafe.Add(a, uint32(E+p*12)))
	if af == d {
		q = o
		goto f
	}
	goto e
	goto e
}
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i int64
	var j, k, e, l, f, n, g, o, t, u, v, p, q, r, c, d int32
	var w, x, y, z, A, B, C, D, E, F, G, H, s int32
	_, _, _, _, _ = v, y, B, E, H
	h = *(*int64)(unsafe.Add(b, uint32(l2+24)))
	if h&-4294967296 == -523986010112 {
	} else {
		j = base.I32_wrap_i64(h)
		k = *(*int32)(unsafe.Add(b, uint32(j)+4))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(j)))
			l = k << 2
			f = l - 4
			n = 12
			if f&n != n {
				g = e
				o = 0 - (int32(uint32(f)>>2)+1)&3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					t = *(*int32)(unsafe.Add(b, uint32(l1)))
					u = *(*int32)(unsafe.Add(b, uint32(t)+24))
					m.StepsLeft = a - 1
					v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
					b = m.M
					a = m.StepsLeft
					p = g + 4
					q = o + 1
					if q != 0 {
						g = p
						o = q
						continue
					}
					break
					break
				}
				r = p
			} else {
				r = e
			}
			if uint32(f) < 12 {
			} else {
				c = r
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					d = 8413418
					w = *(*int32)(unsafe.Add(b, uint32(l1)))
					x = *(*int32)(unsafe.Add(b, uint32(w)+24))
					m.StepsLeft = a - 1
					y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
					b = m.M
					a = m.StepsLeft
					z = *(*int32)(unsafe.Add(b, uint32(l1)))
					A = *(*int32)(unsafe.Add(b, uint32(z)+24))
					m.StepsLeft = a - 1
					B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
					b = m.M
					a = m.StepsLeft
					C = *(*int32)(unsafe.Add(b, uint32(l1)))
					D = *(*int32)(unsafe.Add(b, uint32(C)+24))
					m.StepsLeft = a - 1
					E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
					b = m.M
					a = m.StepsLeft
					F = *(*int32)(unsafe.Add(b, uint32(l1)))
					G = *(*int32)(unsafe.Add(b, uint32(F)+24))
					m.StepsLeft = a - 1
					H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
					b = m.M
					a = m.StepsLeft
					s = c + 16
					if s != e+l {
						c = s
						continue
					}
					break
					break
				}
			}
		}
	}
	i = *(*int64)(unsafe.Add(b, uint32(l2+32)))
	if i&-4294967296 != -523986010112 {
		m.StepsLeft = a - 1
		Fn1700(m, base.I32_wrap_i64(i), l1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1724(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i int64
	var j, k, e, l, f, n, g, o, t, u, v, p, q, r, c, d int32
	var w, x, y, z, A, B, C, D, E, F, G, H, s int32
	_, _, _, _, _ = v, y, B, E, H
	h = *(*int64)(unsafe.Add(b, uint32(l1+48)))
	if h&-4294967296 != -523986010112 {
		m.StepsLeft = a - 1
		Fn1721(m, base.I32_wrap_i64(h), l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	i = *(*int64)(unsafe.Add(b, uint32(l1+56)))
	if i&-4294967296 == -523986010112 {
	} else {
		j = base.I32_wrap_i64(i)
		k = *(*int32)(unsafe.Add(b, uint32(j)+4))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(j)))
			l = k << 2
			f = l - 4
			n = 12
			if f&n != n {
				g = e
				o = 0 - (int32(uint32(f)>>2)+1)&3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					t = *(*int32)(unsafe.Add(b, uint32(l0)))
					u = *(*int32)(unsafe.Add(b, uint32(t)+24))
					m.StepsLeft = a - 1
					v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, 8413418)
					b = m.M
					a = m.StepsLeft
					p = g + 4
					q = o + 1
					if q != 0 {
						g = p
						o = q
						continue
					}
					break
					break
				}
				r = p
			} else {
				r = e
			}
			if uint32(f) < 12 {
			} else {
				c = r
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					d = 8413418
					w = *(*int32)(unsafe.Add(b, uint32(l0)))
					x = *(*int32)(unsafe.Add(b, uint32(w)+24))
					m.StepsLeft = a - 1
					y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, d)
					b = m.M
					a = m.StepsLeft
					z = *(*int32)(unsafe.Add(b, uint32(l0)))
					A = *(*int32)(unsafe.Add(b, uint32(z)+24))
					m.StepsLeft = a - 1
					B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, d)
					b = m.M
					a = m.StepsLeft
					C = *(*int32)(unsafe.Add(b, uint32(l0)))
					D = *(*int32)(unsafe.Add(b, uint32(C)+24))
					m.StepsLeft = a - 1
					E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, d)
					b = m.M
					a = m.StepsLeft
					F = *(*int32)(unsafe.Add(b, uint32(l0)))
					G = *(*int32)(unsafe.Add(b, uint32(F)+24))
					m.StepsLeft = a - 1
					H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, d)
					b = m.M
					a = m.StepsLeft
					s = c + 16
					if s != e+l {
						c = s
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, e, n, o, f, g, h, p, q, r, i, j, s, t, k int32
	var u, v, w, x, y, z int32
	var A, l int64
	c = m.G0
	b = c + -64
	m.G0 = b
	e = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	l = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A | l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + 12
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + -52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(l0) | l
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + -40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	f = c + -8
	g = c + -44
	h = c + -32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j == 0 {
		goto a
	}
	m.StepsLeft = d - 1
	s = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, g, l2, h, f, c+-20)
	a = m.M
	d = m.StepsLeft
	k = s
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b - -64
	m.StepsLeft = d
	return k
a:
	m.StepsLeft = d - 1
	t = Fn7013(m, l1, g, l2, h, f, c+-20)
	a = m.M
	d = m.StepsLeft
	k = t
	goto b
}
func Fn1857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var r, d, i, j, s, k, l int32
	var e, f, n, o, p int64
	var q, t, g, h, a float64
	r = m.G0
	d = r - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	i = l2 + 16
	e = *(*int64)(unsafe.Add(c, uint32(i)))
	if uint64(e) <= 18446743536838639615 {
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	s = Fn1672(m, l0, i, d+8)
	c = m.M
	b = m.StepsLeft
	if s == j {
		l = j
		goto c
	}
	t = *(*float64)(unsafe.Add(c, uint32(d)+8))
	g = t
d:
	h = base.F64_ceil(g)
	if base.F64_lt(g, base.F64_add(h, float64(-0.5))) != 0 {
		goto e
	}
	a = h
f:
	f = base.I64_reinterpret_f64(a)
	n = f & 9223372036854775807
	o = 9218868437227405312
	k = 0
	if base.B2i32(f == int64(-9223372036854775807-1))|base.B2i32(n == o)|base.B2i32(uint64(o) < uint64(n))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == k)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == k)|base.F64_ne(a, base.F64_trunc(a))) != 0 {
		goto g
	}
	p = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
h:
	*(*int64)(unsafe.Add(c, uint32(l2))) = p
i:
	l = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
a:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 9221120237041090560
	goto i
b:
	if uint64(e) < 18446743528248705024 {
		goto j
	}
	q = base.F64_convert_i32_s(base.I32_wrap_i64(e))
k:
	g = q
	goto d
j:
	q = base.F64_reinterpret_i64(e)
	goto k
e:
	a = base.F64_add(h, float64(-1))
	goto f
g:
	p = f
	goto h
}
func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var q, e, h, i, r, j, k int32
	var f, g, l int64
	var n, s, b, o, p, a float64
	q = m.G0
	e = q - 16
	m.G0 = e
	if l1 == 0 {
		goto a
	}
	h = l2 + 16
	f = *(*int64)(unsafe.Add(d, uint32(h)))
	if uint64(f) <= 18446743536838639615 {
		goto b
	}
	i = 0
	m.StepsLeft = c - 1
	r = Fn1672(m, l0, h, e+8)
	d = m.M
	c = m.StepsLeft
	if r == i {
		k = i
		goto c
	}
	s = *(*float64)(unsafe.Add(d, uint32(e)+8))
	b = s
d:
	if base.F64_lt(b, float64(0)) != 0 {
		goto e
	}
	o = float64(1)
f:
	if base.F64_eq(b, float64(0)) != 0 {
		goto g
	}
	p = o
h:
	if base.F64_ne(b, b) != 0 {
		goto i
	}
	a = p
j:
	g = base.I64_reinterpret_f64(a)
	j = 0
	if base.B2i32(g == int64(-9223372036854775807-1))|base.B2i32(9221120237041090559 < uint64(g&9223372036854775807))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == j)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == j)|base.F64_ne(a, base.F64_trunc(a))) != 0 {
		goto k
	}
	l = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
l:
	*(*int64)(unsafe.Add(d, uint32(l2))) = l
m:
	k = 1
c:
	m.G0 = e + 16
	m.StepsLeft = c
	return k
a:
	*(*int64)(unsafe.Add(d, uint32(l2))) = 9221120237041090560
	goto m
b:
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	n = base.F64_convert_i32_s(base.I32_wrap_i64(f))
o:
	b = n
	goto d
n:
	n = base.F64_reinterpret_i64(f)
	goto o
e:
	o = float64(-1)
	goto f
g:
	p = b
	goto h
i:
	a = math.Float64frombits(uint64(0x7ff8000000000000))
	goto j
k:
	l = g
	goto l
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, d, q, S, T, U, r, V, W, X, Y, s, t, Z, b, g int32
	var aa, ab, u, ac, ad, ae, h, v, w, i, af, x, n, ag, ah, ai int32
	var aj, ak, y, z, al, am, an, ao, j, A, B, ap, C, e, f, D int32
	var aq, E, k, F, ar, o, G, as, H, I, J, at, p, K, au, L int32
	var N, av, aw, ax, ay, az, aA, O, P, l, aB, aC, aD, aE int32
	var Q int64
	R = m.G0
	d = R - 32
	m.G0 = d
	q = 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	r = 48
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + r
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[74])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+512))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 4
	s = d + 24
	t = d + q
	Z = m.G0
	b = Z - r
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	switch g & 7 {
	case 0:
		h = g
		goto c
	default:
	case 4:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	u = 1
	if g&u != 0 {
		goto e
	}
	Q = -523986010112
f:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	m.StepsLeft = c - 1
	ac = Fn6726(m, l0, b+40)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	h = ac
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	v = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if h == 0 {
		goto g
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	x = 8637760
	m.StepsLeft = c - 1
	n = Fn6769(m, l0, 828, 1, i, x, b+28, x, i, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n != 0 {
		goto h
	}
	z = i
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = z
	A = ao
	B = an
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	m.G0 = b + 48
	if j == 0 {
		l = 0
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	C = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	*(*int32)(unsafe.Add(a, uint32(C)+864)) = j
	e = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = -1
	m.StepsLeft = c - 1
	aA = Fn6863(m, l0, s, l2, d+28)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if O == 0 {
		goto n
	}
	P = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, O, P, 1)
	a = m.M
	c = m.StepsLeft
	l = P
b:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	m.G0 = d + 32
	m.StepsLeft = c
	return l
d:
	m.StepsLeft = c - 1
	aa = Fn6772(m, l0, g&-8, 0)
	a = m.M
	c = m.StepsLeft
	h = aa
	goto c
e:
	Q = base.I64_extend_i32_u(int32(uint32(g)>>(uint(u)%32))) | -541165879296
	goto f
g:
	j = 0
	A = w
	B = v
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(n) | -498216206336
	m.StepsLeft = c - 1
	ah = Fn6838(m, l0, s, t, b+40, 8)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ah != 0 {
		goto o
	}
	y = 0
p:
	z = y
	goto i
o:
	y = ai
	goto p
k:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + 864
	f = e + 128
	D = d + 28
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aq != 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+256))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F != 0 {
		goto q
	}
r:
	J = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if J != 0 {
		goto s
	}
t:
	av = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if av != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(ay) < uint32(az) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 20)
	a = m.M
	c = m.StepsLeft
a:
	goto l
w:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = ar
	G = F << 2
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(E-as) <= 1048575 {
		goto a
	}
	H = 4
	I = G - H
	if I != 0 {
		o = o + H
		G = I
		goto x
	}
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(k)+80))
	p = at
	K = J << 2
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(E-au) <= 1048575 {
		goto a
	}
	L = 4
	N = K - L
	if N != 0 {
		p = p + L
		K = N
		goto y
	}
	goto t
u:
	m.StepsLeft = c - 1
	aw = Fn1535(m, f, e+156)
	a = m.M
	c = m.StepsLeft
	if aw == 0 {
		goto w
	}
	goto v
m:
	l = 0
	goto b
n:
	l = 1
	goto b
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, d, f, n, g, o, e, p, q, r, s, h int32
	var i, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&-4294967296 != -498216206336 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 8480490
		m.StepsLeft = c - 1
		Fn11038(m, l0, 55, b, 1)
		a = m.M
		c = m.StepsLeft
		h = 0
	} else {
		*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(i)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25380696
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 56
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
		f = b + 24
		m.StepsLeft = c - 1
		n = Fn1967(m, l0, b+44, f, 1)
		a = m.M
		c = m.StepsLeft
		if n == d {
			e = d
		} else {
			if l1 != 0 {
				g = l2 + 16
			} else {
				g = 8637704
			}
			m.StepsLeft = c - 1
			o = Fn1948(m, l0, b+32, g, f, 25355320, 1)
			a = m.M
			c = m.StepsLeft
			if o == 0 {
				e = d
			} else {
				t = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
				*(*int64)(unsafe.Add(a, uint32(l2))) = t | -498216206336
				e = 1
			}
		}
		p = *(*int32)(unsafe.Add(a, uint32(b)+16))
		q = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		r = *(*int32)(unsafe.Add(a, uint32(b)+36))
		s = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(r))) = s
		h = e
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return h
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, d, p, h, q, i, j, k, l, r, s, t, e, f, g int32
	var n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	if l1 != 0 {
		d = l2 + 16
	} else {
		d = 8637704
	}
	n = *(*int64)(unsafe.Add(a, uint32(d)))
	if n&-4294967296 != -498216206336 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		m.StepsLeft = c - 1
		p = Fn6542(m, l0, d, b+20)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8441259
		*(*int32)(unsafe.Add(a, uint32(b))) = 8537657
		m.StepsLeft = c - 1
		Fn11038(m, l0, 56, b, 2)
		a = m.M
		c = m.StepsLeft
		h = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		if h != 0 {
			m.StepsLeft = c - 1
			Fn1062(m, h)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
		e = q
		f = 0
		g = l0 + 12
	} else {
		i = l0 + 12
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		j = base.I32_wrap_i64(n)
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
		if j == 0 {
			e = k
			f = 0
			g = i
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
			m.StepsLeft = c - 1
			l = Fn6845(m, l0, b+28, b+16)
			a = m.M
			c = m.StepsLeft
			if l != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(b)+16))
				*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(r == 0)) | -515396075520
			} else {
			}
			s = *(*int32)(unsafe.Add(a, uint32(b)+20))
			t = *(*int32)(unsafe.Add(a, uint32(b)+24))
			e = t
			f = l
			g = s
		}
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
}
func Fn2123(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, o, c, x, p, d, e, q, y, r, s, f int32
	var t, g, u, v, w, z, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if i != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, i)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if j != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, j)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if k != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, k)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if l != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, l)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if n != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, n)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if o != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, o)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if c != 0 {
		x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
		p = int32(1) << (uint(32-x) % 32)
		d = c
		e = p<<2 + c + 8
		q = p
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			y = *(*int32)(unsafe.Add(b, uint32(d)))
			if uint32(y) < 2 {
			} else {
				r = *(*int32)(unsafe.Add(b, uint32(e)))
				if r == 8 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, r)
					b = m.M
					a = m.StepsLeft
				}
			}
			s = q - 1
			if s != 0 {
				d = d + 4
				e = e + 28
				q = s
				continue
			}
			break
			break
		}
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if t != 0 {
		g = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			u = 8
			v = *(*int32)(unsafe.Add(b, uint32(g+u)))
			if v != u {
				m.StepsLeft = a - 1
				Fn1062(m, v)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			w = g + 24
			if uint32(w) < uint32(f+t*24) {
				g = w
				continue
			}
			break
			break
		}
		z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		h = z
	} else {
		h = f
	}
	if h != 24 {
		m.StepsLeft = a - 1
		Fn1062(m, h)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, j, g, k, q, r, s, l, n, o, c, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, p, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _, _, _, _ = s, v, y, B, E, I, N
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		i = h << 2
		f = i - 4
		j = 12
		if f&j != j {
			g = e
			k = 0 - (int32(uint32(f)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = *(*int32)(unsafe.Add(b, uint32(l1)))
				r = *(*int32)(unsafe.Add(b, uint32(q)+24))
				m.StepsLeft = a - 1
				s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
				b = m.M
				a = m.StepsLeft
				l = g + 4
				n = k + 1
				if n != 0 {
					g = l
					k = n
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = e
		}
		if uint32(f) < 12 {
		} else {
			c = o
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8413418
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+24))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
				b = m.M
				a = m.StepsLeft
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+24))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+24))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+24))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
				b = m.M
				a = m.StepsLeft
				p = c + 16
				if p != e+i {
					c = p
					continue
				}
				break
				break
			}
		}
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if F == 0 {
		G = *(*int32)(unsafe.Add(b, uint32(l1)))
		H = *(*int32)(unsafe.Add(b, uint32(G)+16))
		m.StepsLeft = a - 1
		I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, 8394364)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if J == 0 {
		K = *(*int32)(unsafe.Add(b, uint32(l1)))
		L = *(*int32)(unsafe.Add(b, uint32(K)+8))
		m.StepsLeft = a - 1
		N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+52, 8508273)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2206(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, d, n, g, h, o, v, p, q, r, i, j int32
	var s, w, t, u int32
	var x, y int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == l0+12 {
		f = 3
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		f = 1
		goto a
	}
	if 119304647 < uint32(e) {
		goto d
	}
	k = 1
	l = e * 18
	f = e<<(uint(k)%32) | base.B2i32(8 < uint32(k<<(uint(0-base.I32_clz(l-k))%32)-l))
a:
	m.StepsLeft = a - 1
	d = Fn1061(m, f*9)
	b = m.M
	a = m.StepsLeft
	if l0+12 == c {
		goto e
	}
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	g = d
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 1
	x = *(*int64)(unsafe.Add(b, uint32(h+o)))
	*(*int64)(unsafe.Add(b, uint32(g+o))) = x
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(v)
	p = 9
	q = h + p
	if uint32(q) < uint32(c+n*9) {
		g = g + p
		h = q
		goto i
	}
	goto c
h:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	i = c
	j = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 1
	y = *(*int64)(unsafe.Add(b, uint32(i+s)))
	*(*int64)(unsafe.Add(b, uint32(j+s))) = y
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(w)
	t = 9
	u = i + t
	if uint32(u) < uint32(c+r*9) {
		i = u
		j = j + t
		goto j
	}
	goto b
	goto b
}
func Fn2276(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, e, c, t, f, u, v, w, x, y, g, h int32
	var z, b, i, j, k, l, n, o, p, q, r int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch s - 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	return 3
a:
	return h
e:
	b = *(*int64)(unsafe.Add(a, uint32(d)))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 24
	o = 4278190080
	p = 8
	q = b<<(uint(i)%64) | b&j<<(uint(k)%64) | (b&l<<(uint(n)%64) | b&o<<(uint(p)%64)) | (int64(uint64(b)>>(uint(p)%64))&o | int64(uint64(b)>>(uint(n)%64))&l | (int64(uint64(b)>>(uint(k)%64))&j | int64(uint64(b)>>(uint(i)%64))))
	r = 7854384404607564032
	if base.B2i32(uint64(r) < uint64(q))-base.B2i32(uint64(q) < uint64(r)) != 0 {
		goto f
	}
	g = 1
g:
	h = g
	goto a
b:
	e = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	f = c + e
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if t^7209071|(u^101) == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if v^7798900|(w^111) == 0 {
		h = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if x^6619238|(y^119) != 0 {
		goto d
	}
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	if z != 31244212047773818 {
		goto e
	}
	return 5
h:
	return 2
f:
	g = 3
	goto g
}
func Fn2364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, d, x, y, Z, aa, g, l, ab, z, h, A, B, C, n int32
	var ac, D, E, F, k, o, p, q, G, H, I, r, J, s, K, L int32
	var t, u, N, O, v, P, w, Q, e, f, R, S, ad, T, U, ae int32
	var i int32
	var V, W, X, af, j, ag, ah, ai int64
	Y = m.G0
	c = Y - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != 0 {
		goto f
	}
	y = 8637704
g:
	V = *(*int64)(unsafe.Add(a, uint32(y)))
	W = V & -4294967296
	if W == -498216206336 {
		goto c
	}
	if W == -485331304448 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(d-16))) = -523986010112
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
j:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(d-8)))
	X = *(*int64)(unsafe.Add(a, uint32(aa+16)))
	if X&-4294967296 == -523986010112 {
		i = d
		goto a
	}
	g = base.I32_wrap_i64(X)
	if g == 0 {
		i = d
		goto a
	}
	if x == 0 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	l = 0
	ab = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if ab == l {
		e = l
		f = l
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(c+8)))
	z = base.I32_wrap_i64(j)
	h = *(*int32)(unsafe.Add(a, uint32(g)+48))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	B = 32 - A
	if h != 0 {
		goto k
	}
	C = 0
l:
	n = h + C<<2
	if j&-4294967296 == -485331304448 {
		goto m
	}
	D = -1640531527
	E = (base.I32_wrap_i64(int64(uint64(j)>>32)) ^ base.I32_rotl(z*D, int32(5))) * D
n:
	F = E * -1640531527
	if uint32(F) <= 1 {
		goto o
	}
	k = F & -2
p:
	o = int32(uint32(k) >> (uint(A) % 32))
	p = n + o<<4
	q = h + o<<2
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == 0 {
		e = p
		f = q
		goto b
	}
	if k == G&-2 {
		goto q
	}
r:
	H = -1
	I = int32(int64(H<<(uint(B)%32)) ^ int64(H))
	r = I & (o + 1)
	J = n + r<<4
	s = h + r<<2
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		e = J
		f = s
		goto b
	}
	L = r
	t = 2
	u = J
	N = K
	O = s
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == N&-2 {
		goto t
	}
e:
	v = (L + t) & I
	P = n + v<<4
	w = h + v<<2
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if Q != 0 {
		L = v
		t = t + 1
		u = P
		N = Q
		O = w
		goto s
	}
	e = P
	f = w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == 0 {
		i = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(ad) < 2 {
		i = d
		goto a
	}
	T = R + 8
	m.StepsLeft = b - 1
	Fn2363(m, g, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(ae) <= 1 {
		i = U
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(U-16))) = ai
	goto d
f:
	y = d
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V))+4))
	if Z != -2 {
		goto c
	}
	goto i
a:
	*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	goto d
k:
	C = int32(1) << (uint(B) % 32)
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+8))
	E = ac
	goto n
o:
	k = -2
	goto p
q:
	ag = *(*int64)(unsafe.Add(a, uint32(p)))
	if ag == j {
		e = p
		f = q
		goto b
	}
	goto r
t:
	ah = *(*int64)(unsafe.Add(a, uint32(u)))
	if ah == j {
		e = u
		f = O
		goto b
	}
	goto e
	goto e
}
func Fn2383(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, l, f, n, o, p, q, i, r, s int32
	var j, g, k, e, h, t int64
	c = m.G0
	b = c + -64
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if l != 1 {
	} else {
		j = -523986010112
		g = *(*int64)(unsafe.Add(a, uint32(l1+32)))
		if g&-4294967296 == j {
			e = j
		} else {
			k = g & 4294967295
			f = base.I32_wrap_i64(g)
			n = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
			if n == 0 {
				o = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
				p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[76])))
				i = p
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(f-8)))
				i = q & 3
			}
			if i == 0 {
				e = k | -498216206336
			} else {
				e = k | -485331304448
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8424371
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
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
			h = *(*int64)(unsafe.Add(a, uint32(b)+24))
			t = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if base.B2i32(h == t)|base.B2i32(e == h) != 0 {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l1+32))) = h & 4294967295
			}
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn2399(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, n, d, o, g, h, u, p, q, r, i, j int32
	var v, s, t int32
	var w, x int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == l0+12 {
		f = 2
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		f = 1
		goto a
	}
	if 89478485 < uint32(e) {
		goto d
	}
	k = 1
	l = e * 24
	f = e<<(uint(k)%32) | base.B2i32(11 < uint32(k<<(uint(0-base.I32_clz(l-k))%32)-l))
a:
	n = 12
	m.StepsLeft = a - 1
	d = Fn1061(m, f*n)
	b = m.M
	a = m.StepsLeft
	if l0+n == c {
		goto e
	}
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto c
	}
	g = d
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)+8))
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = u
	w = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(g))) = w
	p = 12
	q = h + p
	if uint32(q) < uint32(c+o*12) {
		g = g + p
		h = q
		goto i
	}
	goto c
h:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	i = c
	j = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(i)+8))
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = v
	x = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(j))) = x
	s = 12
	t = i + s
	if uint32(t) < uint32(c+r*12) {
		i = t
		j = j + s
		goto j
	}
	goto b
	goto b
}
func Fn2635(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, f, n, o, g, e, d, h, p, q, r, s, t, u, v int32
	var w, x, y, z, i, A, j int32
	var k, B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	if l1 == 536870925 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	k = *(*int64)(unsafe.Add(a, uint32(l0+o<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = l1
	if l1 == 536870934 {
		goto d
	}
e:
	if l1 == 536871040 {
		goto f
	}
	g = 15
g:
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if q&7 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if h != r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+460))
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if u == 0 {
		goto h
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(h)+24))
	w = *(*int32)(unsafe.Add(a, uint32(d)+160))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	i = 0
	m.StepsLeft = c - 1
	A = Fn3150(m, y, x, l1, i, w, v, b)
	a = m.M
	c = m.StepsLeft
	if A == i {
		j = 0
		goto i
	}
h:
	j = e
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	e = 16
	goto a
d:
	if base.I32_wrap_i64(int64(uint64(k)>>32)) == base.I32_wrap_i64(k)+5 {
		e = 19
		goto a
	}
	goto e
f:
	g = 18
	goto g
}
func Fn2684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, g, h, u, i, j, v, w, k, d, l, n, o, p int32
	var x, q, r, y, z, s, e int32
	t = m.G0
	c = t - 16
	m.G0 = c
	f = l0 + 948
	g = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn3324(m, f, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	k = w
d:
	if k&255 == 15 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 268, 0, 1)
	a = m.M
	b = m.StepsLeft
c:
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	d = 0
	l = 1
	m.StepsLeft = b - 1
	n = Fn2649(m, l0, d, l1, l, d, l)
	a = m.M
	b = m.StepsLeft
	if n == d {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn3324(m, f, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		e = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	s = z
g:
	if s != 16 {
		goto h
	}
	e = n
	goto a
b:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g - h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i = (u + h) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(j)
	k = j
	goto d
f:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o - p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = (x + p) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(r)
	s = r
	goto g
h:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 261, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
}
func Fn2706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, o, d, p, q, e, f, g, h, r, s, i, t, u, c, v int32
	var l, j, w, x, n, y int32
	var z int64
	k = l2 - 3
	if uint32(k) < 8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	z = *(*int64)(unsafe.Add(a, uint32(l0+o<<5+628)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(p) <= 27 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(r) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = b - 1
	s = Fn2611(m, d, 28)
	a = m.M
	b = m.StepsLeft
	i = s
e:
	if i != 0 {
		c = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(u)
	m.StepsLeft = b
	return 0
b:
	v = 1047
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	l = base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272)) >> (uint(base.I64_extend_i32_u(k<<3)) % 64)))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(l)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = z
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	x = w & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	n = base.B2i32(l2 == 6) | base.B2i32(l2 == 8)
	m.StepsLeft = b - 1
	y = Fn2683(m, l0, c, l1, j, n, l3, l&255, n, base.B2i32(uint32(l2-7) < 2), j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return y
d:
	m.StepsLeft = b - 1
	q = Fn2612(m, d, 28)
	a = m.M
	b = m.StepsLeft
	i = q
	goto e
}
func Fn2740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, e, y, z, f, h, o, p, A, B, C, i, D int32
	var c, q, r, E, s, t, F, u, v, w, j, G, H, x, I, g int32
	var J int32
	k = l0 + 624
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n = l << 5
	d = k + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((e-17)&255) <= 1 {
		goto b
	}
	s = 255
	t = (e&s - 25) & s
	if uint32(t) <= 81 {
		goto c
	}
	u = 0
d:
	v = e
	w = n
	j = u
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0+w+628)))
	m.StepsLeft = b - 1
	H = Fn2679(m, l0, j, G, l1, v&255)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto f
	}
	x = 0
g:
	m.StepsLeft = b
	return x
h:
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	m.StepsLeft = b - 1
	J = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = J
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&-268435456 == 268435456 {
		goto i
	}
	i = f & -268238848
	if i != 537001984 {
		goto j
	}
	c = 2
a:
	if c != z-y {
		goto k
	}
	q = e
l:
	r = l << 5
	E = *(*int32)(unsafe.Add(a, uint32(k+r)+16))
	v = q
	w = r
	j = E
	goto e
i:
	h = f & 268435455
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+276))
	if uint32(p) <= uint32(h) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+272))
	B = *(*int32)(unsafe.Add(a, uint32(A+h<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = C
	goto a
m:
	c = 3
	goto a
j:
	if i == 536936448 {
		c = 1
		goto a
	}
	if i != 536870912 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f&65535*12)+uint32(_consts[77])))
	c = D
	goto a
k:
	q = 126
	goto l
c:
	F = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[78])))
	u = F
	goto d
f:
	x = j
	goto g
}
func Fn2767(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, h, l, e, f, n, o, p, i, q, r, s, j, g int32
	var t, u, v, w, x, y int32
	var z, A, B, C int64
	k = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != l0+16 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1061(m, 256)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
f:
	y = 1
g:
	m.StepsLeft = a
	return y
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	goto f
h:
	i = 1
	q = 0
	r = d << 5
	s = d<<(uint(i)%32) | base.B2i32(15 < uint32(i<<(uint(q-base.I32_clz(r-i))%32)-r))
	m.StepsLeft = a - 1
	j = Fn1061(m, s<<4)
	b = m.M
	a = m.StepsLeft
	if j == q {
		y = k
		goto g
	}
	g = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = g + j
	u = g + c
	B = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(t))) = C
	v = g + 16
	if uint32(c+v) < uint32(c+d<<4) {
		g = v
		goto i
	}
	w = j
	x = s
	goto b
j:
	m.StepsLeft = a - 1
	p = Fn1061(m, 16)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		w = p
		x = 1
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto j
	}
	if uint32(d) < 67108864 {
		goto h
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	e = h
	f = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(e))) = A
	n = 16
	o = f + n
	if uint32(o) < uint32(c+l<<4) {
		e = e + n
		f = o
		goto k
	}
	goto a
	goto a
}
func Fn2792(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, g, h, t, i, j, u, v, k, d, l, n, o, w int32
	var p, q, x, y, r, e int32
	s = m.G0
	c = s - 16
	m.G0 = c
	f = l0 + 936
	g = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn3341(m, f, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	k = v
d:
	if k&255 == 15 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 268, 0, 1)
	a = m.M
	b = m.StepsLeft
c:
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	d = 0
	m.StepsLeft = b - 1
	l = Fn2780(m, l0, d, l1, 1, d)
	a = m.M
	b = m.StepsLeft
	if l == d {
		e = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if n != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn3341(m, f, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		e = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	r = y
g:
	if r != 16 {
		goto h
	}
	e = l
	goto a
b:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g - h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i = (t + h) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(j)
	k = j
	goto d
f:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = n - o
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p = (w + o) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	r = q
	goto g
h:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 261, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
}
func Fn2869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, g, h, u, i, j, v, w, k, d, l, n, o, p int32
	var x, q, r, y, z, s, e int32
	t = m.G0
	c = t - 16
	m.G0 = c
	f = l0 + 948
	g = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn3351(m, f, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	k = w
d:
	if k&255 == 15 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 268, 0, 1)
	a = m.M
	b = m.StepsLeft
c:
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	d = 0
	l = 1
	m.StepsLeft = b - 1
	n = Fn2838(m, l0, d, l1, l, d, l)
	a = m.M
	b = m.StepsLeft
	if n == d {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn3351(m, f, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		e = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	s = z
g:
	if s != 16 {
		goto h
	}
	e = n
	goto a
b:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g - h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i = (u + h) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(j)
	k = j
	goto d
f:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o - p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = (x + p) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(r)
	s = r
	goto g
h:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 261, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
}
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, o, d, p, q, e, f, g, h, r, s, i, t, u, c, v int32
	var l, j, w, x, n, y int32
	var z int64
	k = l2 - 3
	if uint32(k) < 8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	z = *(*int64)(unsafe.Add(a, uint32(l0+o<<5+628)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(p) <= 27 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(r) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = b - 1
	s = Fn2611(m, d, 28)
	a = m.M
	b = m.StepsLeft
	i = s
e:
	if i != 0 {
		c = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(u)
	m.StepsLeft = b
	return 0
b:
	v = 1047
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	l = base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272)) >> (uint(base.I64_extend_i32_u(k<<3)) % 64)))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(l)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = z
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	x = w & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	n = base.B2i32(l2 == 6) | base.B2i32(l2 == 8)
	m.StepsLeft = b - 1
	y = Fn2868(m, l0, c, l1, j, n, l3, l&255, n, base.B2i32(uint32(l2-7) < 2), j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return y
d:
	m.StepsLeft = b - 1
	q = Fn2612(m, d, 28)
	a = m.M
	b = m.StepsLeft
	i = q
	goto e
}
func Fn2918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, g, h, t, i, j, u, v, k, d, l, n, o, w int32
	var p, q, x, y, r, e int32
	s = m.G0
	c = s - 16
	m.G0 = c
	f = l0 + 936
	g = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn3359(m, f, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	k = v
d:
	if k&255 == 15 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 268, 0, 1)
	a = m.M
	b = m.StepsLeft
c:
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	d = 0
	m.StepsLeft = b - 1
	l = Fn2906(m, l0, d, l1, 1, d)
	a = m.M
	b = m.StepsLeft
	if l == d {
		e = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if n != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn3359(m, f, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		e = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	r = y
g:
	if r != 16 {
		goto h
	}
	e = l
	goto a
b:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g - h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i = (t + h) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(j)
	k = j
	goto d
f:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = n - o
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p = (w + o) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	r = q
	goto g
h:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 261, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
}
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, o, p, q, e, r, s, f, t, u, v, w, c, g, x int32
	var y, z, A, B, C, h, D, E, i, F, G, H, j, k, l int32
	d = l1 + 12
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn11124(m, d, 1, 128)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = q + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = 234
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(f) <= uint32(t) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = f
a:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	w = Fn2985(m, l1, v)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	e = 1
	goto e
d:
	m.StepsLeft = b
	return 0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	g = c + 6
	if g < 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(A-c) <= 5 {
		goto g
	}
	h = g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = 152
	*(*uint8)(unsafe.Add(a, uint32(D+c))) = uint8(E)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(F) < uint32(i) {
		goto i
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(G+c)+1)) = z
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = 255
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(j) <= uint32(k) {
		goto k
	}
	l = k
l:
	*(*uint8)(unsafe.Add(a, uint32(H+c)+5)) = uint8(l)
	m.StepsLeft = b
	return 1
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+74)) = uint8(y)
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	B = Fn11124(m, d, 6, 128)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		h = C + 6
		goto h
	}
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = i
	goto j
k:
	l = j
	goto l
}
func Fn3025(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, X, Y, d, h, k, f, Z, aa, i, l, u, n, o, v int32
	var w, x, y, ab, z, A, B, C, p, q, r, D, ac, E, F, G int32
	var j, H, ad, I, J, K, L, N, s, O, ae, P, af, Q, ag, ah int32
	var g, ai, aj, ak, t, R, al, am, an, ao, ap, S, aq, ar, T, U int32
	var as, e int32
	var at, au, av, aw, V int64
	W = m.G0
	c = W - 48
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Y = Fn2986(m, l0, X)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto f
	}
	d = c + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	k = 536871021
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if Z != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G == 0 {
		goto a
	}
	j = f + 8
	H = G << 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad == k {
		N = j
		s = 0
		goto c
	}
	I = 16
	J = H - I
	if J != 0 {
		j = j + I
		H = J
		goto h
	}
a:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	Q = 0
	if base.B2i32(af == Q)|0 == Q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ah != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+8, h, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	V = aw
k:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 536871021
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	ai = Fn3141(m, c+16)
	a = m.M
	b = m.StepsLeft
	if ai == g {
		e = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+32)))
	if ak != 3 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = t + 1
	if R < 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == an {
		goto n
	}
	S = R
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 183
	*(*uint8)(unsafe.Add(a, uint32(aq+t))) = uint8(ar)
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(U) <= uint32(as) {
		e = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = U
	e = T
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
f:
	e = 0
	goto b
c:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(O)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(O)
	if s != 0 {
		goto p
	}
	P = N
q:
	at = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	goto d
e:
	if uint32(K) < 2 {
		goto a
	}
	N = 0
	s = L
	goto c
g:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aa == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = 2107560900
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(uint32(l) >> (uint(u) % 32))
	o = *(*int32)(unsafe.Add(a, uint32(i+n<<2)))
	if o == 0 {
		goto a
	}
	v = 32 - u
	if i != 0 {
		goto r
	}
	w = 0
s:
	x = i + w<<2
	if l == o&-2 {
		goto t
	}
u:
	z = -1
	A = int32(int64(z<<(uint(v)%32)) ^ int64(z))
	B = A & (n + 1)
	C = *(*int32)(unsafe.Add(a, uint32(i+B<<2)))
	if C == 0 {
		goto a
	}
	p = 2
	q = B
	r = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == r&-2 {
		goto w
	}
x:
	E = (p + q) & A
	F = *(*int32)(unsafe.Add(a, uint32(i+E<<2)))
	if F != 0 {
		p = p + 1
		q = E
		r = F
		goto v
	}
	goto a
r:
	w = int32(1) << (uint(v) % 32)
	goto s
t:
	y = x + n<<4
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == ab {
		K = o
		L = y
		goto e
	}
	goto u
w:
	D = x + q<<4
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if k == ac {
		K = r
		L = D
		goto e
	}
	goto x
p:
	P = s
	goto q
i:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	au = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	goto d
j:
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	V = av
	goto k
l:
	e = 1
	goto b
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+74)) = uint8(am)
	e = g
	goto b
n:
	m.StepsLeft = b - 1
	ao = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		e = g
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = ap + 1
	goto o
}
func Fn3030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, E, t, u, v, F, h, i, w, G, H, I, J, K, x int32
	var L, N, O, j, P, k, Q, y, l, z, R, n, S, T, A, U int32
	var V, f, B, W, X, Y, Z, aa, C, o, ab, ac, ad, p, D, ae int32
	var q, g, af, ag, r, ah, s, d int32
	e = l2
	c = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(E)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	F = Fn3021(m, l0, v, c, c)
	a = m.M
	b = m.StepsLeft
	if F == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if t == 536870970 {
		goto e
	}
	k = 0
	m.StepsLeft = b - 1
	Q = Fn3021(m, l0, h, k, k)
	a = m.M
	b = m.StepsLeft
	if Q == k {
		d = c
		goto a
	}
c:
	y = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if l != 0 {
		goto g
	}
	if t == 536870970 {
		goto h
	}
i:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(u)+24)))
	A = T - 2
	U = A & 255
	V = int32(uint32(A&65280) >> 8)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = f + 3
	if B < 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Y-f) <= 2 {
		goto k
	}
	C = B
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	o = e << 3
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[79]))))
	if ab&1 != 0 {
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = ad + f
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(e)
	D = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	if 0 <= D {
		g = D
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(ae+f)+1)))
	if 3 <= uint32(e-131) {
		goto o
	}
	g = q + 3
b:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	r = af + (ag - g)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ah) < uint32(r) {
		goto p
	}
q:
	s = 1
d:
	d = s
a:
	m.StepsLeft = b
	return d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = i + 1
	if w < 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == I {
		goto s
	}
	x = w
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 130
	*(*uint8)(unsafe.Add(a, uint32(L+i))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	j = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = j
	P = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(j) <= uint32(P) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = j
	goto c
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+74)) = uint8(H)
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	J = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		d = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = K + 1
	goto t
g:
	z = 0
	m.StepsLeft = b - 1
	R = Fn3021(m, l0, l, z, z)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		y = l
		goto f
	}
	d = c
	goto a
h:
	n = 0
	m.StepsLeft = b - 1
	S = Fn3021(m, l0, h, n, n)
	a = m.M
	b = m.StepsLeft
	if S == n {
		d = c
		goto a
	}
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+74)) = uint8(X)
	s = 0
	goto d
k:
	m.StepsLeft = b - 1
	Z = Fn2959(m, l0+12, 3)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = aa + 3
		goto l
	}
	s = 0
	goto d
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ac + 1
	goto n
o:
	if e == 227 {
		g = q
		goto b
	}
	g = q + 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = r
	goto q
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, l, n, o, p, q, r, s, t, u, v, w, x, y, d int32
	var g, z, A, B, C, h, D, E, F, G, H, i, e, j, I, J int32
	var K, L, k, N int32
	_, _, _, _, _, _, _ = o, r, u, y, C, H, L
	f = 0
	c = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 8409309)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, 8512290)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+44, 8519864)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch v {
	case 0:
		goto a
	case 1:
		goto c
	default:
	}
	d = f
	g = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, z+d, 8538136)
	a = m.M
	b = m.StepsLeft
	h = g + 1
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(h) < uint32(D) {
		d = d + 4
		g = h
		goto d
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch E {
	case 0:
		goto b
	case 1:
		goto e
	default:
	}
	i = 0
	e = i
	j = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, I+e, 8538136)
	a = m.M
	b = m.StepsLeft
	k = j + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(k) < uint32(N) {
		e = e + 4
		j = k
		goto f
	}
b:
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, 8538329)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, 8538329)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, p, h, q, r, i, j, k, l, n, e, s, c, t int32
	var f float64
	var u int64
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	switch o - 1034 {
	case 0:
		goto c
	case 1:
		goto d
	case 2, 4:
		goto e
	default:
	case 8, 13:
		e = 0
		goto a
	case 9, 10, 11:
		goto f
	case 84:
		goto g
	}
b:
	e = 2
a:
	m.StepsLeft = a
	return e
h:
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	t = Fn10873(m, 8584077, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[72])) = t
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = l1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	k = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if k == 1118 {
		i = j
		goto i
	}
	l = k - 1034
	if 13 < uint32(l) {
		goto b
	}
	n = 1
	if n<<(uint(l)%32)&12055 != 0 {
		e = n
		goto a
	}
	goto b
f:
	m.StepsLeft = a
	return 1
e:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a
	return base.B2i32(r == 536871024)
d:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) <= uint32(d) {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = p + d<<4
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	u = *(*int64)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a
	return q & base.B2i32(u == 0)
c:
	f = *(*float64)(unsafe.Add(b, uint32(l1)+16))
	if base.F64_eq(f, float64(0)) == 0 {
		m.StepsLeft = a
		return base.F64_ne(f, f)
	}
	m.StepsLeft = a
	return 1
}
func Fn3129(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var I, n, J, K, u, g, L, N, O, P, Q, R, v, b, e, w int32
	var c, x, S, T, U, V, W, y, o, X, Y, Z, aa, p, z, A int32
	var B, ab, q, h, ac, ad, r, ae, s, C, t, i, D, j, E, af int32
	var ag, ah, ai, aj, ak, F, al, am, G, an, ao, k, f, ap, H, aq int32
	var ar, as, at, au, av, l int32
	I = m.G0
	n = I - 16
	m.G0 = n
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J != 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if K == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto g
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(R)
d:
	v = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto i
	}
	e = 154
j:
	w = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = c + 5
	if x < 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(U-c) <= 4 {
		goto l
	}
	y = x
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	o = e << 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[79]))))
	if X&1 != 0 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(Z+c))) = uint8(e)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	if p != -1 {
		goto p
	}
	A = 0
q:
	*(*int32)(unsafe.Add(a, uint32(c+aa)+1)) = A
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	B = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	if 0 <= B {
		h = B
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(ab+c)+1)))
	if uint32(e-131) < 3 {
		goto r
	}
	if e == 227 {
		h = q
		goto a
	}
	h = q + 2
a:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+184))
	r = ac + (ad - h)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
	ae = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(ae) < uint32(r) {
		goto s
	}
t:
	s = 1
e:
	if s == 0 {
		l = v
		goto b
	}
	C = n + 12
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if i == -1 {
		goto f
	}
	D = i + 5
	if D < i {
		goto u
	}
	if t != D {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	k = 1
c:
	if k == 0 {
		l = v
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	H = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq != 0 {
		l = H
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ar != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 424
	as = *(*int32)(unsafe.Add(a, uint32(f)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+424)) = l0 + 20
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+80))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = au
	l = H
b:
	m.G0 = n + 16
	m.StepsLeft = d
	return l
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(g)+140))
	N = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(L+N<<2))) = u
	O = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto h
v:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 155
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+74)) = uint8(T)
	s = 0
	goto e
l:
	m.StepsLeft = d - 1
	V = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if V != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+20))
		y = W + 5
		goto m
	}
	s = 0
	goto e
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Y + 1
	goto o
r:
	h = q + 3
	goto a
w:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
p:
	z = p - c
	if base.B2i32(z < p) != base.B2i32(0 < c) {
		goto w
	}
	A = z
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = j + 5
	if E < 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ai-j) <= 4 {
		goto y
	}
	F = E
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = 151
	*(*uint8)(unsafe.Add(a, uint32(al+j))) = uint8(am)
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(an) < uint32(G) {
		goto A
	}
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ao+j)+1)) = ah
	k = 1
	goto c
x:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+74)) = uint8(ag)
	k = 0
	goto c
y:
	m.StepsLeft = d - 1
	aj = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if aj != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
		F = ak + 5
		goto z
	}
	k = 0
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	goto B
}
func Fn3270(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aq, e, ar, q, as, r, at, au, b, P, s, av, aw, ax, ay, az int32
	var aA, t, Q, u, aB, aC, aD, v, aE, aF, j, aG, aH, R, aI, f int32
	var aJ, aK, S, aL, w, T, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var x, U, y, aW, aX, aY, z, aZ, a0, k, a1, a2, V, a3, g, a4 int32
	var W, a5, A, B, X, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, C int32
	var Y, D, bg, bh, bi, E, bj, bk, l, bl, bm, Z, bn, h, bo, aa int32
	var bp, F, G, n, bq, i, H, br, bs, bt, ab, bu, bv, bw, bx, by int32
	var I, ac, J, bz, bA, bB, K, bC, bD, o, bE, bF, ad, bG, d, ae int32
	var bH, bI, bJ, p, af, ag, ah, ai, bK, bL, aj, bM, L, bN, N, ak int32
	var al, am, bO, bP, bQ, bR, bS, bT, bU, O, an int32
	var ao, ap int64
	_ = aK
	aq = m.G0
	e = aq - 400
	m.G0 = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+760)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ar)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		O = q
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(as)+100))
	if r == 0 {
		O = q
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+88))
	au = *(*int32)(unsafe.Add(a, uint32(at)+296))
	m.StepsLeft = c - 1
	b = Fn6592(m, e+8, r, au)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P == 0 {
		goto f
	}
	s = P
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 2 {
		goto n
	}
o:
	if s == 1 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ay == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Q = t & 3
	if 2 <= uint32(Q) {
		goto r
	}
	v = t & -4
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aE&1 != 0 {
		goto s
	}
	j = v
t:
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if aG&1 != 0 {
		goto u
	}
	R = j
v:
	aI = *(*int32)(unsafe.Add(a, uint32(R+32)))
	f = aI
a:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if aJ&8 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	aK = Fn6593(m, b)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 0 {
		s = S
		goto m
	}
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = 1
	if uint32(w-T) <= uint32(T) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 400
	m.StepsLeft = c
	return an
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	an = 1
	goto j
z:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 2 {
		goto f
	}
	goto o
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	f = ax
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+360))
	f = az
	goto a
r:
	if Q == 3 {
		goto z
	}
	u = t & -4
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if aC&1 == aB {
		f = u
		goto a
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	f = aD & -8
	goto a
s:
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	j = aF & -8
	goto t
u:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	R = aH & -8
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25432296
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	if 3 <= uint32(bR) {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = bU
	goto e
g:
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = 1
	if uint32(B-X) <= uint32(X) {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	A = a5
	goto g
w:
	if w != 2 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 2 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
		aO = *(*int32)(unsafe.Add(a, uint32(aN)+288))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
		A = aQ
		goto g
	}
E:
	if w == 1 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aT == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	U = x & 3
	if 2 <= uint32(U) {
		goto H
	}
	z = x & -4
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if aZ&1 != 0 {
		goto I
	}
	k = z
J:
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if a1&1 != 0 {
		goto K
	}
	V = k
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(V+32)))
	g = a3
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int64)(unsafe.Add(a, uint32(a4+24)))
	if ao&-4294967296 == -523986010112 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ao))+60))
	if W != 0 {
		goto D
	}
	A = 0
	goto g
F:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	g = aS
	goto b
G:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+360))
	g = aU
	goto b
H:
	if U == 3 {
		goto C
	}
	y = x & -4
	aW = 0
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if aX&1 == aW {
		g = y
		goto b
	}
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	g = aY & -8
	goto b
I:
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	k = a0 & -8
	goto J
K:
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	V = a2 & -8
	goto L
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	G = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	n = e + 4
	bq = m.G0
	i = bq - 16
	m.G0 = i
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(H-G) <= uint32(G) {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = bp
	goto h
A:
	if B != 2 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a6 == 2 {
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)+288))
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
		ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
		F = ba
		goto h
	}
Q:
	if B == 1 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd == 0 {
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Y = C & 3
	if 2 <= uint32(Y) {
		goto T
	}
	E = C & -4
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if bj&1 != 0 {
		goto U
	}
	l = E
V:
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if bl&1 != 0 {
		goto W
	}
	Z = l
X:
	bn = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	h = bn
c:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int64)(unsafe.Add(a, uint32(bo+24)))
	if ap&-4294967296 == -523986010112 {
		goto N
	}
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ap))+60))
	if aa != 0 {
		goto P
	}
	F = 0
	goto h
R:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	h = bc
	goto c
S:
	be = *(*int32)(unsafe.Add(a, uint32(b)+360))
	h = be
	goto c
T:
	if Y == 3 {
		goto O
	}
	D = C & -4
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bh&1 == bg {
		h = D
		goto c
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	h = bi & -8
	goto c
U:
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	l = bk & -8
	goto V
W:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	Z = bm & -8
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al < ak {
		goto Z
	}
	am = al
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25432296
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	if 3 <= uint32(bO) {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	an = ak
	goto j
M:
	if H != 2 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 2 {
		goto k
	}
	if n != 0 {
		goto ab
	}
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = bt
l:
	m.G0 = i + 16
	goto Y
ad:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	if H == ab {
		goto ae
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bw == 0 {
		goto af
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ac = I & 3
	if 2 <= uint32(ac) {
		goto ag
	}
	K = I & -4
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if bC&1 != 0 {
		goto ah
	}
	o = K
ai:
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if bE&1 != 0 {
		goto aj
	}
	ad = o
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	d = bG
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae != 0 {
		goto al
	}
	L = 0
am:
	if n == 0 {
		N = L
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	N = L
	goto l
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(n))) = bs | -2147483648
	goto ac
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	d = bv
	goto d
af:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d = bx
	goto d
ag:
	if ac == 3 {
		goto ad
	}
	J = I & -4
	bz = 0
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if bA&1 == bz {
		d = J
		goto d
	}
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	d = bB & -8
	goto d
ah:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	o = bD & -8
	goto ai
aj:
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	ad = bF & -8
	goto ak
al:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	p = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	af = 33
	ag = p + af
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = ag + ah
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(p+32))))
	aj = 12
	m.StepsLeft = c - 1
	bM = Fn6877(m, bH, bI, ai, ai+(bK-(ah+int32(uint32(bL)>>2)&aj))-af, ag, ae, i+aj)
	a = m.M
	c = m.StepsLeft
	L = bM
	goto am
Z:
	am = 1
	goto aa
}
func Fn3386(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, i, k, h, l, x, n, j, d, o, p, e, q, y, z, g int32
	var c, r, s, f, t, A, u, B, C, v, D int32
	w = m.G0
	i = w - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		h = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
			l = *(*int32)(unsafe.Add(a, uint32(h)))
			if l != 0 {
				h = l
				continue
			}
			break
			break
		}
	} else {
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if j != 0 {
			d = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = n
			if d == 0 {
			} else {
				if d != 0 {
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
					o = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = 0
					if o != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, o)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, d)
					a = m.M
					b = m.StepsLeft
				} else {
				}
			}
		} else {
			p = l0 + 16
			e = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = n
			if e == 0 {
			} else {
				if e != 0 {
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
					q = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(e))) = 0
					if q != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, q)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, e)
					a = m.M
					b = m.StepsLeft
				} else {
				}
			}
		}
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	} else {
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		g = l0 + 8
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = *(*int32)(unsafe.Add(a, uint32(g)))
			r = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = r
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			f = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = s
			if f != 0 {
				if f != 0 {
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
					t = *(*int32)(unsafe.Add(a, uint32(f)))
					*(*int32)(unsafe.Add(a, uint32(f))) = 0
					if t != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, t)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				A = *(*int32)(unsafe.Add(a, uint32(g)))
				u = A
			} else {
				u = s
			}
			if u == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
			} else {
			}
			B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			C = *(*int32)(unsafe.Add(a, uint32(c)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B + (c - C)
			*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
			if c != 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				if v != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, v)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if D != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return
}
func Fn3513(m *base.Module, l0 int32, l1 int32) {
	var ab uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, f, ad, ae, af, ag, d, n, h, B, ah, C, D, i, ai, E int32
	var F, G, H, o, p, q, r, s, aj, t, j, ak, u, v, al, w int32
	var I, am, an, ao, ap, J, aq, ar, K, as, at, au, g, av, aw, ax int32
	var ay, x, az, e, y, L, aA, aB, c, aC, N, aD, k, O, aE, P int32
	var aF, aG, Q, R, aH, aI, S, aJ, aK, T, aL, aM, aN, aO, z, aP int32
	var aQ, U, aR, aS, V, W, aT, aU, X, aV, aW, Y, aX, aY, aZ, a0 int32
	var A, a1, a2, Z, a3 int32
	var l, a4, aa, a5, a6 int64
	_, _, _, _, _, _, _, _ = ae, ak, av, ax, aP, aR, a1, a3
	ac = m.G0
	f = ac - 32
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ad-1) < 3 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	m.StepsLeft = b - 1
	ae = Fn3478(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if af == 0 {
		goto f
	}
	au = m.G0
	g = au - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	av = 25950264
	a4 = *(*int64)(unsafe.Add(a, _consts[83]))
	aa = a4*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[83])) = aa
	aw = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(aa)>>33)), int32(100))
	if aw == 0 {
		goto g
	}
h:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	x = l0 + 4
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == az {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aS = m.G1
	V = 40
	*(*int32)(unsafe.Add(a, uint32(aS+V))) = K
	W = 8530256
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT+V)))
	m.StepsLeft = b - 1
	X = Fn927(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[84]))
	if aV < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aW = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Y = aW
l:
	aX = *(*int32)(unsafe.Add(a, _consts[85]))
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if aZ == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	a0 = Fn1018(m, W)
	a = m.M
	b = m.StepsLeft
	A = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, W, a0, 1, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, A)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	a2 = Fn1018(m, X)
	a = m.M
	b = m.StepsLeft
	Z = 25925896
	m.StepsLeft = b - 1
	a3 = Fn985(m, X, a2, 1, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[86])) = aY
	*(*int32)(unsafe.Add(a, _consts[85])) = aX
	if base.B2i32(Y == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aG = m.G1
	Q = 40
	*(*int32)(unsafe.Add(a, uint32(aG+Q))) = v
	R = 8530192
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+Q)))
	m.StepsLeft = b - 1
	S = Fn927(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
	if aJ < 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aK = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	T = aK
r:
	aL = *(*int32)(unsafe.Add(a, _consts[85]))
	aM = *(*int32)(unsafe.Add(a, _consts[86]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aN == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aO = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	z = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, R, aO, 1, z)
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
s:
	m.StepsLeft = b - 1
	aQ = Fn1018(m, S)
	a = m.M
	b = m.StepsLeft
	U = 25925896
	m.StepsLeft = b - 1
	aR = Fn985(m, S, aQ, 1, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[86])) = aM
	*(*int32)(unsafe.Add(a, _consts[85])) = aL
	if base.B2i32(T == 0) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag != 0 {
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	Fn3491(m, l0, at+840, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
v:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	B = h & 128
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = h & 15
	if C == n {
		p = n
		q = n
		goto b
	}
	D = m.G1
	i = D + 52
	ai = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != E&1073741823 {
		u = 63
		goto c
	}
	if h&3 != 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F - 1
	v = 0
x:
	if v != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	K = Fn1044(m, ar)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto j
	}
	goto w
c:
	v = u
	goto x
b:
	r = d + 4
A:
	ab++
	if ab&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(s), base.Ui32(p)))
	if s != aj {
		goto A
	}
	t = 0
	if base.B2i32(C == t)|base.B2i32(B == t) == t {
		goto B
	}
C:
	j = 0
	if base.B2i32(ah == j)&base.B2i32(j <= s) != 0 {
		u = j
		goto c
	}
	ak = base.AtomicNotify(m, r, int32(0), int32(1))
	u = j
	goto c
d:
	if B != 0 {
		goto D
	}
E:
	G = E << 1 & (h << 29) >> 31 & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	if o == D+124 {
		p = G
		q = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o-4))) = H
	p = G
	q = i
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = d + 16
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = 0
	goto C
y:
	w = 0
	I = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(am+w)))
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+324))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, an)
	a = m.M
	b = m.StepsLeft
	J = I + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(J) < uint32(aq) {
		w = w + 4
		I = J
		goto F
	}
	goto z
g:
	m.StepsLeft = b - 1
	ax = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	a6 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = a5 + a6*1000000000
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = e + 2872
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	L = *(*int32)(unsafe.Add(a, uint32(e)+2876))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(L))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+2876)) = x
	aA = *(*int32)(unsafe.Add(a, uint32(e)+2868))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+2864))
	if uint32(aB) <= uint32(aA) {
		goto e
	}
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	if c == y {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = N
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	O = *(*int32)(unsafe.Add(a, uint32(k)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+304)) = c
	m.StepsLeft = b - 1
	Fn6647(m, k, l1)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(e)+2868))
	P = aE + 1
	*(*int32)(unsafe.Add(a, uint32(e)+2868)) = P
	aF = *(*int32)(unsafe.Add(a, uint32(e)+2864))
	if uint32(P) < uint32(aF) {
		goto G
	}
e:
	m.G0 = g + 16
	goto a
q:
	T = 0
	goto r
t:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto u
k:
	Y = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn3535(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, S, r, s, T, U, t, u, v, j, V, W, X, Y, w int32
	var x, k, Z, y, aa, ab, ac, ad, l, c, z, d, A, B, ae, C int32
	var af, D, E, f, g, F, G, ag, ah, H, ai, I, aj, n, h, J int32
	var K, e, o, L, N, O, ak, p, al, q, P, am, Q, an, ao int32
	_, _, _ = W, aa, al
	i = l1 & -1048576
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R != S {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if r != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+32))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if T != 1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if int32(1)<<(uint(U)%32)&140 == 0 {
		goto a
	}
c:
	t = int32(uint32(l1) >> 3)
	u = int32(1) << (uint(t) % 32)
	v = i - -64
	j = v + int32(uint32(l1)>>6)&16380 - 256
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if u&V != 0 {
		goto a
	}
	if r == 2 {
		goto d
	}
	w = 1
	x = t&131071 + w
	k = v + int32(uint32(x)>>3)&32764 - 256
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	y = w << (uint(x) % 32)
	if Z&y != 0 {
		goto a
	}
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	ac = int32(int64(ab) | int64(y))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(ac))
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ad) < uint32(l+1) {
		goto f
	}
	H = l
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = 2
	*(*int32)(unsafe.Add(a, uint32(ai+H<<(uint(I)%32)))) = l1 | I
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aj + 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	W = 0
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	Y = int32(int64(X) | int64(u))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(Y))
	goto e
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = h + 5352
	m.StepsLeft = b - 1
	K = Fn1044(m, J)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto i
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an+40))) = K
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = l0 + 36
	z = 1
	d = z << (uint(0-base.I32_clz(l)) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == A {
		f = d
		g = z
		goto b
	}
	B = 0
	if 1073741823 < uint32(d) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	C = Fn1064(m, ae, d<<2)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(D) {
		goto l
	}
	E = d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	f = d
	g = 1
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = f - F
	if G != 0 {
		goto n
	}
o:
	if g == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H = ah
	goto g
j:
	f = A
	g = B
	goto b
k:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = af
	g = B
	goto b
l:
	E = D
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, ag+F<<2, int32(159), G)
	goto o
p:
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao+40))) = Q
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = l1 & -4096
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o&2 == 0 {
		goto q
	}
	p = o
r:
	al = base.B2i32(n == 2)
	if n == 2 {
		goto s
	}
	q = 8
t:
	if p&q == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Q = Fn1046(m, J)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto p
	}
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(h)+3456))
	N = o | 2
	if L != 0 {
		goto w
	}
	O = N
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+3456)) = e
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = ak
	goto r
w:
	O = int32(uint32(L)>>8)&16777200 | N&15
	goto x
s:
	q = 4
	goto t
u:
	if n == 2 {
		goto y
	}
	P = -9
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p&P | q
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+3460)) = uint8(am)
	goto v
y:
	P = -5
	goto z
}
func Fn3571(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ac, ad, v, w, k, x, h, ae, l, af, d, y, ag, ah, z int32
	var A, B, n, ai, aj, ak, al, C, D, o, am, E, an, ao, ap, aq int32
	var p, F, ar, as, G, at, H, au, av, I, J, aw, ax, ay, az, aA int32
	var c, K, aB, L, e, f, q, N, O, r, s, aC, P, Q, R, S int32
	var t, T, U, V, W, u, i, aD, X, Y, Z, aa, g, aE, ab, aF int32
	var aG, aH, aI int32
	_, _, _ = aj, an, ay
	j = l1 & -1048576
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+32))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if v == 1 {
		goto d
	}
	w = int32(uint32(l1) >> 3)
	k = int32(1) << (uint(w) % 32)
	x = j - -64
	h = x + int32(uint32(l1)>>6)&16380 - 256
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if k&ae != 0 {
		goto d
	}
	if int32(1)<<(uint(v)%32)&12 != 0 {
		goto h
	}
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if av&k != 0 {
		goto a
	}
	I = 1
	J = w&131071 + I
	aw = 0
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(J)>>3)&32764-256)))))
	if int32(uint32(ax)>>(uint(J)%32))&I == aw {
		goto a
	}
	ay = 0
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	aA = int32(int64(az) | int64(k))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(aA))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == aB {
		goto i
	}
	ab = K
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aF+ab<<2))) = l1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG + 1
a:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aI)
d:
	m.StepsLeft = b
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = *(*int32)(unsafe.Add(a, uint32(l)+104))
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = l1 & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if ag != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	z = int32(uint32(l1) >> 3)
	A = int32(1) << (uint(z) % 32)
	B = y - -64
	n = B + int32(uint32(l1)>>6)&16380 - 256
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if A&ai != 0 {
		goto b
	}
	if ah == 2 {
		goto k
	}
	C = 1
	D = z&131071 + C
	o = B + int32(uint32(D)>>3)&32764 - 256
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	E = C << (uint(D) % 32)
	if am&E != 0 {
		goto b
	}
	an = 0
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	ap = int32(int64(ao) | int64(E))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(ap))
l:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(aq) < uint32(p+1) {
		goto m
	}
	G = p
n:
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(at+G<<2))) = l1 | H
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = au + H
o:
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = af
	goto a
b:
	goto o
k:
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	al = int32(int64(ak) | int64(A))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(al))
	goto l
p:
	m.StepsLeft = b - 1
	Fn3529(m, d, l1)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	F = 0
	m.StepsLeft = b - 1
	ar = Fn3528(m, d+36, int32(1)<<(uint(F-base.I32_clz(p))%32))
	a = m.M
	b = m.StepsLeft
	if ar == F {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+48))
	G = as
	goto n
q:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aH)
	goto a
i:
	L = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 4 {
		goto r
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 0 {
		goto t
	}
e:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	g = R
c:
	if g == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = aE
	goto j
f:
	g = aa
	goto c
g:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aa = 1
	goto f
u:
	t = 1
	T = 0
	U = 3
	V = f << (uint(U) % 32)
	W = f<<(uint(t)%32) | base.B2i32(uint32(U) < uint32(t<<(uint(T-base.I32_clz(V-t))%32)-V))
	m.StepsLeft = b - 1
	u = Fn1061(m, W<<2)
	a = m.M
	b = m.StepsLeft
	if u == T {
		aa = L
		goto f
	}
	i = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(i+u))) = aD
	X = i + 4
	if uint32(e+X) < uint32(e+f<<2) {
		i = X
		goto v
	}
	Y = u
	Z = W
	goto g
w:
	m.StepsLeft = b - 1
	S = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		Y = S
		Z = 1
		goto g
	}
	g = 0
	goto c
r:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto w
	}
	if uint32(f) < 268435456 {
		goto u
	}
	g = 0
	goto c
s:
	g = 0
	goto c
t:
	O = 4
	r = q
	s = O
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	P = 4
	Q = s + P
	if uint32(Q) < uint32(N<<2+O) {
		r = r + P
		s = Q
		goto x
	}
	goto e
	goto e
}
func Fn3576(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, P, r, s, j, t, g, Q, k, R, S, T, u, v, U int32
	var V, W, X, Y, c, w, Z, x, d, e, l, y, z, n, o, aa int32
	var A, B, C, D, p, E, F, G, H, q, h, ab, I, J, K, L int32
	var f, ac, N, ad, ae, af, ag int32
	_ = W
	i = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+32))
	r = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	j = int32(1) << (uint(s) % 32)
	t = i - -64
	g = t + int32(uint32(l1)>>6)&16380 - 256
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if j&Q != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if T&j != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	U = 0
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(V)>>(uint(v)%32))&u == U {
		goto a
	}
	W = 0
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	Y = int32(int64(X) | int64(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(Y))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == Z {
		goto h
	}
	N = w
i:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ad+N<<2))) = l1 | 3
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 1
a:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ag)
c:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(k)+104))
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn3536(m, S, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = R
	goto a
j:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(af)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	f = C
b:
	if f == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = ac
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	p = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(p)%32) | base.B2i32(uint32(F) < uint32(p<<(uint(E-base.I32_clz(G-p))%32)-G))
	m.StepsLeft = b - 1
	q = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if q == E {
		L = x
		goto e
	}
	h = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+h)))
	*(*int32)(unsafe.Add(a, uint32(h+q))) = ab
	I = h + 4
	if uint32(d+I) < uint32(d+e<<2) {
		h = I
		goto o
	}
	J = q
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	n = l
	o = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	A = 4
	B = o + A
	if uint32(B) < uint32(y<<2+z) {
		n = n + A
		o = B
		goto q
	}
	goto d
	goto d
}
func Fn3590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, P, r, s, i, t, j, Q, k, R, S, T, u, v, U int32
	var V, W, c, w, X, x, d, e, l, y, z, n, o, Y, A, B int32
	var C, D, p, E, F, G, H, q, g, Z, I, J, K, L, f, aa int32
	var N, ab, ac, ad, ae int32
	_ = W
	h = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+32))
	r = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	i = int32(1) << (uint(s) % 32)
	t = h - -64
	j = t + int32(uint32(l1)>>6)&16380 - 256
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if i&Q != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if T&i != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	U = 0
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(V)>>(uint(v)%32))&u == U {
		goto a
	}
	W = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == X {
		goto h
	}
	N = w
i:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ab+N<<2))) = l1 | 3
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac + 1
a:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ae)
c:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(k)+104))
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn3547(m, S, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = R
	goto a
j:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ad)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	f = C
b:
	if f == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = aa
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	p = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(p)%32) | base.B2i32(uint32(F) < uint32(p<<(uint(E-base.I32_clz(G-p))%32)-G))
	m.StepsLeft = b - 1
	q = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if q == E {
		L = x
		goto e
	}
	g = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+g)))
	*(*int32)(unsafe.Add(a, uint32(g+q))) = Z
	I = g + 4
	if uint32(d+I) < uint32(d+e<<2) {
		g = I
		goto o
	}
	J = q
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	n = l
	o = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	A = 4
	B = o + A
	if uint32(B) < uint32(y<<2+z) {
		n = n + A
		o = B
		goto q
	}
	goto d
	goto d
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, X, r, s, t, u, Y, Z, f, v, w, x, y, g int32
	var aa, ab, ac, ad, z, A, h, ae, B, af, ag, ah, ai, d, C, aj int32
	var ak, D, E, F, i, al, am, an, ao, G, H, j, ap, I, aq, ar int32
	var as, at, k, J, au, av, K, aw, L, ax, e, N, ay, az, O, P int32
	var Q, l, aA, aB, aC, aD, R, S, n, aE, T, aF, aG, aH, aI, o int32
	var U, aJ, aK, V, aL, W, aM int32
	_, _, _, _, _, _ = ab, af, am, aq, aB, aF
	p = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == p {
		goto d
	}
	q = c & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(q)+32))
	r = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if s == 2 {
		goto e
	}
	t = base.B2i32(r == 3)
f:
	if t != 1 {
		goto d
	}
	u = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y == u {
		goto g
	}
	f = u
	v = p
h:
	w = int32(uint32(c) >> 3)
	x = int32(1) << (uint(w) % 32)
	y = q - -64
	g = y + int32(uint32(c)>>6)&16380 - 256
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if x&aa != 0 {
		goto a
	}
	if s == 2 {
		goto i
	}
	z = 1
	A = w&131071 + z
	h = y + int32(uint32(A)>>3)&32764 - 256
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	B = z << (uint(A) % 32)
	if ae&B != 0 {
		goto a
	}
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	ah = int32(int64(ag) | int64(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(ah))
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(e) < 2 {
		goto a
	}
	N = e & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if ay != 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	O = int32(uint32(e) >> 3)
	P = int32(1) << (uint(O) % 32)
	Q = N - -64
	l = Q + int32(uint32(e)>>6)&16380 - 256
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if P&aA != 0 {
		goto b
	}
	if az == 2 {
		goto m
	}
	R = 1
	S = O&131071 + R
	n = Q + int32(uint32(S)>>3)&32764 - 256
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	T = R << (uint(S) % 32)
	if aE&T != 0 {
		goto b
	}
	aF = 0
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	aH = int32(int64(aG) | int64(T))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(aH))
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aI) < uint32(o+1) {
		goto o
	}
	V = o
p:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(aL+V<<2))) = e | W
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aM + W
a:
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = v
d:
	m.StepsLeft = b
	return 1
e:
	t = base.B2i32(int32(1)<<(uint(r)%32)&140 != 0)
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	v = Z
	goto h
i:
	ab = 0
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	ad = int32(int64(ac) | int64(x))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ad))
	goto j
k:
	C = d & -1048576
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj != 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	D = int32(uint32(d) >> 3)
	E = int32(1) << (uint(D) % 32)
	F = C - -64
	i = F + int32(uint32(d)>>6)&16380 - 256
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if E&al != 0 {
		goto c
	}
	if ak == 2 {
		goto q
	}
	G = 1
	H = D&131071 + G
	j = F + int32(uint32(H)>>3)&32764 - 256
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	I = G << (uint(H) % 32)
	if ap&I != 0 {
		goto c
	}
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	as = int32(int64(ar) | int64(I))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(as))
r:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(at) < uint32(k+1) {
		goto s
	}
	K = k
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(aw+K<<2))) = d | L
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax + L
u:
	goto l
c:
	goto u
q:
	am = 0
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	ao = int32(int64(an) | int64(E))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(ao))
	goto r
v:
	m.StepsLeft = b - 1
	Fn3529(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	J = 0
	m.StepsLeft = b - 1
	au = Fn3528(m, l0+36, int32(1)<<(uint(J-base.I32_clz(k))%32))
	a = m.M
	b = m.StepsLeft
	if au == J {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	K = av
	goto t
b:
	goto a
m:
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	aD = int32(int64(aC) | int64(P))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(aD))
	goto n
w:
	m.StepsLeft = b - 1
	Fn3529(m, l0, e)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	U = 0
	m.StepsLeft = b - 1
	aJ = Fn3528(m, l0+36, int32(1)<<(uint(U-base.I32_clz(o))%32))
	a = m.M
	b = m.StepsLeft
	if aJ == U {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = aK
	goto p
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aD, i, j, F, d, G, H, aE, aF, I, J, aG, k, K, aH int32
	var q, aI, L, aJ, N, O, P, Q, g, h, aK, R, l, aL, S, T int32
	var aM, aN, aO, aP, aQ, aR, r, n, aS, f, U, c, V, W, aT, X int32
	var aU, Y, s, t, Z, u, aa, ab, aV, aW, ac, ad, ae, af, ag, v int32
	var ah, ai, o, aj, ak, p, w, al, am, x, an, ao, ap, y, aq, z int32
	var A, B, aX, ar, as, at, au, av, aY, aw, ax, aZ, a0, ay, a1, az int32
	var a2, aA, a3, a4, a5, a6, a7, C, aB, a8, a9, ba, D, bb, bc, e int32
	var aC int64
	_ = bb
	E = 0
	aD = m.G0
	i = aD - 16
	m.G0 = i
	j = l1 & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	d = (l2 + 7) & -8
	if base.B2i32(F == E)|base.B2i32(1024 < uint32(d)) == E {
		goto h
	}
	q = F
i:
	if q == 0 {
		L = j + 32
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	L = aI & -4
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 1
	O = 0
	if d == O {
		g = O
		goto d
	}
	aC = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(N)
	P = base.I32_wrap_i64(aC)
	if uint32(d|N) < 65536 {
		g = P
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(aC)>>32)) != 0 {
		goto k
	}
	Q = P
l:
	g = Q
d:
	m.StepsLeft = b - 1
	h = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	R = 0
	if base.B2i32(aK&3 == R)|base.B2i32(g == R) != 0 {
		goto e
	}
	base.MemoryFill(m, h, int32(0), g)
e:
	if h == 0 {
		goto m
	}
	f = h
	U = q
n:
	if U == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	c = l0 + 40
	V = i + 12
	W = 0
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = 32 - Y
	t = int32(1) << (uint(s) % 32)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z != 0 {
		goto o
	}
	u = W
p:
	if uint32(int32(uint32(u*3)>>2)) <= uint32(X+aU) {
		goto q
	}
	ae = Y
	af = s
	ag = t
	v = Z
r:
	ah = -2
	ai = aT * -480352335
	if uint32(ai) <= 1 {
		goto s
	}
	o = ai & ah
t:
	aj = int32(uint32(o) >> (uint(ae) % 32))
	ak = 2
	p = v + aj<<(uint(ak)%32)
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(w) < uint32(ak) {
		goto u
	}
	am = -1
	x = 1
	an = p
	ao = aj
	ap = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ap | y
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = (x + ao) & int32(int64(am<<(uint(af)%32))^int64(am))
	A = aq + z<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(y) < uint32(B) {
		x = x + y
		an = A
		ao = z
		ap = B
		goto v
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = 2
	as = A
	at = B
	au = aq + int32(1)<<(uint(32-aX)%32)<<(uint(ar)%32) + z<<(uint(ar)%32)
w:
	av = 1
	if at == av {
		goto x
	}
	ax = o
y:
	*(*int32)(unsafe.Add(a, uint32(as))) = ax
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0 + 1
	ay = av
z:
	if ay != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	e = 0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return e
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = G + d
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aE) < uint32(H) {
		goto B
	}
	k = G
	K = H
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	if d == 0 {
		e = k
		goto a
	}
	base.MemoryFill(m, k, int32(0), d)
	e = k
	goto a
f:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	q = aH
	goto i
B:
	m.StepsLeft = b - 1
	aF = Fn3680(m, l0)
	a = m.M
	b = m.StepsLeft
	if aF != 99 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = I + d
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aG) < uint32(J) {
		goto f
	}
	k = I
	K = J
	goto C
k:
	Q = -1
	goto l
m:
	l = 0
	aL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aL+172)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)+68))
	if S != aM {
		r = l
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if aO != 0 {
		r = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, T+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if n == 0 {
		e = l
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	f = n
	U = aS
	goto n
b:
	n = r
	goto c
D:
	m.StepsLeft = b - 1
	aR = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	r = aR
	goto b
F:
	m.StepsLeft = b - 1
	aQ = Fn1064(m, l, d)
	a = m.M
	b = m.StepsLeft
	n = aQ
	goto c
E:
	m.StepsLeft = b - 1
	aP = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	n = aP
	goto c
o:
	u = t
	goto p
q:
	aa = 2
	if uint32(X) < uint32(int32(uint32(u)>>(uint(aa)%32))) {
		goto G
	}
	ab = t
H:
	m.StepsLeft = b - 1
	aV = Fn1135(m, c, ab)
	a = m.M
	b = m.StepsLeft
	if aV == 2 {
		ay = W
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ad = 32 - ac
	ae = ac
	af = ad
	ag = int32(1) << (uint(ad) % 32)
	v = aW
	goto r
G:
	ab = aa << (uint(s) % 32)
	goto H
s:
	o = ah
	goto t
u:
	if v != 0 {
		goto I
	}
	al = 0
J:
	as = p
	at = w
	au = p + al<<2
	goto w
I:
	al = ag
	goto J
x:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY - aw
	ax = o | aw
	goto y
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = a1 + d
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = az
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(az) <= uint32(a2<<3) {
		e = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if a4 == 3 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if a5 != 99 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = a7 - 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aB) <= uint32(C) {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+C<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9 - -1048576
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	D = *(*int32)(unsafe.Add(a, uint32(ba)+68))
	bb = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(D)+1260)), base.Ui32(int32(1))))
	bc = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D)+1276)), uint32(bc))
	m.StepsLeft = b - 1
	Fn7353(m, D)
	a = m.M
	b = m.StepsLeft
g:
	e = f
	goto a
K:
	m.StepsLeft = b - 1
	Fn10874(m, C, aB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, c, d, e, n, o, b, f, g, h, p, q, i float64
	var z, A, B, C, r, s, j, D, E, k, t int32
	var F, u, v, l, w int64
	if uint32(l1) <= 1048575 {
		x = *(*float64)(unsafe.Add(a, uint32(l2)+48))
		b = x
	} else {
		z = 0
		A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l3)))))
		if A == z {
			y = *(*float64)(unsafe.Add(a, uint32(l2)+48))
			b = y
		} else {
			c = *(*float64)(unsafe.Add(a, uint32(l2)+56))
			d = base.F64_convert_i32_u(l1)
			B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
			e = base.F64_convert_i32_u(B)
			if base.F64_lt(d, e) != 0 {
				b = c
			} else {
				n = *(*float64)(unsafe.Add(a, uint32(l2)+64))
				C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
				o = base.F64_convert_i32_u(C)
				if base.F64_lt(d, o) == 0 {
					b = n
				} else {
					b = base.F64_add(c, base.F64_mul(base.F64_sub(n, c), base.F64_div(base.F64_sub(d, e), base.F64_sub(o, e))))
				}
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(r) < uint32(l1) {
		s = l1
	} else {
		s = r
	}
	j = base.I32_trunc_sat_f64_u(base.F64_mul(b, base.F64_convert_i32_u(s)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	u = F + base.I64_extend_i32_u(j)
	f = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	g = base.F64_convert_i32_u(l1)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = base.F64_convert_i32_u(D)
	if base.F64_lt(g, h) != 0 {
		i = f
	} else {
		p = *(*float64)(unsafe.Add(a, uint32(l2)+32))
		E = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		q = base.F64_convert_i32_u(E)
		if base.F64_lt(g, q) == 0 {
			i = p
		} else {
			i = base.F64_add(f, base.F64_mul(base.F64_sub(p, f), base.F64_div(base.F64_sub(g, h), base.F64_sub(q, h))))
		}
	}
	v = base.I64_trunc_sat_f64_u(base.F64_mul(i, base.F64_convert_i32_u(j)))
	if uint64(v) < uint64(u) {
		l = u
	} else {
		l = v
	}
	if 4294967295 <= uint64(l) {
		w = 4294967295
	} else {
		w = l
	}
	k = base.I32_wrap_i64(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(t == -1)|base.B2i32(uint32(t) <= uint32(k)) == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	} else {
	}
	return
}
func Fn3730(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, A, b, o, B, f, C, p, D, E, F, G, H, g, I, q int32
	var J, r, d, K, l, L, h, N, O, s, P, i, Q, R, j, S int32
	var t, u, v, T, U, V, w, x, y, W, X, Y, n, z, k int64
	e = l1
	A = m.G0
	b = A - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if o == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o-1))))
	H = m.G0
	g = H - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = c - 1
	q = Fn918(m, I, 1, g+8)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = *(*int64)(unsafe.Add(a, uint32(g)+8))
	x = 1000000000
	y = base.I64_div_u_s(w, x)
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	W = w - y*x
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(W)
e:
	m.G0 = g + 16
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)))
	n = X + Y*1000000000
	r = 127
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if G == r {
		goto f
	}
	if d == 0 {
		s = r
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(K+d-1))))
	if 127 <= uint32(l) {
		s = l
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0 - -64 + l<<3)))
	if uint64(z) <= uint64(n) {
		goto g
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2308)) = uint8(L)
	h = d
	k = z
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	*(*uint8)(unsafe.Add(a, uint32(N+h))) = uint8(e)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = O + 1
	if !(127 <= uint32(e)) {
		*(*int64)(unsafe.Add(a, uint32(l0+e<<3)+64)) = k
		m.G0 = b + 16
		m.StepsLeft = c
		return
	}
	R = m.G0
	j = R - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	m.StepsLeft = c - 1
	S = Fn10873(m, 8584077, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = S
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G0
	i = P - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	m.StepsLeft = c - 1
	Q = Fn10873(m, 8584077, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G0
	f = B - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = c - 1
	p = Fn918(m, C, 1, f+8)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	t = *(*int64)(unsafe.Add(a, uint32(f)+8))
	u = 1000000000
	v = base.I64_div_u_s(t, u)
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	T = t - v*u
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(T)
i:
	m.G0 = f + 16
	U = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	h = E
	k = U + V*1000000000
	goto a
h:
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(D+40))) = p
	goto i
d:
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(J+40))) = q
	goto e
f:
	h = d
	k = n
	goto a
g:
	h = d
	k = n
	goto a
}
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, g, j, s, ak, C, d, D, e, al, t, k, u, l, h int32
	var E, F, G, H, I, n, J, am, v, K, L, N, an, ao, O, P int32
	var ap, aq, ar, as, Q, w, o, R, S, i, T, U, V, W, c, X int32
	var Y, Z, x, p, at, q, au, av, r, y, z, A, aw, ax, B, f int32
	var ay, az, aA, aa, aB, ab, aC, aD, ac, ad, ae, af, ag, ah, aE, aF int32
	var aG int32
	var aH int64
	ai = l1
	aj = m.G0
	g = aj - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = j + 8
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(ak-C) < uint32(s) {
		goto f
	}
	O = j
	P = C
g:
	ap = 19
	*(*uint8)(unsafe.Add(a, uint32(P+O))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+1))) = uint8(ai)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = as + 4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	if l2 != 0 {
		goto h
	}
	w = l0 + 72
i:
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	if o&1 != 0 {
		goto j
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q << (uint(af) % 32)
	if uint32(o) < 4294967294 {
		goto k
	}
	ag = 0
l:
	ah = ag
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aE+aF+4))) = ah
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aG + 8
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	d = l0 + 32
	D = 1024
	if uint32(s) < uint32(D) {
		e = D
		goto b
	}
	if uint32(s) <= 1048576 {
		e = int32(1) << (uint(0-base.I32_clz(j+7)) % 32)
		goto b
	}
	e = (j + 1048583) & -1048576
b:
	al = m.G0
	t = al - 32
	m.G0 = t
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = k - u
	if uint32(l) < uint32(e) {
		goto n
	}
	if uint32(l) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + u
a:
	m.G0 = t + 32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = an
	P = ao
	goto g
o:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = e - l
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(h) <= uint32(E-k) {
		goto p
	}
	if e < 0 {
		goto o
	}
	F = E - u
	G = F << 1
	if uint32(e) < uint32(G) {
		goto q
	}
	H = e
r:
	if 1073741823 <= uint32(F) {
		goto s
	}
	I = H
t:
	m.StepsLeft = b - 1
	n = Fn3894(m, t+12, I, l, l0+48)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J + h
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = am + (v - K)
	N = K - v
	if N != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aH
	goto a
p:
	if h != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k + h
	goto a
y:
	base.MemoryFill(m, k, int32(0), h)
	goto z
q:
	H = G
	goto r
s:
	I = 2147483647
	goto t
u:
	base.MemoryFill(m, J, int32(0), h)
	goto v
w:
	base.MemoryCopy(m, L, v, N)
	goto x
h:
	w = l2
	goto i
j:
	R = int32(uint32(o) >> 1)
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	S = g + 8
	i = l0 + 56
	T = g + 4
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	c = U
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W < X {
		goto B
	}
	if W <= X {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z != 0 {
		c = Z
		goto c
	}
	x = c
	p = c + 4
d:
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(au) <= 23 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = (0-y)&7 + y
	A = z + 24
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aw) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	if z != 0 {
		f = z
		goto E
	}
e:
	m.StepsLeft = b - 1
	ax = Fn2611(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = ax
F:
	if B == 0 {
		goto G
	}
	f = B
E:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aa != 0 {
		goto H
	}
	ab = f
I:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aC, ab)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD + ac
	ad = f
	ae = ac
J:
	*(*uint8)(unsafe.Add(a, uint32(S)+4)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(S))) = ad
	ah = R
	goto m
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	V = l0 + 60
	x = V
	p = V
	goto d
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 0 {
		c = Y
		goto c
	}
	x = c
	p = c
	goto d
C:
	ad = c
	ae = 0
	goto J
D:
	m.StepsLeft = b - 1
	av = Fn2612(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = av
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = aB
	goto I
k:
	ag = int32(uint32(o) >> (uint(af) % 32))
	goto l
}
func Fn4067(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, c, q, b, e, g, i, r, j, k, s, l, t, h, u, n int32
	var v, w, x, y, z, A, B, o, C, p, D int32
	f = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(q)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(i) <= uint32(g) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(f) <= uint32(r) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if n&3 != 0 {
		goto b
	}
	v = n | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = d - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, c, l0)
	a = m.M
	d = m.StepsLeft
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	z = y&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(z)
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto e
	}
f:
	m.G0 = f
	m.StepsLeft = d
	return
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j != 0 {
		goto g
	}
h:
	h = 1
c:
	if uint32(i) <= uint32(g) {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+92+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if uint32(u) < uint32(f) {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto b
g:
	k = 2
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = *(*int32)(unsafe.Add(a, uint32(s)+568))
	if l == 0 {
		h = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+296))
	if t != l {
		h = k
		goto c
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	goto j
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(B)+19)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C == 1 {
		goto k
	}
	p = o & 65280
l:
	D = p | o&255
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(D)
	goto f
k:
	p = -256
	goto l
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bh, g, Y, q, bi, bj, r, z, A, B, bk, bl, C, c, bm int32
	var D, E, bn, Z, bo, F, aa, bp, ab, G, ac, bq, br, ad, ae, H int32
	var I, af, bs, bt, J, ag, bu, s, ah, bv, ai, K, j, aj, e, L int32
	var k, l, n, d, o, f, N, ak, al, am, h, O, P, an, Q, bw int32
	var ao, ap, aq, R, ar, as, i, bx, at, au, av, by, aw, ax, bz, ay int32
	var az, bA, aA, aB, aC, bB, aD, aE, S, T, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, p, aN, aO, aP, aQ, U, aR, aS, aT, t, u, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, v, w, a5, a6, a7, a8, V, a9 int32
	var W, ba, bb, bC, x, bc, bd int32
	var bD, bE, be, X, bf, bF, bG, bH, bI, bJ, bg, bK, bL, bM, bN, bO int64
	var bP int64
	y = 0
	bh = m.G0
	g = bh - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y == y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(bi) <= 11 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	A = (0-z)&7 + z
	B = A + 12
	bk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(bk) < uint32(B))|base.B2i32(uint32(B) < uint32(z)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	if A != 0 {
		c = A
		goto g
	}
c:
	m.StepsLeft = b - 1
	bl = Fn2611(m, q, 12)
	a = m.M
	b = m.StepsLeft
	C = bl
h:
	if C == 0 {
		goto i
	}
	c = C
g:
	bm = *(*int32)(unsafe.Add(a, uint32(g+12)))
	D = *(*int32)(unsafe.Add(a, uint32(g+8)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E < D {
		goto j
	}
	Z = 0
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bo != 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s < 2 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bv
	K = ah + 8
	j = 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int64)(unsafe.Add(a, uint32(K)))
	if uint32(ai+1) < uint32(base.I32_wrap_i64(be)) {
		goto o
	}
	if j == s {
		goto b
	}
	e = j
	L = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int64)(unsafe.Add(a, uint32(k+L<<3)))
	l = base.I32_wrap_i64(int64(uint64(X) >> 32))
	n = base.I32_wrap_i64(X)
	d = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d << 3
	f = d
	N = k - 8 + o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 0
	if f <= ak {
		h = ak
		goto s
	}
	bf = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint32(l+1) < uint32(base.I32_wrap_i64(bf)) {
		goto t
	}
	al = 1
	am = f - al
	if uint32(n) <= uint32(base.I32_wrap_i64(int64(uint64(bf)>>32))+al) {
		f = am
		N = N - 8
		goto r
	}
	h = am + 1
s:
	if d == h {
		goto u
	}
	aE = h << 3
	S = k + aE
	T = h + 1
	if d == T {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o+k-4)))
	if uint32(l) < uint32(aJ) {
		goto w
	}
	aK = l
x:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(n) < uint32(aL) {
		goto y
	}
	aM = aL
z:
	if e <= d {
		goto a
	}
	p = e - d
	if d <= h {
		goto A
	}
	a1 = 0
	if d+1 != e {
		goto B
	}
	a9 = a1
C:
	W = 3
	ba = a9 << (uint(W) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int64)(unsafe.Add(a, uint32(bb+d<<(uint(W)%32)+ba)))
	*(*int64)(unsafe.Add(a, uint32(ba+(bb+T<<(uint(W)%32))))) = bP
a:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(bC+aE))) = base.I64_extend_i32_u(aM) | base.I64_extend_i32_u(aK)<<32
	x = e - d + h + 1
d:
	bc = L + 1
	if bc < s {
		e = x
		L = bc
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
b:
	bd = c
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return bd
e:
	bd = 0
	goto D
i:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	bj = Fn2612(m, q, 12)
	a = m.M
	b = m.StepsLeft
	C = bj
	goto h
j:
	m.StepsLeft = b - 1
	bn = Fn4037(m, bm, D)
	a = m.M
	b = m.StepsLeft
	Z = bn
	goto k
l:
	F = y
	aa = y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = bp + F
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G < ac {
		goto F
	}
	bE = *(*int64)(unsafe.Add(a, uint32(ab)))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = 1
	ae = ac<<(uint(ad)%32) | ad
	m.StepsLeft = b - 1
	H = Fn11164(m, br, ae, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < I {
		goto G
	}
	J = I
H:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	*(*int64)(unsafe.Add(a, uint32(H+J<<3))) = bE
I:
	ag = aa + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(bu) {
		F = F + 8
		aa = ag
		goto E
	}
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(bq+G<<3))) = bD
	goto I
G:
	af = I << 3
	if af != 0 {
		goto J
	}
K:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = bt
	goto H
J:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, H, bs, af)
	goto K
o:
	aj = j + 1
	if s != aj {
		ai = base.I32_wrap_i64(int64(uint64(be) >> 32))
		K = K + 8
		j = aj
		goto n
	}
	goto b
t:
	d = f - 1
	goto q
u:
	if d < e {
		goto L
	}
	aD = k
M:
	*(*int64)(unsafe.Add(a, uint32(aD+d<<3))) = X
	x = e + 1
	goto d
L:
	O = e - d
	P = O & 3
	if P != 0 {
		goto N
	}
	R = O
O:
	if uint32(d-e) <= 4294967292 {
		goto P
	}
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = bB
	goto M
N:
	an = P
	Q = e << 3
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bw + Q
	ap = 8
	bF = *(*int64)(unsafe.Add(a, uint32(ao-ap)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = bF
	aq = an - 1
	if aq != 0 {
		an = aq
		Q = Q - ap
		goto R
	}
	R = O - P
	goto O
P:
	ar = 3
	as = R + 4
	i = R<<(uint(ar)%32) + d<<(uint(ar)%32) - 32
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bx + i
	au = 32
	av = 24
	bG = *(*int64)(unsafe.Add(a, uint32(at+av)))
	*(*int64)(unsafe.Add(a, uint32(at+au))) = bG
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = by + i
	ax = 16
	bH = *(*int64)(unsafe.Add(a, uint32(aw+ax)))
	*(*int64)(unsafe.Add(a, uint32(aw+av))) = bH
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bz + i
	az = 8
	bI = *(*int64)(unsafe.Add(a, uint32(ay+az)))
	*(*int64)(unsafe.Add(a, uint32(ay+ax))) = bI
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bA + i
	bJ = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(aA+az))) = bJ
	aB = 4
	aC = as - aB
	if aB < aC {
		as = aC
		i = i - au
		goto S
	}
	goto Q
v:
	bg = *(*int64)(unsafe.Add(a, uint32(S)))
	aF = base.I32_wrap_i64(int64(uint64(bg) >> 32))
	if uint32(aF) < uint32(l) {
		goto T
	}
	aG = aF
U:
	aH = base.I32_wrap_i64(bg)
	if uint32(n) < uint32(aH) {
		goto V
	}
	aI = aH
W:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(aG)<<32 | base.I64_extend_i32_u(aI)
	x = e
	goto d
T:
	aG = l
	goto U
V:
	aI = n
	goto W
w:
	aK = aJ
	goto x
y:
	aM = n
	goto z
A:
	if p&1 != 0 {
		goto X
	}
	U = p
Y:
	if e == d+1 {
		goto a
	}
	aR = U << 3
	aS = 0
	if aS < f {
		goto Z
	}
	aT = aS
aa:
	t = aR + aT<<3
	u = aR + o - 8
	aU = U + 2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = *(*int64)(unsafe.Add(a, uint32(u+aV)))
	*(*int64)(unsafe.Add(a, uint32(aV+t))) = bL
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = 8
	bM = *(*int64)(unsafe.Add(a, uint32(u+aW-aX)))
	*(*int64)(unsafe.Add(a, uint32(aW+t-aX))) = bM
	aY = 16
	aZ = 2
	a0 = aU - aZ
	if aZ < a0 {
		t = t - aY
		u = u - aY
		aU = a0
		goto ab
	}
	goto a
X:
	aN = p - 1
	aO = 3
	aP = aN << (uint(aO) % 32)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int64)(unsafe.Add(a, uint32(aQ+o+aP)))
	*(*int64)(unsafe.Add(a, uint32(aP+(aQ+T<<(uint(aO)%32))))) = bK
	U = aN
	goto Y
Z:
	aT = f
	goto aa
B:
	a2 = 0
	if a2 < f {
		goto ac
	}
	a3 = a2
ad:
	a4 = a1
	v = a3<<3 + 16
	w = o
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = 8
	bN = *(*int64)(unsafe.Add(a, uint32(a5+w)))
	*(*int64)(unsafe.Add(a, uint32(a5+v-a6))) = bN
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int64)(unsafe.Add(a, uint32(a7+w+a6)))
	*(*int64)(unsafe.Add(a, uint32(a7+v))) = bO
	a8 = 16
	V = a4 + 2
	if p&-2 != V {
		a4 = V
		v = v + a8
		w = w + a8
		goto ae
	}
	if p&1 == 0 {
		goto a
	}
	a9 = V
	goto C
ac:
	a3 = f
	goto ad
}
func Fn4122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, X, i, Y, Z, aa, J, x, p, as, at, ab, au, t, y int32
	var av, z, c, aw, f, A, K, ax, ay, n, L, az, u, aA, aB, ac int32
	var j, aC, aD, r, N, B, aE, aF, ad, ae, k, O, aG, v, aH, aI int32
	var af, l, aJ, aK, s, P, C, aL, aM, ag, aN, q, aO, D, e, E int32
	var Q, F, ah, R, aP, w, ai, aj, aQ, g, ak, al, am, S, G, o int32
	var aR, aS, an, aT, ao, aU, aV, ap, aW, T, aX, aY, aZ, a0, U, a1 int32
	var a2, a3, a4, a5, a6, a7, aq, a8, a9, ba, bb, bc, V, bd, be, bf int32
	var bg, bh, bi, bj, ar, bk, bl, bm, bn, bo, bp, h, bq, H, I, br int32
	var bs, bt, bu, bv, bw, bx int64
	_, _, _, _, _, _, _ = aP, a5, a9, bh, bj, bm, bo
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W == 0 {
		goto j
	}
	i = W
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(l1) < uint32(Y) {
		goto k
	}
	if uint32(l1) <= uint32(Y) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa != 0 {
		i = aa
		goto c
	}
	J = i
	x = i + 4
d:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(at)))
	if ab != 0 {
		goto m
	}
	t = p
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(av)
	if y == t {
		goto a
	}
	z = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aw != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == c {
		goto p
	}
	if A == 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aF != 0 {
		goto e
	}
	ad = A
q:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(y == f))
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(ae)
	if f != y {
		z = f
		goto o
	}
a:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM + ag
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN + ag
b:
	q = l0 + 4
	aO = m.G0
	D = aO - 16
	m.G0 = D
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if e == 0 {
		goto f
	}
	E = e + 4
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		goto r
	}
	F = Q
	ah = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aP = base.B2i32(uint32(R) < uint32(l1))
	if uint32(R) < uint32(l1) {
		goto t
	}
	w = F
u:
	if uint32(R) < uint32(l1) {
		goto v
	}
	ai = 0
w:
	aj = *(*int32)(unsafe.Add(a, uint32(F+ai)))
	if aj != 0 {
		F = aj
		ah = w
		goto s
	}
	if w != E {
		goto x
	}
y:
	g = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(l1) < uint32(ak) {
		goto z
	}
	if uint32(l1) <= uint32(ak) {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am != 0 {
		g = am
		goto g
	}
	S = g
	G = g + 4
h:
	m.StepsLeft = b - 1
	o = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l1
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(aS)))
	if an != 0 {
		goto C
	}
	ao = o
D:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aU, ao)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV + ap
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW + ap
	T = o
i:
	aX = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aY == 1 {
		goto E
	}
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(a7)
	aq = 1
	m.StepsLeft = b - 1
	a8 = Fn3887(m, a6, D+15, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a9 = Fn658(m, a8, aX)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ba != aq {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	bc = Fn3887(m, bb, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bd = Fn3887(m, bc, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn3887(m, bd, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	bg = Fn658(m, be, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn3887(m, bg, 8478658, V)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = D + 16
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bj = Fn3887(m, bi, 8628731, 3)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, ar, l0, l2)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bo = Fn3887(m, bn, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
l:
	bp = m.G0
	h = bp + -64
	m.G0 = h
	bq = int32(*(*uint16)(unsafe.Add(a, _consts[92])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(bq)
	bs = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(h))) = bx
	H = 24
	I = 32
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(h+I))) = uint8(br)
	if uint32(H) < 16 {
		goto H
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn10871(m, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	X = d + 4
	J = X
	x = X
	goto d
k:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z != 0 {
		i = Z
		goto c
	}
	J = i
	x = i
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	t = au
	goto n
I:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != z {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto K
	}
	v = f
L:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if aH == c {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
N:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = k
	l = aI
O:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(aJ)
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(aK)
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	if P != 0 {
		goto P
	}
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == l {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
S:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	goto a
e:
	goto I
p:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 0 {
		goto T
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if ax == 0 {
		ad = K
		goto q
	}
T:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == z {
		goto U
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto V
	}
	u = f
W:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if aA == c {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = n
	j = aB
Z:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+12)) = uint8(aC)
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aD)
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto aa
	}
ab:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if aE == j {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
ad:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	goto a
U:
	ac = c
	j = f
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = az
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto ad
J:
	af = c
	l = f
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aG
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto S
B:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = E
	G = E
	goto h
t:
	w = ah
	goto u
v:
	ai = 4
	goto w
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aQ) <= uint32(l1) {
		T = w
		goto i
	}
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al != 0 {
		g = al
		goto g
	}
	S = g
	G = g
	goto h
A:
	T = g
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = aT
	goto D
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	a0 = Fn3887(m, aZ, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a1 = Fn3887(m, a0, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a2 = Fn3887(m, a1, 8573190, U)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	a4 = Fn658(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a5 = Fn3887(m, a4, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto F
}
func Fn4155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, i, s, j, k, c, d, l, t, u, e, v, n, f, o int32
	var w, p, g, x, q int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25409020
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == h {
		goto c
	}
	f = l3
d:
	if f&21 != 4 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < o {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f | 16
a:
	m.StepsLeft = b
	return l0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 < i {
		goto f
	}
	j = 1
	k = i<<(uint(j)%32) | j
	m.StepsLeft = b - 1
	c = Fn11164(m, l1, k, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < d {
		goto g
	}
	e = d
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = e + 1
	*(*int64)(unsafe.Add(a, uint32(c+e<<3))) = 4785070309113856
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = v ^ 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	f = n
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(s))) = 4785070309113856
	goto i
g:
	l = d << 3
	if l != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = u
	goto h
j:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, c, t, l)
	goto k
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = o
	g = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(x) < 65536 {
		goto a
	}
	q = p - 1
	if q != 0 {
		p = q
		g = g + 8
		goto l
	}
	goto b
	goto b
}
func Fn4162(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, g, p, k, q, r, s, f, l, t, n, h, u, v int32
	var w, c, x, i, j, y int32
	var z, A, B, C, D, E, F, G, H, I int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) < uint32(o) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = d - e
	p = g >> 4
	k = p + 1
	if uint32(k) < 268435456 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 16
	m.StepsLeft = b
	return
d:
	w = m.G0
	c = w + -64
	m.G0 = c
	x = int32(*(*uint16)(unsafe.Add(a, _consts[92])))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(x)
	D = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	E = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	F = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	if l == 0 {
		goto a
	}
	i = l
	j = 32
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(y)
	if uint32(i) < 16 {
		goto a
	}
	if 17 < uint32(j) {
		i = int32(uint32(i) >> 4)
		j = j - 1
		goto e
	}
a:
	m.StepsLeft = b - 1
	Fn10871(m, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn624(m, 8518470, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = o - e
	r = q >> 3
	if uint32(k) < uint32(r) {
		goto g
	}
	s = k
h:
	if 2147483632 <= uint32(q) {
		goto i
	}
	f = s
j:
	if f == 0 {
		goto k
	}
	if 268435456 <= uint32(f) {
		goto f
	}
	l = f << 4
	m.StepsLeft = b - 1
	t = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto d
	}
	n = t
l:
	h = n + g
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	u = h - p<<4
	if g != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + f<<4
	v = h + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.StepsLeft = b
	return
g:
	s = r
	goto h
i:
	f = 268435455
	goto j
k:
	n = 0
	goto l
m:
	base.MemoryCopy(m, u, e, g)
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn4203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, d, j, x, e, y, z, f, k, A, l, n, g, o, p int32
	var B, q, r, h, C, s, D, t, i, E, u, F, v, G, H, I int32
	_, _ = y, E
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	d = 16
	j = b + d
	x = m.G0
	e = x - d
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	m.StepsLeft = c - 1
	y = Fn1052(m, 25926168, 8634113, j)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + d
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < z {
		f = 4
		k = 0
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			A = *(*int32)(unsafe.Add(a, uint32(l1)))
			l = A + f
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			g = *(*int32)(unsafe.Add(a, uint32(l-4)))
			*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(g)
			*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(n)
			o = 65535
			p = g & o
			if uint32((g-32)&o) <= 94 {
				B = 41
				*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(B)
				*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(p)
				q = 40
			} else {
				q = 0
			}
			*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(q)
			r = 65535
			h = n & r
			if uint32((h-32)&r) <= 94 {
				C = 41
				*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(C)
				*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(h)
				s = 40
			} else {
				s = 0
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(s)
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 22
			D = m.G0
			t = 16
			i = D - t
			m.G0 = i
			*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
			m.StepsLeft = c - 1
			E = Fn1052(m, 25926168, 8637016, b)
			a = m.M
			c = m.StepsLeft
			m.G0 = i + t
			u = k + 1
			F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			if u < F {
				f = f + 8
				k = u
				continue
			}
			break
			break
		}
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+88))
	m.StepsLeft = c - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, v, l1, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return I
}
func Fn4230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, w, g, j, k, l, x, y, n, e, z, h, A, B, i int32
	var o, p, q, C, D, r, u, E, c, s, F, G, d, t, H int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(v) <= 19 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = (0-j)&7 + j
	l = k + 20
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(x) < uint32(l))|base.B2i32(uint32(l) < uint32(j)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	if k != 0 {
		e = k
		goto d
	}
a:
	m.StepsLeft = b - 1
	y = Fn2611(m, f, 20)
	a = m.M
	b = m.StepsLeft
	n = y
e:
	if n == 0 {
		goto f
	}
	e = n
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e))) = 25410332
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(A) <= 3 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = (0-o)&7 + o
	q = p + 4
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(C) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	if p != 0 {
		u = p
		goto h
	}
b:
	m.StepsLeft = b - 1
	D = Fn2611(m, h, 4)
	a = m.M
	b = m.StepsLeft
	r = D
i:
	if r == 0 {
		goto j
	}
	u = r
h:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	m.StepsLeft = b
	return e
j:
	G = m.G0
	d = G - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	t = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, t, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Fn973(m, H, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = t
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = m.G0
	c = E - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8402548
	s = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, s, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Fn973(m, F, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = s
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	w = Fn2612(m, f, 20)
	a = m.M
	b = m.StepsLeft
	n = w
	goto e
g:
	m.StepsLeft = b - 1
	B = Fn2612(m, h, 4)
	a = m.M
	b = m.StepsLeft
	r = B
	goto i
}
func Fn4258(m *base.Module, l0 int32) {
	a := m.M
	var r, b, c, s, t, i, u, j, k, l, n, v, w, o, f, d int32
	var p, e, q, g, h, x int32
	r = m.G0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b < c {
		goto b
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
c:
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(r) < uint32(s) {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	o = 0
	f = 1
	d = b + f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(p+b<<(uint(f)%32)))))
	if base.B2i32((v|base.B2i32(w&144 != o))&f == o)|base.B2i32(c <= d)|base.B2i32(e&64512 != 55296) != 0 {
		g = e
		h = d
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+d<<1))))
	if q&64512 != 56320 {
		g = e
		h = d
		goto a
	}
	g = e<<10 + q - 56613888
	h = b + 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	return
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if t != 0 {
		goto c
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(i)
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	k = -1
	if 65535 < uint32(j) {
		goto e
	}
	l = k
f:
	if j == 2097152 {
		goto g
	}
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + b
	return
e:
	l = -2
	goto f
g:
	n = k
	goto h
}
func Fn4268(m *base.Module, l0 int32) {
	a := m.M
	var r, h, d, e, s, t, i, u, j, k, l, n, o, b, c, v int32
	var w, p, q, f, g, x int32
	r = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d < e {
		goto b
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e + 1
c:
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(r) < uint32(s) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o+d<<1))))
	c = h + 2
	if e <= c {
		f = b
		g = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	p = 0
	if base.B2i32((v|base.B2i32(w&144 != p))&1 == p)|base.B2i32(b&64512 != 55296) != 0 {
		f = b
		g = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o+c<<1))))
	if q&64512 != 56320 {
		f = b
		g = c
		goto a
	}
	f = b<<10 + q - 56613888
	g = h + 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	return
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if t != 0 {
		goto c
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(i)
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	k = -1
	if 65535 < uint32(j) {
		goto e
	}
	l = k
f:
	if j == 2097152 {
		goto g
	}
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + d
	return
e:
	l = -2
	goto f
g:
	n = k
	goto h
}
func Fn4408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, X, Y, r, s, Z, aa, C, D, E, F, h, ab, t, i int32
	var ac, u, G, H, ad, I, J, ae, af, ag, d, K, ah, L, j, N int32
	var v, o, O, ai, w, P, aj, x, Q, e, ak, al, R, am, y, an int32
	var S, T, ao, k, ap, f, l, p, aq, z, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, A, aB, n, aC, aD, U, aE, aF, aG, q, aH int32
	var V, g, B int64
	W = m.G0
	c = W - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(X) < uint32(Y) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G0
	q = aG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	m.StepsLeft = b - 1
	aH = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = aH
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, r, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn4943(m, l2, r, 0)
	a = m.M
	b = m.StepsLeft
	if V&-4294967296 != -493921239040 {
		goto i
	}
	s = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 32
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aa != 0 {
		goto j
	}
	R = s
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(R) | -493921239040
	am = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	y = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(T) <= uint32(y) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	k = ao + y<<3
	ap = m.G0
	f = ap - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(g)
	p = l & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if ar == 0 {
		goto b
	}
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(as)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if at == 1 {
		goto l
	}
m:
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, ay, l, aA)
	a = m.M
	b = m.StepsLeft
b:
	B = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(k))) = B
	if uint64(B) < 18446743571198377984 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B)&-1048576)))
	if A == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(g) {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, A, A, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	U = 1
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.G0 = c + 32
	m.StepsLeft = b
	return U
j:
	C = 0
	D = c + 28
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == C {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	L = 0
	m.StepsLeft = b - 1
	j = Fn5350(m, l1, F, int32(uint32(ah&8)>>3), L)
	a = m.M
	b = m.StepsLeft
	if j == L {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if N == o {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if e == 0 {
		U = C
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = ak ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(al))
	R = e
	goto k
q:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1313)))
	if ab != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ag = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = ag
d:
	if d == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	K = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(K))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	e = d
	goto c
t:
	t = h + 1424
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	G = u + 24
	if !(uint32(G) <= uint32(ac)) {
		m.StepsLeft = b - 1
		af = Fn3395(m, l1, 1, 42, 16, t)
		a = m.M
		b = m.StepsLeft
		d = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	H = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = t | H
	ad = *(*int32)(unsafe.Add(a, uint32(h)+1440))
	I = ad + H
	*(*int32)(unsafe.Add(a, uint32(h)+1440)) = I
	J = u + 8
	if I != 200 {
		d = J
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1432)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = t
	d = J
	goto d
u:
	e = 0
	goto c
r:
	e = 0
	goto c
s:
	if o == 0 {
		goto f
	}
	O = o << 2
	if O == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(N) < 3 {
		goto v
	}
	w = ai
w:
	if w != 0 {
		goto x
	}
	P = 4
y:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(o) < 3 {
		goto z
	}
	x = aj
A:
	if x != 0 {
		goto B
	}
	Q = 4
C:
	base.MemoryCopy(m, P, Q, O)
f:
	e = j
	goto c
v:
	w = j + 8
	goto w
x:
	P = w
	goto y
z:
	x = v + 8
	goto A
B:
	Q = x
	goto C
l:
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+68))
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw+172)))
	if av != ax {
		goto b
	}
	goto m
e:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if aC != 1 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if k == aD {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1413(m, n, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	aB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if aB != 0 {
		goto a
	}
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto a
}
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, l, z, r, s, A, B, C, i, D, n, E, t int32
	var u, F, f, G, d, g, j, H, o, I, J, K, L, N, O, P int32
	var Q, R, S, p, T, h, U, V, W, X, Y, k, Z int32
	var v, e, q int64
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(x) < uint32(y) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G0
	k = Y - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	Z = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = Z
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn4943(m, l2, l, 0)
	a = m.M
	b = m.StepsLeft
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 32
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	r = base.I32_wrap_i64(v)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	s = c + 28
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A&8 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	C = Fn5362(m, l1, s, 1)
	a = m.M
	b = m.StepsLeft
	i = C
h:
	if i != 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(i != 0)
g:
	m.StepsLeft = b - 1
	B = Fn5363(m, l1, s, 0)
	a = m.M
	b = m.StepsLeft
	i = B
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i) | -493921239040
	D = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = D - 1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	t = *(*int32)(unsafe.Add(a, uint32(E)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(u) <= uint32(n) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	f = F + n<<3
	G = m.G0
	d = G - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	j = g & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if I == 0 {
		goto b
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(J)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == 1 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, g, S)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if N != P {
		goto b
	}
	goto l
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if U != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == V {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if T != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, C, n, D, s, t, E, f, F, d, g int32
	var i, G, o, H, I, J, K, L, N, O, P, Q, R, p, S, h int32
	var T, U, V, j, W int32
	var k, l, e, q int64
	var u, v, r, w float64
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(y) < uint32(z) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G0
	j = V - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = W
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(k) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(B) <= uint32(A) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(l) {
		goto f
	}
	if uint64(k) < 18446743528248705024 {
		goto i
	}
	u = base.F64_convert_i32_s(base.I32_wrap_i64(k))
j:
	if uint64(l) < 18446743528248705024 {
		goto k
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(l))
l:
	m.StepsLeft = b - 1
	r = Fn10830(m, u, v)
	a = m.M
	b = m.StepsLeft
	if base.F64_ne(r, r) != 0 {
		goto m
	}
	w = r
n:
	*(*float64)(unsafe.Add(a, uint32(c))) = w
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(n) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	f = E + n<<3
	F = m.G0
	d = F - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J == 1 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, P, g, R)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
i:
	u = base.F64_reinterpret_i64(k)
	goto j
k:
	v = base.F64_reinterpret_i64(l)
	goto l
m:
	w = math.Float64frombits(uint64(0x7ff8000000000000))
	goto n
o:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto p
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == U {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if S != 0 {
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, u, k, D, d, c, E, F, G, H, o, I, v, w, J, l int32
	var K, L, g, N, e, h, n, O, p, P, Q, R, S, T, U, V int32
	var W, X, Y, q, Z, i, aa, ab int32
	var x, y, ac, ad, r, j, z, A, f, s int64
	var t, B float64
	C = m.G0
	u = 16
	k = C - u
	m.G0 = k
	D = m.G0
	d = D - u
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if E == 0 {
		goto c
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+264))
	ad = *(*int64)(unsafe.Add(a, uint32(c)+256))
	r = ad
	j = ac
e:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = j
	z = r<<23 ^ r
	A = int64(uint64(j)>>26) ^ int64(uint64(z)>>17) ^ j ^ z
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = A
	m.G0 = d + 16
	t = base.F64_mul(base.F64_convert_i64_u((A+j)&9007199254740991), float64(1.1102230246251565e-16))
	if base.F64_ne(t, t) != 0 {
		goto f
	}
	B = t
g:
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = B
	H = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = H - 1
	I = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	v = *(*int32)(unsafe.Add(a, uint32(I)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(w) <= uint32(o) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	g = L + o<<3
	N = m.G0
	e = N - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	n = h & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if P == 0 {
		goto b
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(Q)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if R == 1 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, W, h, Y)
	a = m.M
	b = m.StepsLeft
b:
	s = *(*int64)(unsafe.Add(a, uint32(k+8)))
	*(*int64)(unsafe.Add(a, uint32(g))) = s
	if uint64(s) < 18446743571198377984 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if q == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(f) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, q, q, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.G0 = k + 16
	m.StepsLeft = b
	return 1
m:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn943(m, d)
	a = m.M
	b = m.StepsLeft
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn943(m, d)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	if x|y == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if F != 0 {
		goto m
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(G)
	r = x
	j = y
	goto e
f:
	B = math.Float64frombits(uint64(0x7ff8000000000000))
	goto g
h:
	J = m.G0
	l = J - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	K = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = K
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if T != V {
		goto b
	}
	goto j
d:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aa != 1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ab {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if Z != 0 {
		goto a
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, k, r, B, C, s, D, t, u, l, E, n, F int32
	var v, w, G, f, H, d, g, i, I, o, J, K, L, N, O, P int32
	var Q, R, S, T, p, U, h, V, W, X, Y, Z, j, aa int32
	var x, e, q int64
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(z) < uint32(A) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G0
	j = Z - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	aa = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = aa
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, k, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn4943(m, l2, k, 0)
	a = m.M
	b = m.StepsLeft
	if x&-4294967296 != -498216206336 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 20
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = int32(uint32(C)>>6) & 31
	if uint32(s) <= 16 {
		goto g
	}
	t = 25
h:
	u = 0
	m.StepsLeft = b - 1
	l = Fn1633(m, l1, t, u, c+28, u)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(l != 0)
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))))
	t = D
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l) | -498216206336
	E = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = E - 1
	F = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	v = *(*int32)(unsafe.Add(a, uint32(F)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(w) <= uint32(n) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	f = G + n<<3
	H = m.G0
	d = H - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if J == 0 {
		goto b
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if L == 1 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, R, g, T)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if O != Q {
		goto b
	}
	goto l
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if V != 1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == W {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if U != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4708(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, k, n, f, d, o, g, h, p, q, r, i, j, s int32
	var t int32
	var u, v, w, x int64
	l = 16
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == l0+l {
		f = l
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		f = 1
		goto a
	}
	if 67108863 < uint32(e) {
		goto d
	}
	k = 1
	n = e << 5
	f = e<<(uint(k)%32) | base.B2i32(15 < uint32(k<<(uint(0-base.I32_clz(n-k))%32)-n))
a:
	m.StepsLeft = a - 1
	d = Fn1061(m, f<<4)
	b = m.M
	a = m.StepsLeft
	if l0+16 == c {
		goto e
	}
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto c
	}
	g = d
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(g))) = v
	p = 16
	q = h + p
	if uint32(q) < uint32(c+o<<4) {
		g = g + p
		h = q
		goto i
	}
	goto c
h:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	i = c
	j = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = w
	x = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(j))) = x
	s = 16
	t = i + s
	if uint32(t) < uint32(c+r<<4) {
		i = t
		j = j + s
		goto j
	}
	goto b
	goto b
}
func Fn4845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, o, p, q, h, r, s, t, i, u, v, d, w, x int32
	var y, j, z, A, B, k, C, D, e, E, F, G, H, l, I, J int32
	var K, f int32
	n = l1
	c = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	h = g
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 214
	*(*uint8)(unsafe.Add(a, uint32(h+r))) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	d = i
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == d {
		goto d
	}
	j = d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	e = k
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F == e {
		goto g
	}
	l = e
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l+I))) = uint8(n)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + 1
i:
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return f
j:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = v
	goto c
a:
	m.StepsLeft = b - 1
	p = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = q
	goto b
k:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = D
	goto f
d:
	m.StepsLeft = b - 1
	x = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = y
	goto e
l:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K)
	goto i
g:
	m.StepsLeft = b - 1
	G = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = H
	goto h
}
func Fn4876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, K, b, n, L, N, O, o, P, Q, R, p, S, T, f int32
	var U, V, W, q, X, r, Y, Z, aa, s, ab, ac, ad, t, ae, af int32
	var u, ag, ah, g, ai, aj, ak, v, al, am, an, w, ao, ap, h, aq int32
	var ar, as, x, at, au, av, y, aw, ax, i, ay, az, aA, z, aB, aC int32
	var aD, aE, A, aF, aG, aH, B, aI, aJ, C, aK, aL, j, aM, aN, aO int32
	var D, aP, aQ, aR, E, aS, aT, k, aU, aV, aW, F, aX, aY, aZ, G int32
	var a0, a1, l, a2, a3, a4, H, a5, a6, a7, a8, I, a9, ba, bb, J int32
	var bc, bd, be int32
	d = l1
	e = l2
	K = l3
	b = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == L {
		goto a
	}
	o = n
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = 141
	*(*uint8)(unsafe.Add(a, uint32(o+P))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = R + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	f = p
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == f {
		goto d
	}
	q = f
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(q+X))) = uint8(r)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + r
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == ab {
		goto g
	}
	t = s
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(t+ae))) = uint8(d)
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	g = u
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai == g {
		goto j
	}
	v = g
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(v+al))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = an + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	h = w
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq == h {
		goto m
	}
	x = h
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(x+at))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = av + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	i = y
o:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay == i {
		goto p
	}
	z = i
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(z+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 1
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == aF {
		goto s
	}
	B = A
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(B+aI))) = uint8(e)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	j = C
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == j {
		goto v
	}
	D = j
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(D+aP))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = aR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	k = E
x:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU == k {
		goto y
	}
	F = k
z:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(F+aX))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	l = G
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 == l {
		goto B
	}
	H = l
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = int32(uint32(e) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(H+a5))) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7 + 1
D:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == a9 {
		goto E
	}
	J = I
F:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(J+bc))) = uint8(K)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bd + 1
G:
	m.StepsLeft = c - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l4), 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l5), 12)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
H:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = T
	goto c
a:
	m.StepsLeft = c - 1
	N = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if N == 0 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = O
	goto b
I:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto f
d:
	m.StepsLeft = c - 1
	V = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = W
	goto e
J:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = ah
	goto i
g:
	m.StepsLeft = c - 1
	ac = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = ad
	goto h
K:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = ap
	goto l
j:
	m.StepsLeft = c - 1
	aj = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aj == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = ak
	goto k
L:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = ax
	goto o
m:
	m.StepsLeft = c - 1
	ar = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ar == 0 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = as
	goto n
M:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aE)
	goto r
p:
	m.StepsLeft = c - 1
	az = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if az == 0 {
		goto M
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = aA
	goto q
N:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = aL
	goto u
s:
	m.StepsLeft = c - 1
	aG = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aG == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = aH
	goto t
O:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = aT
	goto x
v:
	m.StepsLeft = c - 1
	aN = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = aO
	goto w
P:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = a1
	goto A
y:
	m.StepsLeft = c - 1
	aV = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = aW
	goto z
Q:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a8)
	goto D
B:
	m.StepsLeft = c - 1
	a3 = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if a3 == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = a4
	goto C
R:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(be)
	goto G
E:
	m.StepsLeft = c - 1
	ba = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ba == 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = bb
	goto F
}
func Fn4930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, g, e, s, t, u, f, v, w, b, x, y, h, z, c int32
	var A, B, C, i, j, k, l, n, o, p, D, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = d & 3
	if 2 <= uint32(g) {
		goto c
	}
	f = d & -4
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if v&1 != 0 {
		goto d
	}
	b = f
e:
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	if x&1 != 0 {
		goto f
	}
	h = b
g:
	z = *(*int32)(unsafe.Add(a, uint32(h+32)))
	c = z
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == 7 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&3 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)+44))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(n) < uint32(p) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(p+D) < uint32(n) {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if g == 3 {
		goto i
	}
	e = d & -4
	s = 0
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if t&1 == s {
		c = e
		goto b
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	c = u & -8
	goto b
d:
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	b = w & -8
	goto e
f:
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	h = y & -8
	goto g
j:
	q = *(*int32)(unsafe.Add(a, uint32(j)+28))
	return base.B2i32(q == 0) | base.B2i32(i != q)
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(B)+120))
	i = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&3 == 0 {
		goto j
	}
	return 1
a:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, g, e, s, t, u, i, v, f int32
	var w, d, h, x int32
	var y, z, A, B, C, j, D, E, F, G int64
	k = m.G0
	c = k - 96
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if l&383 != 256 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f = o
a:
	m.G0 = c + 96
	m.StepsLeft = b
	return f
e:
	w = m.G0
	d = w - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8532761
	h = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, h, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Fn973(m, x, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = h
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	j = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	D = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = p
	if base.I32_wrap_i64(j) != 0 {
		goto g
	}
h:
	g = l0 + 228
	E = *(*int64)(unsafe.Add(a, uint32(l0)+204))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = F
	e = 0
	m.StepsLeft = b - 1
	s = Fn4941(m, c, g, e)
	a = m.M
	b = m.StepsLeft
	if s == e {
		goto i
	}
b:
	m.StepsLeft = b - 1
	G = Fn4943(m, c, g, 0)
	a = m.M
	b = m.StepsLeft
	f = base.I32_wrap_i64(G)
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		goto f
	}
	goto d
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l0+176, c+56)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4942(m, c, l1)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto e
	}
	i = 0
	m.StepsLeft = b - 1
	v = Fn4941(m, c, g, i)
	a = m.M
	b = m.StepsLeft
	if v == i {
		f = e
		goto a
	}
	goto b
	goto b
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var P, d, Q, c, b, R, e, S, v, T, U, V, W, X, w, x int32
	var y, Y, Z, aa, p, ab, ac, ad, ae, af, z, f, h, A, q, B int32
	var ag, k, ah, ai, C, aj, D, l, ak, al, am, E, r, s, an, j int32
	var ao, ap, F, aq, t, G, H, i, ar, as, at, I, n, o, au, av int32
	var J, K, L, aw, ax, ay, u, az, aA int32
	var aB, N, aC, O int64
	P = m.G0
	d = P - 32
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = Q & -4
	if c != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u
	az = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ay
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(u)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l3
b:
	m.G0 = d + 32
	m.StepsLeft = g
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	b = d + 16
	R = m.G0
	e = R - 32
	m.G0 = e
	if c == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = S & -4
	if v != 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	*(*uint16)(unsafe.Add(a, uint32(b)+9)) = uint16(p)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
c:
	m.G0 = e + 32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ad != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto c
j:
	m.StepsLeft = g - 1
	Fn4998(m, e+16, l1, l2, v)
	a = m.M
	g = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U | V&3
	aB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	N = int64(uint64(aB) >> 32)
	if N != 2 {
		goto l
	}
	m.StepsLeft = g - 1
	Fn4996(m, e+8, c)
	a = m.M
	g = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = W
	x = X
m:
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+9)) = uint16(y)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(y)
	goto c
l:
	w = c
	x = base.I32_wrap_i64(N)
	goto m
k:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ae | af&3
	aC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	O = int64(uint64(aC) >> 32)
	if O != 2 {
		goto n
	}
	z = d + 8
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch f&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(L)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(L)
	goto b
n:
	J = l3
	K = base.I32_wrap_i64(O)
	goto e
r:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = au
	K = av
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	goto r
f:
	n = l3
	o = I
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f&-4 | 1
	I = 2
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f&-4 | 2
	I = 1
	goto f
p:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch A&3 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(A&-4)+8))
	switch am&3 - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	C = -4
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f&C | 2
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj | D
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ak & C
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = al&D | l3
	n = l
	o = 1
	goto a
t:
	q = -4
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f&q | B
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ag&q | B
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ah & q
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai&3 | l3
	n = k
	o = 2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = -4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an&j | r
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	F = ap & j
	aq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aq&j | 1
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)+8))
	H = 3
	i = G & j
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = G&H | ar
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = as & j
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at&H | l3
	n = i
	o = 2
	goto a
v:
	r = 1
	s = f | 3
	goto d
u:
	E = 1
	r = E
	s = f&-4 | E
	goto d
w:
	r = 2
	s = f&-4 | 1
	goto d
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, w, b, x, y, k, z, d, f, A, l, B, n, g, C, D int32
	var o, p, E, F, q, G, r, s, H, I, h, J, K, e, L, N int32
	var O, t, P, Q, R, S, T, U, u, i, V, v, W, X, Y int32
	var Z int64
	j = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if d == j {
		goto a
	}
	f = d & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A != 0 {
		goto a
	}
	l = f - -64
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>6)&16380-256)))))
	n = int32(uint32(d) >> 3)
	if int32(uint32(B)>>(uint(n)%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if C != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == 1 {
		goto a
	}
	r = 1
	s = n&131071 + r
	H = 0
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(s)>>3)&32764-256)))))
	if int32(uint32(I)>>(uint(s)%32))&r == H {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+792))
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	t = b + 16
	m.StepsLeft = c - 1
	P = Fn6436(m, O, l1, t)
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		goto c
	}
	u = j
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	if h != 0 {
		goto e
	}
	v = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = v
	if i != 0 {
		goto g
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	m.G0 = b + 32
	m.StepsLeft = c
	return u
b:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = 7
	p = d & o
	if p == o {
		goto i
	}
	q = p
j:
	m.StepsLeft = c - 1
	Fn3508(m, D, d&-8, q)
	a = m.M
	c = m.StepsLeft
	goto a
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[71])))
	q = F
	goto j
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	m.StepsLeft = c - 1
	S = Fn6863(m, l1, b+28, t, l4)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	u = S
	goto d
e:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = V
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(i)+792))
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = W - 1
	goto h
}
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, k, d, y, b, f, z, l, A, n, g, B, C, o, p, D int32
	var E, q, F, r, s, G, H, I, h, J, K, e, L, N, O, P int32
	var Q, R, S, T, i, U, V, t, u, j, W, v, X, Y, Z, aa int32
	var ab, ac, w int32
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(y+k)))
	if b == 0 {
		goto a
	}
	f = b & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		goto a
	}
	l = f - -64
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(b)>>6)&16380-256)))))
	n = int32(uint32(b) >> 3)
	if int32(uint32(A)>>(uint(n)%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if B != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == 1 {
		goto a
	}
	r = 1
	s = n&131071 + r
	G = 0
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(s)>>3)&32764-256)))))
	if int32(uint32(H)>>(uint(s)%32))&r == G {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, b)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+792))
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	i = 0
	m.StepsLeft = c - 1
	U = Fn5029(m, l1, d+12, l3, l4)
	a = m.M
	c = m.StepsLeft
	if U == i {
		t = i
		u = i
		goto d
	}
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	t = 1
	u = V
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	if h != 0 {
		goto f
	}
	v = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = v
	if j != 0 {
		goto h
	}
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if u&1 != 0 {
		goto j
	}
	w = t
k:
	m.G0 = d + 16
	m.StepsLeft = c
	return w
b:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = 7
	p = b & o
	if p == o {
		goto l
	}
	q = p
m:
	m.StepsLeft = c - 1
	Fn3508(m, C, b&-8, q)
	a = m.M
	c = m.StepsLeft
	goto a
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b&-4096)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[71])))
	q = E
	goto m
c:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = T
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = W
	goto g
h:
	X = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = X - 1
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = c - 1
	ac = Fn6436(m, ab, l1, l4)
	a = m.M
	c = m.StepsLeft
	w = ac
	goto k
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, H, b, I, J, K, e, i, L, s, N, t, j, O, P, u int32
	var v, Q, R, w, S, x, y, T, U, k, V, W, g, X, l, Y int32
	var z, n, Z, d, h, A, f, aa, ab, ac, B, ad, ae, af, C, D int32
	var o, E, ag, ah, p, ai, aj, ak, al, am, F, q, an, G, ao, ap int32
	var aq int32
	var ar int64
	r = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if e == r {
		goto a
	}
	i = e & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L != 0 {
		goto a
	}
	s = i - -64
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(e)>>6)&16380-256)))))
	t = int32(uint32(e) >> 3)
	if int32(uint32(N)>>(uint(t)%32))&1 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if O != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S == 1 {
		goto a
	}
	x = 1
	y = t&131071 + x
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(y)%32))&x == T {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	g = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = *(*int32)(unsafe.Add(a, uint32(g)+792))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(g)+792)) = X + l
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = Y
	z = 16
	n = b + z
	Z = m.G0
	d = Z - z
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	switch h & 7 {
	case 0:
		goto e
	default:
		p = l
	case 4:
		goto f
	}
c:
	m.G0 = d + 16
	if p != 0 {
		goto g
	}
	F = r
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = k
	if k != 0 {
		goto i
	}
	G = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = G
	if q != 0 {
		goto k
	}
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	m.G0 = b + 32
	m.StepsLeft = c
	return F
d:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = 7
	v = e & u
	if v == u {
		goto m
	}
	w = v
n:
	m.StepsLeft = c - 1
	Fn3508(m, P, e&-8, w)
	a = m.M
	c = m.StepsLeft
	goto a
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[71])))
	w = R
	goto n
f:
	A = 4
	f = h ^ A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ab != -1 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if B == ad {
		o = f
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if ae != 1 {
		goto p
	}
	C = f
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	m.StepsLeft = c - 1
	D = Fn6029(m, l1, d+12)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		o = D
		goto b
	}
	E = 0
r:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	p = E
	goto c
e:
	m.StepsLeft = c - 1
	Fn3402(m, l1, h)
	a = m.M
	c = m.StepsLeft
	p = l
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(n))) = o | 4
	E = 1
	goto r
o:
	m.StepsLeft = c - 1
	Fn3403(m, l1, f)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = ac
	goto b
p:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	C = af
	goto q
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1 + 12
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	m.StepsLeft = c - 1
	ak = Fn6849(m, l1, b+28, n, l4)
	a = m.M
	c = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	F = ak
	goto h
i:
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = an
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+792))
	*(*int32)(unsafe.Add(a, uint32(q)+792)) = ao - 1
	goto l
}
func Fn5119(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, e, o, G, H, I, J, K, L, c, g, N, p, O, q int32
	var h, P, Q, r, s, R, S, t, T, u, v, U, V, i, W, d int32
	var X, w, j, x, y, z, k, Y, Z, A, aa, ab, B, ac, ad, ae int32
	var af, C, l, ag, ah, ai, D, E, aj, f int32
	_ = ag
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if F&48 != 0 {
		f = l0
		goto b
	}
	e = l0
	o = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 25437567 {
		f = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+672))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == L {
		f = e
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		goto a
	}
	g = c & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N != 0 {
		goto a
	}
	p = g - -64
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(c)>>6)&16380-256)))))
	q = int32(uint32(c) >> 3)
	if int32(uint32(O)>>(uint(q)%32))&1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if P != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if T == 1 {
		goto a
	}
	u = 1
	v = q&131071 + u
	U = 0
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(V)>>(uint(v)%32))&u == U {
		goto a
	}
	i = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(i)
	X = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(X+172)))
	if w != 0 {
		goto f
	}
	z = i
g:
	k = c & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c&-8-8)))
	A = Z & -4
i:
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 1 {
		goto j
	}
	C = z
k:
	if C == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto c
	}
	ag = 8
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	ai = ah - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(ai))
c:
	m.G0 = d + 16
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if aj&48 == 0 {
		e = c
		o = E
		goto d
	}
	f = c
b:
	m.StepsLeft = b
	return f
e:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = 7
	s = c & r
	if s == r {
		goto l
	}
	t = s
m:
	m.StepsLeft = b - 1
	Fn3508(m, Q, c&-8, t)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[71])))
	t = S
	goto m
f:
	j = *(*int32)(unsafe.Add(a, uint32(w)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	if j != 0 {
		goto n
	}
o:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(y)
	z = y
	goto g
n:
	x = 0
	m.StepsLeft = b - 1
	Fn1154(m, j, 8495374, x, d+8, 31, x)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	D = 0
	m.StepsLeft = b - 1
	Fn10874(m, D, D)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = k + 32
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(B)+3444))
	if ac == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)+3440))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn3524(m, ae, c)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	C = af
	goto k
}
func Fn5129(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, y, c, f, z, q, r, K, s, L, N, O, A, B, t, C int32
	var D, u, P, j, Q, R, S, v, E, d, g, F, T, G, U, H int32
	var w, V, W, X, k, x, l, n, h, I, Y, Z, o, aa, ab, ac int32
	var p, e, i int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y&64 != 0 {
		goto i
	}
	c = J
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y&1024 != 0 {
		goto k
	}
	d = 0
	if f == d {
		e = d
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if g&64512 == 55296 {
		goto l
	}
	G = c + 2
	if 127 < uint32(g) {
		H = G
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))))
	if U != 0 {
		k = G
		goto c
	}
	e = d
a:
	i = e
b:
	m.StepsLeft = b
	return i
i:
	c = l0 + 8
	goto j
k:
	if f == 0 {
		goto m
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	q = z & 255
	r = 0
	if r <= z {
		goto n
	}
	s = 6
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(s)%32)))+uint32(_consts[102]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q&63|L<<(uint(s)%32))+uint32(_consts[103]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N*s)+uint32(_consts[104]))))
	if O&2 == 0 {
		i = r
		goto b
	}
o:
	A = 1
	if f == A {
		i = A
		goto b
	}
	B = 1
	t = c + B
	C = f - B
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = D & 255
	if 0 <= D {
		goto q
	}
	j = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(j)%32)))+uint32(_consts[102]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u&63|Q<<(uint(j)%32))+uint32(_consts[103]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R*j)+uint32(_consts[104]))))
	if S&j != 0 {
		goto g
	}
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b
	return 0
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[101]))))
	if K != 0 {
		goto o
	}
	i = r
	goto b
r:
	i = v
	goto b
g:
	v = 1
	E = C - v
	if E != 0 {
		t = t + v
		C = E
		goto p
	}
	goto r
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))))
	if P != 0 {
		goto g
	}
	m.StepsLeft = b
	return 0
c:
	x = c + f<<1
	if uint32(k) < uint32(x) {
		goto s
	}
t:
	e = 1
	goto a
f:
	w = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(w)%32)))+uint32(_consts[102]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g&63|V<<(uint(w)%32))+uint32(_consts[103]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W*w)+uint32(_consts[104]))))
	if X&2 == 0 {
		e = d
		goto a
	}
	k = H
	goto c
h:
	H = c + 2
	goto f
l:
	if f == 1 {
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if F&64512 != 56320 {
		goto h
	}
	m.StepsLeft = b - 1
	T = Fn5146(m, g<<10+F-56613888)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		e = d
		goto a
	}
	k = c + 4
	goto c
s:
	l = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if h&64512 == 55296 {
		goto v
	}
	if 127 < uint32(h) {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[105]))))
	if Z != 0 {
		p = n
		goto e
	}
	e = d
	goto a
e:
	if uint32(p) < uint32(x) {
		l = p
		goto u
	}
	goto t
d:
	o = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(o)%32)))+uint32(_consts[102]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h&63|aa<<(uint(o)%32))+uint32(_consts[103]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab*o)+uint32(_consts[104]))))
	if ac&o == 0 {
		e = d
		goto a
	}
	p = n
	goto e
v:
	if uint32(x) <= uint32(n) {
		goto d
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if I&64512 != 56320 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn5147(m, h<<10+I-56613888)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		e = d
		goto a
	}
	p = l + 4
	goto e
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, q, r, s, t, d, u, v, f, g, w, x, y, h int32
	var i, j, z int32
	var A, e, k, l, n, B int64
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(o-16))) = A
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(p-8))) = e
	if e&-4294967296 != -498216206336 {
		goto b
	}
	c = base.I32_wrap_i64(e)
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if t&2 == 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k&-4294967296 != -498216206336 {
		goto a
	}
	d = base.I32_wrap_i64(k)
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(f != 25515568)&base.B2i32(f != 25515592) != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if l&96 != 0 {
		goto a
	}
	g = base.I32_wrap_i64(l)
	if g&128|base.B2i32(g&7 == 6) != 0 {
		goto a
	}
	n = int64(*(*uint32)(unsafe.Add(a, uint32(d+32))))
	if n == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))+8)))
	if w&14 == 0 {
		goto b
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(c+56)))
	h = *(*int32)(unsafe.Add(a, uint32(y)+840))
	if h != 0 {
		goto c
	}
	i = c
d:
	*(*int64)(unsafe.Add(a, uint32(x-8))) = base.I64_extend_i32_u(i) | -498216206336
b:
	m.StepsLeft = b - 1
	j = Fn5155(m, l0, l3, 0, l5)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return j
c:
	i = h
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(z-16)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = B
	goto f
}
func Fn5190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, d, h, o, e, p, f, i, q, g, j, k, r, s int32
	m.StepsLeft = b - 1
	l = Fn6741(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		m.StepsLeft = b
		return 0
	}
	c = l0 + 1128
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if c == n {
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = d + 3816
		h = *(*int32)(unsafe.Add(a, uint32(d)+3820))
		*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = h
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		*(*int32)(unsafe.Add(a, uint32(d)+3820)) = c
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	e = l0 + 1104
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if e == p {
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = f + 3936
		i = *(*int32)(unsafe.Add(a, uint32(f)+3940))
		*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = i
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+3940)) = e
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if c == q {
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = g + 3816
		j = *(*int32)(unsafe.Add(a, uint32(g)+3820))
		*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = j
		*(*int32)(unsafe.Add(a, uint32(j))) = c
		*(*int32)(unsafe.Add(a, uint32(g)+3820)) = c
	} else {
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = k
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if r == k {
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b - 1
	s = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return s
}
func Fn5214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, s, c, u, h, k, v, n, w, x, y, z, A, B, C, D int32
	var E, F, G, d, i, l, H, o, I, J, K, L, N, O, P, Q int32
	var R, S, p, T, j, U, V int32
	var q, e, W, f, g, r int64
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	s = t + l1<<3
	q = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if q&-4294967296 != -506806140928 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8621258
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	if e&-4294967296 == -506806140928 {
		goto f
	}
	c = s + 16
	u = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if u != 0 {
		goto g
	}
	G = m.G0
	d = G - 16
	m.G0 = d
	g = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(g)
	l = i & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if I == 0 {
		goto b
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(J)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == 1 {
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, i, S)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	if uint64(r) < 18446743571198377984 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if p == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(g) {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	if uint64(q) < 18446743571198377984 {
		f = e
		goto c
	}
	h = base.I32_wrap_i64(q)
	k = h & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v != 0 {
		f = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+32))
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if w == 0 {
		f = e
		goto c
	}
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(x)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		f = e
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if y == 1 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, D, h, F)
	a = m.M
	b = m.StepsLeft
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	f = W
c:
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b
	return
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+68))
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if A != C {
		f = e
		goto c
	}
	goto m
h:
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if N != P {
		goto b
	}
	goto i
d:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if U != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if c == V {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	T = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if T != 0 {
		goto a
	}
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn5466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, i, s, t, u, j, k, d, e, l, n, v, b, w, x int32
	var y, o, g, p, q, h, z int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto c
	}
	k = -256
d:
	d = *(*int32)(unsafe.Add(a, uint32(l5)))
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e&1 == 0 {
		goto e
	}
f:
	b = d | 4
a:
	if l4&28 != 4 {
		goto g
	}
	g = b
h:
	if l4&1 != 0 {
		h = g
		goto b
	}
	p = g | 8192
	if l4&4 != 0 {
		goto i
	}
	q = p
j:
	if l4&8 == 0 {
		h = q
		goto b
	}
	h = p
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h | l4<<3&16
	m.StepsLeft = c - 1
	z = Fn5461(m, l0, l1, l2, l3, k|l4&255)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return z
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = r - 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s&8 != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+i<<2)+44))
	j = u
l:
	k = j & -256
	goto d
k:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f+i<<1)+36)))
	j = t
	goto l
e:
	l = e & 6
	if l != 0 {
		goto m
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if v&2 == 0 {
		b = d
		goto a
	}
	goto f
m:
	if l != 4 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e&-8)+4))
	if base.B2i32(9 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&769 == 0) != 0 {
		b = d
		goto a
	}
	b = d | 8
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+1476))
	if e == y {
		goto n
	}
	o = b | 512
o:
	g = o
	goto h
n:
	o = b
	goto o
i:
	q = g
	goto j
}
func Fn5505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, l, B, f, n, C, o, D, E, F, G, H, I, c, i int32
	var J, p, K, q, r, L, N, s, t, O, P, g, d, u, v, w int32
	var j, Q, R, S, x, T, U, V, W, y, z, X, h, Y, Z, k int32
	A = m.G0
	e = A - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	f = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if C&48 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if D != 25437567 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+672))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if F == H {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if I != 0 {
		g = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if c == 0 {
		g = c
		goto a
	}
	i = c & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J != 0 {
		g = c
		goto a
	}
	p = i - -64
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(c)>>6)&16380-256)))))
	q = int32(uint32(c) >> 3)
	if int32(uint32(K)>>(uint(q)%32))&1 != 0 {
		g = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+32))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if L != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if N == 1 {
		g = c
		goto a
	}
	s = 1
	t = q&131071 + s
	O = 0
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(t)>>3)&32764-256)))))
	if int32(uint32(P)>>(uint(t)%32))&s == O {
		g = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
a:
	d = g
b:
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(j != 25515568)&base.B2i32(j != 25515592) == 0 {
		goto n
	}
	if j == 25455664 {
		goto o
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if S&48 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+144))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if y != 0 {
		k = y
		goto f
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 469, z, 1)
	a = m.M
	b = m.StepsLeft
	h = z
c:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	m.G0 = e + 16
	m.StepsLeft = b
	return h
g:
	d = f
	goto b
h:
	d = f
	goto b
i:
	d = f
	goto b
j:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto b
k:
	if d != f {
		f = d
		goto d
	}
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	f = k
	goto d
m:
	u = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, u, 1)
	a = m.M
	b = m.StepsLeft
	h = u
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = Q
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(d+16)))
	k = R
	goto f
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = X
	goto c
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, v, az, w, i, aA, f, x, aB, c, y, aC, j, z, p, A int32
	var q, aD, aE, aF, aG, aH, B, aI, aJ, aK, C, aL, D, aM, E, F int32
	var G, H, I, J, K, aN, L, aO, N, k, aP, g, O, aQ, d, P int32
	var aR, l, Q, r, R, s, aS, aT, aU, aV, aW, S, aX, aY, aZ, T int32
	var a0, U, a1, V, W, X, Y, Z, aa, ab, a2, ac, a3, ad, n, a4 int32
	var h, ae, a5, e, af, a6, o, ag, t, ah, u, a7, a8, a9, ba, bb int32
	var ai, bc, bd, be, aj, bf, ak, bg, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax int64
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ay != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2056
	v = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	w = v * 48
	i = az
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == aA {
		goto h
	}
i:
	J = 48
	K = w - J
	if K != 0 {
		w = K
		i = i + J
		goto g
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if aN != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = 2056
	L = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	if L == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	N = L * 48
	k = aO
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2+184 == aP {
		goto k
	}
l:
	aa = 48
	ab = N - aa
	if ab != 0 {
		N = ab
		k = k + aa
		goto j
	}
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+196))
	if a2 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = 2056
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	if ac == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	ad = ac * 48
	n = a3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if l2+192 == a4 {
		goto n
	}
o:
	aq = 48
	ar = ad - aq
	if ar != 0 {
		ad = ar
		n = n + aq
		goto m
	}
f:
	m.StepsLeft = b
	return
h:
	f = i + 20
	x = 8503668
	aB = m.G0
	c = aB - 32
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	j = aC
	z = y * 12
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if A&3 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if q == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j+4)))
	as = *(*int64)(unsafe.Add(a, uint32(q)+88))
	if aD != base.I32_wrap_i64(as) {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aE != base.I32_wrap_i64(int64(uint64(as)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, _consts[106]))
	if aF == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[107]))
	if aG == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	if aH == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	if B == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[110]))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	if aJ < 4 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	at = *(*int64)(unsafe.Add(a, uint32(aK+24)))
	if at&-4294967296 == -523986010112 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(at))+60))
	if C != 0 {
		goto s
	}
	D = 0
t:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, B, 4, 8451795, c)
	a = m.M
	b = m.StepsLeft
a:
	E = 12
	F = z - E
	if F != 0 {
		j = j + E
		z = F
		goto q
	}
p:
	G = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, f, G, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = i + 32
	if H != I {
		goto u
	}
v:
	m.G0 = c + 32
	goto i
w:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto w
s:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aL
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	goto v
k:
	g = k + 20
	O = 8503668
	aQ = m.G0
	d = aQ - 32
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	l = aR
	Q = P * 12
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if R&3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if s == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	au = *(*int64)(unsafe.Add(a, uint32(s)+88))
	if aS != base.I32_wrap_i64(au) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aT != base.I32_wrap_i64(int64(uint64(au)>>32)) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, d+16)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, _consts[106]))
	if aU == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[107]))
	if aV == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[108]))
	if aW == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	if S == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[110]))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	if aY < 4 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int64)(unsafe.Add(a, uint32(aZ+24)))
	if av&-4294967296 == -523986010112 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(av))+60))
	if T != 0 {
		goto A
	}
	U = 0
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, S, 4, 8451795, d)
	a = m.M
	b = m.StepsLeft
b:
	V = 12
	W = Q - V
	if W != 0 {
		l = l + V
		Q = W
		goto y
	}
x:
	X = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, g, X, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = k + 32
	if Y != Z {
		goto C
	}
D:
	m.G0 = d + 32
	goto l
E:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto E
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a0
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	goto D
n:
	h = n + 20
	ae = 8503668
	a5 = m.G0
	e = a5 - 32
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if af == 0 {
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	o = a6
	ag = af * 12
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ah&3 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if u == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aw = *(*int64)(unsafe.Add(a, uint32(u)+88))
	if a7 != base.I32_wrap_i64(aw) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a8 != base.I32_wrap_i64(int64(uint64(aw)>>32)) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, e+16)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, _consts[106]))
	if a9 == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, _consts[107]))
	if ba == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[108]))
	if bb == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[109]))
	if ai == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, _consts[110]))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	if bd < 4 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(be+24)))
	if ax&-4294967296 == -523986010112 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ax))+60))
	if aj != 0 {
		goto I
	}
	ak = 0
J:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, ai, 4, 8451795, e)
	a = m.M
	b = m.StepsLeft
c:
	al = 12
	am = ag - al
	if am != 0 {
		o = o + al
		ag = am
		goto G
	}
F:
	an = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, h, an, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = n + 32
	if ao != ap {
		goto K
	}
L:
	m.G0 = e + 32
	goto o
M:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto M
I:
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bf
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	goto L
}
func Fn5671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, x, ai, k, aj, ak, al, am, l, an, ao, ap int32
	var aq, a1, ar, a2, y, a3, a4, a5, c, as, a6, e, g, a7, a8, at int32
	var z, A, au, a9, av, ba, n, aw, bb, bc, bd, ax, be, ay, bf, i int32
	var d, f, h, az, B, bg, C, aA, j, aB, o, D, p, E, F, aC int32
	var aD, bh, aE, aF, aG, aH, G, aI, H, I, aJ, aK, aL, J, aM, K int32
	var L, q, r, s, N, aN, aO, aP, bi, aQ, O, aR, aS, aT, P, Q int32
	var R, S, T, t, u, aU, aV, aW, U, V, W, X, Y, v, w, aX int32
	var aY, aZ, Z, aa, ab, a0, bj, ac int32
	ad = 0
	ae = m.G0
	af = ae + -64
	m.G0 = af
	ag = ae + -56
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch x - 1 {
	case 0:
		goto j
	case 1, 2, 3, 6:
		goto k
	case 4, 5:
		ar = 16777216
		goto l
	case 7:
		goto m
	default:
	}
c:
	ar = 0
l:
	m.StepsLeft = b - 1
	a2 = Fn5666(m, ag, x, ah, ar)
	a = m.M
	b = m.StepsLeft
	c = a2
n:
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if as == a6 {
		ac = ad
		goto f
	}
	e = as
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if g&7 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(e) < uint32(a7) {
		goto p
	}
	at = 1
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	av = *(*int32)(unsafe.Add(a, uint32(a9+e<<(uint(au)%32))))
	if base.B2i32(base.B2i32(g&at == z)|base.B2i32(uint32(A) <= uint32(e)) == z)|(base.B2i32(g&au == z)|av&at) != 0 {
		n = A
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ba != l1 {
		n = A
		goto d
	}
	ac = av & -4
f:
	m.G0 = af - -64
	m.StepsLeft = b
	return ac
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	a5 = Fn5666(m, ag, x, ah, a4)
	a = m.M
	b = m.StepsLeft
	c = a5
	goto n
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if a1 != 0 {
		goto c
	}
	y = aq
	goto e
m:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
u:
	y = k
	goto e
s:
	k = ai
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if uint32(aj) <= 14 {
		goto w
	}
x:
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if al != 0 {
		k = al
		goto v
	}
	goto t
w:
	ak = int32(1) << (uint(aj) % 32)
	if ak&19871 != 0 {
		goto u
	}
	if ak&12384 != 0 {
		goto c
	}
	goto x
y:
	y = l
	goto e
q:
	l = am
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if uint32(an) <= 14 {
		goto A
	}
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ap != 0 {
		l = ap
		goto z
	}
	goto r
A:
	ao = int32(1) << (uint(an) % 32)
	if ao&19871 != 0 {
		goto y
	}
	if ao&12384 != 0 {
		goto c
	}
	goto B
C:
	ac = ad
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if i&16 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i&7 == 0 {
		goto D
	}
	aA = i & 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&2 == 0 {
		goto E
	}
	aM = i & 8
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aA != 0 {
		goto F
	}
	if aM != 0 {
		goto G
	}
	X = d
	Y = h + d<<2
	v = K
	w = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 3 < uint32(aX) {
		goto a
	}
	if aX&1 != 0 {
		goto I
	}
	if uint32(X) < uint32(o) {
		Z = v
		aa = w
		goto g
	}
	aZ = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	Z = aZ
	aa = w
g:
	ab = X + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	if ab != f {
		X = ab
		Y = Y + 4
		v = Z
		w = aa
		goto H
	}
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if a0 != bj {
		e = a0
		goto o
	}
	goto C
d:
	aw = 0
	if base.B2i32(g&1 == aw)|base.B2i32(uint32(n) <= uint32(e)) == aw {
		goto J
	}
K:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(bd+e<<2)))
	if ax&1 != 0 {
		goto L
	}
	ay = 0
	if base.B2i32(g&2 == ay)|(base.B2i32(g&8 == ay)|base.B2i32(uint32(ax) < 4))&base.B2i32(uint32(e) < uint32(n)) != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf + 1
	goto b
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = a8
	goto d
J:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	bc = bb + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(bc)
	goto K
L:
	be = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = be + 1
	goto b
D:
	az = d
	B = h + d<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 3 < uint32(bg) {
		goto a
	}
	C = az + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	if C != f {
		az = C
		B = B + 4
		goto M
	}
	goto a
E:
	if aA != 0 {
		goto N
	}
	aI = d
	H = h + d<<2
	I = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 3 < uint32(aJ) {
		goto a
	}
	if aJ&1 != 0 {
		goto P
	}
	aL = I
Q:
	J = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	if J != f {
		aI = J
		H = H + 4
		I = aL
		goto O
	}
	goto a
N:
	D = d
	p = h + d<<2
	E = j
	F = aB
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 3 < uint32(aC) {
		goto a
	}
	if uint32(D) < uint32(o) {
		goto S
	}
	aE = F
	aF = aC
T:
	if aF&1 != 0 {
		goto U
	}
	aH = E
V:
	G = D + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	if G != f {
		D = G
		p = p + 4
		E = aH
		F = aE
		goto R
	}
	goto a
S:
	aD = F + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(aD)
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = aD
	aF = bh
	goto T
U:
	aG = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aG
	aH = aG
	goto V
P:
	aK = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aK
	aL = aK
	goto Q
F:
	L = d
	q = h + d<<2
	r = K
	s = j
	N = aB
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 3 < uint32(aN) {
		goto a
	}
	aO = base.B2i32(uint32(o) <= uint32(L))
	if aO == 0 {
		goto X
	}
	aQ = N
	O = aN
Y:
	if O&1 != 0 {
		goto Z
	}
	aS = 0
	if base.B2i32(aO == aS)&(base.B2i32(aM == aS)|base.B2i32(uint32(O) < 4)) != 0 {
		P = r
		Q = s
		goto h
	}
	aT = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aT
	P = aT
	Q = s
h:
	R = L + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	if R != f {
		L = R
		q = q + 4
		r = P
		s = Q
		N = aQ
		goto W
	}
	goto a
X:
	aP = N + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(aP)
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = aP
	O = bi
	goto Y
Z:
	aR = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR
	P = r
	Q = aR
	goto h
G:
	S = d
	T = h + d<<2
	t = K
	u = j
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 3 < uint32(aU) {
		goto a
	}
	if aU&1 != 0 {
		goto ab
	}
	if uint32(S) < uint32(o) {
		U = t
		V = u
		goto i
	}
	aW = t + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	U = aW
	V = u
i:
	W = S + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	if W != f {
		S = W
		T = T + 4
		t = U
		u = V
		goto aa
	}
	goto a
ab:
	aV = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	U = t
	V = aV
	goto i
I:
	aY = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aY
	Z = v
	aa = aY
	goto g
}
func Fn5721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, c, q, i, r, s, d, t, u, v, e, f, j, w, k int32
	var x, y, z, A, l, B, C, D, h, n, E, o, F, G, H int32
	_, _, _, _ = v, z, D, H
	g = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == g {
		goto a
	}
	i = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, c+4, l1, i, 8461967)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+16, 8470926)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	if e != 1 {
		goto b
	}
	n = g
c:
	E = *(*int32)(unsafe.Add(a, uint32(d+24+n<<2)))
	o = E & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if o == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	f = d + 28
	j = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f-4)))
	k = w & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	l = A & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if l != 0 {
		goto g
	}
h:
	h = j + 2
	if e&-2 != h {
		f = f + 8
		j = h
		goto d
	}
	if e&1 == 0 {
		goto a
	}
	n = h
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn5767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, p, i, j, q, f, k, r, d, e, s, g, t, u, v int32
	var w, x, y, z, A, B, l, C, n, D int32
	var o int64
	h = 1
	m.StepsLeft = b - 1
	c = Fn1181(m, l0, h, h, 0)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return base.B2i32(c != 0)
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = p - 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 2 <= uint32(j) {
		goto f
	}
	n = i
g:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(D))) = -532575944704
	goto c
f:
	q = m.G1
	f = 8
	k = j - 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int64)(unsafe.Add(a, uint32(r+f)))
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(o)
	e = d & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if t == 0 {
		goto a
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(u)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if v == 1 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, z, d, B)
	a = m.M
	b = m.StepsLeft
a:
	l = k - 1
	if l != 0 {
		f = f + 8
		k = l
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = C - 16
	goto g
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+68))
	y = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if x != y {
		goto a
	}
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c) | -498216206336
	goto e
}
func Fn5891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, g, p, c, q, f, r, s, t, u, h, i, d, e int32
	var v, w, j, x, y, z, k, A, B, C, D, E, F, G, H int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = 48
	if o&g != g {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn3396(m, l0, 29)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	h = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(u))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r&1999 | 48
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == h {
		goto a
	}
	e = d & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d-8)))
	j = w & -4
f:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if y == 0 {
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(z)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if A == 1 {
		goto g
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, F, d, H)
	a = m.M
	b = m.StepsLeft
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(c))
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	p = Fn5890(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return p
d:
	m.StepsLeft = b
	return 0
e:
	j = e + 32
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if C != E {
		goto a
	}
	goto b
	goto b
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, o, f, p, w, x, q, g, h, i, r, y, z, A, B int32
	var C, D, s, E, F, d, t, G, H, I, J, K, j, u, L, N int32
	var O, k, P, Q, R, e, l, S int32
	var n int64
	_, _ = F, P
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(v+(l2-l1)<<3))) = n
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)&-1048576)))
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o != l0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(l2) < uint32(f) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+196))
	q = x + f
	if uint32(q) < uint32(l2) {
		goto b
	}
	g = l2 + 1
	h = q
e:
	if uint32(l2) < uint32(f) {
		goto f
	}
	i = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i
	if uint32(g) < uint32(h) {
		goto h
	}
	r = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r - i
	m.StepsLeft = c
	return
j:
	R = m.G0
	e = R - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	l = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, l, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	Fn973(m, S, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = l
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if y != 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if z != 0 {
		goto a
	}
	if o != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	B = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(B) < uint32(C) {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if D == 0 {
		goto m
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	t = *(*int32)(unsafe.Add(a, uint32(d)+144))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+968))
	if H == 3 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if I != 99 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = K - 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) <= uint32(j) {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = N - -1048576
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	k = *(*int32)(unsafe.Add(a, uint32(O)+68))
	P = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(k)+1260)), base.Ui32(int32(1))))
	Q = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+1276)), uint32(Q))
	m.StepsLeft = c - 1
	Fn7353(m, k)
	a = m.M
	c = m.StepsLeft
c:
	goto a
d:
	p = l2 + 1
	if uint32(p) < uint32(f) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = p
	h = w + f
	goto e
f:
	i = l2
	goto g
h:
	r = h
	goto i
k:
	m.StepsLeft = c - 1
	A = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		goto j
	}
	goto l
m:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(s)
	E = *(*int32)(unsafe.Add(a, uint32(b)+252))
	F = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(E)+2284)), base.Ui32(s)))
	goto n
o:
	m.StepsLeft = c - 1
	Fn10874(m, j, u)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5950(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, c, j, d, g, k, l, n, o, p, q, h, r, s, t int32
	var u, v, w, x, y, z, A, B, e, C, D int32
	i = m.G0
	f = 16
	c = i - f
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c + g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if l&g == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&3 != 2 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(s-16)))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+42)))
	if v&128 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn6518(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto c
	}
	e = 0
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 1
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B | 128
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	o = *(*int32)(unsafe.Add(a, uint32(n)+548))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn6609(m, l1+72, l1, d)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto e
	}
	e = 0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto d
	}
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	y = *(*int32)(unsafe.Add(a, uint32(x)+548))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	A = Fn6609(m, l1+72, l1, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto e
	}
	e = 0
	goto a
}
func Fn6030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, c, s, t, u, h, j, v, w, x, e, y, z, k, l int32
	var A, g, B int32
	var n, o, C, D, i, f, p, q, E int64
	r = m.G0
	d = r - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+824)))
	if s == 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(c)+816))
	D = *(*int64)(unsafe.Add(a, uint32(c)+808))
	i = D
	f = C
b:
	*(*int64)(unsafe.Add(a, uint32(c)+808)) = f
	p = i<<23 ^ i
	q = int64(uint64(f)>>26) ^ int64(uint64(p)>>17) ^ f ^ p
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(j)+944))
	if v != 0 {
		goto c
	}
	l = 0
	A = m.G0
	g = A - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	m.StepsLeft = b - 1
	B = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = B
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn943(m, d)
	a = m.M
	b = m.StepsLeft
	n = *(*int64)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn943(m, d)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, uint32(d)))
	if n|o == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+824)))
	if t != 0 {
		goto d
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+824)) = uint8(u)
	i = n
	f = o
	goto b
c:
	w = *(*int32)(unsafe.Add(a, uint32(j)+940))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = x
	m.StepsLeft = b - 1
	e = Fn3396(m, l0, 38)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	if h != 0 {
		goto g
	}
	k = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = k
	m.G0 = d + 16
	m.StepsLeft = b
	return e
e:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(y))
	E = q + f
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(E)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = z
	goto h
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, o, c, d, v, p, k, i, e, w, f, q, x, l, j, y int32
	var r, n, z, A, B, s, g, h, t, C int32
	_ = B
	u = m.G0
	o = 32
	c = u - o
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if d != 0 {
		goto c
	}
	p = 0
d:
	k = p << 2
	i = d + k
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = i
	e = i + k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	if d == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(w) {
		l = d
		j = i
		goto a
	}
	f = d + 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = f + k
	if uint32(q) < uint32(e) {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	l = f
	j = q
a:
	y = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+28)) = uint16(y)
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0 + 16
	if j != e {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	Fn1742(m, c+8)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	p = int32(1) << (uint(o-v) % 32)
	goto d
e:
	l = 0
	j = i
	goto a
g:
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(x) < 2 {
		f = f + 4
		goto f
	}
	goto h
i:
	r = l
	n = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, n, 8413402)
	b = m.M
	a = m.StepsLeft
	s = 4
	g = n + s
	h = r + s
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if uint32(e) <= uint32(g) {
		goto l
	}
	t = 4
	C = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(C) < 2 {
		g = g + t
		h = h + t
		goto k
	}
l:
	if g != e {
		r = h
		n = g
		goto j
	}
	goto b
	goto b
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, e, aq, x, l, y, ar, k, z, A, as, B, C, D, E, F int32
	var at, au, av, G, H, I, aw, c, J, ax, K, ay, L, az, aA, aB int32
	var aC, N, n, O, P, Q, aD, R, S, T, U, aE, aF, aG, V, W int32
	var X, aH, aI, o, p, q, d, f, aJ, h, aK, aL, Y, r, aM, aN int32
	var s, aO, Z, aa, aP, ab, t, ac, ad, ae, af, aQ, aR, ag, ah, ai int32
	var aS, aT, aj, aU, g, aV, ak, al, j, aW, u, i, v, aX, aY, am int32
	var an, aZ, a0, a1, a2, a3, a4, w int32
	var ao int64
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq != 0 {
		k = 9
		goto b
	}
	x = 1
	if uint32(l3) <= uint32(x) {
		goto g
	}
	l = l3
h:
	y = (0-l)&7 + l
	if 103 < uint32(y) {
		k = 25
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[111]))))
	k = ar
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z != 0 {
		goto i
	}
	aw = m.G0
	c = aw - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(J)+72))
	K = *(*int32)(unsafe.Add(a, uint32(ax+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+224))
	if ay != 0 {
		goto j
	}
	L = J + 72
	m.StepsLeft = b - 1
	az = Fn6632(m, l0, L, 28, 1)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	N = aC
l:
	n = *(*int32)(unsafe.Add(a, uint32(N)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if n == 0 {
		goto m
	}
	Q = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25493792, aD, n, 4, Q)
	a = m.M
	b = m.StepsLeft
	S = 20
	T = l0 + S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + S
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	if R != 0 {
		goto n
	}
	V = U
	W = Q
	X = T
o:
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aI
	p = W
	q = aH
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	ai = 0
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return ai
g:
	l = x
	goto h
i:
	A = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = 4
	m.StepsLeft = b - 1
	C = Fn5881(m, l0, 25493792, as, z, B, A)
	a = m.M
	b = m.StepsLeft
	D = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	if C != 0 {
		goto t
	}
	G = A
	H = E
	I = D
u:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	d = G
	goto p
t:
	F = 0
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, (k+2)&255, F, e+12, F)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = at
	H = av
	I = au
	goto u
j:
	N = K
	goto l
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aA
	p = 0
	q = l0 + 12
	goto c
m:
	o = P
	p = 0
	q = O
	goto c
n:
	m.StepsLeft = b - 1
	aE = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = aG
	W = aE
	X = aF
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = m.G0
	h = aJ - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ac = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ac, h+8)
	a = m.M
	b = m.StepsLeft
	ad = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ad)
	ae = l3 * 1
	if ae == ac {
		goto a
	}
	base.MemoryFill(m, ad, int32(0), ae)
a:
	ag = 1
w:
	m.G0 = h + 16
	if ag != 0 {
		goto x
	}
	ah = 0
y:
	ai = ah
	goto r
z:
	af = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	aR = Fn5308(m, aQ+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aR == af {
		ag = af
		goto w
	}
	goto a
v:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(Y != 25489032)&base.B2i32(Y != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO != 0 {
		goto D
	}
	Z = 24
E:
	aa = r + Z
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(aa + l2)
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aP)))
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ao&-4294967296 == -498216206336)&base.B2i32(ao&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	aa = r
	goto F
D:
	Z = 96
	goto E
x:
	ah = d
	goto y
s:
	aj = 0
	aU = m.G0
	g = aU - 16
	m.G0 = g
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+248))
	*(*int32)(unsafe.Add(a, uint32(ak)+248)) = aj
	if al == aj {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aW {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aX != 0 {
		w = u
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aY == 4 {
		w = u
		goto f
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(am)
	an = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a0, i, g+an)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a4 - am
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, e, aq, x, l, y, ar, k, z, A, as, B, C, D, E, F int32
	var at, au, av, G, H, I, aw, c, J, ax, K, ay, L, az, aA, aB int32
	var aC, N, n, O, P, Q, aD, R, S, T, U, aE, aF, aG, V, W int32
	var X, aH, aI, o, p, q, d, f, aJ, h, aK, aL, Y, r, aM, aN int32
	var s, aO, Z, aa, aP, ab, t, ac, ad, ae, af, aQ, aR, ag, ah, ai int32
	var aS, aT, aj, aU, g, aV, ak, al, j, aW, u, i, v, aX, aY, am int32
	var an, aZ, a0, a1, a2, a3, a4, w int32
	var ao int64
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq != 0 {
		k = 9
		goto b
	}
	x = 1
	if uint32(l3) <= uint32(x) {
		goto g
	}
	l = l3
h:
	y = (0-l)&7 + l
	if 103 < uint32(y) {
		k = 25
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[111]))))
	k = ar
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z != 0 {
		goto i
	}
	aw = m.G0
	c = aw - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(J)+72))
	K = *(*int32)(unsafe.Add(a, uint32(ax+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+232))
	if ay != 0 {
		goto j
	}
	L = J + 72
	m.StepsLeft = b - 1
	az = Fn6632(m, l0, L, 29, 1)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	N = aC
l:
	n = *(*int32)(unsafe.Add(a, uint32(N)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if n == 0 {
		goto m
	}
	Q = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25493816, aD, n, 4, Q)
	a = m.M
	b = m.StepsLeft
	S = 20
	T = l0 + S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + S
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	if R != 0 {
		goto n
	}
	V = U
	W = Q
	X = T
o:
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aI
	p = W
	q = aH
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	ai = 0
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return ai
g:
	l = x
	goto h
i:
	A = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = 4
	m.StepsLeft = b - 1
	C = Fn5881(m, l0, 25493816, as, z, B, A)
	a = m.M
	b = m.StepsLeft
	D = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	if C != 0 {
		goto t
	}
	G = A
	H = E
	I = D
u:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	d = G
	goto p
t:
	F = 0
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, (k+2)&255, F, e+12, F)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = at
	H = av
	I = au
	goto u
j:
	N = K
	goto l
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aA
	p = 0
	q = l0 + 12
	goto c
m:
	o = P
	p = 0
	q = O
	goto c
n:
	m.StepsLeft = b - 1
	aE = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = aG
	W = aE
	X = aF
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = m.G0
	h = aJ - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ac = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ac, h+8)
	a = m.M
	b = m.StepsLeft
	ad = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ad)
	ae = l3 * 1
	if ae == ac {
		goto a
	}
	base.MemoryFill(m, ad, int32(0), ae)
a:
	ag = 1
w:
	m.G0 = h + 16
	if ag != 0 {
		goto x
	}
	ah = 0
y:
	ai = ah
	goto r
z:
	af = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	aR = Fn5308(m, aQ+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aR == af {
		ag = af
		goto w
	}
	goto a
v:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(Y != 25489032)&base.B2i32(Y != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO != 0 {
		goto D
	}
	Z = 24
E:
	aa = r + Z
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(aa + l2)
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aP)))
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ao&-4294967296 == -498216206336)&base.B2i32(ao&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	aa = r
	goto F
D:
	Z = 96
	goto E
x:
	ah = d
	goto y
s:
	aj = 0
	aU = m.G0
	g = aU - 16
	m.G0 = g
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+248))
	*(*int32)(unsafe.Add(a, uint32(ak)+248)) = aj
	if al == aj {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aW {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aX != 0 {
		w = u
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aY == 4 {
		w = u
		goto f
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(am)
	an = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a0, i, g+an)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a4 - am
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, l, y, n, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, o, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, p, q, r, d, f, aK, h, aL, aM, Z, s, aN int32
	var aO, t, aP, aa, ab, aQ, ac, u, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, v, i, w, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, x int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	l = 1
	y = l3 << (uint(l) % 32)
	if uint32(y) <= uint32(l) {
		goto g
	}
	n = y
h:
	z = (0-n)&7 + n
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+240))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 30, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	o = *(*int32)(unsafe.Add(a, uint32(O)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if o == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25493840, aE, o, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = aJ
	q = X
	r = aI
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	m.G0 = c + 32
	d = q
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	n = l
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25493840, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	p = aB
	q = 0
	r = l0 + 12
	goto c
m:
	p = Q
	q = 0
	r = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 2
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	t = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(t == 25454080)|base.B2i32(t == 25454032)|base.B2i32(t == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = s + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(u == 25454080)|base.B2i32(u == 25454032) == 0)&base.B2i32(u != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = s
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = v + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1304)))
	if aY != 0 {
		x = v
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		x = v
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	x = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = x
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, l, y, n, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, o, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, p, q, r, d, f, aK, h, aL, aM, Z, s, aN int32
	var aO, t, aP, aa, ab, aQ, ac, u, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, v, i, w, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, x int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	l = 1
	y = l3 << (uint(l) % 32)
	if uint32(y) <= uint32(l) {
		goto g
	}
	n = y
h:
	z = (0-n)&7 + n
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+248))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 31, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	o = *(*int32)(unsafe.Add(a, uint32(O)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if o == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25493864, aE, o, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = aJ
	q = X
	r = aI
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	m.G0 = c + 32
	d = q
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	n = l
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25493864, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	p = aB
	q = 0
	r = l0 + 12
	goto c
m:
	p = Q
	q = 0
	r = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 2
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	t = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(t == 25454080)|base.B2i32(t == 25454032)|base.B2i32(t == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = s + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(u == 25454080)|base.B2i32(u == 25454032) == 0)&base.B2i32(u != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = s
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = v + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1304)))
	if aY != 0 {
		x = v
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		x = v
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	x = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = x
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, x, y, l, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, n, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, o, p, q, d, f, aK, h, aL, aM, Z, r, aN int32
	var aO, s, aP, aa, ab, aQ, ac, t, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, u, i, v, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, w int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	x = 1
	y = l3 << 2
	if uint32(y) <= uint32(x) {
		goto g
	}
	l = y
h:
	z = (0-l)&7 + l
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+256))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 32, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	n = *(*int32)(unsafe.Add(a, uint32(O)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if n == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25493888, aE, n, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aJ
	p = X
	q = aI
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	l = x
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25493888, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aB
	p = 0
	q = l0 + 12
	goto c
m:
	o = Q
	p = 0
	q = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 4
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aY != 0 {
		w = u
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		w = u
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, x, y, l, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, n, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, o, p, q, d, f, aK, h, aL, aM, Z, r, aN int32
	var aO, s, aP, aa, ab, aQ, ac, t, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, u, i, v, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, w int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	x = 1
	y = l3 << 2
	if uint32(y) <= uint32(x) {
		goto g
	}
	l = y
h:
	z = (0-l)&7 + l
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+264))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 33, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	n = *(*int32)(unsafe.Add(a, uint32(O)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if n == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25493912, aE, n, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aJ
	p = X
	q = aI
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	l = x
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25493912, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aB
	p = 0
	q = l0 + 12
	goto c
m:
	o = Q
	p = 0
	q = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 4
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aY != 0 {
		w = u
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		w = u
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, x, y, l, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, n, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, o, p, q, d, f, aK, h, aL, aM, Z, r, aN int32
	var aO, s, aP, aa, ab, aQ, ac, t, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, u, i, v, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, w int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	x = 1
	y = l3 << 2
	if uint32(y) <= uint32(x) {
		goto g
	}
	l = y
h:
	z = (0-l)&7 + l
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+272))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 34, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	n = *(*int32)(unsafe.Add(a, uint32(O)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if n == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25493936, aE, n, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aJ
	p = X
	q = aI
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	l = x
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25493936, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aB
	p = 0
	q = l0 + 12
	goto c
m:
	o = Q
	p = 0
	q = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 4
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aY != 0 {
		w = u
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		w = u
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, x, y, l, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, n, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, o, p, q, d, f, aK, h, aL, aM, Z, r, aN int32
	var aO, s, aP, aa, ab, aQ, ac, t, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, u, i, v, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, w int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	x = 1
	y = l3 << 3
	if uint32(y) <= uint32(x) {
		goto g
	}
	l = y
h:
	z = (0-l)&7 + l
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+280))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 35, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	n = *(*int32)(unsafe.Add(a, uint32(O)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if n == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25493960, aE, n, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aJ
	p = X
	q = aI
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	l = x
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25493960, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aB
	p = 0
	q = l0 + 12
	goto c
m:
	o = Q
	p = 0
	q = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 8
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aY != 0 {
		w = u
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		w = u
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, e, aq, x, l, y, ar, k, z, A, as, B, C, D, E, F int32
	var at, au, av, G, H, I, aw, c, J, ax, K, ay, L, az, aA, aB int32
	var aC, N, n, O, P, Q, aD, R, S, T, U, aE, aF, aG, V, W int32
	var X, aH, aI, o, p, q, d, f, aJ, h, aK, aL, Y, r, aM, aN int32
	var s, aO, Z, aa, aP, ab, t, ac, ad, ae, af, aQ, aR, ag, ah, ai int32
	var aS, aT, aj, aU, g, aV, ak, al, j, aW, u, i, v, aX, aY, am int32
	var an, aZ, a0, a1, a2, a3, a4, w int32
	var ao int64
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq != 0 {
		k = 9
		goto b
	}
	x = 1
	if uint32(l3) <= uint32(x) {
		goto g
	}
	l = l3
h:
	y = (0-l)&7 + l
	if 103 < uint32(y) {
		k = 25
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[111]))))
	k = ar
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z != 0 {
		goto i
	}
	aw = m.G0
	c = aw - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(J)+72))
	K = *(*int32)(unsafe.Add(a, uint32(ax+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+288))
	if ay != 0 {
		goto j
	}
	L = J + 72
	m.StepsLeft = b - 1
	az = Fn6632(m, l0, L, 36, 1)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	N = aC
l:
	n = *(*int32)(unsafe.Add(a, uint32(N)+292))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if n == 0 {
		goto m
	}
	Q = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25493984, aD, n, 4, Q)
	a = m.M
	b = m.StepsLeft
	S = 20
	T = l0 + S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + S
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	if R != 0 {
		goto n
	}
	V = U
	W = Q
	X = T
o:
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aI
	p = W
	q = aH
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	ai = 0
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return ai
g:
	l = x
	goto h
i:
	A = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = 4
	m.StepsLeft = b - 1
	C = Fn5881(m, l0, 25493984, as, z, B, A)
	a = m.M
	b = m.StepsLeft
	D = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	if C != 0 {
		goto t
	}
	G = A
	H = E
	I = D
u:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	d = G
	goto p
t:
	F = 0
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, (k+2)&255, F, e+12, F)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = at
	H = av
	I = au
	goto u
j:
	N = K
	goto l
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aA
	p = 0
	q = l0 + 12
	goto c
m:
	o = P
	p = 0
	q = O
	goto c
n:
	m.StepsLeft = b - 1
	aE = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = aG
	W = aE
	X = aF
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = m.G0
	h = aJ - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ac = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ac, h+8)
	a = m.M
	b = m.StepsLeft
	ad = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ad)
	ae = l3 * 1
	if ae == ac {
		goto a
	}
	base.MemoryFill(m, ad, int32(0), ae)
a:
	ag = 1
w:
	m.G0 = h + 16
	if ag != 0 {
		goto x
	}
	ah = 0
y:
	ai = ah
	goto r
z:
	af = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	aR = Fn5308(m, aQ+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aR == af {
		ag = af
		goto w
	}
	goto a
v:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(Y != 25489032)&base.B2i32(Y != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO != 0 {
		goto D
	}
	Z = 24
E:
	aa = r + Z
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(aa + l2)
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aP)))
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ao&-4294967296 == -498216206336)&base.B2i32(ao&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	aa = r
	goto F
D:
	Z = 96
	goto E
x:
	ah = d
	goto y
s:
	aj = 0
	aU = m.G0
	g = aU - 16
	m.G0 = g
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+248))
	*(*int32)(unsafe.Add(a, uint32(ak)+248)) = aj
	if al == aj {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aW {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aX != 0 {
		w = u
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aY == 4 {
		w = u
		goto f
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(am)
	an = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a0, i, g+an)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a4 - am
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, x, y, l, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, n, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, o, p, q, d, f, aK, h, aL, aM, Z, r, aN int32
	var aO, s, aP, aa, ab, aQ, ac, t, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, u, i, v, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, w int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	x = 1
	y = l3 << 3
	if uint32(y) <= uint32(x) {
		goto g
	}
	l = y
h:
	z = (0-l)&7 + l
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+296))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 37, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	n = *(*int32)(unsafe.Add(a, uint32(O)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if n == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494008, aE, n, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aJ
	p = X
	q = aI
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	l = x
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494008, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aB
	p = 0
	q = l0 + 12
	goto c
m:
	o = Q
	p = 0
	q = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 8
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aY != 0 {
		w = u
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		w = u
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, x, y, l, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, n, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, o, p, q, d, f, aK, h, aL, aM, Z, r, aN int32
	var aO, s, aP, aa, ab, aQ, ac, t, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, u, i, v, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, w int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	x = 1
	y = l3 << 3
	if uint32(y) <= uint32(x) {
		goto g
	}
	l = y
h:
	z = (0-l)&7 + l
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+304))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 38, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	n = *(*int32)(unsafe.Add(a, uint32(O)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if n == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494032, aE, n, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aJ
	p = X
	q = aI
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	m.G0 = c + 32
	d = p
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	l = x
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494032, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	o = aB
	p = 0
	q = l0 + 12
	goto c
m:
	o = Q
	p = 0
	q = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 8
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	if aY != 0 {
		w = u
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		w = u
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	w = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = w
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, l, y, n, z, as, k, A, B, at, C, D, E, F int32
	var G, au, av, aw, H, I, J, ax, c, K, ay, L, az, N, aA, aB int32
	var aC, aD, O, o, P, Q, R, aE, S, T, U, V, aF, aG, aH, W int32
	var X, Y, aI, aJ, p, q, r, d, f, aK, h, aL, aM, Z, s, aN int32
	var aO, t, aP, aa, ab, aQ, ac, u, ad, ae, af, ag, aR, aS, ah, ai int32
	var aj, aT, aU, ak, aV, g, aW, al, am, j, aX, v, i, w, aY, aZ int32
	var an, ao, a0, a1, a2, a3, a4, a5, x int32
	var ap int64
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		k = 9
		goto b
	}
	l = 1
	y = l3 << (uint(l) % 32)
	if uint32(y) <= uint32(l) {
		goto g
	}
	n = y
h:
	z = (0-n)&7 + n
	if 103 < uint32(z) {
		k = 25
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>3))+uint32(_consts[111]))))
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 0 {
		goto i
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(L)+312))
	if az != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, N, 39, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	O = aD
l:
	o = *(*int32)(unsafe.Add(a, uint32(O)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if o == 0 {
		goto m
	}
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494056, aE, o, 4, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = aJ
	q = X
	r = aI
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	m.G0 = c + 32
	d = q
p:
	if d != 0 {
		goto q
	}
	aj = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+796))
	if aU != 0 {
		goto s
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
g:
	n = l
	goto h
i:
	B = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 4
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494056, at, A, C, B)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto t
	}
	H = B
	I = F
	J = E
u:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	d = H
	goto p
t:
	G = 0
	m.StepsLeft = b - 1
	au = Fn1633(m, l0, (k+2)&255, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = au
	I = aw
	J = av
	goto u
j:
	O = L
	goto l
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	p = aB
	q = 0
	r = l0 + 12
	goto c
m:
	p = Q
	q = 0
	r = P
	goto c
n:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (k+2)&255, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = aH
	X = aF
	Y = aG
	goto o
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	h = aK - 16
	m.G0 = h
	if f != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, ad, h+8)
	a = m.M
	b = m.StepsLeft
	ae = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 2
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
w:
	m.G0 = h + 16
	if ah != 0 {
		goto x
	}
	ai = 0
y:
	aj = ai
	goto r
z:
	ag = 0
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aS = Fn5308(m, aR+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aS == ag {
		ah = ag
		goto w
	}
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	t = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(t == 25454080)|base.B2i32(t == 25454032)|base.B2i32(t == 25454056) != 0 {
		goto C
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP != 0 {
		goto D
	}
	aa = 24
E:
	ab = s + aa
F:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ab + l2)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(u == 25454080)|base.B2i32(u == 25454032) == 0)&base.B2i32(u != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto B
C:
	ab = s
	goto F
D:
	aa = 96
	goto E
x:
	ai = d
	goto y
s:
	ak = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aX {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = v + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1304)))
	if aY != 0 {
		x = v
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aZ == 4 {
		x = v
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a1, i, g+ao)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	x = a5 - an
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = x
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, i, Q, w, s, R, S, x, g, j, o, c, T, k, y, U int32
	var z, A, V, t, B, W, C, D, X, q, E, Y, Z, e, aa, ab int32
	var F, u, ac, ad, G, h, l, p, d, ae, n, H, af, I, J, ag int32
	var v, K, ah, L, N, ai, r, O, aj, ak, f, al int32
	P = m.G0
	i = P - 32
	m.G0 = i
	switch l1 - 1 {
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
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8590971
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 32
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 616, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 619, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 618, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F&64 != 0 {
		goto m
	}
	u = ab
n:
	if F&1024 != 0 {
		goto o
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(u+l2<<1))))
	G = ad
p:
	h = G & 65535
	l = 0
	p = m.G0
	d = p + -64
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25397120
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(l)
	ae = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(base.B2i32(l0 != l))
	m.StepsLeft = b - 1
	n = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n
	if n == l {
		goto q
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(n)+63)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 64
	if uint32((h-32)&65535) <= 94 {
		goto r
	}
	if 254 < uint32((h-1)&65535) {
		L = h
		goto d
	}
	v = h
s:
	m.StepsLeft = b - 1
	K = Fn1010(m, 25455824, v, 19)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		L = v
		goto d
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	m.StepsLeft = b - 1
	Fn5445(m, p+-36, 8534728, p+-48)
	a = m.M
	b = m.StepsLeft
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if ai == 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	f = ak
b:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25455760
	al = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	m.G0 = d - -64
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	m.StepsLeft = b - 1
	Fn11038(m, l0, 617, i+16, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w&64 != 0 {
		goto u
	}
	s = Q
v:
	if w&1024 != 0 {
		goto w
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<1))))
	x = S
x:
	g = x & 65535
	j = 0
	o = m.G0
	c = o + -64
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25397120
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	T = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(base.B2i32(l0 != j))
	m.StepsLeft = b - 1
	k = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	if k == j {
		goto y
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(k)+63)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 64
	if uint32((g-32)&65535) <= 94 {
		goto z
	}
	if 254 < uint32((g-1)&65535) {
		C = g
		goto f
	}
	t = g
A:
	m.StepsLeft = b - 1
	B = Fn1010(m, 25455824, t, 19)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		C = t
		goto f
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn5445(m, o+-36, 8534728, o+-48)
	a = m.M
	b = m.StepsLeft
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if X == 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	e = Z
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25455760
	aa = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	m.StepsLeft = b - 1
	Fn11038(m, l0, 615, i, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	s = l3 + 8
	goto v
w:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s+l2))))
	x = R
	goto x
y:
	m.StepsLeft = b - 1
	Fn5443(m, o+-36)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y == 0 {
		e = j
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if U&1 == 0 {
		e = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, y)
	a = m.M
	b = m.StepsLeft
	e = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if uint32(g) < 256 {
		goto C
	}
	D = 8541750
D:
	m.StepsLeft = b - 1
	Fn5445(m, o+-36, D, c)
	a = m.M
	b = m.StepsLeft
	goto g
z:
	A = 92
	if g == A {
		t = A
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(g)
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	goto g
C:
	D = 8541764
	goto D
B:
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if E == q {
		e = q
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if Y&1 == 0 {
		e = q
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, E)
	a = m.M
	b = m.StepsLeft
	e = q
	goto c
m:
	u = l3 + 8
	goto n
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u+l2))))
	G = ac
	goto p
q:
	m.StepsLeft = b - 1
	Fn5443(m, p+-36)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if H == 0 {
		f = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if af&1 == 0 {
		f = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, H)
	a = m.M
	b = m.StepsLeft
	f = l
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if uint32(h) < 256 {
		goto E
	}
	N = 8541750
F:
	m.StepsLeft = b - 1
	Fn5445(m, p+-36, N, d)
	a = m.M
	b = m.StepsLeft
	goto e
r:
	J = 92
	if h == J {
		v = J
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(h)
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	goto e
E:
	N = 8541764
	goto F
t:
	r = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if O == r {
		f = r
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aj&1 == 0 {
		f = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, O)
	a = m.M
	b = m.StepsLeft
	f = r
	goto b
}
func Fn6551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, e, p, f, q, r, g, h, s, t, i, u, v, w, x int32
	var j, y, z, k, d, A, B, l int32
	var C, n int64
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+436))
	if e != q {
		goto c
	}
d:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(g)
	l = 1
e:
	m.G0 = b + 16
	m.StepsLeft = c
	return l
f:
	h = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(t+24)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	i = b + h
	m.StepsLeft = c - 1
	u = Fn6853(m, l0, i, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if v == 0 {
		goto a
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(x+40)))
	if base.B2i32(n != -515396075519)&base.B2i32(n&-4294967296 != -502511173632) != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = c - 1
	y = Fn6552(m, l0, i, l2, b+3)
	a = m.M
	c = m.StepsLeft
	if y == j {
		d = j
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if z != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(k)
a:
	d = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	l = d
	goto e
c:
	r = *(*int32)(unsafe.Add(a, uint32(f)+420))
	if e != r {
		goto f
	}
	goto d
g:
	d = 0
	goto b
}
func Fn6555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, o, d, p, q, e, f, r, s, t, g, h, u, v int32
	var i, w, x, y, z int32
	var j, A, k int64
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int64)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	d = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	if k&-4294967296 != -498216206336 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != base.I32_wrap_i64(k) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j&4294967295 | -498216206336
a:
	e = b + 8
	f = b + 28
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, e, l3, l4)
	a = m.M
	c = m.StepsLeft
	i = u
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 32
	m.StepsLeft = c
	return i
b:
	m.StepsLeft = c - 1
	v = Fn6978(m, l0, f, e, l3, l4)
	a = m.M
	c = m.StepsLeft
	i = v
	goto c
}
func Fn6556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, o, d, p, q, e, f, r, s, t, g, h, u, v int32
	var i, w, x, y, z int32
	var j, A, k int64
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int64)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	d = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	if k&-4294967296 != -498216206336 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != base.I32_wrap_i64(k) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j&4294967295 | -498216206336
a:
	e = b + 8
	f = b + 28
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, f, l2, l3, e, l5)
	a = m.M
	c = m.StepsLeft
	i = u
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 32
	m.StepsLeft = c
	return i
b:
	m.StepsLeft = c - 1
	v = Fn7013(m, l0, f, l2, l3, e, l5)
	a = m.M
	c = m.StepsLeft
	i = v
	goto c
}
func Fn6599(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, n, o, p, q, r, s, e, i, f, t, u, v, g, w int32
	var x, c, y, z, j, A, b, B, C, k int32
	var l int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 1
	if uint32(d-h) <= uint32(h) {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d == 2 {
		goto c
	}
d:
	if d == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = e & 3
	if 2 <= uint32(i) {
		goto g
	}
	g = e & -4
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if w&1 != 0 {
		goto h
	}
	c = g
i:
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if y&1 != 0 {
		goto j
	}
	j = c
k:
	A = *(*int32)(unsafe.Add(a, uint32(j+32)))
	b = A
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int64)(unsafe.Add(a, uint32(B+24)))
	if l&-4294967296 == -523986010112 {
		goto l
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))+104)))
	k = C
m:
	return k & 1
l:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n == 2 {
		k = 0
		goto m
	}
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = p
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	b = r
	goto a
g:
	if i == 3 {
		goto n
	}
	f = e & -4
	t = 0
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if u&1 == t {
		b = f
		goto a
	}
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	b = v & -8
	goto a
h:
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	c = x & -8
	goto i
j:
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	j = z & -8
	goto k
}
func Fn6650(m *base.Module, l0 int32) {
	var V uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, v, w, x, h, X, y, Y, d, i, e, z, Z, A, B int32
	var f, aa, C, D, E, F, j, k, l, n, o, ab, p, g, ac, q int32
	var r, ad, G, H, s, ae, af, ag, ah, I, ai, J, aj, K, L, ak int32
	var al, N, am, an, O, ao, ap, aq, ar, t, as, at, P, au, av, Q int32
	var R, aw, ax, S, ay, az, T, aA, aB, aC, aD, u, aE, aF, U, aG int32
	_, _, _, _, _ = ac, as, au, aE, aG
	W = m.G0
	c = W - 32
	m.G0 = c
	v = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	w = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	m.StepsLeft = b - 1
	x = Fn1044(m, v)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto e
	}
	aj = m.G1
	K = 40
	*(*int32)(unsafe.Add(a, uint32(aj+K))) = x
	L = 8530256
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+K)))
	m.StepsLeft = b - 1
	N = Fn927(m, al)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	if am < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	an = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	O = an
g:
	ao = *(*int32)(unsafe.Add(a, _consts[85]))
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if aq == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ar = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	as = Fn985(m, L, ar, 1, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, t)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	at = Fn1018(m, N)
	a = m.M
	b = m.StepsLeft
	P = 25925896
	m.StepsLeft = b - 1
	au = Fn985(m, N, at, 1, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[86])) = ap
	*(*int32)(unsafe.Add(a, _consts[85])) = ao
	if base.B2i32(O == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	av = m.G1
	Q = 40
	*(*int32)(unsafe.Add(a, uint32(av+Q))) = r
	R = 8530192
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw+Q)))
	m.StepsLeft = b - 1
	S = Fn927(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, _consts[84]))
	if ay < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	az = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	T = az
m:
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aC == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aD = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aE = Fn985(m, R, aD, 1, u)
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
n:
	m.StepsLeft = b - 1
	aF = Fn1018(m, S)
	a = m.M
	b = m.StepsLeft
	U = 25925896
	m.StepsLeft = b - 1
	aG = Fn985(m, S, aF, 1, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[86])) = aB
	*(*int32)(unsafe.Add(a, _consts[85])) = aA
	if base.B2i32(T == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	if h == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if X != 0 {
		goto c
	}
	y = c + 12
	m.StepsLeft = b - 1
	Fn6651(m, h, l0, y)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	Fn6647(m, Y, y)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	z = e & 128
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = e & 15
	if A == i {
		k = i
		l = i
		goto a
	}
	B = m.G1
	f = B + 52
	aa = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != C&1073741823 {
		q = 63
		goto b
	}
	if e&3 != 1 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D - 1
	r = 0
q:
	if r != 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ad != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != J {
		goto t
	}
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	r = q
	goto q
a:
	n = d + 4
v:
	V++
	if V&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(o), base.Ui32(k)))
	if o != ab {
		goto v
	}
	p = 0
	if base.B2i32(A == p)|base.B2i32(z == p) == p {
		goto w
	}
x:
	g = 0
	if base.B2i32(Z == g)&base.B2i32(g <= o) != 0 {
		q = g
		goto b
	}
	ac = base.AtomicNotify(m, n, int32(0), int32(1))
	q = g
	goto b
d:
	if z != 0 {
		goto y
	}
z:
	E = C << 1 & (e << 29) >> 31 & 2147483647
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	if j == B+124 {
		k = E
		l = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j-4))) = F
	k = E
	l = f
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = d + 16
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = 0
	goto x
r:
	G = 0
	H = G
	s = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae+s)))
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+324))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	I = H + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(I) < uint32(ai) {
		H = I
		s = s + 4
		goto A
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto u
f:
	O = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	T = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn6651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, l, B, C, c, e, r, g, n, s, D, t, d, u int32
	var h, o, v, p, w, E, F, i, j, f, G, x, y, H, I, J int32
	var k, K int32
	q = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	l = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	r = e << 2
	g = c + r
	if e == q {
		d = c
		goto b
	}
	n = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = c + n
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if D == l1 {
		d = s
		goto b
	}
	t = n + 4
	if r != t {
		n = t
		goto c
	}
	i = g
	j = c
	f = e
a:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = G - 1
	x = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = f - (j+f<<(uint(x)%32)-i)>>(uint(x)%32)
	if uint32(l) < 15 {
		goto d
	}
	J = m.G0
	k = J - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	m.StepsLeft = b - 1
	K = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = K
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d == g {
		i = d
		j = c
		f = e
		goto a
	}
	u = d + 4
	if u == g {
		i = d
		j = c
		f = e
		goto a
	}
	h = d
	o = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 != v {
		goto f
	}
	p = h
g:
	w = o + 4
	if w != g {
		h = p
		o = w
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	i = p
	j = F
	f = E
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	p = h + 4
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = l0 + l<<2
	H = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = H - 1
	m.StepsLeft = b - 1
	I = Fn11036(m, l0+328, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto h
	}
	m.StepsLeft = b
	return
}
func Fn6668(m *base.Module, l0 int32, l1 int32) float64 {
	w := m.M
	var b, d, i, j, k, c, g, l, n, o, p, a, e, f, q, r int64
	var s, t int64
	var u, v float64
	var h, x int32
	b = *(*int64)(unsafe.Add(w, uint32(l0)))
	d = *(*int64)(unsafe.Add(w, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	c = base.I64_clz(d)
	h = base.I32_wrap_i64(c) ^ 63
	if c != 63 {
		goto c
	}
	g = 0
d:
	l = c ^ 127
	if 53 <= uint32(h) {
		goto e
	}
	a = g | int64(uint64(b)>>(uint(base.I64_extend_i32_u(h))%64))
	e = l
	f = b << (uint(c+4294967286) % 64)
a:
	if a&2048 == 0 {
		goto f
	}
	x = base.B2i32(a&4096|f != 0)
	if a&4096|f != 0 {
		goto g
	}
	q = a
h:
	r = q
	s = e + base.I64_extend_i32_u(base.B2i32(18446744073709549567 < uint64(a))&x)
i:
	if l1 != 0 {
		goto j
	}
	t = 0
k:
	return base.F64_reinterpret_i64(s<<52 | t | int64(uint64(r)>>12) + 4607182418800017408)
b:
	if 9007199254740993 <= uint64(b) {
		goto l
	}
	u = base.F64_convert_i64_u(b)
	if l1 != 0 {
		goto m
	}
	v = u
n:
	return v
l:
	i = base.I64_clz(b)
	j = i ^ 63
	k = -1
	a = b << (uint(64-j) % 64)
	e = j
	f = b & (k<<(uint(10-i)%64) ^ k)
	goto a
m:
	v = base.F64_neg(u)
	goto n
c:
	g = d << (uint(base.I64_extend_i32_u(64-h)) % 64)
	goto d
e:
	n = -1
	o = d & (n<<(uint(10-c)%64) ^ n)
	if o == 0 {
		goto o
	}
	p = o
p:
	a = g
	e = l
	f = p
	goto a
o:
	p = b
	goto p
f:
	r = a
	s = e
	goto i
g:
	q = a + 2048
	goto h
j:
	t = int64(-9223372036854775807 - 1)
	goto k
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, d, e, f, n, g, o, p, q, r, h, i, s, t int32
	var u, v, w, x, y, z, j int32
	var A int64
	_ = z
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	if l4&1 != 0 {
		goto d
	}
	d = 68
e:
	if l4&4 != 0 {
		goto f
	}
	e = 3
g:
	if l4&2 != 0 {
		goto h
	}
	f = 48
i:
	n = l4<<6&512 | (d | e | f)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(n)
	g = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if h != 0 {
		goto j
	}
a:
	m.StepsLeft = c - 1
	s = Fn7000(m, l0, l1, l2, g, b+4)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if s != 0 {
		goto b
	}
c:
	j = 0
k:
	m.G0 = b + 48
	m.StepsLeft = c
	return j
d:
	d = 76
	goto e
f:
	e = 1
	goto g
h:
	f = 16
	goto i
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		j = 1
		goto k
	}
	m.StepsLeft = c - 1
	z = Fn1070(m, b+4, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	goto c
l:
	m.StepsLeft = c - 1
	v = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, g, b+4)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if v == 0 {
		goto c
	}
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		goto l
	}
	goto a
	goto a
}
func Fn6895(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, r, e, f, g, h, i, s, j, k, t, u, v int32
	var l, w, x, n, y, z, A, o, B int32
	_, _, _, _ = u, w, z, B
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = q - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto a
	}
	e = 4
	f = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = g + 8
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if uint32(e) <= uint32(i) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	k = c + 8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10921(m, h, k, t, 2, j, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn5928(m, k)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 1
	if uint32(v-l) <= uint32(l) {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	n = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10921(m, h, n, y, 6, 4, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn5928(m, n)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 1
	if uint32(A-o) <= uint32(o) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto a
b:
	switch i - 4 {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto h
	case 6:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	w = Fn5928(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
f:
	m.StepsLeft = b - 1
	B = Fn5928(m, f)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn6918(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, ap, aq, ar, x, Q, as, at, y, R, c, au, h, d, z, p int32
	var S, A, av, aw, ax, ay, az, aA, aB, aC, aD, aE, T, B, U, i int32
	var aF, aG, C, j, q, V, D, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, W, k, aR, aS, X, Y, aT, E, Z, aa, r, s, aU, ab, l int32
	var F, ac, aV, G, ad, t, ae, af, aW, H, ag, aX, aY, aZ, a0, a1 int32
	var g, a2, I, J, ah, a3, a4, ai, a5, u, n, K, aj, a6, e, f int32
	var v, ak, L, a7, a8, a9, ba, bb, bc, bd, be, bf, al, N, am, o int32
	var bg, bh, bi, bj, O int32
	var w, an, P int64
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ao)+136)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(aq)+124)) = ar
	x = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if x == 0 {
		goto d
	}
	Q = 1
	as = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(Q)))
	if as != Q {
		goto d
	}
	m.StepsLeft = b - 1
	at = Fn7094(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if R != 0 {
		goto i
	}
	E = y
j:
	if l0+80 != E {
		goto k
	}
l:
	Z = l0 + 48
	aa = 0
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if r != 0 {
		goto m
	}
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aZ)+1228)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+1212))
	I = g + 1212
	if a2 == I {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g)+1224)) = a1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	*(*uint8)(unsafe.Add(a, uint32(a3)+1232)) = uint8(a4)
	ai = l0 + 20
	a5 = m.G0
	u = a5 - 16
	m.G0 = u
	n = *(*int32)(unsafe.Add(a, uint32(ai)))
	if n != 0 {
		goto q
	}
r:
	m.G0 = u + 16
	m.StepsLeft = b
	return
i:
	c = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G0
	h = au - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto a
	}
	z = c + 32
	p = d & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S == 0 {
		goto t
	}
	i = S
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aF != 1 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if z == aG {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1413(m, i+128, h+8)
	a = m.M
	b = m.StepsLeft
a:
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if uint64(w) < 18446743571198377984 {
		goto b
	}
	C = c + 24
	j = base.I32_wrap_i64(w)
	q = j & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V == 0 {
		goto w
	}
	k = V
x:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if aR != 1 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if C == aS {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1413(m, k, h+12)
	a = m.M
	b = m.StepsLeft
b:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if X != 0 {
		goto z
	}
A:
	m.G0 = h + 16
	Y = c + 40
	if uint32(Y) < uint32(y+R*40) {
		c = Y
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	E = aT
	goto j
t:
	A = *(*int32)(unsafe.Add(a, uint32(p)+32))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if av == 0 {
		goto a
	}
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aw)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		B = d
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ax == 1 {
		goto B
	}
C:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, aC, d, aE)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if T == 0 {
		goto a
	}
	B = T
e:
	U = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if U == 0 {
		goto a
	}
	i = U
	goto u
B:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA+172)))
	if az != aB {
		B = d
		goto e
	}
	goto C
v:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 0
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if aH == 0 {
		goto b
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		P = w
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if aJ == 1 {
		goto D
	}
E:
	aO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, aO, j, aQ)
	a = m.M
	b = m.StepsLeft
	an = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(an) < 18446743571198377984 {
		goto b
	}
	P = an
f:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if W == 0 {
		goto b
	}
	k = W
	goto x
D:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if aL != aN {
		P = w
		goto f
	}
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	goto b
z:
	m.StepsLeft = b - 1
	Fn4953(m, X)
	a = m.M
	b = m.StepsLeft
	goto A
k:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if s != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto n
F:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	ab = int32(1) << (uint(32-aU) % 32)
	l = s + ab<<2
	F = s
	ac = aa
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(aV) < 2 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ad != 0 {
		goto I
	}
	H = G
J:
	if H == 4 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
g:
	ag = ac + 1
	if ag != ab {
		l = l + 20
		F = F + 4
		ac = ag
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto G
I:
	t = G
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if ae != 0 {
		goto L
	}
M:
	af = t + 4
	if uint32(af) < uint32(G+ad<<2) {
		t = af
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = aW
	goto J
L:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(g)+1224)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1212)) = J + 3816
	ah = *(*int32)(unsafe.Add(a, uint32(J)+3820))
	*(*int32)(unsafe.Add(a, uint32(g)+1216)) = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+3820)) = I
	goto p
q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aj != 0 {
		goto N
	}
	O = K
O:
	if O != 16 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto r
N:
	a6 = m.G1
	e = K + 12
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	v = f & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak == 0 {
		goto S
	}
	o = ak
T:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if bg != 1 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if bh == e {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1413(m, o+128, u+12)
	a = m.M
	b = m.StepsLeft
c:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e-8))))
	if uint32(bi) < 4 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	O = bj
	goto O
S:
	L = *(*int32)(unsafe.Add(a, uint32(v)+32))
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if a7 == 0 {
		goto c
	}
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(a8)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		N = f
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if a9 == 1 {
		goto X
	}
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, bd, f, bf)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == 0 {
		goto c
	}
	N = al
h:
	am = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if am == 0 {
		goto c
	}
	o = am
	goto T
X:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+68))
	bc = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if bb != bc {
		N = f
		goto h
	}
	goto Y
U:
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = 0
	goto c
V:
	if uint32(K+aj<<4) <= uint32(e+4) {
		goto W
	}
	e = e + 16
	goto R
P:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn6983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, l, h, n, w, x, O, P, y, Q, c, o, R, z, S int32
	var p, A, d, q, T, B, U, e, C, r, i, V, W, X, Y, j int32
	var D, E, Z, aa, F, G, ab, H, I, ac, k, f, ad, s, ae, t int32
	var J, u, af, v, K, L int32
	_ = S
	N = m.G0
	g = N - 16
	m.G0 = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(l == 25516576)|base.B2i32(l == 25516600) != 0 {
		goto a
	}
	h = l - 16
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n&1 != 0 {
		goto a
	}
	if uint32(n) < 2097152 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	x = int32(uint32(n) >> 21)
	O = base.I32_div_u_s(w+x+2, int32(3))
	if uint32(O) <= uint32(w) {
		c = x
		o = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn6982(m, l0)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = P - 16
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	c = int32(uint32(Q) >> 21)
	o = y
d:
	R = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	m.StepsLeft = b - 1
	S = Fn6990(m, l1, l2+c, z, g+12)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = c + R + 2
	if p == A {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = T - 16
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	e = B - int32(uint32(U)>>18)&16376
	C = 3
	r = A << (uint(C) % 32)
	i = p << (uint(C) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if V == 0 {
		goto f
	}
	if e&1048575 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Y = Fn3412(m, q+996, e, i, 1)
	a = m.M
	b = m.StepsLeft
	f = Y
b:
	if f == 0 {
		goto i
	}
	L = f + c<<3
	*(*int32)(unsafe.Add(a, uint32(L+8))) = p - c - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L + 16
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	c = 0
	o = h
	goto d
f:
	m.StepsLeft = b - 1
	W = Fn3412(m, q+996, e, i, 0)
	a = m.M
	b = m.StepsLeft
	f = W
	goto b
j:
	if uint32(i) < uint32(r) {
		goto k
	}
	j = (i + 7) & -8
	if 1024 < uint32(j) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + j
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Z) < uint32(E) {
		goto l
	}
	H = D
	I = E
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	k = H
n:
	if k == 0 {
		goto o
	}
	if r != 0 {
		goto p
	}
q:
	f = k
	goto b
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e&-1048576)+8)))
	if X != 2 {
		goto j
	}
	goto h
k:
	f = e
	goto b
c:
	m.StepsLeft = b - 1
	ac = Fn3406(m, q+996, j, 1)
	a = m.M
	b = m.StepsLeft
	k = ac
	goto n
l:
	m.StepsLeft = b - 1
	aa = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if aa != 99 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = F + j
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ab) < uint32(G) {
		goto c
	}
	H = F
	I = G
	goto m
o:
	f = 0
	goto b
p:
	base.MemoryCopy(m, k, e, r)
	goto q
i:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 2 <= ad {
		goto r
	}
s:
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	s = l1 + 1104
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if s == ae {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	u = l1 + 1128
	af = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if u == af {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	t = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = t + 3936
	J = *(*int32)(unsafe.Add(a, uint32(t)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = J
	*(*int32)(unsafe.Add(a, uint32(J))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+3940)) = s
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = v + 3816
	K = *(*int32)(unsafe.Add(a, uint32(v)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+3820)) = u
	goto w
}
func Fn7005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, l, n, e, f, g, h, o, i, j, p, q, r, s, t int32
	var k, u, v int32
	var w int64
	_ = t
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	e = 1
	if l4&e != 0 {
		goto a
	}
	f = 68
b:
	if l4&4 != 0 {
		goto c
	}
	g = 3
d:
	if l4&2 != 0 {
		goto e
	}
	h = 48
f:
	o = l4<<6&512 | (f | g | h)
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	i = d + -48
	j = d + -44
	m.StepsLeft = c - 1
	p = Fn7000(m, l0, l1, i, d+-24, j)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if p != 0 {
		goto g
	}
h:
	k = 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	m.G0 = b - -64
	m.StepsLeft = c
	return k
a:
	f = 76
	goto b
c:
	g = 1
	goto d
e:
	h = 16
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == 0 {
		k = e
		goto i
	}
	m.StepsLeft = c - 1
	t = Fn1070(m, j, l0, l1, i)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn7016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, k, l, J, K, w, n, o, L, N, j, O, x, P, Q int32
	var R, y, p, S, c, g, z, A, T, U, h, q, B, r, V, e int32
	var s, C, D, W, t, X, E, Y, u, Z, F, G, aa, i, ab, ac int32
	var ad, v int32
	var H, f int64
	I = m.G0
	d = I - 16
	m.G0 = d
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	if H&-4294967296 != -498216206336 {
		goto a
	}
	k = base.I32_wrap_i64(H)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if J&48 != 0 {
		j = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if K != 25500332 {
		j = l
		goto b
	}
	w = k + 8
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(w+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if L&48 != 0 {
		j = o
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if N == 25500332 {
		w = n + 8
		goto g
	}
	j = o
b:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(O)))
	if x != 25511672 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Q = Fn6750(m, l0, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch y - 79 {
	case 0, 2:
		goto d
	case 1:
		goto a
	default:
	}
	switch y - 202 {
	case 0, 2:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	ad = Fn7015(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	v = ad
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
h:
	P = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if P&131072 == 0 {
		goto a
	}
	goto i
d:
	p = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = g & 7
	if z == p {
		goto j
	}
	A = 1
	if g&A != 0 {
		f = base.I64_extend_i32_u(int32(uint32(g)>>(uint(A)%32))) | -541165879296
		goto c
	}
	if z != 4 {
		f = -523986010112
		goto c
	}
	f = base.I64_extend_i32_u(g&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if f&-4294967296 == -489626271744 {
		h = base.I32_wrap_i64(f)
		goto k
	}
	m.StepsLeft = b - 1
	U = Fn5996(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	h = U
k:
	q = 0
	if h == q {
		i = q
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&16 == 0 {
		goto l
	}
	e = h
	s = B
m:
	C = e + 8
	D = s & 64
	if s&1024 != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		goto o
	}
	u = Y
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u + Z<<1
	F = c + 28
	m.StepsLeft = b - 1
	Fn6418(m, F, l0, c+20)
	a = m.M
	b = m.StepsLeft
	G = F
q:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	i = aa
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	m.G0 = c + 32
	if i == 0 {
		v = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	m.StepsLeft = b - 1
	Fn11038(m, l0, 38, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	v = p
	goto e
j:
	f = base.I64_extend_i32_u(g) | -489626271744
	goto c
l:
	m.StepsLeft = b - 1
	r = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		i = q
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	e = r
	s = V
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		goto r
	}
	t = W
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t + X
	E = c + 28
	m.StepsLeft = b - 1
	Fn6424(m, E, l0, c+20)
	a = m.M
	b = m.StepsLeft
	G = E
	goto q
r:
	t = C
	goto s
o:
	u = C
	goto p
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, p, d, z, e, A, B, f, C, q, r, g, h, i, s int32
	var t, u, j, v, k, D, l, E, w, x, F, n, G int32
	var H, I, J, o int64
	y = m.G0
	c = y - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		goto e
	}
	d = 1
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(z != 1)|base.B2i32(e != 14) != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(d)))
	I = *(*int64)(unsafe.Add(a, uint32(d+6)))
	if base.B2i32(H^3275078153205408119|(I^7453010373645643123) == 0) == 0 {
		goto a
	}
	l = 2
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 0 {
		goto h
	}
	x = 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	n = 0
	m.StepsLeft = b - 1
	G = Fn7074(m, c, l, F, n, n)
	a = m.M
	b = m.StepsLeft
	if G == n {
		o = 0
		goto b
	}
	o = base.I64_extend_i32_u(l) | 4294967296
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	d = p
	goto f
a:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if f == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	q = f
	r = C
k:
	if r != e {
		goto c
	}
	g = 0
	if e == g {
		k = g
		goto d
	}
	h = d
	i = q
	s = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
d:
	if k == 0 {
		l = 3
		goto g
	}
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if D != 1 {
		o = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8585018
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = 1
	r = 0
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto d
h:
	x = w
	goto i
}
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, q, b, r, f, g, s, h, t, i, u, v, w, x, j, k int32
	var y, l, n, z, o, A, B, C, p, D, d, E, F int32
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s&1 == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h+t<<3)))
	u = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	m.StepsLeft = c - 1
	v = Fn6852(m, l0, b+28, l2, b+16)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if v == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		d = j
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	y = *(*int32)(unsafe.Add(a, uint32(k)+72))
	l = *(*int32)(unsafe.Add(a, uint32(y+56)))
	n = l2 << 3
	z = *(*int32)(unsafe.Add(a, uint32(l+n)))
	if z != 0 {
		goto d
	}
	o = k + 72
	m.StepsLeft = c - 1
	A = Fn6632(m, l0, o, l2, 1)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	p = C
f:
	D = *(*int32)(unsafe.Add(a, uint32(p+n)+4))
	d = D
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = b + 32
	m.StepsLeft = c
	return d
c:
	d = 0
	goto a
d:
	p = l
	goto f
e:
	d = 0
	goto a
}
func Fn7214(m *base.Module, l0 int32, l1 int32) int32 {
	var K uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, L, b, N, p, q, r, O, s, f, P, Q, i, R, S, g int32
	var j, t, T, d, U, u, V, W, v, X, Y, w, h, Z, aa, ab int32
	var ac, ad, x, ae, af, y, ag, ah, z, ai, k, aj, l, A, ak, B int32
	var C, D, E, F, al, am, an, G, H, ao, I, n, ap, aq, e, ar int32
	var as, at, au, av int32
	var aw, J int64
	o = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 8
	q = *(*int32)(unsafe.Add(a, uint32(N-p)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	f = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(base.B2i32(i == 25454080)|base.B2i32(i == 25454032) == o)&base.B2i32(i != 25454056) == o {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+16)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == 0 {
		goto d
	}
g:
	g = b + 28
	j = 16
	t = b + j
	T = m.G0
	d = T - j
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(v == 25489032)|base.B2i32(v == 25489056) == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u+16)))
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 25489056 {
		e = h
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if uint32(w) <= uint32(ac) {
		e = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	x = 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad+x)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+x)))
	m.StepsLeft = c - 1
	y = Fn5921(m, l0, af, w, 8637760)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	if y == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ah+z)))
	k = *(*int32)(unsafe.Add(a, uint32(ai+z)))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+4))))
	if aj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8617233
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if aw&7 == 4 {
		goto g
	}
	goto d
j:
	if e != 0 {
		goto k
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	m.G0 = b + 32
	m.StepsLeft = c
	return base.B2i32(e != 0)
a:
	m.G0 = d + 16
	goto j
h:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	e = X
	goto a
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	e = n
	goto a
i:
	n = 0
	goto b
m:
	I = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 480, I)
	a = m.M
	c = m.StepsLeft
	n = I
	goto b
e:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+4))))
	A = l + 1
	if A == 0 {
		goto m
	}
	ak = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k)+4)), base.Ui32(l), base.Ui32(A)))
	if ak != l {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = C + 16
	J = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(J) < 18446743571198377984 {
		goto c
	}
	E = base.I32_wrap_i64(J)
	F = E & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(F)+32))
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+8))))
	if an == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3551(m, E)
	a = m.M
	c = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_extend_i32_u(B) | -498216206336
	G = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if G != 0 {
		goto n
	}
o:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = ao
	goto b
n:
	H = 0
	m.StepsLeft = c - 1
	Fn1174(m, G, C, H, H, 1)
	a = m.M
	c = m.StepsLeft
	goto o
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ar-16))) = base.I64_extend_i32_u(e) | -498216206336
	goto l
}
func Fn7260(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, d, e, l, f, g, n, o, p, q, r, s, h, t int32
	var u, v, i, w, x, y, z int32
	var A int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(k-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = *(*int32)(unsafe.Add(a, uint32(d+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if g == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(n-16))) = -523986010112
		i = 1
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		r = *(*int32)(unsafe.Add(a, uint32(q)+296))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 24
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
		m.StepsLeft = c - 1
		h = Fn5629(m, l0, r, b+32, b+20)
		a = m.M
		c = m.StepsLeft
		if h != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(l1)))
			A = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
			*(*int64)(unsafe.Add(a, uint32(t-16))) = A | -489626271744
		} else {
		}
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		v = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(u))) = v
		i = h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 48
	m.StepsLeft = c
	return i
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, S, g, B, T, C, U, V, W, X, Y, Z, e, q, aa int32
	var D, ab, E, F, ac, ad, G, H, ae, af, i, h, ag, I, J, ah int32
	var r, ai, aj, c, n, ak, al, f, am, j, an, s, K, ao, t, l int32
	var u, p, L, v, o, w, N, x, O, ap, y, aq, ar, as, at, au int32
	var P int32
	var z, Q, R, A int64
	_ = as
	k = m.G0
	d = k + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = S
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if T&48 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if U != 25437567 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+672))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if W == Y {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if Z != 0 {
		i = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if e == 0 {
		i = e
		goto a
	}
	q = e & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa != 0 {
		i = e
		goto a
	}
	D = q - -64
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(e)>>6)&16380-256)))))
	E = int32(uint32(e) >> 3)
	if int32(uint32(ab)>>(uint(E)%32))&1 != 0 {
		i = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if ac != 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ad == 1 {
		i = e
		goto a
	}
	G = 1
	H = E&131071 + G
	ae = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(H)>>3)&32764-256)))))
	if int32(uint32(af)>>(uint(H)%32))&G == ae {
		i = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	i = e
a:
	h = i
b:
	if h != 0 {
		goto j
	}
k:
	if h != 0 {
		goto l
	}
m:
	I = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, l2, I, 3)
	a = m.M
	b = m.StepsLeft
	P = I
n:
	m.G0 = d - -64
	m.StepsLeft = b
	return P
f:
	h = g
	goto b
g:
	h = g
	goto b
h:
	h = g
	goto b
i:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto b
j:
	if h != g {
		g = h
		goto e
	}
	goto k
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -28
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah
	r = 1
	m.StepsLeft = b - 1
	ai = Fn5321(m, J, r)
	a = m.M
	b = m.StepsLeft
	aj = ai ^ r
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aj)
	c = *(*int32)(unsafe.Add(a, uint32(d)+56))
	n = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if ak == r {
		goto p
	}
	f = k + -52
	am = m.G0
	j = am - 16
	m.G0 = j
	z = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	an = Fn7411(m, n, n+c, j+8)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = base.B2i32(uint32(s) <= uint32(c))
	if K == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ao) <= uint32(c) {
		goto s
	}
	if K == 0 {
		goto t
	}
	R = base.I64_extend_i32_u(s) | base.I64_extend_i32_u(c)<<32
	t = c
u:
	if uint32(c) < uint32(t) {
		goto v
	}
	l = t
	u = s
	A = R
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if n != 0 {
		goto x
	}
	p = 1
y:
	if u != 0 {
		goto z
	}
	L = 1
A:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	v = base.I32_wrap_i64(int64(uint64(A) >> 32))
	if uint32(c) < uint32(v) {
		goto B
	}
	o = base.I32_wrap_i64(A)
	if uint32(c) < uint32(o) {
		goto C
	}
	if o != v {
		goto D
	}
	w = 0
E:
	if w != 0 {
		goto F
	}
	N = 1
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v - o
	if uint32(c) < uint32(l) {
		goto H
	}
	if c != l {
		goto I
	}
	x = 0
J:
	if x != 0 {
		goto K
	}
	O = 1
L:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c - l
	m.G0 = j + 16
	m.StepsLeft = b - 1
	ap = Fn7101(m, f, l3)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto c
	}
	y = 1
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if aq == 0 {
		goto M
	}
N:
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	au = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	P = y
	goto n
l:
	m.StepsLeft = b - 1
	ag = Fn6192(m, l0, h, k+-4, k+-8, k+-9)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto o
	}
	goto m
c:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto d
p:
	m.StepsLeft = b - 1
	al = Fn7103(m, n, c, l3)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto c
	}
	y = 1
	goto d
O:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8618923
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8595337
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l = c
	u = c
	A = base.I64_extend_i32_u(c) * 4294967297
	goto w
s:
	Q = *(*int64)(unsafe.Add(a, uint32(j)+8))
	R = Q
	t = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	goto u
x:
	p = n
	goto y
z:
	L = p
	goto A
D:
	if uint32(c) <= uint32(o) {
		goto P
	}
	w = o + p
	goto E
F:
	N = w
	goto G
I:
	if uint32(c) <= uint32(l) {
		goto O
	}
	x = l + p
	goto J
K:
	O = x
	goto L
M:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	as = Fn5321(m, ar, 0)
	a = m.M
	b = m.StepsLeft
	goto N
}
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, p, h, S, T, U, j, aP, aQ, e, aR, k, V, w, W, q int32
	var X, Y, Z, aa, x, ab, ac, ad, aS, ae, af, ag, ah, ai, y, z int32
	var A, aj, aT, ak, al, am, B, C, an, aU, aV, ao, ap, aW, aX, r int32
	var aY, d, aZ, a0, l, D, a1, c, aq, ar, as, i, E, at, au, av int32
	var s, aw, ax, F, a2, ay, az, aA, G, H, I, aB, aC, aD, a3, J int32
	var n, K, aE, t, aF, aG, L, a4, a5, aH, aI, a6, a7, aJ, a8, a9 int32
	var ba, aK, bb, bc, f, aL, bd, be, bf, bg, bh, N, aM, bi, bj, bk int32
	var O, bl, bm, bn, g, P, bo int32
	var aN, bp, bq, br, Q, R, bs, bt, u, v, bu, o int64
	_, _, _ = aY, bc, bl
	aO = m.G0
	p = aO - 16
	m.G0 = p
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = p + 16
	m.StepsLeft = b
	return l0
k:
	bn = m.G0
	g = bn - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8579281
	P = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, P, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	bo = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Fn973(m, bo, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = P
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = 1
	T = h & (h<<(uint(S)%32) ^ -1) & 3
	switch T - S {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	U = h & -1048576
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if aP != 1 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+228))
	if l1 == aQ {
		goto n
	}
	e = j + 200
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = -2
	w = *(*int32)(unsafe.Add(a, uint32(p+12)))
	W = w * -480352335
	if uint32(W) <= 1 {
		goto o
	}
	q = W & V
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Y = int32(uint32(q) >> (uint(X) % 32))
	Z = Y << 2
	aa = k + Z
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	if x == 0 {
		goto a
	}
	ab = 32 - X
	if k != 0 {
		goto q
	}
	ac = 0
r:
	ad = k + ac<<2
	if q == x&-2 {
		goto s
	}
t:
	ae = -1
	af = int32(int64(ae<<(uint(ab)%32)) ^ int64(ae))
	ag = af & (Y + 1)
	ah = k + ag<<2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 0 {
		goto a
	}
	y = 2
	z = ai
	A = ag
	aj = ah
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == z&-2 {
		goto v
	}
w:
	ak = (y + A) & af
	al = k + ak<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		y = y + 1
		z = am
		A = ak
		aj = al
		goto u
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if T == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	if d == 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aZ != 1 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if a0 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = l0
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(a8) < uint32(a9) {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if ba == 0 {
		goto z
	}
A:
	f = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+144))
	bd = *(*int32)(unsafe.Add(a, uint32(aL)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+968))
	if be == 3 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if bf != 99 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = bh - 1
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aM) <= uint32(N) {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+N<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 27
	*(*int32)(unsafe.Add(a, uint32(f))) = bj - -1048576
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	O = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O)+1260)), base.Ui32(int32(1))))
	bm = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+1276)), uint32(bm))
	m.StepsLeft = b - 1
	Fn7353(m, O)
	a = m.M
	b = m.StepsLeft
c:
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(j)+228)) = 0
	goto a
o:
	q = V
	goto p
q:
	ac = int32(1) << (uint(ab) % 32)
	goto r
d:
	if uint32(B) < 2 {
		goto a
	}
	if B&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
D:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = 1
	ap = aV - ao
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aX != 0 {
		goto E
	}
	r = 0
F:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(ap)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn1135(m, e, int32(uint32(r)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
s:
	aS = *(*int32)(unsafe.Add(a, uint32(Z+ad)))
	if aS == w {
		B = x
		C = aa
		goto d
	}
	goto t
v:
	aT = *(*int32)(unsafe.Add(a, uint32(ad+A<<2)))
	if aT == w {
		B = z
		C = aj
		goto d
	}
	goto w
C:
	an = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU + an
	goto D
E:
	r = ao << (uint(32-aW) % 32)
	goto F
x:
	l = d + 200
	D = d + 228
	a1 = m.G0
	c = a1 - 32
	m.G0 = c
	aq = -2
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	as = ar * -480352335
	if uint32(as) <= 1 {
		goto G
	}
	i = as & aq
H:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if E == 0 {
		goto I
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l)))
	at = base.I32_wrap_i64(aN) & 255
	au = int32(uint32(i) >> (uint(at) % 32))
	av = 2
	s = E + au<<(uint(av)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	aw = 32 - at
	ax = s + int32(1)<<(uint(aw)%32)<<(uint(av)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F == 0 {
		goto J
	}
	if F&-2 != i {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a2 != ar {
		goto e
	}
	bq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = bq
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	if base.I32_wrap_i64(o) == 0 {
		goto g
	}
	aI = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>32)))))
	if uint32(aI) < uint32(a6) {
		aJ = aI
		goto K
	}
g:
	m.StepsLeft = b - 1
	a7 = Fn1536(m, l, c+8, D)
	a = m.M
	b = m.StepsLeft
	aJ = a7
K:
	m.G0 = c + 32
	if aJ == 0 {
		goto k
	}
	goto y
G:
	i = aq
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
J:
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = bp
	goto f
e:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ay)
	az = -1
	br = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aA = s
	G = F
	H = 1
	I = E
	aB = ay
	aC = au
	Q = aN
	R = br
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = c + 8
	if aB != 0 {
		J = aD
		n = I
		u = Q
		v = R
		K = 1
		goto h
	}
	if G == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = G | 1
	bt = *(*int64)(unsafe.Add(a, uint32(l)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	J = c + 24
	n = a3
	u = bt
	v = R
	K = 0
h:
	aE = (H + aC) & int32(int64(az<<(uint(aw)%32))^int64(az))
	t = n + aE<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if n != 0 {
		goto N
	}
	aF = 0
O:
	aG = t + aF<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L != 0 {
		goto P
	}
	aH = J
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	bu = *(*int64)(unsafe.Add(a, uint32(aH)))
	o = bu
	goto f
M:
	bs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	J = aD
	n = I
	u = Q
	v = bs
	K = 1
	goto h
N:
	aF = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto O
i:
	aA = t
	G = L
	H = H + 1
	I = n
	aB = K
	aC = aE
	Q = u
	R = v
	goto L
P:
	if L&-2 != i {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a4 != a5 {
		goto i
	}
	aH = c + 24
	goto Q
z:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(aK)
	bb = *(*int32)(unsafe.Add(a, uint32(d)+252))
	bc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bb)+2284)), base.Ui32(aK)))
	goto A
B:
	m.StepsLeft = b - 1
	Fn10874(m, N, aM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7333(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, f, k, Z, v, w, g, x, aa, l, y, d, ab, ac, c, ad int32
	var e, z, n, A, h, B, C, D, E, o, F, G, H, ae, I, J int32
	var K, L, N, p, q, r, O, af, P, Q, R, s, t, S, ag, ah int32
	var T, U, ai, aj, i, ak, V, W, X, al, am, an, ao, ap, aq, j int32
	var u, ar, as int32
	_, _, _ = ak, ao, ap
	Y = m.G0
	f = Y - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k != 0 {
		goto d
	}
e:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aq != 0 {
		goto b
	}
	j = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == j {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return l0
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = 32 - Z
	w = int32(1) << (uint(v) % 32)
	g = k
	x = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aa) < 2 {
		goto a
	}
	l = g + w<<2
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ab != 1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if ac == l {
		goto g
	}
	c = d + 128
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = -2
	n = *(*int32)(unsafe.Add(a, uint32(f+12)))
	A = n * -480352335
	if uint32(A) <= 1 {
		goto h
	}
	h = A & z
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = int32(uint32(h) >> (uint(B) % 32))
	D = C << 2
	E = e + D
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	if o == 0 {
		goto a
	}
	F = 32 - B
	if e != 0 {
		goto j
	}
	G = 0
k:
	H = e + G<<2
	if h == o&-2 {
		goto l
	}
m:
	I = -1
	J = int32(int64(I<<(uint(F)%32)) ^ int64(I))
	K = J & (C + 1)
	L = e + K<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto a
	}
	p = 2
	q = N
	r = K
	O = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == q&-2 {
		goto o
	}
p:
	P = (p + r) & J
	Q = e + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		p = p + 1
		q = R
		r = P
		O = Q
		goto n
	}
a:
	V = x - 1
	if V != 0 {
		g = g + 4
		x = V
		goto f
	}
	W = int32(8) << (uint(v) % 32)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+160)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if an == 5 {
		goto q
	}
r:
	ap = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(X)+48)), base.Ui32(W)))
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto a
h:
	h = z
	goto i
j:
	G = int32(1) << (uint(F) % 32)
	goto k
c:
	if uint32(s) < 2 {
		goto a
	}
	if s&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
t:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = 1
	U = ah - T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj != 0 {
		goto u
	}
	i = 0
v:
	if base.B2i32(uint32(i) < 5)|base.B2i32(uint32(int32(uint32(i)>>2)) < uint32(U)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn1135(m, c, int32(uint32(i)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ae = *(*int32)(unsafe.Add(a, uint32(D+H)))
	if ae == n {
		s = o
		t = E
		goto c
	}
	goto m
o:
	af = *(*int32)(unsafe.Add(a, uint32(H+r<<2)))
	if af == n {
		s = q
		t = O
		goto c
	}
	goto p
s:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag + S
	goto t
u:
	i = T << (uint(32-ai) % 32)
	goto v
q:
	ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(X)+56)), base.Ui32(W)))
	goto r
}
func Fn7348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, c, e, x, d, f, y, k, l, h, z, n, o, A, p int32
	var q, i, B, r, s, j, g, t, u int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn6724(m, l1, v, w)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return base.B2i32(c != 0)
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e&512 == 0 {
		goto b
	}
	if e&2048 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e&64 != 0 {
		goto f
	}
	d = x
g:
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&1024 != 0 {
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	p = (A + 208) & 255
	if uint32(f) < 2 {
		g = p
		goto a
	}
	q = p
	i = d + 2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	r = q*10 + (B+208)&255
	s = i + 2
	if uint32(s) < uint32(d+f<<1) {
		q = r
		i = s
		goto i
	}
	j = r
j:
	if j < 0 {
		goto b
	}
	g = j
a:
	t = 1
	u = g<<(uint(t)%32) | t
k:
	*(*int32)(unsafe.Add(b, uint32(l2))) = u
	goto d
b:
	u = c
	goto k
e:
	g = int32(uint32(e) >> 16)
	goto a
f:
	d = c + 8
	goto g
h:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = (y - 48) & 255
	if uint32(f) < 2 {
		g = k
		goto a
	}
	l = k
	h = d + 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	n = l*10 + (z-48)&255
	o = h + 1
	if uint32(o) < uint32(d+f) {
		l = n
		h = o
		goto l
	}
	j = n
	goto j
}
func Fn7353(m *base.Module, l0 int32) {
	var aa uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, C, d, ab, D, o, p, h, ac, e, q, ad, i, f, E, r int32
	var ae, af, F, g, j, G, ag, s, k, H, ah, I, J, l, ai, K int32
	var L, N, O, t, u, v, P, w, aj, x, n, ak, y, z, al, Q int32
	var R, am, an, S, ao, ap, T, aq, ar, as, at, A, au, av, U, aw int32
	var ax, V, W, ay, az, X, aA, aB, Y, aC, aD, aE, aF, B, aG, aH int32
	var Z, aI int32
	_, _, _, _, _ = ak, au, aw, aG, aI
	c = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	C = Fn1044(m, c+24168)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto e
	}
	al = m.G1
	Q = 40
	*(*int32)(unsafe.Add(b, uint32(al+Q))) = C
	R = 8530256
	am = m.G1
	an = *(*int32)(unsafe.Add(b, uint32(am+Q)))
	m.StepsLeft = a - 1
	S = Fn927(m, an)
	b = m.M
	a = m.StepsLeft
	ao = *(*int32)(unsafe.Add(b, _consts[84]))
	if ao < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ap = Fn1027(m, 25925896)
	b = m.M
	a = m.StepsLeft
	T = ap
g:
	aq = *(*int32)(unsafe.Add(b, _consts[85]))
	ar = *(*int32)(unsafe.Add(b, _consts[86]))
	as = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	if as == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	at = Fn1018(m, R)
	b = m.M
	a = m.StepsLeft
	A = 25925896
	m.StepsLeft = a - 1
	au = Fn985(m, R, at, 1, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 58, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 32, A)
	b = m.M
	a = m.StepsLeft
h:
	m.StepsLeft = a - 1
	av = Fn1018(m, S)
	b = m.M
	a = m.StepsLeft
	U = 25925896
	m.StepsLeft = a - 1
	aw = Fn985(m, S, av, 1, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 10, U)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[86])) = ar
	*(*int32)(unsafe.Add(b, _consts[85])) = aq
	if base.B2i32(T == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, _consts[72])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = m.G1
	V = 40
	*(*int32)(unsafe.Add(b, uint32(ax+V))) = z
	W = 8530192
	ay = m.G1
	az = *(*int32)(unsafe.Add(b, uint32(ay+V)))
	m.StepsLeft = a - 1
	X = Fn927(m, az)
	b = m.M
	a = m.StepsLeft
	aA = *(*int32)(unsafe.Add(b, _consts[84]))
	if aA < 0 {
		goto l
	}
	m.StepsLeft = a - 1
	aB = Fn1027(m, 25925896)
	b = m.M
	a = m.StepsLeft
	Y = aB
m:
	aC = *(*int32)(unsafe.Add(b, _consts[85]))
	aD = *(*int32)(unsafe.Add(b, _consts[86]))
	aE = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	if aE == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	aF = Fn1018(m, W)
	b = m.M
	a = m.StepsLeft
	B = 25925896
	m.StepsLeft = a - 1
	aG = Fn985(m, W, aF, 1, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 58, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 32, B)
	b = m.M
	a = m.StepsLeft
n:
	m.StepsLeft = a - 1
	aH = Fn1018(m, X)
	b = m.M
	a = m.StepsLeft
	Z = 25925896
	m.StepsLeft = a - 1
	aI = Fn985(m, X, aH, 1, Z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 10, Z)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[86])) = aD
	*(*int32)(unsafe.Add(b, _consts[85])) = aC
	if base.B2i32(Y == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, _consts[72])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[113])))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[114]))))
	if d != 0 {
		goto q
	}
	D = 0
r:
	o = D << 2
	p = d + o
	h = p + o
	if d == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(ac) {
		i = d
		f = p
		goto a
	}
	e = d + 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = e + o
	if uint32(h) <= uint32(q) {
		i = e
		f = q
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(ad) < 2 {
		e = e + 4
		goto t
	}
	i = e
	f = q
a:
	if f != h {
		goto u
	}
v:
	s = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[115])))
	H = k & 128
	ah = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[116])))
	I = k & 15
	if I == s {
		u = s
		v = s
		goto b
	}
	J = m.G1
	l = J + 52
	ai = *(*int32)(unsafe.Add(b, uint32(l)+20))
	K = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[117])))
	if ai != K&1073741823 {
		y = 63
		goto c
	}
	if k&3 != 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[118])))
	if L == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[118]))) = L - 1
	z = 0
w:
	if z != 0 {
		goto k
	}
	m.StepsLeft = a
	return
q:
	D = int32(1) << (uint(32-ab) % 32)
	goto r
s:
	i = 0
	f = p
	goto a
u:
	E = i
	r = f
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(r)))
	af = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(b, uint32(ae)+28)), uint32(af))
	F = 4
	g = r + F
	j = E + F
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(g) {
		goto z
	}
	G = 4
	ag = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(ag) < 2 {
		g = g + G
		j = j + G
		goto y
	}
z:
	if g != h {
		E = j
		r = g
		goto x
	}
	goto v
c:
	z = y
	goto w
b:
	P = c + 24172
A:
	aa++
	if aa&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[117])))
	aj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(P))), base.Ui32(w), base.Ui32(u)))
	if w != aj {
		goto A
	}
	x = 0
	if base.B2i32(I == x)|base.B2i32(H == x) == x {
		goto B
	}
C:
	n = 0
	if base.B2i32(ah == n)&base.B2i32(n <= w) != 0 {
		y = n
		goto c
	}
	ak = base.AtomicNotify(m, P, int32(0), int32(1))
	y = n
	goto c
d:
	if H != 0 {
		goto D
	}
E:
	N = K << 1 & (k << 29) >> 31 & 2147483647
	O = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[119])))
	t = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(b, uint32(O))) = t
	if t == J+124 {
		u = N
		v = l
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(t-4))) = O
	u = N
	v = l
	goto b
D:
	*(*int32)(unsafe.Add(b, uint32(l)+80)) = c + 24184
	goto E
B:
	*(*int32)(unsafe.Add(b, uint32(v)+80)) = 0
	goto C
f:
	T = 0
	goto g
i:
	m.StepsLeft = a - 1
	Fn1028(m, 25925896)
	b = m.M
	a = m.StepsLeft
	goto j
l:
	Y = 0
	goto m
o:
	m.StepsLeft = a - 1
	Fn1028(m, 25925896)
	b = m.M
	a = m.StepsLeft
	goto p
}
func Fn7371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, r, i, o, s, t, u, v, H, w, x, e, y, I, J, K int32
	var p, L, z, N, O, P, Q, R, S, T, U, A, V, f, W, j int32
	var c, B, k, X, q, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, g int32
	var C, d, D, ai, aj, ak, al, am, an, E, h, ao, ap, aq, l, ar int32
	var as, n, at int32
	var F int64
	G = m.G0
	r = 16
	i = G - r
	m.G0 = i
	F = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	o = int32(uint32(base.I32_wrap_i64(F))>>1)&255 - 100
	if uint32(r) < uint32(o) {
		goto f
	}
	s = int32(1) << (uint(o) % 32)
	if s&94176 != 0 {
		goto g
	}
	if s&36864 != 0 {
		goto h
	}
	if o != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(F)>>9)))+15)))
	u = 2
	if uint32(t-u) < uint32(u) {
		goto g
	}
	switch t {
	case 0:
		goto k
	case 1:
		goto h
	default:
	}
f:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
l:
	as = m.G0
	n = as - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	m.StepsLeft = b - 1
	at = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = at
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = m.G0
	l = aq - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	m.StepsLeft = b - 1
	ar = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = ar
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(A) <= uint32(l1) {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = V + l1<<2
	W = m.G0
	j = W - 16
	m.G0 = j
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto b
	}
	B = 1
	switch c&(c<<(uint(B)%32)^-1)&3 - B {
	case 0:
		goto b
	default:
	case 2:
		goto d
	}
	k = c & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if Y == 0 {
		goto b
	}
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(Z)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if aa == 1 {
		goto n
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, af, c&-4, ah)
	a = m.M
	b = m.StepsLeft
b:
	g = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto e
	}
	C = 1
	switch g&(g<<(uint(C)%32)^-1)&3 - C {
	case 0:
		goto e
	default:
	case 2:
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if d == 0 {
		goto e
	}
	if c == 0 {
		goto j
	}
	D = 1
	switch c&(c<<(uint(D)%32)^-1)&3 - D {
	case 0:
		goto j
	default:
	case 2:
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ai != 0 {
		goto a
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if ak != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = f
	am = *(*int32)(unsafe.Add(a, uint32(d)+212))
	an = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(am) < uint32(an) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 27)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	goto i
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(v) <= uint32(l1) {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = H + l1<<3
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if e == 0 {
		goto c
	}
	y = e & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if K == 0 {
		goto c
	}
	p = e & -1048576
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p|int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+32))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if N == 1 {
		goto r
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(z)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, S, e, U)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
r:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if P != R {
		goto c
	}
	goto s
d:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ac != ae {
		goto b
	}
	goto o
t:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if c == 0 {
		goto a
	}
	E = 1
	switch c&(c<<(uint(E)%32)^-1)&3 - E {
	case 0:
		goto a
	default:
	case 2:
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ao != 1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+228))
	if f == ap {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, h+200, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	m.StepsLeft = b - 1
	al = Fn1535(m, d+200, d+228)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto t
	}
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = 0
	goto a
}
func Fn7379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, f, b, u, g, h, v, i, d, c, w, j, k, x, l int32
	var e, n int32
	var o, p, q, r int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if s == t {
		goto c
	}
	n = 0
d:
	return n
e:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_wrap_i64(int64(uint64(o) >> 9))
	if b == f {
		d = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if b-u != l0 {
		d = b
		goto a
	}
	g = l0 + 16
	if uint32(b) < uint32(g) {
		goto h
	}
	h = base.I32_div_s(b-g, int32(312))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) <= uint32(h) {
		goto g
	}
	i = 1
	d = h<<(uint(i)%32) | i
a:
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	c = base.I32_wrap_i64(int64(uint64(p) >> 9))
	if c == 0 {
		e = 0
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if c-w != l2 {
		goto i
	}
	j = l2 + 16
	if uint32(c) < uint32(j) {
		goto f
	}
	k = base.I32_div_s(c-j, int32(312))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(x) <= uint32(k) {
		goto e
	}
	l = 1
	e = k<<(uint(l)%32) | l
b:
	q = 511
	r = 9
	n = base.B2i32(o&q|base.I64_extend_i32_u(d)<<(uint(r)%64) == p&q|base.I64_extend_i32_u(e)<<(uint(r)%64))
	goto d
i:
	e = c
	goto b
}
func Fn7746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, f, ad, B, ae, C, q, af, ag, ah, ai, c, aj, D, ak, al int32
	var am, E, an, ao, ap, aq, r, F, g, G, h, ar, as, k, H, d int32
	var I, i, J, at, au, K, s, t, u, L, av, aw, ax, ay, az, o int32
	var l, N, n, p, aA, v, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var e, O, j, P, aL, aM, Q, w, x, y, R, aN, aO, aP, aQ, aR int32
	var aS, S, aT, aU int32
	var T, U, V, W, X, Y, aV, z, Z, aa, A, ab int64
	_ = af
	ac = m.G0
	f = ac - 32
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	T = *(*int64)(unsafe.Add(a, uint32(B - -64)))
	if T&-4294967296 == -523986010112 {
		goto f
	}
	U = T & 4294967295
	if U == 0 {
		goto f
	}
	ab = U | -498216206336
j:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aS-16))) = ab
	S = 1
k:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	m.G0 = f + 32
	m.StepsLeft = b
	return S
f:
	q = 0
	af = 8637760
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[74])))
	ai = m.G0
	c = ai - 32
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	if D == q {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ap = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aq = Fn5881(m, l0, 25515592, ao, D, ap, 0)
	a = m.M
	b = m.StepsLeft
	r = aq
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r != 0 {
		goto g
	}
	h = 0
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	m.G0 = c + 32
	if h == 0 {
		S = q
		goto k
	}
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(f)+20)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aV | -498216206336
	k = 4
	H = f + 24
	z = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(h+48))) = z
	if uint64(z) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if I != h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(k) < uint32(i) {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+196))
	K = au + i
	if uint32(K) < uint32(k) {
		goto d
	}
	s = 5
	t = K
o:
	if uint32(k) < uint32(i) {
		goto p
	}
	u = i
q:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = u
	if uint32(s) < uint32(t) {
		goto r
	}
	L = s
s:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = L - u
t:
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = base.I64_extend_i32_u(h) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Z
	l = 6
	N = o + 64
	aa = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint64(aa) < 18446743571198377984 {
		goto c
	}
	n = base.I32_wrap_i64(aa)
	p = n & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if aA != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aB == 0 {
		goto c
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aD == 1 {
		goto u
	}
v:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, n, aK)
	a = m.M
	b = m.StepsLeft
c:
	A = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(N))) = A
	if uint64(A) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if O != o {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(l) < uint32(j) {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = aM + j
	if uint32(Q) < uint32(l) {
		goto e
	}
	w = 7
	x = Q
x:
	if uint32(l) < uint32(j) {
		goto y
	}
	y = j
z:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = y
	if uint32(w) < uint32(x) {
		goto A
	}
	R = w
B:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = R - y
C:
	ab = Z
	goto j
g:
	F = 0
	m.StepsLeft = b - 1
	g = Fn3237(m, l0, 1, 0, c+20)
	a = m.M
	b = m.StepsLeft
	if g == F {
		h = F
		goto h
	}
	V = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = V | -541165879296
	if base.B2i32(V&96 == 0) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4169))
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, c+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 0
E:
	G = *(*int32)(unsafe.Add(a, uint32(ah+448)))
	if G != 0 {
		goto F
	}
G:
	h = g
	goto h
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	am = *(*int32)(unsafe.Add(a, uint32(al+56)))
	E = *(*int32)(unsafe.Add(a, uint32(am+908)))
	if E == 0 {
		m.StepsLeft = b - 1
		an = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		r = an
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	goto g
D:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(g+32))) = W
	X = int64(*(*uint32)(unsafe.Add(a, _consts[121])))
	if X == W {
		goto H
	}
	Y = X | -498216206336
I:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, c+24)
	a = m.M
	b = m.StepsLeft
	goto E
H:
	Y = -532575944704
	goto I
F:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(G) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, g, 3, c+24)
	a = m.M
	b = m.StepsLeft
	goto G
J:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto t
d:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if av != 1 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if aw != 0 {
		goto a
	}
	if I != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = h
	ay = *(*int32)(unsafe.Add(a, uint32(d)+172))
	az = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ay) < uint32(az) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	J = 5
	if uint32(J) < uint32(i) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+196))
	s = J
	t = at + i
	goto o
p:
	u = k
	goto q
r:
	L = t
	goto s
K:
	m.StepsLeft = b - 1
	ax = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto J
	}
	goto L
u:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aF != aH {
		goto c
	}
	goto v
M:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto C
e:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aN != 1 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if aO != 0 {
		goto b
	}
	if O != 0 {
		goto N
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = o
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aQ) < uint32(aR) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	P = 7
	if uint32(P) < uint32(j) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+196))
	w = P
	x = aL + j
	goto x
y:
	y = l
	goto z
A:
	R = x
	goto B
N:
	m.StepsLeft = b - 1
	aP = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto M
	}
	goto i
	goto i
}
func Fn7943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, f, w, x, y, z, g, A, B, C, D, E, l, F, d int32
	var G, n, o, H, I, p, h, q, J, r, K, L, N, O, e, s int32
	var t, i int32
	var j, P, u, k int64
	var Q float64
	v = m.G0
	c = v - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 25536296 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if D&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	E = Fn5044(m, l0, 4250, 4259, c+4)
	a = m.M
	b = m.StepsLeft
	i = E
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
c:
	l = c + 4
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	n = G - 16
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	if u&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(P)
	Q = *(*float64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_trunc_sat_f64_s(Q)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	g = Fn8294(m, l0, c+32, c+28, 255)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	i = base.B2i32(g != 0)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -489626271744
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	q = Fn5683(m, l0, o, d+28)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	o = base.I32_wrap_i64(u)
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto j
	}
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	k = *(*int64)(unsafe.Add(a, uint32(J-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	r = 0
n:
	switch r {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	r = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn7961(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, A, B, C, D, E, F, G, H, p, q, I int64
	var f, c, J, r, s, K, k, L, t, N, b, O, e, h, l, u int32
	var v, w, P, Q, R, S, T, U, x, V, y, n, W, g, X, Y int32
	var Z, i, aa, o, ab, ac int32
	var z float64
	j = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(J-r)))
	A = *(*int64)(unsafe.Add(a, uint32(s+24)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + -24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	k = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k & 255
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k >> 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32(k)>>(uint(r)%32)) & 15
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(t)+4)))
	if B<<32 == -523986010112 {
		goto c
	}
	m.StepsLeft = d - 1
	N = Fn8035(m, l0, t, 8637704, f+-48)
	a = m.M
	d = m.StepsLeft
	if N != 0 {
		goto c
	}
	o = 0
d:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	m.G0 = c - -64
	m.StepsLeft = d
	return o
c:
	b = f + -60
	O = m.G0
	e = O - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h+271820) < 547580 {
		goto a
	}
	if h < 0 {
		goto f
	}
	if h != 275760 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 9 {
		goto g
	}
	if x < 10 {
		goto a
	}
b:
	y = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 755, y)
	a = m.M
	d = m.StepsLeft
	i = y
e:
	m.G0 = e + 16
	if i == 0 {
		o = 0
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aa-16))) = base.I64_extend_i32_u(i) | -498216206336
	o = 1
	goto d
a:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	W = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	g = Fn6851(m, l0, 25540488, 8637760, e)
	a = m.M
	d = m.StepsLeft
	if g == n {
		i = n
		goto e
	}
	C = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	D = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	E = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	F = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	G = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = base.I64_extend_i32_u(X|(Y<<8|Z<<12)) | -541165879296
	p = C | (G<<36 | H<<42 | F<<30 | E<<20 | D<<10)
	z = base.F64_reinterpret_i64(p)
	if base.F64_ne(z, z) != 0 {
		goto h
	}
	q = p
i:
	*(*int64)(unsafe.Add(a, uint32(g+24))) = q
	I = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	*(*int64)(unsafe.Add(a, uint32(g+32))) = I
	i = g
	goto e
f:
	if h != -271821 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(l == 4)&base.B2i32(u == 19) == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		goto a
	}
	goto b
j:
	v = 4
	if l == v {
		goto k
	}
	w = base.B2i32(v < l)
l:
	if w != 0 {
		goto a
	}
	goto b
k:
	w = base.B2i32(19 < u)
	goto l
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 14 <= V {
		goto b
	}
	goto a
h:
	q = 9221120237041090560
	goto i
}
func Fn8005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, f, x, y, z, l, A, g, n, B, C, D, E, F, G int32
	var H, d, I, o, p, J, K, q, h, r, L, s, N, O, P, Q int32
	var e, t, u, i int32
	var j, R, v, k int64
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 25536320 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	G = Fn5044(m, l0, 4263, 4285, b)
	a = m.M
	c = m.StepsLeft
	i = G
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	H = m.G0
	d = H - 32
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	o = I - 16
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if v&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	l = 24
	R = *(*int64)(unsafe.Add(a, uint32(f+l)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + l | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g & 255
	n = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g >> (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(g)>>8) & 15
	m.StepsLeft = c - 1
	B = Fn7787(m, l0, b+40, b+n, l2)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	i = B
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	r = Fn5683(m, l0, p, d+28)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(v)
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto h
	}
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	s = 0
l:
	switch s {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = Q
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	s = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, j, N, O, P, v, Q, n, w, h, R, e, S, T, U int32
	var x, V, y, z, W, d, o, k, A, B, X, Y, Z, aa, C, p int32
	var ab, i, q, ac, ad, ae, af, ag, ah, f, ai, D, E, aj, ak, F int32
	var r, G, al, H, am, an, ao, ap, g, I, J, s int32
	var t, aq, l, K, u int64
	L = m.G0
	c = L - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	j = base.I32_wrap_i64(t)
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25536320 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if af&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ag = Fn5044(m, l0, 4263, 4286, c)
	a = m.M
	b = m.StepsLeft
	s = ag
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	ah = m.G0
	f = ah - 32
	m.G0 = f
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai - 16
	K = *(*int64)(unsafe.Add(a, uint32(D)))
	if K&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, D, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	v = 24
	aq = *(*int64)(unsafe.Add(a, uint32(j+v)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	n = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	h = c + w
	R = m.G0
	e = R - 48
	m.G0 = e
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch S {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	A = k >> 31
	if 300001 <= uint32(k^A-A) {
		goto A
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, Y, Z, o)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if aa == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	ab = Fn355(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ab) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	i = 1
e:
	if o == 0 {
		q = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = i
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	V = base.I32_rem_s(x, int32(100))
	if V != 0 {
		goto D
	}
	y = 15
E:
	if y&x != 0 {
		goto F
	}
	z = 25534708
G:
	W = *(*int32)(unsafe.Add(a, uint32(U<<2+z-4)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(T+W) | -541165879296
	q = 1
	goto d
D:
	y = 3
	goto E
F:
	z = 25534656
	goto G
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	B = 0
	m.StepsLeft = b - 1
	X = Fn1788(m, e+16, base.F64_convert_i32_s(k), B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	i = B
	goto e
B:
	C = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, C)
	a = m.M
	b = m.StepsLeft
	i = C
	goto e
C:
	i = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	G = Fn5683(m, l0, E, f+28)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto I
	}
J:
	I = *(*int32)(unsafe.Add(a, uint32(f)+28))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	if I == J {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	E = base.I32_wrap_i64(K)
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto H
	}
	goto j
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(al-8)))
	if 18446743528248705024 <= uint64(u) {
		goto K
	}
	H = 0
L:
	switch H {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = ap
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	H = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto L
}
func Fn8095(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, c, F, h, j, k, p, l, n, q, r, G, H, b, o, s int32
	var t, u, I, J, K, L, v, w, N, x, y, O, P, Q, R, f int32
	var S, z, A, T, B, U, V, W, e, X, C, D, E, Y, Z, aa int32
	var i, ab, ac int64
	g = m.G0
	c = g + -64
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 8
	j = *(*int32)(unsafe.Add(a, uint32(F-h)))
	k = *(*int32)(unsafe.Add(a, uint32(j+16)))
	p = 255
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k & p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k >> 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32(k)>>(uint(h)%32)) & 15
	i = *(*int64)(unsafe.Add(a, uint32(j+24)))
	l = base.I32_wrap_i64(i)
	n = 1023
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l & n
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = int32(uint32(l)>>10) & n
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = int32(uint32(l)>>20) & n
	q = 63
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = base.I32_wrap_i64(int64(uint64(i)>>30)) & q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = base.I32_wrap_i64(int64(uint64(i)>>36)) & q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = base.I32_wrap_i64(int64(uint64(i)>>42)) & 31
	r = 32
	ab = *(*int64)(unsafe.Add(a, uint32(j+r)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	H = m.G0
	b = H - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25954168
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 137438953473
	o = b + r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 | s
	m.StepsLeft = d - 1
	Fn8295(m, b+h, g+-36)
	a = m.M
	d = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == s {
		goto d
	}
	K = 84
	*(*uint16)(unsafe.Add(a, uint32(u+t<<1))) = uint16(K)
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 1
	v = b + 8
	m.StepsLeft = d - 1
	Fn8296(m, v, g+-24, p)
	a = m.M
	d = m.StepsLeft
	w = 0
	ac = *(*int64)(unsafe.Add(a, uint32(g+-48)))
	m.StepsLeft = d - 1
	N = Fn8299(m, v, ac, 0)
	a = m.M
	d = m.StepsLeft
	if N == w {
		e = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if x == y {
		goto f
	}
	if 1073741823 <= uint32(x-y) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 1 {
		goto h
	}
	m.StepsLeft = d - 1
	W = Fn5138(m, b+8, B, 0)
	a = m.M
	d = m.StepsLeft
	e = W
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch X - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	m.G0 = b + 128
	if e != 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	m.G0 = c - -64
	m.StepsLeft = d
	return base.B2i32(e != 0)
d:
	J = 84
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(J)
	goto e
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[74])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+448))
	e = R
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+160))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = S + z
	A = 0
	m.StepsLeft = d - 1
	Fn1069(m, f, 129, A)
	a = m.M
	d = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = T - z
	e = A
	goto a
h:
	m.StepsLeft = d - 1
	V = Fn5137(m, b+8, B, 0)
	a = m.M
	d = m.StepsLeft
	e = V
	goto a
c:
	m.StepsLeft = d - 1
	Fn1062(m, E)
	a = m.M
	d = m.StepsLeft
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == o {
		goto b
	}
	E = D
	goto c
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C != o {
		E = C
		goto c
	}
	goto b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Y-16))) = base.I64_extend_i32_u(e) | -489626271744
	goto l
}
func Fn8105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, f, w, x, y, z, g, l, A, B, C, D, E, F, G int32
	var d, H, n, o, I, J, p, h, q, K, r, L, N, O, P, e int32
	var s, t, i int32
	var j, Q, u, k int64
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 25540488 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	F = Fn5044(m, l0, 4400, 4417, b)
	a = m.M
	c = m.StepsLeft
	i = F
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = H - 16
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	if u&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	Q = *(*int64)(unsafe.Add(a, uint32(f+32)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g & 255
	l = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g >> (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(g)>>8) & 15
	m.StepsLeft = c - 1
	A = Fn7781(m, l0, b+40, b+l, l2)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = A
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	q = Fn5683(m, l0, o, d+28)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, s)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	o = base.I32_wrap_i64(u)
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto h
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	r = 0
l:
	switch r {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	r = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, k, L, N, O, P, o, v, w, g, Q, d, h, R, S int32
	var T, x, y, U, p, l, z, A, V, W, X, Y, B, q, Z, i int32
	var j, aa, ab, ac, ad, ae, af, e, ag, C, D, ah, ai, E, r, F int32
	var aj, G, ak, al, am, an, f, H, I, s int32
	var t, ao, ap, n, J, u int64
	K = m.G0
	c = K - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto e
	}
	k = base.I32_wrap_i64(t)
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25540488 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ad&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn5044(m, l0, 4400, 4418, c)
	a = m.M
	b = m.StepsLeft
	s = ae
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
e:
	af = m.G0
	e = af - 32
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ag - 16
	J = *(*int64)(unsafe.Add(a, uint32(C)))
	if J&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, C, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 32
	s = 0
	goto f
h:
	ao = *(*int64)(unsafe.Add(a, uint32(k+32)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	o = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(o)>>8) & 15
	w = c + 40
	g = c + v
	Q = m.G0
	d = Q - 48
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(h-5) < 11 {
		goto g
	}
	switch h {
	case 0:
		goto k
	case 1, 3:
		goto g
	case 2, 4:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	s = j
	goto f
b:
	m.G0 = d + 48
	goto m
g:
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(h)<<2)+uint32(_consts[123])))
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(R)+4)))
	if ap<<32 == 4294967296 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T < 1873 {
		goto o
	}
	x = 13
p:
	if h == 13 {
		goto q
	}
	y = h
r:
	U = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(y)<<2)+uint32(_consts[124])))
	m.StepsLeft = b - 1
	p = Fn352(m, U)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	z = l >> 31
	if 300001 <= uint32(l^z-z) {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, l, W, X, p)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if Y == 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Z = Fn359(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Z) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, q)
	a = m.M
	b = m.StepsLeft
	i = 1
d:
	if p == 0 {
		j = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn353(m, p)
	a = m.M
	b = m.StepsLeft
	j = i
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	j = 1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	j = 1
	goto b
n:
	m.StepsLeft = b - 1
	S = Fn7783(m, l0, w, g, l2)
	a = m.M
	b = m.StepsLeft
	j = S
	goto b
o:
	x = 7
	goto p
q:
	y = x
	goto r
s:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	A = 0
	m.StepsLeft = b - 1
	V = Fn1788(m, d+16, base.F64_convert_i32_s(l), A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, d)
	a = m.M
	b = m.StepsLeft
	i = A
	goto d
t:
	B = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, B)
	a = m.M
	b = m.StepsLeft
	i = B
	goto d
u:
	i = 0
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	F = Fn5683(m, l0, D, e+28)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto w
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(e)+28))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	if H == I {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	D = base.I32_wrap_i64(J)
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	E = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto v
	}
	goto j
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(aj-8)))
	if 18446743528248705024 <= uint64(u) {
		goto y
	}
	G = 0
z:
	switch G {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto x
C:
	f = 8477382
	goto a
D:
	f = 8534366
	goto a
E:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	f = an
	goto a
F:
	f = 8411591
	goto a
H:
	f = 8479425
	goto a
G:
	f = 8493787
	goto a
A:
	f = 8480040
	goto a
B:
	f = 8529440
	goto a
y:
	G = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto z
}
func Fn8109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, i, I, J, K, L, n, v, j, N, e, O, d, o, k int32
	var w, x, P, Q, R, S, y, p, T, h, q, U, V, W, X, Y int32
	var Z, f, aa, z, A, ab, ac, B, r, C, ad, D, ae, af, ag, ah int32
	var g, E, F, s int32
	var t, ai, aj, l, G, u int64
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 25540488 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5044(m, l0, 4400, 4419, c)
	a = m.M
	b = m.StepsLeft
	s = Y
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	Z = m.G0
	f = Z - 32
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aa - 16
	G = *(*int64)(unsafe.Add(a, uint32(z)))
	if G&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, z, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	ai = *(*int64)(unsafe.Add(a, uint32(i+32)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + v
	N = m.G0
	e = N - 48
	m.G0 = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch O {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	w = k >> 31
	if 300001 <= uint32(k^w-w) {
		goto A
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, Q, R, o)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if S == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	T = Fn360(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(T) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aj | -541165879296
	q = 1
	goto d
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	x = 0
	m.StepsLeft = b - 1
	P = Fn1788(m, e+16, base.F64_convert_i32_s(k), x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = x
	goto e
B:
	y = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, y)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	C = Fn5683(m, l0, A, f+28)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto E
	}
F:
	E = *(*int32)(unsafe.Add(a, uint32(f)+28))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	if E == F {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	A = base.I32_wrap_i64(G)
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(B == 25515568)|base.B2i32(B == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ad-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	D = 0
H:
	switch D {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	g = ah
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	D = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn8111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, i, I, J, K, L, n, v, j, N, e, O, d, o, k int32
	var w, x, P, Q, R, S, y, p, T, h, q, U, V, W, X, Y int32
	var Z, f, aa, z, A, ab, ac, B, r, C, ad, D, ae, af, ag, ah int32
	var g, E, F, s int32
	var t, ai, aj, l, G, u int64
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 25540488 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5044(m, l0, 4400, 4420, c)
	a = m.M
	b = m.StepsLeft
	s = Y
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	Z = m.G0
	f = Z - 32
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aa - 16
	G = *(*int64)(unsafe.Add(a, uint32(z)))
	if G&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, z, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	ai = *(*int64)(unsafe.Add(a, uint32(i+32)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + v
	N = m.G0
	e = N - 48
	m.G0 = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch O {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	w = k >> 31
	if 300001 <= uint32(k^w-w) {
		goto A
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, Q, R, o)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if S == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	T = Fn365(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(T) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aj | -541165879296
	q = 1
	goto d
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	x = 0
	m.StepsLeft = b - 1
	P = Fn1788(m, e+16, base.F64_convert_i32_s(k), x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = x
	goto e
B:
	y = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, y)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	C = Fn5683(m, l0, A, f+28)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto E
	}
F:
	E = *(*int32)(unsafe.Add(a, uint32(f)+28))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	if E == F {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	A = base.I32_wrap_i64(G)
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(B == 25515568)|base.B2i32(B == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ad-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	D = 0
H:
	switch D {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	g = ah
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	D = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, f, w, x, y, z, g, l, A, B, C, D, E, F, G int32
	var d, H, n, o, I, J, p, h, q, K, r, L, N, O, P, e int32
	var s, t, i int32
	var j, Q, u, k int64
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 25540488 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	F = Fn5044(m, l0, 4400, 4421, b)
	a = m.M
	c = m.StepsLeft
	i = F
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = H - 16
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	if u&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	Q = *(*int64)(unsafe.Add(a, uint32(f+32)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g & 255
	l = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g >> (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(g)>>8) & 15
	m.StepsLeft = c - 1
	A = Fn7785(m, l0, b+40, b+l, l2)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = A
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	q = Fn5683(m, l0, o, d+28)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, s)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	o = base.I32_wrap_i64(u)
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto h
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	r = 0
l:
	switch r {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	r = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn8115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, i, I, J, K, L, n, v, j, N, e, O, d, o, k int32
	var w, x, P, Q, R, S, y, p, T, h, q, U, V, W, X, Y int32
	var Z, f, aa, z, A, ab, ac, B, r, C, ad, D, ae, af, ag, ah int32
	var g, E, F, s int32
	var t, ai, aj, l, G, u int64
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 25540488 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5044(m, l0, 4400, 4422, c)
	a = m.M
	b = m.StepsLeft
	s = Y
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	Z = m.G0
	f = Z - 32
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aa - 16
	G = *(*int64)(unsafe.Add(a, uint32(z)))
	if G&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, z, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	ai = *(*int64)(unsafe.Add(a, uint32(i+32)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + v
	N = m.G0
	e = N - 48
	m.G0 = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch O {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	w = k >> 31
	if 300001 <= uint32(k^w-w) {
		goto A
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, Q, R, o)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if S == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	T = Fn354(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(T) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aj | -541165879296
	q = 1
	goto d
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	x = 0
	m.StepsLeft = b - 1
	P = Fn1788(m, e+16, base.F64_convert_i32_s(k), x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = x
	goto e
B:
	y = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, y)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	C = Fn5683(m, l0, A, f+28)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto E
	}
F:
	E = *(*int32)(unsafe.Add(a, uint32(f)+28))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	if E == F {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	A = base.I32_wrap_i64(G)
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(B == 25515568)|base.B2i32(B == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ad-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	D = 0
H:
	switch D {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	g = ah
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	D = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn8129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, f, w, x, y, z, g, l, A, B, C, D, E, F, G int32
	var d, H, n, o, I, J, p, h, q, K, r, L, N, O, P, e int32
	var s, t, i int32
	var j, Q, u, k int64
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 25540488 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	F = Fn5044(m, l0, 4400, 4429, b)
	a = m.M
	c = m.StepsLeft
	i = F
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = H - 16
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	if u&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	Q = *(*int64)(unsafe.Add(a, uint32(f+32)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g & 255
	l = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g >> (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(g)>>8) & 15
	m.StepsLeft = c - 1
	A = Fn7787(m, l0, b+40, b+l, l2)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = A
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	q = Fn5683(m, l0, o, d+28)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, s)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	o = base.I32_wrap_i64(u)
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto h
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	r = 0
l:
	switch r {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	r = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn8131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, j, L, N, O, P, n, v, h, Q, e, R, S, T, w int32
	var U, x, y, V, d, o, k, z, A, W, X, Y, Z, B, p, aa int32
	var i, q, ab, ac, ad, ae, af, ag, f, ah, C, D, ai, aj, E, r int32
	var F, ak, G, al, am, an, ao, g, H, I, s int32
	var t, ap, l, J, u int64
	K = m.G0
	c = K - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	j = base.I32_wrap_i64(t)
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25540488 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ae&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn5044(m, l0, 4400, 4430, c)
	a = m.M
	b = m.StepsLeft
	s = af
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	ag = m.G0
	f = ag - 32
	m.G0 = f
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ah - 16
	J = *(*int64)(unsafe.Add(a, uint32(C)))
	if J&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, C, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	ap = *(*int64)(unsafe.Add(a, uint32(j+32)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	n = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	h = c + v
	Q = m.G0
	e = Q - 48
	m.G0 = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch R {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	z = k >> 31
	if 300001 <= uint32(k^z-z) {
		goto A
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, X, Y, o)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if Z == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aa = Fn355(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aa) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	i = 1
e:
	if o == 0 {
		q = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = i
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	U = base.I32_rem_s(w, int32(100))
	if U != 0 {
		goto D
	}
	x = 15
E:
	if x&w != 0 {
		goto F
	}
	y = 25534708
G:
	V = *(*int32)(unsafe.Add(a, uint32(T<<2+y-4)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(S+V) | -541165879296
	q = 1
	goto d
D:
	x = 3
	goto E
F:
	y = 25534656
	goto G
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	A = 0
	m.StepsLeft = b - 1
	W = Fn1788(m, e+16, base.F64_convert_i32_s(k), A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	i = A
	goto e
B:
	B = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, B)
	a = m.M
	b = m.StepsLeft
	i = B
	goto e
C:
	i = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	F = Fn5683(m, l0, D, f+28)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto I
	}
J:
	H = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	if H == I {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	D = base.I32_wrap_i64(J)
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	E = *(*int32)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto H
	}
	goto j
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ak-8)))
	if 18446743528248705024 <= uint64(u) {
		goto K
	}
	G = 0
L:
	switch G {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	al = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	g = ao
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	G = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto L
}
func Fn8138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, j, L, N, O, P, n, v, h, Q, e, R, S, w, T int32
	var x, y, d, o, k, z, A, U, V, W, X, B, p, Y, i, q int32
	var Z, aa, ab, ac, ad, ae, f, af, C, D, ag, ah, E, r, F, ai int32
	var G, aj, ak, al, am, g, H, I, s int32
	var t, an, ao, l, J, u int64
	K = m.G0
	c = K - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	j = base.I32_wrap_i64(t)
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25540488 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if ac&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ad = Fn5044(m, l0, 4400, 4434, c)
	a = m.M
	b = m.StepsLeft
	s = ad
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	ae = m.G0
	f = ae - 32
	m.G0 = f
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	C = af - 16
	J = *(*int64)(unsafe.Add(a, uint32(C)))
	if J&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, C, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	an = *(*int64)(unsafe.Add(a, uint32(j+32)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	n = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	h = c + v
	Q = m.G0
	e = Q - 48
	m.G0 = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch R {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	z = k >> 31
	if 300001 <= uint32(k^z-z) {
		goto A
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, V, W, o)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if X == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Y = Fn356(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Y) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	i = 1
e:
	if o == 0 {
		q = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = i
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	T = base.I32_rem_s(w, int32(100))
	if T != 0 {
		goto D
	}
	x = 15
E:
	if x&w != 0 {
		goto F
	}
	y = 25534637
G:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(S+y))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ao | -541165879296
	q = 1
	goto d
D:
	x = 3
	goto E
F:
	y = 25534624
	goto G
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	A = 0
	m.StepsLeft = b - 1
	U = Fn1788(m, e+16, base.F64_convert_i32_s(k), A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	i = A
	goto e
B:
	B = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, B)
	a = m.M
	b = m.StepsLeft
	i = B
	goto e
C:
	i = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	F = Fn5683(m, l0, D, f+28)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto I
	}
J:
	H = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	if H == I {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	D = base.I32_wrap_i64(J)
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	E = *(*int32)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto H
	}
	goto j
I:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ai-8)))
	if 18446743528248705024 <= uint64(u) {
		goto K
	}
	G = 0
L:
	switch G {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	g = am
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	G = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto L
}
func Fn8140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, i, L, N, O, P, n, v, j, Q, e, R, w, S, x int32
	var d, o, k, y, z, T, U, V, W, A, p, X, h, q, Y, Z int32
	var aa, ab, ac, ad, f, ae, B, C, af, ag, D, r, E, ah, F, ai int32
	var aj, ak, al, g, G, H, s int32
	var t, am, I, l, J, u int64
	K = m.G0
	c = K - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25540488 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ab&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn5044(m, l0, 4400, 4435, c)
	a = m.M
	b = m.StepsLeft
	s = ac
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	ad = m.G0
	f = ad - 32
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 16
	J = *(*int64)(unsafe.Add(a, uint32(B)))
	if J&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, B, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	am = *(*int64)(unsafe.Add(a, uint32(i+32)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = am
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + v
	Q = m.G0
	e = Q - 48
	m.G0 = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch R {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	y = k >> 31
	if 300001 <= uint32(k^y-y) {
		goto A
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, U, V, o)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if W == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	X = Fn357(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(X) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	S = base.I32_rem_s(w, int32(100))
	if S != 0 {
		goto D
	}
	x = 15
E:
	if x&w != 0 {
		goto F
	}
	I = -541165878930
G:
	*(*int64)(unsafe.Add(a, uint32(l2))) = I
	q = 1
	goto d
D:
	x = 3
	goto E
F:
	I = -541165878931
	goto G
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	z = 0
	m.StepsLeft = b - 1
	T = Fn1788(m, e+16, base.F64_convert_i32_s(k), z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = z
	goto e
B:
	A = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, A)
	a = m.M
	b = m.StepsLeft
	h = A
	goto e
C:
	h = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	E = Fn5683(m, l0, C, f+28)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, uint32(f)+28))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H
	if G == H {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	C = base.I32_wrap_i64(J)
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(D == 25515568)|base.B2i32(D == 25515592) != 0 {
		goto H
	}
	goto j
I:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ah-8)))
	if 18446743528248705024 <= uint64(u) {
		goto K
	}
	F = 0
L:
	switch F {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = al
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	F = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto L
}
func Fn8142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, i, I, J, K, L, l, v, n, N, e, O, d, o, j int32
	var w, x, P, Q, R, S, y, p, T, h, q, U, V, W, X, Y int32
	var Z, f, aa, z, A, ab, ac, B, r, C, ad, D, ae, af, ag, ah int32
	var g, E, F, s int32
	var t, ai, k, G, u int64
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 25540488 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5044(m, l0, 4400, 4436, c)
	a = m.M
	b = m.StepsLeft
	s = Y
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	Z = m.G0
	f = Z - 32
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aa - 16
	G = *(*int64)(unsafe.Add(a, uint32(z)))
	if G&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, z, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	ai = *(*int64)(unsafe.Add(a, uint32(i+32)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	l = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l & 255
	v = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(l)>>8) & 15
	n = c + v
	N = m.G0
	e = N - 48
	m.G0 = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch O {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	w = j >> 31
	if 300001 <= uint32(j^w-w) {
		goto A
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, j, Q, R, o)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if S == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	T = Fn364(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(T) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879284
	q = 1
	goto d
A:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	x = 0
	m.StepsLeft = b - 1
	P = Fn1788(m, e+16, base.F64_convert_i32_s(j), x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = x
	goto e
B:
	y = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, y)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	C = Fn5683(m, l0, A, f+28)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto E
	}
F:
	E = *(*int32)(unsafe.Add(a, uint32(f)+28))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	if E == F {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	A = base.I32_wrap_i64(G)
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(B == 25515568)|base.B2i32(B == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ad-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	D = 0
H:
	switch D {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	g = ah
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	D = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn8144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, j, O, P, Q, R, o, w, k, S, e, x, y, T, z int32
	var d, p, l, A, B, U, V, W, X, C, h, D, Y, Z, aa, q int32
	var i, r, ab, ac, ad, ae, af, ag, f, ah, E, F, ai, aj, G, s int32
	var H, ak, I, al, am, an, ao, g, J, K, t int32
	var u, ap, n, L, v int64
	N = m.G0
	c = N - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(u == -506806140923))
	if u&-4294967296 != -498216206336 {
		goto f
	}
	j = base.I32_wrap_i64(u)
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 25540488 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ae&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn5044(m, l0, 4400, 4437, c)
	a = m.M
	b = m.StepsLeft
	t = af
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return t
f:
	ag = m.G0
	f = ag - 32
	m.G0 = f
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ah - 16
	L = *(*int64)(unsafe.Add(a, uint32(E)))
	if L&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	s = Fn6416(m, l0, 1, E, 25355324)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	t = 0
	goto g
i:
	ap = *(*int64)(unsafe.Add(a, uint32(j+32)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	o = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(o)>>8) & 15
	k = c + w
	S = m.G0
	e = S - 48
	m.G0 = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch x {
	case 0:
		goto l
	case 1:
		d = 2
		goto a
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	t = r
	goto g
d:
	m.G0 = e + 48
	goto A
a:
	m.StepsLeft = b - 1
	p = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	A = l >> 31
	if 300001 <= uint32(l^A-A) {
		goto B
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, l, V, W, p)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if X == 0 {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h == 0 {
		goto D
	}
	D = int32(1) << (uint(x) % 32)
	if D&58090 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aa = Fn357(m, h)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(aa == 366)
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(q) | -515396075520
	m.StepsLeft = b - 1
	Fn358(m, h)
	a = m.M
	b = m.StepsLeft
	i = 1
e:
	if p == 0 {
		r = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, p)
	a = m.M
	b = m.StepsLeft
	r = i
	goto d
m:
	d = 10
	goto a
z:
	d = 17
	goto a
y:
	d = 16
	goto a
x:
	d = 3
	goto a
w:
	d = 15
	goto a
v:
	d = 14
	goto a
u:
	d = 12
	goto a
t:
	d = 7
	goto a
s:
	d = 11
	goto a
r:
	d = 1
	goto a
q:
	d = 6
	goto a
p:
	d = 5
	goto a
o:
	d = 9
	goto a
n:
	d = 8
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	T = base.I32_rem_s(y, int32(100))
	if T != 0 {
		goto F
	}
	z = 15
G:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(z&y == 0)) | -515396075520
	r = 1
	goto d
F:
	z = 3
	goto G
B:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	B = 0
	m.StepsLeft = b - 1
	U = Fn1788(m, e+16, base.F64_convert_i32_s(l), B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	i = B
	goto e
C:
	C = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, C)
	a = m.M
	b = m.StepsLeft
	i = C
	goto e
D:
	i = 0
	goto e
E:
	if D&276 != 0 {
		m.StepsLeft = b - 1
		Z = Fn364(m, h)
		a = m.M
		b = m.StepsLeft
		q = base.B2i32(Z == 13)
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn357(m, h)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(Y == 355)
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	H = Fn5683(m, l0, F, f+28)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto I
	}
J:
	J = *(*int32)(unsafe.Add(a, uint32(f)+28))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	if J == K {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	F = base.I32_wrap_i64(L)
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = *(*int32)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(G == 25515568)|base.B2i32(G == 25515592) != 0 {
		goto H
	}
	goto k
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int64)(unsafe.Add(a, uint32(ak-8)))
	if 18446743528248705024 <= uint64(v) {
		goto K
	}
	I = 0
L:
	switch I {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	al = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	g = ao
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	I = base.I32_wrap_i64(int64(uint64(v)>>32)) & 15
	goto L
}
func Fn8189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, j, N, O, P, k, l, s, Q, c, t, n, u, v, R int32
	var S, T, U, h, V, w, x, W, y, X, Y, Z, g, aa, z, A int32
	var B, ab, ac, ad, C, ae, e, af, D, E, ag, ah, F, o, G, ai int32
	var H, aj, ak, al, am, f, I, J, p int32
	var q, i, K, r int64
	L = m.G0
	d = L - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2 + 16
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto e
	}
	j = base.I32_wrap_i64(q)
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25540560 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if ac&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn5044(m, l0, 4448, 4458, d+12)
	a = m.M
	b = m.StepsLeft
	p = ad
f:
	m.G0 = d + 48
	m.StepsLeft = b
	return p
e:
	C = d + 12
	ae = m.G0
	e = ae - 32
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af - 16
	K = *(*int64)(unsafe.Add(a, uint32(D)))
	if K&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, D, 25355324)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 32
	p = 0
	goto f
h:
	i = *(*int64)(unsafe.Add(a, uint32(j+16)))
	k = base.I32_wrap_i64(i)
	l = 1023
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k & l
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = int32(uint32(k)>>10) & l
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = int32(uint32(k)>>20) & l
	s = 63
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_wrap_i64(int64(uint64(i)>>30)) & s
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = base.I32_wrap_i64(int64(uint64(i)>>36)) & s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = base.I32_wrap_i64(int64(uint64(i)>>42)) & 31
	Q = m.G0
	c = Q - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25954168
	t = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 77309411329
	n = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 | 1
	m.StepsLeft = b - 1
	Fn8296(m, c+t, d+24, 255)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if u == v {
		goto k
	}
	if 1073741823 <= uint32(u-v) {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if X == 1 {
		goto m
	}
	m.StepsLeft = b - 1
	Z = Fn5138(m, c+8, y, 0)
	a = m.M
	b = m.StepsLeft
	g = Z
c:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	switch aa - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
d:
	m.G0 = c + 128
	if g != 0 {
		goto p
	}
q:
	p = base.B2i32(g != 0)
	goto f
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[74])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+448))
	g = U
	goto c
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+160))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = V + w
	x = 0
	m.StepsLeft = b - 1
	Fn1069(m, h, 129, x)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(h)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = W - w
	g = x
	goto c
m:
	m.StepsLeft = b - 1
	Y = Fn5137(m, c+8, y, 0)
	a = m.M
	b = m.StepsLeft
	g = Y
	goto c
g:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto d
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A == n {
		goto d
	}
	B = A
	goto g
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z != n {
		B = z
		goto g
	}
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -489626271744
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	G = Fn5683(m, l0, E, e+28)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	if I == J {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	E = base.I32_wrap_i64(K)
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto r
	}
	goto j
s:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	r = *(*int64)(unsafe.Add(a, uint32(ai-8)))
	if 18446743528248705024 <= uint64(r) {
		goto u
	}
	H = 0
v:
	switch H {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto t
y:
	f = 8477382
	goto a
z:
	f = 8534366
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = am
	goto a
B:
	f = 8411591
	goto a
D:
	f = 8479425
	goto a
C:
	f = 8493787
	goto a
w:
	f = 8480040
	goto a
x:
	f = 8529440
	goto a
u:
	H = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto v
}
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, f, y, z, A, n, i, B, g, C, D, E, o, F, c int32
	var G, p, q, H, I, r, j, s, J, t, K, L, N, O, e, u int32
	var v, h int32
	var k, P, w, l int64
	var Q float64
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto d
	}
	f = base.I32_wrap_i64(k)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 25542440 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if D&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	E = Fn5044(m, l0, 4600, 4616, d+4)
	a = m.M
	b = m.StepsLeft
	h = E
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
d:
	o = d + 4
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	j = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	h = 0
	goto b
e:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(f+24))))
	n = 16
	Q = *(*float64)(unsafe.Add(a, uint32(f+n)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	B = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	g = Fn6851(m, l0, 25536296, 8637760, d+n)
	a = m.M
	b = m.StepsLeft
	if g == i {
		h = i
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g+24))) = P | -541165879296
	*(*float64)(unsafe.Add(a, uint32(g+16))) = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(Q))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -498216206336
	h = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, c+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if u == v {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	q = base.I32_wrap_i64(w)
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto h
	}
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int64)(unsafe.Add(a, uint32(J-8)))
	if 18446743528248705024 <= uint64(l) {
		goto k
	}
	t = 0
l:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	t = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto l
}
func Fn8446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, c, q, r, s, f, g, d, t, u, v, h, w, x, i int32
	var j, k, y, z, A, l, B, n, C, o, D int32
	_ = y
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch r {
	case 0:
		d = 8637602
		goto a
	case 1:
		goto c
	case 2:
		goto d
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
	m.StepsLeft = b - 1
	t = Fn8533(m, q, d, l1, l2, l3, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u <= 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if z&4 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	l = A - 4
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	o = C - 4
	if o == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
b:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = l0 + 23
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if f != 0 {
		goto g
	}
	g = 8637602
h:
	d = g
	goto a
g:
	g = f
	goto h
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if h&1 != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	i = base.I32_extend16_s(h)
	if i < 0 {
		goto j
	}
	j = i >> 5
k:
	k = j
l:
	m.StepsLeft = b - 1
	y = Fn8759(m, l4, 0, k, t, 0, v)
	a = m.M
	b = m.StepsLeft
	goto f
i:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(w)
	k = 0
	goto l
j:
	j = x
	goto k
}
func Fn8541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var b, d, e, j, q, k, g, l, r, h, n, o, i, s, p, c int32
	b = 0
	if l0 < b {
		c = b
		goto a
	}
	if uint32(l0) < 76 {
		d = 3
		e = 0
		goto b
	}
	if uint32(l0) < 4096 {
		c = b
		goto a
	}
	if uint32(l0) < 4123 {
		goto c
	}
	if uint32(l0) < 8192 {
		c = b
		goto a
	}
	if l0 == 8192 {
		goto d
	}
	if uint32(l0) < 12288 {
		c = b
		goto a
	}
	if l0 == 12288 {
		goto e
	}
	if uint32(l0) < 16384 {
		c = b
		goto a
	}
	if uint32(l0) < 16398 {
		goto f
	}
	if l0&2147483646 != 28672 {
		c = b
		goto a
	}
	d = 251
	e = -28672
b:
	if l1 < 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(f, uint32((l0+e)<<3+d<<2)+uint32(_consts[125])))
	q = int32(*(*int8)(unsafe.Add(f, uint32(j)+uint32(_consts[126]))))
	if q <= l1 {
		c = b
		goto a
	}
	k = j + 25567233
	if l1 != 0 {
		goto h
	}
	i = k
i:
	s = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	if s != 0 {
		goto j
	}
	p = 0
k:
	c = p
a:
	m.StepsLeft = a
	return c
c:
	d = 157
	e = -4096
	goto b
d:
	d = 213
	e = -8192
	goto b
e:
	d = 217
	e = -12288
	goto b
f:
	d = 221
	e = -16384
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	g = k
	l = l1 + 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn1018(m, g)
	f = m.M
	a = m.StepsLeft
	h = 1
	n = r + g + h
	o = l - h
	if uint32(h) < uint32(o) {
		g = n
		l = o
		goto l
	}
	i = n
	goto i
j:
	p = i
	goto k
}
func Fn8559(m *base.Module, l0 int32) int32 {
	b := m.M
	var l, e, n, o, p, c, f, g, h, d, i, a, j, k int32
	if uint32(l0) <= 55295 {
		l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[127]))))
		c = l0&31 + l<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				e = 640
			} else {
				e = 0
			}
			n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[127]))))
			c = l0&31 + n<<2
		} else {
			if 1114111 < uint32(l0) {
				c = 4756
			} else {
				o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[128]))))
				p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+o<<1)+uint32(_consts[127]))))
				c = l0&31 + p<<2
			}
		}
	}
	f = 1
	g = int32(*(*uint16)(unsafe.Add(b, uint32(c<<(uint(f)%32))+uint32(_consts[127]))))
	h = int32(uint32(g)>>6) - f
	if 704 <= uint32(g) {
		d = -1
	} else {
		d = h
	}
	if d&128 == 0 {
		a = h
	} else {
		if uint32(l0-97) <= 25 {
			a = l0 - 87
		} else {
			if uint32(l0-65) <= 25 {
				a = l0 - 55
			} else {
				if uint32(l0-65345) <= 25 {
					a = l0 - 55
				} else {
					if uint32(l0-65313) < 26 {
						i = l0 - 23
					} else {
						i = d
					}
					a = i
				}
			}
		}
	}
	j = base.I32_extend8_s(a)
	if 10 <= j {
		k = -1
	} else {
		k = j
	}
	return k
}
func Fn8571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, D, j, aa, ab, f, E, k, l, x, c, ac, y, n, F int32
	var ad, G, ae, af, z, ag, ah, ai, aj, ak, H, I, al, am, an, ao int32
	var J, ap, aq, o, i, ar, g, as, K, at, q, au, av, L, N, d int32
	var O, p, A, r, P, s, Q, t, R, B, aw, S, T, u, v, ax int32
	var U, C, V, w, W, ay, X, az, Y, Z int32
	_, _, _ = ag, aj, aw
	h = m.G0
	e = h + -64
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D != 0 {
		goto i
	}
	Z = 0
j:
	m.G0 = e - -64
	m.StepsLeft = b
	return Z
i:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 5 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if aa^1197436517|(ab^66) != 0 {
		goto f
	}
	f = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(E)
	k = 8578618
	l = h + -4
	x = m.G0
	c = x + -64
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if E < ac {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = y + n
	if F == k {
		goto k
	}
	if base.B2i32(uint32(k) < uint32(y))|base.B2i32(uint32(F) <= uint32(k)) != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < af-n {
		goto g
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + -47
	m.StepsLeft = b - 1
	ag = Fn8440(m, x+-56, k, f, l)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aj = Fn8440(m, l0, ah, ai, l)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak == z {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c - -64
c:
	Z = 1
	goto j
f:
	o = h + -60
	i = 0
	ar = m.G0
	g = ar - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(o))) = h + -51
	as = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if i < as {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25543276
	if j != 0 {
		d = j
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[129]))
	if K == 0 {
		goto l
	}
	q = K
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	switch au {
	case 0:
		d = 8637602
		goto b
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(ad-n <= f) {
		G = f + n
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = G
		ae = 0
		*(*uint8)(unsafe.Add(a, uint32(G+y))) = uint8(ae)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 5
	goto a
g:
	I = 0
	m.StepsLeft = b - 1
	al = Fn8438(m, l0, n+4, I, l)
	a = m.M
	b = m.StepsLeft
	if al == I {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, am+an, k, f)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = ao + f
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = J
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+J))) = uint8(aq)
	goto a
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ax == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = h + -51
	if w != W {
		goto q
	}
	X = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	if C != 0 {
		goto r
	}
s:
	az = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = az
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Y
	if base.B2i32(V == Y)|base.B2i32(w == 25542640) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	m.G0 = g + 16
	goto p
b:
	m.StepsLeft = b - 1
	O = Fn1022(m, d, 95)
	a = m.M
	b = m.StepsLeft
	p = O - d
	if O != 0 {
		goto t
	}
	A = 0
u:
	if A <= 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((r-65)&255) < 26 {
		goto v
	}
	P = r
w:
	if base.B2i32(r == 0)|base.B2i32(P != 117) != 0 {
		u = p
		v = i
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((s-65)&255) < 26 {
		goto x
	}
	Q = s
y:
	if base.B2i32(s == 0)|base.B2i32(Q != 110) != 0 {
		u = p
		v = i
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((t-65)&255) < 26 {
		goto z
	}
	R = t
A:
	if base.B2i32(t == 0)|base.B2i32(R != 100) != 0 {
		u = p
		v = i
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aw = base.B2i32(B == 95)
	if B == 95 {
		goto B
	}
	S = p
C:
	if B == 95 {
		goto D
	}
	T = 0
E:
	u = S
	v = T
e:
	m.StepsLeft = b - 1
	Fn8467(m, g+4, d+v, u)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	m.StepsLeft = b - 1
	at = Fn8475(m, g+12)
	a = m.M
	b = m.StepsLeft
	q = at
	goto m
n:
	d = q + 19
	goto b
o:
	av = *(*int32)(unsafe.Add(a, uint32(q)+28))
	L = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if L != 0 {
		goto F
	}
	N = 8637602
G:
	d = N
	goto b
F:
	N = L
	goto G
t:
	A = p
	goto u
v:
	P = r | 32
	goto w
x:
	Q = s | 32
	goto y
z:
	R = t | 32
	goto A
B:
	S = A - 3
	goto C
D:
	T = 3
	goto E
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	ay = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ay
	goto c
r:
	base.MemoryCopy(m, X, W, C)
	goto s
}
func Fn8593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, q, j, r, k, d, l, e, n, s, h, z, t int32
	var A, B, o, f, g, u, C, p, v, i, D int32
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c+16)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = y & 2147483647
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = base.I32_rem_s(j^67108864, r)
	d = -1
	l = r
	e = k
	n = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = q + e*12
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == h {
		goto d
	}
	if 0 <= h {
		f = d
		g = l
		goto b
	}
	if d < 0 {
		goto e
	}
	o = d
f:
	if h == -2147483647 {
		i = o
		goto a
	}
	f = o
	g = l
b:
	if n == 0 {
		goto g
	}
	p = n
h:
	v = base.I32_rem_s(e+p, g)
	if v != k {
		d = f
		l = g
		e = v
		n = p
		goto c
	}
	if 0 <= f {
		i = f
		goto a
	}
	if h == -2147483647 {
		i = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(q+i*12)+4))
	m.G0 = c + 32
	m.StepsLeft = b
	return D
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		f = d
		g = B
		goto b
	}
	i = e
	goto a
e:
	o = e
	goto f
g:
	u = 1
	C = base.I32_rem_s(j, g-u)
	p = C + u
	goto h
}
func Fn8699(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, h, d, c, e, l, q, f, i, r, s, j, k, t int32
	var g, u, v, w int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n|o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p&1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = l0 + 52
	if h != d {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == d {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= 25 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q <= e+7 {
		goto b
	}
	f = e << 2
	i = 25542640
	if c == i {
		goto g
	}
	if f == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn1064(m, c, f)
	a = m.M
	b = m.StepsLeft
	j = s
i:
	if j == 0 {
		goto b
	}
	k = j
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
a:
	m.StepsLeft = b
	return l0
d:
	if h != 25542640 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto e
j:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto k
f:
	l = e << 2
	if l != 0 {
		goto l
	}
m:
	if c != 25542640 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	goto b
l:
	base.MemoryCopy(m, d, c, l)
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto o
g:
	if f == 0 {
		k = i
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	j = r
	goto i
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	k = i
	goto c
}
func Fn8769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, H, p, i, I, q, e, r, s, j, t, k, u, f, l, v int32
	var g, w, x, y, z, J, A, n, B, h, o, C, K, L, D, E int32
	var F, G, d int32
	c = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if p&2 != 0 {
		goto c
	}
	i = H
d:
	if i == 0 {
		d = c
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = base.I32_extend16_s(p)
	if q < 0 {
		goto e
	}
	e = q >> 5
f:
	if l1 < e {
		goto g
	}
	r = e
h:
	s = 0
	if s <= l1 {
		goto i
	}
	j = s
j:
	t = e - j
	if l2 < t {
		goto k
	}
	k = t
l:
	u = 0
	if u <= l2 {
		goto m
	}
	f = u
n:
	if f < -1 {
		d = c
		goto a
	}
	l = i + j<<1
	if f < 0 {
		goto o
	}
	if f == 0 {
		d = c
		goto a
	}
	h = l
	o = k
	C = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 1 {
		goto b
	}
	K = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if K&-1024 != 55296 {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(b, uint32(h)+2)))
	if L&64512 != 56320 {
		goto b
	}
	D = 4
	E = -2
q:
	F = C + 1
	G = o + E
	if G != 0 {
		h = h + D
		o = G
		C = F
		goto p
	}
	d = F
a:
	m.StepsLeft = a
	return d
c:
	i = l0 + 6
	goto d
e:
	e = I
	goto f
g:
	r = l1
	goto h
i:
	j = r
	goto j
k:
	k = l2
	goto l
m:
	f = k
	goto n
o:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if v == 0 {
		d = c
		goto a
	}
	g = l
	w = v
	x = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = g + 2
	z = x + 1
	if w&64512 != 55296 {
		goto s
	}
	J = int32(*(*uint16)(unsafe.Add(b, uint32(g)+2)))
	if J&64512 == 56320 {
		goto t
	}
	A = y
u:
	n = A
v:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if B != 0 {
		g = n
		w = B
		x = z
		goto r
	}
	d = z
	goto a
s:
	n = y
	goto v
t:
	A = g + 4
	goto u
b:
	D = 2
	E = -1
	goto q
}
func Fn8815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, b, d, a int32
	if l1 < 178 {
		goto b
	}
	c = 1
	if uint32(l1) < 180 {
		a = c
		goto a
	}
	if uint32(l1) < 185 {
		goto b
	}
	if l1 == 185 {
		a = c
		goto a
	}
	if uint32(l1) < 8304 {
		goto b
	}
	if l1 == 8304 {
		a = c
		goto a
	}
	if uint32(l1) < 8308 {
		goto b
	}
	if uint32(l1) < 8319 {
		a = c
		goto a
	}
	if l1 == 8319 {
		goto b
	}
	if uint32(l1) < 8335 {
		a = c
		goto a
	}
	if uint32(l1) < 8706 {
		a = 0
		goto a
	}
	b = 1
	if l1 <= 120596 {
		goto c
	}
	if l1 <= 120686 {
		goto d
	}
	if l1 <= 120744 {
		goto e
	}
	if base.B2i32(l1 == 120745)|base.B2i32(l1 == 120771) != 0 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
c:
	if l1 <= 120512 {
		goto f
	}
	if base.B2i32(l1 == 120513)|base.B2i32(l1 == 120539) != 0 {
		a = b
		goto a
	}
	if l1 != 120571 {
		goto b
	}
	a = b
	goto a
f:
	d = l1 - 8706
	if base.B2i32(28 < uint32(d))|base.B2i32(int32(1)<<(uint(d)%32)&268435489 == 0) != 0 {
		goto b
	}
	a = b
	goto a
d:
	if base.B2i32(l1 == 120597)|base.B2i32(l1 == 120629) != 0 {
		a = b
		goto a
	}
	if l1 != 120655 {
		goto b
	}
	a = b
	goto a
e:
	if l1 == 120687 {
		a = b
		goto a
	}
	if l1 != 120713 {
		goto b
	}
	a = b
	goto a
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, k, aF, N, aG, c, l, O, v, P, q, n, w, aH, Q int32
	var aI, aJ, aK, R, aL, x, S, aM, T, i, U, V, aN, aO, aP, W int32
	var aQ, X, aR, aS, Y, Z, r, aT, aa, y, ab, s, ac, ad, d, z int32
	var A, ae, B, aU, C, D, aV, af, aW, ag, ah, t, aX, ai, u, aY int32
	var aj, o, ak, aZ, e, j, h, p, al, am, E, an, F, ao, G, a0 int32
	var ap, a1, a2, aq, ar, as, at, H, a3, a4, au, av, I, aw, a5, ax int32
	var ay, az, aA, aB, J, a6, aC, aD, a7, g, K, a8, a9, ba, bb, bc int32
	var bd, f int32
	_ = aW
	L = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	if l2 == L {
		f = l1
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aF {
		f = l1
		goto a
	}
	if l0 == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if N == aG-1 {
		goto h
	}
	c = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = int32(uint32(l) >> 28)
	if 14 < uint32(O) {
		f = l1
		goto a
	}
	v = int32(1) << (uint(O) % 32)
	if v&16579 == 0 {
		goto i
	}
	W = 0
	if base.B2i32(l0 == W)|base.B2i32(l1 == l0) != 0 {
		o = l1
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aQ {
		o = l1
		goto d
	}
	if l1 == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if aR == 19700503 {
		goto k
	}
	Y = 1
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = 0
	if base.B2i32(y == ab)|base.B2i32(y == 25542640) == ab {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = 0
	if base.B2i32(s == 25542640)|base.B2i32(s == ac)|base.B2i32(s == l1+20) == ac {
		goto q
	}
r:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ad
	d = l1
	z = Y
s:
	base.MemoryCopy(m, d, l0, int32(112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = B
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aU)
	C = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	if 63 <= B {
		goto t
	}
	af = C
u:
	m.StepsLeft = b - 1
	aW = Fn1016(m, af, ae)
	a = m.M
	b = m.StepsLeft
e:
	if z != 0 {
		goto v
	}
	ag = 19641227
w:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = ag
	if z != 0 {
		goto x
	}
	ah = 19700503
y:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ah
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 0 {
		o = d
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = aX + 1
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ai == 0 {
		o = d
		goto d
	}
	u = ai
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)+64))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = aY + 1
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aj != 0 {
		u = aj
		goto z
	}
	o = d
d:
	ak = o
A:
	f = ak
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	f = l1
	goto a
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = aZ + 20
	j = k + 12
	h = -1
	if c < 0 {
		g = h
		goto b
	}
	p = l & 268435455
	switch int32(uint32(l)>>28) - 2 {
	case 0:
		goto C
	default:
		g = h
	case 2:
		goto D
	case 3:
		goto E
	}
b:
	K = g
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	bd = Fn8846(m, a8, K, a9, ba, bb, bc, 0, l1, l2)
	a = m.M
	b = m.StepsLeft
	f = bd
	goto a
i:
	if v&52 != 0 {
		goto B
	}
	if v&768 == 0 {
		f = l1
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = P + 20
	n = -1
	if c < 0 {
		i = n
		goto c
	}
	w = l & 268435455
	switch int32(uint32(l)>>28) - 8 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		i = n
	}
c:
	U = i
H:
	V = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	aP = Fn8846(m, P, U, V, c, aN, aO, V, l1, l2)
	a = m.M
	b = m.StepsLeft
	f = aP
	goto a
G:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	R = aK + w<<1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if uint32(aL) <= uint32(c) {
		i = n
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(R+c<<1)+2)))
	S = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if S <= x {
		goto I
	}
	T = x
J:
	i = T | 1610612736
	goto c
F:
	if w == 0 {
		i = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = aH + w<<2
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aI <= c {
		i = n
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q+c<<2)+4))
	U = aJ
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+28))
	T = aM + (x - S)
	goto J
j:
	m.StepsLeft = b - 1
	X = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		d = X
		z = W
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ak = 0
	goto A
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	Y = base.B2i32(aS != 19641227)
	goto l
m:
	r = Z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+64))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = aT - 1
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aa != 0 {
		r = aa
		goto K
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto r
t:
	m.StepsLeft = b - 1
	D = Fn1061(m, B+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	if D != 0 {
		m.StepsLeft = b - 1
		aV = Fn1016(m, D, C)
		a = m.M
		b = m.StepsLeft
		af = aV
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
v:
	ag = 0
	goto w
x:
	ah = 0
	goto y
D:
	if p == 0 {
		g = h
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = ay + p<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA <= c {
		g = h
		goto b
	}
	aB = az + 4
	if j != 0 {
		goto L
	}
M:
	aD = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(aB+aA<<(uint(aD)%32)+c<<(uint(aD)%32))))
	g = a7
	goto b
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = a2 + p<<1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if uint32(ar) <= uint32(c) {
		g = h
		goto b
	}
	as = aq + 2
	if j != 0 {
		goto N
	}
O:
	av = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(as+c<<(uint(av)%32)+ar<<(uint(av)%32)))))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aw <= I {
		goto P
	}
	ax = I
Q:
	K = ax | 1610612736
	goto f
C:
	if p == 0 {
		g = h
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = al + p<<2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if uint32(E) <= uint32(c) {
		g = h
		goto b
	}
	an = am + 2
	F = 1
	if j != 0 {
		goto R
	}
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(an+E<<(uint(F)%32)+(E^-1)&F<<(uint(F)%32)+c<<2)))
	K = a1
	goto f
R:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(an+c<<1))))
	if G < ao {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = a0 + G - ao
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	goto S
T:
	ap = G + al
	goto U
N:
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(as+c<<1))))
	if H < at {
		goto V
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = a4 + H - at
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	goto O
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = a3 + H
	goto W
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = a5 + (I - aw)
	goto Q
L:
	J = *(*int32)(unsafe.Add(a, uint32(aB+c<<2)))
	if 0 <= J {
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = a6 + J&2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	goto M
X:
	aC = J + ay
	goto Y
}
func Fn8852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, g, p, q, r, h, i, d, s, j, f, k, e, l int32
	var t, u int32
	n = m.G0
	c = n - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25839704
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < o {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	g = c + 32
	base.MemoryFill(m, g, int32(0), int32(112))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto c
	}
	h = l0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, h, c+12, c+4, l3)
	a = m.M
	b = m.StepsLeft
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = 0
	if base.B2i32(f == k)|base.B2i32(f == 25542640) == k {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l = 0
	if base.B2i32(e == 25542640)|base.B2i32(e == l)|base.B2i32(e == c+52) == l {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if t != 19700503 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if u != 19641227 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+32)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
c:
	m.StepsLeft = b - 1
	q = Fn8850(m, l0, l1, g, l3)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		goto e
	}
	h = q
	goto d
f:
	d = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = s - 1
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		d = j
		goto l
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn8876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	b := m.M
	var j, g, k, o, p, a, c, l, h, q, n, r, s, t, u, i int32
	var v, d, e int32
	j = 0
	if l1&-268435456 == 1610612736 {
		g = l1 & 268435455
		k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		if g < k {
			o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
			a = o + g<<1
		} else {
			p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			a = p + (g-k)<<1
		}
		c = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
		if c&64512 != 56320 {
			if c != 0 {
				l = a
				for {
					f--
					if f < 0 {
						f = base.StepsOut(m, f)
					}
					h = l + 2
					q = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
					if q != 0 {
						l = h
						continue
					}
					break
					break
				}
				n = h
			} else {
				n = a
			}
			d = a
			e = (n - a) >> 1
		} else {
			if uint32(c) <= 57326 {
				d = a + 2
				e = c & 1023
			} else {
				if uint32(c) <= 57342 {
					r = int32(*(*uint16)(unsafe.Add(b, uint32(a)+2)))
					d = a + 4
					e = r | c<<16 + 537985024
				} else {
					s = int32(*(*uint16)(unsafe.Add(b, uint32(a)+4)))
					t = int32(*(*uint16)(unsafe.Add(b, uint32(a)+2)))
					d = a + 6
					e = s | t<<16
				}
			}
		}
	} else {
		if 268435455 < uint32(l1) {
			d = j
			e = j
		} else {
			if l1 != 0 {
				u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
				i = u + l1<<2
			} else {
				i = 25856192
			}
			v = *(*int32)(unsafe.Add(b, uint32(i)))
			d = i + 4
			e = v
		}
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = e
	} else {
	}
	m.StepsLeft = f
	return d
}
func Fn8957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, d, e, f, g, h, i, j, k, q, r, s int32
	var t, u int32
	c = 0
	l = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857564
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	p = o & 65528
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(p)
	m.StepsLeft = b - 1
	d = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 25543456
	if d != 0 {
		e = 648
	} else {
		e = c
	}
	m.StepsLeft = b - 1
	Fn8478(m, l0+164, d+e+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25543456
	if f != 0 {
		h = 648
	} else {
		h = g
	}
	m.StepsLeft = b - 1
	Fn8478(m, l0+200, f+h+4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = 0
	if l1|base.B2i32(j < i) == j {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 7
		m.StepsLeft = b
		return l0
	}
	if i <= 0 {
		if l1 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l3))) = 1
			m.StepsLeft = b
			return l0
		}
		k = 0
		base.MemoryFill(m, l0+4, k, int32(120))
		q = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l1
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
		s = r & 240
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(s)
		m.StepsLeft = b - 1
		Fn8949(m, l0, l2, k, l3)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return l0
	}
	if l1 != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+4))
		m.StepsLeft = b - 1
		m.T0[u].(func(*base.Module, int32))(m, l1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn8986(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, o, p, q, b, r, h, i, s, f, t, j, u, v, w, x int32
	var y, e, z, A, k int32
	var l, n, g float64
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= d {
		goto c
	}
	k = d
d:
	m.StepsLeft = c
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	b = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		e = d
		goto a
	}
	l = float64(1.838821689216e+17)
	if base.F64_gt(l1, l) != 0 {
		goto f
	}
	n = float64(-1.84303902528e+17)
	if base.F64_lt(l1, n) != 0 {
		goto g
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	g = l1
	f = s
b:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = g
	t = f&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(t)
	j = 0
	base.MemoryFill(m, b+4, j, int32(120))
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < v {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	m.StepsLeft = c - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	e = y
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	k = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = c
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = d
	goto a
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if h&16 != 0 {
		g = l
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = d
	goto a
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if i&16 != 0 {
		g = n
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = d
	goto a
}
func Fn8987(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, c, h, p, q, r, i, j, k, l, s, t, u, v, w int32
	var x, f, g, y, z, n, A, B, C, D, E, F, d int32
	e = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&1 == e {
		goto c
	}
	l = h
d:
	if l&2 == 0 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = x
b:
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	m.StepsLeft = b - 1
	n = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, c+12)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g < A {
		d = g
		goto a
	}
	switch n - 1 {
	case 0:
		goto g
	case 1, 2:
		goto h
	default:
		d = g
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < r {
		f = e
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if i&20 == 4 {
		goto i
	}
	j = -12
j:
	k = j&i | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(k)
	l = k
	goto d
i:
	j = -10
	goto j
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < u {
		f = e
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	w = v | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(w)
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+100))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, c+12)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < F {
		d = g
		goto a
	}
	d = base.B2i32(n == 2) ^ base.B2i32(B < E)
	goto a
g:
	d = 1
	goto a
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, c, E, F, G, H, f, q, I, r, J, h, i, K, j int32
	var s, L, t, N, u, v, k, l, n, w, x, y, o, z, p, O int32
	var P, Q, R, d, S, T, A, U, B, V, C, g int32
	e = 0
	D = m.G0
	c = D + -64
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < E {
		g = e
		goto a
	}
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	f = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if q&1 != 0 {
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if r&1 != 0 {
		d = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = base.I32_extend16_s(q)
	if h < 0 {
		goto e
	}
	i = h >> 5
f:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = base.I32_extend16_s(r)
	if j < 0 {
		goto g
	}
	s = j >> 5
h:
	if i != s {
		d = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&2 != 0 {
		goto i
	}
	t = L
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if j&2 != 0 {
		goto k
	}
	u = N
l:
	v = i << 1
	k = 0
	if v == k {
		p = k
		goto c
	}
	l = t
	n = u
	w = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x == y {
		goto n
	}
	p = x - y
c:
	if p != 0 {
		d = e
		goto b
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+56))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l2, O)
	a = m.M
	b = m.StepsLeft
	d = R
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&4 == 0 {
		g = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = T - 4
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	B = U - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		g = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = V - 4
	if C == 25542640 {
		g = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	g = d
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return g
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&1 != 0 {
		goto o
	}
	d = e
	goto b
e:
	i = J
	goto f
g:
	s = K
	goto h
i:
	t = l0 + 14
	goto j
k:
	u = f + 6
	goto l
n:
	o = 1
	z = w - o
	if z != 0 {
		l = l + o
		n = n + o
		w = z
		goto m
	}
	p = k
	goto c
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, g, n, e, d, o, p, q, r, s int32
	var f float64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+232))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, c+4, l0, l4)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < k {
		goto a
	}
	f = base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_s(l3), float64(-0.5)), float64(29.530588853)), base.F64_convert_i32_s(l1))
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	g = Fn9135(m, l, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(f)), 1, l4)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < n {
		goto a
	}
	e = g + 2440587
	if g <= e {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	goto a
e:
	if 30 <= l2 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn8970(m, l0, 20, d)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	d = l2 + e
	if base.B2i32(l2 < 0) == base.B2i32(d < e) {
		goto e
	}
	goto d
f:
	m.StepsLeft = a - 1
	Fn8970(m, l0, 20, d-1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn8969(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < o {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+88))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l4)
	b = m.M
	a = m.StepsLeft
	if r < l2 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < s {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8970(m, l0, 20, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn9230(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, n, e, g, h float64
	var o, d, p, i, q, r, b, s, t, u, v, w, x, y, z, A int32
	var B, j, k, C, D, E, F int32
	f = float64(0)
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		h = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(d))) = 25808856
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if i == 0 {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = c - 1
	b = m.T0[r].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		g = f
		goto b
	}
	base.MemoryFill(m, b+4, int32(0), int32(120))
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	u = t & 240
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b, d)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 0 {
		goto d
	}
e:
	e = float64(0)
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = c - 1
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 0 {
		h = e
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = g
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if y&1 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+124))
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, b, d+12)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B <= 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
f:
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = l
	goto c
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if j&20 == 4 {
		goto h
	}
	k = -12
i:
	C = k&j | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	n = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = n
	goto c
h:
	k = -10
	goto i
}
func Fn9231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, l, n, e, f float64
	var o, d, g, p, q, b, h, r, s, t, u, v, w, x, y, z int32
	var A, j, k, B, C, D int32
	i = float64(0)
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if g == 0 {
		f = i
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(g)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+12))
		m.StepsLeft = c - 1
		b = m.T0[q].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		c = m.StepsLeft
		if b == 0 {
			f = i
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			base.MemoryFill(m, b+4, int32(0), int32(120))
			r = 2
			*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(r)
			s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
			t = s & 240
			*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(t)
			u = *(*int32)(unsafe.Add(a, uint32(l0)))
			v = *(*int32)(unsafe.Add(a, uint32(u)+44))
			m.StepsLeft = c - 1
			m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b, l3)
			a = m.M
			c = m.StepsLeft
			w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			if h == w {
				e = float64(0)
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
				x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
				if x&1 != 0 {
					l = *(*float64)(unsafe.Add(a, uint32(b)+128))
					e = l
				} else {
					y = *(*int32)(unsafe.Add(a, uint32(b)))
					z = *(*int32)(unsafe.Add(a, uint32(y)+124))
					m.StepsLeft = c - 1
					m.T0[z].(func(*base.Module, int32, int32))(m, b, d+12)
					a = m.M
					c = m.StepsLeft
					A = *(*int32)(unsafe.Add(a, uint32(d)+12))
					if A <= 0 {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
						if j&20 == 4 {
							k = -10
						} else {
							k = -12
						}
						B = k&j | 1
						*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(B)
						n = *(*float64)(unsafe.Add(a, uint32(b)+128))
						e = n
					} else {
						*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
						*(*int32)(unsafe.Add(a, uint32(l3)+4)) = h
						e = float64(0)
					}
				}
			}
			C = *(*int32)(unsafe.Add(a, uint32(b)))
			D = *(*int32)(unsafe.Add(a, uint32(C)+4))
			m.StepsLeft = c - 1
			m.T0[D].(func(*base.Module, int32))(m, b)
			a = m.M
			c = m.StepsLeft
			f = e
		}
	}
	m.StepsLeft = c - 1
	Fn9332(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	m.G0 = d + 16
	m.StepsLeft = c
	return
}
func Fn9253(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, k, l, c, f, n, E, o, g, p, F, q, r, s, G int32
	var t, d, u, H, v, e, w, I, x, h, y, J, i, z, A, B int32
	var j int32
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	switch C {
	case 0:
		c = 8637602
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a - 1
	f = Fn1018(m, c)
	b = m.M
	a = m.StepsLeft
	n = 32
	E = base.I32_div_s(f-n, n)
	o = 1
	if f <= 0 {
		goto e
	}
	g = c
	p = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	q = F + p*37
	r = g + E + 1
	if uint32(r) < uint32(c+f) {
		g = r
		p = q
		goto f
	}
	s = q*37 - 469600762
g:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+52)))
	if t&2 != 0 {
		goto h
	}
	d = G
i:
	if d == 0 {
		j = o
		goto b
	}
	u = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	v = base.I32_extend16_s(t)
	if v < u {
		goto j
	}
	e = v >> 5
k:
	w = 32
	I = base.I32_div_s(e-w, w)
	if e <= 0 {
		j = o
		goto b
	}
	x = 1
	h = d
	y = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	i = J + y*37
	z = h + (I<<(uint(x)%32) + 2)
	if uint32(z) < uint32(d+e<<(uint(x)%32)) {
		h = z
		y = i
		goto l
	}
	A = 1
	if uint32(i) <= uint32(A) {
		goto m
	}
	B = i
n:
	j = B
b:
	m.StepsLeft = a
	return j + s
d:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(b, uint32(D)+4))
	if k != 0 {
		goto o
	}
	l = 8637602
p:
	c = l
	goto a
c:
	c = l0 + 31
	goto a
o:
	l = k
	goto p
e:
	s = -469600762
	goto g
h:
	d = l0 + 54
	goto i
j:
	e = H
	goto k
m:
	B = A
	goto n
}
func Fn9267(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, x, f, n, d, o, p, y, g, h, q, i, j, z int32
	var r, A, s, B, t, C, u, v, e, w int32
	if l1 == 0 {
		goto a
	}
	c = -1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 12
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = *(*int32)(unsafe.Add(b, uint32(l)+28))
	f = c*k + k
	n = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = n + 1
	if x <= d {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	p = f + 12
	y = *(*int32)(unsafe.Add(b, uint32(o+f)))
	if y < 0 {
		f = p
		n = d
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(p+o-8)))
	if g == 0 {
		c = d
		goto b
	}
	h = g - 4
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	if q != 0 {
		goto f
	}
g:
	if h == 25542640 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn1062(m, h)
	b = m.M
	a = m.StepsLeft
	c = d
	goto b
a:
	m.StepsLeft = a
	return
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	if w != 0 {
		goto h
	}
i:
	if e == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	i = q << 6
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + g
	*(*int32)(unsafe.Add(b, uint32(j+-64))) = 25837860
	z = int32(*(*uint8)(unsafe.Add(b, uint32(j-60))))
	if z&4 == 0 {
		goto c
	}
	r = j - 48
	A = *(*int32)(unsafe.Add(b, uint32(r)))
	s = A - 4
	B = *(*int32)(unsafe.Add(b, uint32(s)))
	t = B - 1
	*(*int32)(unsafe.Add(b, uint32(s))) = t
	if t != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(r)))
	u = C - 4
	if u == 25542640 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1062(m, u)
	b = m.M
	a = m.StepsLeft
c:
	v = i + -64
	if v != 0 {
		i = v
		goto j
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn8591(m, w)
	b = m.M
	a = m.StepsLeft
	goto i
}
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, s, t, u, v, h, w, x, i, j, y, z, k, A, B int32
	var c, l, d, C, n, D, E, o, F, p, G, q, r, e int32
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+249)) = uint8(f)
	m.StepsLeft = b - 1
	g = Fn9003(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < s {
		e = f
		goto a
	}
	if l1 != 3 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if base.B2i32(u != v)|base.B2i32(g < h) != 0 {
		i = h
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+249)) = uint8(w)
	m.StepsLeft = b - 1
	x = Fn9003(m, l0, 3, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return x
a:
	m.StepsLeft = b
	return e
b:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+248)))
	if j != base.B2i32(i <= g) {
		goto d
	}
	c = g
	l = j
e:
	if l&255 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if d != C {
		goto g
	}
	switch l1 - 4 {
	case 0:
		goto h
	default:
		e = c
		goto a
	case 2:
		goto i
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	i = t
	goto b
d:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+249)) = uint8(y)
	m.StepsLeft = b - 1
	z = Fn9003(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < A {
		e = k
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+248)))
	c = z
	l = B
	goto e
f:
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b
	return c
h:
	e = c + 14
	goto a
i:
	if 0 < d {
		goto j
	}
	o = 0 - d
	F = base.I32_div_u_s(o, int32(400))
	p = -1
	G = base.I32_div_u_s(o, int32(100))
	q = F ^ p
	r = G ^ p
k:
	m.StepsLeft = b
	return r + c - q - 2
j:
	n = d - 1
	D = base.I32_div_u_s(n, int32(400))
	E = base.I32_div_u_s(n, int32(100))
	q = D
	r = E
	goto k
}
func Fn9498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, j, b, p, q, g, r, s, t, u, k, v, l, w, c, x int32
	var y, n, h, z, f, i, A, o, B int32
	e = l2
	j = l3
	if uint32(e) < 65536 {
		goto d
	}
	b = 2
e:
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g = q - b
	if g < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = r + b
	c = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n != 0 {
		goto f
	}
	h = l0 + 84
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto h
	}
	f = l0 + 4
i:
	if uint32(e) <= 65535 {
		goto j
	}
	i = 1
	A = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f+c<<(uint(i)%32)))) = uint16(A)
	o = c + i
	B = e&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(f+o<<(uint(i)%32)))) = uint16(B)
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(j)
k:
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(j)
a:
	m.StepsLeft = d
	return b
d:
	b = 1
	goto e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != s {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 0 {
		goto m
	}
	k = 40
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l = v + l1
	if !(k-l < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		c = l
		goto c
	}
l:
	m.StepsLeft = d - 1
	w = Fn9499(m, l0, l1, b, l4)
	a = m.M
	d = m.StepsLeft
	c = w
	goto c
m:
	k = t
	goto n
f:
	h = y
	goto g
h:
	f = z
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f+c<<1))) = uint16(e)
	goto k
}
func Fn9515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, i, r, d, s, e, j, k, l, f, c, t, n, u, v, g int32
	var o, w, x, y, z, A, B, C, D, E, F int32
	var h, p, G int64
	var H float64
	if l0 != l1 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
		if q == 1 {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			if i != 25542640 {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			r = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(r)
		} else {
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
		*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(d)
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
		if s == 1 {
			e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			if e != 0 {
				j = 1
				p = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(e)
				k = base.I32_wrap_i64(p)
				if uint32(j|e) < 65536 {
					f = k
				} else {
					if base.I32_wrap_i64(int64(uint64(p)>>32)) != 0 {
						l = -1
					} else {
						l = k
					}
					f = l
				}
				m.StepsLeft = b - 1
				c = Fn1061(m, f)
				a = m.M
				b = m.StepsLeft
				if c == 0 {
				} else {
					t = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
					n = 0
					if base.B2i32(t&3 == n)|base.B2i32(f == n) != 0 {
					} else {
						base.MemoryFill(m, c, int32(0), f)
					}
				}
				u = 1
				*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(u)
				*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
				*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
				v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				g = v
				o = c
			} else {
				g = d
				o = 0
			}
			if g == 0 {
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
				base.MemoryCopy(m, o, w, g)
			}
		} else {
			G = *(*int64)(unsafe.Add(a, uint32(l1)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = G
		}
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(x)
		y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
		z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
		A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
		B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(C)
		H = *(*float64)(unsafe.Add(a, uint32(l1)+24))
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = H
		D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(E)
		F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn9550(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, j, e, c, f, k, l, g, n, o, A, h, p, B, i, q int32
	var C, r, D, E, s, F, t, G, u, d, H, v, I, J, w, K int32
	var x, L, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25882588
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if z == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		if j == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = l0 + 336
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)+52))
		k = 0
		if base.B2i32(f == k)|base.B2i32(f == 25542640) == k {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		l = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < l {
			g = 0
			n = l
			o = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				A = *(*int32)(unsafe.Add(a, uint32(c)+8))
				h = *(*int32)(unsafe.Add(a, uint32(A+g)))
				p = 0
				if base.B2i32(h == p)|base.B2i32(h == 25542640) == p {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
					B = *(*int32)(unsafe.Add(a, uint32(c)+4))
					i = B
				} else {
					i = n
				}
				q = o + 1
				if q < i {
					g = g + 4
					n = i
					o = q
					continue
				}
				break
				break
			}
		} else {
		}
		C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if C == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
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
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 25886640
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+248)))
	if D&4 == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+260))
		s = E - 4
		F = *(*int32)(unsafe.Add(a, uint32(s)))
		t = F - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+260))
			u = G - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 25887160
	d = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if d == 0 {
	} else {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if H == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25837860
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if I&4 == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		w = J - 4
		K = *(*int32)(unsafe.Add(a, uint32(w)))
		x = K - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			y = L - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9551(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, j, e, c, f, k, l, g, n, o, A, h, p, B, i, q int32
	var C, r, D, E, s, F, t, G, u, d, H, v, I, J, w, K int32
	var x, L, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25882588
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if z == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		if j == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = l0 + 336
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)+52))
		k = 0
		if base.B2i32(f == k)|base.B2i32(f == 25542640) == k {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		l = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < l {
			g = 0
			n = l
			o = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				A = *(*int32)(unsafe.Add(a, uint32(c)+8))
				h = *(*int32)(unsafe.Add(a, uint32(A+g)))
				p = 0
				if base.B2i32(h == p)|base.B2i32(h == 25542640) == p {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
					B = *(*int32)(unsafe.Add(a, uint32(c)+4))
					i = B
				} else {
					i = n
				}
				q = o + 1
				if q < i {
					g = g + 4
					n = i
					o = q
					continue
				}
				break
				break
			}
		} else {
		}
		C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if C == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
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
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 25886640
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+248)))
	if D&4 == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+260))
		s = E - 4
		F = *(*int32)(unsafe.Add(a, uint32(s)))
		t = F - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+260))
			u = G - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 25887160
	d = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if d == 0 {
	} else {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if H == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25837860
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if I&4 == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		w = J - 4
		K = *(*int32)(unsafe.Add(a, uint32(w)))
		x = K - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			y = L - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn9568(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aA, aB, D, aC, aD, aE, aF, aG, aH, o, aI, aJ, E, aK, F int32
	var G, aL, aM, aN, aO, aP, aQ, H, aR, I, aS, aT, aU, aV, aW, J int32
	var K, L, p, q, N, O, aX, P, aY, Q, R, S, aZ, f, T, U int32
	var r, V, i, a0, j, a1, a2, a3, s, t, W, X, u, Y, Z, a4 int32
	var aa, ab, ac, k, ad, a5, v, g, e, w, c, a6, x, h, ae, a7 int32
	var af, a8, a9, y, ba, bb, bc, bd, be, ag, ah, bf, bg, bh, bi, ai int32
	var bj, bk, bl, bm, aj, bn, bo, bp, bq, br, bs, z, bt, bu, ak, bv int32
	var al, am, bw, bx, by, bz, bA, bB, an, bC, ao, bD, bE, bF, bG, bH int32
	var ap, aq, ar, A, B, as, at, bI, au, bJ, av, aw, ax int32
	var l, ay, C, n, az int64
	_, _ = ba, bd
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	if l1 < 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
h:
	l = l1
	o = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto j
	}
	ay = base.I64_div_s(l, int64(10))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	aJ = Fn8438(m, l0, aI+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto k
	}
l:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aP <= 0 {
		l = ay
		o = o - 1
		goto i
	}
c:
	if uint64(l1) < 1001 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aZ {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f <= 0 {
		k = d
		goto d
	}
	T = f & 3
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4 <= uint32(f) {
		goto m
	}
	W = d
	X = d
n:
	u = W + U
	Y = X
	Z = T
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aa = Y + base.B2i32(a4 == 48)
	ab = 1
	ac = Z - ab
	if ac != 0 {
		u = u + ab
		Y = aa
		Z = ac
		goto o
	}
	k = aa
d:
	if k != f-1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a5 != 49 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(v)
	g = 8521425
	e = 2
	w = m.G0
	c = w + -64
	m.G0 = c
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < a6 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = x + h
	if ae == g {
		goto p
	}
	if base.B2i32(uint32(g) < uint32(x))|base.B2i32(uint32(ae) <= uint32(g)) != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e < a9-h {
		goto e
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + -47
	m.StepsLeft = b - 1
	ba = Fn8440(m, w+-56, g, e, l2)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	bd = Fn8440(m, l0, bb, bc, l2)
	a = m.M
	b = m.StepsLeft
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if be == y {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c - -64
	C = base.I64_extend_i32_s(k)
	if C < 0 {
		goto q
	}
	if C == 0 {
		goto r
	}
s:
	n = C
	z = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto u
	}
	az = base.I64_div_s(n, int64(10))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bu = Fn8438(m, l0, bt+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto v
	}
w:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA <= 0 {
		n = az
		z = z - 1
		goto t
	}
a:
	m.StepsLeft = b
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = o + J
	L = J - 1
	if L <= K {
		goto c
	}
	p = K
	q = L
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = N + p
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = N + q
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	Q = 1
	R = p + Q
	S = q - Q
	if R < S {
		p = R
		q = S
		goto x
	}
	goto c
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = 0
	m.StepsLeft = b - 1
	aR = Fn8438(m, l0, aQ+2, H, l2)
	a = m.M
	b = m.StepsLeft
	if aR == H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = I + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = 48
	*(*uint8)(unsafe.Add(a, uint32(I+aS))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+aV))) = uint8(aW)
	goto c
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	aB = Fn8438(m, l0, aA+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto y
	}
z:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aH <= 0 {
		goto h
	}
	goto c
y:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = 45
	*(*uint8)(unsafe.Add(a, uint32(D+aC))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+aF))) = uint8(aG)
	goto z
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = base.I32_wrap_i64(l - ay*10)
	G = F >> 31
	aL = F ^ G - G + 48
	*(*uint8)(unsafe.Add(a, uint32(E+aK))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+aN))) = uint8(aO)
	goto l
m:
	r = d
	V = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = r + U
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = 48
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	s = V + base.B2i32(a0 == j) + base.B2i32(a1 == j) + base.B2i32(a2 == j) + base.B2i32(a3 == j)
	t = r + 4
	if f&2147483644 != t {
		r = t
		V = s
		goto A
	}
	if T == 0 {
		k = s
		goto d
	}
	W = t
	X = s
	goto n
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(a7-h <= e) {
		af = e + h
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = af
		a8 = 0
		*(*uint8)(unsafe.Add(a, uint32(af+x))) = uint8(a8)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto b
e:
	ah = 0
	m.StepsLeft = b - 1
	bf = Fn8438(m, l0, h+3, ah, l2)
	a = m.M
	b = m.StepsLeft
	if bf == ah {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, bg+bh, g, e)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = bi + e
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ai
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+ai))) = uint8(bk)
	goto b
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = z + ap
	ar = ap - 1
	if ar <= aq {
		goto a
	}
	A = aq
	B = ar
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = as + A
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = as + B
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bI)
	av = 1
	aw = A + av
	ax = B - av
	if aw < ax {
		A = aw
		B = ax
		goto B
	}
	goto a
r:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = 0
	m.StepsLeft = b - 1
	bC = Fn8438(m, l0, bB+2, an, l2)
	a = m.M
	b = m.StepsLeft
	if bC == an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ao + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = 48
	*(*uint8)(unsafe.Add(a, uint32(ao+bD))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+bG))) = uint8(bH)
	goto a
q:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bm = Fn8438(m, l0, bl+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto C
	}
D:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs <= 0 {
		goto s
	}
	goto a
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aj + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = 45
	*(*uint8)(unsafe.Add(a, uint32(aj+bn))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(bp+bq))) = uint8(br)
	goto D
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ak + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = base.I32_wrap_i64(n - az*10)
	am = al >> 31
	bw = al ^ am - am + 48
	*(*uint8)(unsafe.Add(a, uint32(ak+bv))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(bx+by))) = uint8(bz)
	goto w
}
func Fn9599(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, q, c, r, e, i, f, g, j, d, l, h, n, o, s int32
	var t, u, v, w, x, y int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = e + i
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f <= g {
		goto d
	}
	j = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = j << 1
	if d <= f {
		j = d
		goto e
	}
	if j == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		h = l
		goto b
	}
	if c != 25542640 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+60))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, u+v-1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	if i == 0 {
		goto a
	}
	base.MemoryCopy(m, o+(n-f), r, i)
	goto a
d:
	n = g
	o = c
	goto c
b:
	if e != 0 {
		goto i
	}
j:
	if c != 25542640 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	n = d
	o = h
	goto c
f:
	h = 25542640
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	base.MemoryCopy(m, h+(d-e), c+(g-e), e)
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn9728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, i, c, g, n, o, d, p, q, r, f, h, j, s, t, u int32
	var e, k int32
	_ = q
	l = m.G0
	i = 16
	c = l - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = l1 + i
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[130])))
	m.StepsLeft = b - 1
	d = Fn8567(m, g, n, o, c+12, l3)
	a = m.M
	b = m.StepsLeft
	if d == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if d == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 <= f {
		goto e
	}
f:
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	q = Fn8749(m, l0, g, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto g
d:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(r)
	goto a
b:
	if e <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	k = 65512
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	goto a
e:
	if f == -1 {
		goto j
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+f<<1))))
	if t == 0 {
		e = f
		goto b
	}
	goto f
j:
	h = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = h + 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h+d))))
	if s != 0 {
		h = j
		goto k
	}
	e = (j - 2) >> 1
	goto b
h:
	k = e<<5 | 8
	goto i
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, t, J, K, d, b, l, g, n, u, L, v, N, O, o, p int32
	var P, q, w, e, x, y, z, f, A, B, r, C, s, D, E, Q int32
	var R, F, G, S, T, h, i, j, k, H int32
	_ = J
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto b
	}
	t = 0
	m.StepsLeft = c - 1
	J = Fn8750(m, l0+4, l1, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l0 + 72
	m.StepsLeft = c - 1
	Fn9813(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < K {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	n = g >> 5
	if g < 0 {
		goto d
	}
	u = n
e:
	if uint32(u) <= uint32(d) {
		h = g
		i = d
		j = l
		k = n
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g&2 != 0 {
		goto f
	}
	v = L
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+v))))
	if N != 59 {
		h = g
		i = d
		j = l
		k = n
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if o < 0 {
		goto h
	}
	p = o >> 5
i:
	if uint32(p) <= uint32(d) {
		f = 65535
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o&2 != 0 {
		goto j
	}
	q = P
k:
	w = q + d<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if e&63488 != 55296 {
		f = e
		goto a
	}
	if e&1024 == 0 {
		goto l
	}
	if d <= 0 {
		f = e
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if z&64512 != 55296 {
		f = e
		goto a
	}
	f = e + z<<10 - 56613888
a:
	A = f
m:
	if uint32(A) < 65536 {
		goto n
	}
	B = 2
o:
	r = B + d
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = r
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	D = s >> 5
	if s < 0 {
		goto p
	}
	E = D
q:
	if r == E {
		h = s
		i = r
		j = C
		k = D
		goto c
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+404)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l0 + 232
	m.StepsLeft = c - 1
	Fn9813(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < R {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	G = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	T = *(*int32)(unsafe.Add(a, uint32(F)+8))
	h = G
	i = S
	j = T
	k = G >> 5
c:
	if h < 0 {
		goto r
	}
	H = k
s:
	if i == H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65555
b:
	m.StepsLeft = c
	return
d:
	u = l
	goto e
f:
	v = b + 6
	goto g
h:
	p = O
	goto i
j:
	q = b + 6
	goto k
l:
	x = d + 1
	if x == p {
		f = e
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q+x<<1))))
	if y&64512 != 56320 {
		f = e
		goto a
	}
	A = e<<10 + y - 56613888
	goto m
n:
	B = 1
	goto o
p:
	E = C
	goto q
r:
	H = j
	goto s
}
func Fn9988(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, d, q, r, s, t, e, u, f, v, g, w, x, h int32
	var y, i, z, j, A, B, k, C, l, D, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893160
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 25837860
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if s&4 == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		e = t - 4
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		f = u - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+156))
			g = v - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if w&4 == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		h = x - 4
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		i = y - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			j = z - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A&4 == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		k = B - 4
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		l = C - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			n = D - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var t, b, i, u, a, j, v, w, f, x, k, y, z, A, l, g int32
	var e, B, C, n, D, o, p int32
	var h, q, r, s, E int64
	t = m.G0
	b = t - 16
	m.G0 = b
	i = 0
	u = *(*int32)(unsafe.Add(d, uint32(l8)))
	if u <= i {
		if l1 != 0 {
			a = l2
		} else {
			a = 1 - l2
		}
		h = base.I64_extend_i32_s(a) - 1
		q = h * 365
		if 0 < a {
			j = base.I32_wrap_i64(h)
			v = base.I32_div_u_s(j, int32(400))
			w = base.I32_div_u_s(j, int32(100))
			r = base.I64_extend_i32_u(v) + (q + int64(uint64(h)>>2)&1073741823) + 1721423
			s = base.I64_extend_i32_u(w)
		} else {
			f = 0 - a
			x = base.I32_div_u_s(f, int32(400))
			k = -1
			y = base.I32_div_u_s(f, int32(100))
			r = base.I64_extend_i32_s(1721422-int32(uint32(f)>>2)) + base.I64_extend_i32_s(x^k) + q
			s = base.I64_extend_i32_s(y ^ k)
		}
		if a&3 != 0 {
			g = 0
		} else {
			z = base.I32_rem_s(a, int32(100))
			if z != 0 {
				g = 12
			} else {
				A = base.I32_rem_s(a, int32(400))
				if A != 0 {
					l = 0
				} else {
					l = 12
				}
				g = l
			}
		}
		e = 1
		E = int64(*(*int16)(unsafe.Add(d, uint32(g<<(uint(e)%32)+l3<<(uint(e)%32))+uint32(_consts[131]))))
		m.StepsLeft = c - 1
		Fn10018(m, l0, base.F64_add(base.F64_mul(base.F64_convert_i64_s(E+(base.I64_extend_i32_s(l4)+r-s)-2440586), float64(8.64e+07)), base.F64_convert_i32_s(l6)), e, 3, e, b+12, b+8, l8)
		d = m.M
		c = m.StepsLeft
		B = *(*int32)(unsafe.Add(d, uint32(b)+8))
		C = *(*int32)(unsafe.Add(d, uint32(b)+12))
		n = 0
		D = *(*int32)(unsafe.Add(d, uint32(l8)))
		if D <= n {
			o = B + C
		} else {
			o = n
		}
		p = o
	} else {
		p = i
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return p
}
func Fn10029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	a := m.M
	var f, A, B, q, r, j, s, g, k, t, C, D, E, u, l, d int32
	var h, b, v, w, x, i, n, y, F, G, H, z, o, p, I, e int32
	f = 0
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A <= f {
		goto c
	}
d:
	m.StepsLeft = c
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = 0
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(q == r)|base.B2i32(j <= r) != 0 {
		h = j
		b = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if s <= 0 {
		h = j
		b = f
		goto b
	}
	g = 0
	k = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if k < C {
		goto f
	}
	u = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2+g))) = u
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = k + 1
	if s <= d {
		h = l
		b = d
		goto b
	}
	if d < l {
		g = g + 4
		k = d
		goto e
	}
	h = l
	b = d
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v == 0 {
		goto h
	}
	if h <= b {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w <= 0 {
		goto j
	}
	x = 0
	i = x
	n = x
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if n < F {
		goto l
	}
	z = 0
m:
	*(*int32)(unsafe.Add(a, uint32(i+(l2+b<<2)))) = z
	o = n + 1
	p = o + b
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I <= p {
		e = p
		goto a
	}
	if o < w {
		i = i + 4
		n = o
		goto k
	}
	e = p
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D+g)))
	u = E
	goto g
h:
	e = b
	goto a
i:
	e = b
	goto a
j:
	e = b
	goto a
l:
	G = *(*int32)(unsafe.Add(a, uint32(y)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+i)))
	z = H
	goto m
}
func Fn10198(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aV, aW, W, r, e, A, aX, c, aY, X, k, s, B, h, Y, C int32
	var t, Z, aa, ab, ac, D, aZ, a0, a1, ad, ae, af, E, ag, d, ah int32
	var ai, aj, ak, F, al, am, an, ao, G, ap, aq, ar, as, at, H, l int32
	var au, u, a2, a3, av, I, aw, o, i, v, ax, a4, ay, az, p, aA int32
	var aB, aC, j, J, K, L, w, aD, a5, aE, a6, a7, a8, x, aF, aG int32
	var aH, f, q, aI, a9, y, ba, bb, aJ, bc, bd, be, g, N, z, O int32
	var aK, bf, aL, aM, P, n, aN, bg, Q, aO, bh, aP, R, S, T, aQ int32
	var aR, aS, U, aT, V, aU int32
	_ = aY
	aV = *(*int32)(unsafe.Add(b, uint32(l5)))
	if 0 < aV {
		goto e
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	W = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+4)))
	r = base.I32_extend16_s(W)
	if r < 0 {
		goto q
	}
	e = r >> 5
r:
	A = W & 1
	if A != 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if r&2 != 0 {
		goto s
	}
	c = aX
t:
	aY = 25896340
	X = 2
	if base.B2i32(c == 0)|base.B2i32(e < -1) != 0 {
		goto a
	}
	if e&X < 0 {
		goto u
	}
	d = int32(*(*uint16)(unsafe.Add(b, _consts[132])))
	if base.B2i32(d&-2048 == 55296)|1 == 0 {
		goto v
	}
	p = 4
	if e < 0 {
		goto w
	}
	if e < X {
		goto a
	}
	aG = e << 1
	if aG == 2 {
		goto a
	}
	aH = c + aG
	f = c
	q = c + p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = f + 2
	a9 = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if a9 != d {
		goto f
	}
	y = 2
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(f+y))))
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(y)+uint32(_consts[132]))))
	if ba != bb {
		goto f
	}
	aJ = y + 2
	if p != aJ {
		y = aJ
		goto y
	}
	if base.B2i32(d&64512 != 56320)|base.B2i32(c == f) == 0 {
		goto z
	}
A:
	if q == aH {
		g = f
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(q-2))))
	if bd&-1024 != 55296 {
		g = f
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if be&64512 != 56320 {
		g = f
		goto b
	}
f:
	if aI != aH-p+2 {
		f = aI
		q = q + 2
		goto x
	}
a:
	g = 0
b:
	z = g
l:
	if base.B2i32(z == 0)|base.B2i32(c != z) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return l3
m:
	m.StepsLeft = a - 1
	Fn10194(m, l0, l1, n, l3, l5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l3
e:
	m.StepsLeft = a
	return l3
q:
	e = aW
	goto r
k:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if O == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(b, uint32(O)))
	if aK != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	goto e
s:
	c = l2 + 6
	goto t
g:
	z = N
	goto l
u:
	k = int32(*(*uint16)(unsafe.Add(b, _consts[132])))
	if k == 0 {
		N = c
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	B = int32(*(*uint16)(unsafe.Add(b, _consts[133])))
	if B|base.B2i32(k&63488 == 55296) == 0 {
		goto D
	}
	if s&65535 == 0 {
		goto a
	}
	h = c
	Y = s
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = h + 2
	if Y&65535 != k {
		goto h
	}
	if B != 0 {
		goto F
	}
	D = C
G:
	if base.B2i32(k&64512 != 56320)|base.B2i32(c == h) == 0 {
		goto H
	}
I:
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(D-2))))
	if a0&64512 != 55296 {
		g = h
		goto b
	}
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if a1&64512 != 56320 {
		g = h
		goto b
	}
h:
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	if ad != 0 {
		h = C
		Y = ad
		goto E
	}
	goto a
J:
	ae = c
	af = s
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af&65535 == 0 {
		goto a
	}
	E = ae + 2
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if ag != k {
		ae = E
		af = ag
		goto K
	}
	g = E
	goto b
D:
	if s&65535 != k {
		goto J
	}
	N = c
	goto g
F:
	t = 2
	Z = B
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(h+t))))
	if aa == 0 {
		goto a
	}
	if aa != Z&65535 {
		goto h
	}
	ab = t + 2
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(t)+uint32(_consts[133]))))
	if ac != 0 {
		t = ab
		Z = ac
		goto L
	}
	D = h + ab
	goto G
H:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(h-2))))
	if aZ&64512 == 55296 {
		goto h
	}
	goto I
v:
	if e < 0 {
		goto M
	}
	if e == 0 {
		goto a
	}
	v = c
	ax = e << 1
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if d == a4 {
		N = v
		goto g
	}
	ay = 2
	az = ax - ay
	if az != 0 {
		v = v + ay
		ax = az
		goto N
	}
	goto a
M:
	if d&63488 != 55296 {
		goto O
	}
	am = 0
	if c == am {
		i = am
		goto c
	}
	an = 0
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ao == an {
		i = an
		goto c
	}
	G = c + 2
	if ao == d {
		goto P
	}
	ar = 0
	as = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if as == ar {
		i = ar
		goto c
	}
	at = as
	H = d & 56320
Q:
	l = c
	au = at
	u = G
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au != d {
		goto n
	}
	if H == 55296 {
		goto S
	}
	if H != 56320 {
		i = u
		goto c
	}
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if a2&64512 == 55296 {
		goto n
	}
	i = u
c:
	z = i
	goto l
d:
	i = o
	goto c
O:
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ah == d {
		o = c
		goto d
	}
	ai = c
	aj = ah
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 0
	if aj == ak {
		i = ak
		goto c
	}
	F = ai + 2
	al = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	if al != d {
		ai = F
		aj = al
		goto T
	}
	o = F
	goto d
P:
	ap = 55296
	if d&56320 != ap {
		o = c
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if aq&64512 == 56320 {
		at = aq
		H = ap
		goto Q
	}
	o = c
	goto d
U:
	i = 0
	goto c
o:
	aw = 2
	if I != 0 {
		l = l + aw
		au = I
		u = u + aw
		goto R
	}
	goto U
S:
	av = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	if av&64512 == 56320 {
		I = av
		goto o
	}
	o = l + 2
	goto d
n:
	a3 = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	I = a3
	goto o
w:
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if aA == 0 {
		goto a
	}
	aB = c + p
	aC = aA
	j = c
	J = c + 2
	K = aB
	L = aB - 2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aC&65535 != d {
		goto i
	}
	w = 2
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(j+w))))
	if aD == 0 {
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(w)+uint32(_consts[132]))))
	if aD != a5 {
		goto i
	}
	aE = w + 2
	if p != aE {
		w = aE
		goto W
	}
	if base.B2i32(c == j)|base.B2i32(d&64512 != 56320) == 0 {
		goto X
	}
Y:
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if a7&64512 != 55296 {
		g = j
		goto b
	}
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if a8&64512 != 56320 {
		g = j
		goto b
	}
i:
	x = 2
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(J))))
	if aF != 0 {
		aC = aF
		j = j + x
		J = J + x
		K = K + x
		L = L + x
		goto V
	}
	goto a
X:
	a6 = int32(*(*uint16)(unsafe.Add(b, uint32(j-2))))
	if a6&64512 == 55296 {
		goto i
	}
	goto Y
z:
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if bc&64512 == 55296 {
		goto f
	}
	goto A
B:
	bf = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if r&2 != 0 {
		goto Z
	}
	aL = bf
aa:
	aM = e << 1
	P = O + 4
	n = aK
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(n)+8)))
	if aN&1 != 0 {
		goto ac
	}
	if A != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(b, uint32(n)+12))
	Q = base.I32_extend16_s(aN)
	if Q < 0 {
		goto ad
	}
	aO = Q >> 5
ae:
	if aO != e {
		goto j
	}
	bh = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if Q&2 != 0 {
		goto af
	}
	aP = bh
ag:
	R = 0
	if aM == R {
		V = R
		goto p
	}
	S = aP
	T = aL
	aQ = aM
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aR == aS {
		goto ai
	}
	V = aR - aS
p:
	if V == 0 {
		goto m
	}
j:
	aU = *(*int32)(unsafe.Add(b, uint32(P)))
	if aU != 0 {
		P = P + 4
		n = aU
		goto ab
	}
	goto C
Z:
	aL = l2 + 6
	goto aa
ac:
	if A == 0 {
		goto j
	}
	goto m
ad:
	aO = bg
	goto ae
af:
	aP = n + 10
	goto ag
ai:
	U = 1
	aT = aQ - U
	if aT != 0 {
		S = S + U
		T = T + U
		aQ = aT
		goto ah
	}
	V = R
	goto p
}
func Fn10199(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aV, aW, W, r, e, A, aX, c, aY, X, k, s, B, h, Y, C int32
	var t, Z, aa, ab, ac, D, aZ, a0, a1, ad, ae, af, E, ag, d, ah int32
	var ai, aj, ak, F, al, am, an, ao, G, ap, aq, ar, as, at, H, l int32
	var au, u, a2, a3, av, I, aw, o, i, v, ax, a4, ay, az, p, aA int32
	var aB, aC, j, J, K, L, w, aD, a5, aE, a6, a7, a8, x, aF, aG int32
	var aH, f, q, aI, a9, y, ba, bb, aJ, bc, bd, be, g, N, z, O int32
	var aK, bf, aL, aM, P, n, aN, bg, Q, aO, bh, aP, R, S, T, aQ int32
	var aR, aS, U, aT, V, aU int32
	_ = aY
	aV = *(*int32)(unsafe.Add(b, uint32(l5)))
	if 0 < aV {
		goto e
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	W = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+4)))
	r = base.I32_extend16_s(W)
	if r < 0 {
		goto q
	}
	e = r >> 5
r:
	A = W & 1
	if A != 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if r&2 != 0 {
		goto s
	}
	c = aX
t:
	aY = 25896340
	X = 2
	if base.B2i32(c == 0)|base.B2i32(e < -1) != 0 {
		goto a
	}
	if e&X < 0 {
		goto u
	}
	d = int32(*(*uint16)(unsafe.Add(b, _consts[132])))
	if base.B2i32(d&-2048 == 55296)|1 == 0 {
		goto v
	}
	p = 4
	if e < 0 {
		goto w
	}
	if e < X {
		goto a
	}
	aG = e << 1
	if aG == 2 {
		goto a
	}
	aH = c + aG
	f = c
	q = c + p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = f + 2
	a9 = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if a9 != d {
		goto f
	}
	y = 2
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(f+y))))
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(y)+uint32(_consts[132]))))
	if ba != bb {
		goto f
	}
	aJ = y + 2
	if p != aJ {
		y = aJ
		goto y
	}
	if base.B2i32(d&64512 != 56320)|base.B2i32(c == f) == 0 {
		goto z
	}
A:
	if q == aH {
		g = f
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(q-2))))
	if bd&-1024 != 55296 {
		g = f
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if be&64512 != 56320 {
		g = f
		goto b
	}
f:
	if aI != aH-p+2 {
		f = aI
		q = q + 2
		goto x
	}
a:
	g = 0
b:
	z = g
l:
	if base.B2i32(z == 0)|base.B2i32(c != z) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return l3
m:
	m.StepsLeft = a - 1
	Fn10196(m, l0, l1, n, l3, l5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l3
e:
	m.StepsLeft = a
	return l3
q:
	e = aW
	goto r
k:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if O == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(b, uint32(O)))
	if aK != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	goto e
s:
	c = l2 + 6
	goto t
g:
	z = N
	goto l
u:
	k = int32(*(*uint16)(unsafe.Add(b, _consts[132])))
	if k == 0 {
		N = c
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	B = int32(*(*uint16)(unsafe.Add(b, _consts[133])))
	if B|base.B2i32(k&63488 == 55296) == 0 {
		goto D
	}
	if s&65535 == 0 {
		goto a
	}
	h = c
	Y = s
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = h + 2
	if Y&65535 != k {
		goto h
	}
	if B != 0 {
		goto F
	}
	D = C
G:
	if base.B2i32(k&64512 != 56320)|base.B2i32(c == h) == 0 {
		goto H
	}
I:
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(D-2))))
	if a0&64512 != 55296 {
		g = h
		goto b
	}
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if a1&64512 != 56320 {
		g = h
		goto b
	}
h:
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	if ad != 0 {
		h = C
		Y = ad
		goto E
	}
	goto a
J:
	ae = c
	af = s
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af&65535 == 0 {
		goto a
	}
	E = ae + 2
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if ag != k {
		ae = E
		af = ag
		goto K
	}
	g = E
	goto b
D:
	if s&65535 != k {
		goto J
	}
	N = c
	goto g
F:
	t = 2
	Z = B
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(h+t))))
	if aa == 0 {
		goto a
	}
	if aa != Z&65535 {
		goto h
	}
	ab = t + 2
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(t)+uint32(_consts[133]))))
	if ac != 0 {
		t = ab
		Z = ac
		goto L
	}
	D = h + ab
	goto G
H:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(h-2))))
	if aZ&64512 == 55296 {
		goto h
	}
	goto I
v:
	if e < 0 {
		goto M
	}
	if e == 0 {
		goto a
	}
	v = c
	ax = e << 1
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if d == a4 {
		N = v
		goto g
	}
	ay = 2
	az = ax - ay
	if az != 0 {
		v = v + ay
		ax = az
		goto N
	}
	goto a
M:
	if d&63488 != 55296 {
		goto O
	}
	am = 0
	if c == am {
		i = am
		goto c
	}
	an = 0
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ao == an {
		i = an
		goto c
	}
	G = c + 2
	if ao == d {
		goto P
	}
	ar = 0
	as = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if as == ar {
		i = ar
		goto c
	}
	at = as
	H = d & 56320
Q:
	l = c
	au = at
	u = G
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au != d {
		goto n
	}
	if H == 55296 {
		goto S
	}
	if H != 56320 {
		i = u
		goto c
	}
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if a2&64512 == 55296 {
		goto n
	}
	i = u
c:
	z = i
	goto l
d:
	i = o
	goto c
O:
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ah == d {
		o = c
		goto d
	}
	ai = c
	aj = ah
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 0
	if aj == ak {
		i = ak
		goto c
	}
	F = ai + 2
	al = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	if al != d {
		ai = F
		aj = al
		goto T
	}
	o = F
	goto d
P:
	ap = 55296
	if d&56320 != ap {
		o = c
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if aq&64512 == 56320 {
		at = aq
		H = ap
		goto Q
	}
	o = c
	goto d
U:
	i = 0
	goto c
o:
	aw = 2
	if I != 0 {
		l = l + aw
		au = I
		u = u + aw
		goto R
	}
	goto U
S:
	av = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	if av&64512 == 56320 {
		I = av
		goto o
	}
	o = l + 2
	goto d
n:
	a3 = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	I = a3
	goto o
w:
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if aA == 0 {
		goto a
	}
	aB = c + p
	aC = aA
	j = c
	J = c + 2
	K = aB
	L = aB - 2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aC&65535 != d {
		goto i
	}
	w = 2
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(j+w))))
	if aD == 0 {
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(w)+uint32(_consts[132]))))
	if aD != a5 {
		goto i
	}
	aE = w + 2
	if p != aE {
		w = aE
		goto W
	}
	if base.B2i32(c == j)|base.B2i32(d&64512 != 56320) == 0 {
		goto X
	}
Y:
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if a7&64512 != 55296 {
		g = j
		goto b
	}
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if a8&64512 != 56320 {
		g = j
		goto b
	}
i:
	x = 2
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(J))))
	if aF != 0 {
		aC = aF
		j = j + x
		J = J + x
		K = K + x
		L = L + x
		goto V
	}
	goto a
X:
	a6 = int32(*(*uint16)(unsafe.Add(b, uint32(j-2))))
	if a6&64512 == 55296 {
		goto i
	}
	goto Y
z:
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if bc&64512 == 55296 {
		goto f
	}
	goto A
B:
	bf = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if r&2 != 0 {
		goto Z
	}
	aL = bf
aa:
	aM = e << 1
	P = O + 4
	n = aK
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(n)+8)))
	if aN&1 != 0 {
		goto ac
	}
	if A != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(b, uint32(n)+12))
	Q = base.I32_extend16_s(aN)
	if Q < 0 {
		goto ad
	}
	aO = Q >> 5
ae:
	if aO != e {
		goto j
	}
	bh = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if Q&2 != 0 {
		goto af
	}
	aP = bh
ag:
	R = 0
	if aM == R {
		V = R
		goto p
	}
	S = aP
	T = aL
	aQ = aM
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aR == aS {
		goto ai
	}
	V = aR - aS
p:
	if V == 0 {
		goto m
	}
j:
	aU = *(*int32)(unsafe.Add(b, uint32(P)))
	if aU != 0 {
		P = P + 4
		n = aU
		goto ab
	}
	goto C
Z:
	aL = l2 + 6
	goto aa
ac:
	if A == 0 {
		goto j
	}
	goto m
ad:
	aO = bg
	goto ae
af:
	aP = n + 10
	goto ag
ai:
	U = 1
	aT = aQ - U
	if aT != 0 {
		S = S + U
		T = T + U
		aQ = aT
		goto ah
	}
	V = R
	goto p
}
func Fn10290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ah, E, ai, aj, ak, al, am, F, an, ao, G, H, l, ap, aq int32
	var I, J, n, r, K, L, s, t, u, o, N, v, w, O, e, d int32
	var h, ar, as, P, at, Q, au, x, y, av, z, R, aw, S, ax, T int32
	var ay, A, az, B, aA, U, aB, V, p, W, j, aC, k, aD, X, aE int32
	var aF, Y, aG, aH, Z, aI, aJ, aa, aK, aL, ab, c, f, q, ac, ad int32
	var aM, aN, aO, C, D, ae, af, ag, aP, aQ, aR, g int32
	i = 0
	if l0 == l1 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah-E)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak-E)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if aj != am {
		g = i
		goto b
	}
	F = 8637602
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	switch an {
	case 0:
		l = F
		goto d
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
k:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return g
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(r == 0)|base.B2i32(r != K) != 0 {
		v = r
		w = K
		goto f
	}
	L = 1
	s = l + L
	t = n + L
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if o == 0 {
		v = o
		w = u
		goto f
	}
	N = 1
	if o == u {
		s = s + N
		t = t + N
		goto l
	}
	v = o
	w = u
f:
	if v-w != 0 {
		g = i
		goto b
	}
	O = 112
	e = l0 + O
	d = l1 + O
	h = 0
	if e == d {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar != as {
		c = h
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if P&1 != 0 {
		goto n
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if Q&1 != 0 {
		c = h
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = base.I32_extend16_s(P)
	if x < 0 {
		goto o
	}
	y = x >> 5
p:
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = base.I32_extend16_s(Q)
	if z < 0 {
		goto q
	}
	R = z >> 5
r:
	if y != R {
		c = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x&2 != 0 {
		goto s
	}
	S = aw
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z&2 != 0 {
		goto u
	}
	T = ax
v:
	m.StepsLeft = b - 1
	ay = Fn1011(m, S, T, y<<1)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		c = h
		goto a
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(e)+80))
	az = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if A != az {
		c = h
		goto a
	}
	B = 1
	if A <= 0 {
		c = B
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+72))
	U = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+72))
	V = *(*int32)(unsafe.Add(a, uint32(aB)))
	if U == V {
		c = B
		goto a
	}
	p = 0
	W = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = p + U
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	k = p + V
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if aC != aD {
		goto y
	}
	X = 4
	aE = *(*int32)(unsafe.Add(a, uint32(j+X)))
	aF = *(*int32)(unsafe.Add(a, uint32(k+X)))
	if aE != aF {
		goto z
	}
	Y = 8
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(j+Y))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k+Y))))
	if aG != aH {
		goto A
	}
	Z = 10
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(j+Z))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(k+Z))))
	if aI != aJ {
		goto B
	}
	aa = 12
	aK = *(*int32)(unsafe.Add(a, uint32(j+aa)))
	aL = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	if aK != aL {
		goto C
	}
	ab = W - 1
	if ab != 0 {
		p = p + 16
		W = ab
		goto x
	}
	c = B
a:
	f = c
c:
	if f == 0 {
		g = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if base.B2i32(q == ac) == base.B2i32(ad != ac) {
		g = i
		goto b
	}
	if q != 0 {
		goto D
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	D = 0
	ae = base.B2i32(C == D)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	ag = base.B2i32(af == D)
	if ae|ag != 0 {
		g = base.B2i32(ae^ag == D)
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, C, af)
	a = m.M
	b = m.StepsLeft
	g = aR
	goto b
E:
	n = l0 + 95
	goto e
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	switch ap {
	case 0:
		n = F
		goto e
	case 1:
		goto E
	case 2:
		goto F
	default:
		goto k
	}
i:
	l = l1 + 95
	goto d
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if G != 0 {
		goto G
	}
	H = 8637602
H:
	l = H
	goto d
G:
	H = G
	goto H
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if I != 0 {
		goto I
	}
	J = 8637602
J:
	n = J
	goto e
I:
	J = I
	goto J
m:
	f = 1
	goto c
n:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if at&1 != 0 {
		goto w
	}
	c = h
	goto a
o:
	y = au
	goto p
q:
	R = av
	goto r
s:
	S = l0 + 126
	goto t
u:
	T = l1 + 126
	goto v
y:
	f = 0
	goto c
z:
	f = 0
	goto c
A:
	f = 0
	goto c
B:
	f = 0
	goto c
C:
	f = 0
	goto c
D:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, q, ad)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		g = i
		goto b
	}
	goto g
	goto g
}
func Fn10530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, F, d, t, f, k, u, v, l, w, n, G, x, e, y, g int32
	var z, A, H, I, c, o, p, B, q, r, h, C, s, J, K, i int32
	var D, E, L, N int32
	j = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	if l1 < j {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	f = j
	k = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto f
	}
	l = 0
g:
	w = l
	n = t + 16 + l<<4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	x = 1
	e = w + x
	switch G - x {
	case 0:
		goto a
	default:
		w = e
		n = n + 16
		goto h
	case 4:
		goto i
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
a:
	if l2 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	g = d + 16
	m.StepsLeft = b - 1
	Fn10525(m, l0, e, l2, g)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if z == y {
		goto k
	}
	D = z
l:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	E = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	m.StepsLeft = b - 1
	Fn8594(m, d+28, D, d+12, d+8, 0, d+16)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(t+f<<4)+12))
	if f < u {
		goto m
	}
	v = f
n:
	l = v
	goto g
m:
	v = u
	goto n
i:
	if e-1 < -1 {
		goto a
	}
	if l1 != k {
		f = e
		k = k + 1
		goto e
	}
	goto j
k:
	A = 0
	H = 4
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I <= A {
		goto o
	}
p:
	i = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = i
	D = i
	goto l
o:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	o = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	p = o * 12
	if p == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto s
	}
	r = q
t:
	h = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	C = h + 12
	if uint32(C) < uint32(p+r) {
		h = C
		goto u
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(o), float32(0.5)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if s < K {
		goto d
	}
	i = c
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	i = 0
	goto c
d:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto d
r:
	B = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	r = B
	goto t
}
func Fn10540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, g, s, t, u, d, v, h, w, e, x, i, y int32
	var z, A, B, C, f, j, k, D, l, E, n, F, o int32
	_, _ = u, A
	p = m.G0
	b = p - 80
	m.G0 = b
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25872676
		g = 0
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(s)+20))
		m.StepsLeft = c - 1
		u = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, b, b - -64, l3)
		a = m.M
		c = m.StepsLeft
		d = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
		v = *(*int32)(unsafe.Add(a, uint32(l3)))
		if v <= g {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			if d&17 != 0 {
				e = 0
			} else {
				if d&2 != 0 {
					e = b + 6
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(b)+16))
					e = w
				}
			}
			x = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if d < 0 {
				i = x
			} else {
				i = d >> 5
			}
			y = *(*int32)(unsafe.Add(a, uint32(h)))
			z = *(*int32)(unsafe.Add(a, uint32(y)+20))
			m.StepsLeft = c - 1
			A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, h, e, i)
			a = m.M
			c = m.StepsLeft
			B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			C = *(*int32)(unsafe.Add(a, uint32(b)+8))
			f = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
			if f < 0 {
				j = C
			} else {
				j = f >> 5
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + j
			k = f
		} else {
			k = d
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
		if k&4 == 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(b)+16))
			l = D - 4
			E = *(*int32)(unsafe.Add(a, uint32(l)))
			n = E - 1
			*(*int32)(unsafe.Add(a, uint32(l))) = n
			if n != 0 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(b)+16))
				o = F - 4
				if o == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, o)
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
func Fn10543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, d, v, f, i, h, g, j, w, k, x, l int32
	var y, n, z, o, p, q, e int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
		e = 0
	} else {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4294967296
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25808856
		t = *(*int32)(unsafe.Add(a, uint32(l0)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+92))
		m.StepsLeft = b - 1
		d = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c+4, l2)
		a = m.M
		b = m.StepsLeft
		v = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if v != 0 {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = 6
			f = 0
			if d == f {
				e = f
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(d-4)))
				if i != 0 {
					h = i * 96
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						g = d + h
						j = g - 96
						*(*int32)(unsafe.Add(a, uint32(j))) = 25872580
						m.StepsLeft = b - 1
						Fn9332(m, j)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(g-68))) = 25837860
						w = int32(*(*uint8)(unsafe.Add(a, uint32(g+-64))))
						if w&4 == 0 {
						} else {
							k = g - 52
							x = *(*int32)(unsafe.Add(a, uint32(k)))
							l = x - 4
							y = *(*int32)(unsafe.Add(a, uint32(l)))
							n = y - 1
							*(*int32)(unsafe.Add(a, uint32(l))) = n
							if n != 0 {
							} else {
								z = *(*int32)(unsafe.Add(a, uint32(k)))
								o = z - 4
								if o == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, o)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						p = h - 96
						if p != 0 {
							h = p
							continue
						}
						break
						break
					}
				} else {
				}
				q = d - 8
				if q == 25542640 {
					e = f
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
					e = f
				}
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn10579(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, f, o, p, q, r, s, t, u, v, w, g, h, d int32
	var i, e, j, k int32
	_, _ = s, w
	c = *(*int32)(unsafe.Add(a, _consts[135]))
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+4))
		m.StepsLeft = b - 1
		m.T0[n].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	*(*int32)(unsafe.Add(a, _consts[135])) = f
	o = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if o != 0 {
		p = 25958016
		q = *(*int32)(unsafe.Add(a, _consts[138]))
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.StepsLeft = b - 1
		s = m.T0[r].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		b = m.StepsLeft
		t = 25957880
		u = *(*int32)(unsafe.Add(a, _consts[139]))
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		m.StepsLeft = b - 1
		w = m.T0[v].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		b = m.StepsLeft
		g = 0
		*(*int32)(unsafe.Add(a, _consts[140])) = g
		*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(g)
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[142]))
	if h != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = d
	*(*int32)(unsafe.Add(a, _consts[142])) = d
	*(*int32)(unsafe.Add(a, _consts[144])) = d
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	if i != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[145])) = e
	*(*int32)(unsafe.Add(a, _consts[147])) = e
	j = *(*int32)(unsafe.Add(a, _consts[148]))
	if j != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = 0
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(k)
	*(*int32)(unsafe.Add(a, _consts[148])) = k
	m.StepsLeft = b
	return 1
}
func Fn10631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, g, h, d, t, i, u, e, v, w, j, x, f, y, k int32
	var l, n, o, z, A, B, C, D, p, E, q, F, r int32
	_, _ = w, B
	s = m.G0
	c = s - 128
	m.G0 = c
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if g&1 != 0 {
		goto c
	}
	h = g & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(h)
	if l2 < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t <= l2 {
		goto a
	}
	i = l2 << 2
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(i+u)))
	if e == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if v == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn8750(m, l3, e+4, 0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return l3
c:
	h = 2
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c - -64
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(x+i)))
	if f == j {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if y != 0 {
		goto a
	}
	k = 4
	l = 0
	m.StepsLeft = b - 1
	n = Fn8750(m, c, f+k, l)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, l0+112, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if C&k == l {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = D - 4
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = F - 4
	if r == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn10685(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, h, i, q, B, r, j, C, s, D, E, t, F, d, u int32
	var v, c, w, x, e, k, l, y, n, G, H, z, I, f, A, J int32
	var g, K, L int32
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907660
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o < p {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != 25542640 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return l0
c:
	h = 10
	i = p
	q = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = B + h
	j = *(*int32)(unsafe.Add(a, uint32(r-10)))
	if j == 0 {
		d = i
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t = E
k:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = F
b:
	u = q + 1
	if u < d {
		h = h + 12
		i = d
		q = u
		goto i
	}
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		t = s
		goto k
	}
	d = i
	goto b
e:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w <= 0 {
		g = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == 0 {
		g = c
		goto a
	}
	e = 2
	k = c
	l = 4
	y = w
	n = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto m
	}
	f = k
n:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A <= e {
		g = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = e + 2
	k = f
	l = l + 8
	y = A
	n = J
	goto l
a:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto h
m:
	if e-1 < y {
		goto o
	}
	z = 0
p:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = I
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+l)))
	z = H
	goto p
}
func Fn10928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, f, ac, A, ad, B, p, ae, af, ag, ah, c, ai, C, aj, ak int32
	var al, D, am, an, ao, ap, q, E, g, F, h, aq, ar, k, G, d int32
	var H, i, I, as, at, J, r, s, t, K, au, av, aw, ax, ay, n int32
	var L, l, o, az, u, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, e int32
	var N, j, O, aK, aL, P, v, w, x, Q, aM, aN, aO, aP, aQ, aR int32
	var R, aS, aT int32
	var S, T, U, V, W, X, aU, y, Y, Z, z, aa int64
	_ = ae
	ab = m.G0
	f = ab - 32
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	S = *(*int64)(unsafe.Add(a, uint32(l5+A)))
	if S&-4294967296 == -523986010112 {
		goto f
	}
	T = S & 4294967295
	if T == 0 {
		goto f
	}
	aa = T | -498216206336
j:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aR-16))) = aa
	R = 1
k:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = f + 32
	m.StepsLeft = b
	return R
f:
	p = 0
	ae = 8637760
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	ah = m.G0
	c = ah - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	C = *(*int32)(unsafe.Add(a, _consts[121]))
	if C == p {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	ap = Fn5881(m, l0, 25515592, an, C, ao, 0)
	a = m.M
	b = m.StepsLeft
	q = ap
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	if q != 0 {
		goto g
	}
	h = 0
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	m.G0 = c + 32
	if h == 0 {
		R = p
		goto k
	}
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(f)+20)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aU | -498216206336
	k = 4
	G = f + 24
	y = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(h+48))) = y
	if uint64(y) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&-1048576)))
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if H != h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(k) < uint32(i) {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = at + i
	if uint32(J) < uint32(k) {
		goto d
	}
	r = 5
	s = J
o:
	if uint32(k) < uint32(i) {
		goto p
	}
	t = i
q:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = t
	if uint32(r) < uint32(s) {
		goto r
	}
	K = r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = K - t
t:
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Y = base.I64_extend_i32_u(h) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Y
	L = n + l2<<3 + 16
	Z = *(*int64)(unsafe.Add(a, uint32(L)))
	if uint64(Z) < 18446743571198377984 {
		goto c
	}
	l = base.I32_wrap_i64(Z)
	o = l & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if az != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aC == 1 {
		goto u
	}
v:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, l, aJ)
	a = m.M
	b = m.StepsLeft
c:
	z = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(L))) = z
	if uint64(z) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if N != n {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(l2) < uint32(j) {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+196))
	P = aL + j
	if uint32(P) < uint32(l2) {
		goto e
	}
	v = l2 + 1
	w = P
x:
	if uint32(l2) < uint32(j) {
		goto y
	}
	x = j
z:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = x
	if uint32(v) < uint32(w) {
		goto A
	}
	Q = v
B:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = Q - x
C:
	aa = Y
	goto j
g:
	E = 0
	m.StepsLeft = b - 1
	g = Fn3237(m, l0, 1, 0, c+20)
	a = m.M
	b = m.StepsLeft
	if g == E {
		h = E
		goto h
	}
	U = base.I64_extend_i32_u(8 | l3<<16)
	*(*int64)(unsafe.Add(a, uint32(g+16))) = U | -541165879296
	if base.B2i32(U&96 == 0) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(l4)
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, c+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 0
E:
	F = *(*int32)(unsafe.Add(a, uint32(ag+448)))
	if F != 0 {
		goto F
	}
G:
	h = g
	goto h
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	al = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	D = *(*int32)(unsafe.Add(a, uint32(al+908)))
	if D == 0 {
		m.StepsLeft = b - 1
		am = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		q = am
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	goto g
D:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g+32))) = V
	W = int64(*(*uint32)(unsafe.Add(a, _consts[121])))
	if W == V {
		goto H
	}
	X = W | -498216206336
I:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, c+24)
	a = m.M
	b = m.StepsLeft
	goto E
H:
	X = -532575944704
	goto I
F:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(F) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, g, 3, c+24)
	a = m.M
	b = m.StepsLeft
	goto G
J:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto t
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if au != 1 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if av != 0 {
		goto a
	}
	if H != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ax) < uint32(ay) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	I = 5
	if uint32(I) < uint32(i) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+196))
	r = I
	s = as + i
	goto o
p:
	t = k
	goto q
r:
	K = s
	goto s
K:
	m.StepsLeft = b - 1
	aw = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto J
	}
	goto L
u:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto v
M:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto C
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aM != 1 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if aN != 0 {
		goto b
	}
	if N != 0 {
		goto N
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = n
	aP = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aP) < uint32(aQ) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	O = l2 + 1
	if uint32(O) < uint32(j) {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+196))
	v = O
	w = aK + j
	goto x
y:
	x = l2
	goto z
A:
	Q = w
	goto B
N:
	m.StepsLeft = b - 1
	aO = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto M
	}
	goto i
	goto i
}
func Fn10934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, g, A, B, C, h, D, i, E, F, n, G, H, I, o int32
	var J, c, K, p, q, L, N, r, j, s, O, t, P, Q, R, S int32
	var e, u, v, f int32
	var k, w, x, y, l int64
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(k)
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 25529704 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if H&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn5044(m, l0, 4092, l3, d+8)
	a = m.M
	b = m.StepsLeft
	f = I
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
d:
	o = d + 8
	J = m.G0
	c = J - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 16
	y = *(*int64)(unsafe.Add(a, uint32(p)))
	if y&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	j = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	f = 0
	goto b
e:
	w = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if w&-4294967296 != -523986010112 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	f = 1
	goto b
j:
	m.StepsLeft = b - 1
	Fn7638(m, d+20, h, l4)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if D != 0 {
		goto k
	}
	x = -523986010112
l:
	*(*int64)(unsafe.Add(a, uint32(l2))) = x
	f = 1
	goto b
h:
	h = base.I32_wrap_i64(w)
	if h != 0 {
		goto j
	}
	goto i
k:
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	n = Fn5972(m, l0, h, E, F, i)
	a = m.M
	b = m.StepsLeft
	if n == i {
		f = i
		goto b
	}
	x = base.I64_extend_i32_u(n) | -489626271744
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, c+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if u == v {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	q = base.I32_wrap_i64(y)
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto m
	}
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int64)(unsafe.Add(a, uint32(O-8)))
	if 18446743528248705024 <= uint64(l) {
		goto p
	}
	t = 0
q:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	case 10:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto o
t:
	e = 8477382
	goto a
u:
	e = 8534366
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = S
	goto a
w:
	e = 8411591
	goto a
y:
	e = 8479425
	goto a
x:
	e = 8493787
	goto a
r:
	e = 8480040
	goto a
s:
	e = 8529440
	goto a
p:
	t = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto q
}
func Fn10947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, f, x, y, z, l, A, g, n, B, C, D, E, F, G int32
	var H, d, I, o, p, J, K, q, h, r, L, s, N, O, P, Q int32
	var e, t, u, i int32
	var j, R, v, k int64
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == l5 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	G = Fn5044(m, l0, l4, l3, b)
	a = m.M
	c = m.StepsLeft
	i = G
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	H = m.G0
	d = H - 32
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	o = I - 16
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if v&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	l = 24
	R = *(*int64)(unsafe.Add(a, uint32(f+l)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + l | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g & 255
	n = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g >> (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(g)>>8) & 15
	m.StepsLeft = c - 1
	B = Fn7781(m, l0, b+40, b+n, l2)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	i = B
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	r = Fn5683(m, l0, p, d+28)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(v)
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto h
	}
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	s = 0
l:
	switch s {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = Q
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	s = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn10949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, k, N, O, P, v, Q, o, w, x, g, R, d, h, S int32
	var T, U, y, z, V, p, l, A, B, W, X, Y, Z, C, q, aa int32
	var i, j, ab, ac, ad, ae, af, ag, e, ah, D, E, ai, aj, F, r int32
	var G, ak, H, al, am, an, ao, f, I, J, s int32
	var t, ap, aq, n, K, u int64
	L = m.G0
	c = L - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto e
	}
	k = base.I32_wrap_i64(t)
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == l5 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ae&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	af = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	s = af
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
e:
	ag = m.G0
	e = ag - 32
	m.G0 = e
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ah - 16
	K = *(*int64)(unsafe.Add(a, uint32(D)))
	if K&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, D, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 32
	s = 0
	goto f
h:
	v = 24
	ap = *(*int64)(unsafe.Add(a, uint32(k+v)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	o = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(o)>>8) & 15
	x = c + 40
	g = c + w
	R = m.G0
	d = R - 48
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(h-5) < 11 {
		goto g
	}
	switch h {
	case 0:
		goto k
	case 1, 3:
		goto g
	case 2, 4:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	s = j
	goto f
b:
	m.G0 = d + 48
	goto m
g:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(h)<<2)+uint32(_consts[123])))
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(S)+4)))
	if aq<<32 == 4294967296 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U < 1873 {
		goto o
	}
	y = 13
p:
	if h == 13 {
		goto q
	}
	z = h
r:
	V = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(z)<<2)+uint32(_consts[124])))
	m.StepsLeft = b - 1
	p = Fn352(m, V)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	A = l >> 31
	if 300001 <= uint32(l^A-A) {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, l, X, Y, p)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if Z == 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aa = Fn359(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aa) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, q)
	a = m.M
	b = m.StepsLeft
	i = 1
d:
	if p == 0 {
		j = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn353(m, p)
	a = m.M
	b = m.StepsLeft
	j = i
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	j = 1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	j = 1
	goto b
n:
	m.StepsLeft = b - 1
	T = Fn7783(m, l0, x, g, l2)
	a = m.M
	b = m.StepsLeft
	j = T
	goto b
o:
	y = 7
	goto p
q:
	z = y
	goto r
s:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	B = 0
	m.StepsLeft = b - 1
	W = Fn1788(m, d+16, base.F64_convert_i32_s(l), B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, d)
	a = m.M
	b = m.StepsLeft
	i = B
	goto d
t:
	C = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, C)
	a = m.M
	b = m.StepsLeft
	i = C
	goto d
u:
	i = 0
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	G = Fn5683(m, l0, E, e+28)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto w
	}
x:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	if I == J {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	E = base.I32_wrap_i64(K)
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	F = *(*int32)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto v
	}
	goto j
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ak-8)))
	if 18446743528248705024 <= uint64(u) {
		goto y
	}
	H = 0
z:
	switch H {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto x
C:
	f = 8477382
	goto a
D:
	f = 8534366
	goto a
E:
	al = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	f = ao
	goto a
F:
	f = 8411591
	goto a
H:
	f = 8479425
	goto a
G:
	f = 8493787
	goto a
A:
	f = 8480040
	goto a
B:
	f = 8529440
	goto a
y:
	H = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto z
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, i, J, K, L, v, N, n, w, j, O, e, P, d, o int32
	var k, x, y, Q, R, S, T, z, p, U, h, q, V, W, X, Y int32
	var Z, aa, f, ab, A, B, ac, ad, C, r, D, ae, E, af, ag, ah int32
	var ai, g, F, G, s int32
	var t, aj, ak, l, H, u int64
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == l5 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if Y&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Z = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	s = Z
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	aa = m.G0
	f = aa - 32
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ab - 16
	H = *(*int64)(unsafe.Add(a, uint32(A)))
	if H&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, A, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	v = 24
	aj = *(*int64)(unsafe.Add(a, uint32(i+v)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + w
	O = m.G0
	e = O - 48
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch P {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = k >> 31
	if 300001 <= uint32(k^x-x) {
		goto A
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, R, S, o)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if T == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	U = Fn360(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(U) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ak | -541165879296
	q = 1
	goto d
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	y = 0
	m.StepsLeft = b - 1
	Q = Fn1788(m, e+16, base.F64_convert_i32_s(k), y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
B:
	z = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, z)
	a = m.M
	b = m.StepsLeft
	h = z
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	D = Fn5683(m, l0, B, f+28)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto E
	}
F:
	F = *(*int32)(unsafe.Add(a, uint32(f)+28))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	if F == G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	B = base.I32_wrap_i64(H)
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(C == 25515568)|base.B2i32(C == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ae-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	E = 0
H:
	switch E {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	E = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn10953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, i, J, K, L, v, N, n, w, j, O, e, P, d, o int32
	var k, x, y, Q, R, S, T, z, p, U, h, q, V, W, X, Y int32
	var Z, aa, f, ab, A, B, ac, ad, C, r, D, ae, E, af, ag, ah int32
	var ai, g, F, G, s int32
	var t, aj, ak, l, H, u int64
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == l5 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if Y&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Z = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	s = Z
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	aa = m.G0
	f = aa - 32
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ab - 16
	H = *(*int64)(unsafe.Add(a, uint32(A)))
	if H&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, A, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	v = 24
	aj = *(*int64)(unsafe.Add(a, uint32(i+v)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + w
	O = m.G0
	e = O - 48
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch P {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = k >> 31
	if 300001 <= uint32(k^x-x) {
		goto A
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, R, S, o)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if T == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	U = Fn365(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(U) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ak | -541165879296
	q = 1
	goto d
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	y = 0
	m.StepsLeft = b - 1
	Q = Fn1788(m, e+16, base.F64_convert_i32_s(k), y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
B:
	z = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, z)
	a = m.M
	b = m.StepsLeft
	h = z
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	D = Fn5683(m, l0, B, f+28)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto E
	}
F:
	F = *(*int32)(unsafe.Add(a, uint32(f)+28))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	if F == G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	B = base.I32_wrap_i64(H)
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(C == 25515568)|base.B2i32(C == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ae-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	E = 0
H:
	switch E {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	E = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, f, x, y, z, l, A, g, n, B, C, D, E, F, G int32
	var H, d, I, o, p, J, K, q, h, r, L, s, N, O, P, Q int32
	var e, t, u, i int32
	var j, R, v, k int64
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == l5 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	G = Fn5044(m, l0, l4, l3, b)
	a = m.M
	c = m.StepsLeft
	i = G
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	H = m.G0
	d = H - 32
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	o = I - 16
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if v&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	l = 24
	R = *(*int64)(unsafe.Add(a, uint32(f+l)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + l | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g & 255
	n = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g >> (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(g)>>8) & 15
	m.StepsLeft = c - 1
	B = Fn7785(m, l0, b+40, b+n, l2)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	i = B
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	r = Fn5683(m, l0, p, d+28)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(v)
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto h
	}
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	s = 0
l:
	switch s {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = Q
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	s = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn10957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, i, J, K, L, v, N, n, w, j, O, e, P, d, o int32
	var k, x, y, Q, R, S, T, z, p, U, h, q, V, W, X, Y int32
	var Z, aa, f, ab, A, B, ac, ad, C, r, D, ae, E, af, ag, ah int32
	var ai, g, F, G, s int32
	var t, aj, ak, l, H, u int64
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == l5 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if Y&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Z = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	s = Z
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	aa = m.G0
	f = aa - 32
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ab - 16
	H = *(*int64)(unsafe.Add(a, uint32(A)))
	if H&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, A, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	v = 24
	aj = *(*int64)(unsafe.Add(a, uint32(i+v)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + w
	O = m.G0
	e = O - 48
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch P {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = k >> 31
	if 300001 <= uint32(k^x-x) {
		goto A
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, R, S, o)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if T == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	U = Fn354(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(U) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ak | -541165879296
	q = 1
	goto d
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	y = 0
	m.StepsLeft = b - 1
	Q = Fn1788(m, e+16, base.F64_convert_i32_s(k), y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
B:
	z = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, z)
	a = m.M
	b = m.StepsLeft
	h = z
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	D = Fn5683(m, l0, B, f+28)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto E
	}
F:
	F = *(*int32)(unsafe.Add(a, uint32(f)+28))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	if F == G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	B = base.I32_wrap_i64(H)
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(C == 25515568)|base.B2i32(C == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ae-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	E = 0
H:
	switch E {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	E = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn10966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, j, N, O, P, v, Q, n, w, h, R, e, S, T, x int32
	var U, y, z, d, o, k, A, B, V, W, X, Y, C, p, Z, i int32
	var q, aa, ab, ac, ad, ae, af, f, ag, D, E, ah, ai, F, r, G int32
	var aj, H, ak, al, am, an, g, I, J, s int32
	var t, ao, ap, l, K, u int64
	L = m.G0
	c = L - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	j = base.I32_wrap_i64(t)
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == l5 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ad&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ae = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	s = ae
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	af = m.G0
	f = af - 32
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ag - 16
	K = *(*int64)(unsafe.Add(a, uint32(D)))
	if K&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, D, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	v = 24
	ao = *(*int64)(unsafe.Add(a, uint32(j+v)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	n = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	h = c + w
	R = m.G0
	e = R - 48
	m.G0 = e
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch S {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	A = k >> 31
	if 300001 <= uint32(k^A-A) {
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, W, X, o)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if Y == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Z = Fn356(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Z) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	i = 1
e:
	if o == 0 {
		q = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = i
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	U = base.I32_rem_s(x, int32(100))
	if U != 0 {
		goto D
	}
	y = 15
E:
	if y&x != 0 {
		goto F
	}
	z = 25534637
G:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(T+z))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap | -541165879296
	q = 1
	goto d
D:
	y = 3
	goto E
F:
	z = 25534624
	goto G
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	B = 0
	m.StepsLeft = b - 1
	V = Fn1788(m, e+16, base.F64_convert_i32_s(k), B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	i = B
	goto e
B:
	C = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, C)
	a = m.M
	b = m.StepsLeft
	i = C
	goto e
C:
	i = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	G = Fn5683(m, l0, E, f+28)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto I
	}
J:
	I = *(*int32)(unsafe.Add(a, uint32(f)+28))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	if I == J {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	E = base.I32_wrap_i64(K)
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto H
	}
	goto j
I:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(aj-8)))
	if 18446743528248705024 <= uint64(u) {
		goto K
	}
	H = 0
L:
	switch H {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	H = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto L
}
func Fn10968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, i, N, O, P, v, Q, n, w, j, R, e, S, x, T int32
	var y, d, o, k, z, A, U, V, W, X, B, p, Y, h, q, Z int32
	var aa, ab, ac, ad, ae, f, af, C, D, ag, ah, E, r, F, ai, G int32
	var aj, ak, al, am, g, H, I, s int32
	var t, an, J, l, K, u int64
	L = m.G0
	c = L - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == l5 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if ac&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ad = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	s = ad
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	ae = m.G0
	f = ae - 32
	m.G0 = f
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	C = af - 16
	K = *(*int64)(unsafe.Add(a, uint32(C)))
	if K&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, C, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	v = 24
	an = *(*int64)(unsafe.Add(a, uint32(i+v)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(n)>>8) & 15
	j = c + w
	R = m.G0
	e = R - 48
	m.G0 = e
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch S {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	z = k >> 31
	if 300001 <= uint32(k^z-z) {
		goto A
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, k, V, W, o)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if X == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Y = Fn357(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Y) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	T = base.I32_rem_s(x, int32(100))
	if T != 0 {
		goto D
	}
	y = 15
E:
	if y&x != 0 {
		goto F
	}
	J = -541165878930
G:
	*(*int64)(unsafe.Add(a, uint32(l2))) = J
	q = 1
	goto d
D:
	y = 3
	goto E
F:
	J = -541165878931
	goto G
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	A = 0
	m.StepsLeft = b - 1
	U = Fn1788(m, e+16, base.F64_convert_i32_s(k), A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = A
	goto e
B:
	B = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, B)
	a = m.M
	b = m.StepsLeft
	h = B
	goto e
C:
	h = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	F = Fn5683(m, l0, D, f+28)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto I
	}
J:
	H = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	if H == I {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	D = base.I32_wrap_i64(K)
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	E = *(*int32)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto H
	}
	goto j
I:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ai-8)))
	if 18446743528248705024 <= uint64(u) {
		goto K
	}
	G = 0
L:
	switch G {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	g = am
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	G = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto L
}
func Fn10970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, i, J, K, L, v, N, l, w, n, O, e, P, d, o int32
	var j, x, y, Q, R, S, T, z, p, U, h, q, V, W, X, Y int32
	var Z, aa, f, ab, A, B, ac, ad, C, r, D, ae, E, af, ag, ah int32
	var ai, g, F, G, s int32
	var t, aj, k, H, u int64
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == l5 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if Y&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Z = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	s = Z
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
f:
	aa = m.G0
	f = aa - 32
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ab - 16
	H = *(*int64)(unsafe.Add(a, uint32(A)))
	if H&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, A, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	s = 0
	goto g
h:
	v = 24
	aj = *(*int64)(unsafe.Add(a, uint32(i+v)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + v | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	l = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l & 255
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l >> (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(l)>>8) & 15
	n = c + w
	O = m.G0
	e = O - 48
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch P {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	s = q
	goto g
d:
	m.G0 = e + 48
	goto z
a:
	m.StepsLeft = b - 1
	o = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	x = j >> 31
	if 300001 <= uint32(j^x-x) {
		goto A
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, j, R, S, o)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if T == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	U = Fn364(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(U) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, p)
	a = m.M
	b = m.StepsLeft
	h = 1
e:
	if o == 0 {
		q = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, o)
	a = m.M
	b = m.StepsLeft
	q = h
	goto d
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879284
	q = 1
	goto d
A:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	y = 0
	m.StepsLeft = b - 1
	Q = Fn1788(m, e+16, base.F64_convert_i32_s(j), y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	h = y
	goto e
B:
	z = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, z)
	a = m.M
	b = m.StepsLeft
	h = z
	goto e
C:
	h = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	D = Fn5683(m, l0, B, f+28)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto E
	}
F:
	F = *(*int32)(unsafe.Add(a, uint32(f)+28))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	if F == G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	B = base.I32_wrap_i64(H)
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(C == 25515568)|base.B2i32(C == 25515592) != 0 {
		goto D
	}
	goto j
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(ae-8)))
	if 18446743528248705024 <= uint64(u) {
		goto G
	}
	E = 0
H:
	switch E {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	g = 8477382
	goto b
L:
	g = 8534366
	goto b
M:
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto b
N:
	g = 8411591
	goto b
P:
	g = 8479425
	goto b
O:
	g = 8493787
	goto b
I:
	g = 8480040
	goto b
J:
	g = 8529440
	goto b
G:
	E = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto H
}
func Fn10972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, j, P, Q, R, w, S, o, x, k, T, e, y, z, U int32
	var A, d, p, l, B, C, V, W, X, Y, D, h, E, Z, aa, ab int32
	var q, i, r, ac, ad, ae, af, ag, ah, f, ai, F, G, aj, ak, H int32
	var s, I, al, J, am, an, ao, ap, g, K, L, t int32
	var u, aq, n, N, v int64
	O = m.G0
	c = O - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(u == -506806140923))
	if u&-4294967296 != -498216206336 {
		goto f
	}
	j = base.I32_wrap_i64(u)
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == l5 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if af&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ag = Fn5044(m, l0, l4, l3, c)
	a = m.M
	b = m.StepsLeft
	t = ag
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return t
f:
	ah = m.G0
	f = ah - 32
	m.G0 = f
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ai - 16
	N = *(*int64)(unsafe.Add(a, uint32(F)))
	if N&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	s = Fn6416(m, l0, 1, F, 25355324)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	t = 0
	goto g
i:
	w = 24
	aq = *(*int64)(unsafe.Add(a, uint32(j+w)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + w | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	o = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o & 255
	x = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o >> (uint(x) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(o)>>8) & 15
	k = c + x
	T = m.G0
	e = T - 48
	m.G0 = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	switch y {
	case 0:
		goto l
	case 1:
		d = 2
		goto a
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	t = r
	goto g
d:
	m.G0 = e + 48
	goto A
a:
	m.StepsLeft = b - 1
	p = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	B = l >> 31
	if 300001 <= uint32(l^B-B) {
		goto B
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, l, W, X, p)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if Y == 0 {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h == 0 {
		goto D
	}
	E = int32(1) << (uint(y) % 32)
	if E&58090 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ab = Fn357(m, h)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(ab == 366)
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(q) | -515396075520
	m.StepsLeft = b - 1
	Fn358(m, h)
	a = m.M
	b = m.StepsLeft
	i = 1
e:
	if p == 0 {
		r = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn353(m, p)
	a = m.M
	b = m.StepsLeft
	r = i
	goto d
m:
	d = 10
	goto a
z:
	d = 17
	goto a
y:
	d = 16
	goto a
x:
	d = 3
	goto a
w:
	d = 15
	goto a
v:
	d = 14
	goto a
u:
	d = 12
	goto a
t:
	d = 7
	goto a
s:
	d = 11
	goto a
r:
	d = 1
	goto a
q:
	d = 6
	goto a
p:
	d = 5
	goto a
o:
	d = 9
	goto a
n:
	d = 8
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	U = base.I32_rem_s(z, int32(100))
	if U != 0 {
		goto F
	}
	A = 15
G:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(A&z == 0)) | -515396075520
	r = 1
	goto d
F:
	A = 3
	goto G
B:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	C = 0
	m.StepsLeft = b - 1
	V = Fn1788(m, e+16, base.F64_convert_i32_s(l), C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	i = C
	goto e
C:
	D = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, D)
	a = m.M
	b = m.StepsLeft
	i = D
	goto e
D:
	i = 0
	goto e
E:
	if E&276 != 0 {
		m.StepsLeft = b - 1
		aa = Fn364(m, h)
		a = m.M
		b = m.StepsLeft
		q = base.B2i32(aa == 13)
		goto h
	}
	m.StepsLeft = b - 1
	Z = Fn357(m, h)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(Z == 355)
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	I = Fn5683(m, l0, G, f+28)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto I
	}
J:
	K = *(*int32)(unsafe.Add(a, uint32(f)+28))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = L
	if K == L {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	G = base.I32_wrap_i64(N)
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	H = *(*int32)(unsafe.Add(a, uint32(ak)))
	if base.B2i32(H == 25515568)|base.B2i32(H == 25515592) != 0 {
		goto H
	}
	goto k
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int64)(unsafe.Add(a, uint32(al-8)))
	if 18446743528248705024 <= uint64(v) {
		goto K
	}
	J = 0
L:
	switch J {
	case 0, 2:
		g = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	g = 8477382
	goto b
P:
	g = 8534366
	goto b
Q:
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = ap
	goto b
R:
	g = 8411591
	goto b
T:
	g = 8479425
	goto b
S:
	g = 8493787
	goto b
M:
	g = 8480040
	goto b
N:
	g = 8529440
	goto b
K:
	J = base.I32_wrap_i64(int64(uint64(v)>>32)) & 15
	goto L
}
func Fn11156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, g, j, s, al, C, d, D, e, am, t, k, u, l int32
	var h, E, F, G, H, I, n, J, an, v, K, L, N, ao, ap, O int32
	var P, aq, ar, as, Q, w, o, R, S, i, T, U, V, W, c, X int32
	var Y, Z, x, p, at, q, au, av, r, y, z, A, aw, ax, B, f int32
	var ay, az, aA, aa, aB, ab, aC, aD, ac, ad, ae, af, ag, ah, aE, aF int32
	var aG int32
	var aH int64
	ai = l1
	aj = l3
	ak = m.G0
	g = ak - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = j + 8
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(al-C) < uint32(s) {
		goto f
	}
	O = j
	P = C
g:
	*(*uint8)(unsafe.Add(a, uint32(P+O))) = uint8(aj)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(aq+ar+2))) = uint16(ai)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = as + 4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	if l2 != 0 {
		goto h
	}
	w = l0 + 72
i:
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	if o&1 != 0 {
		goto j
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q << (uint(af) % 32)
	if uint32(o) < 4294967294 {
		goto k
	}
	ag = 0
l:
	ah = ag
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aE+aF+4))) = ah
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aG + 8
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	d = l0 + 32
	D = 1024
	if uint32(s) < uint32(D) {
		e = D
		goto b
	}
	if uint32(s) <= 1048576 {
		e = int32(1) << (uint(0-base.I32_clz(j+7)) % 32)
		goto b
	}
	e = (j + 1048583) & -1048576
b:
	am = m.G0
	t = am - 32
	m.G0 = t
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = k - u
	if uint32(l) < uint32(e) {
		goto n
	}
	if uint32(l) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + u
a:
	m.G0 = t + 32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = ao
	P = ap
	goto g
o:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = e - l
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(h) <= uint32(E-k) {
		goto p
	}
	if e < 0 {
		goto o
	}
	F = E - u
	G = F << 1
	if uint32(e) < uint32(G) {
		goto q
	}
	H = e
r:
	if 1073741823 <= uint32(F) {
		goto s
	}
	I = H
t:
	m.StepsLeft = b - 1
	n = Fn3894(m, t+12, I, l, l0+48)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J + h
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = an + (v - K)
	N = K - v
	if N != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aH
	goto a
p:
	if h != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k + h
	goto a
y:
	base.MemoryFill(m, k, int32(0), h)
	goto z
q:
	H = G
	goto r
s:
	I = 2147483647
	goto t
u:
	base.MemoryFill(m, J, int32(0), h)
	goto v
w:
	base.MemoryCopy(m, L, v, N)
	goto x
h:
	w = l2
	goto i
j:
	R = int32(uint32(o) >> 1)
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	S = g + 8
	i = l0 + 56
	T = g + 4
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	c = U
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W < X {
		goto B
	}
	if W <= X {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z != 0 {
		c = Z
		goto c
	}
	x = c
	p = c + 4
d:
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(au) <= 23 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = (0-y)&7 + y
	A = z + 24
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aw) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	if z != 0 {
		f = z
		goto E
	}
e:
	m.StepsLeft = b - 1
	ax = Fn2611(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = ax
F:
	if B == 0 {
		goto G
	}
	f = B
E:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aa != 0 {
		goto H
	}
	ab = f
I:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aC, ab)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD + ac
	ad = f
	ae = ac
J:
	*(*uint8)(unsafe.Add(a, uint32(S)+4)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(S))) = ad
	ah = R
	goto m
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	V = l0 + 60
	x = V
	p = V
	goto d
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 0 {
		c = Y
		goto c
	}
	x = c
	p = c
	goto d
C:
	ad = c
	ae = 0
	goto J
D:
	m.StepsLeft = b - 1
	av = Fn2612(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = av
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = aB
	goto I
k:
	ag = int32(uint32(o) >> (uint(af) % 32))
	goto l
}
func Fn11186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, d, u, g, v, h, w, i, x, y, z, j, e, k, l int32
	var A, n, o, p, B, C, D, q, r, s, f, E, F int32
	t = m.G0
	b = t - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if d != 0 {
		k = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(g)+72))
	h = *(*int32)(unsafe.Add(a, uint32(v+56)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+216))
	if w != 0 {
		goto c
	}
	i = g + 72
	m.StepsLeft = c - 1
	x = Fn6632(m, l0, i, 27, 1)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y+56)))
	j = z
e:
	e = *(*int32)(unsafe.Add(a, uint32(j)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		k = e
		goto a
	}
	f = 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = b + 32
	m.StepsLeft = c
	return f
a:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	n = Fn5881(m, l0, l4, A, k, l3, l)
	a = m.M
	c = m.StepsLeft
	o = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if n != 0 {
		goto f
	}
	q = p
	r = o
	s = l
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	f = s
	goto b
c:
	j = h
	goto e
d:
	f = 0
	goto b
f:
	m.StepsLeft = c - 1
	B = Fn1633(m, l0, l2, 1, b+16, 0)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = D
	r = C
	s = B
	goto g
}
