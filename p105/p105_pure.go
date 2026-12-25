//go:build !arm64 && !amd64

package p105

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p104"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aX, b, aY, aj, aZ, a0, ak, p, a1, w, q, a2, d, a3, al, a4 int32
	var a5, l, a6, x, am, a7, a8, a9, ba, y, bb, z, an, bc, A, ao int32
	var B, bd, C, ap, D, be, E, aq, ar, bf, bg, bh, F, as, bi, G int32
	var bj, H, at, I, bk, J, au, bl, av, e, K, aw, ax, L, bm, n int32
	var N, ay, az, bn, O, bo, aA, bp, P, bq, aB, aC, br, r, Q, bs int32
	var R, aD, S, bt, T, aE, bu, aF, bv, bw, bx, aG, aH, aI, by, aJ int32
	var bz, bA, aK, f, U, aL, aM, V, bB, o, W, aN, aO, bC, X, bD int32
	var aP, bE, Y, bF, aQ, aR, bG, g, bH, Z, bI, s, bJ, u, bK, h int32
	var i, bL, aa, ab, bM, bN, bO, bP, t, bQ, v, bR, j, k, bS, ac int32
	var ad, bT, bU, bV, bW, ae, bX, af, aS, ag, bY, ah, aT, bZ, b0, b1 int32
	var b2, aU, aV, b3, b4, b5, b6, b7, b8 int32
	var aW, b9, ai int64
	_, _ = bJ, bQ
	aX = m.G0
	b = aX - 80
	m.G0 = b
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if base.B2i32(1 < aY) == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 48
	aW = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	p = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	w = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	q = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a3
	m.StepsLeft = c - 1
	al = Fn6741(m, l1, d+8)
	a = m.M
	c = m.StepsLeft
	if al == ak {
		goto d
	}
	l = l1 + 1128
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if l == a6 {
		goto e
	}
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = a8
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	y = l1 + 1104
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if y == bb {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if l == bc {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
k:
	m.G0 = d + 16
	if al == 0 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	if ai&-4294967296 == -489626271744 {
		goto m
	}
	m.StepsLeft = c - 1
	bh = Fn5996(m, l1, b+24)
	a = m.M
	c = m.StepsLeft
	F = bh
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	as = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	if F == 0 {
		goto o
	}
	bl = m.G0
	av = 16
	e = bl - av
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(b+76)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if aw&av == 0 {
		goto p
	}
	n = K
	N = aw
q:
	ay = n + 8
	az = N & 64
	if N&1024 != 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if az != 0 {
		goto s
	}
	P = bp
t:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + bq<<1
	aB = e + 12
	m.StepsLeft = c - 1
	Fn6418(m, aB, l1, e+4)
	a = m.M
	c = m.StepsLeft
	aC = aB
u:
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = br
v:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if r == 0 {
		goto w
	}
	m.StepsLeft = c - 1
	bu = Fn1018(m, r)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn609(m, l0, r, bu)
	a = m.M
	c = m.StepsLeft
x:
	aF = b + 4
	bv = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	m.StepsLeft = c - 1
	Fn1062(m, bv)
	a = m.M
	c = m.StepsLeft
y:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if aG != 0 {
		goto z
	}
	aU = aH
	aV = q
A:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
C:
	m.G0 = b + 80
	m.StepsLeft = c
	return
c:
	aj = 8526960
	m.StepsLeft = c - 1
	aZ = Fn1018(m, aj)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn609(m, l0, aj, aZ)
	a = m.M
	c = m.StepsLeft
	goto C
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = x + 3816
	am = *(*int32)(unsafe.Add(a, uint32(x)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+3820)) = l
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = z + 3936
	an = *(*int32)(unsafe.Add(a, uint32(z)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+3940)) = y
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = A + 3816
	ao = *(*int32)(unsafe.Add(a, uint32(A)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+3820)) = l
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	B = l1 + 1104
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if B == bd {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	D = l1 + 1128
	be = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if D == be {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	ar = 8605593
	m.StepsLeft = c - 1
	bf = Fn1018(m, ar)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn609(m, l0, ar, bf)
	a = m.M
	c = m.StepsLeft
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	C = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = C + 3936
	ap = *(*int32)(unsafe.Add(a, uint32(C)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+3940)) = B
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = E + 3816
	aq = *(*int32)(unsafe.Add(a, uint32(E)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+3820)) = D
	goto G
m:
	F = base.I32_wrap_i64(ai)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	G = l1 + 1104
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if G == bj {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	I = l1 + 1128
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if I == bk {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto y
H:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	H = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = H + 3936
	at = *(*int32)(unsafe.Add(a, uint32(H)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+3940)) = G
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = J + 3816
	au = *(*int32)(unsafe.Add(a, uint32(J)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = au
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+3820)) = I
	goto K
p:
	ax = 0
	m.StepsLeft = c - 1
	L = Fn5955(m, K, l1)
	a = m.M
	c = m.StepsLeft
	if L == ax {
		r = ax
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	n = L
	N = bm
	goto q
r:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if az != 0 {
		goto L
	}
	O = bn
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	bo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + bo
	aA = e + 12
	m.StepsLeft = c - 1
	Fn6424(m, aA, l1, e+4)
	a = m.M
	c = m.StepsLeft
	aC = aA
	goto u
L:
	O = ay
	goto M
s:
	P = ay
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	Q = l1 + 1104
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if Q == bs {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	S = l1 + 1128
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if S == bt {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto x
N:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	R = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = R + 3936
	aD = *(*int32)(unsafe.Add(a, uint32(R)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+3940)) = Q
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = T + 3816
	aE = *(*int32)(unsafe.Add(a, uint32(T)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3820)) = S
	goto Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	aJ = b + 12
	m.StepsLeft = c - 1
	bz = Fn5629(m, l1, aI, b+76, aJ)
	a = m.M
	c = m.StepsLeft
	if bz != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	ae = l1 + 1104
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if ae == bX {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	ag = l1 + 1128
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if ag == bY {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU = b1
	aV = b2
	goto A
R:
	bA = m.G0
	aK = 16
	f = bA - aK
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if aL&aK == 0 {
		goto X
	}
	o = U
	W = aL
Y:
	aN = o + 8
	aO = W & 64
	if W&1024 != 0 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aO != 0 {
		goto aa
	}
	Y = bE
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	bF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y + bF<<1
	aQ = f + 12
	m.StepsLeft = c - 1
	Fn6418(m, aQ, l1, f+4)
	a = m.M
	c = m.StepsLeft
	aR = aQ
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(aR)))
	g = bG
ad:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bH == 0 {
		goto a
	}
	Z = 8637599
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	bJ = base.B2i32(s < 0)
	if s < 0 {
		goto ae
	}
	u = 10
af:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s < 0 {
		goto ag
	}
	h = s
ah:
	m.StepsLeft = c - 1
	i = Fn1018(m, Z)
	a = m.M
	c = m.StepsLeft
	if uint32(u-h) < uint32(i) {
		goto ai
	}
	if i != 0 {
		goto aj
	}
b:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	bQ = base.B2i32(t < 0)
	if t < 0 {
		goto ak
	}
	v = 10
al:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t < 0 {
		goto am
	}
	j = t
an:
	m.StepsLeft = c - 1
	k = Fn1018(m, g)
	a = m.M
	c = m.StepsLeft
	if uint32(v-j) < uint32(k) {
		goto ao
	}
	if k != 0 {
		goto ap
	}
a:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	Fn1062(m, bW)
	a = m.M
	c = m.StepsLeft
	goto S
X:
	aM = 0
	m.StepsLeft = c - 1
	V = Fn5955(m, U, l1)
	a = m.M
	c = m.StepsLeft
	if V == aM {
		g = aM
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	o = V
	W = bB
	goto Y
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aO != 0 {
		goto aq
	}
	X = bC
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	bD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X + bD
	aP = f + 12
	m.StepsLeft = c - 1
	Fn6424(m, aP, l1, f+4)
	a = m.M
	c = m.StepsLeft
	aR = aP
	goto ac
aq:
	X = aN
	goto ar
aa:
	Y = aN
	goto ab
ae:
	u = bI&2147483647 - 1
	goto af
ag:
	h = bK
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn613(m, l0, u, i+h-u, h, h, i, Z)
	a = m.M
	c = m.StepsLeft
	goto b
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s < 0 {
		goto as
	}
	aa = l0
at:
	if i != 0 {
		goto au
	}
av:
	ab = i + h
	bM = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if bM < 0 {
		goto aw
	}
	bN = ab & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(bN)
ax:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+aa))) = uint8(bO)
	goto b
as:
	aa = bL
	goto at
au:
	base.MemoryCopy(m, aa+h, Z, i)
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto ax
ak:
	v = bP&2147483647 - 1
	goto al
am:
	j = bR
	goto an
ao:
	m.StepsLeft = c - 1
	Fn613(m, l0, v, k+j-v, j, j, k, g)
	a = m.M
	c = m.StepsLeft
	goto a
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t < 0 {
		goto ay
	}
	ac = l0
az:
	if k != 0 {
		goto aA
	}
aB:
	ad = k + j
	bT = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if bT < 0 {
		goto aC
	}
	bU = ad & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(bU)
aD:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ac))) = uint8(bV)
	goto a
ay:
	ac = bS
	goto az
aA:
	base.MemoryCopy(m, ac+j, g, k)
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	goto aD
T:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	af = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = af + 3936
	aS = *(*int32)(unsafe.Add(a, uint32(af)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+3940)) = ae
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = ah + 3816
	aT = *(*int32)(unsafe.Add(a, uint32(ah)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+3820)) = ag
	goto W
}
func Fn215(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, i, D, g, E, j int32
	var k, d, o, p, q, l, r, s, f, t, u, c, v, w, x, n float64
	var y, z, h float64
	var A, F, G, H, I, B int64
	C = m.G0
	e = C - 48
	m.G0 = e
	k = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i64_s(base.I64_extend_i32_s(l0)-1), float64(12)), float64(1)), float64(-0.5)), float64(29.530588861)), float64(227015))))
	m.StepsLeft = b - 1
	d = Fn204(m, k)
	a = m.M
	b = m.StepsLeft
	if base.F64_eq(d, float64(0)) != 0 {
		f = d
		goto a
	}
	A = base.I64_reinterpret_f64(d)
	i = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if 1074 < uint32(i) {
		f = d
		goto a
	}
	if 0 <= A {
		goto e
	}
	p = base.F64_sub(base.F64_add(base.F64_add(d, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), d)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = p
	if 1023 <= uint32(i) {
		l = p
		goto c
	}
	q = float64(-1)
f:
	f = q
a:
	if base.F64_le(base.F64_sub(k, f), float64(3)) != 0 {
		goto g
	}
	u = f
h:
	g = e + 16
	c = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	G = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	H = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = c
	m.StepsLeft = b - 1
	E = Fn216(m, c, g)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto j
	}
	if base.F64_eq(c, float64(0)) != 0 {
		h = c
		goto b
	}
	B = base.I64_reinterpret_f64(c)
	j = base.I32_wrap_i64(int64(uint64(B)>>52)) & 2047
	if 1074 < uint32(j) {
		h = c
		goto b
	}
	if 0 <= B {
		goto k
	}
	w = base.F64_sub(base.F64_add(base.F64_add(c, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), c)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = w
	if 1023 <= uint32(j) {
		n = w
		goto d
	}
	x = float64(-1)
l:
	h = x
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return base.I64_trunc_sat_f64_s(h)
c:
	r = base.F64_add(d, l)
	if base.F64_gt(l, float64(0)) != 0 {
		goto m
	}
	s = r
n:
	f = s
	goto a
e:
	o = base.F64_sub(base.F64_add(base.F64_add(d, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), d)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = o
	if 1023 <= uint32(i) {
		l = o
		goto c
	}
	q = float64(0)
	goto f
m:
	s = base.F64_add(r, float64(-1))
	goto n
g:
	m.StepsLeft = b - 1
	D = Fn216(m, k, 21523912)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto o
	}
	t = base.F64_add(f, float64(-30))
p:
	u = t
	goto h
o:
	t = f
	goto p
j:
	c = base.F64_add(c, float64(1))
	goto i
d:
	y = base.F64_add(c, n)
	if base.F64_gt(n, float64(0)) != 0 {
		goto q
	}
	z = y
r:
	h = z
	goto b
k:
	v = base.F64_sub(base.F64_add(base.F64_add(c, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), c)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = v
	if 1023 <= uint32(j) {
		n = v
		goto d
	}
	x = float64(0)
	goto l
q:
	z = base.F64_add(y, float64(-1))
	goto r
}
func Fn220(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var A, B, C, D, d, E, F, G, H, I, J, e, K, L, N, f int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var b, g, ab, aF, h, ac, aG, i, ad, aH, j, ae, af, aI, k, ag int32
	var aJ, l, ah, aK, ai, aL, n, aj, aM, o, ak, aN, p, al, aO, q int32
	var am, an, aP, r, ao, aQ, s, ap, aR, aq, aS, ar, as, c, at, t int32
	var u, au, aT, v, av, aU, w, aw, aV, x, ax, ay, aW, y, az, aX int32
	var z, aA, aY, aB, aZ, aC, aD, aE int32
	A = l1*33 - 7487532
	B = 12053
	C = base.I64_div_s(A, B)
	D = C + (A-C*B)>>63
	d = D + 1
	if uint64(D+2147483649) <= 4294967295 {
		goto c
	}
	ar = 1
	aC = ar
	aD = base.B2i32(-2147483649 < d)
	aE = ar
d:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(l0+aC))) = uint8(aD)
	return
a:
	t = base.I32_wrap_i64(base.I64_extend_i32_u(at) + Q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	R = base.I64_extend_i32_s(c)
	S = R<<3 + 21
	T = 33
	U = base.I64_div_s(S, T)
	V = R*365 + U + (S-U*T)>>63 + 226530
	if 1502 < c {
		goto e
	}
	W = V
f:
	X = 255
	Y = base.I64_extend_i32_u(t) & X
	Z = 31
	if uint32(t&255) < 8 {
		goto g
	}
	aa = Y*30 - 24
h:
	aC = 9
	aD = base.I32_wrap_i64(l1-(W+(base.I64_extend_i32_u(int32(1))&X+aa)-1)) + 1
	aE = 0
	goto d
b:
	O = 31
	P = base.I64_div_s(f, O)
	c = as
	Q = P
	at = base.B2i32(0 < f-P*O)
	goto a
c:
	E = d<<3 + 21
	F = 33
	G = base.I64_div_s(E, F)
	H = G + d*365 + (E-G*F)>>63 + 226530
	b = base.I32_wrap_i64(d)
	if 1503 <= d {
		goto i
	}
	I = H
j:
	J = l1 - I
	e = J + 1
	if base.B2i32(e != 366)|base.B2i32(d < 1502) == 0 {
		goto k
	}
	if e < 187 {
		as = b
		f = e
		goto b
	}
l:
	K = J - 5
	L = 30
	N = base.I64_div_u_s(K, L)
	c = b
	Q = N
	at = base.B2i32(K != N*L)
	goto a
i:
	if 2489 <= uint64(d) {
		goto m
	}
	g = 0
n:
	ab = g + 19
	aF = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[4])))
	if aF < b {
		goto o
	}
	h = g
p:
	ac = h + 10
	aG = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[4])))
	if aG < b {
		goto q
	}
	i = h
r:
	ad = i + 5
	aH = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[4])))
	if aH < b {
		goto s
	}
	j = i
t:
	ae = 2
	af = j + ae
	aI = *(*int32)(unsafe.Add(a, uint32(af<<(uint(ae)%32))+uint32(_consts[4])))
	if aI < b {
		goto u
	}
	k = j
v:
	ag = k + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[4])))
	if aJ < b {
		goto w
	}
	l = k
x:
	ah = l + 1
	aK = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[4])))
	if aK < b {
		goto y
	}
	ai = l
z:
	aL = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[4])))
	I = H - base.I64_extend_i32_u(base.B2i32(aL == b-1))
	goto j
m:
	g = 39
	goto n
o:
	h = ab
	goto p
q:
	i = ac
	goto r
s:
	j = ad
	goto t
u:
	k = af
	goto v
w:
	l = ag
	goto x
y:
	ai = ah
	goto z
k:
	if 2488 <= uint64(d) {
		goto A
	}
	n = 0
B:
	aj = n + 19
	aM = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[4])))
	if b < aM {
		goto C
	}
	o = aj
D:
	ak = o + 10
	aN = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[4])))
	if b < aN {
		goto E
	}
	p = ak
F:
	al = p + 5
	aO = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[4])))
	if b < aO {
		goto G
	}
	q = al
H:
	am = 2
	an = q + am
	aP = *(*int32)(unsafe.Add(a, uint32(an<<(uint(am)%32))+uint32(_consts[4])))
	if b < aP {
		goto I
	}
	r = an
J:
	ao = r + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[4])))
	if b < aQ {
		goto K
	}
	s = ao
L:
	ap = s + 1
	aR = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[4])))
	if b < aR {
		goto M
	}
	aq = ap
N:
	aS = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[4])))
	if aS != b {
		goto l
	}
	as = b + 1
	f = 1
	goto b
A:
	n = 39
	goto B
C:
	o = n
	goto D
E:
	p = o
	goto F
G:
	q = p
	goto H
I:
	r = q
	goto J
K:
	s = r
	goto L
M:
	aq = s
	goto N
e:
	if 2489 <= uint32(c) {
		goto O
	}
	u = 0
P:
	au = u + 19
	aT = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[4])))
	if aT < c {
		goto Q
	}
	v = u
R:
	av = v + 10
	aU = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[4])))
	if aU < c {
		goto S
	}
	w = v
T:
	aw = w + 5
	aV = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[4])))
	if aV < c {
		goto U
	}
	x = w
V:
	ax = 2
	ay = x + ax
	aW = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(ax)%32))+uint32(_consts[4])))
	if aW < c {
		goto W
	}
	y = x
X:
	az = y + 1
	aX = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[4])))
	if aX < c {
		goto Y
	}
	z = y
Z:
	aA = z + 1
	aY = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[4])))
	if aY < c {
		goto aa
	}
	aB = z
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[4])))
	W = V - base.I64_extend_i32_u(base.B2i32(aZ == c-1))
	goto f
O:
	u = 39
	goto P
Q:
	v = au
	goto R
S:
	w = av
	goto T
U:
	x = aw
	goto V
W:
	y = ay
	goto X
Y:
	z = az
	goto Z
aa:
	aB = aA
	goto ab
g:
	aa = Y*Z - Z
	goto h
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bN, t, r, u, aa, ab, ac, n, c, ad, d, ae, af, ag, ah int32
	var ai, aj, ak, al, am, i, j, an, o, p, ao, ap, aq, ar, A, B int32
	var as, v, C, at, au, w, av, f, aw, k, D, ax, E, ay, az, F int32
	var aA, aB, x, aC, aD, aE, aF, G, aG, aH, aI, aJ, aK, aL, H, aM int32
	var aN, aO, aP, g, aQ, s, bO, y, bP, aR, aS, bQ, bR, h, aT, bS int32
	var aU, z, aV, bT, l, q, aW, aX, bU, bV, aY, bW, bX, bY, aZ, bZ int32
	var b0, e, a0, b1, I, a1, b2, J, a2, b3, K, a3, b4, L, a4, a5 int32
	var b5, N, a6, b6, O, a7, b7, a8, b8, P, b9, a9, ba, ca, bb, Q int32
	var R, cb, bc, cc, bd, cd, S, be, ce, cf, T, bf, U, cg, bg, bh int32
	var ch, bi int32
	var ci, cj, ck, bj, bk, bl, bm, bn, V, bo, bp, bq, br, W, cl, cm int64
	var cn, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, co, bC, cp, bD, bE int64
	var cq, bF, bG, bH, bI, X, cr, cs, bJ, Y, ct, cu, cv, cw, cx, bK int64
	var cy, bL, bM int64
	_ = bP
	Z = l0 & 255
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Z == bN {
		goto o
	}
p:
	bR = m.G0
	h = bR - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 21525133
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 21525188
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	bS = m.G0
	aU = 16
	z = bS - aU
	m.G0 = z
	aV = h + 20
	cn = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = cn
	bT = m.G0
	l = bT - aU
	m.G0 = l
	q = z + 4
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX&aT != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+9)))
	m.StepsLeft = b - 1
	Fn535(m, l, 25335264, bY, bZ, b0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cx = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	bK = 10631
	cy = base.I64_div_s(cx*bK-bK, int64(30))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	bL = base.I64_extend_i32_u(int32(uint32(U) >> 13))
	if U&4096 != 0 {
		goto s
	}
	bM = bL
t:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	bg = 1
	bh = -1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	bi = ch - bg
	m.StepsLeft = b
	return cy + bM + base.I64_extend_i32_u(cg-bg)&255 + base.I64_extend_i32_u(base.I32_popcnt(U&int32(int64(bh<<(uint(bi&15)%32))^int64(bh)))+bi&255*29) + 227015
u:
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	bf = base.I32_div_s(T, int32(4))
	m.StepsLeft = b
	return cv + (base.I64_extend_i32_s(T)*365 + cw*30) + base.I64_extend_i32_s((T-bf<<2)>>31+bf) + 103209
v:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	bd = -1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	S = 1
	be = cd - S
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	bJ = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	Y = bJ + 2147483999
	ct = base.I64_div_u_s(Y, int64(100))
	cu = base.I64_div_u_s(Y, int64(400))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	m.StepsLeft = b
	return base.I64_extend_i32_u(base.I32_popcnt(cc&int32(int64(bd<<(uint(be&15)%32))^int64(bd)))+be&255*29) + (base.I64_extend_i32_u(int32(uint32(ce)>>(uint(S)%32))) + (bJ*365 - ct + int64(uint64(Y)>>2) + cu) + base.I64_extend_i32_u(cf-S)&255) - 520765216
w:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 3 <= uint32(R) {
		goto x
	}
	if R != 1 {
		goto y
	}
	bG = 0
z:
	bH = bG
A:
	bI = base.I64_extend_i32_s(Q)
	X = bI + 2147483999
	cr = base.I64_div_u_s(X, int64(100))
	cs = base.I64_div_u_s(X, int64(400))
	m.StepsLeft = b
	return bH + (cq + (bI*365 - cr + int64(uint64(X)>>2) + cs)) - 520765235
B:
	co = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	bC = 10631
	cp = base.I64_div_s(co*bC-bC, int64(30))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	bD = base.I64_extend_i32_u(int32(uint32(P) >> 13))
	if P&4096 != 0 {
		goto C
	}
	bE = bD
D:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	a9 = 1
	ba = -1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	bb = ca - a9
	m.StepsLeft = b
	return cp + bE + base.I64_extend_i32_u(b9-a9)&255 + base.I64_extend_i32_u(base.I32_popcnt(P&int32(int64(ba<<(uint(bb&15)%32))^int64(ba)))+bb&255*29) + 227015
E:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	bs = base.I64_extend_i32_s(e)
	bt = bs<<3 + 21
	bu = 33
	bv = base.I64_div_s(bt, bu)
	bw = bs*365 + bv + (bt-bv*bu)>>63 + 226530
	if 1502 < e {
		goto F
	}
	bx = bw
G:
	by = 255
	bz = base.I64_extend_i32_u(a0) & by
	bA = 31
	if uint32(a0&255) < 8 {
		goto H
	}
	bB = bz*30 - 24
I:
	m.StepsLeft = b
	return bx + (base.I64_extend_i32_u(b1)&by + bB) - 1
o:
	switch Z - 1 {
	case 0, 2:
		goto v
	case 1, 3:
		goto u
	default:
		goto w
	case 5:
		goto J
	case 6:
		goto K
	case 7:
	case 8, 9:
		goto r
	case 13:
		goto E
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if bQ == l1&255 {
		goto B
	}
	goto p
K:
	C = l2 + 4
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	w = au + 78
	av = base.I32_rem_s(w, int32(25))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if uint32(f) < 2 {
		g = at
		goto a
	}
	if av != 0 {
		goto L
	}
	aw = 15
M:
	if aw&w != 0 {
		goto N
	}
	k = 31
O:
	if f == 2 {
		g = k
		goto a
	}
	if uint32(f) < 4 {
		goto P
	}
	if f == 4 {
		goto Q
	}
	if uint32(f) < 6 {
		goto R
	}
	if f == 6 {
		goto S
	}
	D = k + 155
	if uint32(f) < 8 {
		g = D
		goto a
	}
	ax = 7
	E = f - ax
	ay = E & 3
	if 11 <= uint32(f) {
		goto T
	}
	aI = D
	aJ = ax
U:
	aK = 0
	aL = aI
	H = aJ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H&255) < 13 {
		goto W
	}
	aM = 0
X:
	aN = aL + aM
	aO = 1
	aP = aK + aO
	if aP&255 != ay {
		aK = aP
		aL = aN
		H = H + aO
		goto V
	}
	g = aN
a:
	if av != 0 {
		goto Y
	}
	aQ = 15
Z:
	if aQ&w != 0 {
		goto aa
	}
	s = 366
ab:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	y = g + bO + 80
	bP = base.B2i32(uint32(s) < uint32(y&65535))
	if uint32(s) < uint32(y&65535) {
		goto ac
	}
	aR = w
ad:
	br = base.I64_extend_i32_s(aR)
	if uint32(s) < uint32(y&65535) {
		goto ae
	}
	aS = 0
af:
	W = br + 2147483999
	cl = base.I64_div_u_s(W, int64(100))
	cm = base.I64_div_u_s(W, int64(400))
	m.StepsLeft = b
	return br*365 + base.I64_extend_i32_u(y-aS)&65535 - cl + int64(uint64(W)>>2) + cm - 520765235
J:
	t = l2 + 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	ci = *(*int64)(unsafe.Add(a, uint32(r<<3)+uint32(_consts[5])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	cj = int64(*(*int32)(unsafe.Add(a, uint32(t))))
	if uint32(r) <= 6 {
		n = u
		goto e
	}
	aa = 255
	ab = u & aa
	ac = 6
	switch (base.B2i32(uint32(ac) < uint32(ab)) - base.B2i32(uint32(ab) < uint32(ac))) & aa {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		n = u
	}
e:
	c = 1
	ad = c << (uint(r) % 32)
	if ad&10578 != 0 {
		goto ai
	}
	if ad&5281 != 0 {
		goto aj
	}
	d = 0
ak:
	switch n&255 - 1 {
	case 0:
		o = 0
		p = d
		goto c
	case 1:
		an = d
		goto f
	case 2:
		ak = d
		al = 59
		goto g
	case 3:
		ae = d
		goto h
	case 4:
		af = d
		goto i
	case 5:
		i = 148
		j = d
		goto b
	case 6:
		am = d
		goto j
	case 7:
		ag = d
		goto k
	case 8:
		ah = d
		goto l
	case 9:
		ai = d
		goto m
	case 10:
		aj = d
		goto n
	default:
		ap = d
	}
al:
	aq = 325
	ar = n & 255
	if uint32(ar) <= 3 {
		goto am
	}
	A = base.I32_extend8_s(ap) + aq
an:
	if uint32(ar) < 6 {
		v = A
		goto d
	}
	B = A
ao:
	if 6 < uint32(r) {
		goto ap
	}
	as = B
aq:
	v = as
d:
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	bj = cj*235 - 234
	bk = 19
	bl = base.I64_div_s(bj, bk)
	bm = 63
	bn = ((bj-bl*bk)>>(uint(bm)%64)+bl)*765433 + 31524
	V = 181440
	bo = base.I64_div_s(bn, V)
	bp = bn - bo*V
	bq = bp >> (uint(bm) % 64)
	m.StepsLeft = b
	return ck + (ci + (bq+bo+base.I64_extend_i32_u(base.B2i32(174959 < bq&V+bp)))*7 + base.I64_extend_i32_u(v)&65535) - 1373430
c:
	if 3 < uint32(n&255) {
		goto ar
	}
	ao = 0
as:
	v = o + base.I32_extend8_s(ao)
	goto d
f:
	o = 30
	p = an
	goto c
b:
	B = i + base.I32_extend8_s(j)
	goto ao
j:
	i = 177
	j = am
	goto b
g:
	o = al
	p = ak
	goto c
n:
	i = 295
	j = aj
	goto b
m:
	i = 266
	j = ai
	goto b
l:
	i = 236
	j = ah
	goto b
k:
	i = 207
	j = ag
	goto b
i:
	o = 118
	p = af
	goto c
h:
	o = 89
	p = ae
	goto c
ai:
	switch n&255 - 1 {
	case 0:
		o = 0
		p = c
		goto c
	case 1:
		an = c
		goto f
	case 2:
		ak = c
		al = 60
		goto g
	case 3:
		ae = c
		goto h
	case 4:
		af = c
		goto i
	case 5:
		i = 148
		j = c
		goto b
	case 6:
		am = c
		goto j
	case 7:
		ag = c
		goto k
	case 8:
		ah = c
		goto l
	case 9:
		ai = c
		goto m
	case 10:
		aj = c
		goto n
	default:
		ap = c
		goto al
	}
ag:
	v = base.I32_extend8_s(base.I32_wrap_i64(int64(base.Ui64(int64(561859014951423))>>(uint(base.I64_extend_i32_u(r-7)&255<<3)%64)))) + 148
	goto d
ah:
	n = u - 1
	goto e
aj:
	d = 255
	goto ak
ar:
	ao = p
	goto as
am:
	A = aq
	goto an
ap:
	as = B + 30
	goto aq
L:
	aw = 3
	goto M
N:
	k = 30
	goto O
P:
	g = k + 31
	goto a
Q:
	g = k + 62
	goto a
R:
	g = k + 93
	goto a
S:
	g = k + 124
	goto a
T:
	az = 7
	F = az
	aA = D
	aB = at
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = F & 255
	if uint32(x) < 13 {
		goto au
	}
	aC = 0
av:
	if uint32(x) < 12 {
		goto aw
	}
	aD = 0
ax:
	if uint32(x) < 11 {
		goto ay
	}
	aE = 0
az:
	if uint32(x) < 10 {
		goto aA
	}
	aF = 0
aB:
	G = aA + aC + aD + aE + aF
	aG = 4
	aH = aB + aG
	if aH&255 != E&252 {
		F = F + aG
		aA = G
		aB = aH
		goto at
	}
	if ay == 0 {
		g = G
		goto a
	}
	aI = G
	aJ = E&-4 + az
	goto U
au:
	aC = 30
	goto av
aw:
	aD = 30
	goto ax
ay:
	aE = 30
	goto az
aA:
	aF = 30
	goto aB
W:
	aM = 30
	goto X
Y:
	aQ = 3
	goto Z
aa:
	s = 365
	goto ab
ac:
	aR = au + 79
	goto ad
ae:
	aS = s
	goto af
q:
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = int32(uint32(aX) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+9)))
	m.StepsLeft = b - 1
	Fn535(m, l, 25335236, bV, bW, bX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 2489 <= uint32(e) {
		goto aC
	}
	I = 0
aD:
	a1 = I + 19
	b2 = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[4])))
	if b2 < e {
		goto aE
	}
	J = I
aF:
	a2 = J + 10
	b3 = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[4])))
	if b3 < e {
		goto aG
	}
	K = J
aH:
	a3 = K + 5
	b4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[4])))
	if b4 < e {
		goto aI
	}
	L = K
aJ:
	a4 = 2
	a5 = L + a4
	b5 = *(*int32)(unsafe.Add(a, uint32(a5<<(uint(a4)%32))+uint32(_consts[4])))
	if b5 < e {
		goto aK
	}
	N = L
aL:
	a6 = N + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[4])))
	if b6 < e {
		goto aM
	}
	O = N
aN:
	a7 = O + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[4])))
	if b7 < e {
		goto aO
	}
	a8 = O
aP:
	b8 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[4])))
	bx = bw - base.I64_extend_i32_u(base.B2i32(b8 == e-1))
	goto G
aC:
	I = 39
	goto aD
aE:
	J = a1
	goto aF
aG:
	K = a2
	goto aH
aI:
	L = a3
	goto aJ
aK:
	N = a5
	goto aL
aM:
	O = a6
	goto aN
aO:
	a8 = a7
	goto aP
H:
	bB = bz*bA - bA
	goto I
C:
	bE = 0 - bD
	goto D
x:
	cb = base.I32_rem_s(Q, int32(25))
	if cb != 0 {
		goto aQ
	}
	bc = 15
aR:
	if bc&Q != 0 {
		goto aS
	}
	bF = 60
aT:
	bH = (int64(uint64(base.I64_extend_i32_u(R)*979+2094233)>>5) + bF) & 65535
	goto A
aQ:
	bc = 3
	goto aR
aS:
	bF = 59
	goto aT
y:
	bG = 31
	goto z
s:
	bM = 0 - bL
	goto t
}
func Fn474(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ak, b, v, n, w, o, p, x, y, z, d, al, am, A, B int32
	var C, e, D, E, F, G, H, an, ao, q, I, f, J, K, L, N int32
	var O, ap, aq, r, s, P, g, Q, h, ar, as, R, S, T, i, U int32
	var V, W, X, Y, at, au, j, Z, aa, k, ab, ac, ad, ae, af, ag int32
	var av, aw, t, ah, ai, ax, ay, aj, l int32
	u = 0
	ak = m.G0
	b = ak - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 128
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch w {
	case 0:
		l = n
		goto a
	case 1:
		g = u
		goto c
	default:
	}
	o = w
	p = u
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = b + 13
	y = int32(uint32(o) >> 1)
	z = y + p
	d = v + z*6
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+3)))
	*(*uint16)(unsafe.Add(a, uint32(b)+11)) = uint16(am)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(B)
	C = A | B<<16
	e = 8
	D = 65535
	E = (C<<(uint(e)%32) | int32(uint32(C&65280)>>(uint(e)%32))) & D
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	G = (F<<(uint(e)%32) | int32(uint32(F)>>(uint(e)%32))) & D
	if E != G {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	q = an - ao
f:
	if q != 0 {
		r = q
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+11)))
	f = 8
	J = 65535
	K = (I<<(uint(f)%32) | int32(uint32(I)>>(uint(f)%32))) & J
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+3)))
	N = (L<<(uint(f)%32) | int32(uint32(L)>>(uint(f)%32))) & J
	if K != N {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	r = ap - aq
b:
	if 0 < r {
		goto h
	}
	s = z
i:
	P = o - y
	if 1 < uint32(P) {
		o = P
		p = s
		goto d
	}
	g = s
c:
	Q = 5
	h = v + g*6
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+Q))))
	*(*uint8)(unsafe.Add(a, uint32(b+Q))) = uint8(ar)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(h)+3)))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(as)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(S)
	T = R | S<<16
	i = 8
	U = 65535
	V = (T<<(uint(i)%32) | int32(uint32(T&65280)>>(uint(i)%32))) & U
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	X = (W<<(uint(i)%32) | int32(uint32(W)>>(uint(i)%32))) & U
	if V != X {
		goto j
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	j = at - au
k:
	if j != 0 {
		goto l
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	k = 8
	ab = 65535
	ac = (aa<<(uint(k)%32) | int32(uint32(aa)>>(uint(k)%32))) & ab
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+3)))
	ae = (ad<<(uint(k)%32) | int32(uint32(ad)>>(uint(k)%32))) & ab
	if ac != ae {
		goto m
	}
	ag = 5
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+ag))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	t = av - aw
n:
	ah = 0
	ai = base.B2i32(ah < t) - base.B2i32(t < ah)
o:
	if ai != 0 {
		l = n
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ax) <= uint32(g) {
		l = n
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ay+g<<2)))
	if aj&255 != 128 {
		l = aj
		goto a
	}
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return l
e:
	if uint32(E) < uint32(G) {
		goto p
	}
	H = 1
q:
	q = H
	goto f
p:
	H = -1
	goto q
g:
	if uint32(K) < uint32(N) {
		goto r
	}
	O = 1
s:
	r = O
	goto b
r:
	O = -1
	goto s
h:
	s = p
	goto i
j:
	if uint32(V) < uint32(X) {
		goto t
	}
	Y = 1
u:
	j = Y
	goto k
t:
	Y = -1
	goto u
l:
	Z = 0
	ai = base.B2i32(Z < j) - base.B2i32(j < Z)
	goto o
m:
	if uint32(ac) < uint32(ae) {
		goto v
	}
	af = 1
w:
	t = af
	goto n
v:
	af = -1
	goto w
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	b = R - 240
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
	k = b + 208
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
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(U)
	if h&16384 != 0 {
		goto j
	}
	v = 120
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+209)) = uint8(v)
	d = b + 208 | 2
a:
	m.StepsLeft = c - 1
	Fn736(m, b+200, d, b+232, l4, u)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+200))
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	switch O - 43 {
	case 0, 2:
		goto x
	default:
	}
	P = b + 208
	if base.B2i32(O != 48)|base.B2i32(e-P < 2) != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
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
	Fn748(m, b+208, j, e, Q, b+12, b+8, r)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn806(m, r)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	aa = Fn749(m, l1, Q, Y, Z, l2, l3)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 240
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
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(T)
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
	j = b + 208
	goto c
w:
	if N != 16 {
		goto b
	}
	j = e
	goto c
x:
	j = b + 208 | 1
	goto c
}
func Fn948(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, O, b, as, f, e, q, P, h, Q, r, R, i, S, T int32
	var U, s, V, at, j, t, W, u, X, Y, v, w, Z, aa, ab, ac int32
	var x, au, y, ad, ae, z, A, B, k, af, C, D, l, ag, ah, E int32
	var ai, av, n, F, aj, G, ak, aw, al, ax, H, I, am, J, an, K int32
	var ao, o, L, ap, N, g, aq, ar int32
	_, _, _, _ = as, at, av, ax
	if l1 != 0 {
		goto d
	}
	ar = l0
e:
	m.StepsLeft = c
	return ar
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = 16711935
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	as = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto f
	}
	f = base.I32_rotr(p, int32(24))&O | base.I32_rotr(p&O, int32(8))
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(int32(uint32(e)>>2)) <= uint32(f) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = 16711935
	if b == -1794895138 {
		goto h
	}
	h = base.I32_rotr(q, int32(24))&P | base.I32_rotr(q&P, int32(8))
i:
	Q = e - f<<2
	if uint32(Q) <= uint32(h) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = 16711935
	if b == -1794895138 {
		goto j
	}
	i = base.I32_rotr(r, int32(24))&R | base.I32_rotr(r&R, int32(8))
k:
	if base.B2i32(uint32(Q) <= uint32(i))|(h|i)&3 != 0 {
		goto a
	}
	S = d + h&-4
	T = f & -2
	U = S + T<<2
	s = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = 16711935
	at = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto l
	}
	j = base.I32_rotr(s, int32(24))&V | base.I32_rotr(s&V, int32(8))
m:
	if uint32(e) <= uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	W = 16711935
	if b == -1794895138 {
		goto n
	}
	u = base.I32_rotr(t, int32(24))&W | base.I32_rotr(t&W, int32(8))
o:
	if uint32(e-j) <= uint32(u) {
		goto a
	}
	X = int32(uint32(f) >> 1)
	Y = j
	v = f
	w = X
	Z = X
	aa = u
	ab = T
	ac = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = Y + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x+aa))))
	if au != 0 {
		g = 0
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(y == 0)|base.B2i32(y != ad) != 0 {
		C = y
		D = ad
		goto c
	}
	ae = 1
	z = l0 + ae
	A = x + ae
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if k == 0 {
		C = k
		D = B
		goto c
	}
	af = 1
	if k == B {
		z = z + af
		A = A + af
		goto q
	}
	C = k
	D = B
c:
	l = C - D
	if l == 0 {
		goto r
	}
	if v == 1 {
		g = 0
		goto b
	}
	ax = base.B2i32(l < 0)
	if l < 0 {
		goto s
	}
	H = Z
t:
	if l < 0 {
		goto u
	}
	I = v - w
v:
	am = int32(uint32(I) >> 1)
	J = H + am
	an = S + J<<3
	K = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = 16711935
	if b == -1794895138 {
		goto w
	}
	o = base.I32_rotr(K, int32(24))&ao | base.I32_rotr(K&ao, int32(8))
x:
	if uint32(e) <= uint32(o) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 16711935
	if b == -1794895138 {
		goto y
	}
	N = base.I32_rotr(L, int32(24))&ap | base.I32_rotr(L&ap, int32(8))
z:
	if uint32(N) < uint32(e-o) {
		Y = o
		v = I
		w = am
		Z = J
		aa = N
		ab = J << 1
		ac = H
		goto p
	}
a:
	g = 0
b:
	if g != 0 {
		goto A
	}
	aq = l0
B:
	ar = aq
	goto e
f:
	f = p
	goto g
h:
	h = q
	goto i
j:
	i = r
	goto k
l:
	j = s
	goto m
n:
	u = t
	goto o
r:
	ag = 2
	ah = d + int32(uint32(i)>>2)<<(uint(ag)%32) + ab<<(uint(ag)%32)
	E = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = 16711935
	av = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto C
	}
	n = base.I32_rotr(E, int32(24))&ai | base.I32_rotr(E&ai, int32(8))
D:
	if uint32(e) <= uint32(n) {
		g = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = 16711935
	if b == -1794895138 {
		goto E
	}
	G = base.I32_rotr(F, int32(24))&aj | base.I32_rotr(F&aj, int32(8))
F:
	if uint32(e-n) <= uint32(G) {
		goto a
	}
	ak = n + d
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ak+G))))
	if aw != 0 {
		goto G
	}
	al = ak
H:
	g = al
	goto b
C:
	n = E
	goto D
E:
	G = F
	goto F
G:
	al = 0
	goto H
s:
	H = ac
	goto t
u:
	I = w
	goto v
w:
	o = K
	goto x
y:
	N = L
	goto z
A:
	aq = g
	goto B
}
func Fn991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, d, i, a, e, f, g, j int32
	h = m.G0
	d = h - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	i = m.G0
	a = i - 144
	m.G0 = a
	if l1 != 0 {
		e = l0
	} else {
		e = a + 142
	}
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = e
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - base.B2i32(l1 != f)
	base.MemoryFill(m, a, f, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(f)
	g = -1
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 467
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	m.StepsLeft = c - 1
	j = Fn1052(m, a, l2, l3)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 144
	m.G0 = d + 16
	m.StepsLeft = c
	return j
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cc, aV, aW, am, an, N, ag, v, cd, H, O, ce, cf, cg, ao, ch int32
	var ci, cj, r, ap, aX, aY, aZ, a0, u, I, aq, ck, cl, P, a1, a2 int32
	var cm, cn, g, co, a3, ah, p, e, cp, w, ar, cq, cr, Q, a4, a5 int32
	var a6, a7, a8, as, R, x, S, a9, ba, bb, bc, k, bd, be, cs, ct int32
	var cu, cv, at, au, c, i, T, cw, cx, cy, bf, cz, bg, bh, cA, cB int32
	var ai, U, y, av, cC, cD, V, bi, bj, bk, bl, bm, aw, W, z, X int32
	var bn, bo, l, bp, bq, cE, cF, cG, cH, ax, ay, s, az, br, bs, bt int32
	var cI, aA, bu, bv, J, aB, bw, bx, by, cJ, A, aC, cK, bz, bA, bB int32
	var B, aD, aE, aF, K, aj, bC, cL, h, bD, ak, q, f, cM, C, aG int32
	var cN, cO, Y, bE, bF, bG, bH, bI, aH, Z, D, aa, bJ, bK, bL, bM int32
	var n, bN, bO, cP, cQ, cR, cS, aI, aJ, d, j, ab, cT, cU, cV, bP int32
	var cW, bQ, bR, cX, cY, al, ac, E, aK, cZ, c0, ad, bS, bT, bU, bV int32
	var bW, aL, ae, F, af, bX, bY, o, bZ, b0, c1, c2, c3, c4, aM, aN int32
	var t, aO, b1, b2, b3, c5, aP, b4, b5, L, aQ, b6, b7, b8, c6, G int32
	var aR, c7, b9, ca, cb, c8, c9, aS, aT, aU int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cq, ct, cx, cA, cC, cF, cN, cQ, cU, cX, cZ, c2
	if l1 == 16 {
		goto v
	}
	aV = 28
	if l1&3 != 0 {
		aU = aV
		goto g
	}
	aW = int32(uint32(l1) >> 2)
	if base.B2i32(aW == 0)|base.B2i32(1 < uint32(base.I32_popcnt(aW))) != 0 {
		aU = aV
		goto g
	}
	if uint32(-64-l1) < uint32(l2) {
		goto w
	}
	am = 16
	if uint32(l1) <= uint32(am) {
		goto x
	}
	an = l1
y:
	if uint32(an) <= 16 {
		goto z
	}
	N = an
A:
	if N&(N-1) == 0 {
		goto B
	}
	ag = 32
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) < uint32(N) {
		ag = ag << 1
		goto C
	}
	v = ag
D:
	if uint32(-64-v) <= uint32(l2) {
		goto E
	}
	if uint32(l2) < 11 {
		goto F
	}
	H = (l2 + 19) & -16
G:
	m.StepsLeft = b - 1
	O = Fn1061(m, v+H+12)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		aS = 0
		goto h
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if ce&2 == 0 {
		goto i
	}
	cf = 0
	cg = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[7])), base.Ui32(int32(1))))
	if cg == cf {
		goto i
	}
	ao = 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	if ch == 0 {
		goto I
	}
J:
	if ao&63 == 0 {
		goto K
	}
L:
	ao = ao + 1
	goto H
g:
	m.StepsLeft = b
	return aU
p:
	if aT == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	aU = 0
	goto g
v:
	m.StepsLeft = b - 1
	cc = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	aT = cc
	goto p
w:
	m.StepsLeft = b
	return 48
h:
	aT = aS
	goto p
x:
	an = am
	goto y
z:
	N = am
	goto A
B:
	v = N
	goto D
E:
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(cd+40))) = 48
	aS = 0
	goto h
F:
	H = 16
	goto G
i:
	r = O - 8
	if (v-1)&O == 0 {
		goto N
	}
	ap = O - 4
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	aY = 0
	aZ = (v+O-1)&(aY-v) - 8
	if uint32(aZ-r) <= 15 {
		goto O
	}
	a0 = aY
P:
	u = aZ + a0
	I = u - r
	aq = aX&-8 - I
	if aX&3 == 0 {
		goto Q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = 1
	a1 = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq | cl&P | a1
	a2 = u + aq
	cm = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cm | P
	cn = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = I | cn&P | a1
	g = r + I
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = co | P
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a3&P != 0 {
		c = r
		i = I
		goto a
	}
	if a3&2 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	p = ah + I
	e = r - ah
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	if e != cp {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = 3
	if bb&bc != bc {
		c = e
		i = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bb & -2
	*(*int32)(unsafe.Add(a, _consts[9])) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p | 1
d:
	B = u
q:
	aD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aD&3 == 0 {
		goto b
	}
	aE = aD & -8
	if uint32(aE) <= uint32(H+16) {
		goto b
	}
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = H | aD&aF | 2
	K = B + H
	aj = aE - H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj | 3
	bC = B + aE
	cL = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = cL | aF
	h = K + aj
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bD&aF != 0 {
		d = K
		j = aj
		goto c
	}
	if bD&2 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	q = ak + aj
	f = K - ak
	cM = *(*int32)(unsafe.Add(a, _consts[8]))
	if f != cM {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = 3
	if bL&bM != bM {
		d = f
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bL & -2
	*(*int32)(unsafe.Add(a, _consts[9])) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q | 1
b:
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if c8&2 != 0 {
		goto T
	}
U:
	aS = B + 8
	goto h
I:
	ci = 0
	cj = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[7])), base.Ui32(int32(1))))
	if cj == ci {
		goto i
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto L
N:
	B = r
	goto q
O:
	a0 = v
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ck + I
	B = u
	goto q
j:
	goto d
a:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&2 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T & -2
	*(*int32)(unsafe.Add(a, uint32(c+i))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	s = i
W:
	if uint32(s) <= 255 {
		goto X
	}
	if uint32(s) <= 16777215 {
		goto Y
	}
	J = 31
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aB = J << 2
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	bx = int32(1) << (uint(J) % 32)
	if bw&bx == 0 {
		goto aa
	}
	if J != 31 {
		goto ab
	}
	by = 0
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	A = cJ
	aC = s << (uint(by) % 32)
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cK&-8 == s {
		goto ae
	}
	bz = A + int32(uint32(aC)>>29)&4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bA != 0 {
		A = bA
		aC = aC << 1
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bz+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto d
l:
	if Q == 0 {
		c = e
		i = p
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = bd << 2
	cs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11])))
	if cs == e {
		goto af
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if e == cv {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = k
ah:
	if k == 0 {
		c = e
		i = p
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if at != 0 {
		goto aj
	}
ak:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if au == 0 {
		c = e
		i = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = k
	c = e
	i = p
	goto a
al:
	k = 0
	goto l
am:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = w
	c = e
	i = p
	goto a
R:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ah) <= 255 {
		goto an
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != w {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != 0 {
		goto ap
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a6 == 0 {
		goto al
	}
	a7 = a6
	a8 = e + 16
aq:
	R = a8
	S = a7
	as = R
	x = S
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if a9 != 0 {
		R = x + 20
		S = a9
		as = R
		x = S
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ba != 0 {
		R = x + 16
		S = ba
		as = R
		x = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	k = x
	goto l
an:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != ar {
		goto am
	}
	cq = 25952400
	cr = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = cr & base.I32_rotl(int32(-2), int32(uint32(ah)>>3))
	c = e
	i = p
	goto a
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a4
	k = w
	goto l
ap:
	a7 = a5
	a8 = e + 20
	goto aq
af:
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11]))) = k
	if k != 0 {
		goto ai
	}
	ct = 25952404
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = cu & base.I32_rotl(int32(-2), bd)
	c = e
	i = p
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = k
	goto ak
e:
	*(*int32)(unsafe.Add(a, uint32(c+U))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U | 1
	if c != bh {
		s = U
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = U
	goto d
m:
	if V == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = bp << 2
	cE = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[11])))
	if cE == g {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if g == cH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = l
at:
	if l == 0 {
		goto e
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ax != 0 {
		goto av
	}
aw:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ay == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = l
	goto e
ax:
	l = 0
	goto m
V:
	cw = *(*int32)(unsafe.Add(a, _consts[13]))
	if cw == g {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	if bh == g {
		goto az
	}
	U = T&-8 + i
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(T) <= 255 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if y != g {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bj != 0 {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bk == 0 {
		goto ax
	}
	bl = bk
	bm = g + 16
aD:
	W = bm
	X = bl
	aw = W
	z = X
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bn != 0 {
		W = z + 20
		X = bn
		aw = W
		z = X
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bo != 0 {
		W = z + 16
		X = bo
		aw = W
		z = X
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	l = z
	goto m
ay:
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	cx = 25952412
	cy = *(*int32)(unsafe.Add(a, _consts[14]))
	bf = cy + i
	*(*int32)(unsafe.Add(a, _consts[14])) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf | 1
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != cz {
		goto j
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bg
	*(*int32)(unsafe.Add(a, _consts[8])) = bg
	goto d
az:
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	cA = 25952408
	cB = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = cB + i
	*(*int32)(unsafe.Add(a, _consts[9])) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai | 1
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = ai
	goto d
aA:
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if av != y {
		*(*int32)(unsafe.Add(a, uint32(y)+8)) = av
		*(*int32)(unsafe.Add(a, uint32(av)+12)) = y
		goto e
	}
	cC = 25952400
	cD = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = cD & base.I32_rotl(int32(-2), int32(uint32(T)>>3))
	goto e
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bi
	l = y
	goto m
aC:
	bl = bj
	bm = g + 20
	goto aD
ar:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[11]))) = l
	if l != 0 {
		goto au
	}
	cF = 25952404
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = cG & base.I32_rotl(int32(-2), bp)
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = l
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = l
	goto aw
X:
	az = s & 248
	br = az + 25952440
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	bt = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bs&bt == 0 {
		goto aE
	}
	cI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	aA = cI
aF:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	goto d
aE:
	*(*int32)(unsafe.Add(a, _consts[12])) = int32(int64(bt) | int64(bs))
	aA = br
	goto aF
Y:
	bu = base.I32_clz(int32(uint32(s) >> 8))
	bv = 1
	J = int32(uint32(s)>>(uint(38-bu)%32))&bv | bu<<(uint(bv)%32) ^ 62
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11]))) = c
	*(*int32)(unsafe.Add(a, _consts[10])) = int32(int64(bw) | int64(bx))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 25952704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto d
ab:
	by = 25 - int32(uint32(J)>>1)
	goto ac
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	goto j
k:
	goto b
c:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab&2 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab & -2
	*(*int32)(unsafe.Add(a, uint32(d+j))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j | 1
	t = j
aH:
	if uint32(t) <= 255 {
		goto aI
	}
	if uint32(t) <= 16777215 {
		goto aJ
	}
	L = 31
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	aQ = L << 2
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	b7 = int32(1) << (uint(L) % 32)
	if b6&b7 == 0 {
		goto aL
	}
	if L != 31 {
		goto aM
	}
	b8 = 0
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	G = c6
	aR = t << (uint(b8) % 32)
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if c7&-8 == t {
		goto aP
	}
	b9 = G + int32(uint32(aR)>>29)&4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	if ca != 0 {
		G = ca
		aR = aR << 1
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b9+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto b
n:
	if Y == 0 {
		d = f
		j = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bO = bN << 2
	cP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[11])))
	if cP == f {
		goto aQ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if f == cS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = n
aS:
	if n == 0 {
		d = f
		j = q
		goto c
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aI != 0 {
		goto aU
	}
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aJ == 0 {
		d = f
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = n
	d = f
	j = q
	goto c
aW:
	n = 0
	goto n
aX:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = C
	d = f
	j = q
	goto c
S:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ak) <= 255 {
		goto aY
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != C {
		goto aZ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bF != 0 {
		goto a0
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bG == 0 {
		goto aW
	}
	bH = bG
	bI = f + 16
a1:
	Z = bI
	aa = bH
	aH = Z
	D = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bJ != 0 {
		Z = D + 20
		aa = bJ
		aH = Z
		D = aa
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bK != 0 {
		Z = D + 16
		aa = bK
		aH = Z
		D = aa
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	n = D
	goto n
aY:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C != aG {
		goto aX
	}
	cN = 25952400
	cO = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = cO & base.I32_rotl(int32(-2), int32(uint32(ak)>>3))
	d = f
	j = q
	goto c
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bE
	n = C
	goto n
a0:
	bH = bF
	bI = f + 20
	goto a1
aQ:
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[11]))) = n
	if n != 0 {
		goto aT
	}
	cQ = 25952404
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = cR & base.I32_rotl(int32(-2), bN)
	d = f
	j = q
	goto c
aR:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = n
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = n
	goto aV
f:
	*(*int32)(unsafe.Add(a, uint32(d+ac))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac | 1
	if d != bR {
		t = ac
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ac
	goto b
o:
	if ad == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b0 = bZ << 2
	c1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[11])))
	if c1 == h {
		goto a2
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if h == c4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = o
a4:
	if o == 0 {
		goto f
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ad
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aM != 0 {
		goto a6
	}
a7:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aN == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = o
	goto f
a8:
	o = 0
	goto o
aG:
	cT = *(*int32)(unsafe.Add(a, _consts[13]))
	if cT == h {
		goto a9
	}
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	if bR == h {
		goto ba
	}
	ac = ab&-8 + j
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(ab) <= 255 {
		goto bb
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if E != h {
		goto bc
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bT != 0 {
		goto bd
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bU == 0 {
		goto a8
	}
	bV = bU
	bW = h + 16
be:
	ae = bW
	af = bV
	aL = ae
	F = af
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bX != 0 {
		ae = F + 20
		af = bX
		aL = ae
		F = af
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bY != 0 {
		ae = F + 16
		af = bY
		aL = ae
		F = af
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	o = F
	goto o
a9:
	*(*int32)(unsafe.Add(a, _consts[13])) = d
	cU = 25952412
	cV = *(*int32)(unsafe.Add(a, _consts[14]))
	bP = cV + j
	*(*int32)(unsafe.Add(a, _consts[14])) = bP
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bP | 1
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != cW {
		goto k
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bQ
	*(*int32)(unsafe.Add(a, _consts[8])) = bQ
	goto b
ba:
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	cX = 25952408
	cY = *(*int32)(unsafe.Add(a, _consts[9]))
	al = cY + j
	*(*int32)(unsafe.Add(a, _consts[9])) = al
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al | 1
	*(*int32)(unsafe.Add(a, uint32(d+al))) = al
	goto b
bb:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aK != E {
		*(*int32)(unsafe.Add(a, uint32(E)+8)) = aK
		*(*int32)(unsafe.Add(a, uint32(aK)+12)) = E
		goto f
	}
	cZ = 25952400
	c0 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = c0 & base.I32_rotl(int32(-2), int32(uint32(ab)>>3))
	goto f
bc:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bS
	o = E
	goto o
bd:
	bV = bT
	bW = h + 20
	goto be
a2:
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[11]))) = o
	if o != 0 {
		goto a5
	}
	c2 = 25952404
	c3 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = c3 & base.I32_rotl(int32(-2), bZ)
	goto f
a3:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = o
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = o
	goto a7
aI:
	aO = t & 248
	b1 = aO + 25952440
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	b3 = int32(1) << (uint(int32(uint32(t)>>3)) % 32)
	if b2&b3 == 0 {
		goto bf
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	aP = c5
bg:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[15]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	goto b
bf:
	*(*int32)(unsafe.Add(a, _consts[12])) = int32(int64(b3) | int64(b2))
	aP = b1
	goto bg
aJ:
	b4 = base.I32_clz(int32(uint32(t) >> 8))
	b5 = 1
	L = int32(uint32(t)>>(uint(38-b4)%32))&b5 | b4<<(uint(b5)%32) ^ 62
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, _consts[10])) = int32(int64(b6) | int64(b7))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ + 25952704
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto b
aM:
	b8 = 25 - int32(uint32(L)>>1)
	goto aN
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cb
	goto k
T:
	c9 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[7])), uint32(c9))
	goto U
M:
	m.StepsLeft = b
	return 48
}
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, b, f, t, ak, u, al, v, am, w, x, y, an, z, A, B int32
	var k, h, C, D, E, ao, ap, F, G, aq, n, ar, as, H, at, l int32
	var au, av, i, I, aw, d, ax, J, ay, e, j, az, K, L, N, aA int32
	var O, P, Q, aB, R, S, T, U, aC, aD, V, W, o, aE, aF, aG int32
	var aH, X, Y, aI, aJ, aK, aL, Z, aM, aN, aO, aP, aa, ab, aQ, aR int32
	var aS, aT, aU, aV, ac, aW, aX, g, aY, aZ, a0, p int32
	var a1, q, ad, r, ae, a2, af, ag, s, ah, ai, a3 int64
	aj = m.G0
	b = aj - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ak&16 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(u-12))))
	if uint64(l3) < uint64(a1) {
		goto i
	}
	v = t
j:
	if 4294967295 < uint64(l3) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(am)))
	if base.B2i32(w == 25454128)|base.B2i32(w == 25454104) == 0 {
		goto b
	}
	x = base.I32_wrap_i64(l3)
	r = *(*int64)(unsafe.Add(a, uint32(f+16)))
	y = base.B2i32(r&4 == 0) & base.B2i32(uint32(x) < uint32(int32(uint32(base.I32_wrap_i64(r))>>5)))
	if y != 0 {
		goto k
	}
l:
	if y == 0 {
		goto b
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(au)
	p = 1
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return p
m:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(a0)
	p = 1
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	i = b + 12
	if uint64(l3) <= 2147483647 {
		goto o
	}
	aw = m.G0
	d = aw - 48
	m.G0 = d
	if uint64(l3) <= 4294967295 {
		goto p
	}
	J = d + 16
	if 10000000000 <= uint64(l3) {
		goto q
	}
	s = l3
	e = J
r:
	ah = 100000000
	ai = base.I64_div_u_s(s, ah)
	j = 1
	az = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai)<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(az)
	K = base.I32_wrap_i64(s - ai*ah)
	L = 1000000
	N = base.I32_div_u_s(K, L)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(aA)
	O = K - N*L
	P = 10000
	Q = base.I32_div_u_s(O, P)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aB)
	R = O - Q*P
	S = 65535
	T = 100
	U = base.I32_div_u_s(R&S, T)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32((R-U*T)&S<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(aD)
	V = e + 10
s:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	W = d + 16
	m.StepsLeft = c - 1
	o = Fn6707(m, l0, W, V-W, d+8)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto t
	}
u:
	m.G0 = d + 48
	if base.B2i32(o != 0) == 0 {
		g = 0
		goto a
	}
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if X != 0 {
		goto w
	}
x:
	m.StepsLeft = c - 1
	aI = Fn7006(m, l0, l1, i, b+3)
	a = m.M
	c = m.StepsLeft
	if aI != 0 {
		goto e
	}
	g = 0
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	p = g
	goto d
i:
	q = *(*int64)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(l3)<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = q
	ad = q & -4294967296
	if base.B2i32(base.I32_wrap_i64(q) != 1)&base.B2i32(ad == -506806140928) != 0 {
		goto n
	}
	if ad != -506806140928 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	v = al
	goto j
y:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = *(*int32)(unsafe.Add(a, uint32(f+24)))
	z = an + x<<3
	A = z + 16
	ae = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if ae&-4294967296 != -506806140928 {
		l = A
		goto c
	}
	B = base.I32_wrap_i64(ae)
	if uint32(B) < 15 {
		l = A
		goto c
	}
	if r&16 == 0 {
		goto z
	}
	k = B - 14
	h = *(*int32)(unsafe.Add(a, uint32(f+32)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = 48
	if D&E == E {
		goto A
	}
	F = 1023
	G = int32(uint32(D)>>11) & F
	if G != F {
		n = G
		goto f
	}
	m.StepsLeft = c - 1
	aq = Fn1125(m, C)
	a = m.M
	c = m.StepsLeft
	n = aq
f:
	if uint32(n) <= uint32(k) {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	H = int32(uint32(as)>>6) & 31
	if uint32(k) < uint32(H) {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = at + (k-H)<<3
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = a2
	goto l
A:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao-12)))
	n = ap
	goto f
B:
	l = h + k<<3 + 16
	goto c
o:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(l3)<<(uint(I)%32) | I
	goto v
p:
	m.StepsLeft = c - 1
	ax = Fn622(m, d+16, base.I32_wrap_i64(l3))
	a = m.M
	c = m.StepsLeft
	V = ax
	goto s
q:
	af = 10000000000
	ag = base.I64_div_u_s(l3, af)
	m.StepsLeft = c - 1
	ay = Fn622(m, J, base.I32_wrap_i64(ag))
	a = m.M
	c = m.StepsLeft
	s = l3 - ag*af
	e = ay
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	goto u
e:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aK == 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
g:
	ac = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aX = aW ^ ac
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aX)
	g = ac
	goto a
D:
	m.StepsLeft = c - 1
	aJ = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, i, b+3)
	a = m.M
	c = m.StepsLeft
	if aJ != 0 {
		goto e
	}
	g = 0
	goto a
w:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y != 0 {
		goto D
	}
	goto x
C:
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3 | -498216206336
	Z = b + 24
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if aa != 0 {
		goto E
	}
h:
	m.StepsLeft = c - 1
	aQ = Fn6978(m, l0, l1, Z, i, l5)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aQ != 0 {
		goto g
	}
	g = 0
	goto a
F:
	m.StepsLeft = c - 1
	aT = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, Z, i, l5)
	a = m.M
	c = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aT != 0 {
		goto g
	}
	g = 0
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto F
	}
	goto h
	goto h
}
func Fn1190(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var at, d, H, au, s, I, av, aw, J, ax, ay, az, aA, K, L, aB int32
	var t, u, aC, b, aD, aE, i, aF, aG, aH, aI, aJ, aK, N, aL, aM int32
	var aN, aO, O, P, Q, aP, R, aQ, aR, aS, aT, aU, v, aV, aW, aX int32
	var aY, aZ, k, a0, a1, a2, a3, a4, l, a5, a6, S, T, n, a7, e int32
	var o, a8, w, U, a9, V, W, ba, x, bb, p, X, y, Y, Z, bc int32
	var bd, aa, be, bf, bg, bh, h, bi, z, ab, ac, bj, ad, bk, A, ae int32
	var af, bl, bm, ag, ah, bn, r, B, ai, bo, C, bp, f, bq, br, aj int32
	var bs, bt, bu, D, ak, bv, g, bw, al, am, q, bx, E, j, F, by int32
	var bz, an, ao, bA, bB, bC, bD, bE, bF, G, bG, bH, ap, aq, ar int32
	var as int64
	at = m.G0
	d = at - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	au = *(*int32)(unsafe.Add(a, uint32(H)+72))
	s = *(*int32)(unsafe.Add(a, uint32(au+56)))
	I = *(*int32)(unsafe.Add(a, uint32(s)+872))
	if I != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if aw != 0 {
		goto m
	}
	J = H + 72
	m.StepsLeft = c - 1
	ax = Fn6632(m, l0, J, 4, 1)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+56)))
	K = aA
o:
	L = *(*int32)(unsafe.Add(a, uint32(K)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB
	t = 0
	if L == t {
		l = t
		goto c
	}
	u = 0
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	m.StepsLeft = c - 1
	i = Fn5881(m, l0, 25358736, aD, aE, u, 512)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if i == u {
		k = u
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aG&15 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[18])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	N = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + N
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN & 15
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	O = 0
	P = b + 32
	Q = 20
	m.StepsLeft = c - 1
	aP = Fn5466(m, l0, P, b+Q, b+N, Q, b+16)
	a = m.M
	c = m.StepsLeft
	if aP != 0 {
		goto q
	}
	v = O
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if v == 0 {
		k = O
		goto d
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = aZ
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	m.G0 = b + 48
	if k == 0 {
		l = t
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+56)))
	*(*int32)(unsafe.Add(a, uint32(a4)+872)) = k
	l = k
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	if l != 0 {
		goto f
	}
	ap = 0
	aq = T
	ar = S
s:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	m.G0 = d + 32
	m.StepsLeft = c
	return ap
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1311)))
	if a7 != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	bp = Fn3396(m, l0, 17)
	a = m.M
	c = m.StepsLeft
	f = bp
e:
	if f == 0 {
		goto g
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(bq))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 32
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 6
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25516624
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+796))
	if bs == br {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+248)) = f
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+796))
	if bu != 0 {
		goto u
	}
h:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = f
	aq = bH
	ar = bG
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 20
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	goto f
m:
	K = s
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	l = 0
	goto c
p:
	k = i
	goto d
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	aU = Fn5880(m, l0, aQ, int32(uint32(aR)>>6)&31, P, aS, aT, 0)
	a = m.M
	c = m.StepsLeft
	v = aU
	goto r
t:
	e = n + 1400
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	U = w + 88
	if uint32(U) <= uint32(a8) {
		goto v
	}
	x = 0
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	X = Fn3680(m, p)
	a = m.M
	c = m.StepsLeft
	if X == 99 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn3483(m, bf+832, X)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, _consts[19]))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bb+bg))))
	if bh != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = z + 8
	ac = z + 88
	if uint32(ac) <= uint32(bi) {
		goto x
	}
	m.StepsLeft = c - 1
	bk = Fn3680(m, h)
	a = m.M
	c = m.StepsLeft
	if bk != 99 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = A + 8
	af = A + 88
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bl) < uint32(af) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	*(*int32)(unsafe.Add(a, uint32(A))) = x | e
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	if ag != 200 {
		r = ae
		goto b
	}
	ah = ae
y:
	B = h
	ai = ah
z:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = e
	C = ai
i:
	f = C
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+1416))
	V = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+1416)) = V
	W = w + 8
	if V != 200 {
		f = W
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1408)) = ba
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = e
	f = W
	goto e
b:
	C = r
	goto i
w:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = y + 8
	Z = y + 88
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(bc) < uint32(Z) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	*(*int32)(unsafe.Add(a, uint32(y))) = x | e
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = bd + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	if aa != 200 {
		r = Y
		goto b
	}
	B = p
	ai = Y
	goto z
A:
	C = 0
	goto i
a:
	m.StepsLeft = c - 1
	bn = Fn3396(m, l0, 17)
	a = m.M
	c = m.StepsLeft
	r = bn
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(z))) = x | e
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = bj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	if ad == 200 {
		ah = ab
		goto y
	}
	r = ab
	goto b
u:
	D = d + 20
	ak = 0
	bv = m.G0
	g = bv - 16
	m.G0 = g
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	al = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+1100))
	if 1 < bx {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = E + 1
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+84))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1304)))
	if by != 0 {
		G = E
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if bz == 4 {
		G = E
		goto k
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bB, j, g+ao)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+1304)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(q)+160))
	G = bF - an
k:
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = G
j:
	m.G0 = g + 16
	goto h
	goto h
}
func Fn1412(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, j, d, q, C, aq, e, f, g, D, r, ar, as, at, au, av int32
	var aw, ax, ay, az, E, s, F, h, aA, aB, c, aC, i, G, t, H int32
	var k, I, J, K, L, u, N, O, P, aD, Q, R, S, T, U, v int32
	var w, x, V, aE, W, X, Y, y, z, Z, aF, aG, aa, ab, aH, aI int32
	var l, aJ, ac, aK, n, ad, aL, ae, af, aM, aN, aO, aP, aQ, ag, aR int32
	var ah, aS, aT, aU, o, p, aV, ai, A, B, aj, aW, aX, ak, al, aY int32
	var am, aZ, a0, a1 int32
	var an, ao int64
	_, _, _, _, _, _, _, _ = aJ, aP, aQ, aT, aU, aX, a0, a1
	ap = m.G0
	j = ap - 16
	m.G0 = j
	an = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if an&-4294967296 == -523986010112 {
		goto b
	}
	d = base.I32_wrap_i64(an)
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != 0 {
		goto f
	}
	n = q
g:
	ad = 0
	if base.B2i32(n == ad)|base.B2i32(n == d+16) == ad {
		goto h
	}
i:
	ag = l1 & -1048576
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aR == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	ao = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if ao&-4294967296 == -523986010112 {
		goto c
	}
	o = base.I32_wrap_i64(ao)
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if p != 0 {
		goto l
	}
m:
	al = l1 & -1048576
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if aY == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = j + 16
	m.StepsLeft = b
	return
f:
	aq = m.G1
	e = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = f & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		goto q
	}
	h = D
r:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aA != 1 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if aB == e {
		goto s
	}
	c = h + 128
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = -2
	t = *(*int32)(unsafe.Add(a, uint32(j+12)))
	H = t * -480352335
	if uint32(H) <= 1 {
		goto t
	}
	k = H & G
u:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = int32(uint32(k) >> (uint(I) % 32))
	K = J << 2
	L = i + K
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	if u == 0 {
		goto a
	}
	N = 32 - I
	if i != 0 {
		goto v
	}
	O = 0
w:
	P = i + O<<2
	if k == u&-2 {
		goto x
	}
y:
	Q = -1
	R = int32(int64(Q<<(uint(N)%32)) ^ int64(Q))
	S = R & (J + 1)
	T = i + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		goto a
	}
	v = 2
	w = U
	x = S
	V = T
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == w&-2 {
		goto A
	}
B:
	W = (v + x) & R
	X = i + W<<2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		v = v + 1
		w = Y
		x = W
		V = X
		goto z
	}
a:
	ac = e + 4
	if uint32(ac) < uint32(q+C<<2) {
		e = ac
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aK
	goto g
q:
	r = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if ar == 0 {
		goto a
	}
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(as)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		s = g
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if at == 1 {
		goto C
	}
D:
	ax = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, ax, f, az)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == 0 {
		goto a
	}
	s = E & -1048576
d:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F == 0 {
		goto a
	}
	h = F
	goto r
C:
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+68))
	aw = *(*int32)(unsafe.Add(a, uint32(aq+172)))
	if av != aw {
		s = g
		goto d
	}
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
t:
	k = G
	goto u
v:
	O = int32(1) << (uint(N) % 32)
	goto w
e:
	if uint32(y) < 2 {
		goto a
	}
	if y&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
F:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = 1
	ab = aG - aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != 0 {
		goto G
	}
	l = 0
H:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(ab)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
x:
	aD = *(*int32)(unsafe.Add(a, uint32(K+P)))
	if aD == t {
		y = u
		z = L
		goto e
	}
	goto y
A:
	aE = *(*int32)(unsafe.Add(a, uint32(P+x<<2)))
	if aE == t {
		y = w
		z = V
		goto e
	}
	goto B
E:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF + Z
	goto F
G:
	l = aa << (uint(32-aH) % 32)
	goto H
h:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = aL << 2
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+160)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if aO == 5 {
		goto I
	}
J:
	aQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af)+48)), base.Ui32(ae)))
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto i
I:
	aP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af)+56)), base.Ui32(ae)))
	goto J
j:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 5 {
		goto K
	}
L:
	aU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah)+48)), base.Ui32(int32(20))))
	goto k
K:
	aT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah)+56)), base.Ui32(int32(20))))
	goto L
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	ai = int32(1) << (uint(32-aV) % 32)
	A = p
	B = p + ai<<2
	aj = ai
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 2 <= uint32(aW) {
		goto N
	}
O:
	ak = aj - 1
	if ak != 0 {
		A = A + 4
		B = B + 32
		aj = ak
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto m
N:
	m.StepsLeft = b - 1
	aX = Fn1414(m, B)
	a = m.M
	b = m.StepsLeft
	goto O
n:
	am = *(*int32)(unsafe.Add(a, uint32(al)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 5 {
		goto P
	}
Q:
	a1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(am)+48)), base.Ui32(int32(32))))
	goto o
P:
	a0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(am)+56)), base.Ui32(int32(32))))
	goto Q
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, k, d, G, l, n, e, H, h, o, I, r, p, J, v int32
	var f, w, s, x, t, y, u, z, K, L, N, A, B, C, g, q int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, D, aa, ab, i int32
	var j, ac int32
	var ad, E, ae int64
	_, _, _, _, _ = N, Q, T, W, Z
	F = m.G0
	c = F - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto d
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if d != 0 {
		goto f
	}
	l = 0
g:
	n = d + l<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	e = n + l<<5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if d == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(H) {
		r = d
		p = n
		goto a
	}
	h = d + 4
	o = l<<2 + d + 32
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(o) {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(I) < 2 {
		h = h + 4
		o = o + 32
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	r = h
	p = o
a:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	if p != e {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	m.StepsLeft = b - 1
	Fn1435(m, c+4)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	l = int32(1) << (uint(32-G) % 32)
	goto g
h:
	r = 0
	p = n
	goto a
k:
	v = r
	f = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = w << 2
	t = x - 4
	y = 12
	if t&y != y {
		goto n
	}
	C = s
o:
	if uint32(t) < 12 {
		goto b
	}
	g = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 8413418
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, q)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+4, q)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+8, q)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+12, q)
	a = m.M
	b = m.StepsLeft
	D = g + 16
	if D != s+x {
		g = D
		goto p
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8397233
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ad
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 63
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 76
	m.StepsLeft = b - 1
	Fn3522(m, c+40, c - -64, c+28)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ab == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ae = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if E == ae {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = E
c:
	i = f + 32
	j = v + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if uint32(e) <= uint32(i) {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ac) < 2 {
		i = i + 32
		j = j + 4
		goto q
	}
r:
	if i != e {
		v = j
		f = i
		goto m
	}
	goto l
n:
	u = s
	z = 0 - (int32(uint32(t)>>2)+1)&3
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l1, u, 8413418)
	a = m.M
	b = m.StepsLeft
	A = u + 4
	B = z + 1
	if B != 0 {
		u = A
		z = B
		goto s
	}
	C = A
	goto o
}
func Fn1655(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, I, J, g, p, c, d, K, h, L, N, O, P, Q, R int32
	var S, T, U, q, r, V, s, W, t, X, u, v, Y, w, x, e int32
	var y, Z, z, A, f, B, aa, ab, i, ac, j, C, k, ad, l, D int32
	var E, F, G, H int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if o == 0 {
		goto b
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(n+24)))
	g = J
	p = o << 4
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(E) < 18446743571198377984 {
		goto a
	}
	c = base.I32_wrap_i64(E)
	d = c & -1048576
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if L == 0 {
		goto a
	}
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(N)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if O == 1 {
		goto d
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, S, c, U)
	a = m.M
	b = m.StepsLeft
a:
	q = 16
	r = p - q
	if r != 0 {
		g = g + q
		p = r
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 32
	F = -541165879296
	*(*int64)(unsafe.Add(a, uint32(V+s))) = F
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(W+48))) = F
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(t+56)))
	u = s - X
	v = int32(4) << (uint(u) % 32)
	if v != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w - -64)))
	if x == 0 {
		goto h
	}
	e = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = -541165879296
	*(*int64)(unsafe.Add(a, uint32(e+40))) = G
	*(*int64)(unsafe.Add(a, uint32(e+32))) = G
	y = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if y != 0 {
		e = y
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = Z + 16
j:
	A = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if A != 0 {
		goto k
	}
l:
	if uint32(u) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	aa = Fn1922(m, l0, l1, 31)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if ab < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	i = l1 + 1104
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if i == ac {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	k = l1 + 1128
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if k == ad {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
b:
	m.StepsLeft = b
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+68))
	R = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if Q != R {
		goto a
	}
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, uint32(t+16)))
	base.MemoryFill(m, Y, int32(0), v)
	goto g
h:
	z = w + 16
	goto j
k:
	f = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f+40))) = H
	*(*int64)(unsafe.Add(a, uint32(f+32))) = H
	B = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if B != 0 {
		f = B
		goto q
	}
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	j = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = j + 3936
	C = *(*int32)(unsafe.Add(a, uint32(j)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+3940)) = i
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = l + 3816
	D = *(*int32)(unsafe.Add(a, uint32(l)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+3820)) = k
	goto p
}
func Fn1732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, j, e, k, ae, r, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var f, l, ap, s, aq, ar, as, at, au, av, aw, ax, ay, az, d, t int32
	var n, E, u, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, F, v, G int32
	var h, aK, aL, c, aM, i, H, w, I, o, J, K, L, N, x, O int32
	var P, Q, aN, R, S, T, U, V, y, z, A, W, aO, X, Y, Z int32
	var B, C, aa, aP, aQ, ab, ac, aR, aS, p, aT, g, q, aU, D, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	_ = aT
	ad = m.G0
	j = ad - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	k = e & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if af == 0 {
		goto b
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ag)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ah == 1 {
		goto h
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, am, e, ao)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	l = f & -1048576
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aq == 0 {
		goto c
	}
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ar)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if as == 1 {
		goto j
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, ax, f, az)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	t = l0 + 4
	n = d & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E == 0 {
		goto l
	}
	h = E
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aK != 1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if t == aL {
		goto n
	}
	c = h + 128
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = -2
	w = *(*int32)(unsafe.Add(a, uint32(j+12)))
	I = w * -480352335
	if uint32(I) <= 1 {
		goto o
	}
	o = I & H
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	K = int32(uint32(o) >> (uint(J) % 32))
	L = K << 2
	N = i + L
	x = *(*int32)(unsafe.Add(a, uint32(N)))
	if x == 0 {
		goto a
	}
	O = 32 - J
	if i != 0 {
		goto q
	}
	P = 0
r:
	Q = i + P<<2
	if o == x&-2 {
		goto s
	}
t:
	R = -1
	S = int32(int64(R<<(uint(O)%32)) ^ int64(R))
	T = S & (K + 1)
	U = i + T<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto a
	}
	y = 2
	z = V
	A = T
	W = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == z&-2 {
		goto v
	}
w:
	X = (y + A) & S
	Y = i + X<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		y = y + 1
		z = Z
		A = X
		W = Y
		goto u
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto d
	}
	q = g & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if aU != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if aV == 0 {
		goto d
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aW)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if aX == 1 {
		goto x
	}
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, a2, g, a4)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return l0
h:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	if aj != al {
		goto b
	}
	goto i
j:
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+68))
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av+172)))
	if au != aw {
		goto c
	}
	goto k
l:
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aA == 0 {
		goto a
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		v = d
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aC == 1 {
		goto y
	}
z:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, d, aJ)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F == 0 {
		goto a
	}
	v = F
f:
	G = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if G == 0 {
		goto a
	}
	h = G
	goto m
y:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		v = d
		goto f
	}
	goto z
n:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
o:
	o = H
	goto p
q:
	P = int32(1) << (uint(O) % 32)
	goto r
g:
	if uint32(B) < 2 {
		goto a
	}
	if B&1 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = 1
	ac = aQ - ab
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS != 0 {
		goto C
	}
	p = 0
D:
	if base.B2i32(uint32(p) < 5)|base.B2i32(uint32(int32(uint32(p)>>2)) < uint32(ac)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn1135(m, c, int32(uint32(p)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
s:
	aN = *(*int32)(unsafe.Add(a, uint32(L+Q)))
	if aN == w {
		B = x
		C = N
		goto g
	}
	goto t
v:
	aO = *(*int32)(unsafe.Add(a, uint32(Q+A<<2)))
	if aO == w {
		B = z
		C = W
		goto g
	}
	goto w
A:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP + aa
	goto B
C:
	p = ab << (uint(32-aR) % 32)
	goto D
x:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	if aZ != a1 {
		goto d
	}
	goto e
	goto e
}
func Fn1803(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, au, G, av, H, I, aw, V, J, K, bj, ax, bk, ay, W, az float64
	var h float64
	var bl, d, q, aA, bm, aB, bn, bo, c, r, s, bp, aC, bq, br, X int32
	var e, bs, bt, i, t, aD, u, v, aE, aF, aG, Y, aH, Z, j, L int32
	var aI, n, aa, ab, aJ, bu, w, aK, aL, ac, ad, N, ae, aM, aN, aO int32
	var aP, o, aQ, aR, af, aS, bv, x, aT, aU, ag, k, O, P, aV, aW int32
	var aX, aY, aZ, bw, y, a0, a1, ah, ai, a2, aj, a3, ak, al, p, a4 int32
	var bx, z, a5, a6, am, an, a7, ao, a8, Q, A, B, by, a9, bz, bA int32
	var ap, R, bB, f, C, D, bC, ba, bD, bE, aq, l, ar, bb, bc, bd int32
	var be, S, bf, bF, bg, g, bG, bH, bI, bJ, bK, bL, bM, bN, as, E int32
	var F, bO, bh, bP, bQ, at, T int32
	var bi int64
	_ = bF
	U = float64(0)
	bl = m.G0
	d = bl - 16
	m.G0 = d
	if l1 == 1 {
		goto v
	}
	c = l0 + l1<<1
	if l1 == 0 {
		e = l0
		goto e
	}
	r = l0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(s) <= 127 {
		goto x
	}
	if s == 160 {
		goto j
	}
	aC = 6
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(aC)%32)))+uint32(_consts[21]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s&63|bq<<(uint(aC)%32))+uint32(_consts[22]))))
	if br != 1 {
		e = r
		goto e
	}
j:
	X = r + 2
	if uint32(X) < uint32(c) {
		r = X
		goto w
	}
	e = X
e:
	if c-e < 3 {
		goto k
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bs != 48 {
		goto k
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	switch bt - 66 {
	case 0, 32:
		i = 2
		goto f
	default:
	case 13, 45:
		goto y
	case 22, 54:
		goto z
	}
k:
	bB = m.G0
	f = bB - 48
	m.G0 = f
	if uint32(c) <= uint32(e) {
		l = e
		goto g
	}
	C = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(D) <= 127 {
		goto B
	}
	if D == 160 {
		goto l
	}
	ba = 6
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(ba)%32)))+uint32(_consts[21]))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(D&63|bD<<(uint(ba)%32))+uint32(_consts[22]))))
	if bE != 1 {
		l = C
		goto g
	}
l:
	aq = C + 2
	if uint32(aq) < uint32(c) {
		C = aq
		goto A
	}
	l = aq
g:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(ar)
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bi
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	bc = (c - l) >> 1
	m.StepsLeft = b - 1
	bk = Fn10900(m, f+8, l, bc, f+bb)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar < bd {
		goto C
	}
	if uint32(bc) < 8 {
		goto a
	}
	be = 2
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if S == 43 {
		goto D
	}
	bf = 0
E:
	bF = base.B2i32(S == 45)
	if S == 45 {
		goto F
	}
	bg = bf
G:
	g = l + bg
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if base.B2i32(bG != 73)|base.B2i32(uint32(c-g) < 16) != 0 {
		goto a
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if bH != 110 {
		goto a
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bI != 102 {
		goto a
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if bJ != 105 {
		goto a
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if bK != 110 {
		goto a
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if bL != 105 {
		goto a
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if bM != 116 {
		goto a
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bN != 121 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 16
	if S == 45 {
		goto H
	}
	ay = math.Float64frombits(uint64(0x7ff0000000000000))
I:
	W = ay
m:
	m.G0 = f + 48
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= uint32(as) {
		T = as
		goto h
	}
	E = as
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32(F) <= 127 {
		goto K
	}
	if F == 160 {
		goto n
	}
	bh = 6
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(bh)%32)))+uint32(_consts[21]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F&63|bP<<(uint(bh)%32))+uint32(_consts[22]))))
	if bQ != 1 {
		T = E
		goto h
	}
n:
	at = E + 2
	if uint32(at) < uint32(c) {
		E = at
		goto J
	}
	T = at
h:
	if T == c {
		goto L
	}
	az = math.Float64frombits(uint64(0x7ff8000000000000))
M:
	h = az
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
v:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	aA = q - 48
	if uint32(aA&65535) <= 9 {
		goto N
	}
	if uint32(q) <= 127 {
		goto O
	}
	if q == 160 {
		h = U
		goto b
	}
	aB = 6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(aB)%32)))+uint32(_consts[21]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q&63|bn<<(uint(aB)%32))+uint32(_consts[22]))))
	if bo == 1 {
		h = U
		goto b
	}
P:
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
N:
	h = base.F64_convert_i32_u(aA)
	goto b
O:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[23]))))
	if bm == 0 {
		goto P
	}
	h = U
	goto b
x:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[23]))))
	if bp != 0 {
		goto j
	}
	e = r
	goto e
f:
	t = e + 4
	aD = d + 12
	au = float64(0)
	if uint32(c) <= uint32(t) {
		goto Q
	}
	u = t
	G = au
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	aE = v - 48
	aF = 65535
	aG = aE & aF
	if base.B2i32(uint32(aG) < 10)|base.B2i32(uint32((v&-33-65)&aF) < 26) == 0 {
		goto S
	}
	if uint32(aG) <= 9 {
		Y = aE
		goto o
	}
	if uint32((v-65)&65535) <= 25 {
		goto T
	}
	Y = v - 87
o:
	aH = Y & 255
	if i <= aH {
		j = u
		H = G
		goto p
	}
	av = base.F64_add(base.F64_mul(G, base.F64_convert_i32_u(i)), base.F64_convert_i32_u(aH))
	Z = u + 2
	if uint32(Z) < uint32(c) {
		u = Z
		G = av
		goto R
	}
	j = Z
	H = av
p:
	*(*int32)(unsafe.Add(a, uint32(aD))) = j
	*(*float64)(unsafe.Add(a, uint32(d))) = H
	if base.F64_lt(H, float64(9.007199254740992e+15)) != 0 {
		goto c
	}
	if i == 10 {
		goto c
	}
	if i&(i-1) != 0 {
		goto c
	}
	L = i >> 1
	aI = 0
	n = t
	aa = aI
	ab = aI
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto V
	}
	if n == j {
		goto W
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aJ != 95 {
		goto X
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	w = bu
	aK = n + 4
Y:
	aL = w - 48
	if uint32(aL&65535) <= 9 {
		ac = aL
		goto q
	}
	if uint32((w-65)&65535) <= 25 {
		goto Z
	}
	ac = w - 87
q:
	ad = aK
	N = ac & 255
	ae = L
aa:
	aM = ae >> 1
	if ae&N == 0 {
		n = ad
		aa = N
		ab = aM
		goto U
	}
	aN = ad
	aO = N
	aP = aM
ab:
	o = aN
	aQ = aO
	aR = 53
	af = aP
	I = float64(1)
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto ad
	}
	if o == j {
		K = I
		goto d
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if aS != 95 {
		goto ae
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	x = bv
	aT = o + 4
af:
	aU = x - 48
	if uint32(aU&65535) <= 9 {
		ag = aU
		goto r
	}
	if uint32((x-65)&65535) <= 25 {
		goto ag
	}
	ag = x - 87
r:
	k = aT
	O = ag & 255
	P = L
ah:
	aV = P >> 1
	aW = P & O
	if aW != 0 {
		goto ai
	}
	aw = float64(0)
aj:
	V = base.F64_add(base.F64_add(I, I), aw)
	aX = 1
	aY = aR - aX
	if uint32(aX) < uint32(aY) {
		o = k
		aQ = O
		aR = aY
		af = aV
		I = V
		goto ac
	}
	if 1 < uint32(P) {
		goto ak
	}
	if k == j {
		K = V
		goto d
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aZ != 95 {
		goto al
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	y = bw
	a0 = k + 4
am:
	a1 = y - 48
	if uint32(a1&65535) <= 9 {
		ah = a1
		goto s
	}
	if uint32((y-65)&65535) <= 25 {
		goto an
	}
	ah = y - 87
s:
	ai = ah & 255
	a2 = a0
	aj = L
ao:
	a3 = ai
	ak = 0
	al = aj
	p = a2
	J = float64(2)
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(al) {
		goto aq
	}
	if p == j {
		goto ar
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if a4 != 95 {
		goto as
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	z = bx
	a5 = p + 4
at:
	a6 = z - 48
	if uint32(a6&65535) <= 9 {
		am = a6
		goto t
	}
	if uint32((z-65)&65535) <= 25 {
		goto au
	}
	am = z - 87
t:
	an = am & 255
	a7 = a5
	ao = L
av:
	a3 = an
	ak = ak | base.B2i32(an&ao != 0)
	al = ao
	p = a7
	J = base.F64_add(J, J)
	goto ap
z:
	i = 16
	goto f
y:
	i = 8
	goto f
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == Q {
		goto ax
	}
	if uint32(c) <= uint32(Q) {
		R = Q
		goto i
	}
	A = Q
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(B) <= 127 {
		goto az
	}
	if B == 160 {
		goto u
	}
	a9 = 6
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(a9)%32)))+uint32(_consts[21]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(B&63|bz<<(uint(a9)%32))+uint32(_consts[22]))))
	if bA != 1 {
		R = A
		goto i
	}
u:
	ap = A + 2
	if uint32(ap) < uint32(c) {
		A = ap
		goto ay
	}
	R = ap
i:
	bj = *(*float64)(unsafe.Add(a, uint32(d)))
	if R == c {
		goto aA
	}
	ax = math.Float64frombits(uint64(0x7ff8000000000000))
aB:
	h = ax
	goto b
c:
	goto aw
d:
	*(*float64)(unsafe.Add(a, uint32(d))) = K
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(aD))) = t
	K = au
	goto d
S:
	j = u
	H = G
	goto p
T:
	Y = v - 55
	goto o
V:
	ad = n
	N = aa
	ae = ab
	goto aa
W:
	aN = j
	aO = aa
	aP = 0
	goto ab
X:
	w = aJ
	aK = n + 2
	goto Y
Z:
	ac = w - 55
	goto q
ad:
	k = o
	O = aQ
	P = af
	goto ah
ae:
	x = aS
	aT = o + 2
	goto af
ag:
	ag = x - 55
	goto r
ai:
	aw = float64(1)
	goto aj
ak:
	ai = O
	a2 = k
	aj = aV
	goto ao
al:
	y = aZ
	a0 = k + 2
	goto am
an:
	ah = y - 55
	goto s
ar:
	a8 = 0
	K = base.F64_mul(J, base.F64_add(V, base.F64_convert_i32_u((base.B2i32(aW != a8)|ak)&base.B2i32(ai&aj != a8))))
	goto d
aq:
	an = a3
	a7 = p
	ao = al >> 1
	goto av
as:
	z = a4
	a5 = p + 2
	goto at
au:
	am = z - 55
	goto t
ax:
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
az:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[23]))))
	if by != 0 {
		goto u
	}
	R = A
	goto i
aA:
	ax = bj
	goto aB
B:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))))
	if bC != 0 {
		goto l
	}
	l = C
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = l + bd<<1
	W = bk
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	W = float64(0)
	goto m
D:
	bf = be
	goto E
F:
	bg = be
	goto G
H:
	ay = math.Float64frombits(uint64(0xfff0000000000000))
	goto I
K:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))))
	if bO != 0 {
		goto n
	}
	T = E
	goto h
L:
	az = W
	goto M
}
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, y, ai, aj, z, ak, A, al, am, B, C, an, ao, D, E int32
	var ap, aq, ar, f, q, r, as, F, at, au, G, av, aw, H, ax, g int32
	var ay, az, aA, aB, I, aC, i, J, aD, aE, aF, aG, aH, aI, d, s int32
	var aJ, K, aK, L, t, aL, aM, N, O, aN, aO, P, aP, Q, R, aQ int32
	var aR, S, aS, l, n, h, aT, aU, aV, aW, T, aX, j, U, aY, aZ int32
	var a0, a1, a2, a3, e, u, a4, V, a5, W, v, a6, a7, X, Y, a8 int32
	var a9, Z, ba, aa, ab, bb, bc, ac, bd, o, p, w, be, bf, bg, bh int32
	var bi, bj, ad, x, ae, k, bk, bl int32
	var bm, bn, af, ag, bo int64
	ah = m.G0
	c = ah - 32
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+56)))
	z = *(*int32)(unsafe.Add(a, uint32(aj)+512))
	if z != 0 {
		goto j
	}
	A = y + 72
	m.StepsLeft = b - 1
	al = Fn6632(m, l0, A, 64, 1)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto k
	}
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+56)))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+512))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	if D == 0 {
		goto l
	}
	E = c + 28
m:
	m.StepsLeft = b - 1
	ap = Fn6881(m, l0, l1, E, 1018)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = ap
	q = ar
	r = aq
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	F = 0
	if f == F {
		k = F
		goto c
	}
	if l2 == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(G != 25515568)&base.B2i32(G != 25515592) != 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if av&96 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if aw == 1015 {
		k = 1
		goto c
	}
d:
	H = 0
	m.StepsLeft = b - 1
	ax = Fn1967(m, l0, c+16, l3, 1)
	a = m.M
	b = m.StepsLeft
	if ax == H {
		k = H
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if az&48 != 0 {
		n = g
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB != 25437567 {
		n = g
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aC&48 != 0 {
		l = g
		goto e
	}
	i = g
	J = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE != 25437567 {
		l = i
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+672))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aG == aI {
		l = i
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if d == 0 {
		goto a
	}
	s = d & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aJ != 0 {
		goto a
	}
	K = s - -64
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(d)>>6)&16380-256)))))
	L = int32(uint32(d) >> 3)
	if int32(uint32(aK)>>(uint(L)%32))&1 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aL != 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aP == 1 {
		goto a
	}
	Q = 1
	R = L&131071 + Q
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(R)>>3)&32764-256)))))
	if int32(uint32(aR)>>(uint(R)%32))&Q == aQ {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if aS&48 == 0 {
		i = d
		J = S
		goto n
	}
	l = d
e:
	n = l
h:
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	if aU&48 != 0 {
		p = h
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW != 25437567 {
		p = h
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if aX&48 != 0 {
		o = h
		goto f
	}
	j = h
	U = T
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ != 25437567 {
		o = j
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+672))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a1 == a3 {
		o = j
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		goto b
	}
	u = e & -1048576
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a4 != 0 {
		goto b
	}
	V = u - -64
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(e)>>6)&16380-256)))))
	W = int32(uint32(e) >> 3)
	if int32(uint32(a5)>>(uint(W)%32))&1 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+32))
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if a6 != 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ba == 1 {
		goto b
	}
	aa = 1
	ab = W&131071 + aa
	bb = 0
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(ab)>>3)&32764-256)))))
	if int32(uint32(bc)>>(uint(ab)%32))&aa == bb {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
b:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if bd&48 == 0 {
		j = e
		U = ac
		goto p
	}
	o = e
f:
	p = o
i:
	w = 1
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 25380976 {
		k = w
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25380976 {
		k = w
		goto c
	}
	ad = 16
	x = p + ad
	bm = *(*int64)(unsafe.Add(a, uint32(x)))
	ae = n + ad
	bn = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = bm&4294967231 | bn&64
	ag = -541165879296
	*(*int64)(unsafe.Add(a, uint32(x))) = af | ag
	bo = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bo&128 | af&4294967167 | ag
	k = w
c:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = c + 32
	m.StepsLeft = b
	return k
l:
	f = 0
	q = C
	r = B
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	E = c + 28
	goto m
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	f = 0
	q = am
	r = l0 + 12
	goto g
o:
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = 7
	O = d & N
	if O == N {
		goto r
	}
	P = O
s:
	m.StepsLeft = b - 1
	Fn3508(m, aM, d&-8, P)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[20])))
	P = aO
	goto s
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = 7
	Y = e & X
	if Y == X {
		goto t
	}
	Z = Y
u:
	m.StepsLeft = b - 1
	Fn3508(m, a7, e&-8, Z)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[20])))
	Z = a9
	goto u
}
func Fn2148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, am, c, an, E, ao, e, ap, aq, ar, as, at, au, av, aw, F int32
	var ax, G, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, h, v int32
	var i, aK, w, H, d, aL, I, p, aM, aN, aO, aP, J, aQ, K, aR int32
	var aS, aT, aU, aV, L, N, O, P, f, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, s, a8, Q, g, R, l, a9, ba, bb, bc, S int32
	var bd, be, bf, bg, bh, T, x, t, U, V, W, y, z, bi, X, A int32
	var Y, q, bj, bk, bl, bm, Z, bn, bo, bp, aa, bq, br, bs, ab, ac int32
	var ad, ae, bt, B, af, bu, bv, bw, bx, r, by, ag, bz, ah, bA, bB int32
	var bC, u, bD, n, bE, ai, aj, ak, C int32
	var al, D, bF, k, o, bG int64
	_ = aL
	j = 0
	am = m.G0
	c = am - 128
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = an - 8
	al = *(*int64)(unsafe.Add(a, uint32(E)))
	if al&-4294967296 == -489626271744 {
		goto k
	}
	ao = m.G0
	e = ao - 16
	m.G0 = e
	D = *(*int64)(unsafe.Add(a, uint32(E)))
	if D&-4294967296 == -498216206336 {
		goto l
	}
	k = D
m:
	o = k & -4294967296
	if o != -541165879296 {
		goto n
	}
	m.StepsLeft = b - 1
	at = Fn1778(m, l0, base.I32_wrap_i64(k), 0)
	a = m.M
	b = m.StepsLeft
	h = at
a:
	m.G0 = e + 16
	v = h
o:
	if v == 0 {
		C = j
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn5450(m, l0, v, 34)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		C = j
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954168
	aK = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383688
	w = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | H
	d = c + 12
	aL = 8623563
	I = c + 16
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aM == H {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aT-p) <= 11 {
		goto q
	}
	L = p
r:
	N = L + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	if uint32(p) <= uint32(N) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 128
	m.StepsLeft = b
	return C
k:
	v = base.I32_wrap_i64(al)
	goto o
u:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[18])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+1300))
	h = aJ
	goto a
v:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	h = 0
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	m.StepsLeft = b - 1
	aq = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto v
	}
	bF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	k = bF
	goto m
w:
	if uint64(k) <= 18446743528248705023 {
		goto x
	}
	if o <= -493921239041 {
		goto y
	}
	if o != -493921239040 {
		goto z
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	m.StepsLeft = b - 1
	az = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	h = az
	goto a
n:
	if o != -489626271744 {
		goto w
	}
	h = base.I32_wrap_i64(k)
	goto a
x:
	m.StepsLeft = b - 1
	au = Fn1790(m, l0, base.F64_reinterpret_i64(k), 10)
	a = m.M
	b = m.StepsLeft
	h = au
	goto a
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+2112))
	h = aE
	goto a
y:
	if o == -532575944704 {
		goto u
	}
	if o != -515396075520 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	if base.I32_wrap_i64(k) != 0 {
		goto A
	}
	F = 544
B:
	ax = *(*int32)(unsafe.Add(a, uint32(aw+F)))
	h = ax
	goto a
A:
	F = 1876
	goto B
z:
	if o != -485331304448 {
		goto g
	}
	G = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, G)
	a = m.M
	b = m.StepsLeft
	h = G
	goto a
b:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch bE - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
c:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	C = n
	goto e
d:
	if s == 0 {
		n = j
		goto b
	}
	m.StepsLeft = b - 1
	a8 = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	Q = a8 + i
	g = Q - i
	R = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if a9 == 1 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bf-l) < uint32(g) {
		goto F
	}
	T = l
G:
	x = T + g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if uint32(x) < uint32(l) {
		goto H
	}
	if i != 0 {
		goto I
	}
	t = 1
J:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != 0 {
		goto K
	}
	V = 2
L:
	W = l<<1 + V
	if uint32(g) <= 15 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn315(m, t, g, W, x-l)
	a = m.M
	b = m.StepsLeft
f:
	A = 1
h:
	if A == 0 {
		n = j
		goto b
	}
	Y = c + 16
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bj == 1 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bq-q) <= 1 {
		goto O
	}
	ab = q
P:
	ac = ab + 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	if uint32(ac) < uint32(q) {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad != 0 {
		goto Q
	}
	ae = 2
R:
	*(*int32)(unsafe.Add(a, uint32(q<<1+ae))) = 2687017
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = bt
S:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if af == B {
		goto T
	}
	if 1073741823 <= uint32(B-af) {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bA == 1 {
		goto V
	}
	m.StepsLeft = b - 1
	bC = Fn5138(m, c+12, ah, 0)
	a = m.M
	b = m.StepsLeft
	u = bC
i:
	if u == 0 {
		n = j
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bD-16))) = base.I64_extend_i32_u(u) | -489626271744
	n = 1
	goto b
p:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aN) < uint32(p+12) {
		goto W
	}
	J = p
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = J + aQ
	aR = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aR
	bG = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(K))) = bG
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS + 12
	s = 1
	goto d
W:
	m.StepsLeft = b - 1
	aO = Fn1105(m, I, 12)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
		J = aP
		goto X
	}
	s = 0
	goto d
q:
	m.StepsLeft = b - 1
	aU = Fn1106(m, I, 12)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
		L = aV
		goto r
	}
	s = 0
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != 0 {
		goto Y
	}
	P = 2
Z:
	f = p<<1 + P
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(a7)
	s = 1
	goto d
Y:
	P = O
	goto Z
H:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ba) < uint32(g+l) {
		goto aa
	}
	S = l
ab:
	if g != 0 {
		goto ac
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be + g
	goto f
aa:
	m.StepsLeft = b - 1
	bb = Fn1105(m, R, g)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
		S = bc
		goto ab
	}
	A = 0
	goto h
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, bd+S, i, g)
	goto ad
F:
	m.StepsLeft = b - 1
	bg = Fn1106(m, R, g)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
		T = bh
		goto G
	}
	A = 0
	goto h
I:
	t = i
	goto J
K:
	V = U
	goto L
M:
	if i == Q {
		goto f
	}
	y = W
	z = t
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bi)
	X = z + 1
	if uint32(X) < uint32(g+t) {
		y = y + 2
		z = X
		goto ae
	}
	goto f
N:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bk) < uint32(q+2) {
		goto af
	}
	Z = q
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = 10537
	*(*uint16)(unsafe.Add(a, uint32(Z+bn))) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = bp + 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	B = aa
	goto S
af:
	m.StepsLeft = b - 1
	bl = Fn1105(m, Y, 2)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		n = j
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = bm
	goto ag
O:
	m.StepsLeft = b - 1
	br = Fn1106(m, Y, 2)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		n = j
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = bs
	goto P
Q:
	ae = ad
	goto R
T:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[18])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+448))
	u = bx
	goto i
U:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(r)+160))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = by + ag
	m.StepsLeft = b - 1
	Fn11038(m, r, 129, 0, ag)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(r)+160))
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = bz - 1
	n = j
	goto b
V:
	m.StepsLeft = b - 1
	bB = Fn5137(m, c+12, ah, 0)
	a = m.M
	b = m.StepsLeft
	u = bB
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto c
D:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aj == w {
		goto c
	}
	ak = aj
	goto j
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai != w {
		ak = ai
		goto j
	}
	goto c
	goto c
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, i, l, J, K, L, f, r, N, s, O, P int32
	var Q, R, S, T, d, n, U, t, V, u, v, W, X, w, x, Y int32
	var Z, h, e, aa, j, o, ab, ac, y, ad, z, ae, af, ag, p, ah int32
	var ai, aj, ak, A, al, am, B, C, an, ao, ap, aq, g, D, k, ar int32
	var as int32
	var at, E, au, q int64
	F = m.G0
	c = F - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(H)+452)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at | -489626271744
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(E)
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if J&48 != 0 {
		j = i
		o = l
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 25437567 {
		j = i
		o = l
		goto f
	}
	f = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if N&48 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if O != 25437567 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+672))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q == S {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if T != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	n = d & -1048576
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if U != 0 {
		h = d
		goto b
	}
	t = n - -64
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(d)>>6)&16380-256)))))
	u = int32(uint32(d) >> 3)
	if int32(uint32(V)>>(uint(u)%32))&1 != 0 {
		h = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+32))
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if W != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if X == 1 {
		h = d
		goto b
	}
	w = 1
	x = u&131071 + w
	Y = 0
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(Z)>>(uint(x)%32))&w == Y {
		h = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	h = d
b:
	e = h
c:
	if e != 0 {
		goto l
	}
m:
	if e == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	j = e
	o = aa
f:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 25457472 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	A = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	al = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if al == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)+92))
	if j != am {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	k = 1
e:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	m.G0 = c + 48
	m.StepsLeft = b
	return k
n:
	D = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	b = m.StepsLeft
	k = D
	goto e
d:
	B = 0
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743528248705024 <= uint64(q) {
		goto p
	}
	C = B
q:
	switch C {
	case 0, 2:
		g = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = f
	goto c
i:
	e = f
	goto c
j:
	e = f
	goto c
k:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
l:
	if f != e {
		f = e
		goto g
	}
	goto m
o:
	y = 24
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + y
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	z = *(*int32)(unsafe.Add(a, uint32(j+y)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 36
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(af&-1048576)+32))
	if ae != ag {
		goto z
	}
A:
	m.StepsLeft = b - 1
	p = Fn5549(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto B
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	k = base.B2i32(p != 0)
	goto e
z:
	m.StepsLeft = b - 1
	Fn3402(m, l0, z)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(p) | -489626271744
	goto C
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 8519933
	m.StepsLeft = b - 1
	Fn11038(m, l0, 584, c, 2)
	a = m.M
	b = m.StepsLeft
	k = B
	goto e
t:
	g = 8477382
	goto a
u:
	g = 8534366
	goto a
v:
	an = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q))))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = aq
	goto a
w:
	g = 8411591
	goto a
y:
	g = 8479425
	goto a
x:
	g = 8493787
	goto a
r:
	g = 8480040
	goto a
s:
	g = 8529440
	goto a
p:
	C = base.I32_wrap_i64(int64(uint64(q)>>32)) & 15
	goto q
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, b, x, i, W, X, y, Y, Z, aa, ab, ac, f, j, g, z int32
	var h, k, ad, n, ae, af, ag, ah, ai, aj, ak, al, am, an, d, A int32
	var e, B, ao, ap, C, o, p, q, D, aq, ar, as, at, au, av, aw int32
	var E, F, G, H, l, ax, I, J, r, s, t, ay, K, u, L, N int32
	var O, az, aA, aB, aC, aD, P, aE, aF, aG, aH, aI, aJ, aK, Q, R int32
	var aL, aM, aN, v int32
	var S, aO, T, U, w int64
	V = m.G0
	b = V - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(x+40)))
	if S&-4294967296 != -523986010112 {
		goto h
	}
	y = 24
	aO = *(*int64)(unsafe.Add(a, uint32(x+y)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + y
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+1856))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+32))))
	m.StepsLeft = c - 1
	f = Fn5545(m, aa, l0, b+20, ac)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto i
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	E = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if f == 0 {
		goto k
	}
	G = f
	H = b + 8
l:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ax&16 != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	r = Fn5955(m, l, l0)
	a = m.M
	c = m.StepsLeft
	s = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if r == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = r
	u = ay
	L = t
	N = s
	O = b + 20
o:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+30)))
	switch az {
	case 0:
		goto d
	default:
	case 2:
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+40)))
	Q = aK
r:
	R = 1
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(uint32(R) < uint32(aL)))
	v = R
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return v
g:
	v = 0
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	goto g
h:
	i = base.I32_wrap_i64(S)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+30)))
	if W != 0 {
		Q = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 36
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	G = i
	H = b + 8
	goto l
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = -502511173632
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(f) | T
	g = 3
	z = j + 40
	U = *(*int64)(unsafe.Add(a, uint32(z)))
	if uint64(U) < uint64(T) {
		goto b
	}
	h = base.I32_wrap_i64(U)
	k = h & -1048576
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if ae == 0 {
		goto b
	}
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(af)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if ag == 1 {
		goto s
	}
t:
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[20])))
	m.StepsLeft = c - 1
	Fn3508(m, al, h, an)
	a = m.M
	c = m.StepsLeft
b:
	w = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(z))) = w
	if uint64(w) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if A != j {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(g) < uint32(e) {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+196))
	C = ap + e
	if uint32(C) < uint32(g) {
		goto c
	}
	o = 4
	p = C
v:
	if uint32(g) < uint32(e) {
		goto w
	}
	q = e
x:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	if uint32(o) < uint32(p) {
		goto y
	}
	D = o
z:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = D - q
A:
	goto j
s:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	if ai != ak {
		goto b
	}
	goto t
B:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto A
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aq != 1 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if ar != 0 {
		goto a
	}
	if A != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	at = *(*int32)(unsafe.Add(a, uint32(d)+172))
	au = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(at) < uint32(au) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
u:
	B = 4
	if uint32(B) < uint32(e) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+196))
	o = B
	p = ao + e
	goto v
w:
	q = g
	goto x
y:
	D = p
	goto z
C:
	m.StepsLeft = c - 1
	as = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if as == 0 {
		goto B
	}
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	I = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = l
	u = G
	L = J
	N = I
	O = b + 20
	goto o
d:
	P = 0
	m.StepsLeft = c - 1
	aE = Fn3878(m, l0, H, O)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aE == P {
		v = P
		goto f
	}
	goto q
p:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = *(*int32)(unsafe.Add(a, uint32(u+(int32(uint32(aA)>>7)&8^12))+4))
	if aB == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn2366(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, q, c, g, x, l, y, z, A, B, C, D, E, F, G int32
	var H, d, h, I, n, J, K, L, N, O, P, Q, R, S, T, U int32
	var r, e, i, V, o, W, X, Y, Z, aa, ab, ac, ad, ae, af, f int32
	var j, ag, p, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var s, t, u, v int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if uint64(u) < 18446743571198377984 {
		goto b
	}
	e = base.I32_wrap_i64(u)
	i = e & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if W == 0 {
		goto b
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(X)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if Y == 1 {
		goto g
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, ad, e, af)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(v) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(v)
	j = f & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if ah == 0 {
		goto a
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ai)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if aj == 1 {
		goto i
	}
e:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, ao, f, aq)
	a = m.M
	b = m.StepsLeft
a:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar - 1
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if uint64(s) < 18446743571198377984 {
		goto c
	}
	c = base.I32_wrap_i64(s)
	g = c & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+32))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if y == 0 {
		goto c
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(z)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if A == 1 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, F, c, H)
	a = m.M
	b = m.StepsLeft
c:
	t = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(t) < 18446743571198377984 {
		goto d
	}
	d = base.I32_wrap_i64(t)
	h = d & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if J == 0 {
		goto d
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if L == 1 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, R, d, T)
	a = m.M
	b = m.StepsLeft
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U + 1
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if C != E {
		goto c
	}
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if O != Q {
		goto d
	}
	goto m
g:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if aa != ac {
		goto b
	}
	goto h
i:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if al != an {
		goto a
	}
	goto e
	goto e
}
func Fn2433(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, p, z, q, g, h, r, A, e, i, B, l, C, D, E int32
	var F, G, H, I, J, K, f, j, L, n, N, O, P, Q, R, S int32
	var T, U, V, s, t, W, X, Y, d, Z, u, aa, o, c, ab, v int32
	var ac int32
	var w, x, ad int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k != 0 {
		goto e
	}
f:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(t)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = Z + 996
	if d&1048575 == 0 {
		goto i
	}
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d&-1048576|int32(uint32(d)>>17)&4)+192))))
	if int32(uint32(aa)>>(uint(int32(uint32(d)>>14))%32))&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3417(m, u, d)
	a = m.M
	b = m.StepsLeft
c:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ad&-256 + 286
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 8 {
		goto j
	}
k:
	m.StepsLeft = b
	return
e:
	y = m.G1
	p = y + 172
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	q = int32(1) << (uint(32-z) % 32)
	g = k
	h = k + q<<2
	r = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(A) < 2 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(h+8)))
	if uint64(w) < 18446743571198377984 {
		goto b
	}
	e = base.I32_wrap_i64(w)
	i = e & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if C == 0 {
		goto b
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(D)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if E == 1 {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, I, e, K)
	a = m.M
	b = m.StepsLeft
b:
	x = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(x) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(x)
	j = f & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if N == 0 {
		goto a
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(O)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if P == 1 {
		goto o
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, T, f, V)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	s = r - 1
	if s != 0 {
		g = g + 4
		h = h + 16
		r = s
		goto l
	}
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+68))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != H {
		goto b
	}
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if R != S {
		goto a
	}
	goto p
g:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Y)
	goto h
i:
	m.StepsLeft = b - 1
	Fn3416(m, u, d)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	if c == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = ab + 996
	if c&1048575 == 0 {
		goto q
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c&-1048576|int32(uint32(c)>>17)&4)+192))))
	if int32(uint32(ac)>>(uint(int32(uint32(c)>>14))%32))&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3417(m, v, c)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 8
	goto k
q:
	m.StepsLeft = b - 1
	Fn3416(m, v, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var z uint32
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, c, b, A, B, C, D, q, r, E, F, G, l, f, s, H int32
	var I, J, K, L, N, O, k, P, Q, n, g, t, R, S, u, T int32
	var U, V, W, v, w int32
	var X, o, Y, Z, p, e, i, x, y, aa, ab, h, ac int64
	j = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500852
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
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
	if C == j {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if o == Y {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = o
	p = o
f:
	if 18446743571198377984 <= uint64(p) {
		goto g
	}
	q = 1
h:
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(e) < 18446743571198377984 {
		i = e
		goto d
	}
	r = base.I32_wrap_i64(e)
	E = 0
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if F&1 == E {
		i = e
		goto d
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	i = base.I64_extend_i32_u(G&-8) | e&-4294967296
d:
	x = i & -4294967296
	if x != -485331304448 {
		goto i
	}
	t = base.I32_wrap_i64(i)
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if R != -1 {
		h = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S
j:
	if u == 0 {
		h = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8397213
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if V == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if y == aa {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	h = ab
b:
	if 18446743571198377984 <= uint64(h) {
		goto k
	}
	v = 0
l:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(base.B2i32(v == w)&q == w))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(base.B2i32(ac != h))
	m.G0 = b - -64
	m.StepsLeft = d
	return
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p = Z
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	q = base.B2i32(D == 0)
	goto h
i:
	if x != -498216206336 {
		h = e
		goto b
	}
	l = base.I32_wrap_i64(i)
	if l == 0 {
		g = j
		goto a
	}
	f = l
m:
	z++
	if z&8191 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if H&48 != 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 25437567 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+672))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if L == O {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if k == 0 {
		g = j
		goto a
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if P&1 != 0 {
		goto q
	}
	n = k
r:
	if n != 0 {
		f = n
		goto m
	}
	g = j
a:
	if g != l {
		u = g
		goto j
	}
	h = e
	goto b
n:
	g = f
	goto a
o:
	g = f
	goto a
p:
	g = f
	goto a
q:
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	n = Q & -8
	goto r
k:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	v = W
	goto l
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, d, ar, c, z, h, A, e, B, i, C, j, D, E, F, G int32
	var as, H, I, J, K, L, k, l, n, N, O, at, P, Q, R, S int32
	var f, T, au, av, U, V, o, W, aw, X, g, p, Y, q, r, Z int32
	var aa, s, ab, ac, ad, t, ae, u, v, w, ax, af, ag, x, ay, ah int32
	var ai, az, aj, ak, al, aA, am, an, aB, y, ao, ap, aC int32
	aq = m.G0
	d = aq - 16
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ar == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = -2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = h * -480352335
	if uint32(A) <= 1 {
		goto c
	}
	e = A & z
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	i = int32(uint32(e) >> (uint(B) % 32))
	C = c + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto a
	}
	D = 32 - B
	if c != 0 {
		goto e
	}
	E = 0
f:
	F = c + E<<2
	if e == j&-2 {
		goto g
	}
h:
	H = -1
	I = int32(int64(H<<(uint(D)%32)) ^ int64(H))
	J = I & (i + 1)
	K = c + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto a
	}
	k = 2
	l = L
	n = J
	N = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto j
	}
k:
	P = (k + n) & I
	Q = c + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		k = k + 1
		l = R
		n = P
		N = Q
		goto i
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	e = z
	goto d
e:
	E = int32(1) << (uint(D) % 32)
	goto f
b:
	if uint32(S) < 2 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(f) | base.I64_extend_i32_u(T)<<32
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn2547(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	V = 32 - U
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = -2
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = aw * -480352335
	if uint32(X) <= 1 {
		goto l
	}
	g = X & W
m:
	p = int32(uint32(g) >> (uint(U) % 32))
	Y = 2
	q = o + p<<(uint(Y)%32)
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) < uint32(Y) {
		goto n
	}
	aa = -1
	s = 1
	ab = r
	ac = q
	ad = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | t
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = (s + ad) & int32(int64(aa<<(uint(V)%32))^int64(aa))
	v = ae + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(w) {
		s = s + t
		ab = w
		ac = v
		ad = u
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	af = w
	ag = v
	x = ae + int32(1)<<(uint(32-ax)%32)<<2 + u<<3
p:
	if af == 1 {
		goto q
	}
	ai = g
r:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = 1
	ak = az + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	am = 32 - aA
	an = aj << (uint(am) % 32)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB != 0 {
		goto s
	}
	y = 0
t:
	if uint32(ak+al) < uint32(int32(uint32(y*3)>>2)) {
		goto a
	}
	ao = 2
	if uint32(al) < uint32(int32(uint32(y)>>(uint(ao)%32))) {
		goto u
	}
	ap = an
v:
	m.StepsLeft = b - 1
	aC = Fn2503(m, l0, ap, 0)
	a = m.M
	b = m.StepsLeft
	if aC != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2583(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	G = F + i<<3
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if as == h {
		S = j
		f = G
		T = C
		goto b
	}
	goto h
j:
	O = F + n<<3
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at == h {
		S = l
		f = O
		T = N
		goto b
	}
	goto k
l:
	g = W
	goto m
n:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	af = r
	ag = q
	x = o + Z<<2 + p<<3
	goto p
w:
	Z = int32(1) << (uint(V) % 32)
	goto x
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay - ah
	ai = g | ah
	goto r
s:
	y = an
	goto t
u:
	ap = ao << (uint(am) % 32)
	goto v
}
func Fn2565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, d, ar, c, z, h, A, e, B, i, C, j, D, E, F, G int32
	var as, H, I, J, K, L, k, l, n, N, O, at, P, Q, R, S int32
	var f, T, au, av, U, V, o, W, aw, X, g, p, Y, q, r, Z int32
	var aa, s, ab, ac, ad, t, ae, u, v, w, ax, af, ag, x, ay, ah int32
	var ai, az, aj, ak, al, aA, am, an, aB, y, ao, ap, aC int32
	aq = m.G0
	d = aq - 16
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ar == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = -2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = h * -480352335
	if uint32(A) <= 1 {
		goto c
	}
	e = A & z
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	i = int32(uint32(e) >> (uint(B) % 32))
	C = c + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto a
	}
	D = 32 - B
	if c != 0 {
		goto e
	}
	E = 0
f:
	F = c + E<<2
	if e == j&-2 {
		goto g
	}
h:
	H = -1
	I = int32(int64(H<<(uint(D)%32)) ^ int64(H))
	J = I & (i + 1)
	K = c + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto a
	}
	k = 2
	l = L
	n = J
	N = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto j
	}
k:
	P = (k + n) & I
	Q = c + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		k = k + 1
		l = R
		n = P
		N = Q
		goto i
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	e = z
	goto d
e:
	E = int32(1) << (uint(D) % 32)
	goto f
b:
	if uint32(S) < 2 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(f) | base.I64_extend_i32_u(T)<<32
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn2560(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	V = 32 - U
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = -2
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = aw * -480352335
	if uint32(X) <= 1 {
		goto l
	}
	g = X & W
m:
	p = int32(uint32(g) >> (uint(U) % 32))
	Y = 2
	q = o + p<<(uint(Y)%32)
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) < uint32(Y) {
		goto n
	}
	aa = -1
	s = 1
	ab = r
	ac = q
	ad = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | t
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = (s + ad) & int32(int64(aa<<(uint(V)%32))^int64(aa))
	v = ae + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(w) {
		s = s + t
		ab = w
		ac = v
		ad = u
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	af = w
	ag = v
	x = ae + int32(1)<<(uint(32-ax)%32)<<2 + u<<3
p:
	if af == 1 {
		goto q
	}
	ai = g
r:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = 1
	ak = az + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	am = 32 - aA
	an = aj << (uint(am) % 32)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB != 0 {
		goto s
	}
	y = 0
t:
	if uint32(ak+al) < uint32(int32(uint32(y*3)>>2)) {
		goto a
	}
	ao = 2
	if uint32(al) < uint32(int32(uint32(y)>>(uint(ao)%32))) {
		goto u
	}
	ap = an
v:
	m.StepsLeft = b - 1
	aC = Fn2567(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	if aC != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2534(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	G = F + i<<3
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if as == h {
		S = j
		f = G
		T = C
		goto b
	}
	goto h
j:
	O = F + n<<3
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at == h {
		S = l
		f = O
		T = N
		goto b
	}
	goto k
l:
	g = W
	goto m
n:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	af = r
	ag = q
	x = o + Z<<2 + p<<3
	goto p
w:
	Z = int32(1) << (uint(V) % 32)
	goto x
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay - ah
	ai = g | ah
	goto r
s:
	y = an
	goto t
u:
	ap = ao << (uint(am) % 32)
	goto v
}
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, d, ar, c, z, h, A, e, B, i, C, j, D, E, F, G int32
	var as, H, I, J, K, L, k, l, n, N, O, at, P, Q, R, S int32
	var f, T, au, av, U, V, o, W, aw, X, g, p, Y, q, r, Z int32
	var aa, s, ab, ac, ad, t, ae, u, v, w, ax, af, ag, x, ay, ah int32
	var ai, az, aj, ak, al, aA, am, an, aB, y, ao, ap, aC int32
	aq = m.G0
	d = aq - 16
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ar == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = -2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = h * -480352335
	if uint32(A) <= 1 {
		goto c
	}
	e = A & z
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	i = int32(uint32(e) >> (uint(B) % 32))
	C = c + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto a
	}
	D = 32 - B
	if c != 0 {
		goto e
	}
	E = 0
f:
	F = c + E<<2
	if e == j&-2 {
		goto g
	}
h:
	H = -1
	I = int32(int64(H<<(uint(D)%32)) ^ int64(H))
	J = I & (i + 1)
	K = c + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto a
	}
	k = 2
	l = L
	n = J
	N = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto j
	}
k:
	P = (k + n) & I
	Q = c + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		k = k + 1
		l = R
		n = P
		N = Q
		goto i
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	e = z
	goto d
e:
	E = int32(1) << (uint(D) % 32)
	goto f
b:
	if uint32(S) < 2 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(f) | base.I64_extend_i32_u(T)<<32
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn2560(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	V = 32 - U
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = -2
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = aw * -480352335
	if uint32(X) <= 1 {
		goto l
	}
	g = X & W
m:
	p = int32(uint32(g) >> (uint(U) % 32))
	Y = 2
	q = o + p<<(uint(Y)%32)
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) < uint32(Y) {
		goto n
	}
	aa = -1
	s = 1
	ab = r
	ac = q
	ad = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | t
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = (s + ad) & int32(int64(aa<<(uint(V)%32))^int64(aa))
	v = ae + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(w) {
		s = s + t
		ab = w
		ac = v
		ad = u
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	af = w
	ag = v
	x = ae + int32(1)<<(uint(32-ax)%32)<<2 + u<<3
p:
	if af == 1 {
		goto q
	}
	ai = g
r:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = 1
	ak = az + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	am = 32 - aA
	an = aj << (uint(am) % 32)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB != 0 {
		goto s
	}
	y = 0
t:
	if uint32(ak+al) < uint32(int32(uint32(y*3)>>2)) {
		goto a
	}
	ao = 2
	if uint32(al) < uint32(int32(uint32(y)>>(uint(ao)%32))) {
		goto u
	}
	ap = an
v:
	m.StepsLeft = b - 1
	aC = Fn2497(m, l0, ap, 0)
	a = m.M
	b = m.StepsLeft
	if aC != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2534(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	G = F + i<<3
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if as == h {
		S = j
		f = G
		T = C
		goto b
	}
	goto h
j:
	O = F + n<<3
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at == h {
		S = l
		f = O
		T = N
		goto b
	}
	goto k
l:
	g = W
	goto m
n:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	af = r
	ag = q
	x = o + Z<<2 + p<<3
	goto p
w:
	Z = int32(1) << (uint(V) % 32)
	goto x
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay - ah
	ai = g | ah
	goto r
s:
	y = an
	goto t
u:
	ap = ao << (uint(am) % 32)
	goto v
}
func Fn2593(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, n, o, P, Q, R, g, s, t, c, u, S, T, U, V, W int32
	var X, Y, v, h, Z, aa, ab, p, w, x, y, d, k, z, A, B int32
	var ac, ad, ae, af, ag, ah, i, C, D, E, q, F, G, H, e, l int32
	var I, J, K, ai, aj, ak, al, am, an, j, L, N, O, f int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = r & -4
	switch r & 3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+28))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 25511584 {
		f = q
		goto a
	}
	e = H
	l = q
	I = F
	J = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if base.B2i32(base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|base.B2i32(e == 25511488)) == K)&base.B2i32(e != 25511464) == K {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aj&48 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ak != 25500332 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l+24)))
	j = al
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 25511584 {
		e = O
		l = j
		I = L
		J = N
		goto j
	}
	f = j
a:
	m.StepsLeft = b
	return f
i:
	p = *(*int32)(unsafe.Add(a, uint32(n)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 25511584 {
		f = p
		goto a
	}
	d = y
	k = p
	z = w
	A = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	if base.B2i32(base.B2i32(d == 25511560)|base.B2i32(d == 25511672)|(base.B2i32(d == 25511648)|base.B2i32(d == 25511608))|(base.B2i32(d == 25511536)|base.B2i32(d == 25511512)|base.B2i32(d == 25511488)) == B)&base.B2i32(d != 25511464) == B {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if ad&48 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ae != 25500332 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(k+24)))
	i = af
e:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 25511584 {
		d = E
		k = i
		z = C
		A = D
		goto l
	}
	f = i
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 25511584 {
		f = o
		goto a
	}
	g = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 0
	if base.B2i32(base.B2i32(c == 25511560)|base.B2i32(c == 25511672)|(base.B2i32(c == 25511648)|base.B2i32(c == 25511608))|(base.B2i32(c == 25511536)|base.B2i32(c == 25511512)|(base.B2i32(c == 25511488)|base.B2i32(c == 25511584))) == u)&base.B2i32(c != 25511464) == u {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if T&48 != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U != 25500332 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+24)))
	h = V
g:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 25511584 {
		g = h
		goto n
	}
	f = h
	goto a
o:
	S = *(*int32)(unsafe.Add(a, uint32(g+16)))
	h = S
	goto g
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if W&2 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	v = Y
q:
	h = v
	goto g
p:
	v = 0
	goto q
m:
	ac = *(*int32)(unsafe.Add(a, uint32(k+16)))
	i = ac
	goto e
d:
	ag = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	i = ah
	goto e
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l+16)))
	j = ai
	goto c
b:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+72))
	j = an
	goto c
}
func Fn2668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, t, u, J, ad, ae, af, ag, ah, aC, aD, v, ai, K, L, aj int32
	var aE, aF, aG, ak, aH, aI, aJ, aK, aL, al, N, f, c, h, d, l int32
	var aM, n, aN, o, aO, w, aP, x, am, y, O, an, ao, z, P, aQ int32
	var Q, A, R, S, ap, aq, i, j, e, p, aR, q, aS, r, aT, B int32
	var aU, C, ar, D, T, as, at, E, U, aV, V, F, W, X, au, aW int32
	var av, aw, ax, s, ay, Y, az, aX, aY, G, aZ, a0, H, Z, aa, ab int32
	var a1, a2, ac, a3, a4, g, a5, a6, a7, a8, I, a9, aA, k int32
	var ba, bb int64
	_, _ = aQ, aV
	aB = m.G0
	t = aB - 16
	m.G0 = t
	u = l0 + 624
	J = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = J << 5
	ae = u + ad
	af = l0 + 628
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(af+ad))))
	ag = l0 + 948
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ah != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aI = Fn3324(m, ag, t+15, 1)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = aJ + 1
	N = aL
	f = aK
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (N - 1) & 3
	c = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(h) < uint32(d) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = t + 16
	m.StepsLeft = b
	return k
n:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, ag, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	k = aA
	goto a
o:
	a8 = m.G0
	I = a8 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = 0
	m.StepsLeft = b - 1
	aX = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aX == az {
		k = az
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = *(*int64)(unsafe.Add(a, uint32(af+aY<<5)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(aZ) <= 19 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aa = (0-Z)&7 + Z
	ab = aa + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(a1) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ab
	if aa != 0 {
		g = aa
		goto d
	}
c:
	m.StepsLeft = b - 1
	a2 = Fn2611(m, G, 20)
	a = m.M
	b = m.StepsLeft
	ac = a2
q:
	if ac != 0 {
		g = ac
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+73)) = uint8(a4)
	k = 0
	goto a
e:
	aw = av & 255
	ax = 0
	if base.B2i32(14 < uint32(aw))|base.B2i32(int32(1)<<(uint(aw)%32)&16391 == ax) == ax {
		goto r
	}
	s = 0
	m.StepsLeft = b - 1
	ay = Fn2649(m, l0, s, l1, 1, s, s)
	a = m.M
	b = m.StepsLeft
	if ay == s {
		k = s
		goto a
	}
	Y = ay
	goto b
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	av = aW
	goto e
k:
	k = 0
	goto a
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	v = aC - aD
	ai = v + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(K) <= uint32(ai) {
		goto n
	}
	if uint32(K) <= uint32(v) {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(aj+v<<2)))
	if uint32(L) < uint32(aE) {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2)))
	if !(uint32(aF) <= uint32(L)) {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+(J+1)&3<<5))))
		av = aG
		goto e
	}
t:
	ak = (J + 1) & 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak<<5))))
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(aH)
	al = ah
	N = ak
	f = L
	goto l
f:
	aq = u + N<<5
	i = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(j) < uint32(e) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10874(m, j, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, z, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, w, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l+h<<2)))
	if uint32(aM) <= uint32(f) {
		goto z
	}
	x = 0
A:
	am = d - 2
	if uint32(am) <= uint32(x) {
		goto B
	}
	y = x
	O = am
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = int32(uint32(O-y)>>(uint(an)%32)) + y
	z = ao + an
	if uint32(d) <= uint32(z) {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+z<<2)))
	aQ = base.B2i32(uint32(f) < uint32(P))
	if uint32(f) < uint32(P) {
		goto D
	}
	Q = O
E:
	if uint32(f) < uint32(P) {
		goto F
	}
	A = z
G:
	if uint32(A) < uint32(Q) {
		y = A
		O = Q
		goto C
	}
	R = A
H:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = R
	S = R
g:
	ap = S
	goto f
z:
	n = h + 1
	if uint32(d) <= uint32(n) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	if uint32(f) < uint32(aN) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	o = h + 2
	if uint32(d) <= uint32(o) {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l+o<<2)))
	if uint32(f) < uint32(aO) {
		S = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	w = h + 3
	if uint32(d) <= uint32(w) {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l+w<<2)))
	if uint32(f) < uint32(aP) {
		S = o
		goto g
	}
	x = w
	goto A
I:
	ap = h
	goto f
B:
	R = x
	goto H
D:
	Q = ao
	goto E
F:
	A = y
	goto G
h:
	if ap == au {
		goto s
	}
	Y = 0
	goto b
J:
	m.StepsLeft = b - 1
	Fn10874(m, E, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, B, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(p+j<<2)))
	if uint32(aR) <= uint32(i) {
		goto N
	}
	C = 0
O:
	ar = e - 2
	if uint32(ar) <= uint32(C) {
		goto P
	}
	D = C
	T = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = int32(uint32(T-D)>>(uint(as)%32)) + D
	E = at + as
	if uint32(e) <= uint32(E) {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(p+E<<2)))
	aV = base.B2i32(uint32(i) < uint32(U))
	if uint32(i) < uint32(U) {
		goto R
	}
	V = T
S:
	if uint32(i) < uint32(U) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(V) {
		D = F
		T = V
		goto Q
	}
	W = F
V:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = W
	X = W
i:
	au = X
	goto h
N:
	q = j + 1
	if uint32(e) <= uint32(q) {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(i) < uint32(aS) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	r = j + 2
	if uint32(e) <= uint32(r) {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	if uint32(i) < uint32(aT) {
		X = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	B = j + 3
	if uint32(e) <= uint32(B) {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p+B<<2)))
	if uint32(i) < uint32(aU) {
		X = r
		goto i
	}
	C = B
	goto O
W:
	au = j
	goto h
P:
	W = C
	goto V
R:
	V = at
	goto S
T:
	F = D
	goto U
r:
	Y = 0
	goto b
d:
	a5 = 1062
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	a7 = a6 & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bb&-4294967296 | ba
	k = g
	goto a
p:
	m.StepsLeft = b - 1
	a0 = Fn2612(m, G, 20)
	a = m.M
	b = m.StepsLeft
	ac = a0
	goto q
}
func Fn2669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, q, J, K, r, L, g, N, O, P, s, t, u int32
	var Q, v, w, R, S, x, e, y, z, A, B, T, C, D, U, V int32
	var E, W, j, X, k, Y, Z, aa, F, ab, h, ac, ad, i, l, n int32
	var o, ae, af, p, ag, ah, d, ai, aj, ak, f int32
	var al, am int64
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l0+H<<5+628))))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if J&1 == 0 {
		goto d
	}
e:
	r = 0
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(N)
	m.StepsLeft = b - 1
	O = Fn2739(m, l0, g+4, 286, g+12)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if 3 <= uint32(P) {
		goto f
	}
	m.G0 = g + 16
	if O == 0 {
		f = r
		goto a
	}
g:
	s = l0 + 948
	t = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if t != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	R = Fn3324(m, s, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	x = S
j:
	if x&255 == 15 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 271, 0, 1)
	a = m.M
	b = m.StepsLeft
i:
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
d:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(q)+33)))
	if K&64 == 0 {
		goto g
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = 0
	y = 1
	m.StepsLeft = b - 1
	z = Fn2649(m, l0, e, l1, y, e, y)
	a = m.M
	b = m.StepsLeft
	if z == e {
		f = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if A != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	U = Fn3324(m, s, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		f = e
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	E = V
m:
	if E != 16 {
		goto n
	}
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	X = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.StepsLeft = b - 1
	k = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if k == 0 {
		f = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab | 4096
	am = int64(*(*uint32)(unsafe.Add(a, uint32(k)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(ac) <= 23 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = (0-l)&7 + l
	o = n + 24
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(ae) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	if n != 0 {
		d = n
		goto c
	}
b:
	m.StepsLeft = b - 1
	af = Fn2611(m, h, 24)
	a = m.M
	b = m.StepsLeft
	p = af
p:
	if p != 0 {
		d = p
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+73)) = uint8(ah)
	f = e
	goto a
h:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = t - u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = (Q + u) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(w)
	x = w
	goto j
l:
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = A - B
	T = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	C = (T + B) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+C<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(D)
	E = D
	goto m
n:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 266, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = e
	goto a
c:
	ai = 1061
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ak = aj & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = am<<32 | al
	f = d
	goto a
o:
	m.StepsLeft = b - 1
	ad = Fn2612(m, h, 24)
	a = m.M
	b = m.StepsLeft
	p = ad
	goto p
}
func Fn2725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var l, ag, b, d, ah, F, G, f, H, h, I, n, J, o, K, L int32
	var p, ai, aj, N, q, O, r, s, P, Q, ak, e, t, u, v, w int32
	var R, S, x, al, T, U, V, W, g, am, an, X, Y, Z, ao, aa int32
	var ab, y, z, ac, ap, ad, A, B, C, ae int32
	var af, aq, ar, as, D, E, at, au, i, j, av, k int64
	l = 0
	ag = m.G0
	b = ag - 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if ah != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = U << 4
	if U != 0 {
		goto g
	}
h:
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(ao)
	aa = V + d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	m.StepsLeft = c
	return
a:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.StepsLeft = c
	return
b:
	y = base.I32_wrap_i64(int64(uint64(k) >> 32))
	z = base.I32_wrap_i64(k)
	if z == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < uint32(ap) {
		goto j
	}
	ad = 0
k:
	A = z
	B = y
	C = ad
	goto a
f:
	F = -2
	G = l2 * -1640531527
	if uint32(G) <= 1 {
		goto l
	}
	f = G & F
m:
	H = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == H {
		A = l
		B = l
		C = H
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	I = base.I32_wrap_i64(af) & 255
	n = int32(uint32(f) >> (uint(I) % 32))
	J = 2
	o = h + n<<(uint(J)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	K = 32 - I
	L = h + int32(1)<<(uint(K)%32)<<(uint(J)%32) + n<<4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto n
	}
	if p&-2 != f {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if l2 != ai {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = ar
	goto b
l:
	f = F
	goto m
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = aq
	goto b
c:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aj)
	N = -1
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	q = h
	O = n
	r = 1
	s = p
	P = o
	Q = l
	D = af
	E = as
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Q != 0 {
		e = q
		t = b
		i = D
		j = E
		u = 1
		goto d
	}
	if s == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = s | 1
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = ak
	t = b + 8
	i = au
	j = E
	u = 0
d:
	v = (O + r) & int32(int64(N<<(uint(K)%32))^int64(N))
	w = e + v<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if e != 0 {
		goto q
	}
	R = 0
r:
	S = e + R<<2 + v<<4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		goto s
	}
	T = t
t:
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	av = *(*int64)(unsafe.Add(a, uint32(T)))
	k = av
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e = q
	t = b
	i = D
	j = at
	u = 1
	goto d
q:
	R = int32(1) << (uint(32-base.I32_wrap_i64(i)&255) % 32)
	goto r
e:
	q = e
	O = v
	r = r + 1
	s = x
	P = w
	Q = u
	D = i
	E = j
	goto o
s:
	if x&-2 != f {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if l2 != al {
		goto e
	}
	T = b + 8
	goto t
g:
	W = V
	g = d + 8
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == l2 {
		goto v
	}
	Y = 16
	Z = W - Y
	if Z != 0 {
		W = Z
		g = g + Y
		goto u
	}
	goto h
v:
	an = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	m.StepsLeft = c
	return
i:
	ac = 0
	A = ac
	B = y
	C = ac
	goto a
j:
	ad = z
	goto k
}
func Fn2856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, t, u, J, ad, ae, af, ag, ah, aC, aD, v, ai, K, L, aj int32
	var aE, aF, aG, ak, aH, aI, aJ, aK, aL, al, N, f, c, h, d, l int32
	var aM, n, aN, o, aO, w, aP, x, am, y, O, an, ao, z, P, aQ int32
	var Q, A, R, S, ap, aq, i, j, e, p, aR, q, aS, r, aT, B int32
	var aU, C, ar, D, T, as, at, E, U, aV, V, F, W, X, au, aW int32
	var av, aw, ax, s, ay, Y, az, aX, aY, G, aZ, a0, H, Z, aa, ab int32
	var a1, a2, ac, a3, a4, g, a5, a6, a7, a8, I, a9, aA, k int32
	var ba, bb int64
	_, _ = aQ, aV
	aB = m.G0
	t = aB - 16
	m.G0 = t
	u = l0 + 624
	J = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = J << 5
	ae = u + ad
	af = l0 + 628
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(af+ad))))
	ag = l0 + 948
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ah != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aI = Fn3351(m, ag, t+15, 1)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = aJ + 1
	N = aL
	f = aK
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (N - 1) & 3
	c = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(h) < uint32(d) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = t + 16
	m.StepsLeft = b
	return k
n:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, ag, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	k = aA
	goto a
o:
	a8 = m.G0
	I = a8 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = 0
	m.StepsLeft = b - 1
	aX = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aX == az {
		k = az
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = *(*int64)(unsafe.Add(a, uint32(af+aY<<5)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(aZ) <= 19 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aa = (0-Z)&7 + Z
	ab = aa + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(a1) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ab
	if aa != 0 {
		g = aa
		goto d
	}
c:
	m.StepsLeft = b - 1
	a2 = Fn2611(m, G, 20)
	a = m.M
	b = m.StepsLeft
	ac = a2
q:
	if ac != 0 {
		g = ac
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+73)) = uint8(a4)
	k = 0
	goto a
e:
	aw = av & 255
	ax = 0
	if base.B2i32(14 < uint32(aw))|base.B2i32(int32(1)<<(uint(aw)%32)&16391 == ax) == ax {
		goto r
	}
	s = 0
	m.StepsLeft = b - 1
	ay = Fn2838(m, l0, s, l1, 1, s, s)
	a = m.M
	b = m.StepsLeft
	if ay == s {
		k = s
		goto a
	}
	Y = ay
	goto b
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	av = aW
	goto e
k:
	k = 0
	goto a
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	v = aC - aD
	ai = v + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(K) <= uint32(ai) {
		goto n
	}
	if uint32(K) <= uint32(v) {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(aj+v<<2)))
	if uint32(L) < uint32(aE) {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2)))
	if !(uint32(aF) <= uint32(L)) {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+(J+1)&3<<5))))
		av = aG
		goto e
	}
t:
	ak = (J + 1) & 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak<<5))))
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(aH)
	al = ah
	N = ak
	f = L
	goto l
f:
	aq = u + N<<5
	i = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(j) < uint32(e) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10874(m, j, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, z, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, w, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l+h<<2)))
	if uint32(aM) <= uint32(f) {
		goto z
	}
	x = 0
A:
	am = d - 2
	if uint32(am) <= uint32(x) {
		goto B
	}
	y = x
	O = am
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = int32(uint32(O-y)>>(uint(an)%32)) + y
	z = ao + an
	if uint32(d) <= uint32(z) {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+z<<2)))
	aQ = base.B2i32(uint32(f) < uint32(P))
	if uint32(f) < uint32(P) {
		goto D
	}
	Q = O
E:
	if uint32(f) < uint32(P) {
		goto F
	}
	A = z
G:
	if uint32(A) < uint32(Q) {
		y = A
		O = Q
		goto C
	}
	R = A
H:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = R
	S = R
g:
	ap = S
	goto f
z:
	n = h + 1
	if uint32(d) <= uint32(n) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	if uint32(f) < uint32(aN) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	o = h + 2
	if uint32(d) <= uint32(o) {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l+o<<2)))
	if uint32(f) < uint32(aO) {
		S = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	w = h + 3
	if uint32(d) <= uint32(w) {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l+w<<2)))
	if uint32(f) < uint32(aP) {
		S = o
		goto g
	}
	x = w
	goto A
I:
	ap = h
	goto f
B:
	R = x
	goto H
D:
	Q = ao
	goto E
F:
	A = y
	goto G
h:
	if ap == au {
		goto s
	}
	Y = 0
	goto b
J:
	m.StepsLeft = b - 1
	Fn10874(m, E, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, B, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(p+j<<2)))
	if uint32(aR) <= uint32(i) {
		goto N
	}
	C = 0
O:
	ar = e - 2
	if uint32(ar) <= uint32(C) {
		goto P
	}
	D = C
	T = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = int32(uint32(T-D)>>(uint(as)%32)) + D
	E = at + as
	if uint32(e) <= uint32(E) {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(p+E<<2)))
	aV = base.B2i32(uint32(i) < uint32(U))
	if uint32(i) < uint32(U) {
		goto R
	}
	V = T
S:
	if uint32(i) < uint32(U) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(V) {
		D = F
		T = V
		goto Q
	}
	W = F
V:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = W
	X = W
i:
	au = X
	goto h
N:
	q = j + 1
	if uint32(e) <= uint32(q) {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(i) < uint32(aS) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	r = j + 2
	if uint32(e) <= uint32(r) {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	if uint32(i) < uint32(aT) {
		X = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	B = j + 3
	if uint32(e) <= uint32(B) {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p+B<<2)))
	if uint32(i) < uint32(aU) {
		X = r
		goto i
	}
	C = B
	goto O
W:
	au = j
	goto h
P:
	W = C
	goto V
R:
	V = at
	goto S
T:
	F = D
	goto U
r:
	Y = 0
	goto b
d:
	a5 = 1062
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	a7 = a6 & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bb&-4294967296 | ba
	k = g
	goto a
p:
	m.StepsLeft = b - 1
	a0 = Fn2612(m, G, 20)
	a = m.M
	b = m.StepsLeft
	ac = a0
	goto q
}
func Fn2857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, q, J, K, r, L, g, N, O, P, s, t, u int32
	var Q, v, w, R, S, x, e, y, z, A, B, T, C, D, U, V int32
	var E, W, j, X, k, Y, Z, aa, F, ab, h, ac, ad, i, l, n int32
	var o, ae, af, p, ag, ah, d, ai, aj, ak, f int32
	var al, am int64
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l0+H<<5+628))))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if J&1 == 0 {
		goto d
	}
e:
	r = 0
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(N)
	m.StepsLeft = b - 1
	O = Fn2739(m, l0, g+4, 286, g+12)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if 3 <= uint32(P) {
		goto f
	}
	m.G0 = g + 16
	if O == 0 {
		f = r
		goto a
	}
g:
	s = l0 + 948
	t = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if t != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	R = Fn3351(m, s, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	x = S
j:
	if x&255 == 15 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 271, 0, 1)
	a = m.M
	b = m.StepsLeft
i:
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
d:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(q)+33)))
	if K&64 == 0 {
		goto g
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = 0
	y = 1
	m.StepsLeft = b - 1
	z = Fn2838(m, l0, e, l1, y, e, y)
	a = m.M
	b = m.StepsLeft
	if z == e {
		f = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if A != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	U = Fn3351(m, s, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		f = e
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	E = V
m:
	if E != 16 {
		goto n
	}
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	X = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.StepsLeft = b - 1
	k = Fn2866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if k == 0 {
		f = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab | 4096
	am = int64(*(*uint32)(unsafe.Add(a, uint32(k)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(ac) <= 23 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = (0-l)&7 + l
	o = n + 24
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(ae) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	if n != 0 {
		d = n
		goto c
	}
b:
	m.StepsLeft = b - 1
	af = Fn2611(m, h, 24)
	a = m.M
	b = m.StepsLeft
	p = af
p:
	if p != 0 {
		d = p
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+73)) = uint8(ah)
	f = e
	goto a
h:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = t - u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = (Q + u) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(w)
	x = w
	goto j
l:
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = A - B
	T = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	C = (T + B) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+C<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(D)
	E = D
	goto m
n:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 266, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = e
	goto a
c:
	ai = 1061
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ak = aj & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = am<<32 | al
	f = d
	goto a
o:
	m.StepsLeft = b - 1
	ad = Fn2612(m, h, 24)
	a = m.M
	b = m.StepsLeft
	p = ad
	goto p
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, c, L, bU, bV, o, d, N, bW, f, h, bX, aH, aI, p, aJ int32
	var w, aK, O, aL, P, aM, aN, Q, bY, bZ, aO, R, aP, S, T, aQ int32
	var aR, b0, l, U, V, W, X, aS, aT, Y, b1, aU, aV, aW, aX, q int32
	var b2, b3, aY, aZ, a0, b4, a1, a2, Z, aa, a3, b5, a4, ab, ac, ad int32
	var a5, b6, b7, b8, b9, ca, ae, cb, a6, cc, af, j, a7, cd, a8, ce int32
	var cf, cg, x, e, ag, ch, g, i, ci, a9, ba, r, bb, y, bc, ah int32
	var bd, ai, be, bf, aj, cj, ck, bg, ak, bh, al, am, bi, bj, cl, n int32
	var an, ao, ap, aq, bk, bl, ar, cm, bm, bn, bo, bp, s, cn, co, bq int32
	var br, bs, cp, bt, bu, as, at, bv, cq, bw, au, av, aw, bx, cr, cs int32
	var ct, cu, cv, by, cw, bz, cx, t, z, bA, cy, bB, cz, cA, A, bC int32
	var cB, cC, u, cD, B, cE, cF, v, bD, bE, C, bF, D, ax, bG, bH int32
	var ay, cG, bI, bJ, bK, bL, az, E, aA, cH, bM, bN, bO, bP, bQ, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aB, aC, cT, cU, k int32
	var bR, cV, cW, cX, aD, aE, cY, cZ, F, G, c0, H, bS, c1, c2, c3 int64
	var aF, aG, c4, c5, I, J, c6, K int64
	bT = m.G0
	c = bT - 32
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if L == bV {
		goto e
	}
	if l3 == 14 {
		goto z
	}
	x = L
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 4
	ag = 0
	ch = m.G0
	g = ch - 16
	i = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+392)))
	if ci != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = bn << 4
	if bn != 0 {
		goto C
	}
D:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(cp)
	bt = bo + i + 8
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bt
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
l:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cr == 0 {
		goto E
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if cv != 0 {
		goto m
	}
n:
	by = 0
	m.StepsLeft = b - 1
	cw = Fn2726(m, x, l0, c+4, l1, l3, l4, by)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto c
	}
	k = by
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
f:
	cT = aB | 256
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cU
	k = 1
	goto b
e:
	A = 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if cB&257 != A {
		k = A
		goto b
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+33)))
	if cC&64 != 0 {
		k = A
		goto b
	}
	u = c + 4
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	B = cD + 304
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if cE != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
z:
	o = L
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = c + 4
	N = 0
	bW = m.G0
	f = bW - 16
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if bX != 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = aV << 4
	if aV != 0 {
		goto I
	}
J:
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(b4)
	a1 = aW + h + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
o:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if b6 == 0 {
		goto K
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if ca != 0 {
		goto p
	}
q:
	ae = 0
	m.StepsLeft = b - 1
	cb = Fn2726(m, o, l0, c+4, l1, 14, l4, ae)
	a = m.M
	b = m.StepsLeft
	if cb == ae {
		k = ae
		goto b
	}
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if a8 != cf {
		o = a8
		goto G
	}
	goto e
L:
	cg = j | 256
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cg)
	k = 1
	goto b
h:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	goto o
i:
	Z = base.I32_wrap_i64(int64(uint64(H) >> 32))
	aa = base.I32_wrap_i64(H)
	if aa == 0 {
		goto M
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1 < uint32(b5) {
		goto N
	}
	a4 = 0
O:
	ab = aa
	ac = Z
	ad = a4
	goto h
H:
	aH = -2
	aI = l1 * -1640531527
	if uint32(aI) <= 1 {
		goto P
	}
	p = aI & aH
Q:
	aJ = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if w == aJ {
		ab = N
		ac = N
		ad = aJ
		goto h
	}
	bR = *(*int64)(unsafe.Add(a, uint32(h)))
	aK = base.I32_wrap_i64(bR) & 255
	O = int32(uint32(p) >> (uint(aK) % 32))
	aL = 2
	P = w + O<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	aM = 32 - aK
	aN = w + int32(1)<<(uint(aM)%32)<<(uint(aL)%32) + O<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto R
	}
	if Q&-2 != p {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if l1 != bY {
		goto r
	}
	cW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	H = cW
	goto i
P:
	p = aH
	goto Q
R:
	cV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	H = cV
	goto i
r:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bZ)
	aO = -1
	cX = *(*int64)(unsafe.Add(a, uint32(f)))
	R = w
	aP = O
	S = 1
	T = Q
	aQ = P
	aR = N
	aD = bR
	aE = cX
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR != 0 {
		l = R
		U = f
		F = aD
		G = aE
		V = 1
		goto s
	}
	if T == 1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = T | 1
	cZ = *(*int64)(unsafe.Add(a, uint32(h)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = b0
	U = f + 8
	F = cZ
	G = aE
	V = 0
s:
	W = (aP + S) & int32(int64(aO<<(uint(aM)%32))^int64(aO))
	X = l + W<<2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	if l != 0 {
		goto U
	}
	aS = 0
V:
	aT = l + aS<<2 + W<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aT
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto W
	}
	aU = U
X:
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	c0 = *(*int64)(unsafe.Add(a, uint32(aU)))
	H = c0
	goto i
T:
	cY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	l = R
	U = f
	F = aD
	G = cY
	V = 1
	goto s
U:
	aS = int32(1) << (uint(32-base.I32_wrap_i64(F)&255) % 32)
	goto V
t:
	R = l
	aP = W
	S = S + 1
	T = Y
	aQ = X
	aR = V
	aD = F
	aE = G
	goto S
W:
	if Y&-2 != p {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 != b1 {
		goto t
	}
	aU = f + 8
	goto X
I:
	aX = aW
	q = h + 8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b2 == l1 {
		goto Z
	}
	aZ = 16
	a0 = aX - aZ
	if a0 != 0 {
		aX = a0
		q = q + aZ
		goto Y
	}
	goto J
Z:
	b3 = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	goto o
M:
	a3 = 0
	ab = a3
	ac = Z
	ad = a3
	goto h
N:
	a4 = aa
	goto O
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 0 {
		goto aa
	}
	af = cc
ab:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(af)+12)))
	if int32(1)<<(uint(j)%32)&17416 != 0 {
		goto ac
	}
	a7 = 0
ad:
	if a7 != 0 {
		goto g
	}
	if uint32(j) < 2 {
		goto L
	}
	if j == 15 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(j == 13)&base.B2i32(o == cd) == 0 {
		aB = j
		aC = af
		goto f
	}
	goto g
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b7 == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(b9) <= 1 {
		goto q
	}
	goto p
aa:
	af = a6
	goto ab
ac:
	a7 = base.B2i32(uint32(j) <= 14)
	goto ad
j:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	goto l
k:
	as = base.I32_wrap_i64(int64(uint64(K) >> 32))
	at = base.I32_wrap_i64(K)
	if at == 0 {
		goto ae
	}
	cq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1 < uint32(cq) {
		goto af
	}
	bw = 0
ag:
	au = at
	av = as
	aw = bw
	goto j
B:
	a9 = -2
	ba = l1 * -1640531527
	if uint32(ba) <= 1 {
		goto ah
	}
	r = ba & a9
ai:
	bb = 0
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if y == bb {
		au = ag
		av = ag
		aw = bb
		goto j
	}
	bS = *(*int64)(unsafe.Add(a, uint32(i)))
	bc = base.I32_wrap_i64(bS) & 255
	ah = int32(uint32(r) >> (uint(bc) % 32))
	bd = 2
	ai = y + ah<<(uint(bd)%32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ai
	be = 32 - bc
	bf = y + int32(1)<<(uint(be)%32)<<(uint(bd)%32) + ah<<4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bf
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto aj
	}
	if aj&-2 != r {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if l1 != cj {
		goto u
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	K = c2
	goto k
ah:
	r = a9
	goto ai
aj:
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	K = c1
	goto k
u:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ck)
	bg = -1
	c3 = *(*int64)(unsafe.Add(a, uint32(g)))
	ak = y
	bh = ah
	al = 1
	am = aj
	bi = ai
	bj = ag
	aF = bS
	aG = c3
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj != 0 {
		n = ak
		an = g
		I = aF
		J = aG
		ao = 1
		goto v
	}
	if am == 1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = am | 1
	c5 = *(*int64)(unsafe.Add(a, uint32(i)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = cl
	an = g + 8
	I = c5
	J = aG
	ao = 0
v:
	ap = (bh + al) & int32(int64(bg<<(uint(be)%32))^int64(bg))
	aq = n + ap<<2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
	if n != 0 {
		goto am
	}
	bk = 0
an:
	bl = n + bk<<2 + ap<<4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bl
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto ao
	}
	bm = an
ap:
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	c6 = *(*int64)(unsafe.Add(a, uint32(bm)))
	K = c6
	goto k
al:
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	n = ak
	an = g
	I = aF
	J = c4
	ao = 1
	goto v
am:
	bk = int32(1) << (uint(32-base.I32_wrap_i64(I)&255) % 32)
	goto an
w:
	ak = n
	bh = ap
	al = al + 1
	am = ar
	bi = aq
	bj = ao
	aF = I
	aG = J
	goto ak
ao:
	if ar&-2 != r {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if l1 != cm {
		goto w
	}
	bm = g + 8
	goto ap
C:
	bp = bo
	s = i + 8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if cn == l1 {
		goto ar
	}
	br = 16
	bs = bp - br
	if bs != 0 {
		bp = bs
		s = s + br
		goto aq
	}
	goto D
ar:
	co = 257
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	goto l
ae:
	bv = 0
	au = bv
	av = as
	aw = bv
	goto j
af:
	bw = at
	goto ag
c:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if bB != cA {
		x = bB
		goto A
	}
	goto e
m:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 0 {
		goto as
	}
	t = cx
at:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if 15 < uint32(z) {
		aB = z
		aC = t
		goto f
	}
	bA = int32(1) << (uint(z) % 32)
	if bA&17416 == 0 {
		goto au
	}
	if l3 != 10 {
		goto c
	}
	cy = 10
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(cy)
	goto c
E:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if uint32(cu) <= 1 {
		goto n
	}
	goto m
as:
	t = bz
	goto at
au:
	if bA&32771 != 0 {
		goto c
	}
	aB = z
	aC = t
	goto f
x:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cK == 0 {
		goto av
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch cN {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = -1
	k = A
	goto b
F:
	cF = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if cF == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(B)+24))
	bD = -2
	bE = l1 * -1640531527
	if uint32(bE) <= 1 {
		goto aB
	}
	C = bE & bD
aC:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	D = int32(uint32(C) >> (uint(bF) % 32))
	ax = *(*int32)(unsafe.Add(a, uint32(v+D<<2)))
	if ax == 0 {
		goto d
	}
	bG = 32 - bF
	if v != 0 {
		goto aD
	}
	bH = 0
aE:
	ay = v + bH<<2
	if C == ax&-2 {
		goto aF
	}
aG:
	bI = -1
	bJ = int32(int64(bI<<(uint(bG)%32)) ^ int64(bI))
	bK = bJ & (D + 1)
	bL = *(*int32)(unsafe.Add(a, uint32(v+bK<<2)))
	if bL == 0 {
		goto d
	}
	az = 2
	E = bK
	aA = bL
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == aA&-2 {
		goto aI
	}
aJ:
	bM = (az + E) & bJ
	bN = *(*int32)(unsafe.Add(a, uint32(v+bM<<2)))
	if bN != 0 {
		az = az + 1
		E = bM
		aA = bN
		goto aH
	}
d:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto x
aK:
	bQ = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+5)) = uint16(bQ)
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(bQ)
	cJ = *(*int32)(unsafe.Add(a, uint32(ay+bO<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	goto x
aB:
	C = bD
	goto aC
aD:
	bH = int32(1) << (uint(bG) % 32)
	goto aE
y:
	if 1 < uint32(bP) {
		goto aK
	}
	goto d
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(ay+D<<3)))
	if l1 == cG {
		bO = D
		bP = ax
		goto y
	}
	goto aG
aI:
	cH = *(*int32)(unsafe.Add(a, uint32(ay+E<<3)))
	if l1 == cH {
		bO = E
		bP = aA
		goto y
	}
	goto aJ
av:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+1)))
	if cL == 0 {
		goto a
	}
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+1)) = uint8(cM)
	goto a
aA:
	cS = 275
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cS)
	goto a
az:
	cR = 274
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cR)
	goto a
ay:
	cQ = 272
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cQ)
	goto a
ax:
	cP = 261
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cP)
	goto a
aw:
	cO = 260
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cO)
	goto a
}
func Fn3425(m *base.Module, l0 int32) {
	var aw uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, o, ax, E, F, G, p, ay, H, I, i, az, f, aA, aB, j int32
	var J, k, K, L, N, l, O, P, Q, aC, aD, aE, aF, R, q, aG int32
	var S, T, aH, aI, U, e, V, W, r, X, s, Y, aJ, aK, h, aL int32
	var Z, aM, aN, aa, ab, ac, ad, ae, t, c, d, aO, u, v, aP, aQ int32
	var af, ag, ah, ai, aR, aj, w, ak, al, am, aS, an, x, y, aT, ao int32
	var ap, z, aq, g, A, ar, B, as, at, n, au, C, av, aU int32
	_ = aK
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto c
	}
	o = D
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+152)), uint32(ax))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if E&1 != 0 {
		goto c
	}
	F = E & -2
	if F != 0 {
		o = F
		goto g
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G == 0 {
		goto d
	}
	p = G
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+152)), uint32(ay))
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if H&1 != 0 {
		goto d
	}
	I = H & -2
	if I != 0 {
		p = I
		goto h
	}
d:
	i = l0 + 184
	az = m.G0
	f = az - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	aA = *(*int32)(unsafe.Add(a, uint32(i)+76))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+72))
	j = aA | aB
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 1
	if j != 0 {
		goto i
	}
	J = -1
j:
	if j&1 != 0 {
		goto k
	}
	k = J
l:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	if 17 < uint32(k) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	if K == 0 {
		goto m
	}
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aE = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aD)+152)), uint32(aE))
	m.StepsLeft = b - 1
	Fn3428(m, f+12)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if aF != 0 {
		goto e
	}
a:
	m.G0 = f + 32
	R = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if R == 0 {
		goto f
	}
	q = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+21)) = uint8(aG)
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if S&1 != 0 {
		goto f
	}
	T = S & -2
	if T != 0 {
		q = T
		goto n
	}
f:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if aH == 2 {
		goto o
	}
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if U != 0 {
		goto q
	}
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ap != 0 {
		goto s
	}
t:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+293)) = uint8(aU)
	m.StepsLeft = b
	return
i:
	J = base.I32_ctz(j)
	goto j
k:
	k = 0
	goto l
m:
	if k == 17 {
		goto a
	}
	L = int32(-2) << (uint(k) % 32) & j
	if L == 0 {
		goto a
	}
	N = base.I32_ctz(L)
	if 17 < uint32(N) {
		goto a
	}
	l = N
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+l<<2)))
	if O != 0 {
		aC = 1
		*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aC)
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
		goto e
	}
	if l == 17 {
		goto a
	}
	P = int32(-2) << (uint(l) % 32) & j
	if P == 0 {
		goto a
	}
	Q = base.I32_ctz(P)
	if uint32(Q) <= 17 {
		l = Q
		goto u
	}
	goto a
o:
	aI = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+297)) = uint16(aI)
	goto p
q:
	e = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if V&1 != 0 {
		goto w
	}
	W = V & -2
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = W
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = -2
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(r&X)+12)) = s | r&Y
	*(*int32)(unsafe.Add(a, uint32(s&X)+16)) = r | s&Y
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if aJ == 0 {
		goto y
	}
z:
	h = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+20)), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+28)), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+36)), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+40)), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+44)), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+48)), uint32(h))
	aL = 192
	Z = e + aL
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+192))))
	if aM&1 == h {
		goto A
	}
	ae = h
B:
	t = ae
C:
	aw++
	if aw&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = t<<14 + e
	d = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+4)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+8)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+12)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+16)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+20)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+24)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+28)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+32)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+36)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+40)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+44)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+48)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+52)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+56)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+60)), uint32(d))
	aO = 64
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+64)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+68)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+72)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+76)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+80)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+84)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+88)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+92)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+96)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+100)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+104)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+108)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+112)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+116)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+120)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+124)), uint32(d))
	u = t + 1
	if u == aO {
		goto b
	}
	v = int32(uint32(u) >> 5)
	aP = 0
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+v<<2)))))
	af = aQ & (int32(-1) << (uint(u) % 32))
	if af == aP {
		goto D
	}
	ah = af
	ai = v
E:
	t = base.I32_ctz(ah) | ai<<5
	goto C
w:
	W = 0
	goto x
y:
	m.StepsLeft = b - 1
	aK = Fn3423(m, l0, e, 2, 0)
	a = m.M
	b = m.StepsLeft
	goto z
F:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+268))
	aj = aR & 131071
	if aj != 0 {
		goto G
	}
	w = 17
H:
	ak = i + w<<2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = -2
	x = aS & an
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(y&an)+16)) = y&1 | e
J:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = int32(int64(aT) | int64(int32(1)<<(uint(w)%32)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if ao != 0 {
		e = ao
		goto v
	}
	goto r
b:
	goto F
A:
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	aa = aN & -2
	if aa != 0 {
		goto K
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+196))))
	if ab == 0 {
		goto b
	}
	ac = ab
	ad = 32
L:
	ae = ad | base.I32_ctz(ac)
	goto B
K:
	ac = aa
	ad = 0
	goto L
D:
	if v == 1 {
		goto b
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+196))))
	if ag == 0 {
		goto b
	}
	ah = ag
	ai = 1
	goto E
G:
	w = base.I32_clz(aj) ^ 31
	goto H
I:
	am = e | 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	goto J
s:
	z = ap
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = aq & -2
	if z == g {
		goto N
	}
O:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = -2
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(A&ar))) = B | A&as
	*(*int32)(unsafe.Add(a, uint32(B&ar)+4)) = A | B&as
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	at = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+16)), uint32(at))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if n == at {
		goto P
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(C&-2))) = C&1 | g
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = g
	av = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if av != 0 {
		z = av
		goto M
	}
	goto t
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = 0
	goto O
P:
	au = aq | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	goto Q
}
func Fn3526(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, e, d, g, h, i, q, j, k, l, r, s, t, u, n int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, f, o int32
	_, _, _, _, _, _, _, _, _, _, _, _ = x, A, D, G, J, N, Q, T, W, Z, ac, af
	p = m.G0
	c = p - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = e & -8
	g = 7
	h = e & g
	if h == g {
		goto c
	}
	l = h
d:
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if r == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-8)))
	n = u & 3
f:
	switch n {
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
	default:
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 7
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	j = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[20])))
	if uint32(i) <= uint32(j) {
		goto s
	}
	k = j
t:
	l = k
	goto d
s:
	k = i
	goto t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto u
	}
	o = 6
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+32))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+28))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8495331)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[20])))
	n = t
	goto f
u:
	if f == d {
		goto b
	}
	o = f | l
	goto v
}
func Fn3722(m *base.Module, l0 int32, l1 int64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, r float64
	var d, e, h, f, s, G, t, H, I, u, v, w, J, K, L, aw int32
	var i, ax, N, O, ay, j, az int32
	var P, Q, R, k, S, T, g, U, x, V, c, W, l, X, Y, y int64
	var Z, aa, z, n, ab, ac, ad, A, ae, af, ag, o, ah, ai, aj, ak int64
	var al, B, p, am, an, ao, C, ap, aq, q, ar, as, D, at, au, E int64
	var av int64
	F = float64(0)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d != 0 {
		goto b
	}
	L = 0
	aw = m.G0
	i = aw - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	m.StepsLeft = b - 1
	ax = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = ax
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = f + 1
	if uint32(N) < uint32(d) {
		goto d
	}
	O = N
e:
	ay = m.G0
	j = ay - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	m.StepsLeft = b - 1
	az = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = az
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = 9223372036854775807
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int64)(unsafe.Add(a, uint32(e)+88))
	R = *(*int64)(unsafe.Add(a, uint32(e)+80))
	k = Q - R
	if uint64(P) <= uint64(k) {
		goto f
	}
	S = k
g:
	if 0 < k {
		goto h
	}
	T = k
i:
	if uint64(R) < uint64(Q) {
		goto j
	}
	g = T
k:
	if l1 <= g {
		r = F
		goto a
	}
	if d != 1 {
		goto l
	}
	av = g
m:
	r = base.F64_div(base.F64_convert_i64_s(l1-av), base.F64_convert_i64_u(l1))
a:
	m.StepsLeft = b
	return r
f:
	S = P
	goto g
h:
	T = int64(-9223372036854775807 - 1)
	goto i
j:
	g = S
	goto k
l:
	U = g
	x = g
	h = e
	f = 0
	s = 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 9223372036854775807
	G = e + s*2176
	c = *(*int64)(unsafe.Add(a, uint32(G)+88))
	W = *(*int64)(unsafe.Add(a, uint32(G)+80))
	l = c - W
	if uint64(V) <= uint64(l) {
		goto o
	}
	X = l
p:
	if 0 < l {
		goto q
	}
	Y = l
r:
	if uint64(W) < uint64(c) {
		goto s
	}
	y = Y
t:
	if l1 <= y {
		r = F
		goto a
	}
	Z = y + U
	aa = 9223372036854775807
	z = *(*int64)(unsafe.Add(a, uint32(h)+88))
	n = c - z
	if uint64(aa) <= uint64(n) {
		goto u
	}
	ab = n
v:
	if 0 < n {
		goto w
	}
	ac = n
x:
	if uint64(z) < uint64(c) {
		goto y
	}
	ad = ac
z:
	if ad < l1 {
		goto A
	}
	t = e + f*2176
	A = z
	ae = Z
	H = h
	I = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = I + 1
	if uint32(d) <= uint32(u) {
		goto c
	}
	af = 9223372036854775807
	ag = *(*int64)(unsafe.Add(a, uint32(H)+80))
	o = A - ag
	if uint64(af) <= uint64(o) {
		goto C
	}
	ah = o
D:
	if 0 < o {
		goto E
	}
	ai = o
F:
	if uint64(ag) < uint64(A) {
		goto G
	}
	aj = ai
H:
	ak = ae - aj
	v = t + 2176
	al = 9223372036854775807
	B = *(*int64)(unsafe.Add(a, uint32(t+2264)))
	p = c - B
	if uint64(al) <= uint64(p) {
		goto I
	}
	am = p
J:
	if 0 < p {
		goto K
	}
	an = p
L:
	if uint64(B) < uint64(c) {
		goto M
	}
	ao = an
N:
	if l1 <= ao {
		t = v
		A = B
		ae = ak
		H = v
		I = u
		goto B
	}
	w = v
	C = ak
	J = u
O:
	ap = 9223372036854775807
	aq = *(*int64)(unsafe.Add(a, uint32(w)+80))
	q = c - aq
	if uint64(ap) <= uint64(q) {
		goto P
	}
	ar = q
Q:
	if 0 < q {
		goto R
	}
	as = q
S:
	if uint64(aq) < uint64(c) {
		goto T
	}
	D = as
U:
	if l1 < D {
		goto V
	}
	at = 0
W:
	au = at + C
	if x < au {
		goto X
	}
	E = x
Y:
	K = s + 1
	if K != d {
		U = C
		x = E
		h = w
		f = J
		s = K
		goto n
	}
	av = E
	goto m
o:
	X = V
	goto p
q:
	Y = int64(-9223372036854775807 - 1)
	goto r
s:
	y = X
	goto t
u:
	ab = aa
	goto v
w:
	ac = int64(-9223372036854775807 - 1)
	goto x
y:
	ad = ab
	goto z
A:
	w = h
	C = Z
	J = f
	goto O
C:
	ah = af
	goto D
E:
	ai = int64(-9223372036854775807 - 1)
	goto F
G:
	aj = ah
	goto H
I:
	am = al
	goto J
K:
	an = int64(-9223372036854775807 - 1)
	goto L
M:
	ao = am
	goto N
P:
	ar = ap
	goto Q
R:
	as = int64(-9223372036854775807 - 1)
	goto S
T:
	D = ar
	goto U
V:
	at = l1 - D
	goto W
X:
	E = au
	goto Y
d:
	O = d
	goto e
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, o, z, p, A, B, W, C, D, e, g, h, i, q, E int32
	var c, f, X, r, F, G, j, H, Y, d, s, t, I, Z, aa, ab int32
	var J, ac, ad, ae, af, K, ag, ah, ai, k, l, n, L, N, O, P int32
	var aj, u, Q, ak, al, v, R, S, T, U, V int32
	var w int64
	_, _, _, _, _ = aa, ad, ae, ah, ai
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[36]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[37]))))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == p&65535 {
		goto d
	}
	C = z
	D = p
e:
	e = l0
	g = C
	h = D
	i = 40
	q = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = g & 65535
	c = l0 + E
	f = c & -1048576
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f|int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(X)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&96 != 0 {
		goto a
	}
	if j&920 == 144 {
		goto h
	}
	H = 4
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c+H)))
	d = Y << (uint(int32(uint32(j^-1)>>10)&1) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&4096 != 0 {
		goto j
	}
	if s == 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag == 5 {
		goto k
	}
l:
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+48)), base.Ui32(d)))
b:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
a:
	w = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	k = e
	l = i
	n = q
m:
	L = g + o
	N = 65535
	O = L & N
	if base.B2i32(4095 < uint32(O))|base.B2i32(O != h&N) == 0 {
		goto n
	}
	u = L
	Q = h
o:
	if u&65535 != 4096 {
		e = k
		g = u
		h = Q
		i = l
		q = n
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak & -2
	if l&65535 != 4096 {
		v = k
		R = l
		S = n
		goto c
	}
	U = k
	V = n
p:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	m.StepsLeft = b
	return V
c:
	T = 4072
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(R)
	U = l0 | T
	V = S
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al & -2
	v = l0
	R = 40
	S = x
	goto c
d:
	A = int32(uint32(p) >> 16)
	B = o + A
	if B&65535 == 4096 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	C = B
	D = W
	goto e
g:
	r = E & 4095
	if r != i&65535 {
		goto r
	}
	G = e
s:
	k = G
	l = r + 24
	n = q + 1
	goto m
r:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	F = r - 24
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(F)
	G = F&65535 + l0
	goto s
h:
	H = 12
	goto i
j:
	t = s - 8
	I = 1
	Z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(I)))
	if Z == I {
		goto t
	}
u:
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ac == 5 {
		goto v
	}
w:
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+48)), base.Ui32(d)))
	goto a
t:
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+56)), base.Ui32(d)))
	goto w
k:
	ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+56)), base.Ui32(d)))
	goto l
n:
	P = int32(uint32(h) >> 16)
	aj = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	u = o + P
	Q = aj
	goto o
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, l, y, n, z, A, ab, B, C, d, f, o, g, p, D int32
	var c, e, E, ac, ad, F, G, H, ae, af, q, I, J, r, s, K int32
	var ag, L, ah, ai, aj, ak, h, N, O, t, P, al, Q, am, an, ao int32
	var i, j, k, R, S, T, U, ap, V, u, aq, ar, v, W, X, Y int32
	var Z, aa int32
	_, _, _, _ = ai, aj, an, ao
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[36]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[37]))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == n&65535 {
		goto c
	}
	B = n
	C = y
d:
	d = l0
	f = B
	o = C
	g = 48
	p = w
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = o & 65535
	c = l0 + D
	e = c & -1048576
	E = e | 64
	ac = 0
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(c)>>6)&16380-256)))))
	F = int32(uint32(c) >> 3)
	if int32(uint32(ad)>>(uint(F)%32))&1 == ac {
		goto f
	}
g:
	q = D & 4095
	if q != g&65535 {
		goto h
	}
	J = d
i:
	i = J
	j = q + 88
	k = p + 1
j:
	R = o + l
	S = 65535
	T = R & S
	if base.B2i32(4095 < uint32(T))|base.B2i32(T != f&S) == 0 {
		goto k
	}
	V = f
	u = R
l:
	if u&65535 != 4096 {
		d = i
		f = V
		o = u
		g = j
		p = k
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq & -2
	if j&65535 != 4096 {
		v = i
		W = j
		X = k
		goto a
	}
	Z = i
	aa = k
m:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	m.StepsLeft = b
	return aa
a:
	Y = 4008
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(Y)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(W)
	Z = l0 | Y
	aa = X
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar & -2
	v = l0
	W = 48
	X = w
	goto a
c:
	z = int32(uint32(n) >> 16)
	A = l + z
	if A&65535 == 4096 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	B = ab
	C = A
	goto d
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&64 == 0 {
		h = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if s == 0 {
		h = r
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if K != 0 {
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	h = ak
b:
	if h&128 != 0 {
		goto t
	}
u:
	base.MemoryFill(m, c, int32(75), int32(88))
	i = d
	j = g
	k = p
	goto j
f:
	G = 1
	H = F&131071 + G
	ae = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(H)>>3)&32764-256)))))
	if int32(uint32(af)>>(uint(H)%32))&G == ae {
		goto o
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	I = q - 88
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(I)
	J = I&65535 + l0
	goto i
p:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	L = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ah == 5 {
		goto v
	}
w:
	aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(L)+48)), base.Ui32(int32(40))))
	goto s
v:
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(L)+56)), base.Ui32(int32(40))))
	goto w
t:
	if h&8 != 0 {
		goto x
	}
	N = 76
y:
	O = c + N
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	if t != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	goto u
x:
	N = 52
	goto y
z:
	P = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if P != 0 {
		goto B
	}
C:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if am == 5 {
		goto F
	}
G:
	ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q)+48)), base.Ui32(int32(24))))
	goto E
F:
	an = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q)+56)), base.Ui32(int32(24))))
	goto G
k:
	U = int32(uint32(f) >> 16)
	ap = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	V = ap
	u = l + U
	goto l
}
func Fn3774(m *base.Module, l0 int32, l1 int32) {
	var au uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, Q, av, R, S, n, aw, T, U, V, W, u, v, w int32
	var x, y, ax, z, o, ay, A, B, az, C, X, aA, aB, aC, aD, Y int32
	var aE, aF, D, aG, E, F, aH, aI, d, Z, aJ, aK, aL, aM, aN, aO int32
	var aa, aP, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY, aZ, a0, G, a1 int32
	var a2, ab, h, a3, a4, a5, a6, a7, H, a8, a9, I, ac, ad, f, ba int32
	var ae, J, K, p, bb, g, L, bc, q, i, af, N, bd, be, ag, j int32
	var r, ah, bf, ai, bg, bh, bi, bj, bk, aj, ak, bl, bm, al, bn, bo int32
	var am, bp, bq, br, bs, O, bt, bu, an, bv, bw, s, bx, ao, by, t int32
	var bz, bA, ap, aq, bB, bC, ar, bD, bE, as, bF, bG, bH, bI, P, bJ int32
	var bK, at, bL int32
	_, _, _, _, _, _, _, _, _ = ay, aN, a0, a8, bj, bt, bv, bJ, bL
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = l & 128
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = l & 15
	if R == k {
		v = k
		w = k
		goto a
	}
	S = m.G1
	n = S + 52
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw != T&1073741823 {
		A = 63
		goto b
	}
	if l&3 != 1 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if U == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U - 1
	B = 0
f:
	if B == 0 {
		goto g
	}
	bk = m.G1
	aj = 40
	*(*int32)(unsafe.Add(a, uint32(bk+aj))) = B
	ak = 8530192
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+aj)))
	m.StepsLeft = b - 1
	al = Fn927(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, _consts[38]))
	if bn < 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bo = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	am = bo
i:
	bp = *(*int32)(unsafe.Add(a, _consts[39]))
	bq = *(*int32)(unsafe.Add(a, _consts[40]))
	br = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if br == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	bs = Fn1018(m, ak)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	bt = Fn985(m, ak, bs, 1, O)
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
j:
	m.StepsLeft = b - 1
	bu = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	an = 25925896
	m.StepsLeft = b - 1
	bv = Fn985(m, al, bu, 1, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = bq
	*(*int32)(unsafe.Add(a, _consts[39])) = bp
	if base.B2i32(am == 0) == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bA = m.G1
	ap = 40
	*(*int32)(unsafe.Add(a, uint32(bA+ap))) = ab
	aq = 8530256
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB+ap)))
	m.StepsLeft = b - 1
	ar = Fn927(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, _consts[38]))
	if bD < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bE = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	as = bE
o:
	bF = *(*int32)(unsafe.Add(a, _consts[39]))
	bG = *(*int32)(unsafe.Add(a, _consts[40]))
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bH == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bI = Fn1018(m, aq)
	a = m.M
	b = m.StepsLeft
	P = 25925896
	m.StepsLeft = b - 1
	bJ = Fn985(m, aq, bI, 1, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, P)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	bK = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	at = 25925896
	m.StepsLeft = b - 1
	bL = Fn985(m, ar, bK, 1, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = bG
	*(*int32)(unsafe.Add(a, _consts[39])) = bF
	if base.B2i32(as == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ao = 0
	by = m.G0
	t = by - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	m.StepsLeft = b - 1
	bz = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = bz
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bw = m.G0
	s = bw - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	m.StepsLeft = b - 1
	bx = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = bx
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = A
	goto f
a:
	x = e + 4
w:
	au++
	if au&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(y), base.Ui32(v)))
	if y != ax {
		goto w
	}
	z = 0
	if base.B2i32(R == z)|base.B2i32(Q == z) == z {
		goto x
	}
y:
	o = 0
	if base.B2i32(av == o)&base.B2i32(o <= y) != 0 {
		A = o
		goto b
	}
	ay = base.AtomicNotify(m, x, int32(0), int32(1))
	A = o
	goto b
e:
	if Q != 0 {
		goto z
	}
A:
	V = T << 1 & (l << 29) >> 31 & 2147483647
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	if u == S+124 {
		v = V
		w = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = W
	v = V
	w = n
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = e + 16
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
	goto y
g:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	aF = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aF+160)))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 3
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+2612))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aH == 1 {
		goto D
	}
	if F == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+2608))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c = aR
E:
	m.StepsLeft = b - 1
	aS = Fn3502(m, c, l0 - -64, 0)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aT)+3612)) = aS
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aU == 1 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aG
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ab = Fn1044(m, a2)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3292)))
	if a3 != 1 {
		goto c
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3292)) = uint8(a4)
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if a5 != 99 {
		goto c
	}
	a6 = 15
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(a6))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(a7)+68))
	a8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(H)+1260)), base.Ui32(int32(2))))
	a9 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+1276)), uint32(a9))
	I = *(*int32)(unsafe.Add(a, uint32(H)+112))
	ac = I + 24168
	m.StepsLeft = b - 1
	ad = Fn1044(m, ac)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto H
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(bg+40))) = ad
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
B:
	C = 0
	X = k
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+C)))
	aC = *(*int32)(unsafe.Add(a, _consts[43]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+324))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	Y = X + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Y) < uint32(aE) {
		C = C + 4
		X = Y
		goto I
	}
	goto C
D:
	if uint32(F) <= 1 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)+2608))
	d = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Z = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(Z)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if uint32(Z) <= uint32(aJ) {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aK
	aO = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aO)
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aa)
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25400884
	c = d
	goto E
F:
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if 5 <= uint32(aW) {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(G)
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+25)) = uint16(a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25400680
	goto G
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44]))), base.Ui32(int32(1))))
	m.StepsLeft = b
	return
J:
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh+40))) = ai
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[46]))))
	if f != 0 {
		goto K
	}
	ae = 0
L:
	J = ae << 2
	K = f + J
	p = K + J
	if f == 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(bb) {
		q = f
		i = K
		goto d
	}
	g = f + 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = g + J
	if uint32(p) <= uint32(L) {
		q = g
		i = L
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bc) < 2 {
		g = g + 4
		goto N
	}
	q = g
	i = L
d:
	if i != p {
		goto O
	}
P:
	m.StepsLeft = b - 1
	ai = Fn1046(m, ac)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto J
	}
	goto c
K:
	ae = int32(1) << (uint(32-ba) % 32)
	goto L
M:
	q = 0
	i = K
	goto d
O:
	af = q
	N = i
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	be = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bd)+28)), uint32(be))
	ag = 4
	j = N + ag
	r = af + ag
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(j) {
		goto S
	}
	ah = 4
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bf) < 2 {
		j = j + ah
		r = r + ah
		goto R
	}
S:
	if j != p {
		af = r
		N = j
		goto Q
	}
	goto P
h:
	am = 0
	goto i
k:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto l
n:
	as = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn3824(m *base.Module, l0 int32, l1 int32) {
	var p uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, c, d, g, O, aL, P, Q, h, aM, R, S, T, U, q int32
	var r, s, t, u, aN, v, i, aO, w, x, aP, y, V, aQ, aR, aS int32
	var aT, W, aU, X, Y, aV, aW, Z, aa, ab, aX, ac, ad, aY, aZ, a0 int32
	var a1, ae, z, a2, j, a3, af, a4, a5, ag, ah, k, A, ai, aj, a6 int32
	var a7, e, B, l, ak, a8, al, am, n, a9, an, ao, ap, aq, C, D int32
	var E, F, G, ba, H, o, bb, I, J, bc, ar, K, as, bd, be, bf int32
	var bg, at, bh, au, bi, av, bj, bk, aw, bl, ax, ay, bm, bn, az, bo int32
	var bp, aA, bq, br, bs, bt, L, bu, bv, aB, bw, aC, bx, by, aD, bz int32
	var bA, aE, bB, bC, bD, bE, N, bF, bG, aF, bH int32
	var bI, aG, aH, aI, aJ, bJ, bK, bL, bM, bN int64
	_, _, _, _, _, _ = aO, bb, bu, bw, bF, bH
	f = 0
	aK = m.G0
	c = aK - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	O = g & 128
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = g & 15
	if P == f {
		r = f
		s = f
		goto a
	}
	Q = m.G1
	h = Q + 52
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM != R&1073741823 {
		w = 63
		goto b
	}
	if g&3 != 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S - 1
	x = 0
k:
	if x == 0 {
		goto l
	}
	aw = x
m:
	bl = m.G1
	ax = 40
	*(*int32)(unsafe.Add(a, uint32(bl+ax))) = aw
	ay = 8530192
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm+ax)))
	m.StepsLeft = b - 1
	az = Fn927(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	if bo < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bp = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aA = bp
o:
	bq = *(*int32)(unsafe.Add(a, _consts[39]))
	br = *(*int32)(unsafe.Add(a, _consts[40]))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if bs == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bt = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	L = 25925896
	m.StepsLeft = b - 1
	bu = Fn985(m, ay, bt, 1, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, L)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	bv = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	aB = 25925896
	m.StepsLeft = b - 1
	bw = Fn985(m, az, bv, 1, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = br
	*(*int32)(unsafe.Add(a, _consts[39])) = bq
	if base.B2i32(aA == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = 8530256
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx+40)))
	m.StepsLeft = b - 1
	aD = Fn927(m, by)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, _consts[38]))
	if bz < 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bA = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aE = bA
t:
	bB = *(*int32)(unsafe.Add(a, _consts[39]))
	bC = *(*int32)(unsafe.Add(a, _consts[40]))
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bD == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bE = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	N = 25925896
	m.StepsLeft = b - 1
	bF = Fn985(m, aC, bE, 1, N)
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
u:
	m.StepsLeft = b - 1
	bG = Fn1018(m, aD)
	a = m.M
	b = m.StepsLeft
	aF = 25925896
	m.StepsLeft = b - 1
	bH = Fn985(m, aD, bG, 1, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = bC
	*(*int32)(unsafe.Add(a, _consts[39])) = bB
	if base.B2i32(aE == 0) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(bk+40))) = av
	goto g
y:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj+40))) = ah
	goto g
z:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = w
	goto k
a:
	t = d + 4
A:
	p++
	if p&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(u), base.Ui32(r)))
	if u != aN {
		goto A
	}
	v = 0
	if base.B2i32(P == v)|base.B2i32(O == v) == v {
		goto B
	}
C:
	i = 0
	if base.B2i32(aL == i)&base.B2i32(i <= u) != 0 {
		w = i
		goto b
	}
	aO = base.AtomicNotify(m, t, int32(0), int32(1))
	w = i
	goto b
f:
	if O != 0 {
		goto D
	}
E:
	T = R << 1 & (g << 29) >> 31 & 2147483647
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	if q == Q+124 {
		r = T
		s = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q-4))) = U
	r = T
	s = h
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = d + 16
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = 0
	goto C
l:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aP != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	X = l0 + 120
	Y = c + 20
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Z = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, aV, X)
	a = m.M
	b = m.StepsLeft
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	aa = 1
	if uint32(Z) <= uint32(aa) {
		goto I
	}
	ab = Z
J:
	aG = bI - base.I64_extend_i32_u(ab)
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aG
	if 0 < aG {
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	if aX&1 != 0 {
		goto h
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ac == 1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ad == 0 {
		goto i
	}
	aY = 0
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if aZ == aY {
		goto i
	}
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(a0)
i:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if a1 != 0 {
		goto c
	}
	if ac == 0 {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 1000
h:
	ag = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	m.StepsLeft = b - 1
	ah = Fn1044(m, ag)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto y
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uint32(A) < uint32(aj) {
		goto M
	}
N:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = l & 128
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = l & 15
	if al == B {
		D = B
		E = B
		goto d
	}
	am = m.G1
	n = am + 52
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a9 != an&1073741823 {
		I = 63
		goto e
	}
	if l&3 != 1 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ao == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao - 1
	J = 0
O:
	if J != 0 {
		aw = J
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bc != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != au {
		goto R
	}
S:
	if uint32(A) < uint32(aj) {
		goto H
	}
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	av = Fn1044(m, bi)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto x
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
F:
	y = 0
	V = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+y)))
	aS = *(*int32)(unsafe.Add(a, _consts[43]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+324))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
	W = V + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(W) < uint32(aU) {
		y = y + 4
		V = W
		goto T
	}
	goto G
I:
	ab = aa
	goto J
K:
	ae = 8
	z = c + ae
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	a3 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	af = Fn918(m, a3, 1, j+ae)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	aH = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aI = 1000000000
	aJ = base.I64_div_u_s(aH, aI)
	*(*int64)(unsafe.Add(a, uint32(z))) = aJ
	bJ = aH - aJ*aI
	*(*uint32)(unsafe.Add(a, uint32(z)+8)) = uint32(bJ)
V:
	m.G0 = j + 16
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a5 != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bL = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	bM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bK) <= uint64(bL+bM*1000000000) {
		goto c
	}
	goto L
U:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4+40))) = af
	goto V
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bN = *(*int64)(unsafe.Add(a, uint32(a6+A<<3)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bN
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a7 + 1
	goto N
e:
	J = I
	goto O
d:
	F = e + 4
W:
	p++
	if p&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ba = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(G), base.Ui32(D)))
	if G != ba {
		goto W
	}
	H = 0
	if base.B2i32(al == H)|base.B2i32(ak == H) == H {
		goto X
	}
Y:
	o = 0
	if base.B2i32(a8 == o)&base.B2i32(o <= G) != 0 {
		I = o
		goto e
	}
	bb = base.AtomicNotify(m, F, int32(0), int32(1))
	I = o
	goto e
j:
	if ak != 0 {
		goto Z
	}
aa:
	ap = an << 1 & (l << 29) >> 31 & 2147483647
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	if C == am+124 {
		D = ap
		E = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C-4))) = aq
	D = ap
	E = n
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = e + 16
	goto aa
X:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = 0
	goto Y
P:
	ar = 0
	K = ar
	as = ar
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd+K)))
	bf = *(*int32)(unsafe.Add(a, _consts[43]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+324))
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32))(m, be)
	a = m.M
	b = m.StepsLeft
	at = as + 1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(at) < uint32(bh) {
		K = K + 4
		as = at
		goto ab
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto S
n:
	aA = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	aE = 0
	goto t
v:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, s, V, b, z, o, W, e, X, t, Y, u, Z, A, f, B int32
	var p, aa, ab, C, q, D, v, w, ac, E, x, ad, d, ae, af, ag int32
	var g, ah, h, F, G, H, ai, I, aj, ak, al, am, i, j, J, K int32
	var L, an, N, ao, ap, aq, ar, k, l, O, P, Q, as, R, at, au int32
	var av, S, aw int32
	var n, r, ax, ay, az, T, U int64
	y = l4
	s = 0
	n = 0
	V = m.G0
	b = V - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = n
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0
	e = b + 96
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = t
		Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	} else {
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
		Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	} else {
	}
	A = W - o
	if 2147483646 <= uint32(A) {
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = 3
		x = s
	} else {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+124)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+132)) = r
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		*(*uint8)(unsafe.Add(a, uint32(b)+157)) = uint8(f)
		*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(y)
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+181)) = f
		*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(B)
		p = int32(uint32(A) >> (uint(B) % 32))
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 92
		if p != 0 {
			if uint32(b) < uint32(l1) {
				aa = 0
				*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(aa)
				*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
				*(*int64)(unsafe.Add(a, uint32(b)+124)) = -4294967295
				ab = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(ab)
			} else {
				C = 1
				q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				if base.B2i32(y&144 == 0)|base.B2i32(p == C)|base.B2i32(q&64512 != 55296) != 0 {
					v = q
					w = C
				} else {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
					if D&64512 != 56320 {
						v = q
						w = 1
					} else {
						v = q<<10 + D - 56613888
						w = 2
					}
				}
				*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
				*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
			}
		} else {
			ac = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(ac)
			*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
		}
		m.StepsLeft = c - 1
		Fn4235(m, b+116)
		a = m.M
		c = m.StepsLeft
		E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
		if E == 1 {
			ax = *(*int64)(unsafe.Add(a, uint32(b)+124))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
		} else {
		}
		x = E ^ 1
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.StepsLeft = c - 1
	Fn2614(m, ad, b+16)
	a = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ae != 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(d)+36))
		if uint32(af) < 52428801 {
		} else {
			ag = m.G0
			g = ag - 16
			m.G0 = g
			*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
			ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if ah != 0 {
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					h = *(*int32)(unsafe.Add(a, uint32(d)))
					F = 0
					*(*int32)(unsafe.Add(a, uint32(d))) = F
					G = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(h))) = F
					H = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = G
					if H != 0 {
						m.StepsLeft = c - 1
						Fn2133(m, H)
						a = m.M
						c = m.StepsLeft
						ai = *(*int32)(unsafe.Add(a, uint32(d)))
						I = ai
					} else {
						I = G
					}
					if I == 0 {
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
					} else {
					}
					aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
					ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
					*(*int32)(unsafe.Add(a, uint32(d)+36)) = aj + (h - ak)
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
					m.StepsLeft = c - 1
					Fn2133(m, h)
					a = m.M
					c = m.StepsLeft
					al = *(*int32)(unsafe.Add(a, uint32(d)+4))
					if al != 0 {
						continue
					}
					break
					break
				}
			} else {
			}
			am = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if am != 0 {
				i = d + 8
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					j = *(*int32)(unsafe.Add(a, uint32(i)))
					J = 0
					*(*int32)(unsafe.Add(a, uint32(i))) = J
					K = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(j))) = J
					L = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(i))) = K
					if L != 0 {
						m.StepsLeft = c - 1
						Fn2133(m, L)
						a = m.M
						c = m.StepsLeft
						an = *(*int32)(unsafe.Add(a, uint32(i)))
						N = an
					} else {
						N = K
					}
					if N == 0 {
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
					} else {
					}
					ao = *(*int32)(unsafe.Add(a, uint32(d)+36))
					ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
					*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao + (j - ap)
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
					m.StepsLeft = c - 1
					Fn2133(m, j)
					a = m.M
					c = m.StepsLeft
					aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
					if aq != 0 {
						continue
					}
					break
					break
				}
			} else {
			}
			ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
			if ar != 0 {
				k = d + 16
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					l = *(*int32)(unsafe.Add(a, uint32(k)))
					O = 0
					*(*int32)(unsafe.Add(a, uint32(k))) = O
					P = *(*int32)(unsafe.Add(a, uint32(l)))
					*(*int32)(unsafe.Add(a, uint32(l))) = O
					Q = *(*int32)(unsafe.Add(a, uint32(k)))
					*(*int32)(unsafe.Add(a, uint32(k))) = P
					if Q != 0 {
						m.StepsLeft = c - 1
						Fn2133(m, Q)
						a = m.M
						c = m.StepsLeft
						as = *(*int32)(unsafe.Add(a, uint32(k)))
						R = as
					} else {
						R = P
					}
					if R == 0 {
						*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
					} else {
					}
					at = *(*int32)(unsafe.Add(a, uint32(d)+36))
					au = *(*int32)(unsafe.Add(a, uint32(l)+8))
					*(*int32)(unsafe.Add(a, uint32(d)+36)) = at + (l - au)
					*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
					m.StepsLeft = c - 1
					Fn2133(m, l)
					a = m.M
					c = m.StepsLeft
					av = *(*int32)(unsafe.Add(a, uint32(d)+20))
					if av != 0 {
						continue
					}
					break
					break
				}
			} else {
			}
			m.G0 = g + 16
		}
	}
	if x == 0 {
		T = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		S = *(*int32)(unsafe.Add(a, uint32(l3)))
		aw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		U = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b))) = U
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
		m.StepsLeft = c - 1
		Fn3874(m, l2, b+8, b, b+52, S, int32(uint32(aw-S)>>1))
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 192
	m.StepsLeft = c
	return x
}
func Fn3997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, ae, c, C, D, i, e, j, E, n, af, F, o, p, ag, ah int32
	var G, d, k, q, r, s, t, u, v, w, f, ai, aj, H, ak, I int32
	var al, J, am, K, L, N, O, P, Q, R, S, g, l, x, h, T int32
	var an, ao, U, V, ap, W, aq, X, Y, Z, aa, y, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, z, ab, A int32
	var ac, ad int64
	B = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C <= B {
		A = l2
		goto a
	}
	D = c | 4
	i = l2
	e = C
	j = B
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = j + 1
	if E < e {
		goto c
	}
	n = E
d:
	af = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(b, uint32(af)))
	o = F + j<<2
	p = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = *(*int32)(unsafe.Add(b, uint32(o)))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+16))
	if ah <= l1 {
		goto f
	}
	G = p + 1
	if n != G {
		o = o + 4
		p = G
		goto e
	}
	d = n
g:
	if e == d {
		A = i
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(D))) = 0
	if d < e {
		goto h
	}
	S = k
	g = d
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = S
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	x = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int64)(unsafe.Add(b, uint32(c)))
	if base.B2i32(ac == 0) == 0 {
		goto k
	}
	ad = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if ad == 0 {
		goto l
	}
	h = base.I32_wrap_i64(base.I64_ctz(ad)) - -64
m:
	T = *(*int32)(unsafe.Add(b, uint32(l)+1072))
	if T <= 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(b, uint32(l+48+h<<3)))
	ao = base.I32_div_s(an<<7, T)
	U = ao + 1
o:
	if !(128 <= uint32(h)) {
		V = c + int32(uint32(h)>>3)&28
		ap = *(*int32)(unsafe.Add(b, uint32(V)))
		*(*int32)(unsafe.Add(b, uint32(V))) = ap & base.I32_rotl(int32(-2), h)
		x = U + x
		goto j
	}
	m.StepsLeft = a - 1
	Fn11063(m, 8517152, 8627577)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return A
p:
	A = z
	goto a
c:
	n = e
	goto d
f:
	d = p
	goto g
h:
	q = 0
	r = k
	s = d
	t = F + d<<2
	u = q
	v = q
	w = q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)))
	ai = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if l1 < ai {
		N = r
		O = s
		P = u
		Q = v
		R = w
		goto r
	}
	aj = *(*int32)(unsafe.Add(b, uint32(f)+12))
	H = aj | u
	ak = *(*int32)(unsafe.Add(b, uint32(f)+8))
	I = ak | v
	al = *(*int32)(unsafe.Add(b, uint32(f)+4))
	J = al | w
	am = *(*int32)(unsafe.Add(b, uint32(f)))
	K = am | r
	L = s + 1
	if e != L {
		r = K
		s = L
		t = t + 4
		u = H
		v = I
		w = J
		goto q
	}
	N = K
	O = e
	P = H
	Q = I
	R = J
r:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = R
	S = N
	g = O
	goto i
l:
	W = g - d
	if 4 <= W {
		goto s
	}
	Z = 64
t:
	aa = Z - x
	y = aa * W
	ar = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if ar == 1 {
		goto u
	}
v:
	if i < y {
		goto w
	}
	z = i
x:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g < ab {
		i = z
		e = ab
		j = g
		goto b
	}
	goto p
k:
	h = base.I32_wrap_i64(base.I64_ctz(ac))
	goto m
n:
	U = 2
	goto o
s:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l)+32)))
	if aq != 0 {
		goto y
	}
	X = 3
z:
	if d < X {
		goto A
	}
	Y = 128
B:
	Z = Y
	goto t
y:
	X = 5
	goto z
A:
	Y = 64
	goto B
u:
	as = *(*int32)(unsafe.Add(b, uint32(l)+1076))
	at = *(*int32)(unsafe.Add(b, uint32(as)+20))
	m.StepsLeft = a - 1
	au = Fn3887(m, at, 8628311, 13)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	av = Fn658(m, au, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aw = Fn3887(m, av, 8628853, 8)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ax = Fn658(m, aw, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn3887(m, ax, 8628299, 11)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	az = Fn658(m, ay, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aA = Fn3887(m, az, 8628787, 15)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aB = Fn658(m, aA, aa)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aC = Fn3887(m, aB, 8623502, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3986(m, aC)
	b = m.M
	a = m.StepsLeft
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	*(*int32)(unsafe.Add(b, uint32(l4))) = g - 1
	z = y
	goto x
}
func Fn4207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, c, e, aP, aQ, H, I, aR, J, g, aS, K, L, aT, N, h int32
	var aU, O, aV, aW, P, Q, aX, R, i, aY, j, aZ, S, k, a0, T int32
	var a1, U, l, a2, V, a3, W, n, a4, X, a5, Y, o, a6, Z, a7 int32
	var aa, p, a8, ab, a9, ac, q, ba, ad, bb, ae, r, bc, af, bd, ag int32
	var s, be, ah, bf, ai, t, bg, aj, bh, ak, u, bi, al, bj, am, v int32
	var bk, an, bl, ao, w, bm, f, bn, d, ap, bo, aq, x, bp, ar, as int32
	var bq, at, y, br, au, av, bs, aw, z, bt, ax, ay, bu, az, A, bv int32
	var aA, aB, bw, aC, B, bx, aD, aE, by, aF, C, bz, aG, aH, bA, aI int32
	var D, bB, aJ, E, aK, bC, F, bD, aL, bE, aM, G, bF, aN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aS, aU, aY, a0, a2, a4, a6, a8, ba, bc, be, bg, bi, bk, bm, bp
	_, _, _, _, _, _, _, _ = br, bt, bv, bx, bz, bB, bD, bF
	aO = m.G0
	c = aO - 304
	m.G0 = c
	e = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		aP = *(*int32)(unsafe.Add(a, uint32(l0)))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+e+4))))
		if aQ != 0 {
			H = 88
		} else {
			H = 46
		}
		*(*int32)(unsafe.Add(a, uint32(c)+288)) = H
		I = c + 288
		aR = m.G0
		J = 16
		g = aR - J
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
		m.StepsLeft = b - 1
		aS = Fn1052(m, 25926168, 8534825, I)
		a = m.M
		b = m.StepsLeft
		m.G0 = g + J
		K = 31
		if e&K == K {
			L = 0
			aT = m.G0
			N = 16
			h = aT - N
			m.G0 = h
			*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
			m.StepsLeft = b - 1
			aU = Fn1052(m, 25926168, 8629911, L)
			a = m.M
			b = m.StepsLeft
			m.G0 = h + N
		} else {
		}
		O = e + 1
		if O != 127 {
			e = O
			continue
		}
		break
		break
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+131)))
	if aW != 0 {
		P = 88
	} else {
		P = 46
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = P
	Q = c + 272
	aX = m.G0
	R = 16
	i = aX - R
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	m.StepsLeft = b - 1
	aY = Fn1052(m, 25926168, 8534825, Q)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + R
	if l1 != 0 {
		j = 0
		aZ = m.G0
		S = 16
		k = aZ - S
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
		m.StepsLeft = b - 1
		a0 = Fn1052(m, 25926168, 8637599, j)
		a = m.M
		b = m.StepsLeft
		m.G0 = k + S
		T = 0
		a1 = m.G0
		U = 16
		l = a1 - U
		m.G0 = l
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
		m.StepsLeft = b - 1
		a2 = Fn1052(m, 25926168, 8636995, T)
		a = m.M
		b = m.StepsLeft
		m.G0 = l + U
		V = 0
		a3 = m.G0
		W = 16
		n = a3 - W
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
		m.StepsLeft = b - 1
		a4 = Fn1052(m, 25926168, 8393946, V)
		a = m.M
		b = m.StepsLeft
		m.G0 = n + W
		*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
		X = c + 256
		a5 = m.G0
		Y = 16
		o = a5 - Y
		m.G0 = o
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
		m.StepsLeft = b - 1
		a6 = Fn1052(m, 25926168, 8401646, X)
		a = m.M
		b = m.StepsLeft
		m.G0 = o + Y
		*(*int32)(unsafe.Add(a, uint32(c)+240)) = 1
		Z = c + 240
		a7 = m.G0
		aa = 16
		p = a7 - aa
		m.G0 = p
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
		m.StepsLeft = b - 1
		a8 = Fn1052(m, 25926168, 8401646, Z)
		a = m.M
		b = m.StepsLeft
		m.G0 = p + aa
		*(*int32)(unsafe.Add(a, uint32(c)+224)) = 2
		ab = c + 224
		a9 = m.G0
		ac = 16
		q = a9 - ac
		m.G0 = q
		*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
		m.StepsLeft = b - 1
		ba = Fn1052(m, 25926168, 8401646, ab)
		a = m.M
		b = m.StepsLeft
		m.G0 = q + ac
		*(*int32)(unsafe.Add(a, uint32(c)+208)) = 3
		ad = c + 208
		bb = m.G0
		ae = 16
		r = bb - ae
		m.G0 = r
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
		m.StepsLeft = b - 1
		bc = Fn1052(m, 25926168, 8401646, ad)
		a = m.M
		b = m.StepsLeft
		m.G0 = r + ae
		*(*int32)(unsafe.Add(a, uint32(c)+192)) = 4
		af = c + 192
		bd = m.G0
		ag = 16
		s = bd - ag
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = af
		m.StepsLeft = b - 1
		be = Fn1052(m, 25926168, 8401646, af)
		a = m.M
		b = m.StepsLeft
		m.G0 = s + ag
		*(*int32)(unsafe.Add(a, uint32(c)+176)) = 5
		ah = c + 176
		bf = m.G0
		ai = 16
		t = bf - ai
		m.G0 = t
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = ah
		m.StepsLeft = b - 1
		bg = Fn1052(m, 25926168, 8401646, ah)
		a = m.M
		b = m.StepsLeft
		m.G0 = t + ai
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = 6
		aj = c + 160
		bh = m.G0
		ak = 16
		u = bh - ak
		m.G0 = u
		*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj
		m.StepsLeft = b - 1
		bi = Fn1052(m, 25926168, 8401646, aj)
		a = m.M
		b = m.StepsLeft
		m.G0 = u + ak
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = 7
		al = c + 144
		bj = m.G0
		am = 16
		v = bj - am
		m.G0 = v
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
		m.StepsLeft = b - 1
		bk = Fn1052(m, 25926168, 8401646, al)
		a = m.M
		b = m.StepsLeft
		m.G0 = v + am
		an = 0
		bl = m.G0
		ao = 16
		w = bl - ao
		m.G0 = w
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
		m.StepsLeft = b - 1
		bm = Fn1052(m, 25926168, 8582416, an)
		a = m.M
		b = m.StepsLeft
		m.G0 = w + ao
		f = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			bn = *(*int32)(unsafe.Add(a, uint32(l1)))
			d = int32(*(*int8)(unsafe.Add(a, uint32(bn+f+4))))
			*(*int32)(unsafe.Add(a, uint32(c)+128)) = f
			ap = c + 128
			bo = m.G0
			aq = 16
			x = bo - aq
			m.G0 = x
			*(*int32)(unsafe.Add(a, uint32(x)+12)) = ap
			m.StepsLeft = b - 1
			bp = Fn1052(m, 25926168, 8393940, ap)
			a = m.M
			b = m.StepsLeft
			m.G0 = x + aq
			if d&1 != 0 {
				ar = 88
			} else {
				ar = 46
			}
			*(*int32)(unsafe.Add(a, uint32(c)+112)) = ar
			as = c + 112
			bq = m.G0
			at = 16
			y = bq - at
			m.G0 = y
			*(*int32)(unsafe.Add(a, uint32(y)+12)) = as
			m.StepsLeft = b - 1
			br = Fn1052(m, 25926168, 8534824, as)
			a = m.M
			b = m.StepsLeft
			m.G0 = y + at
			if d&2 != 0 {
				au = 88
			} else {
				au = 46
			}
			*(*int32)(unsafe.Add(a, uint32(c)+96)) = au
			av = c + 96
			bs = m.G0
			aw = 16
			z = bs - aw
			m.G0 = z
			*(*int32)(unsafe.Add(a, uint32(z)+12)) = av
			m.StepsLeft = b - 1
			bt = Fn1052(m, 25926168, 8534824, av)
			a = m.M
			b = m.StepsLeft
			m.G0 = z + aw
			if d&4 != 0 {
				ax = 88
			} else {
				ax = 46
			}
			*(*int32)(unsafe.Add(a, uint32(c)+80)) = ax
			ay = c + 80
			bu = m.G0
			az = 16
			A = bu - az
			m.G0 = A
			*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
			m.StepsLeft = b - 1
			bv = Fn1052(m, 25926168, 8534824, ay)
			a = m.M
			b = m.StepsLeft
			m.G0 = A + az
			if d&8 != 0 {
				aA = 88
			} else {
				aA = 46
			}
			*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
			aB = c - -64
			bw = m.G0
			aC = 16
			B = bw - aC
			m.G0 = B
			*(*int32)(unsafe.Add(a, uint32(B)+12)) = aB
			m.StepsLeft = b - 1
			bx = Fn1052(m, 25926168, 8534824, aB)
			a = m.M
			b = m.StepsLeft
			m.G0 = B + aC
			if d&16 != 0 {
				aD = 88
			} else {
				aD = 46
			}
			*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD
			aE = c + 48
			by = m.G0
			aF = 16
			C = by - aF
			m.G0 = C
			*(*int32)(unsafe.Add(a, uint32(C)+12)) = aE
			m.StepsLeft = b - 1
			bz = Fn1052(m, 25926168, 8534824, aE)
			a = m.M
			b = m.StepsLeft
			m.G0 = C + aF
			if d&32 != 0 {
				aG = 88
			} else {
				aG = 46
			}
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
			aH = c + 32
			bA = m.G0
			aI = 16
			D = bA - aI
			m.G0 = D
			*(*int32)(unsafe.Add(a, uint32(D)+12)) = aH
			m.StepsLeft = b - 1
			bB = Fn1052(m, 25926168, 8534824, aH)
			a = m.M
			b = m.StepsLeft
			m.G0 = D + aI
			if d&64 != 0 {
				aJ = 88
			} else {
				aJ = 46
			}
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
			E = 16
			aK = c + E
			bC = m.G0
			F = bC - E
			m.G0 = F
			*(*int32)(unsafe.Add(a, uint32(F)+12)) = aK
			m.StepsLeft = b - 1
			bD = Fn1052(m, 25926168, 8534824, aK)
			a = m.M
			b = m.StepsLeft
			m.G0 = F + E
			if 0 <= d {
				aL = 46
			} else {
				aL = 88
			}
			*(*int32)(unsafe.Add(a, uint32(c))) = aL
			bE = m.G0
			aM = 16
			G = bE - aM
			m.G0 = G
			*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
			m.StepsLeft = b - 1
			bF = Fn1052(m, 25926168, 8534824, c)
			a = m.M
			b = m.StepsLeft
			m.G0 = G + aM
			aN = f + 1
			if aN != 16 {
				f = aN
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c + 304
	m.StepsLeft = b
	return
}
func Fn4289(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, i, ao, aZ, q, a0, a1, r, H, I, J, a2, a3, K, L, a4 int32
	var a5, N, a6, s, a7, a8, t, O, P, Q, a9, ba, R, c, ap, u int32
	var S, j, aq, bb, bc, bd, ar, as, at, v, au, av, aw, be, ax, ay int32
	var az, k, bf, bg, T, aA, bh, bi, bj, aB, bk, U, aC, aD, aE, bl int32
	var bm, bn, w, bo, bp, x, V, W, X, bq, br, Y, e, bs, aF, Z int32
	var aG, bt, y, bu, bv, aH, aI, aa, aJ, bw, bx, aK, aL, ab, aM, aN int32
	var by, z, aO, bz, d, aP, A, B, bA, bB, C, ac, ad, ae, bC, bD int32
	var l, bE, aQ, bF, af, aR, aS, n, ag, D, E, bG, bH, F, ah, ai int32
	var aj, bI, bJ, o, aT, aU, p, bK, aV, ak, aW, bL, G, bM, bN, f int32
	var al, bO, bP, bQ, g, am, bR, bS, h, an, bT int32
	var aX int64
	aY = m.G0
	i = aY - 16
	m.G0 = i
	m.StepsLeft = b - 1
	Fn4274(m, l0+104)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch ao {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(a7) <= 11 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	P = (0-O)&7 + O
	Q = P + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(a9) < uint32(Q))|base.B2i32(uint32(Q) < uint32(O)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	if P != 0 {
		c = P
		goto q
	}
c:
	m.StepsLeft = b - 1
	ba = Fn2611(m, s, 12)
	a = m.M
	b = m.StepsLeft
	R = ba
r:
	if R == 0 {
		goto s
	}
	c = R
q:
	ap = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aX = *(*int64)(unsafe.Add(a, uint32(i+8)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	S = base.I32_wrap_i64(int64(uint64(aX) >> 32))
	j = S & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if j == u {
		goto t
	}
	m.StepsLeft = b - 1
	bb = Fn3989(m, ap, j)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = bc
	as = bb
	at = bd
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	v = j + at
	if ar < v {
		goto v
	}
w:
	if j == 0 {
		goto d
	}
	ax = base.I32_wrap_i64(aX)
	ay = 0
	if j != 1 {
		goto x
	}
	aC = ay
y:
	aD = 2
	aE = aC << (uint(aD) % 32)
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aE+ax)))
	*(*int32)(unsafe.Add(a, uint32(aE+(bl+bm<<(uint(aD)%32))))) = bn
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(bo) <= 15 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+4))
	W = (0-V)&7 + V
	X = W + 16
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bq) < uint32(X))|base.B2i32(uint32(X) < uint32(V)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	if W != 0 {
		e = W
		goto A
	}
e:
	m.StepsLeft = b - 1
	br = Fn2611(m, w, 16)
	a = m.M
	b = m.StepsLeft
	Y = br
B:
	if Y == 0 {
		goto C
	}
	e = Y
A:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 25408528
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bs <= 0 {
		z = e
		goto b
	}
	aF = 0
	Z = aF
	aG = aF
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(bt+Z)))
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	m.StepsLeft = b - 1
	aH = m.T0[bv].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = aH + aI
	if base.B2i32(aH < 0)^base.B2i32(aa < aI) != 0 {
		goto E
	}
	aJ = aa
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aJ
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	m.StepsLeft = b - 1
	aK = m.T0[bx].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = aK + aL
	if base.B2i32(aK < 0)^base.B2i32(ab < aL) != 0 {
		goto G
	}
	aM = ab
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aM
	aN = aG + 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN < by {
		Z = Z + 4
		aG = aN
		goto D
	}
	z = e
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aO == bz {
		goto I
	}
	aV = aO
J:
	ak = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ak
	if ak != 0 {
		goto K
	}
	aW = 0
	bL = m.G0
	G = bL - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	m.StepsLeft = b - 1
	bM = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = bM
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bS = m.G0
	h = bS - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8402548
	an = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, an, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	bT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn973(m, bT, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = an
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bQ = m.G0
	g = bQ - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	am = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, am, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	bR = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn973(m, bR, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = am
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	z = a5
	goto b
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(a0) <= 3 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = (0-H)&7 + H
	J = I + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(a2) < uint32(J))|base.B2i32(uint32(J) < uint32(H)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = J
	if I != 0 {
		L = I
		goto N
	}
f:
	m.StepsLeft = b - 1
	a3 = Fn2611(m, q, 4)
	a = m.M
	b = m.StepsLeft
	K = a3
O:
	if K == 0 {
		goto L
	}
	L = K
N:
	*(*int32)(unsafe.Add(a, uint32(L))) = 25410496
	z = L
	goto b
M:
	m.StepsLeft = b - 1
	a1 = Fn2612(m, q, 4)
	a = m.M
	b = m.StepsLeft
	K = a1
	goto O
s:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	a8 = Fn2612(m, s, 12)
	a = m.M
	b = m.StepsLeft
	R = a8
	goto r
t:
	aq = 0
	ar = u
	as = aq
	at = aq
	goto u
v:
	m.StepsLeft = b - 1
	au = Fn3989(m, ap, v)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av <= 0 {
		goto g
	}
	aw = av << 2
	if aw == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, au, be, aw)
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	goto w
x:
	az = ay
	k = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = 2
	aA = k + ax
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(bf+bg<<(uint(T)%32)+k))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aA+aB)))
	*(*int32)(unsafe.Add(a, uint32(bi+bj<<(uint(T)%32)+k+aB))) = bk
	U = az + T
	if S&1073741822 != U {
		az = U
		k = k + 8
		goto P
	}
	if S&1 == 0 {
		goto d
	}
	aC = U
	goto y
z:
	m.StepsLeft = b - 1
	bp = Fn2612(m, w, 16)
	a = m.M
	b = m.StepsLeft
	Y = bp
	goto B
E:
	aJ = aa>>31 ^ -2147483648
	goto F
G:
	aM = ab>>31 ^ -2147483648
	goto H
K:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(bP+ak<<2-4))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	m.G0 = i + 16
	m.StepsLeft = b
	return
Q:
	bN = m.G0
	f = bN - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8487058
	al = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, al, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	bO = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn973(m, bO, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = al
	base.Wasm_trap_unreachable()
	for {
	}
I:
	d = l0 + 56
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aP != l0+72 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if uint32(bA) <= 63 {
		goto S
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ad = (0-ac)&7 + ac
	ae = ad - -64
	bC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(uint32(bC) < uint32(ae))|base.B2i32(uint32(ae) < uint32(ac)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	if ad != 0 {
		l = ad
		goto i
	}
h:
	m.StepsLeft = b - 1
	bD = Fn2611(m, B, 64)
	a = m.M
	b = m.StepsLeft
	l = bD
i:
	if l == 0 {
		goto T
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = bE << 2
	if aQ != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	p = 1
a:
	if p == 0 {
		goto Q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aV = bK
	goto J
j:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = n << 2
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(bG) < uint32(D) {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ai = (0-ah)&7 + ah
	aj = ai + D
	bI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(bI) < uint32(aj))|base.B2i32(uint32(aj) < uint32(ah)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aj
	if ai != 0 {
		o = ai
		goto l
	}
k:
	m.StepsLeft = b - 1
	bJ = Fn2611(m, E, D)
	a = m.M
	b = m.StepsLeft
	o = bJ
l:
	if o == 0 {
		goto X
	}
	if ag == 0 {
		goto m
	}
	if uint32(n) < uint32(ag) {
		goto Y
	}
	aT = ag
Z:
	aU = aT << 2
	if aU == 0 {
		goto m
	}
	base.MemoryCopy(m, o, aP, aU)
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	p = 1
	goto a
aa:
	af = 1
	aR = 3
	aS = A << (uint(aR) % 32)
	n = A<<(uint(af)%32) | base.B2i32(uint32(aR) < uint32(af<<(uint(0-base.I32_clz(aS-af))%32)-aS))
	goto j
R:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		n = 1
		goto j
	}
	if uint32(A) <= 268435455 {
		goto aa
	}
	p = 0
	goto a
S:
	m.StepsLeft = b - 1
	bB = Fn2612(m, B, 64)
	a = m.M
	b = m.StepsLeft
	l = bB
	goto i
T:
	p = 0
	goto a
U:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, l, bF, aQ)
	goto V
W:
	m.StepsLeft = b - 1
	bH = Fn2612(m, E, D)
	a = m.M
	b = m.StepsLeft
	o = bH
	goto l
X:
	p = 0
	goto a
Y:
	aT = n
	goto Z
}
func Fn4486(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, x, y, z, A, B, C, h, D, E, F, G, H, I int32
	var J, K, L, N, O, P, i, Q, R, S, f, T, U, V, j, k int32
	var l, e, n, o, W, X, Y, p, q, r, s int32
	var Z, t, aa, ab, u, ac, v, w, ad int64
	_, _, _, _ = z, C, G, K
	d = m.G0
	b = d + -64
	m.G0 = b
	g = l0 + 24
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = c - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8409602)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = c - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+28, 8476372)
	a = m.M
	c = m.StepsLeft
	h = l0 + 32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = *(*int32)(unsafe.Add(a, uint32(E)+12))
		m.StepsLeft = c - 1
		G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, 8518046)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if H != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(I)+12))
		m.StepsLeft = c - 1
		K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, 8487433)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8501175
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if N == 0 {
	} else {
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		aa = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if t == aa {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8443087
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if P == 0 {
	} else {
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if u == ac {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if Q&4 != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(h)))
		S = int32(*(*uint16)(unsafe.Add(a, uint32(R+18))))
		f = S
	} else {
		f = 0
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+52))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	if uint32(j) < uint32(f) {
		k = f
	} else {
		k = j
	}
	l = V + k
	if l != 0 {
		e = l0 + 56
		n = l
		o = 0
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			v = *(*int64)(unsafe.Add(a, uint32(e)))
			if 18446743571198377984 <= uint64(v) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8485743
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
				W = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(W)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
				m.StepsLeft = c - 1
				Fn3522(m, d+-40, d+-16, d+-52)
				a = m.M
				c = m.StepsLeft
				X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if X == 0 {
				} else {
					w = *(*int64)(unsafe.Add(a, uint32(b)+24))
					ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if w == ad {
					} else {
						*(*int64)(unsafe.Add(a, uint32(e))) = w
					}
				}
				Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				p = Y
			} else {
				p = o
			}
			q = 1
			r = p + q
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
			s = n - q
			if s != 0 {
				e = e + 8
				n = s
				o = r
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn4698(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ay, e, az, aA, aB, l, n, I, o, J, K, L, aC, N, O int32
	var P, aD, h, p, Q, R, aE, f, aF, aG, S, q, T, aH, c, i int32
	var U, d, aI, g, j, aJ, r, s, V, t, W, X, Y, Z, aa, u int32
	var ab, ac, v, w, ad, x, ae, af, ag, y, ah, ai, aK, aL, aM, aN int32
	var aO, aP, aQ, k, aj, aR, z, A, ak, B, al, am, an, ao, ap, C int32
	var aq, ar, D, E, as, F, at, au, av, G, aw, ax, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0 int32
	_ = aG
	H = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8406521, e)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = aB
	n = H
	I = H
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 1
	J = l + o
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = int32(int64(int32(uint32(K)>>(uint(o)%32))<<(uint(n)%32)) | int64(I))
	if K&o != 0 {
		l = J
		n = n + 7
		I = L
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = 1
	O = aC + L<<(uint(N)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(P)
	aD = m.G0
	h = aD - 16
	m.G0 = h
	p = P & 127
	switch p {
	case 0:
		c = 25415560
		goto a
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	default:
	case 48:
		goto t
	case 49:
		goto u
	case 50:
		goto v
	case 51:
		goto w
	case 52:
		goto x
	}
	Q = p&-16 - 16
	if Q == 0 {
		c = 25415812
		goto a
	}
	if Q != 16 {
		goto y
	}
	c = 25415824
a:
	m.G0 = h + 16
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	U = 8
	d = l1 + U
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	g = e + 15
	j = e + U
	switch aI - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = e + 4
	aj = 0
	switch aQ - 1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
	}
c:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = e + 16
	m.StepsLeft = b
	return
x:
	c = 25415800
	goto a
w:
	c = 25415788
	goto a
v:
	c = 25415776
	goto a
u:
	c = 25415764
	goto a
t:
	c = 25415752
	goto a
s:
	c = 25415740
	goto a
r:
	c = 25415728
	goto a
q:
	c = 25415716
	goto a
p:
	c = 25415704
	goto a
o:
	c = 25415692
	goto a
n:
	c = 25415680
	goto a
m:
	c = 25415668
	goto a
l:
	c = 25415656
	goto a
k:
	c = 25415644
	goto a
j:
	c = 25415632
	goto a
i:
	c = 25415620
	goto a
h:
	c = 25415608
	goto a
g:
	c = 25415596
	goto a
f:
	c = 25415584
	goto a
e:
	c = 25415572
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	R = 0
	aE = m.G0
	f = aE - 32
	m.G0 = f
	aF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[50])), base.Ui32(R), base.Ui32(int32(1))))
	if aF == R {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[16])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 1024
	m.StepsLeft = b - 1
	aG = Fn10906(m, f+16, 8401601, h)
	a = m.M
	b = m.StepsLeft
	S = 1023
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(S) <= uint32(q) {
		goto M
	}
	T = q
N:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[51]))) = uint8(aH)
	if 1024 <= uint32(q) {
		goto L
	}
	m.G0 = f + 32
	goto K
M:
	T = S
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8594514
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aN = aM & 15
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aP = aO & 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aP)
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = 8594465
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aK != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto b
A:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = 2
	ac = int32(uint32(u) >> (uint(ab) % 32))
	if u&ab != 0 {
		goto P
	}
	y = ac
Q:
	if u&1 != 0 {
		goto R
	}
	ah = y
S:
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	goto b
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aJ
	s = 0
	V = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	W = r + t
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = int32(int64(int32(uint32(X)>>(uint(t)%32))<<(uint(s)%32)) | int64(V))
	if X&t != 0 {
		r = W
		s = s + 7
		V = Y
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	goto b
P:
	v = aa
	w = 0
	ad = i
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	ae = v + x
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ag = int32(int64(int32(uint32(af)>>(uint(x)%32))<<(uint(w)%32)) | int64(ad))
	if af&x != 0 {
		v = ae
		w = w + 7
		ad = ag
		goto U
	}
	y = ag<<6 | ac
	goto Q
R:
	ah = 0 - y
	goto S
V:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8594514
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aV = aU & 15
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aX = aW & 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aX)
	goto c
H:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = 8594465
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if aS != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto c
F:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aq = 2
	ar = int32(uint32(C) >> (uint(aq) % 32))
	if C&aq != 0 {
		goto W
	}
	G = ar
X:
	if C&1 != 0 {
		goto Y
	}
	aw = G
Z:
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	goto c
E:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aR
	A = 0
	ak = aj
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	al = z + B
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	an = int32(int64(int32(uint32(am)>>(uint(B)%32))<<(uint(A)%32)) | int64(ak))
	if am&B != 0 {
		z = al
		A = A + 7
		ak = an
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	goto c
W:
	D = ap
	E = 0
	as = aj
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	at = D + F
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	av = int32(int64(int32(uint32(au)>>(uint(F)%32))<<(uint(E)%32)) | int64(as))
	if au&F != 0 {
		D = at
		E = E + 7
		as = av
		goto ab
	}
	G = av<<6 | ar
	goto X
Y:
	aw = 0 - G
	goto Z
}
func Fn4718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, v, j, k, p, w, x, aj, ak, al, y, am, an, q, ao, ap int32
	var E, aq, z, ar, r, as, F, at, A, au, av, G, aw, ax, ay, az int32
	var aA, aB, i, c, aC, s, H, aD, aE, aF, d, aG, aH, aI, I, aJ int32
	var aK, aL, e, aM, aN, B, J, aO, K, L, aP, N, aQ, aR, O, t int32
	var P, aS, C, aT, aU, Q, R, aV, aW, S, l, T, U, V, aX, u int32
	var aY, W, f, g, n, aZ, a0, X, a1, a2, a3, Y, a4, a5, a6, a7 int32
	var a8, a9, ba, Z, aa, ab, D, ac, ad, h, o, bb, bc, ae, bd, be int32
	var bf, af, bg, bh, bi, bj, bk, bl, bm, bn, ag, ah, bo, bp, bq, br int32
	var bs int32
	var bt, bu, bv int64
	_ = aw
	ai = m.G0
	v = ai - 32
	m.G0 = v
	if l1 != 0 {
		goto l
	}
	j = 0
m:
	k = j & -4
	switch j&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay&64 != 0 {
		goto a
	}
	i = l3
b:
	m.StepsLeft = b - 1
	c = Fn6497(m, v, l0, j, l2)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aC != 0 {
		goto h
	}
q:
	if i != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if J&256 == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(aO)+776))
	L = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aP = *(*int32)(unsafe.Add(a, uint32(K)+148))
	N = 20
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	O = L + 1
	t = aP + L*N - N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 1
	if P == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	C = t - 20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aT+aU != aR {
		O = P
		t = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = J & -257
	Q = C + 36
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+776))
	S = R - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	if S != 0 {
		goto f
	}
	l = aW + 148
	T = C + 40
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(T) < uint32(U+V*20) {
		goto u
	}
	D = V
	ac = U
v:
	if D != 0 {
		goto w
	}
	ag = 0
	m.StepsLeft = b - 1
	Fn10874(m, ag, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = l1 | 1
	goto m
t:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606999
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8598208
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	aB = Fn2489(m, l0, j, l2, l3)
	a = m.M
	b = m.StepsLeft
	i = aB
	goto b
o:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aA != 1 {
		i = l3
		goto b
	}
	goto a
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if az&2 != 0 {
		goto a
	}
	i = l3
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(k)+60))
	w = p & 3
	if 2 <= uint32(w) {
		goto y
	}
	y = p & -4
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if am&1 != 0 {
		goto z
	}
	q = y
A:
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if ao&1 != 0 {
		goto B
	}
	E = q
C:
	aq = *(*int32)(unsafe.Add(a, uint32(E+32)))
	z = aq
i:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if ar&1 == 0 {
		goto g
	}
	r = p & -4
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	F = as & 1
	if w == 2 {
		goto D
	}
	if F != 0 {
		goto E
	}
	A = r
F:
	au = 0
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if av&1 == au {
		goto g
	}
	G = A
G:
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
g:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if ax&64 != 0 {
		goto a
	}
	i = l3
	goto b
y:
	if w == 3 {
		goto x
	}
	x = p & -4
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if ak&1 == aj {
		z = x
		goto i
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	z = al & -8
	goto i
z:
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	q = an & -8
	goto A
B:
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	E = ap & -8
	goto C
D:
	if F != 0 {
		G = r
		goto G
	}
	goto g
E:
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	A = at & -8
	goto F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5166(m, l0, c)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	switch H - 9 {
	case 0, 3:
		goto j
	default:
	case 4:
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aG == 0 {
		I = H
		goto I
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int64)(unsafe.Add(a, uint32(aH+16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(bt)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	I = aI
I:
	if I&254 != 12 {
		goto J
	}
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584)))|base.B2i32(e == 25511464) != 0 {
		goto L
	}
J:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
L:
	m.StepsLeft = b - 1
	Fn6496(m, c)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aN != 0 {
		goto h
	}
	goto q
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	if base.B2i32(d == 25511560)|base.B2i32(d == 25511672)|(base.B2i32(d == 25511648)|base.B2i32(d == 25511608))|(base.B2i32(d == 25511536)|base.B2i32(d == 25511512)|(base.B2i32(d == 25511488)|base.B2i32(d == 25511584)))|base.B2i32(d == 25511464) != 0 {
		goto j
	}
	goto K
e:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	m.G0 = v + 32
	m.StepsLeft = b
	return i
f:
	ah = l1 + 48
	bo = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if ah == bo {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 9
	goto e
u:
	aX = m.G1
	u = T
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	f = u - 20
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == W {
		goto c
	}
	n = g & -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aZ == 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	X = a0 & -4
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+8))))
	if a2 == 0 {
		goto c
	}
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(a3)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+32))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if a4 == 1 {
		goto P
	}
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, a8, g, ba)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	bu = *(*int64)(unsafe.Add(a, uint32(f+32)))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bv
	Z = f + 40
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(Z) < uint32(aa+ab*20) {
		u = Z
		goto M
	}
	D = ab
	ac = aa
	goto v
N:
	X = n + 32
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(aX+172)))
	if a6 != a7 {
		goto c
	}
	goto Q
w:
	ad = D - 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	h = *(*int32)(unsafe.Add(a, uint32(ac+ad*20)))
	if h == 0 {
		goto d
	}
	o = h & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if bb == 0 {
		goto R
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h-8)))
	ae = bc & -4
S:
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)+8))))
	if be == 0 {
		goto d
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bf)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if bg == 1 {
		goto T
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, bl, h, bn)
	a = m.M
	b = m.StepsLeft
d:
	goto f
R:
	ae = o + 32
	goto S
T:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj+172)))
	if bi != bk {
		goto d
	}
	goto k
	goto k
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, i, d, x, y, j, z, A, B, k, C, D, e, E, F int32
	var G, l, H, I, J, K, L, N, O, P, n, Q, R, S, o, T int32
	var U, f, V, W, X, p, Y, Z, aa, ab, ac, q, ad, ae, af, r int32
	var ag, ah, ai, s, aj, ak, g, al, am, an, t, ao, ap, aq, ar, as int32
	var u, at, au, av, v, aw, ax, ay, h int32
	var az int64
	w = l3
	c = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if az<<32 == -541165879296 {
		goto a
	}
	if d == i {
		goto b
	}
	n = d
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 10
	*(*uint8)(unsafe.Add(a, uint32(n+Q))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	f = o
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if V == f {
		goto e
	}
	p = f
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(p+Y))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa + 1
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ac + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == ad {
		goto h
	}
	r = q
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = 16
	*(*uint8)(unsafe.Add(a, uint32(r+ag))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	g = s
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al == g {
		goto k
	}
	t = g
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 1
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = as + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == at {
		goto n
	}
	v = u
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(v+aw))) = uint8(w)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + 1
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return h
a:
	if d == i {
		goto q
	}
	j = d
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 11
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	e = k
s:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == e {
		goto t
	}
	l = e
u:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + 1
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn11177(m, l0, l2, 0, 15)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return N
w:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = D
	goto s
q:
	m.StepsLeft = b - 1
	x = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = y
	goto r
x:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K)
	goto v
t:
	m.StepsLeft = b - 1
	F = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = G
	goto u
y:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = U
	goto d
b:
	m.StepsLeft = b - 1
	O = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = P
	goto c
z:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	goto g
e:
	m.StepsLeft = b - 1
	W = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = X
	goto f
A:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = ak
	goto j
h:
	m.StepsLeft = b - 1
	ae = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = af
	goto i
B:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ar)
	goto m
k:
	m.StepsLeft = b - 1
	am = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = an
	goto l
C:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	goto p
n:
	m.StepsLeft = b - 1
	au = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = av
	goto o
}
func Fn4786(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, Q, R, S, T, U, n, V, W, X, Y, o, Z, aa, ab, ac int32
	var g, ad, p, ae, q, r, b, af, s, t, u, h, v, ag, ah, ai int32
	var w, aj, ak, al, x, am, an, i, ao, ap, aq, y, ar, as, at, au int32
	var av, z, f, A, aw, ax, ay, B, az, aA, aB, d, C, D, aC, aD int32
	var aE, E, aF, aG, aH, F, aI, aJ, j, aK, aL, aM, G, aN, aO, aP int32
	var aQ, aR, aS, e, H, I, aT, aU, aV, J, aW, aX, aY, K, aZ, a0 int32
	var k, a1, a2, a3, L, a4, N, a5, a6, O, a7, a8, P int32
	l = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if Q == l {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	n = U
b:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if l1 == 16 {
		goto c
	}
	o = 25377320
d:
	if Y == o {
		goto e
	}
	P = l
f:
	m.StepsLeft = c
	return P
g:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = R
	goto b
c:
	o = 25377296
	goto d
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+296))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[52]))))
	if ac&16 != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = int32(uint32(q) >> 8)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch q & 255 {
	case 0, 3, 4, 5, 6:
		goto j
	default:
	case 2:
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = af
	t = r&255 - 1
l:
	u = t + s
	if 256 <= u {
		goto g
	}
	h = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == ag {
		goto m
	}
	w = v
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = 107
	*(*uint8)(unsafe.Add(a, uint32(w+aj))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	i = x
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == i {
		goto p
	}
	y = i
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(y+ar))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 1
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av + z
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f + z
	m.StepsLeft = c - 1
	Fn4706(m, b, f)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == aw {
		goto s
	}
	B = A
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(B+az))) = uint8(u)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 1
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = d + 16
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == aC {
		goto v
	}
	E = D
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(E+aF))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	j = F
x:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK == j {
		goto y
	}
	G = j
z:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(G+aN))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP + 1
A:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aR + 1
	m.StepsLeft = c - 1
	Fn4706(m, d, f)
	a = m.M
	c = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn11171(m, aS, f, l1, 25)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = e + 16
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I == aT {
		goto B
	}
	J = I
C:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(J+aW))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = aY + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	k = K
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == k {
		goto E
	}
	L = k
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+a4))) = uint8(N)
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a5 + N
G:
	O = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = a7 + O
	m.StepsLeft = c - 1
	Fn4706(m, e, f)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+308)) = 8434975
	P = O
	goto f
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+64))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ad + p
	ae = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = ae + p
	goto i
k:
	s = 0
	t = r & 255
	goto l
j:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
H:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = an
	goto o
m:
	m.StepsLeft = c - 1
	ah = Fn1773(m, h, 1)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = ai
	goto n
I:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(au)
	goto r
p:
	m.StepsLeft = c - 1
	ap = Fn1773(m, h, 1)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = aq
	goto q
J:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aB)
	goto u
s:
	m.StepsLeft = c - 1
	ax = Fn1773(m, h, 1)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = ay
	goto t
K:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = aJ
	goto x
v:
	m.StepsLeft = c - 1
	aD = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aD == 0 {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = aE
	goto w
L:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aQ)
	goto A
y:
	m.StepsLeft = c - 1
	aL = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aL == 0 {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = aM
	goto z
M:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = a0
	goto D
B:
	m.StepsLeft = c - 1
	aU = Fn11088(m, H, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aU == 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = aV
	goto C
N:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(a6)
	goto G
E:
	m.StepsLeft = c - 1
	a2 = Fn11088(m, H, 1, 64)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = a3
	goto F
}
func Fn4832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, av, x, h, c, aw, ax, ay, az, aA, aB, y, z int32
	var aC, A, B, C, i, D, aD, aE, aF, E, aG, aH, aI, F, aJ, aK int32
	var j, aL, aM, aN, G, aO, aP, aQ, aR, aS, H, k, I, aT, aU, aV int32
	var J, aW, aX, aY, aZ, a0, a1, a2, a3, K, a4, a5, a6, f, a7, L int32
	var g, N, O, a8, a9, ba, P, bb, bc, bd, Q, be, bf, l, bg, bh int32
	var bi, R, bj, S, bk, bl, bm, T, n, U, d, o, V, bn, bo, bp int32
	var W, bq, br, bs, X, bt, bu, p, bv, bw, bx, Y, by, bz, bA, bB int32
	var bC, Z, q, aa, bD, bE, bF, ab, bG, bH, bI, bJ, ac, e, r, ad int32
	var bK, bL, bM, ae, bN, bO, bP, af, bQ, bR, s, bS, bT, bU, ag, bV int32
	var bW, bX, bY, bZ, ah, t, ai, b0, b1, b2, aj, b3, b4, b5, u, ak int32
	var b6, b7, b8, al, b9, ca, cb, am, cc, cd, v, ce, cf, cg, an, ch int32
	var ao, ci, cj, ck, ap, w int32
	var aq int64
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+296))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at<<3)+uint32(_consts[52]))))
	if au&16 == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(x) <= 6 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	m.StepsLeft = b
	return av
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = f + 16
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ak == b6 {
		goto g
	}
	al = ak
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = 28
	*(*uint8)(unsafe.Add(a, uint32(al+b9))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	am = cb + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	v = am
i:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ce == v {
		goto j
	}
	an = v
k:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+ch))) = uint8(ao)
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ci + ao
l:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ck + ap
	m.StepsLeft = b - 1
	Fn4706(m, f, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, u, 0)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = w + ap
	m.StepsLeft = b - 1
	Fn4706(m, f, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return w
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = bJ - 1
	if 256 <= ac {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = e + 16
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ad == bK {
		goto n
	}
	ae = ad
o:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = 107
	*(*uint8)(unsafe.Add(a, uint32(ae+bN))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = bP + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	s = af
p:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bS == s {
		goto q
	}
	ag = s
r:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+bV))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bX + 1
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bZ + ah
	t = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = t + ah
	m.StepsLeft = b - 1
	Fn4706(m, e, t)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ai == b0 {
		goto t
	}
	aj = ai
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(aj+b3))) = uint8(ac)
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b4 + 1
v:
	m.StepsLeft = b
	return t
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 25455664 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(K+24)))
	if aq&4294967294 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq&4294967288 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a7 = Fn11175(m, f, l1, 40, 87)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a7
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 25455664 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = int32(uint32(y) >> 8)
	switch y & 255 {
	case 0, 3, 4, 5, 6:
		goto A
	default:
	case 2:
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = z & 255
	B = aC
C:
	C = B + A
	if 256 <= C {
		goto a
	}
	i = c + 16
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == aD {
		goto D
	}
	E = D
E:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = 107
	*(*uint8)(unsafe.Add(a, uint32(E+aG))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	j = F
F:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aL == j {
		goto G
	}
	G = j
H:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(G+aO))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aQ + 1
I:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aS + H
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k + H
	m.StepsLeft = b - 1
	Fn4706(m, c, k)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if I == aT {
		goto J
	}
	J = I
K:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(J+aW))) = uint8(C)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aX + 1
L:
	m.StepsLeft = b
	return k
d:
	h = int32(1) << (uint(x) % 32)
	if h&6 != 0 {
		goto y
	}
	if h&48 != 0 {
		goto m
	}
	if h&72 != 0 {
		goto w
	}
	goto e
z:
	m.StepsLeft = b - 1
	aB = Fn11175(m, c, l1, 32, 87)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aB
B:
	A = z&255 + 1
	B = 0
	goto C
A:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = aK
	goto F
D:
	m.StepsLeft = b - 1
	aE = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = aF
	goto E
N:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aR)
	goto I
G:
	m.StepsLeft = b - 1
	aM = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = aN
	goto H
O:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aY)
	goto L
J:
	m.StepsLeft = b - 1
	aU = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = aV
	goto K
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	a2 = Fn11175(m, a1, l1, 32, 87)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a2
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if L == 0 {
		goto P
	}
	U = L - 1
	if 256 <= U {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = d + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if V == bn {
		goto Q
	}
	W = V
R:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = 107
	*(*uint8)(unsafe.Add(a, uint32(W+bq))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	p = X
S:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bv == p {
		goto T
	}
	Y = p
U:
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+by))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA + 1
V:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+68))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bC + Z
	q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = q + Z
	m.StepsLeft = b - 1
	Fn4706(m, d, q)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aa == bD {
		goto W
	}
	ab = aa
X:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(ab+bG))) = uint8(U)
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bH + 1
Y:
	m.StepsLeft = b
	return q
P:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = g + 16
	O = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if O == a8 {
		goto Z
	}
	P = O
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = 68
	*(*uint8)(unsafe.Add(a, uint32(P+bb))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Q = bd + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Q
	l = Q
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bg == l {
		goto ac
	}
	R = l
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+bj))) = uint8(S)
	bk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bk + S
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+68))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bm + T
	n = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = n + T
	m.StepsLeft = b - 1
	Fn4706(m, g, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return n
af:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	l = bf
	goto ab
Z:
	m.StepsLeft = b - 1
	a9 = Fn11088(m, N, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto af
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	P = ba
	goto aa
ag:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(bl)
	goto ae
ac:
	m.StepsLeft = b - 1
	bh = Fn11088(m, N, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto ag
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	R = bi
	goto ad
ah:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = bu
	goto S
Q:
	m.StepsLeft = b - 1
	bo = Fn1773(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto ah
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = bp
	goto R
ai:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bB)
	goto V
T:
	m.StepsLeft = b - 1
	bw = Fn1773(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = bx
	goto U
aj:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bI)
	goto Y
W:
	m.StepsLeft = b - 1
	bE = Fn1773(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aj
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = bF
	goto X
ak:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = bR
	goto p
n:
	m.StepsLeft = b - 1
	bL = Fn1773(m, r, 1)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = bM
	goto o
al:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bY)
	goto s
q:
	m.StepsLeft = b - 1
	bT = Fn1773(m, r, 1)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto al
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = bU
	goto r
am:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(b5)
	goto v
t:
	m.StepsLeft = b - 1
	b1 = Fn1773(m, r, 1)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto am
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = b2
	goto u
an:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = cd
	goto i
g:
	m.StepsLeft = b - 1
	b7 = Fn1773(m, u, 1)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		goto an
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = b8
	goto h
ao:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(cj)
	goto l
j:
	m.StepsLeft = b - 1
	cf = Fn1773(m, u, 1)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	an = cg
	goto k
}
func Fn4988(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, e, z, A, j, k, B, C, c, l, g, D, n, h, o, E int32
	var F, G, i, p, H, I, J, f, K, q, L, N, O, r, P, Q int32
	var R, s, S, T, U, t, u, V, W, v, X, Y, w, Z, aa, ab int32
	var d, ac, ad, ae, x, af, ag, ah int32
	_, _, _, _, _ = D, G, Y, ab, ac
	y = m.G0
	e = y - 272
	m.G0 = e
	z = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn926(m, 8550511)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = A
	j = 8470006
	m.StepsLeft = b - 1
	k = Fn926(m, 8569067)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		i = j
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if B == 0 {
		i = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 42
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	l = 16
	g = e + l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	D = Fn10906(m, c+l, 8469990, e)
	a = m.M
	b = m.StepsLeft
	n = 255
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(n) <= uint32(h) {
		goto d
	}
	o = h
e:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(g+o))) = uint8(E)
	m.G0 = c + 32
	if uint32(h) < 256 {
		i = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	G = Fn985(m, 8582002, 62, 1, F)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 272
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	p = Fn972(m, i, 8402712)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[55])) = p
	if p == 0 {
		goto f
	}
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(I)
	J = m.G0
	f = J - 16
	m.G0 = f
	K = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if K == 0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[59]))
	if 0 < O {
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if R != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, s, 10)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	if U <= 0 {
		goto c
	}
	t = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, u, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	v = t + 1
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	if v < X {
		t = v
		goto j
	}
c:
	Y = 25954132
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32))(m, w, 123)
	a = m.M
	b = m.StepsLeft
	ab = 25954129
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(d)
	ac = 25954120
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = ad + d
	m.StepsLeft = b - 1
	Fn6835(m, 8475491)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	m.StepsLeft = b - 1
	Fn5445(m, ae, 8406691, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6835(m, 8440668)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, x, 91)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(d)
	ah = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = ah + d
	m.G0 = f + 16
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(d)
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(d)
	goto a
d:
	o = n
	goto e
f:
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(H)
	goto a
g:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, q, 44)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, r, 32)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, v, c, X, d, j, Y, w, Z, x, k, aa, ab, y, z, ac int32
	var ad, A, ae, B, C, af, ag, l, ah, ai, h, aj, ak, al, D, E int32
	var F, G, am, i, an, e, n, o, H, ao, ap, I, J, aq, K, ar int32
	var p, L, as, at, f, au, av, aw, ax, N, q, O, ay, r, az, P int32
	var aA, aB, aC, Q, R, aD, aE, aF, aG, g, aH, s, t, aI, aJ, aK int32
	var aL, aM, S, T, U, u, aN, V, aO int32
	W = m.G0
	v = 16
	c = W - v
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(X+v)))
	if d == 0 {
		goto a
	}
	j = d & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y != 0 {
		goto a
	}
	w = j - -64
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(d)>>6)&16380-256)))))
	x = int32(uint32(d) >> 3)
	if int32(uint32(Z)>>(uint(x)%32))&1 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if aa != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ae == 1 {
		goto a
	}
	B = 1
	C = x&131071 + B
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(C)>>3)&32764-256)))))
	if int32(uint32(ag)>>(uint(C)%32))&B == af {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	h = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(al+16)))
	E = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if am&48 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = aM
	T = F
	U = E
i:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	u = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = l
	if l != 0 {
		goto j
	}
	V = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = V
	if u != 0 {
		goto l
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return S
g:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = 7
	z = d & y
	if z == y {
		goto n
	}
	A = z
o:
	m.StepsLeft = b - 1
	Fn3508(m, ab, d&-8, A)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[20])))
	A = ad
	goto o
h:
	i = c + 12
	an = m.G0
	e = an - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	ao = base.B2i32(uint32(H) <= uint32(o))
	if ao == 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if I != 0 {
		goto r
	}
s:
	p = 1
c:
	L = 8475376
	if uint32(H) <= uint32(o) {
		s = L
		t = n
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1+92+p<<2)))
	if uint32(e) <= uint32(as) {
		s = L
		t = n
		goto d
	}
t:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25436380
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if au == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	m.StepsLeft = b - 1
	N = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l1, i, 25513652, 1, 0, e+13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(N)
	if N != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if az&48 == 0 {
		goto v
	}
	Q = 8429958
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if R == 0 {
		g = Q
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if aD == 0 {
		g = Q
		goto b
	}
f:
	g = 8471581
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	s = g
	t = aH - 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = t
	m.G0 = e + 16
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = s
	T = aJ
	U = aI
	goto i
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if uint32(ap) < uint32(e) {
		goto t
	}
	goto q
r:
	J = 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	K = *(*int32)(unsafe.Add(a, uint32(aq)+568))
	if K == 0 {
		p = J
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)+296))
	if ar != K {
		p = J
		goto c
	}
	goto s
e:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+104))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, i)
	a = m.M
	b = m.StepsLeft
	g = aG
	goto b
u:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(av)
	goto e
v:
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+132))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, P, q)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto f
	}
	g = 8429958
	goto b
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = aN
	goto k
l:
	aO = *(*int32)(unsafe.Add(a, uint32(u)+792))
	*(*int32)(unsafe.Add(a, uint32(u)+792)) = aO - 1
	goto m
}
func Fn5056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, V, u, W, v, X, w, x, Y, y, Z, l, aa, n, ab int32
	var z, A, B, ac, e, ad, ae, af, ag, ah, ai, C, aj, ak, al, am int32
	var d, g, D, E, an, j, o, F, p, ao, f, q, G, H, ap, r int32
	var aq, I, ar, s, as, J, K, at, h, au, av, aw, ax, ay, az, aA int32
	var L, aB, N, O, aC, t, P, aD, aE, aF, Q, R, aG, aH, S, aI int32
	var aJ, aK, aL, aM, i, aN, T int32
	var k int64
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = base.B2i32(uint32(W) <= uint32(u))
	if v == 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w != 0 {
		goto k
	}
l:
	l = 1
e:
	if v == 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1304)))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+1304)) = uint8(z)
	A = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, A, z)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(B < 2)|base.B2i32(B == 3) == 0 {
		goto o
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(n)+1304)) = uint8(ab)
	i = A
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aN - T
	m.G0 = c + 32
	m.StepsLeft = b
	return i & T
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if ad != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25436380
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if af == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	C = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, 16, 1, c+17)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	if C != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aj&1 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < ak {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al == 2 {
		goto t
	}
	am = m.G0
	d = am - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = g & 7
	if D == 0 {
		goto u
	}
	E = 1
	if g&E != 0 {
		k = base.I64_extend_i32_u(int32(uint32(g)>>(uint(E)%32))) | -541165879296
		goto c
	}
	if D != 4 {
		k = -523986010112
		goto c
	}
	k = base.I64_extend_i32_u(g&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	m.StepsLeft = b - 1
	j = Fn6046(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	o = 0
	if j == o {
		h = o
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F&16 == 0 {
		goto v
	}
	f = j
	q = F
w:
	G = f + 8
	H = q & 64
	if q&1024 != 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != 0 {
		goto y
	}
	s = ar
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + as<<1
	J = d + 28
	m.StepsLeft = b - 1
	Fn6418(m, J, l0, d+20)
	a = m.M
	b = m.StepsLeft
	K = J
A:
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	h = at
g:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	m.G0 = d + 32
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn11038(m, l0, 125, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
a:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aw == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L&7 != 4 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(L&-8)+4))
	if aB != -3 {
		goto d
	}
	N = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	if t == 0 {
		goto C
	}
	P = c + 28
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if Q == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aG = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, P, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = aG
D:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	i = S
	goto b
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(X) < uint32(c) {
		goto f
	}
	goto j
k:
	x = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+568))
	if y == 0 {
		l = x
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)+296))
	if Z != y {
		l = x
		goto e
	}
	goto l
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+92+l<<2)))
	if uint32(aa) < uint32(c) {
		goto f
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto p
q:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(ae)
	goto r
s:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	goto a
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	k = base.I64_extend_i32_u(g) | -489626271744
	goto c
v:
	m.StepsLeft = b - 1
	p = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		h = o
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	f = p
	q = ao
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != 0 {
		goto E
	}
	r = ap
F:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r + aq
	I = d + 28
	m.StepsLeft = b - 1
	Fn6424(m, I, l0, d+20)
	a = m.M
	b = m.StepsLeft
	K = I
	goto A
E:
	r = G
	goto F
y:
	s = G
	goto z
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	i = ax
	goto b
d:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	i = aM
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	i = 1
	goto b
h:
	m.StepsLeft = b - 1
	aH = Fn7007(m, l0, P, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = aH
	goto D
}
func Fn5111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var al, b, am, x, an, l, ao, ap, d, aq, y, ar, as, at, z, au int32
	var av, aw, ax, p, A, g, B, h, ay, az, n, C, k, D, E, e int32
	var F, j, G, aA, aB, H, q, r, s, I, aC, aD, aE, aF, aG, J int32
	var K, aH, f, L, o, i, aI, aJ, aK, N, aL, O, P, Q, R, aM int32
	var S, aN, aO, aP, t, T, U, V, aQ, aR, aS, aT, W, aU, X, Y int32
	var Z, aV, aW, aX, u, aY, aZ, a0, a1, a2, a3, a4, v, a5, a6, a7 int32
	var a8, aa, ab, ac, a9, ba, ad, ae, af, bb, bc, ag int32
	var bd, be, ah, ai, aj, ak, w, bf, bg int64
	_ = ao
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2 + 16
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(base.B2i32(bd == -506806140923))
	m.StepsLeft = c - 1
	am = Fn5110(m, l0, b+56, 8515694)
	a = m.M
	c = m.StepsLeft
	if am != 0 {
		goto g
	}
	ag = 0
h:
	m.G0 = b + 80
	m.StepsLeft = c
	return ag
g:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	x = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	l = 0
	ao = 8637760
	ap = m.G0
	d = ap - 32
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	y = *(*int32)(unsafe.Add(a, _consts[63]))
	if y == l {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = c - 1
	ax = Fn5881(m, l0, 25515592, av, y, aw, 0)
	a = m.M
	c = m.StepsLeft
	p = ax
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	if p != 0 {
		goto d
	}
	h = 0
e:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	m.G0 = d + 32
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if h != 0 {
		goto k
	}
	ad = l
	ae = C
	af = n
l:
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	ag = ad
	goto h
d:
	A = 0
	m.StepsLeft = c - 1
	g = Fn3237(m, l0, 1, 0, d+20)
	a = m.M
	c = m.StepsLeft
	if g == A {
		h = A
		goto e
	}
	ah = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = ah | -541165879296
	if base.B2i32(ah&96 == 0) == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(2902))
	m.StepsLeft = c - 1
	Fn1206(m, g, 1, d+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 0
n:
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	if B != 0 {
		goto o
	}
p:
	h = g
	goto e
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	at = *(*int32)(unsafe.Add(a, uint32(as+56)))
	z = *(*int32)(unsafe.Add(a, uint32(at+908)))
	if z == 0 {
		m.StepsLeft = c - 1
		au = Fn6768(m, l0, 1)
		a = m.M
		c = m.StepsLeft
		p = au
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	goto d
m:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(g+32))) = ai
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if aj == ai {
		goto q
	}
	ak = aj | -498216206336
r:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	m.StepsLeft = c - 1
	Fn1206(m, g, 1, d+24)
	a = m.M
	c = m.StepsLeft
	goto n
q:
	ak = -532575944704
	goto r
o:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(B) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, g, 3, d+24)
	a = m.M
	c = m.StepsLeft
	goto p
k:
	k = 4
	D = 48
	E = b + D
	w = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(h+D))) = w
	if uint64(w) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if F != h {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(k) < uint32(j) {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+196))
	H = aB + j
	if uint32(H) < uint32(k) {
		goto c
	}
	q = 5
	r = H
t:
	if uint32(k) < uint32(j) {
		goto u
	}
	s = j
v:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = s
	if uint32(q) < uint32(r) {
		goto w
	}
	I = q
x:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = I - s
y:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	K = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aH = m.G0
	f = aH - 16
	m.G0 = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L == K {
		goto z
	}
	o = L
A:
	switch o - 2 {
	case 0:
		i = J
		goto a
	default:
	case 3:
		goto B
	case 7:
		goto C
	case 11:
		goto D
	case 15:
		goto E
	case 19:
		goto F
	case 23:
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto y
c:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aC != 1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if aD != 0 {
		goto b
	}
	if F != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	aF = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aF) < uint32(aG) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
s:
	G = 5
	if uint32(G) < uint32(j) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+196))
	q = G
	r = aA + j
	goto t
u:
	s = k
	goto v
w:
	I = r
	goto x
I:
	m.StepsLeft = c - 1
	aE = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if aE == 0 {
		goto H
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if t != 0 {
		goto L
	}
	aa = l
	ab = V
	ac = n
M:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = aa
	ae = a9
	af = ba
	goto l
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+56)))
	N = *(*int32)(unsafe.Add(a, uint32(aK+i<<2)+876))
	if N != 0 {
		goto N
	}
	m.StepsLeft = c - 1
	O = Fn5434(m, l0, o)
	a = m.M
	c = m.StepsLeft
	P = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	if O == 0 {
		goto O
	}
	R = f + 12
P:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	S = 0
	m.StepsLeft = c - 1
	aN = Fn1633(m, l0, o, base.B2i32(aM != S), R, S)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = aN
	T = aP
	U = aO
Q:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	m.G0 = f + 16
	goto K
B:
	i = 1
	goto a
G:
	i = 6
	goto a
F:
	i = 5
	goto a
E:
	i = 4
	goto a
D:
	i = 3
	goto a
C:
	i = 2
	goto a
z:
	o = 2
	goto A
O:
	t = 0
	T = Q
	U = P
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 20
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	R = f + 12
	goto P
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+1484))
	W = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	X = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	Y = b + 24
	Z = b + 76
	m.StepsLeft = c - 1
	aV = Fn6838(m, l0, Y, Z, E, 1)
	a = m.M
	c = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	u = 0
	if aV == u {
		v = u
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[18])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+1588))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	m.StepsLeft = c - 1
	a2 = Fn6838(m, l0, Y, Z, b+8, 1)
	a = m.M
	c = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a2 == 0 {
		v = u
		goto f
	}
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bg | -498216206336
	v = 1
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = v
	ab = a7
	ac = a8
	goto M
}
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, E, c, F, w, aj, f, x, G, ak, n, i, H, y, al, I int32
	var J, K, j, g, o, L, z, N, O, P, Q, R, A, S, p, t int32
	var T, d, U, V, B, W, am, an, q, u, ao, ap, aq, C, X, Y int32
	var Z, ar, aa, r, v, ab, ac, D, ad, ae, af, as, e, h, s, k int32
	var l, at, au, ag, ah, av int32
	ai = m.G0
	E = 16
	c = ai - E
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F&E == 0 {
		goto e
	}
	f = l2
	x = F
f:
	G = f + 8
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x&64 != 0 {
		goto g
	}
	n = ak
h:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x&1024 != 0 {
		goto i
	}
	if i == 0 {
		goto j
	}
	K = n + i<<1
	j = i
	g = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(o) < 128 {
		p = j
		t = g
		goto b
	}
	if o&63488 != 55296 {
		goto l
	}
	L = 56320
	if o&L != L {
		goto m
	}
n:
	p = j + 2
	t = g
b:
	T = t + 2
	if uint32(T) < uint32(K) {
		j = p
		g = T
		goto k
	}
	d = p
c:
	U = d + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(V-B) < uint32(U) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + B
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto a
	}
	Y = X
	Z = B
p:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa&64 != 0 {
		goto q
	}
	r = ar
r:
	v = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&1024 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if r != 0 {
		goto t
	}
	D = 2
u:
	ad = c + 12
	ae = 8
	af = c + ae
	as = m.G0
	e = as - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn322(m, e+ae, D, h, v, s)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l != h {
		goto v
	}
	ag = k
	ah = h
w:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ah
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	m.G0 = e + 16
x:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(av)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn5955(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	f = w
	x = aj
	goto f
g:
	n = G
	goto h
i:
	if i == 0 {
		goto y
	}
	H = i
	y = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	I = H + int32(uint32(al)>>7)
	J = y + 1
	if uint32(J) < uint32(i+n) {
		H = I
		y = J
		goto z
	}
	d = I
	goto c
y:
	d = 0
	goto c
j:
	d = 0
	goto c
A:
	p = j + 2
	t = g
	goto b
d:
	R = O
	A = int32(uint32(P) >> 11)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + 1
	if A != 0 {
		R = S
		A = int32(uint32(A) >> 5)
		goto B
	}
	p = S
	t = Q
	goto b
l:
	O = j
	P = o
	Q = g
	goto d
C:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if N&64512 != 56320 {
		goto A
	}
	O = j - 1
	P = o<<10 + N - 56613888
	Q = z
	goto d
m:
	z = g + 2
	if z != K {
		goto C
	}
	goto n
o:
	W = V
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = W << 1
	m.StepsLeft = b - 1
	u = Fn1064(m, an, q)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(q+u-1))) = uint8(aq)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(q-C) < uint32(U) {
		W = q
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + C
	Y = u
	Z = C
	goto p
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	r = G
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if r != 0 {
		goto F
	}
	ac = 1
G:
	m.StepsLeft = b - 1
	Fn317(m, ac, c+12, v, c+8)
	a = m.M
	b = m.StepsLeft
	goto x
F:
	ac = r
	goto G
t:
	D = r
	goto u
H:
	m.StepsLeft = b - 1
	Fn226(m, k, s, s, 21522396)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn226(m, l, h, h, 21522412)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if uint32(h) < uint32(l) {
		goto I
	}
	if uint32(s) < uint32(k) {
		goto H
	}
	m.StepsLeft = b - 1
	Fn323(m, e, D+l<<1, h-l, v+k, s-k)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = at + k
	ah = au + l
	goto w
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var S, e, T, U, r, f, g, V, W, X, Y, s, j, Z, aa, t int32
	var ab, u, c, ac, ad, ae, af, v, k, w, ag, x, ah, y, l, ai int32
	var z, A, aj, ak, al, am, an, ao, ap, aq, ar, h, as, B, n, C int32
	var at, D, au, E, av, i, aw, F, G, ax, ay, az, aA, aB, H, aC int32
	var aD, I, o, aE, aF, aG, aH, J, p, K, aI, L, aJ, N, q, aK int32
	var O, P, aL, aM, aN, aO, aP, b int32
	var aQ, Q, R int64
	S = m.G0
	e = S - 16
	m.G0 = e
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	r = *(*int32)(unsafe.Add(a, uint32(U+56)))
	f = *(*int32)(unsafe.Add(a, uint32(r)+516))
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)+512))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
	X = *(*int32)(unsafe.Add(a, uint32(W)+236))
	m.StepsLeft = d - 1
	Fn6986(m, e+8, f, X)
	a = m.M
	d = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if Y == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s&24 != 0 {
		goto c
	}
	j = int32(uint32(s) >> 8)
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	t = int32(uint32(aa)>>6) & 31
	if uint32(t) <= uint32(j) {
		goto f
	}
	u = f + j<<3 + 16
g:
	c = 0
	aQ = *(*int64)(unsafe.Add(a, uint32(u)))
	if aQ != base.I64_extend_i32_u(g)|-498216206336 {
		b = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+1772))
	m.StepsLeft = d - 1
	Fn6986(m, e+8, f, ae)
	a = m.M
	d = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if af == 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v&24 != 0 {
		b = c
		goto a
	}
	k = int32(uint32(v) >> 8)
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = int32(uint32(ag)>>6) & 31
	if uint32(k) < uint32(x) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = ah + (k-x)<<3
i:
	Q = *(*int64)(unsafe.Add(a, uint32(y)))
	if Q&-4294967296 != -498216206336 {
		b = c
		goto a
	}
	l = base.I32_wrap_i64(Q)
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A != 25515568)&base.B2i32(A != 25515592) != 0 {
		b = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if aj&96 != 0 {
		b = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ak != 1012 {
		b = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if am != an {
		b = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[66])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = m.G0
	h = ar - 16
	m.G0 = h
	m.StepsLeft = d - 1
	Fn6986(m, h+8, g, aq|4)
	a = m.M
	d = m.StepsLeft
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if as == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&8 == 0 {
		goto b
	}
	n = int32(uint32(B) >> 8)
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = int32(uint32(at)>>6) & 31
	if uint32(n) < uint32(D) {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = au + (n-D)<<3
k:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	if i == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G != 25515568)&base.B2i32(G != 25515592) != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ay == az {
		goto l
	}
b:
	o = 0
d:
	m.G0 = h + 16
	if o == 0 {
		b = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[18])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+1568))
	m.StepsLeft = d - 1
	Fn6986(m, e+8, g, aG)
	a = m.M
	d = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aH == 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J&24 != 0 {
		b = c
		goto a
	}
	p = int32(uint32(J) >> 8)
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = int32(uint32(aI)>>6) & 31
	if uint32(p) < uint32(L) {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = aJ + (p-L)<<3
n:
	R = *(*int64)(unsafe.Add(a, uint32(N)))
	if R&-4294967296 != -498216206336 {
		b = c
		goto a
	}
	q = base.I32_wrap_i64(R)
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 25515568)&base.B2i32(P != 25515592) != 0 {
		b = c
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if aL&96 != 0 {
		b = c
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if aM != 1104 {
		b = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b = base.B2i32(aO == aP)
a:
	m.G0 = e + 16
	m.StepsLeft = d
	return b
e:
	b = 1
	goto a
f:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = ab + (j-t)<<3
	goto g
c:
	b = 0
	goto a
h:
	y = f + k<<3 + 16
	goto i
l:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = *(*int32)(unsafe.Add(a, uint32(aB)))
	if H != 25515568 {
		goto o
	}
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if aC&96 != 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+24)))
	I = aD
r:
	o = base.B2i32(I == 1023)
	goto d
j:
	E = g + n<<3 + 16
	goto k
o:
	if H != 25515592 {
		o = 0
		goto d
	}
	goto p
q:
	I = 0
	goto r
m:
	N = g + p<<3 + 16
	goto n
}
func Fn5654(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, v, c, d, F, n, h, o, G, i, j, H, q, p, I, e int32
	var f, r, J, K, L, N, O, P, w, x, Q, R, S, T, U, V int32
	var W, X, y, Y, Z, z, aa, ab, ac, s, t, k, g, l, ad, A int32
	var ae, B, C, D, af, u, ag, ah, ai int32
	var aj int64
	_ = ai
	E = m.G0
	v = 32
	c = E - v
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d != 0 {
		goto d
	}
	n = 0
e:
	h = d + n<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	o = h + n*24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if d == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(G) {
		q = d
		p = h
		goto b
	}
	i = d + 4
	j = n<<2 + d + 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(j) {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(H) < 2 {
		i = i + 4
		j = j + 24
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	q = i
	p = j
b:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	if p != o {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto k
	}
	C = A << 2
	if 12 <= uint32(C) {
		goto l
	}
	u = 4
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(u)>>(uint(32-ah)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn5650(m, l0, u)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn5656(m, c+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	n = int32(1) << (uint(v-F) % 32)
	goto e
f:
	q = 0
	p = h
	goto b
i:
	e = q
	f = p
	r = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(K)
	if J == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, 8487296)
	a = m.M
	b = m.StepsLeft
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(w)
	if P == w {
		goto p
	}
q:
	x = f + 8
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(R)
	if Q == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l1, x, 8487296)
	a = m.M
	b = m.StepsLeft
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(W)
	if V != 0 {
		s = e
		t = f
		k = r
		goto c
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z - z
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = aa
	t = ab
	k = ac
c:
	g = t + 24
	l = s + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if uint32(k) <= uint32(g) {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ad) < 2 {
		g = g + 24
		l = l + 4
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if g != k {
		e = l
		f = g
		r = k
		goto n
	}
	goto j
o:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(L)
	goto q
r:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(S)
	s = e
	t = f
	k = r
	goto c
s:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y + y
	goto t
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj&-256 + 286
	goto a
l:
	D = 1
	af = base.I32_div_u_s(C|2, int32(3))
	u = D << (uint(0-base.I32_clz(af-D)) % 32)
	goto m
}
func Fn5833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, aq, l, y, z, ar, d, as, O, at, A, P, B, au, g int32
	var h, av, e, q, aw, Q, R, C, ax, S, T, ay, U, V, D, az int32
	var W, X, E, r, Y, F, Z, G, aA, i, aB, aC, H, aa, ab, I int32
	var aD, j, k, aE, f, s, aF, ac, ad, J, aG, ae, af, aH, ag, ah int32
	var K, aI, ai, aj, L, t, ak, al, am, aJ, n, o, an, ao, u, aK int32
	var aL int32
	var v, p, aM, w, N, x int64
	ap = m.G0
	c = ap - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 48
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	if l1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = c + 12
	y = l2 + 16
	v = *(*int64)(unsafe.Add(a, uint32(y)))
	p = v & -4294967296
	if p <= -489626271745 {
		goto l
	}
	if p == -485331304448 {
		goto m
	}
	if p != -489626271744 {
		goto c
	}
	H = base.I32_wrap_i64(v)
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if aa&8 == 0 {
		goto n
	}
	j = H
	k = aa
o:
	if k&512 == 0 {
		n = j
		goto b
	}
	if k&2048 != 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k&64 != 0 {
		goto q
	}
	f = aE
r:
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&1024 != 0 {
		goto s
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ag = (aH + 208) & 255
	if uint32(s) < 2 {
		t = ag
		goto d
	}
	ah = ag
	K = f + 2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ai = ah*10 + (aI+208)&255
	aj = K + 2
	if uint32(aj) < uint32(f+s<<1) {
		ah = ai
		K = aj
		goto t
	}
	L = ai
u:
	if L < 0 {
		n = j
		goto b
	}
	t = L
d:
	ak = 1
	n = t<<(uint(ak)%32) | ak
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = o & 7
	if an == 0 {
		goto v
	}
	ao = 1
	if o&ao != 0 {
		x = base.I64_extend_i32_u(int32(uint32(o)>>(uint(ao)%32))) | -541165879296
		goto e
	}
	if an != 4 {
		x = -523986010112
		goto e
	}
	x = base.I64_extend_i32_u(o&-8) | -485331304448
e:
	*(*int64)(unsafe.Add(a, uint32(l2))) = x
	u = 1
f:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	m.G0 = c + 16
	m.StepsLeft = b
	return u
m:
	n = base.I32_wrap_i64(v) | 4
	goto b
c:
	m.StepsLeft = b - 1
	aJ = Fn6727(m, l0, y, l)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto h
	}
	u = 0
	goto f
w:
	al = base.I32_wrap_i64(v)
	if al < 0 {
		goto c
	}
	am = 1
	n = al<<(uint(am)%32) | am
	goto b
l:
	if p == -541165879296 {
		goto w
	}
	if p != -498216206336 {
		goto c
	}
	z = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	aM = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	O = d + 8
	m.StepsLeft = b - 1
	at = Fn6869(m, l0, 3, O)
	a = m.M
	b = m.StepsLeft
	if at == z {
		i = z
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = w & -4294967296
	if N != -541165879296 {
		goto x
	}
	Z = base.I32_wrap_i64(w)
	if Z < 0 {
		goto i
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z<<(uint(G)%32) | G
	i = G
a:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	m.G0 = d + 16
	if i != 0 {
		goto h
	}
	u = 0
	goto f
i:
	m.StepsLeft = b - 1
	aA = Fn6727(m, l0, O, l)
	a = m.M
	b = m.StepsLeft
	i = aA
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(w) | 4
	i = 1
	goto a
x:
	if N == -485331304448 {
		goto y
	}
	if N != -489626271744 {
		goto i
	}
	A = base.I32_wrap_i64(w)
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P&8 == 0 {
		goto z
	}
	g = P
	h = A
A:
	if g&512 == 0 {
		F = h
		goto j
	}
	if g&2048 != 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g&64 != 0 {
		goto C
	}
	e = av
D:
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if g&1024 != 0 {
		goto E
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	U = (ay + 208) & 255
	if uint32(q) < 2 {
		r = U
		goto g
	}
	V = U
	D = e + 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	W = V*10 + (az+208)&255
	X = D + 2
	if uint32(X) < uint32(e+q<<1) {
		V = W
		D = X
		goto F
	}
	E = W
G:
	if E < 0 {
		F = h
		goto j
	}
	r = E
g:
	Y = 1
	F = r<<(uint(Y)%32) | Y
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	i = 1
	goto a
z:
	m.StepsLeft = b - 1
	B = Fn6706(m, l0, A)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		i = z
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	g = au
	h = B
	goto A
B:
	r = int32(uint32(g) >> 16)
	goto g
C:
	e = h + 8
	goto D
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Q = (aw - 48) & 255
	if uint32(q) < 2 {
		r = Q
		goto g
	}
	R = Q
	C = e + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	S = R*10 + (ax-48)&255
	T = C + 1
	if uint32(T) < uint32(e+q) {
		R = S
		C = T
		goto H
	}
	E = S
	goto G
n:
	ab = 0
	m.StepsLeft = b - 1
	I = Fn6706(m, l0, H)
	a = m.M
	b = m.StepsLeft
	if I == ab {
		u = ab
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	j = I
	k = aD
	goto o
p:
	t = int32(uint32(k) >> 16)
	goto d
q:
	f = j + 8
	goto r
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ac = (aF - 48) & 255
	if uint32(s) < 2 {
		t = ac
		goto d
	}
	ad = ac
	J = f + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ae = ad*10 + (aG-48)&255
	af = J + 1
	if uint32(af) < uint32(f+s) {
		ad = ae
		J = af
		goto I
	}
	L = ae
	goto u
v:
	x = base.I64_extend_i32_u(o) | -489626271744
	goto e
}
func Fn5986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, q, r, E, s, F, t, G, H, I, i, u, J, K, v int32
	var L, w, x, N, y, O, P, j, z, d, f, Q, k, R, S, T int32
	var U, V, W, X, Y, Z, aa, l, n, ab, ac, ad, o, p, ae, af int32
	var ag, e, g, ah, A, ai, aj, ak, al, am, an, ao, ap, aq, ar, B int32
	var C, as, at, au, D int32
	_, _, _ = H, K, P
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = c & 1016
	q = base.B2i32(c&16448 == 0) & base.B2i32(h != 272)
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return q
e:
	if c&48 != 16 {
		goto c
	}
	if c&4096 != 0 {
		goto g
	}
	v = l0 & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 144 {
		goto h
	}
	x = 4
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	y = N << (uint(int32(uint32(c^-1)>>10)&1) % 32)
	if y == 0 {
		j = w
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+32))
	P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O)+48)), base.Ui32(y)))
	j = w
d:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z&16 == 0 {
		goto j
	}
	if z&32 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto a
	}
	p = o & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if ag == 0 {
		goto a
	}
	e = o
	g = p
k:
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ah)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ai == 1 {
		goto l
	}
m:
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, an, e, ap)
	a = m.M
	b = m.StepsLeft
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B&16 != 0 {
		goto n
	}
	C = 8192
o:
	as = ar&1024 | C&B | 560
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(as))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au&64 != 0 {
		goto p
	}
	D = at
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	goto f
g:
	r = l0 & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		goto c
	}
	if h == 144 {
		goto r
	}
	s = 4
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	t = F << (uint(int32(uint32(c^-1)>>10)&1) % 32)
	if t != 0 {
		goto t
	}
u:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = I - 8
	u = 1
	J = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(u)))
	if J != u {
		goto c
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	j = i
	goto d
r:
	s = 12
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(r)+32))
	H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+48)), base.Ui32(t)))
	goto u
h:
	x = 12
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	f = d & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if R == 0 {
		goto b
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(S)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if T == 1 {
		goto v
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, Y, d, aa)
	a = m.M
	b = m.StepsLeft
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto a
	}
	n = l & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if ad != 0 {
		e = l
		g = n
		goto k
	}
	goto a
v:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+68))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if V != X {
		goto b
	}
	goto w
l:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+172)))
	if ak != am {
		goto a
	}
	goto m
n:
	C = -38912
	goto o
p:
	D = l1 + 8
	goto q
}
func Fn6315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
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
	if 65535 < uint64(o+32768) {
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
	aO = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[67])))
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
	X = 1
	Y = t + l1<<(uint(X)%32)
	n = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aQ == C&65535 {
		u = n
		goto x
	}
	Z = n + 2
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8593623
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
	at = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[67])))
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
	r = av + l1<<1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if C&65535 != aw {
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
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
		r = r + 2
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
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
	A = base.I64_extend_i32_s((u - t) >> 1)
	goto z
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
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
	if 65535 < uint64(o) {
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
	aO = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[67])))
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
	X = 1
	Y = t + l1<<(uint(X)%32)
	n = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aQ == C&65535 {
		u = n
		goto x
	}
	Z = n + 2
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8593623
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
	at = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[67])))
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
	r = av + l1<<1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if C&65535 != aw {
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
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
		r = r + 2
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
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
	A = base.I64_extend_i32_s((u - t) >> 1)
	goto z
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, h, d, i, j, k, e, f, l, n, o, p, g, q, r int64
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	a = *(*int64)(unsafe.Add(b, uint32(l1)))
	if 18442240474082181120 < uint64(a) {
		h = a
		goto b
	}
	if a < 0 {
		goto l
	}
	h = a | int64(-9223372036854775807-1)
b:
	d = *(*int64)(unsafe.Add(b, uint32(l2)))
	if 18442240474082181120 < uint64(c) {
		i = c
		goto c
	}
	if c < 0 {
		i = c ^ -1
		goto c
	}
	i = c | int64(-9223372036854775807-1)
c:
	if uint64(i) <= uint64(h) {
		goto m
	}
	if 18442240474082181120 < uint64(d) {
		o = d
		goto d
	}
	if d < 0 {
		o = d ^ -1
		goto d
	}
	o = d | int64(-9223372036854775807-1)
d:
	if 18442240474082181120 < uint64(a) {
		p = a
		goto e
	}
	if a < 0 {
		p = a ^ -1
		goto e
	}
	p = a | int64(-9223372036854775807-1)
e:
	if uint64(o) < uint64(p) {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = a
	*(*int64)(unsafe.Add(b, uint32(l1))) = c
	g = *(*int64)(unsafe.Add(b, uint32(l2)))
	if 18442240474082181120 < uint64(g) {
		q = g
		goto f
	}
	if g < 0 {
		goto o
	}
	q = g | int64(-9223372036854775807-1)
f:
	if 18442240474082181120 < uint64(c) {
		r = c
		goto g
	}
	if c < 0 {
		r = c ^ -1
		goto g
	}
	r = c | int64(-9223372036854775807-1)
g:
	if uint64(r) <= uint64(q) {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l1))) = g
p:
	*(*int64)(unsafe.Add(b, uint32(l2))) = c
a:
	return
l:
	h = a ^ -1
	goto b
m:
	if 18442240474082181120 < uint64(d) {
		j = d
		goto h
	}
	if d < 0 {
		j = d ^ -1
		goto h
	}
	j = d | int64(-9223372036854775807-1)
h:
	if 18442240474082181120 < uint64(a) {
		k = a
		goto i
	}
	if a < 0 {
		k = a ^ -1
		goto i
	}
	k = a | int64(-9223372036854775807-1)
i:
	if uint64(k) <= uint64(j) {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l1))) = d
	*(*int64)(unsafe.Add(b, uint32(l2))) = a
	e = *(*int64)(unsafe.Add(b, uint32(l0)))
	f = *(*int64)(unsafe.Add(b, uint32(l1)))
	if 18442240474082181120 < uint64(f) {
		l = f
		goto j
	}
	if f < 0 {
		goto q
	}
	l = f | int64(-9223372036854775807-1)
j:
	if 18442240474082181120 < uint64(e) {
		n = e
		goto k
	}
	if e < 0 {
		n = e ^ -1
		goto k
	}
	n = e | int64(-9223372036854775807-1)
k:
	if uint64(n) <= uint64(l) {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l1))) = e
	return
q:
	l = f ^ -1
	goto j
n:
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	goto p
o:
	q = g ^ -1
	goto f
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, d, Z, aa, ab, ac, o, ad, p, q, e, f, w, ae, r, af int32
	var s, t, g, h, x, y, ag, z, A, B, C, D, ah, ai, aj, E int32
	var l, F, G, ak, H, i, al, b, am, I, J, K, L, an, u, N int32
	var ao, O, ap, v, P, aq, ar, as, at, au, av, aw, ax, ay, j, Q int32
	var az, aA, aB, R, aC, aD, S, aE, k, aF, aG, aH, aI, T, U, V int32
	var aJ, aK, W, X int32
	var n, aL, aM int64
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if ab&1 == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ac&1 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[68]))))
	p = ad + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[68]))) = uint16(p)
	if p != p&65535 {
		goto d
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[76])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[77]))))
	s = af + 1
	*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[77]))) = uint16(s)
	if s&65535 == s {
		goto b
	}
	t = -20480
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = t + r
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77]))) = h
	x = t + 160
	if x != 0 {
		t = x
		goto f
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	A = 8
	B = 3
	if base.B2i32(z&4096 == 0)|base.B2i32(int32(uint32(l3&A)>>(uint(B)%32)) == int32(uint32(l4&A)>>(uint(B)%32))) != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(y+56)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+1032))
	if D == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C)+1032)) = D + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	E = aj
i:
	if E&2048 != 0 {
		goto j
	}
k:
	X = 1
l:
	m.G0 = d + 16
	m.StepsLeft = c
	return X
d:
	q = -16384
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = q + o
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = f
	w = q + 128
	if w != 0 {
		q = w
		goto m
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612294
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = z
	goto i
j:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = l & 7
	if F == 0 {
		goto n
	}
	G = 1
	if l&G != 0 {
		n = base.I64_extend_i32_u(int32(uint32(l)>>(uint(G)%32))) | -541165879296
		goto c
	}
	if F != 4 {
		n = -523986010112
		goto c
	}
	n = base.I64_extend_i32_u(l&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	H = 8443808
	i = 0
	al = m.G0
	b = al - 48
	m.G0 = b
	m.StepsLeft = c - 1
	am = Fn1018(m, H)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	I = Fn5980(m, l0, H, am, i)
	a = m.M
	c = m.StepsLeft
	J = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	if I != 0 {
		goto o
	}
	T = K
	U = J
	V = i
p:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	m.G0 = b + 48
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	W = 0
	if V == W {
		X = W
		goto l
	}
	goto k
n:
	n = base.I64_extend_i32_u(l) | -489626271744
	goto c
o:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	u = b + 32
	m.StepsLeft = c - 1
	N = Fn5436(m, l0, 8637760, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	if N == L {
		k = i
		goto a
	}
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL | -489626271744
	O = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	v = b + 16
	P = b + 40
	m.StepsLeft = c - 1
	aq = Fn5491(m, l0, v, 8523187, P)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if aq == 0 {
		k = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM | -498216206336
	m.StepsLeft = c - 1
	au = Fn5491(m, l0, v, 8428180, P)
	a = m.M
	c = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if au == 0 {
		k = i
		goto a
	}
	m.StepsLeft = c - 1
	ax = Fn5491(m, l0, v, 8536946, d+8)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		k = i
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(ay)+748))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	az = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if Q == az {
		goto q
	}
	R = Q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aC+R<<2))) = aD
	S = 1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aE + S
	k = S
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = aI
	U = aH
	V = k
	goto p
s:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	k = i
	goto a
q:
	m.StepsLeft = c - 1
	aA = Fn1539(m, j+16)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = aB
	goto r
}
func Fn6692(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, n, c, d, N, O, P, Q, R, S, T, U, V, e, o, p int32
	var q, W, r, s, i, t, j, u, k, v, X, Y, Z, w, x, y int32
	var f, h, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, z, A int32
	var B, C, D, am, an, ao, ap, aq, ar, E, g, as, F, G, H, at int32
	var au, av, aw, ax, I, l, ay, az, aA, aB, aC, aD, J int32
	var K int64
	_, _, _, _, _, _, _, _, _, _, _ = P, S, V, Z, ac, af, ai, al, ap, av, aB
	L = m.G0
	n = 16
	c = L - n
	m.G0 = c
	K = *(*int64)(unsafe.Add(a, uint32(l1+n)))
	if K&-4294967296 == -523986010112 {
	} else {
		d = base.I32_wrap_i64(K)
		if d == 0 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(l0)))
			O = *(*int32)(unsafe.Add(a, uint32(N)+12))
			m.StepsLeft = b - 1
			P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8539186)
			a = m.M
			b = m.StepsLeft
			Q = *(*int32)(unsafe.Add(a, uint32(l0)))
			R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
			m.StepsLeft = b - 1
			S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8538479)
			a = m.M
			b = m.StepsLeft
			T = *(*int32)(unsafe.Add(a, uint32(l0)))
			U = *(*int32)(unsafe.Add(a, uint32(T)+20))
			m.StepsLeft = b - 1
			V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+16, 8538701)
			a = m.M
			b = m.StepsLeft
			e = d + 40
			o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+36)))
			if o == 0 {
			} else {
				p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
				if p&1 != 0 {
					q = 20
				} else {
					q = 24
				}
				W = *(*int32)(unsafe.Add(a, uint32(d+q)))
				r = 2
				s = W << (uint(r) % 32)
				i = s + e + p<<26>>31&s
				t = o << (uint(r) % 32)
				j = t - 4
				u = 12
				if j&u != u {
					k = i
					v = (int32(uint32(j)>>2) + 1) & 3
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						X = *(*int32)(unsafe.Add(a, uint32(l0)))
						Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
						m.StepsLeft = b - 1
						Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, 8508496)
						a = m.M
						b = m.StepsLeft
						w = k + 4
						x = v - 1
						if x != 0 {
							k = w
							v = x
							continue
						}
						break
						break
					}
					y = w
				} else {
					y = i
				}
				if uint32(j) < 12 {
				} else {
					f = y
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						h = 8508496
						aa = *(*int32)(unsafe.Add(a, uint32(l0)))
						ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
						m.StepsLeft = b - 1
						ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, h)
						a = m.M
						b = m.StepsLeft
						ad = *(*int32)(unsafe.Add(a, uint32(l0)))
						ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
						m.StepsLeft = b - 1
						af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+4, h)
						a = m.M
						b = m.StepsLeft
						ag = *(*int32)(unsafe.Add(a, uint32(l0)))
						ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
						m.StepsLeft = b - 1
						ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+8, h)
						a = m.M
						b = m.StepsLeft
						aj = *(*int32)(unsafe.Add(a, uint32(l0)))
						ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
						m.StepsLeft = b - 1
						al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+12, h)
						a = m.M
						b = m.StepsLeft
						z = f + 16
						if z != i+t {
							f = z
							continue
						}
						break
						break
					}
				}
			}
			A = *(*int32)(unsafe.Add(a, uint32(d)+20))
			if A == 0 {
			} else {
				B = A << 2
				C = 4
				D = B - C
				if D&C == 0 {
					am = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = am & -2
					an = *(*int32)(unsafe.Add(a, uint32(l0)))
					ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
					m.StepsLeft = b - 1
					ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8493375)
					a = m.M
					b = m.StepsLeft
					aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
					ar = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(e))) = aq | ar&1
					E = d + 44
				} else {
					E = e
				}
				if D == 0 {
				} else {
					g = E
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						as = *(*int32)(unsafe.Add(a, uint32(g)))
						F = -2
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = as & F
						G = c + 12
						H = 8493375
						at = *(*int32)(unsafe.Add(a, uint32(l0)))
						au = *(*int32)(unsafe.Add(a, uint32(at)+24))
						m.StepsLeft = b - 1
						av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l0, G, H)
						a = m.M
						b = m.StepsLeft
						aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
						ax = *(*int32)(unsafe.Add(a, uint32(g)))
						I = 1
						*(*int32)(unsafe.Add(a, uint32(g))) = aw | ax&I
						l = g + 4
						ay = *(*int32)(unsafe.Add(a, uint32(l)))
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay & F
						az = *(*int32)(unsafe.Add(a, uint32(l0)))
						aA = *(*int32)(unsafe.Add(a, uint32(az)+24))
						m.StepsLeft = b - 1
						aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l0, G, H)
						a = m.M
						b = m.StepsLeft
						aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
						aD = *(*int32)(unsafe.Add(a, uint32(l)))
						*(*int32)(unsafe.Add(a, uint32(l))) = aC | aD&I
						J = g + 8
						if J != B+e {
							g = J
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var h, b, f, y, g, af, z, A, i, p, ag, ah, ai, B, q, aj int32
	var ak, al, C, D, E, j, r, am, an, ao, F, G, s, ap, aq, ar int32
	var t, as, at, au, H, I, d, e, J, u, K, L, k, v, N, O int32
	var P, Q, av, R, S, T, w, U, x, V, aw, W, X, ax, Y, Z int32
	var ay, aa, ab, az, ac, ad, ae, l, n, o int32
	_ = af
	if l2 == l3 {
		goto d
	}
	h = l1
	b = l2
	f = l0
	y = 0
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if g == -128 {
		n = h
		o = f
		goto b
	}
	af = base.B2i32(g < 0)
	if g < 0 {
		goto f
	}
	z = 15
g:
	A = y + z&g
	if l5-l4 < A {
		n = h
		o = f
		goto b
	}
	if g < 0 {
		goto h
	}
	i = int32(uint32(g&240) >> 4)
i:
	switch i {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
		d = h
		e = f
	}
a:
	J = 1
	u = b + J
	if J<<(uint(i)%32)&482 != 0 {
		l = u
		goto c
	}
	K = 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i<<(uint(K)%32))+uint32(_consts[85]))))
	k = base.I32_extend8_s(L)
	if L&K != 0 {
		goto o
	}
	w = u
	U = k
p:
	if uint32(k-1) < 3 {
		l = w
		goto c
	}
	x = w
	V = U
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if aw < 0 {
		goto r
	}
	W = 1
s:
	X = x + W
	ax = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if ax < 0 {
		goto t
	}
	Y = 1
u:
	Z = X + Y
	ay = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if ay < 0 {
		goto v
	}
	aa = 1
w:
	ab = Z + aa
	az = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if az < 0 {
		goto x
	}
	ac = 1
y:
	ad = ab + ac
	ae = V - 4
	if ae != 0 {
		x = ad
		V = ae
		goto q
	}
	l = ad
c:
	if l != l3 {
		h = d
		b = l
		f = e
		y = A
		goto e
	}
	n = d
	o = e
b:
	if l6 != 0 {
		goto z
	}
A:
	m.StepsLeft = c
	return o
d:
	n = l1
	o = l0
	goto b
f:
	z = 127
	goto g
j:
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if t < 0 {
		goto B
	}
	H = t
C:
	I = 1073741824
	d = h + (H ^ I) - I
	e = f
	goto a
l:
	G = f + 1
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= s {
		d = s
		e = G
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	d = ap | (aq<<16 | s&127<<24 | ar<<8)
	e = G
	goto a
k:
	F = 1
	d = F
	e = f + F
	goto a
n:
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if q < 0 {
		goto D
	}
	C = q
	D = 1
E:
	E = l0 + C
	j = b + 1 + D
	r = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= r {
		d = r
		e = E
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	d = am | (an<<16 | r&127<<24 | ao<<8)
	e = E
	goto a
m:
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if p < 0 {
		goto F
	}
	B = p
G:
	d = 1
	e = B + l0
	goto a
h:
	i = 8
	goto i
F:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	B = ag | (ah<<16 | p&127<<24 | ai<<8)
	goto G
D:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	C = aj | (ak<<16 | q&127<<24 | al<<8)
	D = 4
	goto E
B:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	H = as | (at<<16 | t&127<<24 | au<<8)
	goto C
o:
	v = u
	N = k
	O = k & 3
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 1
	Q = N - P
	av = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if av < 0 {
		goto I
	}
	R = P
J:
	S = v + R
	T = O - 1
	if T != 0 {
		v = S
		N = Q
		O = T
		goto H
	}
	w = S
	U = Q
	goto p
I:
	R = 4
	goto J
r:
	W = 4
	goto s
t:
	Y = 4
	goto u
v:
	aa = 4
	goto w
x:
	ac = 4
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l6))) = n
	goto A
}
func Fn7065(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, t, u, J, d, v, K, L, n, w, x, N, y, z int32
	var O, o, A, f, e, p, B, q, C, P, D, Q, R, r, s, E int32
	var S, F, G, T, i, U, H int32
	var g, I, j, h int64
	_, _, _ = K, L, R
	m.StepsLeft = c - 1
	b = Fn1061(m, 360)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = 1
	K = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l1)+4)), base.Ui32(v)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 112
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 309237645312
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 80
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 12
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(d)
	I = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(d)
	j = -1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	L = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b))), base.Ui32(v)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	if n == d {
		f = b
		goto b
	}
	w = l0 + 4
	x = 1
	N = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(x)))
	if N != x {
		o = w
		goto c
	}
	y = n
	z = w
f:
	m.StepsLeft = c - 1
	O = Fn7071(m, y)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	o = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		f = A
		goto b
	}
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c
	return H
b:
	m.StepsLeft = c - 1
	e = Fn1061(m, 56)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto g
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 27
	D = 4
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	Q = 0
	R = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(int32(1))))
	r = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	s = f + 32
	if r == Q {
		i = s
		goto a
	}
	E = 1
	S = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(E)))
	if S != E {
		i = s
		goto a
	}
	F = r
	G = s
h:
	m.StepsLeft = c - 1
	T = Fn7358(m, F)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	i = G
a:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	H = base.B2i32(U != 0)
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	if k == l {
		H = l
		goto d
	}
	t = l0 + 4
	u = 1
	J = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(u)))
	if J == u {
		y = k
		z = t
		goto f
	}
	o = t
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+32))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	q = f + 32
	if p == B {
		i = q
		goto a
	}
	C = 1
	P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(C)))
	if P == C {
		F = p
		G = q
		goto h
	}
	i = q
	goto a
}
func Fn7085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, i, L int32
	var N, f, c int32
	var O, P, Q, R, S, T, U, V, W, g, h, X, Y int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == b {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	O = base.I64_extend_i32_u(j & 127)
	l = base.I32_extend8_s(j)
	if 0 <= l {
		goto d
	}
	if e == k {
		c = d
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	P = base.I64_extend_i32_u(n&127)<<7 | O
	p = base.I32_extend8_s(n)
	if 0 <= p {
		goto e
	}
	if o == e {
		c = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	Q = base.I64_extend_i32_u(q&127)<<14 | P
	s = base.I32_extend8_s(q)
	if 0 <= s {
		goto f
	}
	if r == e {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	u = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	R = base.I64_extend_i32_u(t&127)<<21 | Q
	v = base.I32_extend8_s(t)
	if 0 <= v {
		goto g
	}
	if u == e {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	x = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	S = base.I64_extend_i32_u(w&127)<<28 | R
	y = base.I32_extend8_s(w)
	if 0 <= y {
		goto h
	}
	if x == e {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	A = b + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	T = base.I64_extend_i32_u(z&127)<<35 | S
	B = base.I32_extend8_s(z)
	if 0 <= B {
		goto i
	}
	if A == e {
		c = d
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	D = b + 7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	U = base.I64_extend_i32_u(C&127)<<42 | T
	E = base.I32_extend8_s(C)
	if 0 <= E {
		goto j
	}
	if D == e {
		c = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	G = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	V = base.I64_extend_i32_u(F&127)<<49 | U
	H = base.I32_extend8_s(F)
	if 0 <= H {
		goto k
	}
	if G == e {
		c = d
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	J = b + 9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	W = base.I64_extend_i32_u(I&127)<<56 | V
	K = base.I32_extend8_s(I)
	if 0 <= K {
		goto l
	}
	if J == e {
		c = d
		goto a
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 10
	if i < 0 {
		c = d
		goto a
	}
	L = i & 255
	N = 126
	if L&N != (0-L&1)&N {
		c = d
		goto a
	}
	Y = base.I64_extend_i32_u(i)&255<<63 | W
m:
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
	c = 1
a:
	return c
c:
	return 0
b:
	if 64 <= uint32(f) {
		goto n
	}
	X = 0
o:
	Y = X | g
	goto m
d:
	f = l
	g = O
	h = 7
	goto b
e:
	f = p
	g = P
	h = 14
	goto b
f:
	f = s
	g = Q
	h = 21
	goto b
g:
	f = v
	g = R
	h = 28
	goto b
h:
	f = y
	g = S
	h = 35
	goto b
i:
	f = B
	g = T
	h = 42
	goto b
j:
	f = E
	g = U
	h = 49
	goto b
k:
	f = H
	g = V
	h = 56
	goto b
l:
	f = K
	g = W
	h = 63
	goto b
n:
	X = int64(-1) << (uint(h) % 64)
	goto o
}
func Fn7134(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, i, Y, aZ, a0, a1, a2, k, e, Z, aa, a3, a4, a5, l, y int32
	var a6, ab, a7, a8, a9, ba, bb, bc, bd, be, ac, d, ad, z, A, B int32
	var bf, bg, bh, n, C, bi, c, ae, af, ag, j, D, ah, ai, aj, s int32
	var ak, al, E, bj, am, an, ao, F, G, H, ap, aq, ar, bk, I, o int32
	var J, as, t, at, au, K, bl, bm, av, aw, bn, bo, ax, bp, bq, br int32
	var ay, bs, bt, g, az, bu, bv, bw, bx, by, L, aA, bz, bA, bB, N int32
	var bC, bD, bE, h, O, bF, aB, p, bG, bH, f, bI, q, aC, P, aD int32
	var u, aE, aF, aG, aH, Q, aI, aJ, aK, bJ, aL, aM, aN, aO, aP, R int32
	var S, T, aQ, bK, aR, aS, aT, U, V, aU, bL, bM, aV, aW, bN, bO int32
	var v, bP int32
	var bQ, bR, bS, aX, bT, bU, bV, W, X, bW, bX, w, x, bY, r int64
	var bZ float32
	var b0 float64
	_, _, _ = bt, bC, bP
	aY = m.G0
	i = aY - 16
	m.G0 = i
	if uint64(l2&510) < 238 {
		goto n
	}
	Y = int32(uint32(base.I32_wrap_i64(l2)) >> 1)
o:
	switch Y&255 - 111 {
	case 0:
		goto p
	default:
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
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e == 0 {
		goto b
	}
	Z = 1
	switch e&(e<<(uint(Z)%32)^-1)&3 - Z {
	case 0:
		goto b
	default:
	case 2:
		goto e
	}
	aa = e & -1048576
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	if a5 == 0 {
		goto b
	}
	l = e & -4
	y = l & -1048576
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y|int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(a6)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+32))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if a7 == 1 {
		goto x
	}
y:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, bc, l, be)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	if k == 0 {
		goto f
	}
	ac = 1
	switch k&(k<<(uint(ac)%32)^-1)&3 - ac {
	case 0:
		goto f
	default:
	case 2:
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if d == 0 {
		goto f
	}
	ad = 0
	z = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if z == ad {
		B = ad
		goto g
	}
	A = 1
	switch z&(z<<(uint(A)%32)^-1)&3 - A {
	case 0:
		goto z
	default:
		B = A
	case 2:
		goto A
	}
g:
	if B != 0 {
		goto B
	}
C:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bg != 1 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if bh != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = l3
	bp = *(*int32)(unsafe.Add(a, uint32(d)+212))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(bp) < uint32(bq) {
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if br == 0 {
		goto F
	}
G:
	g = *(*int32)(unsafe.Add(a, uint32(d)+256))
	az = *(*int32)(unsafe.Add(a, uint32(g)+144))
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+968))
	if bv == 3 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if bw != 99 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	L = by - 1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aA) <= uint32(L) {
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+L<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 27
	*(*int32)(unsafe.Add(a, uint32(g))) = bA - -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	N = *(*int32)(unsafe.Add(a, uint32(bB)+68))
	bC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N)+1260)), base.Ui32(int32(1))))
	bD = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N)+1276)), uint32(bD))
	m.StepsLeft = b - 1
	Fn7353(m, N)
	a = m.M
	b = m.StepsLeft
d:
	goto a
s:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bS
	goto a
t:
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l3))) = b0
	goto a
u:
	bZ = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	*(*float32)(unsafe.Add(a, uint32(l3))) = bZ
	goto a
v:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bQ
	goto a
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a1
	goto a
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(a0)
	goto a
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aZ)
	goto a
n:
	Y = 111
	goto o
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba+172)))
	if a9 != bb {
		goto b
	}
	goto y
f:
	if e == 0 {
		goto a
	}
	aB = 1
	switch e&(e<<(uint(aB)%32)^-1)&3 - aB {
	case 0:
		goto a
	default:
	case 2:
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if bG != 1 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)+228))
	if l3 == bH {
		goto I
	}
	f = p + 200
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bI == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = -2
	P = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aD = P * -480352335
	if uint32(aD) <= 1 {
		goto J
	}
	u = aD & aC
K:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aF = int32(uint32(u) >> (uint(aE) % 32))
	aG = aF << 2
	aH = q + aG
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if Q == 0 {
		goto c
	}
	aI = 32 - aE
	if q != 0 {
		goto L
	}
	aJ = 0
M:
	aK = q + aJ<<2
	if u == Q&-2 {
		goto N
	}
O:
	aL = -1
	aM = int32(int64(aL<<(uint(aI)%32)) ^ int64(aL))
	aN = aM & (aF + 1)
	aO = q + aN<<2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 0 {
		goto c
	}
	R = 2
	S = aP
	T = aN
	aQ = aO
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == S&-2 {
		goto Q
	}
R:
	aR = (R + T) & aM
	aS = q + aR<<2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		R = R + 1
		S = aT
		T = aR
		aQ = aS
		goto P
	}
c:
	goto a
z:
	B = 0
	goto g
A:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bf = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if bf != 0 {
		goto a
	}
	goto C
S:
	bE = m.G0
	h = bE - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8579281
	O = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, O, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	bF = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn973(m, bF, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = O
	base.Wasm_trap_unreachable()
	for {
	}
D:
	n = d + 200
	C = d + 228
	bi = m.G0
	c = bi - 32
	m.G0 = c
	ae = -2
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = af * -480352335
	if uint32(ag) <= 1 {
		goto T
	}
	j = ag & ae
U:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D == 0 {
		goto V
	}
	aX = *(*int64)(unsafe.Add(a, uint32(n)))
	ah = base.I32_wrap_i64(aX) & 255
	ai = int32(uint32(j) >> (uint(ah) % 32))
	aj = 2
	s = D + ai<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	ak = 32 - ah
	al = s + int32(1)<<(uint(ak)%32)<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E == 0 {
		goto W
	}
	if E&-2 != j {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if bj != af {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	r = bU
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if base.I32_wrap_i64(r) == 0 {
		goto j
	}
	aw = 1
	bn = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>32)))))
	if uint32(aw) < uint32(bn) {
		ax = aw
		goto X
	}
j:
	m.StepsLeft = b - 1
	bo = Fn1536(m, n, c+8, C)
	a = m.M
	b = m.StepsLeft
	ax = bo
X:
	m.G0 = c + 32
	if ax == 0 {
		goto S
	}
	goto E
T:
	j = ae
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto j
W:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	r = bT
	goto i
h:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(am)
	an = -1
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ao = s
	F = E
	G = 1
	H = D
	ap = am
	aq = ai
	W = aX
	X = bV
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = c + 8
	if ap != 0 {
		I = ar
		o = H
		w = W
		x = X
		J = 1
		goto k
	}
	if F == 1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = F | 1
	bX = *(*int64)(unsafe.Add(a, uint32(n)))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = c + 24
	o = bk
	w = bX
	x = X
	J = 0
k:
	as = (G + aq) & int32(int64(an<<(uint(ak)%32))^int64(an))
	t = o + as<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if o != 0 {
		goto aa
	}
	at = 0
ab:
	au = t + at<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 0 {
		goto ac
	}
	av = I
ad:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	bY = *(*int64)(unsafe.Add(a, uint32(av)))
	r = bY
	goto i
Z:
	bW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = ar
	o = H
	w = W
	x = bW
	J = 1
	goto k
aa:
	at = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto ab
l:
	ao = t
	F = K
	G = G + 1
	H = o
	ap = J
	aq = as
	W = w
	X = x
	goto Y
ac:
	if K&-2 != j {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if bl != bm {
		goto l
	}
	av = c + 24
	goto ad
F:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(ay)
	bs = *(*int32)(unsafe.Add(a, uint32(d)+252))
	bt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bs)+2284)), base.Ui32(ay)))
	goto G
H:
	m.StepsLeft = b - 1
	Fn10874(m, L, aA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(p)+228)) = 0
	goto a
J:
	u = aC
	goto K
L:
	aJ = int32(1) << (uint(aI) % 32)
	goto M
m:
	if uint32(U) < 2 {
		goto c
	}
	if U&1 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
af:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = 1
	aW = bM - aV
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aW
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bO != 0 {
		goto ag
	}
	v = 0
ah:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(aW)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bP = Fn1135(m, f, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(aG+aK)))
	if bJ == P {
		U = Q
		V = aH
		goto m
	}
	goto O
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(aK+T<<2)))
	if bK == P {
		U = S
		V = aQ
		goto m
	}
	goto R
ae:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aU
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bL + aU
	goto af
ag:
	v = aV << (uint(32-bN) % 32)
	goto ah
}
func Fn7135(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, e, H, o, I, h, p, J, q, f, r, K, L, N int32
	var O, s, P, Q, R, S, t, i, u, v, T, U, w, V, x, j int32
	var W, X, Y, y, Z, aa, k, z, ab, l, ac, ad, d, g, A, ae int32
	var af, ag, ah, B, ai, aj, ak, al, C, n, D, E int32
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if H == 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if o != 0 {
		goto e
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w)+15)))
	if V == 2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(e)+48))
	h = I
	p = o << 2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	q = l1 + J
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
		goto b
	}
	r = 1
	switch f&(f<<(uint(r)%32)^-1)&3 - r {
	case 0:
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8524578)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N != 0 {
		goto k
	}
	s = 0
l:
	i = s
m:
	if f == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
b:
	u = 4
	v = p - u
	if v != 0 {
		h = h + u
		p = v
		goto h
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f & -4
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8524578)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != 0 {
		goto n
	}
	t = 0
o:
	i = t
	goto m
j:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = O
	goto l
n:
	t = S | 2
	goto o
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
p:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+48))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l0, j, 8536510)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Z
	z = y << 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	l = aa + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ac != 0 {
		goto r
	}
s:
	D = 4
	E = z - D
	if E != 0 {
		k = k + D
		z = E
		goto q
	}
	goto a
t:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8586601
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if x == -1 {
		goto t
	}
	j = l1 + x
	goto p
r:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		goto c
	}
	A = 1
	switch g&(g<<(uint(A)%32)^-1)&3 - A {
	case 0:
		goto c
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8524578)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag != 0 {
		goto w
	}
	B = 0
x:
	n = B
y:
	if g == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n
c:
	m.G0 = d + 16
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g & -4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8524578)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ak != 0 {
		goto z
	}
	C = 0
A:
	n = C
	goto y
v:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
w:
	B = ah
	goto x
z:
	C = al | 2
	goto A
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, n, aN, aO, aP, Q, R, aQ, c, aR, y, aS, d, aT, aU, aV int32
	var aW, z, h, o, aX, S, T, aY, U, V, aZ, W, X, i, A, u int32
	var a0, a1, p, Y, Z, aa, q, B, ab, ac, ad, ae, af, ag, a2, C int32
	var ah, a3, a4, v, a5, ai, a6, aj, a7, a8, a9, D, ba, j, ak, bb int32
	var al, E, am, bc, an, F, ao, w, bd, ap, aq, ar, as, be, e, bf int32
	var bg, bh, at, au, av, bi, bj, bk, G, aw, bl, f, bm, ax, ay, r int32
	var bn, H, k, I, bo, bp, az, aA, bq, br, bs, bt, bu, bv, J, K int32
	var bw, aB, aC, aD, aE, bx, s, by, bz, L, aF, bA, g, bB, aG, aH int32
	var t, bC, N, l, O, bD, bE, aI, aJ, bF, bG, bH, bI, bJ, bK, P int32
	var x int32
	var aK, aL int64
	_, _, _, _, _ = a3, a4, a7, a8, a9
	aM = m.G0
	n = aM - 16
	m.G0 = n
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+340))
	Q = l0 + aP + l2*36
	R = *(*int32)(unsafe.Add(a, uint32(Q)+176))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+15)))
	if aQ == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8586601
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = n + 16
	m.StepsLeft = b
	return x
b:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz == 0 {
		x = s
		goto a
	}
	L = n + 12
	aF = 0
	bA = m.G0
	g = bA - 16
	m.G0 = g
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if 1 < bC {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = N + 1
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1304)))
	if bD != 0 {
		P = N
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+1100))
	if bE == 4 {
		P = N
		goto h
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l + aJ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+88))
	m.StepsLeft = b - 1
	Fn5501(m, bG, l, g+aJ)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(t)+160))
	P = bK - aI
h:
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = P
g:
	m.G0 = g + 16
	x = s
	goto a
i:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = bw - aB
	if aC != 0 {
		goto p
	}
q:
	if y != 0 {
		goto r
	}
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aD == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+aD))) = K
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bx = *(*int32)(unsafe.Add(a, uint32(aE)+796))
	if bx == 0 {
		s = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+248)) = d
	s = d
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8586601
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = Q + 176
	aR = *(*int32)(unsafe.Add(a, uint32(R)+80))
	if aR != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	m.StepsLeft = b - 1
	e = Fn3396(m, l1, be)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto v
	}
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(e))) = aL
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bf))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = bh - at
	if au != 0 {
		goto w
	}
x:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(av)+796))
	if bi == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(av)+248)) = e
j:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+796))
	if bk == 0 {
		x = e
		goto a
	}
	G = n + 8
	aw = 0
	bl = m.G0
	f = bl - 16
	m.G0 = f
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+248))
	*(*int32)(unsafe.Add(a, uint32(ax)+248)) = aw
	if ay == aw {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+1100))
	if 1 < bn {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+160))
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = H + 1
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+84))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1304)))
	if bo != 0 {
		J = H
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if bp == 4 {
		J = H
		goto l
	}
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(az)
	aA = 12
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k + aA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(k)+88))
	m.StepsLeft = b - 1
	Fn5501(m, br, k, f+aA)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(r)+160))
	J = bv - az
l:
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = J
k:
	m.G0 = f + 16
	x = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	m.StepsLeft = b - 1
	d = Fn3396(m, l1, aS)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto y
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aT))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	z = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	h = (y + 7) & -8
	if base.B2i32(z == aU)|base.B2i32(256 < uint32(h)) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = S + h
	if uint32(aX) < uint32(T) {
		goto z
	}
	W = S
	X = T
A:
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	K = W
	goto i
y:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
c:
	i = aW + 996
	A = 0
	u = base.B2i32(z != A)
	if 1044481 <= uint32(h) {
		goto B
	}
	if uint32(h) <= 4080 {
		goto C
	}
	p = (h + 4095) & 2093056
	Y = 28 - base.I32_clz(p-1)
	m.StepsLeft = b - 1
	Z = Fn3409(m, i, p, Y, 16, u)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto D
	}
	q = Z
E:
	B = q & -1048576
	ab = int32(uint32(q)>>15) & 28
	ac = B | ab
	ad = 1
	ae = 12
	af = int32(uint32(q) >> (uint(ae) % 32))
	ag = ad << (uint(af) % 32)
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	*(*int32)(unsafe.Add(a, uint32(ac)+52)) = int32(int64(ag) | int64(a2))
	C = af&255 + int32(uint32(p)>>(uint(ae)%32)) - ad
	ah = int32(uint32(C) >> 5)
	if uint32(C) < 256 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn10874(m, ah, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	aY = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if aY != 99 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	V = U + h
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aZ) < uint32(V) {
		goto c
	}
	W = U
	X = V
	goto A
d:
	if w != 0 {
		K = w
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = bd - ap
	if aq != 0 {
		goto G
	}
H:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ar == -1 {
		goto t
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d+ar))) = as
	s = as
	goto b
B:
	m.StepsLeft = b - 1
	a0 = Fn3407(m, i, h, u, 0)
	a = m.M
	b = m.StepsLeft
	w = a0
	goto d
C:
	m.StepsLeft = b - 1
	a1 = Fn3408(m, i, h, u, 0)
	a = m.M
	b = m.StepsLeft
	w = a1
	goto d
m:
	w = ao
	goto d
D:
	m.StepsLeft = b - 1
	aa = Fn3410(m, i, p, Y, u)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		ao = A
		goto m
	}
	q = aa
	goto E
e:
	ao = q
	goto m
F:
	a3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B+ah<<2)+84)), base.Ui32(int32(1)<<(uint(C)%32))))
	if z != A {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = 48
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+48))))
	a9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aj)+48)), base.Ui32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+136))
	if ba != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+60))
	al = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if al == -1 {
		goto J
	}
	E = al
K:
	if uint32(E) <= uint32(ak) {
		goto L
	}
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+72))))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+84))
	an = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if an == -1 {
		goto M
	}
	F = an
N:
	if uint32(am) < uint32(F) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3485(m, D, j, 29, am, F)
	a = m.M
	b = m.StepsLeft
f:
	goto e
I:
	a4 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B+ab)+116)), base.Ui32(ag)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	ai = a5 + p
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86]))) = ai
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	if uint32(ai) <= uint32(a6<<3) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3683(m, v+4992)
	a = m.M
	b = m.StepsLeft
	goto e
J:
	E = bb
	goto K
L:
	m.StepsLeft = b - 1
	Fn3485(m, D, j, 5, ak, E)
	a = m.M
	b = m.StepsLeft
	goto e
M:
	F = bc
	goto N
G:
	base.MemoryFill(m, d+ap, int32(0), aq)
	goto H
v:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto j
w:
	base.MemoryFill(m, e+at, int32(0), au)
	goto x
p:
	base.MemoryFill(m, d+aB, int32(0), aC)
	goto q
r:
	base.MemoryFill(m, K, int32(0), y)
	goto s
}
func Fn7212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, V, e, h, W, f, l, X, z, A, r, Y, B, C, Z int32
	var D, E, s, aa, F, G, t, n, H, u, ab, I, ac, J, i, K int32
	var ad, ae, af, ag, L, N, ah, ai, aj, ak, al, am, an, ao, ap, d int32
	var aq, g, O, v, w, x, ar, as, at, j, o, au, av, aw, ax, P int32
	var ay, az, p, Q, R, aA, y int64
	var S, aB, q, T, k float64
	U = m.G0
	b = U - 48
	m.G0 = b
	m.StepsLeft = c - 1
	V = Fn1018(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	e = Fn6707(m, l0, l2, V, b+32)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h&512 == 0 {
		u = e
		goto d
	}
	if h&2048 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h&64 != 0 {
		goto l
	}
	f = W
m:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h&1024 != 0 {
		goto n
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	D = (Z + 208) & 255
	if uint32(l) < 2 {
		n = D
		goto b
	}
	E = D
	s = f + 2
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	F = E*10 + (aa+208)&255
	G = s + 2
	if uint32(G) < uint32(f+l<<1) {
		E = F
		s = G
		goto o
	}
	t = F
p:
	if t < 0 {
		u = e
		goto d
	}
	n = t
b:
	H = 1
	u = n<<(uint(H)%32) | H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	I = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b
	J = b + 40
	i = b + 8
	K = b + 28
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if L != 0 {
		goto q
	}
r:
	m.StepsLeft = c - 1
	ah = Fn6978(m, l0, l1, J, K, i)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if ah != 0 {
		goto e
	}
	o = 0
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	P = o
s:
	m.G0 = b + 48
	m.StepsLeft = c
	return P
j:
	P = 0
	goto s
k:
	n = int32(uint32(h) >> 16)
	goto b
l:
	f = e + 8
	goto m
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = (X - 48) & 255
	if uint32(l) < 2 {
		n = z
		goto b
	}
	A = z
	r = f + 1
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	B = A*10 + (Y-48)&255
	C = r + 1
	if uint32(C) < uint32(f+l) {
		A = B
		r = C
		goto t
	}
	t = B
	goto p
e:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	if az<<32 == -523986010112 {
		goto u
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(ao)
	ap = m.G0
	d = ap - 48
	m.G0 = d
	switch l5 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = c - 1
	ak = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, J, K, i)
	a = m.M
	c = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if ak != 0 {
		goto e
	}
	o = 0
	goto c
q:
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N != 0 {
		goto x
	}
	goto r
u:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(an)
	o = 1
	goto c
y:
	o = j
	goto c
a:
	m.G0 = d + 48
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(l7))) = base.I64_trunc_sat_f64_u(k) & 4294967295
	j = 1
	goto a
w:
	m.StepsLeft = c - 1
	g = Fn5385(m, l0, i)
	a = m.M
	c = m.StepsLeft
	O = 32
	v = l0 + O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d + O
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	if g == 0 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 2 < uint32(x) {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ar&8 != 0 {
		goto f
	}
	if x == 0 {
		y = 0
		goto g
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if x != 2 {
		y = R
		goto g
	}
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	y = aA<<32 | R
g:
	*(*int64)(unsafe.Add(a, uint32(l7))) = y
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	j = 1
	goto a
v:
	p = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(p) <= 18446743536838639615 {
		goto B
	}
	m.StepsLeft = c - 1
	aq = Fn1672(m, l0, i, d+32)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		goto C
	}
	aB = *(*float64)(unsafe.Add(a, uint32(d)+32))
	q = aB
D:
	Q = base.I64_reinterpret_f64(q)
	if Q == int64(-9223372036854775807-1) {
		k = float64(0)
		goto h
	}
	if 9218868437227405311 < uint64(Q&9223372036854775807) {
		goto i
	}
	T = float64(0)
	if base.F64_eq(q, T) != 0 {
		k = T
		goto h
	}
	k = base.F64_add(base.F64_trunc(q), float64(0))
h:
	if base.F64_lt(k, float64(0)) != 0 {
		goto i
	}
	if base.F64_gt(k, float64(4.294967295e+09)) == 0 {
		goto z
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = c - 1
	Fn1071(m, l0, 382, d)
	a = m.M
	c = m.StepsLeft
C:
	j = 0
	goto a
B:
	if uint64(p) < 18446743528248705024 {
		goto E
	}
	S = base.F64_convert_i32_s(base.I32_wrap_i64(p))
F:
	q = S
	goto D
E:
	S = base.F64_reinterpret_i64(p)
	goto F
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	j = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	m.StepsLeft = c - 1
	Fn1071(m, l0, 382, d+16)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	j = 0
	goto a
}
func Fn7330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ag uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, ah, e, ai, h, r, E, F, aj, i, j, ak, G, al, H int32
	var am, s, an, ao, ap, aq, ar, as, at, au, g, k, av, I, aw, ax int32
	var J, t, ay, K, f, l, az, L, N, d, aA, u, n, O, aB, P int32
	var Q, o, aC, R, S, T, U, v, w, x, V, y, aD, z, p, aE int32
	var A, B, aF, W, X, aG, aH, Y, aI, aJ, Z, aK, aL, aM, aN, C int32
	var aO, aP, aa, aQ, aR, ab, ac, aS, aT, ad, aU, aV, ae, aW, aX, aY int32
	var aZ, D, a0, a1, af, a2 int32
	var a3, a4 int64
	_, _, _, _, _ = aE, aO, aQ, a0, a2
	q = m.G0
	c = q + -64
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e != 0 {
		goto f
	}
	h = 0
g:
	r = e + h<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	E = r + h<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = l0 + 16
	if e == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aj) {
		goto c
	}
	i = e + 4
	j = h<<2 + e + 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) <= uint32(j) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ak) < 2 {
		i = i + 4
		j = j + 8
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a4
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(G)
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(al)
	m.StepsLeft = b - 1
	Fn7331(m, q+-56)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if H != am {
		goto j
	}
k:
	if l2 != 0 {
		goto l
	}
	d = 0
m:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aA != 0 {
		goto n
	}
o:
	if l2 != 0 {
		goto p
	}
q:
	m.G0 = c - -64
	m.StepsLeft = b
	return ah
f:
	h = int32(1) << (uint(32-ai) % 32)
	goto g
j:
	s = H
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ao)
	if an == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l1, s+4, 8487296)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(au)
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if at != 0 {
		t = g
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if av&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
u:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+20))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ax - J
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(J)
	t = g
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f = ay + 8
	l = t + 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) <= uint32(f) {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(az) < 2 {
		f = f + 8
		l = l + 4
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f != K {
		s = f
		goto r
	}
	goto k
s:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	t = aq
	goto d
t:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	aw = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aw + I
	goto u
x:
	aR = m.G1
	ab = 40
	*(*int32)(unsafe.Add(a, uint32(aR+ab))) = B
	ac = 8530192
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS+ab)))
	m.StepsLeft = b - 1
	ad = Fn927(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, _consts[38]))
	if aU < 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aV = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ae = aV
z:
	aW = *(*int32)(unsafe.Add(a, _consts[39]))
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if aY == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aZ = Fn1018(m, ac)
	a = m.M
	b = m.StepsLeft
	D = 25925896
	m.StepsLeft = b - 1
	a0 = Fn985(m, ac, aZ, 1, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, D)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	a1 = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	af = 25925896
	m.StepsLeft = b - 1
	a2 = Fn985(m, ad, a1, 1, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = aX
	*(*int32)(unsafe.Add(a, _consts[39])) = aW
	if base.B2i32(ae == 0) == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aF = m.G1
	W = 40
	*(*int32)(unsafe.Add(a, uint32(aF+W))) = N
	X = 8530256
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+W)))
	m.StepsLeft = b - 1
	Y = Fn927(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, _consts[38]))
	if aI < 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Z = aJ
F:
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	aL = *(*int32)(unsafe.Add(a, _consts[40]))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aM == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aN = Fn1018(m, X)
	a = m.M
	b = m.StepsLeft
	C = 25925896
	m.StepsLeft = b - 1
	aO = Fn985(m, X, aN, 1, C)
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
G:
	m.StepsLeft = b - 1
	aP = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = 25925896
	m.StepsLeft = b - 1
	aQ = Fn985(m, Y, aP, 1, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = aL
	*(*int32)(unsafe.Add(a, _consts[39])) = aK
	if base.B2i32(Z == 0) == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	N = Fn1044(m, L+5328)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto D
	}
	d = L
	goto m
n:
	m.StepsLeft = b - 1
	Fn7331(m, q+-32)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	u = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	O = n & 128
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	P = n & 15
	if P == u {
		w = u
		x = u
		goto a
	}
	Q = m.G1
	o = Q + 52
	aC = *(*int32)(unsafe.Add(a, uint32(o)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	if aC != R&1073741823 {
		A = 63
		goto b
	}
	if n&3 != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if S == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))) = S - 1
	B = 0
J:
	if B != 0 {
		goto x
	}
	goto q
b:
	B = A
	goto J
a:
	V = d + 5332
K:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	aD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(y), base.Ui32(w)))
	if y != aD {
		goto K
	}
	z = 0
	if base.B2i32(P == z)|base.B2i32(O == z) == z {
		goto L
	}
M:
	p = 0
	if base.B2i32(aB == p)&base.B2i32(p <= y) != 0 {
		A = p
		goto b
	}
	aE = base.AtomicNotify(m, V, int32(0), int32(1))
	A = p
	goto b
e:
	if O != 0 {
		goto N
	}
O:
	T = R << 1 & (n << 29) >> 31 & 2147483647
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	if v == Q+124 {
		w = T
		x = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v-4))) = U
	w = T
	x = o
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = d + 5344
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = 0
	goto M
E:
	Z = 0
	goto F
H:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto I
y:
	ae = 0
	goto z
B:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn7416(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ap, c, h, e, K, t, L, j, N, O, u, P, Q, R, v int32
	var S, T, U, w, V, W, X, l, n, o, p, i, d, Y, q, x int32
	var aq, Z, aa, ab, y, ar, f, ac, ad, z, A, ae, af, B, C, D int32
	var E, F, r, ag, ah, G, H, ai, k, as, at, aj, ak, au, av, I int32
	var al, am, an, s, ao, g int32
	J = 0
	ap = m.G0
	c = ap - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == e {
		g = J
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	t = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	L = K & 255
	if 0 <= K {
		goto i
	}
	j = 0
	if t == h {
		g = j
		goto a
	}
	N = L & 127
	O = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	u = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	P = O & 255
	if 0 <= O {
		goto j
	}
	if u == h {
		g = j
		goto a
	}
	Q = P<<7&16256 | N
	R = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	v = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	S = R & 255
	if 0 <= R {
		goto k
	}
	if v == h {
		g = j
		goto a
	}
	T = S<<14&2080768 | Q
	U = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	w = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	V = U & 255
	if 0 <= U {
		goto l
	}
	if w == h {
		g = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	X = e + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	if 15 < uint32(W) {
		g = j
		goto a
	}
	i = X
	d = V<<21&266338304 | W<<28 | T
m:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if uint32(h-i) < uint32(d) {
		g = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + i
	if 15 < uint32(d) {
		ab = i
		y = d
		goto d
	}
	if d == 0 {
		goto e
	}
	q = i
	x = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if aq < 0 {
		ab = q
		y = x
		goto d
	}
	Z = 1
	aa = x - Z
	if aa != 0 {
		q = q + Z
		x = aa
		goto n
	}
o:
	f = c + 4
	ac = 1
	if d != ac {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B == 1 {
		G = ac
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C == 0 {
		goto q
	}
	if 1073741823 < uint32(C) {
		goto r
	}
	D = 1
	E = C << (uint(D) % 32)
	F = B
	r = E | base.B2i32(E != D<<(uint(0-base.I32_clz(E-D))%32))
g:
	m.StepsLeft = b - 1
	ag = Fn1064(m, F, r)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	ah = 1
t:
	k = ah
b:
	if k == 0 {
		s = 0
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = as
	ak = at + d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	if d != 0 {
		goto v
	}
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 1 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al != 1 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = av
	am = 1
	if I == am {
		goto B
	}
	an = I
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	s = 1
h:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao == 1 {
		g = s
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	g = s
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
c:
	i = o
	d = int32(int64(n<<(uint(l)%32)) | int64(p))
	goto m
i:
	l = 0
	n = L
	o = t
	p = J
	goto c
j:
	l = 7
	n = P
	o = u
	p = N
	goto c
k:
	l = 14
	n = S
	o = v
	p = Q
	goto c
l:
	l = 21
	n = V
	o = w
	p = T
	goto c
e:
	aj = 1
	ak = 0
	goto u
d:
	m.StepsLeft = b - 1
	ar = Fn314(m, ab, y)
	a = m.M
	b = m.StepsLeft
	if ar != y {
		s = 0
		goto h
	}
	if d == 0 {
		goto e
	}
	goto o
f:
	m.StepsLeft = b - 1
	H = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ai != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	k = 1
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = ad + d
	if base.B2i32(uint32(z) < uint32(ad))|base.B2i32(1073741823 < uint32(z)) != 0 {
		ah = 0
		goto t
	}
	A = 1
	ae = A << (uint(0-base.I32_clz(z-A)) % 32)
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af != A {
		F = af
		r = ae
		goto g
	}
	G = ae
	goto f
q:
	F = B
	r = 1
	goto g
r:
	k = 0
	goto b
s:
	k = 0
	goto b
D:
	k = 0
	goto b
E:
	base.MemoryCopy(m, H, int32(1), ai)
	goto F
v:
	base.MemoryCopy(m, aj, i, d)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	an = am
	goto C
}
func Fn7511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, i, c, an, ao, s, z, A, B, C, ap, aq, D, t, E, F int32
	var d, G, H, I, ar, as, at, o, u, au, h, J, K, L, av, N int32
	var O, aw, P, ax, Q, ay, f, j, e, p, R, k, S, T, az, U int32
	var aA, aB, aC, v, w, V, W, x, X, Y, aD, Z, aa, ab, q, aE int32
	var ac, ad, ae, af, ag, ah, aF, aG, ai, aH, aj, aI, aJ, r, g, aK int32
	var y, aL, aM, l, aN, aO int32
	var ak, aP, al int64
	var am, aQ float64
	n = 0
	ak = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(an-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(aP)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 12
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	s = i + -28
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A != 0 {
		goto i
	}
	B = 8637704
j:
	if uint32(A) <= 1 {
		goto k
	}
	C = z + 8
l:
	m.StepsLeft = b - 1
	ap = Fn7524(m, l0, 8517445, s, B, C, c)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		l = n
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	t = Fn7460(m, l0, s, D)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		l = n
		goto c
	}
	m.StepsLeft = b - 1
	E = Fn7525(m, l0, s, t, D)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		l = n
		goto c
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == F {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 115964116992
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25867420
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1178880342
	*(*int32)(unsafe.Add(a, uint32(d))) = 1430672896
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	am = *(*float64)(unsafe.Add(a, uint32(c)))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	G = Fn7559(m, E, am, aQ, i+-8, i+-9)
	a = m.M
	b = m.StepsLeft
	if G&1 != 0 {
		goto n
	}
	I = aq - 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if ar == 1 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != 1178880342 {
		goto e
	}
	o = i + -24
	u = 0
	au = m.G0
	h = au - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	m.StepsLeft = b - 1
	J = Fn9347(m, d, h+8, h+12)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u < K {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if J != 0 {
		goto q
	}
	N = 2
r:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	O = u
s:
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(O)
	m.G0 = h + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	switch aw {
	case 0:
		goto t
	default:
	case 2:
		goto f
	case 4:
		goto e
	case 6:
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	m.G0 = c - -64
	m.StepsLeft = b
	return l
i:
	B = z
	goto j
k:
	C = 8637704
	goto l
m:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	l = n
	goto c
b:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != 1178880342 {
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25867420
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	l = g
	goto c
t:
	f = 0
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	j = base.I32_wrap_i64(int64(uint64(al) >> 32))
	e = base.I32_wrap_i64(al)
	if j != 0 {
		goto w
	}
	p = 2
x:
	if uint32(e) <= 15 {
		goto y
	}
	m.StepsLeft = b - 1
	aF = Fn330(m, p, e)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto d
	}
	if uint32(e) < 1073741823 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aG + ai
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aH - ai
	aj = f
z:
	r = aj
h:
	if r == 0 {
		g = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(r) | -489626271744
	g = 1
	goto b
g:
	if l0 != 0 {
		goto A
	}
B:
	g = 0
	goto b
e:
	P = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, P, 1)
	a = m.M
	b = m.StepsLeft
	g = P
	goto b
f:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
n:
	switch G&254 - 2 {
	case 0:
		goto f
	default:
	case 2:
		goto C
	case 4:
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
C:
	H = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, H, 1)
	a = m.M
	b = m.StepsLeft
	g = H
	goto b
o:
	m.StepsLeft = b - 1
	as = Fn7461(m, l0, t, am, I)
	a = m.M
	b = m.StepsLeft
	g = as
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	if K == 7 {
		goto D
	}
	L = 4
E:
	O = L
	goto s
D:
	L = 2
	goto E
q:
	N = J
	goto r
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ax + Q
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ay - Q
	goto B
w:
	p = j
	goto x
d:
	m.StepsLeft = b - 1
	aJ = Fn5975(m, l0, j, e, f)
	a = m.M
	b = m.StepsLeft
	r = aJ
	goto h
a:
	m.StepsLeft = b - 1
	aI = Fn5976(m, l0, j, e, f)
	a = m.M
	b = m.StepsLeft
	r = aI
	goto h
y:
	if e == 0 {
		goto d
	}
	R = e & 3
	if 4 <= uint32(e) {
		goto F
	}
	V = f
	W = f
G:
	x = p + W<<1
	X = V
	Y = R
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	Z = aD | X
	aa = Y - 1
	if aa != 0 {
		x = x + 2
		X = Z
		Y = aa
		goto H
	}
	ab = Z
I:
	if uint32(ab&65535) <= 255 {
		goto d
	}
	if 2 < uint32(e) {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94])))
	if e == 1 {
		goto J
	}
	if 127 < uint32(q) {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[95]))))
	if ad == 255 {
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if 127 < uint32(ae) {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[95]))))
	if af == 255 {
		goto a
	}
	ag = ac + ad<<8 + af<<2
K:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		aj = ah
		goto z
	}
	goto a
F:
	k = p
	S = f
	T = f
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k+6))))
	U = 4
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(k+U))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	v = az | (aA | (aB | (aC | S)))
	w = T + U
	if e&12 != w {
		k = k + 8
		S = v
		T = w
		goto L
	}
	if R == 0 {
		ab = v
		goto I
	}
	V = v
	W = w
	goto G
J:
	if 255 < uint32(q) {
		goto a
	}
	ag = ac + q<<2 + 16384
	goto K
u:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn7642(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ao, bz, c, z, bA, ap, v, b, aq, l, e, o, bB, bC, ar, g int32
	var as, r, G, bD, H, bE, at, au, p, w, I, J, bF, av, K, L int32
	var bG, aw, ax, N, A, O, ay, P, Q, R, S, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bH, T int32
	var B, bI, aS, s, bJ, bK, U, C, bL, n, h, i, bM, bN, aT, x int32
	var bO, aU, j, t, V, bP, W, bQ, aV, aW, q, y, X, Y, bR, aX int32
	var Z, aa, bS, aY, aZ, ab, D, ac, a0, ad, ae, af, ag, ah, ai, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bT, aj int32
	var E, bU, bg, u, bh, bi, ak, bj, al, bk, bl, am, bm, bn, bo, an int32
	var bV, bp, bq, br, bs, f, k, bW, bt, bX, bu, bY, bv, bZ, bw, b0 int32
	var b1, b2, bx, b3, by, F, b4, b5 int32
	_, _, _, _ = bE, bG, bQ, bS
	ao = 0
	bz = m.G0
	c = bz - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap&64 != 0 {
		goto v
	}
	v = bA
w:
	b = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ap&1024 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	n = c + 12
	if v != 0 {
		goto y
	}
	h = 2
z:
	i = 0
	if uint32(b) < 4 {
		goto c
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
	aT = b << 1
	x = i
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(h+x))))
	if bO == 45 {
		goto B
	}
	aU = x + 2
	if aT != aU {
		x = aU
		goto A
	}
	ah = b
	ai = 0
d:
	a1 = ah
	a2 = ai
	a3 = i
	a4 = i
	a5 = i
	a6 = 0
C:
	a7 = 0
	a8 = a1
	a9 = a2
	ba = a6
	bb = a3
	bc = a7
	bd = a4
	be = a5
	bf = a7
D:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = be&255 | bd<<8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bT == 0 {
		F = ao
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(b) < uint32(aj) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bU = base.B2i32(E == -1)
	bg = b - aj
	if base.B2i32(bU == 0)&base.B2i32(uint32(bg) < uint32(E)) != 0 {
		goto e
	}
	if E == -1 {
		goto E
	}
	u = E
F:
	if u == 0 {
		F = u
		goto b
	}
	bh = c + 44
	bi = 1
	ak = h + aj<<(uint(bi)%32)
	bj = u << (uint(bi) % 32)
	al = bj - 2
	bk = 14
	if al&bk != bk {
		goto G
	}
	br = ak
	bs = bh
H:
	if uint32(al) < 14 {
		F = u
		goto b
	}
	f = br
	k = bs
I:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(bW)
	bt = 2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f+bt))))
	*(*uint8)(unsafe.Add(a, uint32(k+bt))) = uint8(bX)
	bu = 4
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bu))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(bY)
	bv = 6
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+bv))))
	*(*uint8)(unsafe.Add(a, uint32(k+bu))) = uint8(bZ)
	bw = 8
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bw))))
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	*(*uint8)(unsafe.Add(a, uint32(k+bv))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	*(*uint8)(unsafe.Add(a, uint32(k+7))) = uint8(b2)
	bx = k + bw
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(b3)
	by = f + 16
	if by != ak+bj {
		f = by
		k = bx
		goto I
	}
	F = u
b:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(b4)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+45)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(b5)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
J:
	m.G0 = c + 48
	m.StepsLeft = d
	return
v:
	v = z + 8
	goto w
e:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(aq)
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(aq)
	l = c + 12
	if v != 0 {
		goto K
	}
	e = 1
L:
	o = 0
	if uint32(b) < 4 {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bB == 45 {
		g = 2
		goto h
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if bC == 45 {
		g = 3
		goto h
	}
	m.StepsLeft = d - 1
	ar = Fn1010(m, e, 45, b)
	a = m.M
	d = m.StepsLeft
	if ar == 0 {
		goto g
	}
	g = ar - e
h:
	if uint32(b) <= uint32(g) {
		goto M
	}
	r = g + 1
	G = g + 5
	if G == b {
		goto i
	}
	if uint32(b) <= uint32(G) {
		goto N
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	if bD == 45 {
		goto i
	}
	p = r
	w = o
j:
	if uint32(b) <= uint32(p) {
		A = 0
		O = o
		goto k
	}
	I = 2
	J = p + I
	if J == b {
		N = I
		goto l
	}
	if uint32(b) <= uint32(J) {
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e+J))))
	if bF != 45 {
		goto O
	}
	N = I
l:
	A = p
	O = N
k:
	if w == 0 {
		goto P
	}
	P = 4
	Q = int32(uint32(w) >> 8)
	R = w
	S = 1
Q:
	if A == 0 {
		goto R
	}
	aK = g
	aL = S
	aM = A
	aN = P
	aO = O
	aP = Q
	aQ = R
	aR = 1
S:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aQ&255 | aP<<8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bH == 0 {
		goto T
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(b) < uint32(T) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = base.B2i32(B == -1)
	aS = b - T
	if base.B2i32(bI == 0)&base.B2i32(uint32(aS) < uint32(B)) != 0 {
		goto f
	}
	if B == -1 {
		goto U
	}
	s = B
V:
	if s == 0 {
		goto W
	}
	if s != 0 {
		goto X
	}
Y:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	U = s
	C = bJ | bK<<16
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	bL = int32(uint32(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(bL)
	goto J
K:
	e = v
	goto L
o:
	aJ = 0
	aK = aD
	aL = aE
	aM = aI
	aN = aF
	aO = aJ
	aP = aG
	aQ = aH
	aR = aJ
	goto S
p:
	aD = aA
	aE = aC
	aF = aB
	aG = o
	aH = o
	aI = 0
	goto o
g:
	az = 0
	aA = b
	aB = az
	aC = az
	goto p
M:
	as = 0
	aA = g
	aB = as
	aC = as
	goto p
m:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
O:
	av = 3
	K = p + av
	if K == b {
		N = av
		goto l
	}
	if uint32(b) <= uint32(K) {
		goto m
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+K))))
	bG = base.B2i32(L == 45)
	if L == 45 {
		goto Z
	}
	aw = 0
aa:
	if L == 45 {
		goto ab
	}
	ax = 0
ac:
	A = aw
	O = ax
	goto k
ad:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(b) <= uint32(r) {
		goto ad
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	bE = base.B2i32(uint32((H&223-65)&255) < 26)
	if uint32((H&223-65)&255) < 26 {
		goto ae
	}
	at = r
af:
	if uint32((H&223-65)&255) < 26 {
		goto ag
	}
	au = 0
ah:
	p = at
	w = au
	goto j
N:
	p = r
	w = o
	goto j
ae:
	at = g + 6
	goto af
ag:
	au = r
	goto ah
Z:
	aw = p
	goto aa
ab:
	ax = 3
	goto ac
P:
	ay = 0
	P = ay
	Q = o
	R = o
	S = ay
	goto Q
R:
	aD = g
	aE = S
	aF = P
	aG = Q
	aH = R
	aI = 0
	goto o
T:
	U = 0
	C = ao
	goto n
U:
	s = aS
	goto V
W:
	U = s
	C = 0
	goto n
X:
	base.MemoryCopy(m, c+44, T+e, s)
	goto Y
y:
	h = v
	goto z
c:
	ah = b
	ai = 0
	goto d
a:
	if uint32(b) <= uint32(j) {
		goto ai
	}
	t = j + 1
	V = j + 5
	if V == b {
		goto q
	}
	if uint32(b) <= uint32(V) {
		goto aj
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(h+V<<1))))
	if bP == 45 {
		goto q
	}
	q = t
	y = i
r:
	if uint32(b) <= uint32(q) {
		D = 0
		ac = i
		goto s
	}
	X = 2
	Y = q + X
	if Y == b {
		ab = X
		goto t
	}
	if uint32(b) <= uint32(Y) {
		goto u
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(h+Y<<1))))
	if bR != 45 {
		goto ak
	}
	ab = X
t:
	D = q
	ac = ab
s:
	if y == 0 {
		goto al
	}
	ad = 4
	ae = int32(uint32(y) >> 8)
	af = y
	ag = 1
am:
	if D == 0 {
		goto an
	}
	a8 = j
	a9 = ag
	ba = D
	bb = ad
	bc = ac
	bd = ae
	be = af
	bf = 1
	goto D
B:
	if x == aT {
		goto c
	}
	j = x >> 1
	goto a
ai:
	ah = j
	ai = 0
	goto d
u:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aX = 3
	Z = q + aX
	if Z == b {
		ab = aX
		goto t
	}
	if uint32(b) <= uint32(Z) {
		goto u
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(h+Z<<1))))
	bS = base.B2i32(aa == 45)
	if aa == 45 {
		goto ao
	}
	aY = 0
ap:
	if aa == 45 {
		goto aq
	}
	aZ = 0
ar:
	D = aY
	ac = aZ
	goto s
as:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if uint32(b) <= uint32(t) {
		goto as
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<1))))
	bQ = base.B2i32(uint32((W&65503-65)&65535) < 26)
	if uint32((W&65503-65)&65535) < 26 {
		goto at
	}
	aV = t
au:
	if uint32((W&65503-65)&65535) < 26 {
		goto av
	}
	aW = 0
aw:
	q = aV
	y = aW
	goto r
aj:
	q = t
	y = i
	goto r
at:
	aV = j + 6
	goto au
av:
	aW = t
	goto aw
ao:
	aY = q
	goto ap
aq:
	aZ = 3
	goto ar
al:
	a0 = 0
	ad = a0
	ae = i
	af = i
	ag = a0
	goto am
an:
	a1 = j
	a2 = ag
	a3 = ad
	a4 = ae
	a5 = af
	a6 = 0
	goto C
E:
	u = bg
	goto F
G:
	bl = 1
	am = ak
	bm = bh
	bn = 0 - (int32(uint32(al)>>(uint(bl)%32))+bl)&7
ax:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bo = 1
	an = bm + bo
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bV)
	bp = am + 2
	bq = bn + bo
	if bq != 0 {
		am = bp
		bm = an
		bn = bq
		goto ax
	}
	br = bp
	bs = an
	goto H
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, n, B, j, C, D, E, F, G, o, p, H, I, J, K int32
	var q, r, L, N, O, P, Q, R, S, T, U, V, W, d, X, Y int32
	var Z, aa, ab, ac, ad, ae, s, af, t, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, e, h, as, u, at, v, au, w, x, k, av int32
	var aw, i, ax, ay int32
	var az, y, z, l, aA, f, g int64
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	n = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if uint32(l2) < 7 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8583322
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	i = k
	goto b
f:
	k = 0
	goto c
e:
	j = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	E = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[96])))
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	az = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	o = b + 44
	p = b + 24
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if q != 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	L = Fn6978(m, l0, l1, p, o, j)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if L == 0 {
		i = 0
		goto b
	}
i:
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	z = y & -4294967296
	if z != -489626271744 {
		goto j
	}
	h = base.I32_wrap_i64(y)
k:
	if h == 0 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if as&16 != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	v = Fn5955(m, h, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	if v == 0 {
		goto f
	}
	w = b + 24
n:
	m.StepsLeft = c - 1
	x = Fn7702(m, l0, l2, w)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	k = 1
	goto c
o:
	m.StepsLeft = c - 1
	R = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, p, o, j)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if R != 0 {
		goto i
	}
	i = 0
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != 0 {
		goto o
	}
	goto h
p:
	W = m.G0
	d = W - 16
	m.G0 = d
	l = *(*int64)(unsafe.Add(a, uint32(j)))
	if l&-4294967296 == -498216206336 {
		goto q
	}
	f = l
r:
	g = f & -4294967296
	if g != -541165879296 {
		goto s
	}
	m.StepsLeft = c - 1
	ab = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	c = m.StepsLeft
	e = ab
a:
	m.G0 = d + 16
	h = e
	goto k
j:
	if z != -523986010112 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = 1
	goto b
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+1300))
	e = ar
	goto a
u:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	e = 0
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	m.StepsLeft = c - 1
	Y = Fn6869(m, l0, 3, d+8)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto u
	}
	aA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	f = aA
	goto r
v:
	if uint64(f) <= 18446743528248705023 {
		goto w
	}
	if g <= -493921239041 {
		goto x
	}
	if g != -493921239040 {
		goto y
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	m.StepsLeft = c - 1
	ah = Fn5390(m, l0, d+8, 10)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	e = ah
	goto a
s:
	if g != -489626271744 {
		goto v
	}
	e = base.I32_wrap_i64(f)
	goto a
w:
	m.StepsLeft = c - 1
	ac = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	c = m.StepsLeft
	e = ac
	goto a
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[18])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+2112))
	e = am
	goto a
x:
	if g == -532575944704 {
		goto t
	}
	if g != -515396075520 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18])))
	if base.I32_wrap_i64(f) != 0 {
		goto z
	}
	s = 544
A:
	af = *(*int32)(unsafe.Add(a, uint32(ae+s)))
	e = af
	goto a
z:
	s = 1876
	goto A
y:
	if g != -485331304448 {
		goto d
	}
	t = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, t)
	a = m.M
	c = m.StepsLeft
	e = t
	goto a
l:
	i = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + u
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	w = b + u
	goto n
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, Z, aa, i, ab, ac, x, y, z, ad, A, B, C, D, ae int32
	var E, F, r, af, G, s, t, H, c, ag, ah, ai, e, I, f, J int32
	var l, K, n, L, o, aj, g, N, u, ak, p, v, O, P, Q, al int32
	var am, R, an, ao, ap, aq, ar, as, at, au, av, aw, S, j, T, ax int32
	var ay, az, U, aA, aB, k, aC, V, aD, aE, w int32
	var q, aF, W, X, aG int64
	var h float64
	Y = m.G0
	d = Y - 48
	m.G0 = d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch Z {
	case 0:
		goto e
	case 1:
		c = 2
		goto a
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return w
a:
	ag = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[97])))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	m.StepsLeft = b - 1
	e = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 10
	goto a
s:
	c = 17
	goto a
r:
	c = 16
	goto a
q:
	c = 3
	goto a
p:
	c = 15
	goto a
o:
	c = 14
	goto a
n:
	c = 12
	goto a
m:
	c = 7
	goto a
l:
	c = 11
	goto a
k:
	c = 1
	goto a
j:
	c = 6
	goto a
i:
	c = 5
	goto a
h:
	c = 9
	goto a
g:
	c = 8
	goto a
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = base.I32_rem_s(i, int32(100))
	if ac != 0 {
		goto u
	}
	x = 15
v:
	if x&i != 0 {
		goto w
	}
	y = 25534708
x:
	z = 4
	ad = *(*int32)(unsafe.Add(a, uint32(ab<<2+y-z)))
	A = i - 1601
	B = 400
	C = base.I32_div_s(A, B)
	D = i - 1901
	ae = base.I32_div_s(D, int32(-100))
	E = i - 1969
	F = base.I32_div_s(E, z)
	r = 31
	af = base.I32_rem_s(D, int32(100))
	G = 7
	s = base.I32_rem_s(aa+(i*365+ad+C+ae+F)+(A-C*B)>>(uint(r)%32)+int32(uint32(af)>>(uint(r)%32))+(E-F<<2)>>(uint(r)%32)-719047, G)
	if s < 0 {
		goto y
	}
	t = s
z:
	if t != 0 {
		goto A
	}
	H = 7
B:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(H) | -541165879296
	w = 1
	goto b
u:
	x = 3
	goto v
w:
	y = 25534656
	goto x
y:
	t = s + G
	goto z
A:
	H = t
	goto B
C:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = l >> 31
	if 300001 <= uint32(l^K-K) {
		goto D
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, l, au, av, f)
	a = m.M
	b = m.StepsLeft
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aw == 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	m.StepsLeft = b - 1
	aF = Fn341(m, ax, ay, j)
	a = m.M
	b = m.StepsLeft
	W = 7
	X = base.I64_rem_s(aF, W)
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X>>63&W+X)<<2)+uint32(_consts[101]))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aG | -541165879296
	az = *(*int32)(unsafe.Add(a, uint32(j)+16))
	U = 1
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(az))), base.Ui32(U)))
	if aA == U {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	k = 1
c:
	if f == 0 {
		w = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	V = 1
	aD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aC))), base.Ui32(V)))
	if aD == V {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	w = k
	goto b
K:
	J = 4
	m.StepsLeft = b - 1
	Fn193(m, J, J)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	I = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto C
D:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	n = 0
	L = 16
	o = d + L
	h = base.F64_convert_i32_s(l)
	aj = m.G0
	g = aj - L
	m.G0 = g
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == n)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == n)|base.F64_ne(h, base.F64_trunc(h))) == n {
		goto L
	}
	ao = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ao&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ap = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[102])) = 6
	*(*int64)(unsafe.Add(a, _consts[103])) = 94489280506
	aq = 101
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(aq)
	*(*int32)(unsafe.Add(a, _consts[105])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[106])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[107])) = 9
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	m.StepsLeft = b - 1
	Fn10886(m, h, g+4)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+as))) = uint8(at)
M:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	k = n
	goto c
L:
	N = d + 47
	u = base.I32_trunc_sat_f64_s(h)
	if 0 <= u {
		goto N
	}
	ak = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ak)
	p = 0 - u
	v = d + 17
O:
	O = N - v
	if O <= 9 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	am = Fn622(m, v, p)
	a = m.M
	b = m.StepsLeft
	R = am
R:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(an)
	goto M
N:
	p = u
	v = o
	goto O
P:
	P = 1
	Q = int32(uint32((32-base.I32_clz(p|P))*1233) >> 12)
	al = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[100])))
	if O < Q-base.B2i32(uint32(p) < uint32(al))+P {
		R = N
		goto R
	}
	goto Q
E:
	S = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, S, 1)
	a = m.M
	b = m.StepsLeft
	k = S
	goto c
F:
	k = 0
	goto c
G:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn349(m, aB)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn349(m, aE)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn7871(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, x, g, V, k, y, W, z, A, X, B, C, Y, j, D int32
	var l, e, Z, E, d, aa, F, ab, ac, h, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var G, aP, f, aQ, aR, H, aS, i, aT, aU int32
	var n, o, p, q, r, s, t, u, v, w, I int64
	var J, K, L, N, O, P, Q, R, S, T float64
	U = m.G0
	b = U - 112
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(x-8)))
	n = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if uint64(n) < 18446743528248705024 {
		J = base.F64_reinterpret_i64(n)
	} else {
		J = base.F64_convert_i32_s(base.I32_wrap_i64(n))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = J
	o = *(*int64)(unsafe.Add(a, uint32(g+24)))
	if uint64(o) < 18446743528248705024 {
		K = base.F64_reinterpret_i64(o)
	} else {
		K = base.F64_convert_i32_s(base.I32_wrap_i64(o))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = K
	p = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if uint64(p) < 18446743528248705024 {
		L = base.F64_reinterpret_i64(p)
	} else {
		L = base.F64_convert_i32_s(base.I32_wrap_i64(p))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = L
	q = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if uint64(q) < 18446743528248705024 {
		N = base.F64_reinterpret_i64(q)
	} else {
		N = base.F64_convert_i32_s(base.I32_wrap_i64(q))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = N
	r = *(*int64)(unsafe.Add(a, uint32(g+48)))
	if uint64(r) < 18446743528248705024 {
		O = base.F64_reinterpret_i64(r)
	} else {
		O = base.F64_convert_i32_s(base.I32_wrap_i64(r))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = O
	s = *(*int64)(unsafe.Add(a, uint32(g+56)))
	if uint64(s) < 18446743528248705024 {
		P = base.F64_reinterpret_i64(s)
	} else {
		P = base.F64_convert_i32_s(base.I32_wrap_i64(s))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = P
	t = *(*int64)(unsafe.Add(a, uint32(g - -64)))
	if uint64(t) < 18446743528248705024 {
		Q = base.F64_reinterpret_i64(t)
	} else {
		Q = base.F64_convert_i32_s(base.I32_wrap_i64(t))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = Q
	u = *(*int64)(unsafe.Add(a, uint32(g+72)))
	if uint64(u) < 18446743528248705024 {
		R = base.F64_reinterpret_i64(u)
	} else {
		R = base.F64_convert_i32_s(base.I32_wrap_i64(u))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = R
	v = *(*int64)(unsafe.Add(a, uint32(g+80)))
	if uint64(v) < 18446743528248705024 {
		S = base.F64_reinterpret_i64(v)
	} else {
		S = base.F64_convert_i32_s(base.I32_wrap_i64(v))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = S
	w = *(*int64)(unsafe.Add(a, uint32(g+88)))
	if uint64(w) < 18446743528248705024 {
		T = base.F64_reinterpret_i64(w)
	} else {
		T = base.F64_convert_i32_s(base.I32_wrap_i64(w))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = T
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V != 0 {
		k = x
	} else {
		k = 8637704
	}
	I = *(*int64)(unsafe.Add(a, uint32(k)))
	if I&-4294967296 != -498216206336 {
		y = 0
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
		m.StepsLeft = c - 1
		W = Fn6542(m, l0, k, b+108)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8488466
		*(*int32)(unsafe.Add(a, uint32(b))) = 8515949
		m.StepsLeft = c - 1
		Fn11038(m, l0, 56, b, 2)
		a = m.M
		c = m.StepsLeft
		z = *(*int32)(unsafe.Add(a, uint32(b)+108))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		if z != 0 {
			m.StepsLeft = c - 1
			Fn1062(m, z)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		A = 12
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + A
		X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + A
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
		i = y
	} else {
		B = 12
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + B
		C = base.I32_wrap_i64(I)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + B
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
		j = 0
		if C == j {
			i = j
		} else {
			D = 24
			l = b + D
			e = 0
			Z = m.G0
			E = 48
			d = Z - E
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0
			*(*int32)(unsafe.Add(a, uint32(d)+44)) = b + 20
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 52
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
			aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			F = d + D
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = F
			*(*int32)(unsafe.Add(a, uint32(d)+28)) = aa
			*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(e)
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[18])))
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 23
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 44
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 40
			h = d + 4
			m.StepsLeft = c - 1
			ad = Fn7835(m, h, ac+292, b+E)
			a = m.M
			c = m.StepsLeft
			if ad == e {
				f = e
			} else {
				ae = *(*int32)(unsafe.Add(a, uint32(d)+40))
				af = *(*int32)(unsafe.Add(a, uint32(ae)+112))
				ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
				m.StepsLeft = c - 1
				ah = Fn7835(m, h, ag+800, b+56)
				a = m.M
				c = m.StepsLeft
				if ah == 0 {
					f = e
				} else {
					ai = *(*int32)(unsafe.Add(a, uint32(d)+40))
					aj = *(*int32)(unsafe.Add(a, uint32(ai)+112))
					ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[18])))
					m.StepsLeft = c - 1
					al = Fn7835(m, h, ak+1104, l - -64)
					a = m.M
					c = m.StepsLeft
					if al == 0 {
						f = e
					} else {
						am = *(*int32)(unsafe.Add(a, uint32(d)+40))
						an = *(*int32)(unsafe.Add(a, uint32(am)+112))
						ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[18])))
						m.StepsLeft = c - 1
						ap = Fn7835(m, h, ao+1116, b+80)
						a = m.M
						c = m.StepsLeft
						if ap == 0 {
							f = e
						} else {
							aq = *(*int32)(unsafe.Add(a, uint32(d)+40))
							ar = *(*int32)(unsafe.Add(a, uint32(aq)+112))
							as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
							m.StepsLeft = c - 1
							at = Fn7835(m, h, as+1164, b+64)
							a = m.M
							c = m.StepsLeft
							if at == 0 {
								f = e
							} else {
								au = *(*int32)(unsafe.Add(a, uint32(d)+40))
								av = *(*int32)(unsafe.Add(a, uint32(au)+112))
								aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
								m.StepsLeft = c - 1
								ax = Fn7835(m, h, aw+1196, b+32)
								a = m.M
								c = m.StepsLeft
								if ax == 0 {
									f = e
								} else {
									ay = *(*int32)(unsafe.Add(a, uint32(d)+40))
									az = *(*int32)(unsafe.Add(a, uint32(ay)+112))
									aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
									m.StepsLeft = c - 1
									aB = Fn7835(m, h, aA+1228, b+96)
									a = m.M
									c = m.StepsLeft
									if aB == 0 {
										f = e
									} else {
										aC = *(*int32)(unsafe.Add(a, uint32(d)+40))
										aD = *(*int32)(unsafe.Add(a, uint32(aC)+112))
										aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[18])))
										m.StepsLeft = c - 1
										aF = Fn7835(m, h, aE+1620, b+72)
										a = m.M
										c = m.StepsLeft
										if aF == 0 {
											f = e
										} else {
											aG = *(*int32)(unsafe.Add(a, uint32(d)+40))
											aH = *(*int32)(unsafe.Add(a, uint32(aG)+112))
											aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[18])))
											m.StepsLeft = c - 1
											aJ = Fn7835(m, h, aI+2036, b+40)
											a = m.M
											c = m.StepsLeft
											if aJ == 0 {
												f = e
											} else {
												aK = *(*int32)(unsafe.Add(a, uint32(d)+40))
												aL = *(*int32)(unsafe.Add(a, uint32(aK)+112))
												aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[18])))
												m.StepsLeft = c - 1
												aN = Fn7835(m, h, aM+2088, l)
												a = m.M
												c = m.StepsLeft
												if aN == 0 {
													f = e
												} else {
													aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
													if aO != 0 {
														f = 1
													} else {
														G = 0
														aP = *(*int32)(unsafe.Add(a, uint32(d)+40))
														m.StepsLeft = c - 1
														Fn1069(m, aP, 740, G)
														a = m.M
														c = m.StepsLeft
														f = G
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
			aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
			aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
			*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
			m.G0 = d + 48
			if f == 0 {
				i = j
			} else {
				m.StepsLeft = c - 1
				H = Fn7832(m, l0, l)
				a = m.M
				c = m.StepsLeft
				if H == 0 {
					i = j
				} else {
					aS = *(*int32)(unsafe.Add(a, uint32(l1)))
					*(*int64)(unsafe.Add(a, uint32(aS-16))) = base.I64_extend_i32_u(H) | -498216206336
					i = 1
				}
			}
		}
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	m.G0 = b + 112
	m.StepsLeft = c
	return i
}
func Fn8042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, F, r, s, G, H, I, J, t, u, l, K, L, N, O int32
	var v, w, P, Q, R, S, T, U, V, W, X, Y, x, Z, h, i int32
	var aa, e, y, n, ab, j, o, z, A, B, ac, ad, C, ae, af, ag int32
	var ah, ai, aj, ak, f, al, am int32
	var an, g, k int64
	var D, ao, p, q, d float64
	E = m.G0
	b = E - 96
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	s = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+1592))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	t = b + 92
	u = b + 40
	l = b + 72
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	v = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if v != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	P = Fn6978(m, l0, l1, u, t, l)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if P != 0 {
		goto b
	}
	f = 0
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 96
	m.StepsLeft = c
	return f
b:
	g = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if g&-4294967296 == -523986010112 {
		goto g
	}
	if uint64(g) <= 18446743536838639615 {
		goto h
	}
	m.StepsLeft = c - 1
	Z = Fn1672(m, l0, l, b+32)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+32))
	p = ao
j:
	if uint64(base.I64_reinterpret_f64(p)&9223372036854775807) < 9218868437227405312 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8413265
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b, 1)
	a = m.M
	c = m.StepsLeft
i:
	f = 0
	goto a
l:
	m.StepsLeft = c - 1
	U = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, u, t, l)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if U != 0 {
		goto b
	}
	f = 0
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto l
	}
	goto f
g:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	f = x
	goto a
k:
	q = base.F64_trunc(p)
	d = base.F64_add(q, float64(0))
	if base.F64_lt(q, float64(1))|base.F64_gt(q, float64(1e+09)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_trunc_sat_f64_u(d)
	f = 1
	goto a
h:
	if uint64(g) < 18446743528248705024 {
		goto n
	}
	D = base.F64_convert_i32_s(base.I32_wrap_i64(g))
o:
	p = D
	goto j
n:
	D = base.F64_reinterpret_i64(g)
	goto o
m:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	h = 0
	i = b + 32
	aa = m.G0
	e = aa - 16
	m.G0 = e
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == h)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == h)|base.F64_ne(d, base.F64_trunc(d))) == h {
		goto p
	}
	af = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if af&1 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	ag = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if ag == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[102])) = 6
	*(*int64)(unsafe.Add(a, _consts[103])) = 94489280506
	ah = 101
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(ah)
	*(*int32)(unsafe.Add(a, _consts[105])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[106])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[107])) = 9
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	m.StepsLeft = c - 1
	Fn10886(m, d, e+4)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+aj))) = uint8(ak)
q:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8413265
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b+16, 1)
	a = m.M
	c = m.StepsLeft
	f = h
	goto a
p:
	y = b + 63
	n = base.I32_trunc_sat_f64_s(d)
	if 0 <= n {
		goto r
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ab)
	j = 0 - n
	o = b + 33
s:
	z = y - o
	if z <= 9 {
		goto t
	}
d:
	m.StepsLeft = c - 1
	ad = Fn622(m, o, j)
	a = m.M
	c = m.StepsLeft
	C = ad
u:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ae)
	goto q
r:
	j = n
	o = i
	goto s
t:
	A = 1
	B = int32(uint32((32-base.I32_clz(j|A))*1233) >> 12)
	ac = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[100])))
	if z < B-base.B2i32(uint32(j) < uint32(ac))+A {
		C = y
		goto u
	}
	goto d
	goto d
}
func Fn8249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, e, f, b, g, r, I, k, J, l, d, s, K, t, u int32
	var v, L, w, x, i, y, n, N, c, o, j, z, O, A, B, C int32
	var P, D, p, E, F, Q, q, G int32
	H = m.G0
	h = H - 16
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = e + 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) <= uint32(b) {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 3315714752512
	return
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	l = 769
	d = e + 3
	if uint32(b) < uint32(d) {
		i = l
		goto b
	}
	if uint32(b) <= uint32(f) {
		goto a
	}
	s = f + g
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = K - 48
	if 9 < uint32(t&255) {
		i = l
		goto b
	}
	u = b - f
	if uint32(u) <= uint32(b) {
		goto j
	}
	v = 0
k:
	if v == 1 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	w = L - 48
	if 9 < uint32(w&255) {
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	x = w + t*10
	if uint32(x&255) < 24 {
		goto l
	}
	i = 775
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	return
g:
	if uint32(b) <= uint32(e) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = g + e
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch I - 43 {
	case 0:
		k = h + 14
		goto e
	default:
	case 2:
		goto m
	}
	k = h + 16
e:
	if k-(h+14) != 2 {
		goto i
	}
	goto h
m:
	k = h + 15
	goto e
l:
	y = 0
	n = e + 4
	if uint32(b) < uint32(n) {
		c = d
		o = y
		goto f
	}
	if uint32(b) <= uint32(d) {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+g))))
	if N != 58 {
		c = d
		o = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	c = n
	o = 1
f:
	j = c + 2
	if uint32(b) < uint32(j) {
		goto c
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	z = c + g
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = O - 48
	if 9 < uint32(A&255) {
		goto c
	}
	B = b - c
	if uint32(B) <= uint32(b) {
		goto n
	}
	C = 0
o:
	if C == 1 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	D = P - 48
	if 9 < uint32(D&255) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	p = D + A*10
	if uint32(p&255) < 60 {
		goto p
	}
	F = 776
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	return
j:
	v = u
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x & 255
	if J == 43 {
		goto r
	}
	G = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q & 255
	return
p:
	if uint32(b) < uint32(c+3) {
		q = p
		goto d
	}
	if uint32(b) <= uint32(j) {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	if Q != 58 {
		q = p
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 3448858738688
	return
c:
	E = 0
	if o == E {
		q = E
		goto d
	}
	F = 770
	goto q
n:
	C = B
	goto o
r:
	G = 1
	goto s
}
func Fn8289(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b, s, ac, ad, ae, af, B, t, ag, C, j, ah, d, ai, D int32
	var E, u, aj, k, ak, F, G, v, al, am, H, I, an, ao, l, J int32
	var ap, K, aq, h, n, ar, as, f, at, L, au, av, aw, ax, N, ay int32
	var az, aA, w, aB, aC, O, P, x, y, aD, Q, aE, R, S, aF, aG int32
	var T, aH, e, o, p, q, aI, aJ, aK, aL, aM, z, aN, g, i, A int32
	var aO, aP, aQ, aR, U, V, W, X, aS, aT, Y, aU, aV, r int32
	var Z, aW, aX, aY, aZ, aa, a0 int64
	ab = m.G0
	b = ab - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if t != 0 {
		goto g
	}
	C = 0
h:
	if C == af {
		r = B
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(s+32)))
	if Z&-4294967296 == -541165879296 {
		goto i
	}
	aX = *(*int64)(unsafe.Add(a, uint32(s+16)))
	f = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(aX)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	L = 0
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	av = Fn6433(m, au, l0, b+44)
	a = m.M
	c = m.StepsLeft
	if av != 0 {
		goto j
	}
	Y = L
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	r = Y
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return r
g:
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	C = ag
	goto h
i:
	j = base.I32_wrap_i64(Z)
	ah = m.G0
	d = ah - 32
	m.G0 = d
	ai = 58
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ai)
	if 0 <= j {
		goto l
	}
	D = 45
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	E = j >> 31
	u = j ^ E - E
	aj = base.I32_div_u_s(u, int32(600))
	k = 48
	ak = aj + k
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ak)
	F = 60
	G = base.I32_div_u_s(u, F)
	v = 10
	al = base.I32_rem_u_s(G, v)
	am = al | k
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(am)
	H = u - G*F
	I = base.I32_div_u_s(H&255, v)
	an = I | k
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(an)
	ao = H - I*v | k
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(ao)
	l = 0
	m.StepsLeft = c - 1
	J = Fn5977(m, l0, d, 6, l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 24
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap
	if J == l {
		n = l
		goto d
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	aq = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = c - 1
	h = Fn6850(m, l0, 25541144, 8637760, d)
	a = m.M
	c = m.StepsLeft
	if h == K {
		n = l
		goto d
	}
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aW | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, h, 0, d)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	m.StepsLeft = c - 1
	Fn1206(m, h, 1, d)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h+32))) = base.I64_extend_i32_u(j) | -541165879296
	n = h
d:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	m.G0 = d + 32
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	r = B
	goto a
l:
	D = 43
	goto m
n:
	r = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 24
	aY = *(*int64)(unsafe.Add(a, uint32(ax+N)))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + N
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = c - 1
	aA = Fn6433(m, az, l0, b+32)
	a = m.M
	c = m.StepsLeft
	if aA != 0 {
		goto o
	}
	X = L
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	Y = X
	goto k
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aB&16 != 0 {
		goto q
	}
	m.StepsLeft = c - 1
	O = Fn5955(m, w, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	if O == 0 {
		goto r
	}
	x = b + 20
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aD&16 != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	Q = Fn5955(m, y, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if Q == 0 {
		goto u
	}
	R = b + 8
v:
	S = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	T = *(*int32)(unsafe.Add(a, uint32(aG+56)))
	aH = m.G0
	e = aH - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(T+936)+32))
	if o == S {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if p == q {
		i = o
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aI != aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aK&8 != 0 {
		goto w
	}
e:
	m.StepsLeft = c - 1
	aM = Fn5958(m, q, p)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		i = o
		goto c
	}
b:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	aN = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	g = Fn6850(m, l0, 25541144, 8637760, e)
	a = m.M
	c = m.StepsLeft
	if g == z {
		i = z
		goto c
	}
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	aa = -489626271744
	*(*int64)(unsafe.Add(a, uint32(e))) = aZ | aa
	m.StepsLeft = c - 1
	Fn1206(m, g, 0, e)
	a = m.M
	c = m.StepsLeft
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	*(*int64)(unsafe.Add(a, uint32(e))) = a0 | aa
	m.StepsLeft = c - 1
	Fn1206(m, g, 1, e)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	m.StepsLeft = c - 1
	Fn1585(m, T+968, e)
	a = m.M
	c = m.StepsLeft
	i = g
c:
	m.G0 = e + 16
	if i == 0 {
		A = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	A = 1
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = A
	V = aQ
	W = aR
x:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = U
	goto p
u:
	A = 0
	goto f
r:
	U = 0
	V = f
	W = P
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	x = b + 20
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	R = b + 8
	goto v
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aL&8 != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn8504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, f, Z, x, aa, ab, k, y, ac, z, c, l, A, s, ad int32
	var B, ae, C, D, n, E, t, u, F, af, G, H, I, J, K, L int32
	var N, d, e, O, ag, P, ah, Q, ai, R, aj, o, ak, al, am, an int32
	var S, ao, p, ap, T, g, aq, h, q, ar, v, w, U, r, V, as int32
	var i, W, X int32
	j = 0
	Y = m.G0
	f = Y - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z <= j {
		goto f
	}
	X = j
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return X
f:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m.StepsLeft = b - 1
	k = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+12, l1)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == x {
		i = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		i = j
		goto a
	}
	if y < 0 {
		goto h
	}
	c = y
i:
	l = l0 + 4
	A = 1
	s = 0
	m.StepsLeft = b - 1
	ad = Fn8754(m, l, c+A, -1, A, s, s)
	a = m.M
	b = m.StepsLeft
	if ad == s {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	ae = B&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ae)
	C = l0 + 10
	if B&2 != 0 {
		n = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != 0 {
		n = D
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	W = 0
j:
	X = W
	goto g
a:
	W = i
	goto j
c:
	if c <= 0 {
		goto d
	}
	E = c & 7
	if E == 0 {
		goto k
	}
	t = n
	u = k
	F = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(af)
	G = t + 2
	H = 1
	I = u + H
	J = F - H
	if J != 0 {
		t = G
		u = I
		F = J
		goto l
	}
	K = G
	L = I
	N = c & -8
m:
	if uint32(c) < 8 {
		goto d
	}
	d = K
	e = L
	O = N + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ag)
	P = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+P))) = uint16(ah)
	Q = 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	*(*uint16)(unsafe.Add(a, uint32(d+Q))) = uint16(ai)
	R = 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+R))) = uint16(aj)
	o = 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q))))
	*(*uint16)(unsafe.Add(a, uint32(d+o))) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+R))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(an)
	S = O - o
	if o < S {
		d = d + 16
		e = e + o
		O = S
		goto n
	}
d:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(n+c<<1))) = uint16(ao)
	if c == -2 {
		i = l
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if p&16 == 0 {
		i = l
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = p & 2
	if T != 0 {
		goto o
	}
	g = ap
p:
	if c == -1 {
		goto q
	}
	if c < g {
		goto r
	}
	U = g
s:
	r = U
t:
	if r <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	V = p | -32
v:
	as = V & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(as)
	i = l
	goto a
h:
	m.StepsLeft = b - 1
	z = Fn1018(m, k)
	a = m.M
	b = m.StepsLeft
	if z < -2 {
		goto b
	}
	c = z
	goto i
k:
	K = n
	L = k
	N = c
	goto m
o:
	g = 29
	goto p
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T != 0 {
		goto w
	}
	h = aq
x:
	if g <= 0 {
		w = h
		goto e
	}
	q = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if ar == 0 {
		w = q
		goto e
	}
	v = q + 2
	if uint32(v) < uint32(h+g<<1) {
		q = v
		goto y
	}
	w = v
e:
	r = (w - h) >> 1
	goto t
w:
	h = C
	goto x
r:
	U = c
	goto s
u:
	V = p&31 | r<<5
	goto v
}
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aX, V, W, aY, X, Y, aZ, z, n, f, q, Z, aa, A, B, H int32
	var I, ab, a0, t, ac, J, K, ad, ae, af, ag, ah, C, L, ai, D int32
	var aj, a1, N, ak, al, am, O, P, an, ao, ap, aq, ar, as, at, u int32
	var r, i, v, w, g, a2, Q, R, au, S, c, s, a3, o, a4, a5 int32
	var a6, av, aw, ax, a7, E, ay, F, e, h, az, aA, aB, d, a8, aC int32
	var aD, k, a9, ba, bb, aE, aF, aG, bc, x, y, T, aH, aI, G, aJ int32
	var p, aK, bd, aL, aM, aN, aO, l, aP, be, aQ, aR, bf, bg, aS, aT int32
	var aU, aV, aW, j, U int32
	if l2 < 0 {
		goto k
	}
	if l2 != 0 {
		goto h
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto m
	}
	W = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aY {
		j = W
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(X) < 32 {
		j = W
		goto a
	}
	U = X
i:
	m.StepsLeft = b
	return U&1 ^ 3
a:
	m.StepsLeft = b
	return j
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = l1
	n = l2
	f = aZ
	q = Y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= n {
		goto p
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if af != 0 {
		goto q
	}
	O = f
	P = q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	an = 1
	if 0 <= O {
		j = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(ao) < 32 {
		j = an
		goto a
	}
	U = ao
	goto i
k:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aX == 0 {
		goto l
	}
	goto h
m:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return 0
s:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	j = aW
	goto a
c:
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	u = ap
	r = aq
	i = ar
	v = as
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = i + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(g) <= 15 {
		goto t
	}
	if uint32(g) <= 31 {
		goto u
	}
	if g&1 != 0 {
		goto c
	}
	if uint32(g) < 162 {
		i = w
		goto f
	}
	aS = 3
	aT = 1
	if uint32(g) <= 251 {
		goto v
	}
	aU = w + int32(uint32(g)>>(uint(aT)%32))&aT + aS
w:
	if uint32(g) <= 215 {
		goto x
	}
	aV = aU
y:
	i = aV
	goto f
z:
	ap = A + 1
	aq = 0 - I
	ar = B
	as = ab
	at = aa
	goto j
p:
	if n != 0 {
		goto A
	}
	J = f
	K = q
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	ad = 1
	if 0 <= J {
		j = ad
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(ae) < 32 {
		j = ad
		goto a
	}
	U = ae
	goto i
A:
	Z = -1
	if Z <= f {
		goto C
	}
	aa = f
D:
	A = z
	B = q
	H = f
	I = 1 - n
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if H < 0 {
		goto z
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab != a0 {
		goto c
	}
	t = 1
	ac = I + t
	if ac != t {
		A = A + t
		B = B + t
		H = H - t
		I = ac
		goto E
	}
	J = f - n
	K = n + q
	goto B
C:
	aa = Z
	goto D
q:
	ag = -1
	if ag <= f {
		goto F
	}
	ah = f
G:
	C = z + 1
	L = f
	ai = af
	D = q
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = base.I32_extend8_s(ai)
	if L < 0 {
		goto I
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj != a1 {
		goto c
	}
	N = 1
	ak = L - N
	al = D + N
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if am != 0 {
		C = C + N
		L = ak
		ai = am
		D = al
		goto H
	}
	O = ak
	P = al
	goto r
F:
	ah = ag
	goto G
I:
	ap = C
	aq = n
	ar = D
	as = aj
	at = ah
	goto j
t:
	if g != 0 {
		goto J
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Q = a2
	R = i + 2
K:
	au = Q + 1
	if 5 <= Q {
		goto L
	}
	az = au
	aA = R
M:
	aB = az + 1
	d = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 == v {
		goto O
	}
	aI = d + 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(G) < 162 {
		p = aI
		goto g
	}
	if uint32(G) <= 215 {
		p = d + 3
		goto g
	}
	if uint32(G) <= 251 {
		p = d + 4
		goto g
	}
	aJ = 1
	p = aI + int32(uint32(G)>>(uint(aJ)%32))&aJ + 3
g:
	aK = aB - 1
	if 2 < aK {
		aB = aK
		d = p
		goto N
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bd == v {
		goto P
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = aN
Q:
	l = aO
d:
	if l == 0 {
		goto R
	}
	if r < 0 {
		goto S
	}
	if r == 0 {
		j = l
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aQ = r - 1
	aR = be
T:
	if l == 2 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = u + 1
	r = aQ
	i = bf
	v = base.I32_extend8_s(aR)
	goto f
J:
	Q = g
	R = w
	goto K
L:
	S = au
	c = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(S) >> 1)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v < a3 {
		goto V
	}
	E = S - s
	ay = c + 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(F) < 192 {
		e = E
		h = ay
		goto b
	}
	if uint32(F) <= 239 {
		e = E
		h = c + 3
		goto b
	}
	if uint32(F) <= 253 {
		e = E
		h = c + 4
		goto b
	}
	e = E
	h = ay + F&1 + 3
b:
	if 5 < e {
		S = e
		c = h
		goto U
	}
	az = e
	aA = h
	goto M
V:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(o) < 192 {
		goto W
	}
	if uint32(o) <= 239 {
		goto X
	}
	if uint32(o) <= 253 {
		goto Y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if o == 254 {
		e = s
		h = c + 5 + (av | (aw<<8 | ax<<16))
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	e = s
	h = c + 6 + (a7 | (aw<<16 | ax<<24 | av<<8))
	goto b
W:
	e = s
	h = c + 2 + o
	goto b
X:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = s
	h = a4 | o<<8 + c - 49149
	goto b
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = s
	h = a5 | (o<<16 | a6<<8) + c - 15728636
	goto b
O:
	aC = 1
	aD = d + aC
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if k&aC != 0 {
		goto Z
	}
	if uint32(k) <= 161 {
		goto aa
	}
	if uint32(k) <= 215 {
		goto ab
	}
	if uint32(k) <= 251 {
		goto ac
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if k == 252 {
		goto ad
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	x = bc | (aF<<16 | aG<<24 | aE<<8)
	y = d + 6
e:
	T = x + y
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(aH) < 32 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	l = aH&1 ^ 3
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	l = 2
	goto d
aa:
	x = int32(uint32(k)>>1) - 16
	y = d + 2
	goto e
ab:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	x = a9 + k<<7 - 20736
	y = d + 3
	goto e
ac:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	x = ba | (k<<15 + bb<<8) - 7077888
	y = d + 4
	goto e
ad:
	x = aF<<8 | aG<<16 | aE
	y = d + 5
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	l = 1
	goto d
P:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(aM) < 32 {
		aO = aL
		goto Q
	}
	l = aM&1 ^ 3
	goto d
R:
	m.StepsLeft = b
	return 0
S:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aP == 0 {
		j = l
		goto a
	}
	aQ = r
	aR = aP
	goto T
u:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if v != bg {
		goto c
	}
	z = u
	n = r
	f = g - 17
	q = i + 2
	goto o
v:
	aU = i + aS
	goto w
x:
	aV = i + 2
	goto y
}
func Fn8556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, A, k, B, C, D, d, e, l, c, n, b, o, p, g, q int32
	var r, h, s, t, E, u, F, G, i, v, w, x, H, y, I, J int32
	var f, z int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		d = 3596
		goto a
	}
	if 919551 < uint32(l0) {
		d = 13540
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[110]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+C<<1)+uint32(_consts[109]))))
	d = l0&31 + D<<2
a:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[109]))))
	if e&8 == 0 {
		goto f
	}
	l = int32(uint32(e)>>3) & 8190
	c = l + 25593970
	n = int32(*(*int16)(unsafe.Add(a, uint32(l)+uint32(_consts[111]))))
	b = n & 65535
	if n < 0 {
		goto g
	}
	if b&128 == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b&127)+uint32(_consts[112]))))
	p = 2
	if b&256 != 0 {
		goto h
	}
	g = c + o<<1
i:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	r = int32(uint32(q)>>4) & 15
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + q&15<<1 + 2
	return r
j:
	return l0 ^ -1
c:
	if l0 == f {
		goto k
	}
	z = j
l:
	return z ^ f
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[109]))))
	d = l0&31 + A<<2
	goto a
e:
	if uint32(l0) < 56320 {
		goto m
	}
	k = 0
n:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+k)+uint32(_consts[109]))))
	d = l0&31 + B<<2
	goto a
m:
	k = 640
	goto n
f:
	if e&2 == 0 {
		f = l0
		goto c
	}
	f = l0 + base.I32_extend16_s(e)>>7
	goto c
b:
	if b&512 != 0 {
		goto o
	}
	h = 0
	if base.B2i32(e&2 == h)|base.B2i32(b&16 == h) == h {
		goto p
	}
	if b&2 != 0 {
		goto q
	}
	if b&1 == 0 {
		goto j
	}
	w = 0
r:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(w)%32))^int64(int32(-1)))&b)+uint32(_consts[112]))))
	if b&256 == 0 {
		goto s
	}
	y = c + x<<2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	f = I<<16 | J
	goto c
g:
	if l2&7 == 0 {
		goto t
	}
	if l0 == 73 {
		goto u
	}
	if l0 != 304 {
		goto b
	}
	return 105
t:
	if l0 == 73 {
		goto v
	}
	if l0 != 304 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25592320
	return 2
v:
	return 105
u:
	return 305
h:
	g = c + o<<(uint(p)%32) + p
	goto i
o:
	return l0 ^ -1
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[112]))))
	t = 0
	if b&256 == t {
		goto w
	}
	u = c + s<<2
	F = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	i = F<<16 | G
x:
	if b&1024 != 0 {
		goto y
	}
	v = i
z:
	return l0 + v
w:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+s<<1))))
	i = E
	goto x
y:
	v = t - i
	goto z
q:
	w = 1
	goto r
s:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+x<<1))))
	f = H
	goto c
k:
	z = -1
	goto l
}
func Fn8594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, O, c, P, x, y, Q, n, R, S, T, e, U, V, z, i int32
	var A, o, j, f, p, q, r, k, W, B, X, Y, s, g, h, C int32
	var Z, t, D, u, d, aa, E, F, ab, G, H, I, J, l, K, v int32
	var L, N int32
	w = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w < P {
		goto a
	}
	if l4&2 != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y|base.B2i32(3 < uint32(l4)) != 0 {
		n = y
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn8595(m, l0, l1, Q)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(v == 0)|base.B2i32(v == e) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
e:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if L != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto c
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
f:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S < R {
		goto o
	}
p:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, c+16)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = V & 2147483647
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = base.I32_rem_s(i^67108864, A)
	j = o
	f = -1
	p = A
	q = w
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = z + j*12
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == k {
		goto r
	}
	if 0 <= k {
		g = f
		h = p
		goto h
	}
	if f < 0 {
		goto s
	}
	s = f
t:
	if k == -2147483647 {
		u = s
		goto i
	}
	g = s
	h = p
h:
	if q == 0 {
		goto u
	}
	t = q
v:
	D = base.I32_rem_s(j+t, h)
	if D != o {
		j = D
		f = g
		p = h
		q = t
		goto q
	}
	if 0 <= g {
		u = g
		goto i
	}
	if k != -2147483647 {
		goto l
	}
	u = o
i:
	d = z + u*12
w:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= aa {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if F != ab {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x == 0 {
		goto k
	}
	n = x
	goto b
o:
	m.StepsLeft = b - 1
	Fn8592(m, l1, l5)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < T {
		goto a
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		d = r
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = f
	h = Y
	goto h
s:
	s = j
	goto t
u:
	C = 1
	Z = base.I32_rem_s(i, h-C)
	t = Z + C
	goto v
m:
	N = 0
	if base.B2i32(l == N)|base.B2i32(l == n) == N {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto n
x:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn8671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, e, E, F, r, s, G, H, t, I, c, u, J, K, L int32
	var N, O, h, d, P, v, i, w, x, Q, y, R, S, j, z, T int32
	var A, g, k, l, B, C, n, o, p, U int32
	var q int64
	f = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = Fn8667(m, l0, E)
	a = m.M
	b = m.StepsLeft
	if F == f {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	s = r << 2
	if s != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if t == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if L|N != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v <= 0 {
		goto d
	}
	i = 0
	w = v
	x = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(Q+i)))
	if y != 0 {
		goto m
	}
	j = w
n:
	z = x + 1
	if z < j {
		i = i + 4
		w = j
		x = z
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
c:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return l0
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, G, H, s)
	goto f
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if A == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto o
	}
p:
	l = g << 1
	B = l + 2
	if B == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	if n == 0 {
		goto a
	}
	o = n
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	p = 0
	if base.B2i32(l == p)|base.B2i32(g <= p) == p {
		goto s
	}
t:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(o+g<<1))) = uint16(U)
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = b - 1
	Fn8931(m, c, J, e+12)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K <= 0 {
		goto b
	}
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	m.StepsLeft = b - 1
	u = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	m.StepsLeft = b - 1
	Fn8930(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
j:
	if h != 25542640 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto k
v:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto w
m:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = S
	goto n
o:
	if k != 25542640 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto p
x:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto y
q:
	C = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	o = C
	goto r
s:
	base.MemoryCopy(m, o, A, l)
	goto t
}
func Fn8750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, F, h, G, i, H, j, I, J, k, K, l, L, n int32
	var d, N, o, p, q, O, r, P, Q, R, S, T, U, V, s, c int32
	var t, e, u, f, v, w, W, x, y, z, X, Y, A, B, C, Z int32
	var aa, ab, ac int32
	if l0 == l1 {
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	g = D & 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if E&1 != 0 {
		goto h
	}
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	l = K - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = L - 4
	if n == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
c:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(d) <= 31 {
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	switch o & 31 {
	case 0:
		goto e
	default:
	case 2:
		goto j
	case 4:
		goto k
	case 8:
		goto l
	}
f:
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
b:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l0
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	goto a
h:
	if g == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = F - 4
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	i = G - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = H - 4
	if j == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
d:
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto a
i:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(N)
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = base.I32_extend16_s(o)
	if s < 0 {
		goto m
	}
	c = s >> 5
n:
	if 30 <= c {
		goto o
	}
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	if c <= 0 {
		C = w
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = W
q:
	y = c << 1
	if y != 0 {
		goto r
	}
s:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if 1023 < uint32(c) {
		goto t
	}
	C = B
p:
	Z = C&31 | c<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Z)
	goto a
l:
	if l2 == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	if 0 <= base.I32_extend16_s(d) {
		goto b
	}
	goto g
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = O - 4
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	S = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if 0 <= S {
		goto b
	}
	goto g
j:
	p = base.I32_extend16_s(d) >> 5 << 1
	if p == 0 {
		goto b
	}
	q = 6
	base.MemoryCopy(m, l0+q, l1+q, p)
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	aa = B | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aa)
	goto a
m:
	c = V
	goto n
o:
	if 2147483637 < uint32(c) {
		goto f
	}
	t = (c<<1 + 21) & -16
	m.StepsLeft = b - 1
	e = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto f
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	f = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	v = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(t-f) >> (uint(u) % 32))
	x = v
	goto q
r:
	if 29 < c {
		goto u
	}
	z = l0 + 6
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if Y&2 != 0 {
		goto w
	}
	A = X
x:
	base.MemoryCopy(m, z, A, y)
	goto s
u:
	z = x
	goto v
w:
	A = l1 + 6
	goto x
}
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, F, c, G, H, I, J, d, K, k, L, t, N, O, P, u int32
	var Q, R, l, S, f, v, T, U, w, V, W, X, Y, e, Z, x int32
	var g, aa, y, z, n, o, p, ab, ac, ad, q, A, h, ae, B, r int32
	var C, i, D, af, ag, j, ah, E int32
	s = 0
	F = m.G0
	c = F - 240
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s < G {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H + 20
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d != 0 {
		goto e
	}
	k = s
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = L
	t = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, N, l1, k^t, l3)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto b
	}
	u = 0
	base.MemoryFill(m, c+128, u, int32(104))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+221)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	*(*uint8)(unsafe.Add(a, uint32(c)+220)) = uint8(base.B2i32(S == u))
	f = l & 268435455
	switch int32(uint32(l) >> 28) {
	case 0, 1, 3, 6, 7, 14:
		e = t
		goto a
	case 2:
		goto g
	case 4, 8:
		goto h
	case 5, 9:
		goto i
	default:
	}
	e = 0
a:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = e
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		goto j
	}
k:
	z = c + 16
	n = 0
	base.MemoryFill(m, z, n, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	o = c + 128
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == n {
		q = o
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 0 {
		q = o
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn8850(m, o, p, z, c+12)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ad {
		goto l
	}
	q = ac
c:
	m.StepsLeft = b - 1
	Fn8853(m, q, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A != 0 {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	C = 0
	if base.B2i32(r == C)|base.B2i32(r == 25542640) == C {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = 0
	if base.B2i32(i == 25542640)|base.B2i32(i == D)|base.B2i32(i == c+36) == D {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if af != 19700503 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ag != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+16)
	a = m.M
	b = m.StepsLeft
d:
	j = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = ah - 1
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if E != 0 {
		j = E
		goto s
	}
b:
	m.G0 = c + 240
	m.StepsLeft = b
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)+68))
	k = base.B2i32(K <= 0)
	goto f
i:
	X = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+f<<1))))
	e = Y
	goto a
g:
	w = 0
	if f == w {
		e = w
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+f<<2))))
	e = W
	goto a
h:
	v = 0
	if f == v {
		e = v
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = *(*int32)(unsafe.Add(a, uint32(T+f<<2)))
	e = U
	goto a
j:
	g = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aa + 1
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y != 0 {
		g = y
		goto t
	}
	goto k
m:
	h = A
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ae - 1
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B != 0 {
		h = B
		goto u
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn8905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, w, V, x, W, X, Y, y, q, i, z, Z, A, d int32
	var r, B, C, aa, D, ab, E, F, ac, e, f, G, ad, s, g, t int32
	var c, ae, H, u, I, j, af, J, K, L, N, O, k, l, P, n int32
	var ag, Q, o, ah, R, v, S, ai, aj, p int32
	_ = W
	h = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	m.StepsLeft = b - 1
	w = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if w == h {
		p = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < V {
		p = h
		goto b
	}
	x = 0
	m.StepsLeft = b - 1
	W = Fn8750(m, l0+4, w, x)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < X {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if y < 0 {
		goto g
	}
	q = y >> 5
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i <= q {
		goto i
	}
	D = i
j:
	if l1 != 0 {
		goto k
	}
	e = D
l:
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto m
	}
	G = 1
n:
	if G == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if s < 0 {
		goto o
	}
	g = s >> 5
p:
	t = g & (g >> 31)
	c = g - t
	if e < c {
		goto a
	}
	if c <= 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s&2 != 0 {
		goto q
	}
	H = ae
r:
	u = t<<1 + H
	I = 1
	if c&I == 0 {
		goto s
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(j) <= 127 {
		goto t
	}
u:
	J = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	K = 1
	L = u + 2
	N = f + K
	O = c - K
w:
	if t+I == g {
		goto c
	}
	k = L
	l = N
	P = O + 2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(n) <= 127 {
		goto y
	}
z:
	Q = 0
A:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Q)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if uint32(o) <= 127 {
		goto B
	}
d:
	R = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(R)
	v = 2
	S = P - v
	if v < S {
		k = k + 4
		l = l + v
		P = S
		goto x
	}
c:
	if uint32(e) <= uint32(c) {
		goto a
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(ai)
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = aj
b:
	m.StepsLeft = b
	return p
f:
	m.StepsLeft = b
	return 0
g:
	q = Y
	goto h
i:
	z = q + 1
	Z = base.I32_div_s(i, int32(2))
	A = Z + i
	if A < z {
		goto D
	}
	d = A
E:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	B = l0 + 68
	if base.B2i32(r == B)|base.B2i32(r == 25542640) == 0 {
		goto F
	}
G:
	if d == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
D:
	d = z
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto G
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		p = h
		goto b
	}
	D = d
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 25542640
	goto e
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if E < 0 {
		goto I
	}
	F = E >> 5
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = ac
	goto l
I:
	F = ab
	goto J
m:
	G = f
	goto n
o:
	g = ad
	goto p
q:
	H = l0 + 10
	goto r
s:
	L = u
	N = f
	O = c
	goto w
t:
	af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[113])))
	if int32(uint32(af)>>(uint(j)%32))&1 != 0 {
		J = j
		goto v
	}
	goto u
y:
	ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[113])))
	if int32(uint32(ag)>>(uint(n)%32))&1 != 0 {
		Q = n
		goto A
	}
	goto z
B:
	ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>3)&8188)+uint32(_consts[113])))
	if int32(uint32(ah)>>(uint(o)%32))&1 != 0 {
		R = o
		goto C
	}
	goto d
	goto d
}
func Fn8916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, f, i, t, u, n, v, o, j, w, p, Q, x, q, y, e int32
	var k, r, z, A, B, C, R, S, D, E, g, F, l, s, G, H int32
	var I, J, T, K, L, N, h, O, U, P, d int32
	if l1 == 0 {
		d = l0
		goto a
	}
	if l0 == 0 {
		goto b
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if c == 0 {
		d = l0
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+2)))
	if i|base.B2i32(c&63488 == 55296) == 0 {
		goto f
	}
	if f&65535 == 0 {
		goto b
	}
	o = c & 64512
	if i == 0 {
		goto g
	}
	if o == 56320 {
		goto h
	}
	g = l0
	F = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F&65535 != c {
		goto d
	}
	l = 2
	s = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint32(g+l))))
	if G == 0 {
		goto b
	}
	if G != s&65535 {
		goto d
	}
	H = 2
	I = l + H
	J = int32(*(*uint16)(unsafe.Add(b, uint32(l1+l+H))))
	if J != 0 {
		l = I
		s = J
		goto j
	}
	if s&64512 != 55296 {
		d = g
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(b, uint32(g+I))))
	if T&64512 != 56320 {
		d = g
		goto a
	}
d:
	K = g + 2
	L = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if L != 0 {
		g = K
		F = L
		goto i
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
f:
	if f&65535 == c {
		d = l0
		goto a
	}
	t = l0
	u = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u&65535 == 0 {
		goto b
	}
	n = t + 2
	v = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if v != c {
		t = n
		u = v
		goto k
	}
	d = n
	goto a
l:
	if f&65535 == c {
		d = l0
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if N == 0 {
		goto b
	}
	h = l0
	O = N
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == O&65535 {
		goto n
	}
e:
	P = int32(*(*uint16)(unsafe.Add(b, uint32(h+4))))
	if P != 0 {
		h = h + 2
		O = P
		goto m
	}
	goto b
g:
	if o == 56320 {
		goto l
	}
	j = l0
	w = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = j + 2
	if c != w&65535 {
		goto p
	}
	if o != 55296 {
		d = j
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	if x&64512 != 56320 {
		d = j
		goto a
	}
	q = x
q:
	if q&65535 != 0 {
		j = p
		w = q
		goto o
	}
	goto b
p:
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	q = Q
	goto q
h:
	y = f
	e = l0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y&65535 != c {
		goto c
	}
	k = 2
	r = i
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(k+e))))
	if z == 0 {
		goto b
	}
	if z != r&65535 {
		goto c
	}
	A = 2
	B = k + A
	C = int32(*(*uint16)(unsafe.Add(b, uint32(l1+k+A))))
	if C != 0 {
		k = B
		r = C
		goto s
	}
	if l0 != e {
		goto t
	}
u:
	if r&64512 != 55296 {
		goto v
	}
	S = int32(*(*uint16)(unsafe.Add(b, uint32(B+e))))
	if S&64512 != 56320 {
		m.StepsLeft = a
		return e
	}
c:
	D = e + 2
	E = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if E != 0 {
		y = E
		e = D
		goto r
	}
	goto b
t:
	R = int32(*(*uint16)(unsafe.Add(b, uint32(e-2))))
	if R&64512 == 55296 {
		goto c
	}
	goto u
v:
	m.StepsLeft = a
	return e
w:
	d = h + 2
	goto a
n:
	U = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if U&64512 != 55296 {
		goto w
	}
	goto e
	goto e
}
func Fn8947(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aT, c, aU, X, aV, w, aW, Y, aX, aY, Z, aa, aZ, e, a0 int32
	var O, d, ab, a1, j, a2, P, ac, ad, ae, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, af, o, bf, k, bg, Q, ag, ah, ai, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, p, bt, n, aj, bu int32
	var l, bv, R, ak, al, am, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, s, f, S, bI, bJ, g, q, x, i, bK, y, bL, bM, u int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, h, r, bW, z, v, an, bX int32
	var A, ao, bY, bZ, ap, b0, aq, ar, T, B, b1, as, at, au, av, aw int32
	var C, D, ax, E, b2, ay, F, b3, az, U, aA, b4, b5, aB, aC, aD int32
	var b6, b7, b8, G, aE, H, b9, aF, V, aG, I, aH, aI, ca, cb, aJ int32
	var J, cc, aK, W, aL, K, aM, aN, cd, ce, aO, aP, cf, aQ, L, cg int32
	var aR, N, ch, aS int32
	var ci, cj int64
	_, _ = ba, be
	t = 0
	aT = m.G0
	c = aT - 208
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = t
	m.StepsLeft = b - 1
	aU = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 149
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0
	ci = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ci
	X = c + 196
	m.StepsLeft = b - 1
	Fn8640(m, c+16, c+28, 1, X)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if t < aV {
		N = t
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 93
	aW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = c + 84
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25857811
	cj = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cj
	m.StepsLeft = b - 1
	Fn8629(m, aW, c+Y, c+200, X)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if aX <= w {
		goto q
	}
r:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aa
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e = c + 196
	m.StepsLeft = b - 1
	Fn8518(m, c+28, aZ, 1, e)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if a0 <= aa {
		goto s
	}
	aP = w
t:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cf == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aQ == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
i:
	L = aP
u:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if cg == 0 {
		N = L
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aR == 25542640 {
		N = L
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	N = L
e:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if ch == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aS == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = c + 208
	m.StepsLeft = b
	return N
q:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Z = Fn8963(m, aY)
	a = m.M
	b = m.StepsLeft
	if Z != -1 {
		L = Z
		goto u
	}
	goto r
s:
	O = 0
	m.StepsLeft = b - 1
	d = Fn8848(m, O, O, 8536756, 2, e)
	a = m.M
	b = m.StepsLeft
	ab = 8536838
	a1 = m.G0
	j = a1 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	if e == O {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < a2 {
		goto b
	}
	if d == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(P&-268435456 != 536870912)&base.B2i32(P&-536870912 != 1073741824) == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
b:
	m.G0 = j + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = 0
	bf = m.G0
	k = bf - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	if e == o {
		p = o
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bg {
		p = o
		goto c
	}
	if d == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(Q&-268435456 != 536870912)&base.B2i32(Q&-536870912 != 1073741824) == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	p = o
c:
	m.G0 = k + 16
	if d == 0 {
		f = p
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bt != 2 {
		f = p
		goto k
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = n
	aj = 8578618
	bu = m.G0
	l = bu - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	if e == n {
		s = n
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bv {
		s = n
		goto d
	}
	if d == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(R&-268435456 != 536870912)&base.B2i32(R&-536870912 != 1073741824) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	s = n
d:
	m.G0 = l + 16
	f = s
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = S
	bI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(S)
	if f == S {
		G = -1
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < bJ {
		G = -1
		goto l
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = g
	q = c + 84
	x = c + 200
	i = c + 196
	bK = m.G0
	y = bK - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	if i == g {
		h = g
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < bL {
		h = g
		goto a
	}
	if f == 0 {
		goto B
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if bM <= g {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch int32(uint32(u) >> 28) {
	case 0, 6:
		goto D
	case 1, 7, 14:
		goto E
	case 2, 4, 5:
		goto F
	case 3:
		goto G
	case 8, 9:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 5
	h = g
a:
	m.G0 = y + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < bW {
		goto f
	}
	z = h
	v = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v < 0 {
		goto J
	}
	if v == 0 {
		goto m
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	A = bX
	ao = v - 1
K:
	if uint32(A&65535) <= 127 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = 26
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	b8 = Fn8963(m, b7)
	a = m.M
	b = m.StepsLeft
	G = b8
l:
	if f == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aE != 0 {
		goto O
	}
P:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = 0
	if base.B2i32(V == aG)|base.B2i32(V == 25542640) == aG {
		goto Q
	}
R:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = 0
	if base.B2i32(I == 25542640)|base.B2i32(I == aH)|base.B2i32(I == f+20) == aH {
		goto S
	}
T:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI
	ca = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(ca != 19700503) != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if cb != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
g:
	if d == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aJ != 0 {
		goto U
	}
V:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = 0
	if base.B2i32(W == aL)|base.B2i32(W == 25542640) == aL {
		goto W
	}
X:
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = 0
	if base.B2i32(K == 25542640)|base.B2i32(K == aM)|base.B2i32(K == d+20) == aM {
		goto Y
	}
Z:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	cd = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(cd != 19700503) != 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if ce != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
h:
	if G != -1 {
		goto aa
	}
	aO = 0
ab:
	aP = aO
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto b
w:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = j + 8
	m.StepsLeft = b - 1
	ae = Fn8891(m, ac+20, P, j+4, ad)
	a = m.M
	b = m.StepsLeft
	if ae == -1 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	be = Fn8846(m, ac, ae, bb, -1, bc, bd, 0, d, e)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if a3 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	a4 = Fn8856(m, d, ad, j+12, e)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < a5 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	ba = Fn8846(m, a4, a6, a7, -1, a8, a9, 0, d, e)
	a = m.M
	b = m.StepsLeft
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	p = o
	goto c
y:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = k + 8
	m.StepsLeft = b - 1
	ai = Fn8891(m, ag+20, Q, k+4, ah)
	a = m.M
	b = m.StepsLeft
	if ai == -1 {
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	br = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	bs = Fn8846(m, ag, ai, bp, -1, bq, br, 0, o, e)
	a = m.M
	b = m.StepsLeft
	p = bs
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	p = o
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if bh == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bi = Fn8856(m, d, ah, k+12, e)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bj {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	bo = Fn8846(m, bi, bk, bl, -1, bm, bn, 0, o, e)
	a = m.M
	b = m.StepsLeft
	p = bo
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	s = n
	goto d
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = l + 8
	m.StepsLeft = b - 1
	am = Fn8891(m, ak+20, R, l+4, al)
	a = m.M
	b = m.StepsLeft
	if am == -1 {
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	bH = Fn8846(m, ak, am, bE, -1, bF, bG, 0, n, e)
	a = m.M
	b = m.StepsLeft
	s = bH
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	s = n
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if bw == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bx = Fn8856(m, d, al, l+12, e)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < by {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	bD = Fn8846(m, bx, bz, bA, -1, bB, bC, 0, n, e)
	a = m.M
	b = m.StepsLeft
	s = bD
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	h = g
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	h = g
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
	h = g
	goto a
G:
	m.StepsLeft = b - 1
	bV = Fn8843(m, f, u, g, x, i)
	a = m.M
	b = m.StepsLeft
	h = bV
	goto a
H:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	bT = Fn8894(m, bS+20, u, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bU = Fn8843(m, f, bT, g, x, i)
	a = m.M
	b = m.StepsLeft
	h = bU
	goto a
F:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	bQ = Fn8892(m, bP+20, u, g, y+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bR = Fn8843(m, f, bQ, g, x, i)
	a = m.M
	b = m.StepsLeft
	h = bR
	goto a
D:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	bO = Fn8876(m, bN+20, u, x)
	a = m.M
	b = m.StepsLeft
	h = bO
	goto a
f:
	goto N
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	ap = 0
	m.StepsLeft = b - 1
	b0 = Fn8438(m, q, r+bZ+1, ap, i)
	a = m.M
	b = m.StepsLeft
	if b0 == ap {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 < r {
		goto af
	}
	aB = ar
	aC = aq
ag:
	aD = r + aC
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aD
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+aB))) = uint8(b6)
	goto f
J:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if an != 0 {
		A = an
		ao = v
		goto K
	}
	goto m
L:
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[113])))
	if int32(uint32(bY)>>(uint(A)%32))&1 != 0 {
		z = z + 2
		v = ao
		goto I
	}
	goto M
af:
	T = ar + aq
	if r&1 != 0 {
		goto ah
	}
	au = h
	av = T
	aw = r
ai:
	if r != 1 {
		goto aj
	}
ak:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = b5
	aC = b4
	goto ag
ah:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(B) <= 127 {
		goto al
	}
am:
	as = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(as)
	at = 1
	au = h + 2
	av = T + at
	aw = r - at
	goto ai
al:
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&8188)+uint32(_consts[113])))
	if int32(uint32(b1)>>(uint(B)%32))&1 != 0 {
		as = B
		goto an
	}
	goto am
aj:
	C = au
	D = av
	ax = aw + 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(E) <= 127 {
		goto ap
	}
aq:
	ay = 0
ar:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ay)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(C+2))))
	if uint32(F) <= 127 {
		goto as
	}
at:
	az = 0
au:
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(az)
	U = 2
	aA = ax - U
	if U < aA {
		C = C + 4
		D = D + U
		ax = aA
		goto ao
	}
	goto ak
ap:
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[113])))
	if int32(uint32(b2)>>(uint(E)%32))&1 != 0 {
		ay = E
		goto ar
	}
	goto aq
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8188)+uint32(_consts[113])))
	if int32(uint32(b3)>>(uint(F)%32))&1 != 0 {
		az = F
		goto au
	}
	goto at
O:
	H = aE
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = b9 - 1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aF != 0 {
		H = aF
		goto av
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	J = aJ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)+64))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = cc - 1
	aK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aK != 0 {
		J = aK
		goto aw
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	aO = G
	goto ab
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R int64
	var aK, D, aL, S, aM, T, aN, E, F, aO, c, G, p, U, aP, aQ int32
	var V, d, aR, q, H, W, aS, e, r, X, aT, h, Y, Z, aU, aa int32
	var ab, ac, aV, ad, aW, aX, s, t, I, u, aY, aZ, a0, a1, a2, v int32
	var a3, a4, ae, a5, af, i, j, a6, f, ag, a7, g, w, ah, a8, k int32
	var ai, aj, a9, ak, al, am, ba, an, bb, bc, x, y, J, z, bd, be int32
	var bf, bg, bh, A, bi, bj, ao, bk, ap, l, B, bl, aq, bm, n, ar int32
	var bn, bo, bp, bq, K, br, bs, as, L, at, C, bt, au, N, av, bu int32
	var bv, bw, bx, by, aw, ax, bz, bA, o, ay, bB, bC, bD, bE, O, bF int32
	var bG, az, P, Q int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ float64
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aK {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn9140(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aL {
		goto a
	}
	if l3 < D {
		goto p
	}
	T = l2 + 1
	if T < l2 {
		goto q
	}
	m.StepsLeft = b - 1
	aN = Fn9140(m, l1, T, l4)
	a = m.M
	b = m.StepsLeft
	E = aN
	F = D
r:
	if base.B2i32(l3 < E)&base.B2i32(F <= l3) == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aO {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 1
	m.StepsLeft = b - 1
	p = Fn9135(m, c, base.F64_convert_i32_s(F+G), G, l4)
	a = m.M
	b = m.StepsLeft
	U = 0
	m.StepsLeft = b - 1
	aP = Fn9135(m, c, base.F64_convert_i32_s(E+G), U, l4)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U < aQ {
		goto a
	}
	V = 0
	m.StepsLeft = b - 1
	d = Fn9135(m, c, base.F64_convert_i32_s(l3+1), V, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	aR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if V < aR {
		goto a
	}
	aA = base.F64_div(base.F64_convert_i32_s(d-p), float64(29.530588853))
	if base.F64_ge(aA, float64(0)) != 0 {
		goto s
	}
	aB = float64(-0.5)
t:
	q = base.I32_trunc_sat_f64_s(base.F64_add(aA, aB))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aC = base.F64_div(base.F64_convert_i32_s(aP-p), float64(29.530588853))
	if base.F64_ge(aC, float64(0)) != 0 {
		goto u
	}
	aD = float64(-0.5)
v:
	H = base.I32_trunc_sat_f64_s(base.F64_add(aC, aD))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(base.B2i32(H == 12))
	W = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if W < aS {
		i = W
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if X != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 5111
	*(*int32)(unsafe.Add(a, _consts[115])) = 1363
	m.StepsLeft = b - 1
	h = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	j = aa
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a6 {
		goto a
	}
	if l3 < j {
		goto z
	}
	aq = j
A:
	if H != 12 {
		C = q
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bm {
		goto B
	}
	n = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n < p {
		goto D
	}
	ar = 1
	m.StepsLeft = b - 1
	bn = Fn9145(m, c, n, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn9135(m, c, base.F64_convert_i32_s(n+25), ar, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bp = Fn9145(m, c, bo, l4)
	a = m.M
	b = m.StepsLeft
	if bn == bp {
		goto E
	}
F:
	K = 0
	m.StepsLeft = b - 1
	br = Fn9135(m, c, base.F64_convert_i32_s(n-25), K, l4)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bs <= K {
		n = br
		goto C
	}
	as = K
G:
	L = as
h:
	if L == 0 {
		C = q
		goto g
	}
	at = q - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	C = at
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bt {
		goto a
	}
	if C <= 0 {
		goto H
	}
I:
	au = 0
	aI = base.F64_div(base.F64_convert_i32_s(d-aq), float64(29.530588853))
	if base.F64_ge(aI, float64(0)) != 0 {
		goto J
	}
	aJ = float64(-0.5)
K:
	N = base.I32_trunc_sat_f64_s(base.F64_add(aI, aJ))
	if N < 0 {
		goto L
	}
	av = N
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	if H != 12 {
		Q = au
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bu <= 0 {
		goto N
	}
	aw = 0
O:
	if aw == 0 {
		Q = au
		goto i
	}
	ax = 0
	m.StepsLeft = b - 1
	bz = Fn9135(m, c, base.F64_convert_i32_s(d-25), ax, l4)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ax < bA {
		goto P
	}
	o = bz
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o < p {
		goto R
	}
	ay = 1
	m.StepsLeft = b - 1
	bB = Fn9145(m, c, o, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bC = Fn9135(m, c, base.F64_convert_i32_s(o+25), ay, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bD = Fn9145(m, c, bC, l4)
	a = m.M
	b = m.StepsLeft
	if bB == bD {
		goto S
	}
j:
	O = 0
	m.StepsLeft = b - 1
	bF = Fn9135(m, c, base.F64_convert_i32_s(o-25), O, l4)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bG <= O {
		o = bF
		goto Q
	}
	az = O
T:
	P = az
k:
	Q = base.B2i32(P == 0)
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Q)
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return
p:
	S = l2 - 1
	if !(S < l2) {
		goto d
	}
	m.StepsLeft = b - 1
	aM = Fn9140(m, l1, S, l4)
	a = m.M
	b = m.StepsLeft
	E = D
	F = aM
	goto r
s:
	aB = float64(0.5)
	goto t
u:
	aD = float64(0.5)
	goto v
b:
	j = i
	goto e
l:
	m.StepsLeft = b - 1
	ac = Fn8593(m, ab, l2)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aV {
		goto U
	}
	if ac != 0 {
		i = ac
		goto b
	}
	ad = l2 - 1
	if l2 <= ad {
		goto V
	}
	m.StepsLeft = b - 1
	aW = Fn9140(m, l1, ad, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aX = Fn9140(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	s = 0
	t = 1
	m.StepsLeft = b - 1
	I = Fn9135(m, e, base.F64_convert_i32_s(aW+t), t, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn9135(m, e, base.F64_convert_i32_s(I+25), t, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn9135(m, e, base.F64_convert_i32_s(aX+t), s, l4)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s < aZ {
		i = s
		goto b
	}
	aE = base.F64_div(base.F64_convert_i32_s(aY-I), float64(29.530588853))
	if base.F64_ge(aE, float64(0)) != 0 {
		goto W
	}
	aF = float64(-0.5)
X:
	if base.I32_trunc_sat_f64_s(base.F64_add(aE, aF)) != 12 {
		v = u
		goto m
	}
	m.StepsLeft = b - 1
	a0 = Fn9141(m, e, I, l4)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	a2 = Fn9135(m, e, base.F64_convert_i32_s(u+25), 1, l4)
	a = m.M
	b = m.StepsLeft
	v = a2
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a3 {
		i = s
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn9164(m, a4, l2, v, l4)
	a = m.M
	b = m.StepsLeft
	ae = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a5 <= ae {
		goto aa
	}
	af = ae
ab:
	i = af
	goto b
w:
	aT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ab = aT
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25866080
	Y = 0
	m.StepsLeft = b - 1
	Z = Fn8588(m, 5112, 4746, Y, 3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aU <= Y {
		ab = Z
		goto l
	}
	m.StepsLeft = b - 1
	Fn9166(m, h)
	a = m.M
	b = m.StepsLeft
	goto y
U:
	j = 0
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = 0
	goto e
W:
	aF = float64(0.5)
	goto X
Y:
	m.StepsLeft = b - 1
	a1 = Fn9141(m, e, u, l4)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		v = u
		goto m
	}
	goto Z
aa:
	af = v
	goto ab
z:
	f = l2 - 1
	if l2 <= f {
		goto d
	}
	ag = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag < a7 {
		l = ag
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if ah != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 5111
	*(*int32)(unsafe.Add(a, _consts[115])) = 1363
	m.StepsLeft = b - 1
	k = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
ae:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	B = ak
f:
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bl {
		goto a
	}
	aq = B
	goto A
c:
	B = l
	goto f
n:
	m.StepsLeft = b - 1
	am = Fn8593(m, al, f)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ba {
		goto af
	}
	if am != 0 {
		l = am
		goto c
	}
	an = f - 1
	if f <= an {
		goto ag
	}
	m.StepsLeft = b - 1
	bb = Fn9140(m, l1, an, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bc = Fn9140(m, l1, f, l4)
	a = m.M
	b = m.StepsLeft
	x = 0
	y = 1
	m.StepsLeft = b - 1
	J = Fn9135(m, g, base.F64_convert_i32_s(bb+y), y, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn9135(m, g, base.F64_convert_i32_s(J+25), y, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bd = Fn9135(m, g, base.F64_convert_i32_s(bc+y), x, l4)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x < be {
		l = x
		goto c
	}
	aG = base.F64_div(base.F64_convert_i32_s(bd-J), float64(29.530588853))
	if base.F64_ge(aG, float64(0)) != 0 {
		goto ah
	}
	aH = float64(-0.5)
ai:
	if base.I32_trunc_sat_f64_s(base.F64_add(aG, aH)) != 12 {
		A = z
		goto o
	}
	m.StepsLeft = b - 1
	bf = Fn9141(m, g, J, l4)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	bh = Fn9135(m, g, base.F64_convert_i32_s(z+25), 1, l4)
	a = m.M
	b = m.StepsLeft
	A = bh
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bi {
		l = x
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn9164(m, bj, f, A, l4)
	a = m.M
	b = m.StepsLeft
	ao = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bk <= ao {
		goto al
	}
	ap = ao
am:
	l = ap
	goto c
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	al = a8
	goto n
ad:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25866080
	ai = 0
	m.StepsLeft = b - 1
	aj = Fn8588(m, 5112, 4746, ai, 3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a9 <= ai {
		al = aj
		goto n
	}
	m.StepsLeft = b - 1
	Fn9166(m, k)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	B = 0
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	B = 0
	goto f
ah:
	aH = float64(0.5)
	goto ai
aj:
	m.StepsLeft = b - 1
	bg = Fn9141(m, g, z, l4)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		A = z
		goto o
	}
	goto ak
al:
	ap = A
	goto am
B:
	L = 0
	goto h
D:
	L = 0
	goto h
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bq <= 0 {
		as = ar
		goto G
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 12
	goto I
J:
	aJ = float64(0.5)
	goto K
L:
	av = N + 12
	goto M
N:
	m.StepsLeft = b - 1
	bv = Fn9145(m, c, d, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bw = Fn9135(m, c, base.F64_convert_i32_s(d+25), 1, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bx = Fn9145(m, c, bw, l4)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	aw = base.B2i32(bv == bx) & base.B2i32(by <= 0)
	goto O
P:
	P = 0
	goto k
R:
	P = 0
	goto k
S:
	bE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bE <= 0 {
		az = ay
		goto T
	}
	goto j
	goto j
}
func Fn9202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, o, p, i, B, c, C, D, E, F, d, G, q, r, H int32
	var j, I, s, J, K, e, t, u, L, k, N, O, P, Q, R, f int32
	var v, g, w, l, x, h, y, n float64
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z <= 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return l2
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if A != 6 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto b
	}
	p = 0
	m.StepsLeft = b - 1
	i = Fn899(m, o, 25838104, 25868636, p)
	a = m.M
	b = m.StepsLeft
	if i == p {
		goto b
	}
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < C {
		f = l2
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if D != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
	f = l2
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25872920
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(F)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
	f = l2
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if E != 0 {
		goto j
	}
	goto i
m:
	v = float64(1.838821689216e+17)
	g = *(*float64)(unsafe.Add(a, uint32(i)+8))
	if base.F64_gt(g, v) != 0 {
		goto n
	}
	w = float64(-1.84303902528e+17)
	if base.F64_lt(g, w) != 0 {
		goto o
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto p
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	j = H
	l = g
d:
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = l
	I = j&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(I)
	s = 0
	base.MemoryFill(m, d+4, s, int32(120))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s < K {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = float64(1.838821689216e+17)
	h = *(*float64)(unsafe.Add(a, uint32(i)+16))
	if base.F64_gt(h, x) != 0 {
		goto q
	}
	y = float64(-1.84303902528e+17)
	if base.F64_lt(h, y) != 0 {
		goto r
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		goto s
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	k = L
	n = h
e:
	*(*float64)(unsafe.Add(a, uint32(e)+128)) = n
	N = k&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(N)
	base.MemoryFill(m, e+4, int32(0), int32(120))
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+124)) = uint8(O)
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn9203(m, l0, P, Q, l2, c+15, c+16, l4)
	a = m.M
	b = m.StepsLeft
	f = R
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if G != 0 {
		goto m
	}
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if q&16 != 0 {
		j = q
		l = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if r&16 != 0 {
		j = r
		l = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
q:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if t&16 != 0 {
		k = t
		n = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if u&16 != 0 {
		k = u
		n = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
}
func Fn9234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, I, J, i, K, l, d, j, L, N, n, o, p, q int32
	var O, w, P, Q, f, g, x, k, r, y, e, R, S, T, U, z int32
	var s, t, V, A, W, X, Y, B, Z, C, aa, D, ab, h, u, E int32
	var v, F int32
	_ = T
	G = m.G0
	b = G - 128
	m.G0 = b
	m.StepsLeft = c - 1
	H = Fn9121(m, l3)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < I {
		goto f
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	m.StepsLeft = c - 1
	Fn8478(m, b+24, l1+4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25868164
	m.StepsLeft = c - 1
	Fn9284(m, b+56, l2)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K <= i {
		goto g
	}
h:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25868164
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if X&4 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B = Y - 4
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = aa - 4
	if D == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25868564
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ab != 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = 0
	if base.B2i32(u == E)|base.B2i32(u == 25542640) == E {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = 0
	if base.B2i32(v == F)|base.B2i32(v == 25542640) == F {
		goto k
	}
l:
	if h == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 128
	m.StepsLeft = c
	return
f:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto a
m:
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = c - 1
	T = Fn8750(m, l0, e+16, 0)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = U - 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if z != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s != 0 {
		goto n
	}
	t = e
o:
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if s != 0 {
		goto p
	}
	A = 4
q:
	W = *(*int32)(unsafe.Add(a, uint32(V+A)))
	m.StepsLeft = c - 1
	m.T0[W].(func(*base.Module, int32))(m, t)
	a = m.M
	c = m.StepsLeft
	goto c
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	m.StepsLeft = c - 1
	Fn9128(m, H, b+8, b+120, b+124)
	a = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if j <= l {
		goto r
	}
	if d == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = N - 1
	o = 0
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	if n != 0 {
		f = j
		g = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto u
	}
	q = d
v:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if p != 0 {
		goto w
	}
	w = 4
x:
	P = *(*int32)(unsafe.Add(a, uint32(O+w)))
	m.StepsLeft = c - 1
	m.T0[P].(func(*base.Module, int32))(m, q)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f = Q
	g = o
d:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x == 0 {
		k = f
		r = g
		goto e
	}
	if f <= 0 {
		y = x
		e = g
		goto y
	}
	k = f
	r = g
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	y = k
	e = r
y:
	if y <= 0 {
		goto m
	}
	goto h
r:
	if d != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)+8))
		n = L
		o = d
		goto t
	}
	f = j
	g = 0
	goto d
s:
	k = j
	r = 0
	goto e
u:
	q = p
	goto v
w:
	w = 12
	goto x
n:
	t = s
	goto o
p:
	A = 12
	goto q
i:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto j
k:
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
	goto l
}
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, P, Q, R, S, T, U, l, V, f, W, X, n, v, Y, Z int32
	var o, p, aa, ab, w, ac, ad, ae, x, af, c, ag, ah, ai, aj, ak int32
	var al, am, g, y, k, d, an, ao, ap, aq, z, ar, i, as, at, A int32
	var B, C, D, au, E, q, av, aw, F, e, h, ax, ay, G, az, aA int32
	var aB, r, H, I, s, J, K, t, L, u, N int32
	var aC, aD, aE, aF, O int64
	_ = Z
	j = 0
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+236))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	T = base.AtomicLoad32_8u(m, int32(25956776), int32(0))
	if T&1 != 0 {
		goto c
	}
	U = 25956776
	l = 0
	V = m.G0
	f = V - 32
	m.G0 = f
	W = base.AtomicLoad32_8u(m, U, l)
	if W == l {
		goto e
	}
	w = l
f:
	m.G0 = f + 32
	if w == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+228))
	m.StepsLeft = b - 1
	aC = m.T0[ad].(func(*base.Module, int32, int32, int32) int64)(m, l0, 1300, l2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[116])) = aC
	ae = 25956776
	x = 0
	af = m.G0
	c = af - 48
	m.G0 = c
	ag = 1
	base.AtomicStore32_8(m, ae, x, ag)
	m.StepsLeft = b - 1
	ah = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ah == x {
		goto g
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
	m.StepsLeft = b
	return
c:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < am {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, _consts[116]))
	g = l1 - S
	if base.I64_extend_i32_s(g) < aD {
		goto h
	}
	y = 1
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_add(base.F64_convert_i32_s(g), float64(-460322.55)), float64(354.3672)), float64(1300)), float64(-1))))
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y <= 0 {
		e = k
		h = j
		goto d
	}
	d = k + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+228))
	m.StepsLeft = b - 1
	aE = m.T0[ao].(func(*base.Module, int32, int32, int32) int64)(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+240))
	m.StepsLeft = b - 1
	z = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		goto a
	}
	i = g - base.I32_wrap_i64(aE) + 1
	if i == z {
		goto j
	}
	if z <= i {
		y = i
		k = d
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+164))
	m.StepsLeft = b - 1
	A = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	if i <= A {
		e = d
		h = j
		goto d
	}
	B = i
	C = A
	D = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < au {
		goto a
	}
	E = B - C
	q = D + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+164))
	m.StepsLeft = b - 1
	F = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, q, l2)
	a = m.M
	b = m.StepsLeft
	if F < E {
		B = E
		C = F
		D = q
		goto k
	}
	e = d
	h = q
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+232))
	m.StepsLeft = b - 1
	aF = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, e, h, l2)
	a = m.M
	b = m.StepsLeft
	G = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+232))
	m.StepsLeft = b - 1
	O = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, e, G, l2)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < aB {
		goto a
	}
	r = base.I32_wrap_i64(aF)
	if r == -2147483648 {
		goto b
	}
	H = 0
	I = base.B2i32(g < H)
	s = g - r
	if I^base.B2i32(s < H-r) != 0 {
		goto b
	}
	J = s + 1
	if base.B2i32(J < s)|base.B2i32(O&4294967295 == 2147483648) != 0 {
		goto b
	}
	K = base.I32_wrap_i64(O)
	t = g - K
	if I^base.B2i32(t < 0-K) != 0 {
		goto b
	}
	L = t + 1
	if t <= L {
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	X = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto n
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if n&2 != 0 {
		goto o
	}
	p = n
p:
	if p != 1 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	ab = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto m
	}
	w = base.B2i32(p != 1)
	goto f
o:
	v = n
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = v | 4
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(Y)
	m.StepsLeft = b - 1
	Z = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if o&2 != 0 {
		v = o
		goto s
	}
	p = o
	goto p
q:
	aa = 2
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(aa)
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, c+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	aj = 1
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(aj)
	m.StepsLeft = b - 1
	ak = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto u
	}
	if ai&4 != 0 {
		goto v
	}
w:
	m.G0 = c + 48
	goto c
v:
	m.StepsLeft = b - 1
	al = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto t
	}
	goto w
h:
	m.StepsLeft = b - 1
	Fn9445(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
j:
	e = k + 1
	h = 11
	goto d
l:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	N = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L
	goto a
}
func Fn9703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, y, z, A, B, C, D int64
	var E, j, F, g, k, l, f, G, h, H, I, n, c, d, o, e int32
	var J, p, K, q, L, r, N, s, O, P, t, Q, u, R, v, S int32
	var w, T int32
	_, _, _, _, _, _, _, _, _, _ = G, J, K, L, N, O, Q, R, S, T
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25879776
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(E)
	j = 12
	m.StepsLeft = b - 1
	F = Fn9504(m, l0+j, l1+j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F))) = 25882852
	g = 24
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(l1+g))))
		*(*uint16)(unsafe.Add(a, uint32(l0+g))) = uint16(k)
		if k != 0 {
			g = g + 2
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l != 0 {
		m.StepsLeft = b - 1
		f = Fn1061(m, 20)
		a = m.M
		b = m.StepsLeft
		if f == 0 {
		} else {
			i = 0
			*(*int64)(unsafe.Add(a, uint32(f)+4)) = i
			*(*int32)(unsafe.Add(a, uint32(f))) = 25886280
			*(*int64)(unsafe.Add(a, uint32(f)+12)) = i
			m.StepsLeft = b - 1
			G = Fn9719(m, f, l)
			a = m.M
			b = m.StepsLeft
			h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			if h == 0 {
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(h)))
				I = *(*int32)(unsafe.Add(a, uint32(H)+4))
				m.StepsLeft = b - 1
				m.T0[I].(func(*base.Module, int32))(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	} else {
	}
	n = 36
	base.MemoryCopy(m, l0+n, l1+n, int32(72))
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(c)
	d = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	o = 108
	e = 0
	m.StepsLeft = b - 1
	J = Fn8750(m, l0+o, l1+o, e)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+176)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = d
	p = 172
	m.StepsLeft = b - 1
	K = Fn8750(m, l0+p, l1+p, e)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = d
	q = 236
	m.StepsLeft = b - 1
	L = Fn8750(m, l0+q, l1+q, e)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+304)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = d
	r = 300
	m.StepsLeft = b - 1
	N = Fn8750(m, l0+r, l1+r, e)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(l1)+364))
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+364)) = y
	s = 372
	m.StepsLeft = b - 1
	O = Fn8750(m, l0+s, l1+s, e)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = P
	z = *(*int64)(unsafe.Add(a, uint32(l1)+444))
	*(*int64)(unsafe.Add(a, uint32(l0)+444)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+436))
	*(*int64)(unsafe.Add(a, uint32(l0)+436)) = A
	*(*uint16)(unsafe.Add(a, uint32(l0)+460)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = d
	t = 456
	m.StepsLeft = b - 1
	Q = Fn8750(m, l0+t, l1+t, e)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+524)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = d
	u = 520
	m.StepsLeft = b - 1
	R = Fn8750(m, l0+u, l1+u, e)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = d
	v = 584
	m.StepsLeft = b - 1
	S = Fn8750(m, l0+v, l1+v, e)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+652)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = d
	w = 648
	m.StepsLeft = b - 1
	T = Fn8750(m, l0+w, l1+w, e)
	a = m.M
	b = m.StepsLeft
	B = *(*int64)(unsafe.Add(a, uint32(l1)+725))
	*(*int64)(unsafe.Add(a, uint32(l0)+725)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+720))
	*(*int64)(unsafe.Add(a, uint32(l0)+720)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+712)) = D
	m.StepsLeft = b
	return l0
}
func Fn9782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aN, aO, aP, aQ, aR, aS, T, aT, aU, B, s, aV, C, U, t int32
	var V, W, X, Y, aW, Z, D, aa, u, E, ab, ac, ad, aX, aY, ae int32
	var af, ag, e, ah, d, ai, aZ, a0, aj, a1, a2, a3, c, F, ak, g int32
	var h, a4, a5, G, a6, a7, a8, a9, al, ba, am, bb, i, bc, bd, an int32
	var H, be, v, I, bf, ao, bg, ap, aq, ar, j, bh, bi, J, bj, bk int32
	var bl, bm, as, bn, at, bo, k, bp, bq, au, K, br, w, L, bs, av int32
	var bt, aw, x, ax, bu, bv, bw, ay, bx, by, bz, y, az, l, n, bA int32
	var bB, N, bC, bD, bE, bF, aA, bG, aB, bH, o, bI, bJ, aC, O, bK int32
	var z, P, bL, aD, bM, aE, r, aF, aG, p, bN, bO, Q, bP, bQ, bR int32
	var bS, aH, bT, aI, bU, q, bV, bW, aJ, R, bX, A, S, bY, aK, bZ int32
	var aL, aM int32
	f = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aU != 0 {
		goto n
	}
	B = l3 + 4
o:
	if B == 0 {
		e = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if s < -1 {
		e = f
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	C = B + aV<<1
	if s < 0 {
		goto p
	}
	if s == 0 {
		e = f
		goto a
	}
	u = C
	E = s
	ab = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = ab - ac
	if E == ac {
		goto b
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aX&-1024 != 55296 {
		goto b
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if aY&64512 != 56320 {
		goto b
	}
	ae = -2
	af = 4
r:
	ag = E + ae
	if ag != 0 {
		u = af + u
		E = ag
		ab = ad
		goto q
	}
	e = ad
a:
	ah = aP + aS
	d = T - ah + e
	if d <= 0 {
		goto s
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch F - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		x = 0
	}
c:
	ax = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l3, ax, l4+x, l5)
	a = m.M
	b = m.StepsLeft
	ay = bw + x
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l3, ax, ay+l4, l5)
	a = m.M
	b = m.StepsLeft
	y = bz + ay
	switch F {
	case 0:
		goto v
	default:
		aM = y
	case 3:
		goto w
	}
x:
	m.StepsLeft = b
	return aM
n:
	B = aT
	goto o
p:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if U == 0 {
		e = f
		goto a
	}
	t = C
	V = U
	W = f
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = t + 2
	Y = W - 1
	if V&64512 != 55296 {
		goto z
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	if aW&64512 == 56320 {
		goto A
	}
	Z = X
B:
	D = Z
C:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aa != 0 {
		t = D
		V = aa
		W = Y
		goto y
	}
	e = Y
	goto a
z:
	D = X
	goto C
A:
	Z = t + 4
	goto B
b:
	ae = -1
	af = 2
	goto r
s:
	ai = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	m.StepsLeft = b - 1
	aj = m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l3, ai, l4, l5)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l3, ai, aj+l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a3 + aj
u:
	aq = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 0
	if uint32(c) < 65536 {
		goto E
	}
	j = 2
F:
	bh = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bh {
		goto d
	}
	if l4 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	J = bi - j
	if J < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+124)) = J
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	*(*int32)(unsafe.Add(a, uint32(l3)+128)) = bj + j
	k = J
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bp {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if au != 0 {
		goto G
	}
	K = l3 + 84
H:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if au != 0 {
		goto I
	}
	w = l3 + 4
J:
	if uint32(c) <= 65535 {
		goto K
	}
	L = 1
	bs = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(w+k<<(uint(L)%32)))) = uint16(bs)
	av = k + L
	bt = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(w+av<<(uint(L)%32)))) = uint16(bt)
	*(*uint8)(unsafe.Add(a, uint32(K+av))) = uint8(ar)
L:
	*(*uint8)(unsafe.Add(a, uint32(K+k))) = uint8(ar)
d:
	aw = aq - 1
	if aw != 0 {
		aq = aw
		goto D
	}
	x = d << (uint(base.B2i32(65535 < uint32(c))) % 32)
	goto c
t:
	ak = d
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	if uint32(c) < 65536 {
		goto N
	}
	h = 2
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a4 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	G = a5 - h
	if G < 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+124)) = G
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	*(*int32)(unsafe.Add(a, uint32(l3)+128)) = a6 + h
	i = G
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bc {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if an != 0 {
		goto Q
	}
	H = l3 + 84
R:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if an != 0 {
		goto S
	}
	v = l3 + 4
T:
	if uint32(c) <= 65535 {
		goto U
	}
	I = 1
	bf = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(v+i<<(uint(I)%32)))) = uint16(bf)
	ao = i + I
	bg = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(v+ao<<(uint(I)%32)))) = uint16(bg)
	*(*uint8)(unsafe.Add(a, uint32(H+ao))) = uint8(g)
V:
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(g)
g:
	ap = ak - 1
	if ap != 0 {
		ak = ap
		goto M
	}
	x = d << (uint(base.B2i32(65535 < uint32(c))) % 32)
	goto c
N:
	h = 1
	goto O
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if g != a7 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a9 != 0 {
		goto X
	}
	al = 40
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	am = ba + g
	if !(al-am < h) {
		*(*int32)(unsafe.Add(a, uint32(l3)+128)) = g + h
		i = am
		goto h
	}
W:
	m.StepsLeft = b - 1
	bb = Fn9499(m, l3, g, h, l5)
	a = m.M
	b = m.StepsLeft
	i = bb
	goto h
X:
	al = a8
	goto Y
Q:
	H = bd
	goto R
S:
	v = be
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(v+i<<1))) = uint16(c)
	goto V
E:
	j = 1
	goto F
e:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if l4 != bk {
		goto Z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bm != 0 {
		goto aa
	}
	as = 40
ab:
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	at = bn + l4
	if !(as-at < j) {
		*(*int32)(unsafe.Add(a, uint32(l3)+128)) = l4 + j
		k = at
		goto f
	}
Z:
	m.StepsLeft = b - 1
	bo = Fn9499(m, l3, l4, j, l5)
	a = m.M
	b = m.StepsLeft
	k = bo
	goto f
aa:
	as = bl
	goto ab
G:
	K = bq
	goto H
I:
	w = br
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(w+k<<1))) = uint16(c)
	goto L
w:
	r = y + l4
	aF = d
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 0
	if uint32(c) < 65536 {
		goto ad
	}
	p = 2
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bN {
		goto i
	}
	if r != 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	Q = bO - p
	if Q < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+124)) = Q
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	*(*int32)(unsafe.Add(a, uint32(l3)+128)) = bP + p
	q = Q
k:
	bV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bV {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aJ != 0 {
		goto af
	}
	R = l3 + 84
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aJ != 0 {
		goto ah
	}
	A = l3 + 4
ai:
	if uint32(c) <= 65535 {
		goto aj
	}
	S = 1
	bY = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(A+q<<(uint(S)%32)))) = uint16(bY)
	aK = q + S
	bZ = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(A+aK<<(uint(S)%32)))) = uint16(bZ)
	*(*uint8)(unsafe.Add(a, uint32(R+aK))) = uint8(aG)
ak:
	*(*uint8)(unsafe.Add(a, uint32(R+q))) = uint8(aG)
i:
	aL = aF - 1
	if aL != 0 {
		aF = aL
		goto ac
	}
	aM = int32(int64(y) + int64(d<<(uint(base.B2i32(65535 < uint32(c)))%32)))
	goto x
v:
	az = e + T - F - ah
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	if uint32(c) < 65536 {
		goto am
	}
	n = 2
an:
	bA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bA {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	N = bB - n
	if N < 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+124)) = N
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	*(*int32)(unsafe.Add(a, uint32(l3)+128)) = bC + n
	o = N
m:
	bI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bI {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aC != 0 {
		goto ap
	}
	O = l3 + 84
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aC != 0 {
		goto ar
	}
	z = l3 + 4
as:
	if uint32(c) <= 65535 {
		goto at
	}
	P = 1
	bL = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(z+o<<(uint(P)%32)))) = uint16(bL)
	aD = o + P
	bM = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(z+aD<<(uint(P)%32)))) = uint16(bM)
	*(*uint8)(unsafe.Add(a, uint32(O+aD))) = uint8(l)
au:
	*(*uint8)(unsafe.Add(a, uint32(O+o))) = uint8(l)
l:
	aE = az - 1
	if aE != 0 {
		az = aE
		goto al
	}
	m.StepsLeft = b
	return int32(int64(y) + int64(d<<(uint(base.B2i32(65535 < uint32(c)))%32)))
am:
	n = 1
	goto an
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if l != bD {
		goto av
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bF != 0 {
		goto aw
	}
	aA = 40
ax:
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aB = bG + l
	if !(aA-aB < n) {
		*(*int32)(unsafe.Add(a, uint32(l3)+128)) = l + n
		o = aB
		goto m
	}
av:
	m.StepsLeft = b - 1
	bH = Fn9499(m, l3, l, n, l5)
	a = m.M
	b = m.StepsLeft
	o = bH
	goto m
aw:
	aA = bE
	goto ax
ap:
	O = bJ
	goto aq
ar:
	z = bK
	goto as
at:
	*(*uint16)(unsafe.Add(a, uint32(z+o<<1))) = uint16(c)
	goto au
ad:
	p = 1
	goto ae
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if r != bQ {
		goto ay
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bS != 0 {
		goto az
	}
	aH = 40
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aI = bT + r
	if !(aH-aI < p) {
		*(*int32)(unsafe.Add(a, uint32(l3)+128)) = r + p
		q = aI
		goto k
	}
ay:
	m.StepsLeft = b - 1
	bU = Fn9499(m, l3, r, p, l5)
	a = m.M
	b = m.StepsLeft
	q = bU
	goto k
az:
	aH = bR
	goto aA
af:
	R = bW
	goto ag
ah:
	A = bX
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(A+q<<1))) = uint16(c)
	goto ak
}
func Fn9787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aA, b, G, aB, aC, aD, H, aE, aF, aG, aH, I, J, K, L, N int32
	var aI, s, c, aJ, O, aK, t, aL, y, P, Q, aM, z, R, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, S, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, u, a5, a6, U, V, a7, a8, a9, e, W, ba, f, bb, g int32
	var X, bc, Y, Z, aa, ab, bd, v, be, bf, ac, bg, A, n, bh, ad int32
	var B, bi, bj, bk, p, bl, bm, bn, ae, bo, C, i, bp, af, w, bq int32
	var br, bs, ag, bt, D, j, bu, ah, x, bv, bw, bx, ai, by, o, bz int32
	var bA, bB, bC, aj, bD, E, h, bE, ak, q, bF, bG, bH, bI, bJ, k int32
	var bK, bL, bM, bN, bO, r, l, al, bP, bQ, am, bR, an, bS, ao, ap int32
	var aq, bT, ar, as, bU, bV, at, bW, bX, bY, bZ, au, av, aw, ax, ay int32
	var b0, b1, b2, az int32
	var F, b3 int64
	var b4 float64
	_ = a9
	aA = m.G0
	b = aA - 144
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		goto y
	}
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25882208
	c = b + 16
	if c != l2 {
		goto z
	}
A:
	m.StepsLeft = d - 1
	Fn9841(m, l1+96, c, l3)
	a = m.M
	d = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aX <= 0 {
		goto B
	}
	aq = 5
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25882208
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bT != 1 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ar == 25542640 {
		goto o
	}
	m.StepsLeft = d - 1
	Fn1062(m, ar)
	a = m.M
	d = m.StepsLeft
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bU != 0 {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	m.StepsLeft = d - 1
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	d = m.StepsLeft
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	au = bZ & 1
	if au != 0 {
		goto E
	}
	av = 3
F:
	if au != 0 {
		goto G
	}
	aw = 2
H:
	if bY != 0 {
		goto I
	}
	ax = aw
J:
	ay = ax
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(as)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	m.StepsLeft = d - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, as, ay, aq)
	a = m.M
	d = m.StepsLeft
	az = b2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = az
	m.G0 = b + 144
	m.StepsLeft = d
	return
y:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aC != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	m.StepsLeft = d - 1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	d = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	I = aH & 1
	if I != 0 {
		goto N
	}
	J = 3
O:
	if I != 0 {
		goto P
	}
	K = 2
Q:
	if aG != 0 {
		goto R
	}
	L = K
S:
	N = L
T:
	aI = *(*int32)(unsafe.Add(a, uint32(aB+N<<2)+108))
	az = aI
	goto L
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aD&1 != 0 {
		goto U
	}
	H = 3
V:
	N = H
	goto T
U:
	H = 0
	goto V
N:
	J = 0
	goto O
P:
	K = 1
	goto Q
R:
	L = J
	goto S
z:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aJ == 1 {
		goto W
	}
X:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+56)))
	if aL == 1 {
		goto Y
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b3
p:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aT)
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = b4
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	goto A
W:
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if O != 25542640 {
		goto Z
	}
aa:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aK)
	goto X
Z:
	m.StepsLeft = d - 1
	Fn1062(m, O)
	a = m.M
	d = m.StepsLeft
	goto aa
Y:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if y != 0 {
		goto ab
	}
	z = t
	R = s
ac:
	if z == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	base.MemoryCopy(m, R, aN, z)
	goto p
ab:
	P = 1
	m.StepsLeft = d - 1
	Q = Fn1063(m, P, y)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = aM
	R = Q
	goto ac
B:
	S = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if S == 0 {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.StepsLeft = d - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	if a1 != 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	m.StepsLeft = d - 1
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	if a4 != 0 {
		goto q
	}
	u = S
ae:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+72))
	m.StepsLeft = d - 1
	a6 = Fn9976(m, a5, c)
	a = m.M
	d = m.StepsLeft
	if a6 != 0 {
		goto af
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if U != 0 {
		u = U
		goto ae
	}
q:
	V = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	a7 = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
r:
	e = b + 80
	W = 0
	ba = m.G0
	f = ba + -64
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if g < W {
		goto ag
	}
	X = g >> 5
ah:
	switch X - 1 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	default:
	}
a:
	r = -1
g:
	l = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	al = 0
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if bP&4 == al {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	am = bQ - 4
	bR = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bR - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ao = bS - 4
	if ao == 25542640 {
		goto k
	}
	m.StepsLeft = d - 1
	Fn1062(m, ao)
	a = m.M
	d = m.StepsLeft
k:
	if al <= l {
		goto an
	}
	ap = 5
ao:
	aq = ap
	goto C
ad:
	T = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	aY = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	goto r
af:
	a8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	m.StepsLeft = d - 1
	a9 = Fn8750(m, b+80, u+4, 0)
	a = m.M
	d = m.StepsLeft
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 25905956
	l = 4
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25905932
	l = 1
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25905920
	l = 6
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25905926
	if n == 2 {
		r = 7
		goto g
	}
	goto a
am:
	if g&1 != 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ap
	}
	k = bJ
aq:
	if k == 25905976 {
		goto v
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bK != 111 {
		goto d
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if bL != 116 {
		goto d
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bM != 104 {
		goto d
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bN != 101 {
		goto d
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if bO == 114 {
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 25905976
	goto a
al:
	if g&1 != 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ar
	}
	o = by
as:
	if o == 25905956 {
		goto s
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bz != 109 {
		goto i
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if bA != 97 {
		goto i
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bB != 110 {
		goto i
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if bC == 121 {
		goto s
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 25905956
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aj&1 != 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = base.I32_extend16_s(aj)
	if E < 0 {
		goto at
	}
	h = E >> 5
au:
	if h <= 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E&2 != 0 {
		goto av
	}
	ak = bE
aw:
	q = h>>31&h<<1 + ak
	if q == 25905966 {
		goto b
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bF != 122 {
		goto j
	}
	if uint32(h) < 2 {
		goto b
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if bG != 101 {
		goto j
	}
	if h == 2 {
		goto b
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bH != 114 {
		goto j
	}
	if uint32(h) < 4 {
		goto b
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if bI == 111 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 25905966
	goto a
ak:
	if g&1 != 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ax
	}
	p = bk
ay:
	if p == 25905932 {
		goto t
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bl != 111 {
		goto l
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if bm != 110 {
		goto l
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if bn == 101 {
		goto t
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 25905932
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ae&1 != 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = base.I32_extend16_s(ae)
	if C < 0 {
		goto az
	}
	i = C >> 5
aA:
	if i <= 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if C&2 != 0 {
		goto aB
	}
	af = bp
aC:
	w = i>>31&i<<1 + af
	if w == 25905940 {
		goto e
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if bq != 116 {
		goto m
	}
	if uint32(i) < 2 {
		goto e
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if br != 119 {
		goto m
	}
	if i == 2 {
		goto e
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if bs == 111 {
		goto e
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 25905940
aD:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ag&1 != 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = base.I32_extend16_s(ag)
	if D < 0 {
		goto aE
	}
	j = D >> 5
aF:
	if j <= 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D&2 != 0 {
		goto aG
	}
	ah = bu
aH:
	x = j>>31&j<<1 + ah
	if x == 25905948 {
		goto f
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if bv != 102 {
		goto n
	}
	if uint32(j) < 2 {
		goto f
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if bw != 101 {
		goto n
	}
	if j == 2 {
		goto f
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if bx == 119 {
		goto f
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25905948
	goto a
aj:
	if g&1 != 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto aI
	}
	v = bd
aJ:
	if v == 25905920 {
		goto u
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if be != 61 {
		goto w
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if bf == 48 {
		goto u
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25905920
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ac&1 != 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = base.I32_extend16_s(ac)
	if A < 0 {
		goto aK
	}
	n = A >> 5
aL:
	if n <= 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A&2 != 0 {
		goto aM
	}
	ad = bh
aN:
	B = n>>31&n<<1 + ad
	if B == 25905926 {
		goto h
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bi != 61 {
		goto x
	}
	if uint32(n) < 2 {
		goto h
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	if bj == 49 {
		goto h
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25905926
	goto a
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto aO
	}
	Y = bc
aP:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if Z == 49 {
		goto aQ
	}
	aa = -1
aR:
	if Z == 48 {
		goto aS
	}
	ab = aa
aT:
	l = ab
	goto c
ag:
	X = bb
	goto ah
aO:
	Y = b + 86
	goto aP
aQ:
	aa = 7
	goto aR
aS:
	ab = 6
	goto aT
aI:
	v = b + 86
	goto aJ
aK:
	n = bg
	goto aL
aM:
	ad = b + 86
	goto aN
ax:
	p = b + 86
	goto ay
e:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 25905940
	if i == 3 {
		r = 2
		goto g
	}
	goto aD
az:
	i = bo
	goto aA
aB:
	af = b + 86
	goto aC
f:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 25905948
	ai = 3
	if j != ai {
		goto a
	}
	r = ai
	goto g
aE:
	j = bt
	goto aF
aG:
	ah = b + 86
	goto aH
ar:
	o = b + 86
	goto as
b:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 25905966
	if h != 4 {
		goto a
	}
	r = W
	goto g
at:
	h = bD
	goto au
av:
	ak = b + 86
	goto aw
v:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25905976
	l = 5
	goto c
ap:
	k = b + 86
	goto aq
an:
	ap = l
	goto ao
D:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if bV&1 != 0 {
		goto aU
	}
	at = 3
aV:
	ay = at
	goto K
aU:
	at = 0
	goto aV
E:
	av = 0
	goto F
G:
	aw = 1
	goto H
I:
	ax = av
	goto J
}
func Fn9788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ay, b, I, az, aA, J, aB, K, L, aC, aD, aE, N, t, d, aF int32
	var O, aG, u, aH, A, P, Q, aI, B, R, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, S, aT, T, U, aU, aV, aW, aX, aY, aZ, a0, v int32
	var a1, a2, V, W, a3, a4, a5, e, X, a6, f, a7, g, Y, a8, Z int32
	var aa, ab, ac, a9, w, ba, bb, ad, bc, C, n, bd, ae, D, be, bf int32
	var bg, p, bh, bi, bj, af, bk, E, i, bl, ag, x, bm, bn, bo, ah int32
	var bp, F, j, bq, ai, y, br, bs, bt, aj, bu, o, bv, bw, bx, by int32
	var ak, bz, G, h, bA, al, q, bB, bC, bD, bE, bF, k, bG, bH, bI int32
	var bJ, bK, r, l, am, bL, bM, an, bN, ao, bO, ap, aq, s, bP, ar int32
	var z, bQ, bR, as, bS, bT, bU, bV, at, au, av, aw, ax int32
	var H, bW int64
	var bX float64
	_ = a5
	ay = m.G0
	b = ay - 144
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	m.StepsLeft = c - 1
	m.T0[aA].(func(*base.Module, int32, int32, int32, int32))(m, I, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	J = l2 + 96
	m.StepsLeft = c - 1
	Fn9841(m, J, l1, l3)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if aB == 0 {
		goto z
	}
A:
	m.G0 = b + 144
	m.StepsLeft = c
	return
z:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	m.StepsLeft = c - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, L, -8, b+80)
	a = m.M
	c = m.StepsLeft
	if aE == K {
		z = 8
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25882208
	d = b + 16
	if d != l1 {
		goto B
	}
C:
	m.StepsLeft = c - 1
	Fn9841(m, J, d, l3)
	a = m.M
	c = m.StepsLeft
	S = 5
	if N == 0 {
		s = S
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aT {
		s = S
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if T == 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = c - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	if aX != 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	m.StepsLeft = c - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	if a0 != 0 {
		goto q
	}
	v = T
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+72))
	m.StepsLeft = c - 1
	a2 = Fn9976(m, a1, d)
	a = m.M
	c = m.StepsLeft
	if a2 != 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if V != 0 {
		v = V
		goto E
	}
q:
	W = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	a3 = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
r:
	e = b + 80
	X = 0
	a6 = m.G0
	f = a6 + -64
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if g < X {
		goto G
	}
	Y = g >> 5
H:
	switch Y - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	default:
	}
a:
	r = -1
g:
	l = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	am = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if bL&4 == am {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = bM - 4
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bN - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = bO - 4
	if ap == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
l:
	if am <= l {
		goto N
	}
	aq = 5
O:
	s = aq
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25882208
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bP != 1 {
		z = s
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ar == 25542640 {
		z = s
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
	z = s
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bQ != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	m.StepsLeft = c - 1
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	c = m.StepsLeft
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	at = bV & 1
	if at != 0 {
		goto Q
	}
	au = 3
R:
	if at != 0 {
		goto S
	}
	av = 2
T:
	if bU != 0 {
		goto U
	}
	aw = av
V:
	ax = aw
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = ax
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = l0 + 4
	goto A
B:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aF == 1 {
		goto X
	}
Y:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	H = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = H
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aH == 1 {
		goto Z
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bW
s:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aP)
	bX = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bX
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	goto C
X:
	O = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if O != 25542640 {
		goto aa
	}
ab:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(aG)
	goto Y
aa:
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	goto ab
Z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A != 0 {
		goto ac
	}
	B = u
	R = t
ad:
	if B == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, R, aJ, B)
	goto s
ac:
	P = 1
	m.StepsLeft = c - 1
	Q = Fn1063(m, P, A)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Q
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = aI
	R = Q
	goto ad
D:
	U = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	aU = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	goto r
F:
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	m.StepsLeft = c - 1
	a5 = Fn8750(m, b+80, v+4, 0)
	a = m.M
	c = m.StepsLeft
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 25905956
	l = 4
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25905932
	l = 1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25905920
	l = 6
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25905926
	if n == 2 {
		r = 7
		goto g
	}
	goto a
M:
	if g&1 != 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ae
	}
	k = bF
af:
	if k == 25905976 {
		goto w
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bG != 111 {
		goto d
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if bH != 116 {
		goto d
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bI != 104 {
		goto d
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bJ != 101 {
		goto d
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if bK == 114 {
		goto w
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 25905976
	goto a
L:
	if g&1 != 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ag
	}
	o = bu
ah:
	if o == 25905956 {
		goto t
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bv != 109 {
		goto i
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if bw != 97 {
		goto i
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bx != 110 {
		goto i
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if by == 121 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 25905956
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ak&1 != 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = base.I32_extend16_s(ak)
	if G < 0 {
		goto ai
	}
	h = G >> 5
aj:
	if h <= 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G&2 != 0 {
		goto ak
	}
	al = bA
al:
	q = h>>31&h<<1 + al
	if q == 25905966 {
		goto b
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bB != 122 {
		goto j
	}
	if uint32(h) < 2 {
		goto b
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if bC != 101 {
		goto j
	}
	if h == 2 {
		goto b
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bD != 114 {
		goto j
	}
	if uint32(h) < 4 {
		goto b
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if bE == 111 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 25905966
	goto a
K:
	if g&1 != 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto am
	}
	p = bg
an:
	if p == 25905932 {
		goto u
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bh != 111 {
		goto m
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if bi != 110 {
		goto m
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if bj == 101 {
		goto u
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 25905932
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if af&1 != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = base.I32_extend16_s(af)
	if E < 0 {
		goto ao
	}
	i = E >> 5
ap:
	if i <= 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E&2 != 0 {
		goto aq
	}
	ag = bl
ar:
	x = i>>31&i<<1 + ag
	if x == 25905940 {
		goto e
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if bm != 116 {
		goto n
	}
	if uint32(i) < 2 {
		goto e
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if bn != 119 {
		goto n
	}
	if i == 2 {
		goto e
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if bo == 111 {
		goto e
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 25905940
as:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ah&1 != 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = base.I32_extend16_s(ah)
	if F < 0 {
		goto at
	}
	j = F >> 5
au:
	if j <= 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F&2 != 0 {
		goto av
	}
	ai = bq
aw:
	y = j>>31&j<<1 + ai
	if y == 25905948 {
		goto f
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if br != 102 {
		goto o
	}
	if uint32(j) < 2 {
		goto f
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if bs != 101 {
		goto o
	}
	if j == 2 {
		goto f
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if bt == 119 {
		goto f
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25905948
	goto a
J:
	if g&1 != 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ax
	}
	w = a9
ay:
	if w == 25905920 {
		goto v
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ba != 61 {
		goto x
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if bb == 48 {
		goto v
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25905920
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ad&1 != 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = base.I32_extend16_s(ad)
	if C < 0 {
		goto az
	}
	n = C >> 5
aA:
	if n <= 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if C&2 != 0 {
		goto aB
	}
	ae = bd
aC:
	D = n>>31&n<<1 + ae
	if D == 25905926 {
		goto h
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if be != 61 {
		goto y
	}
	if uint32(n) < 2 {
		goto h
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if bf == 49 {
		goto h
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25905926
	goto a
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto aD
	}
	Z = a8
aE:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if aa == 49 {
		goto aF
	}
	ab = -1
aG:
	if aa == 48 {
		goto aH
	}
	ac = ab
aI:
	l = ac
	goto c
G:
	Y = a7
	goto H
aD:
	Z = b + 86
	goto aE
aF:
	ab = 7
	goto aG
aH:
	ac = 6
	goto aI
ax:
	w = b + 86
	goto ay
az:
	n = bc
	goto aA
aB:
	ae = b + 86
	goto aC
am:
	p = b + 86
	goto an
e:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 25905940
	if i == 3 {
		r = 2
		goto g
	}
	goto as
ao:
	i = bk
	goto ap
aq:
	ag = b + 86
	goto ar
f:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 25905948
	aj = 3
	if j != aj {
		goto a
	}
	r = aj
	goto g
at:
	j = bp
	goto au
av:
	ai = b + 86
	goto aw
ag:
	o = b + 86
	goto ah
b:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 25905966
	if h != 4 {
		goto a
	}
	r = X
	goto g
ai:
	h = bz
	goto aj
ak:
	al = b + 86
	goto al
w:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25905976
	l = 5
	goto c
ae:
	k = b + 86
	goto af
N:
	aq = l
	goto O
P:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bR&1 != 0 {
		goto aJ
	}
	as = 3
aK:
	ax = as
	goto W
aJ:
	as = 0
	goto aK
Q:
	au = 0
	goto R
S:
	av = 1
	goto T
U:
	aw = au
	goto V
}
func Fn9902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var J, f, K, w, n, x, ao, L, N, O, y, P, g, o, c, ap int32
	var h, Q, z, A, i, B, R, aq, ar, d, S, as, T, U, at, p int32
	var C, V, W, D, X, q, Y, E, r, j, k, Z, au, av, aa, ab int32
	var ac, e, ad, aw, ae, af, ax, s, F, t, l, ag, ah, u, ay, G int32
	var H, ai, aj, I, ak, v, al, am, an int32
	_ = ap
	J = l3 + l5
	f = l1 + l5
	if l4 == 0 {
		P = J
		goto a
	}
	K = l4 + l5
	w = l4 + J
	if base.B2i32(l0 == l5)&base.B2i32(l4 <= l1) == 0 {
		goto e
	}
	g = K
	o = l0 + l4
	c = w
b:
	ap = base.B2i32(uint32(f) < uint32(c))
	if uint32(f) < uint32(c) {
		goto f
	}
	h = f
g:
	Q = 0
	if uint32(f) < uint32(c) {
		goto h
	}
	z = c
i:
	if uint32(g) < uint32(z) {
		goto j
	}
	X = l2
	q = g
	Y = o
	E = Q
k:
	if uint32(q) < uint32(h) {
		goto l
	}
	t = q
	l = E
m:
	if l != 0 {
		goto n
	}
	am = t
	an = l5
o:
	m.StepsLeft = a
	return am - an
a:
	g = l5
	o = l0
	c = P
	goto b
e:
	if l4 <= 0 {
		P = w
		goto a
	}
	n = l0
	x = l5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(n) < uint32(l0+l1) {
		goto q
	}
	L = 0
r:
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(L)
	N = 1
	O = n + N
	y = x + N
	if uint32(y) < uint32(K) {
		n = O
		x = y
		goto p
	}
	g = y
	o = O
	c = w
	goto b
q:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	L = ao
	goto r
f:
	h = c
	goto g
h:
	z = f
	goto i
j:
	A = l2
	i = g
	B = o
	R = Q
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	d = R + aq + l6*ar
	if uint32(d) <= 9 {
		goto t
	}
	if 0 <= d {
		goto u
	}
	T = d + 100
	U = int32(uint32(int32(uint32(T)>>1)*26215) >> 17)
	at = U*246 + T
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(at)
	p = U - 10
c:
	C = 1
	V = A + C
	W = B + C
	D = i + C
	if uint32(D) < uint32(z) {
		A = V
		i = D
		B = W
		R = p
		goto s
	}
	X = V
	q = D
	Y = W
	E = p
	goto k
t:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(d)
	p = 0
	goto c
u:
	S = int32(uint32(int32(uint32(d)>>1)*26215) >> 17)
	as = d + S*246
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(as)
	p = S
	goto c
l:
	r = X
	j = q
	k = Y
	Z = E
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(l0+l1) {
		goto w
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = l6 * av
	ab = r + 1
	ac = k
x:
	e = aa + Z
	if uint32(e) <= 9 {
		goto y
	}
	if 0 <= e {
		goto z
	}
	ae = e + 100
	af = int32(uint32(int32(uint32(ae)>>1)*26215) >> 17)
	ax = af*246 + ae
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ax)
	s = af - 10
d:
	F = j + 1
	if uint32(F) < uint32(h) {
		r = ab
		j = F
		k = ac
		Z = s
		goto v
	}
	t = F
	l = s
	goto m
w:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	aa = au
	ab = r
	ac = k + 1
	goto x
y:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(e)
	s = 0
	goto d
z:
	ad = int32(uint32(int32(uint32(e)>>1)*26215) >> 17)
	aw = ad*246 + e
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aw)
	s = ad
	goto d
A:
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(l)
	m.StepsLeft = a
	return t + 1 - l5
n:
	if 0 < l {
		goto A
	}
	ag = 1
	if uint32(l5) < uint32(h) {
		goto B
	}
	ak = ag
	v = l5
C:
	al = ak + (l ^ -1)
	if al == 0 {
		goto D
	}
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(al)
	am = l5
	an = v + 1
	goto o
B:
	ah = ag
	u = l5
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	G = 9
	H = ah - ay + G
	ai = base.B2i32(G < H)
	if G < H {
		goto F
	}
	aj = H
G:
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(aj)
	I = u + 1
	if uint32(I) < uint32(h) {
		ah = ai
		u = I
		goto E
	}
	ak = ai
	v = I
	goto C
F:
	aj = 0
	goto G
D:
	m.StepsLeft = a
	return l5 - v
}
func Fn10084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, j, i, f, K, r, s, t, u, v, w, g, x, k, y int32
	var z, L, N, O, A, l, P, Q, n, h, R, o, S, T, p, B int32
	var U, V, d, q, W, X, Y, C, Z, D, aa, E, ab, ac, F, ad int32
	var G, ae, H, af, I int32
	var e int64
	_ = W
	J = m.G0
	b = J - 224
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto b
	}
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if f < 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = i >> 5
	if i < 0 {
		goto h
	}
	t = s
i:
	if f < t {
		goto j
	}
	u = s
	v = r
k:
	if i < 0 {
		goto l
	}
	w = u
m:
	if f != w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f
b:
	m.G0 = b + 224
	m.StepsLeft = c
	return
j:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 25542748
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(g)
	x = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(g)
	y = b + 220
	z = *(*int32)(unsafe.Add(a, uint32(j)+992))
	if z == g {
		goto n
	}
	n = z
o:
	h = b + 8
	m.StepsLeft = c - 1
	Fn10320(m, n, l1, f, h, y)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < R {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o <= 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S&256 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = o
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if p&64 != 0 {
		goto p
	}
	if p&128 != 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U|T&16 != 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if V&1 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn9332(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25837860
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if X&4 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	C = Y - 4
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Z - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+160))
	E = aa - 4
	if E == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if ab&4 == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	F = ac - 4
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ad - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	H = ae - 4
	if H == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25882208
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if af != 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = i >> 5
	v = K
	goto k
h:
	t = r
	goto i
l:
	w = v
	goto m
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+156))
	m.StepsLeft = c - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	A = 0
	m.StepsLeft = c - 1
	l = Fn10315(m, j+8, O, A, y)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if A < P {
		goto a
	}
	if l != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(Q)+992)) = l
		n = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 7
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = o + f
	goto a
p:
	m.StepsLeft = c - 1
	Fn9332(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 9221120237041090560
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 1
	goto a
q:
	m.StepsLeft = c - 1
	Fn9332(m, l2)
	a = m.M
	c = m.StepsLeft
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	if p&B == 0 {
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 9218868437227405312
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = -4503599627370496
	goto a
f:
	m.StepsLeft = c - 1
	d = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	Fn9337(m, l2, d)
	a = m.M
	c = m.StepsLeft
	goto a
r:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25882208
	m.StepsLeft = c - 1
	W = Fn9515(m, d, h)
	a = m.M
	c = m.StepsLeft
	goto s
}
func Fn10296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, J, s, e, t, c, i, u, K, L, N, O, j, v, k, P int32
	var w, Q, l, x, R, y, S, T, U, V, z, A, f, B, C, W int32
	var g, d, n, D, X, Y, Z, o, E, p, aa, F, ab, G, q, ac int32
	var ad, H, ae, af, ag, h int32
	var I int64
	r = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < J {
		h = r
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = I
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto e
	}
	c = s
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if 0 < i {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if z <= 0 {
		h = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if A == 0 {
		goto i
	}
	g = z
	d = A
j:
	n = 0
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g <= n)|base.B2i32(n < D) != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g <= Y {
		goto l
	}
	o = g << 3
	if o == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	E = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto n
	}
	p = E
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aa == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
c:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	G = p
	q = o
p:
	if q != 0 {
		goto q
	}
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = ad
s:
	if 0 < H {
		h = n
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ag
	h = 1
a:
	m.StepsLeft = b
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	e = Fn1061(m, 524)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		base.MemoryFill(m, e+8, int32(0), int32(516))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 32
		t = e + 12
		*(*int32)(unsafe.Add(a, uint32(e))) = t
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = t
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto b
g:
	u = 0
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u < K {
		h = u
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i <= N {
		goto t
	}
	j = i << 4
	if j == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto b
	}
	k = v
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
d:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = j
	x = k
w:
	if l != 0 {
		goto x
	}
y:
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < S {
		h = y
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = V
	goto h
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	l = i << 4
	x = O
	goto w
u:
	k = 25542640
	goto v
x:
	R = *(*int32)(unsafe.Add(a, uint32(L)))
	base.MemoryCopy(m, x, R, l)
	goto y
i:
	m.StepsLeft = b - 1
	f = Fn1061(m, 80)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		B = 8
		base.MemoryFill(m, f+B, int32(0), int32(72))
		C = f + 16
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = C
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
		*(*int32)(unsafe.Add(a, uint32(f))) = C
		W = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		g = W
		d = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto b
k:
	H = D
	goto s
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Z
	q = g << 3
	goto p
m:
	p = 25542640
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(X)))
	base.MemoryCopy(m, G, ac, q)
	goto r
}
func Fn10729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, as, d, G, n, H, I, J, K, w, r, L, j, s, h, at int32
	var au, av, e, x, N, O, P, Q, y, R, t, aw, S, ax, ay, z int32
	var A, B, T, U, V, C, W, D, X, Y, i, o, Z, az, u, k int32
	var aA, aa, ab, ac, ad, ae, E, af, p, aB, q, ag, v, aC, aD, ah int32
	var aE, aF, c, aG, F, aH, aI, ai, f, aj, ak, aJ, aK, aL, al, aM int32
	var am, aN, an, ao, aO, aP, ap, aQ, aq, aR, ar, aS, aT, g int32
	_, _ = aE, aH
	l = 0
	as = m.G0
	d = as + -64
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < G {
		g = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		goto m
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if H != 0 {
		goto n
	}
	J = 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = w - 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = l
	s = l
	h = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto q
	}
	e = n
r:
	if e == 0 {
		i = j
		o = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&x == 0 {
		i = j
		o = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != 0 {
		goto s
	}
	if h != 0 {
		goto t
	}
	P = e
u:
	if h != 0 {
		goto v
	}
	Q = e
w:
	i = P
	o = Q
b:
	Z = s + 1
	if Z != J {
		j = i
		s = Z
		h = o
		goto p
	}
	if i == 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = i
	k = az
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aA == 0 {
		E = k
		goto g
	}
	aa = 16
	ab = k - aa
	ac = 0
	if base.B2i32(ab == ac)|base.B2i32(ab == aa) == ac {
		E = k
		goto g
	}
	ad = 48
	if L&ad == ad {
		goto y
	}
	ae = k
z:
	E = ae
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af == 0 {
		goto A
	}
	q = af
	ag = G
B:
	v = 1
	if 0 < ag {
		g = v
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	ah = 0
	m.StepsLeft = b - 1
	aE = Fn8749(m, d, aC, ah, -1)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF <= ah {
		goto C
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&4 == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = aP - 4
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = aR - 4
	if ar == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aS {
		g = v
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= aT {
		g = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	g = v
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return g
m:
	g = 1
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if I <= 0 {
		g = 1
		goto a
	}
	J = I
	goto o
q:
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if at <= s {
		i = j
		o = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au+s<<2)))
	e = av
	goto r
h:
	if j != 0 {
		goto D
	}
	Y = e
E:
	i = Y
	o = h
	goto b
F:
	y = N
	R = O
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(y)))
	if t != 0 {
		goto H
	}
	S = 0
I:
	if S != w {
		goto i
	}
	if w == 0 {
		goto J
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K+r))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t+r))))
	if ax != ay {
		goto i
	}
	z = 0
	if r == z {
		D = z
		goto j
	}
	A = K
	B = t
	T = r
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U == V {
		goto L
	}
	D = U - V
j:
	if D == 0 {
		goto M
	}
i:
	X = R - 1
	if X != 0 {
		y = y + 4
		R = X
		goto G
	}
	goto h
s:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 0 < O {
		goto F
	}
	goto h
t:
	P = j
	goto u
v:
	Q = h
	goto w
M:
	u = e
	k = x
	goto f
H:
	m.StepsLeft = b - 1
	aw = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	S = aw
	goto I
J:
	u = e
	k = x
	goto f
L:
	C = 1
	W = T - C
	if W != 0 {
		A = A + C
		B = B + C
		T = W
		goto K
	}
	D = z
	goto j
D:
	Y = j
	goto E
x:
	g = 1
	goto a
y:
	ae = 8
	goto z
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = 1
	goto a
A:
	m.StepsLeft = b - 1
	p = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 25907572
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = p
	ag = aB
	goto B
k:
	m.StepsLeft = b - 1
	Fn8933(m, ao, c, l3)
	a = m.M
	b = m.StepsLeft
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
C:
	m.StepsLeft = b - 1
	c = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto O
	}
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = 0
	m.StepsLeft = b - 1
	aH = Fn8750(m, c+4, d, F)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(F)
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F < aI {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ai != 0 {
		ao = ai
		goto k
	}
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto P
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 6433
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 25857440
	m.StepsLeft = b - 1
	ak = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	if ak == aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8
R:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aJ <= 0 {
		ao = f
		goto k
	}
	m.StepsLeft = b - 1
	Fn8930(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aK&4 == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = aL - 4
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	am = aM - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = aN - 4
	if an == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto R
}
func Fn10834(m *base.Module, l0 float64) float64 {
	z := m.M
	var k int64
	var l, o, e, p, q, f, r, b, s int32
	var y, t, g, a, u, v, w, c, n, d, h, i, j, x float64
	k = base.I64_reinterpret_f64(l0)
	l = base.I32_wrap_i64(int64(uint64(k) >> 32))
	if l <= 1048575 {
		goto a
	}
	g = l0
	o = 0
	e = l
b:
	if 2146435072 <= e {
		goto c
	}
	p = 20
	q = 1048575
	f = e & q
	r = f + 614244
	b = e>>(uint(p)%32) + o + int32(uint32(r)>>(uint(p)%32)) - 1023
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(g)&4294967295|base.I64_extend_i32_u(r&1048576|f^1072693248)<<32), float64(-1))
	s = 2
	if uint32((e+s)&q) <= uint32(s) {
		goto d
	}
	c = base.F64_div(a, base.F64_add(a, float64(2)))
	n = base.F64_mul(c, c)
	d = base.F64_mul(n, n)
	h = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(n, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	i = base.F64_convert_i32_s(b)
	if 0 < f-398458|(440401-f) {
		goto e
	}
	if b == 0 {
		goto f
	}
	x = base.F64_sub(base.F64_mul(i, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(c, base.F64_sub(a, h)), base.F64_mul(i, float64(-1.9082149292705877e-10))), a))
g:
	return x
a:
	if base.I32_wrap_i64(k)|l&2147483647 == 0 {
		goto h
	}
	if k < 0 {
		goto i
	}
	t = base.F64_mul(l0, float64(1.8014398509481984e+16))
	g = t
	o = -54
	e = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(t)) >> 32))
	goto b
h:
	y = *(*float64)(unsafe.Add(z, _consts[118]))
	return base.F64_div(float64(-1.8014398509481984e+16), y)
i:
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
c:
	return base.F64_add(g, g)
d:
	if base.F64_eq(a, float64(0)) != 0 {
		goto j
	}
	v = base.F64_mul(base.F64_mul(a, a), base.F64_add(base.F64_mul(a, float64(-0.3333333333333333)), float64(0.5)))
	if b == 0 {
		goto k
	}
	w = base.F64_convert_i32_s(b)
	return base.F64_sub(base.F64_mul(w, float64(0.6931471803691238)), base.F64_sub(base.F64_add(v, base.F64_mul(w, float64(-1.9082149292705877e-10))), a))
j:
	if b == 0 {
		x = float64(0)
		goto g
	}
	u = base.F64_convert_i32_s(b)
	return base.F64_add(base.F64_mul(u, float64(0.6931471803691238)), base.F64_mul(u, float64(1.9082149292705877e-10)))
k:
	return base.F64_sub(a, v)
e:
	j = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	if b != 0 {
		return base.F64_sub(base.F64_mul(i, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(j, base.F64_add(base.F64_mul(i, float64(1.9082149292705877e-10)), base.F64_mul(c, base.F64_add(j, h)))), a))
	}
	return base.F64_add(a, base.F64_sub(base.F64_mul(c, base.F64_add(j, h)), j))
f:
	return base.F64_sub(a, base.F64_mul(c, base.F64_sub(a, h)))
}
