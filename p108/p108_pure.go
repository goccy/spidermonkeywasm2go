//go:build !arm64 && !amd64

package p108

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p107"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aB, c, Z, aa, ab, p, ac, q, aC, v, aD, aE, D, E, aF int32
	var F, aG, r, aH, j, l, ad, ae, G, aI, aJ, n, aK, aL, aM, af int32
	var aN, aO, H, aP, s, aQ, g, aR, aS, aT, aU, aV, aW, t, ag, ah int32
	var w, aX, aY, aZ, I, a0, ai, k, d, h, x, a1, a2, aj, y, z int32
	var a3, a4, a5, A, a6, a7, J, a8, a9, ak, ba, e, K, bb, L, al int32
	var N, bc, O, am, P, bd, be, an, bf, f, Q, bg, R, ao, S, bh int32
	var T, ap, bi, bj, bk, bl, U, V, W, bm, aq, bn, bo, bp, ar, i int32
	var X, as, at, au, bq, br int32
	var o, u, av, bs, bt, bu, bv, bw, bx, by, B, aw, ax, C, ay, az int64
	var aA int64
	_, _, _, _ = aH, aI, aQ, bx
	Y = 0
	o = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	Z = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	aa = l0
	ab = Z
	p = Y
	u = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(aa) {
		goto c
	}
	ac = 16
	q = c + ac
	aC = m.G0
	v = aC - ac
	m.G0 = v
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(aE) <= uint32(aD) {
		E = 0
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn33(m, q, v+8)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		E = D
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bs = int64(uint64(av) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(q)+8)) = uint32(bs)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = base.I32_wrap_i64(av) & 7
	E = D
d:
	m.G0 = v + 16
	if E == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch aF - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	g = c + 16
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch aR {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = aW
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	ag = t
n:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ah) < uint32(ag) {
		goto o
	}
p:
	w = p
	B = u
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = aY
	ab = aX
	p = w
	u = B
	goto f
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = c + 32
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(c)+43)))
	if a0 < 0 {
		goto r
	}
	ai = I
s:
	k = m.G0
	d = k + -64
	m.G0 = d
	h = base.I32_wrap_i64(u)
	if h == 0 {
		C = o
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x == 0 {
		C = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = x + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a2
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k + -12
	y = k + -20
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	A = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+792))
	*(*int32)(unsafe.Add(a, uint32(A)+792)) = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = A
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = a7
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J + 52
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+52))
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = k + -40
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = k + -32
	m.StepsLeft = b - 1
	ba = Fn91(m, a9, ai, p, ak)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P + 52
	bd = *(*int32)(unsafe.Add(a, uint32(P)+52))
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = k + -56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	an = k + -48
	m.StepsLeft = b - 1
	Fn92(m, be, ak, an)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	aw = Fn104(m, bf, an, 1)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto u
	}
v:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	ax = aw
w:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+88))
	W = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = W
	if W != 0 {
		goto x
	}
	aq = 0
y:
	*(*int32)(unsafe.Add(a, uint32(U)+84)) = aq
	if V != 0 {
		goto z
	}
A:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	C = ax
e:
	m.G0 = d - -64
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ay
	i = c + 4
	if base.B2i32(C == ay) == ar {
		goto B
	}
C:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if as == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = base.I64_extend_i32_u(as) | base.I64_extend_i32_u(X)<<32
E:
	aA = az
F:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if au != 0 {
		goto G
	}
H:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	if bq < 0 {
		goto I
	}
J:
	m.G0 = c + 48
	m.StepsLeft = b
	return aA
c:
	goto q
i:
	H = 16
	aP = m.G0
	s = aP - H
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	m.StepsLeft = b - 1
	aQ = Fn33(m, c+H, s+8)
	a = m.M
	b = m.StepsLeft
	bw = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + H
	w = base.I32_wrap_i64(bw)
	B = u
	goto b
h:
	j = c + 4
	l = c + 16
	m.StepsLeft = b - 1
	bu = Fn28(m, l)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	G = base.I32_wrap_i64(bu)
	if uint32(ad) < uint32(ae+G) {
		goto K
	}
	m.StepsLeft = b - 1
	Fn609(m, j, ae, G)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + G
L:
	n = c + 32
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n)+11)))
	if aK < 0 {
		goto M
	}
N:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aM
	bv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bv
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
	aN = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if aN < 0 {
		goto O
	}
P:
	w = p
	B = u
	goto b
g:
	F = 16
	aG = m.G0
	r = aG - F
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	m.StepsLeft = b - 1
	aH = Fn33(m, c+F, r+8)
	a = m.M
	b = m.StepsLeft
	bt = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + F
	w = p
	B = bt
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	m.StepsLeft = b - 1
	aI = Fn40(m, j, 8637602)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto N
O:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto P
m:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	t = aV + 4
	goto a
l:
	m.StepsLeft = b - 1
	by = Fn28(m, g)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	t = aU + base.I32_wrap_i64(by)
	goto a
k:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	t = aT + 8
	goto a
j:
	m.StepsLeft = b - 1
	bx = Fn28(m, g)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = aS
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	goto p
r:
	ai = aZ
	goto s
t:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+1100)) = 0
	K = e + 1104
	bb = *(*int32)(unsafe.Add(a, uint32(e)+1104))
	if K == bb {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	N = e + 1128
	bc = *(*int32)(unsafe.Add(a, uint32(e)+1128))
	if N == bc {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	ax = o
	goto w
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	L = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1104)) = L + 3936
	al = *(*int32)(unsafe.Add(a, uint32(L)+3940))
	*(*int32)(unsafe.Add(a, uint32(e)+1108)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+3940)) = K
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1128)) = O + 3816
	am = *(*int32)(unsafe.Add(a, uint32(O)+3820))
	*(*int32)(unsafe.Add(a, uint32(e)+1132)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+3820)) = N
	goto T
u:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+1100)) = 0
	Q = f + 1104
	bg = *(*int32)(unsafe.Add(a, uint32(f)+1104))
	if Q == bg {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	S = f + 1128
	bh = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	if S == bh {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	goto v
U:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	R = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1104)) = R + 3936
	ao = *(*int32)(unsafe.Add(a, uint32(R)+3940))
	*(*int32)(unsafe.Add(a, uint32(f)+1108)) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+3940)) = Q
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = T + 3816
	ap = *(*int32)(unsafe.Add(a, uint32(T)+3820))
	*(*int32)(unsafe.Add(a, uint32(f)+1132)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3820)) = S
	goto X
x:
	bm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aq = bm
	goto y
z:
	bn = *(*int32)(unsafe.Add(a, uint32(V)+792))
	*(*int32)(unsafe.Add(a, uint32(V)+792)) = bn - 1
	goto A
B:
	m.StepsLeft = b - 1
	Fn34(m, i, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, i, C)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	if X == 0 {
		az = 0
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	at = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	aA = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto H
I:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn70(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, ak, aU, aV, aW, aX, al, G, aY, am, H, u, an, ao, ap int64
	var aZ, h, aq, ar, as, at, o, a0, v, a1, a2, I, J, a3, a4, au int32
	var q, a5, j, a6, a7, a8, a9, ba, bb, r, av, aw, bc, bd, be, c int32
	var i, s, w, bf, bg, bh, bi, bj, x, bk, bl, t, ax, bm, ay, bn int32
	var K, L, bo, y, bp, bq, br, bs, bt, bu, N, O, bv, e, P, bw int32
	var Q, az, R, bx, S, aA, z, by, bz, bA, A, bB, bC, g, T, bD int32
	var p, bE, d, bF, bG, bH, aB, bI, bJ, bK, bL, B, aC, bM, bN, bO int32
	var bP, bQ, aD, aE, aF, bR, bS, bT, bU, bV, aG, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, aH, C, U, b6, b7, b8, V, b9, aI, aJ, D int32
	var f, W, ca, X, aK, Y, cb, Z, aL, aa, ab, ac, cc, aM, cd, ad int32
	var ae, af, ce, aN, cf, E, aO, cg, l, ch, ci, cj, ck, cl, cm, cn int32
	var ag, ah, ai, co, aP, cp, aQ, k, aj, aR, aS, aT int32
	_, _ = aW, a5
	n = 0
	aZ = m.G0
	h = aZ - 32
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0
	aq = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aq
	ar = l0
	as = aq
	F = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) <= uint32(ar) {
		goto c
	}
	at = 16
	o = h + at
	a0 = m.G0
	v = a0 - at
	m.G0 = v
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(a2) <= uint32(a1) {
		J = 0
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn33(m, o, v+8)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		J = I
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aU = int64(uint64(ak) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(aU)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = base.I32_wrap_i64(ak) & 7
	J = I
d:
	m.G0 = v + 16
	if J == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if a3 == 1 {
		goto i
	}
	j = h + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch a6 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = bb
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	av = r
n:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aw) < uint32(av) {
		goto o
	}
p:
	al = F
q:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = bd
	as = bc
	F = al
	goto h
r:
	be = m.G0
	c = be - 96
	m.G0 = c
	i = base.I32_wrap_i64(F)
	if i == 0 {
		u = n
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		u = n
		goto e
	}
	w = c + 88
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	bh = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bg)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = x
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = bl
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = G
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+55)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = G
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(ax)
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	if ay == t {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	K = bn
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L + 12
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	y = c + 32
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 3
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bs
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+26)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	N = Fn1089(m, bu, 25925568, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 12
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	if N == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	by = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	A = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+792))
	*(*int32)(unsafe.Add(a, uint32(A)+792)) = bB + 1
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = A
	bC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = bC
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	T = 0
	bD = *(*int32)(unsafe.Add(a, uint32(g)+88))
	p = bD + 72
	bE = m.G0
	d = bE - 32
	m.G0 = d
	bF = *(*int32)(unsafe.Add(a, uint32(g)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[0])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+2112))
	aB = g + 48
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI
	m.StepsLeft = b - 1
	bJ = Fn6838(m, g, p, d+8, 8637704, 14)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bJ == T {
		D = T
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(B+56)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1036)))
	if bM == 0 {
		goto v
	}
w:
	aH = 0
	C = aH
	U = aH
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch C {
	case 0, 3:
		goto f
	default:
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+56)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+U)))
	if b8 != 0 {
		goto f
	}
	V = 0
	m.StepsLeft = b - 1
	b9 = Fn6632(m, g, p, C, V)
	a = m.M
	b = m.StepsLeft
	if b9 == V {
		D = V
		goto b
	}
f:
	aI = 1
	aJ = U + 8
	if aJ != 776 {
		C = C + aI
		U = aJ
		goto x
	}
	D = aI
b:
	m.G0 = d + 32
	if D == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = af
	if af != 0 {
		goto z
	}
	aN = 0
A:
	*(*int32)(unsafe.Add(a, uint32(ad)+84)) = aN
	if ae != 0 {
		goto B
	}
C:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cg = m.G0
	l = cg - 16
	m.G0 = l
	if aO != 0 {
		goto D
	}
	am = 0
E:
	m.G0 = l + 16
	H = am
g:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	m.StepsLeft = b - 1
	Fn175(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn175(m, c+72)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = ai
	if ai != 0 {
		goto F
	}
	aP = 0
G:
	*(*int32)(unsafe.Add(a, uint32(ag)+84)) = aP
	if ah != 0 {
		goto H
	}
I:
	u = H
e:
	m.G0 = c + 96
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aQ
	an = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = an
	k = h + 4
	if base.B2i32(u == an) == aQ {
		goto J
	}
K:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aR == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ao = base.I64_extend_i32_u(aR) | base.I64_extend_i32_u(aj)<<32
M:
	ap = ao
N:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if aT != 0 {
		goto O
	}
P:
	m.G0 = h + 32
	m.StepsLeft = b
	return ap
c:
	goto r
i:
	a4 = m.G0
	au = 16
	q = a4 - au
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	m.StepsLeft = b - 1
	a5 = Fn33(m, o, q+8)
	a = m.M
	b = m.StepsLeft
	aV = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + au
	al = aV
	goto q
m:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	r = ba + 4
	goto a
l:
	m.StepsLeft = b - 1
	aX = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	r = a9 + base.I32_wrap_i64(aX)
	goto a
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	r = a8 + 8
	goto a
j:
	m.StepsLeft = b - 1
	aW = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	av = a7
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	goto p
s:
	K = 0
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+1100)) = 0
	P = e + 1104
	bw = *(*int32)(unsafe.Add(a, uint32(e)+1104))
	if P == bw {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	R = e + 1128
	bx = *(*int32)(unsafe.Add(a, uint32(e)+1128))
	if R == bx {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	H = n
	goto g
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	Q = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1104)) = Q + 3936
	az = *(*int32)(unsafe.Add(a, uint32(Q)+3940))
	*(*int32)(unsafe.Add(a, uint32(e)+1108)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+3940)) = P
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1128)) = S + 3816
	aA = *(*int32)(unsafe.Add(a, uint32(S)+3820))
	*(*int32)(unsafe.Add(a, uint32(e)+1132)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+3820)) = R
	goto T
v:
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+6)))
	if bQ&2 != 0 {
		goto U
	}
	aF = B
V:
	bR = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(aF) | -498216206336
	bS = *(*int32)(unsafe.Add(a, uint32(g)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+736))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bV
	aG = 8
	m.StepsLeft = b - 1
	bW = Fn6838(m, g, p, d+28, d+aG, aG)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bW == 0 {
		goto W
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+56)))
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b2)+1036)) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	goto w
U:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+840))
	if aD != 0 {
		goto X
	}
	aE = B
Y:
	aF = aE
	goto V
X:
	aE = aD
	goto Y
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	D = T
	goto b
y:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+1100)) = 0
	W = f + 1104
	ca = *(*int32)(unsafe.Add(a, uint32(f)+1104))
	if W == ca {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	Y = f + 1128
	cb = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	if Y == cb {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = ac
	if ac != 0 {
		goto ad
	}
	aM = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = aM
	if ab != 0 {
		goto af
	}
ag:
	H = n
	goto g
Z:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	X = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1104)) = X + 3936
	aK = *(*int32)(unsafe.Add(a, uint32(X)+3940))
	*(*int32)(unsafe.Add(a, uint32(f)+1108)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+3940)) = W
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = Z + 3816
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+3820))
	*(*int32)(unsafe.Add(a, uint32(f)+1132)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+3820)) = Y
	goto ac
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aM = cc
	goto ae
af:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+792))
	*(*int32)(unsafe.Add(a, uint32(ab)+792)) = cd - 1
	goto ag
z:
	ce = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aN = ce
	goto A
B:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)+792))
	*(*int32)(unsafe.Add(a, uint32(ae)+792)) = cf - 1
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 52
	ch = *(*int32)(unsafe.Add(a, uint32(E)+52))
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ch
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(aO) | -498216206336
	m.StepsLeft = b - 1
	aY = Fn81(m, E, l+8)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	am = aY
	goto E
F:
	co = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aP = co
	goto G
H:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+792))
	*(*int32)(unsafe.Add(a, uint32(ah)+792)) = cp - 1
	goto I
J:
	m.StepsLeft = b - 1
	Fn34(m, k, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, k, u)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	if aj == 0 {
		ao = 0
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	ap = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto P
}
func Fn218(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	var E, b, F, k, G, s, H, I, J, K, L, l, t, M, N, g int32
	var O, n, P, Q, R, S, T, u, U, c, v, w, h, V, d, ap int32
	var x, W, X, Y, Z, aa, o, ab, i, p, e, j, y, z, q, ac int32
	var ad, ae, af, A, ag, f, ah, B, ai, aj, ak, C, r, al int32
	var D, am int64
	var an, ao float64
	_ = ap
	E = 0
	D = base.I64_reinterpret_f64(l0)
	am = int64(uint64(D) >> 32)
	b = base.I32_wrap_i64(am)
	F = 2146435072
	if b&F == F {
		goto c
	}
	k = base.I32_wrap_i64(D)
	if b <= 0 {
		goto d
	}
e:
	G = b >> 20
	if G == 0 {
		goto f
	}
	O = b
	n = k
	P = G
g:
	Q = O&1048575 | 1048576
	R = P - 1023
	if R&1 != 0 {
		goto h
	}
	T = Q
	u = n
i:
	U = 1
	c = T<<(uint(U)%32) | int32(uint32(u)>>31)
	v = u << (uint(U) % 32)
	w = 0
	h = 2097152
	V = E
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = w + h
	ap = base.B2i32(c < d)
	if c < d {
		goto k
	}
	x = d + h
l:
	if c < d {
		goto m
	}
	W = d
n:
	X = 1
	Y = (c-W)<<(uint(X)%32) | int32(uint32(v)>>31)
	Z = v << (uint(X) % 32)
	if c < d {
		goto o
	}
	aa = h
p:
	o = aa + V
	ab = int32(uint32(h) >> 1)
	if ab != 0 {
		c = Y
		v = Z
		w = x
		h = ab
		V = o
		goto j
	}
	i = Y
	p = Z
	e = x
	j = -2147483648
	y = 0
	z = E
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = j + z
	ac = base.B2i32(uint32(p) < uint32(q))
	if (ac|base.B2i32(i != e))&base.B2i32(i <= e) == 0 {
		goto r
	}
	af = i
	A = p
	ag = e
	f = y
	ah = z
s:
	B = 1
	ai = af<<(uint(B)%32) | int32(uint32(A)>>31)
	aj = A << (uint(B) % 32)
	ak = int32(uint32(j) >> (uint(B) % 32))
	if ak != 0 {
		i = ai
		p = aj
		e = ag
		j = ak
		y = f
		z = ah
		goto q
	}
	if ai|aj == 0 {
		C = f
		r = o
		goto a
	}
	if f == -1 {
		goto t
	}
	C = f&1 + f
	r = o
a:
	al = 1
	m.StepsLeft = a
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(r<<31|int32(uint32(C)>>(uint(al)%32))) | base.I64_extend_i32_u(R<<19&-1048576+r>>(uint(al)%32)+1071644672)<<32)
c:
	m.StepsLeft = a
	return base.F64_add(l0, base.F64_mul(l0, l0))
b:
	m.StepsLeft = a
	return ao
u:
	an = base.F64_sub(l0, l0)
	ao = base.F64_div(an, an)
	goto b
d:
	if b&2147483647|k == 0 {
		ao = l0
		goto b
	}
	if D < 0 {
		goto u
	}
	goto e
f:
	if am == 0 {
		goto v
	}
	l = b
	t = k
	M = 1
w:
	N = 0
	if uint32(l) < 1048576 {
		goto x
	}
	g = N
y:
	O = int32(int64(int32(uint32(t)>>(uint(N-g)%32))) | int64(l<<(uint(g)%32)))
	n = t << (uint(g) % 32)
	P = M - g
	goto g
v:
	s = k
	H = 21
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 21
	J = H - I
	K = s << (uint(I) % 32)
	L = int32(uint32(s) >> 11)
	if L == 0 {
		s = K
		H = J
		goto z
	}
	l = L
	t = K
	M = J - 20
	goto w
x:
	g = 20 - (base.I32_clz(l) ^ 31)
	goto y
h:
	S = 1
	T = Q<<(uint(S)%32) | int32(uint32(n)>>31)
	u = n << (uint(S) % 32)
	goto i
k:
	x = w
	goto l
m:
	W = 0
	goto n
o:
	aa = 0
	goto p
r:
	ad = 0
	ae = j + q
	af = i - e - ac
	A = p - q
	ag = e + base.B2i32(q < ad)&base.B2i32(ad <= ae)
	f = j + y
	ah = ae
	goto s
t:
	C = 0
	r = o + 1
	goto a
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, w, x, G, y, H, k, e, f, g, l, n, z, h, A int32
	var i, j, o, B, C, I, J, p, q, r, K, s, L, N, t, O int32
	var P, Q, u, R, S, T, U, D, E, V, W, X, c int32
	var F int64
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	v = d & 2097152
	w = int32(uint32(v)>>21) + l4
	if d&8388608 == 0 {
		goto d
	}
	x = 0
	if l2 == x {
		k = x
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	y = base.B2i32(-65 < G)
	if l2 == 1 {
		k = y
		goto b
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	k = y + base.B2i32(-65 < H)
b:
	e = l1
	f = k + w
e:
	if v != 0 {
		goto f
	}
	g = 1114112
g:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+12)))
	if uint32(f) < uint32(l) {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	V = Fn298(m, D, E, g, e, l2)
	b = m.M
	a = m.StepsLeft
	if V != 0 {
		c = 1
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(E)+12))
	m.StepsLeft = a - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, D, l3, l4)
	b = m.M
	a = m.StepsLeft
	c = X
a:
	m.StepsLeft = a
	return c
d:
	e = 0
	f = w
	goto e
f:
	g = 43
	goto g
h:
	if d&16777216 == 0 {
		goto i
	}
	F = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = base.I32_wrap_i64(F)&-1612709888 | 536870960
	p = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	K = Fn298(m, q, r, g, e, l2)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		c = p
		goto a
	}
	s = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((l-f)&65535) <= uint32(s&65535) {
		goto k
	}
	L = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, q, 48)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		s = s + 1
		goto j
	}
	c = p
	goto a
k:
	T = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, q, l3, l4)
	b = m.M
	a = m.StepsLeft
	if U != 0 {
		c = p
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = F
	m.StepsLeft = a
	return 0
l:
	t = 1
	m.StepsLeft = a - 1
	O = Fn298(m, j, i, g, e, l2)
	b = m.M
	a = m.StepsLeft
	if O != 0 {
		c = t
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, j, l3, l4)
	b = m.M
	a = m.StepsLeft
	if Q != 0 {
		c = t
		goto a
	}
	u = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((n-h)&65535) <= uint32(u&65535) {
		goto n
	}
	R = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, A)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		u = u + 1
		goto m
	}
	c = t
	goto a
i:
	n = l - f
	z = 0
	switch int32(uint32(d)>>29)&3 - 1 {
	case 0, 2:
		goto o
	case 1:
		goto p
	default:
		h = z
	}
c:
	A = d & 2097151
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = z
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 65535
	if uint32(h&B) <= uint32(o&B) {
		goto l
	}
	C = 1
	I = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, j, A)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		o = o + C
		goto q
	}
	c = C
	goto a
p:
	h = int32(uint32(n&65534) >> 1)
	goto c
o:
	h = n
	goto c
n:
	m.StepsLeft = a
	return 0
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, v, w, x, k, y, d, e, c, j, z, l, n, S, A, B int32
	var o, T, C, D, E, p, F, G, H, I, J, K, t, f, q, U int32
	var L, r, N, g, V, h, O, P, Q, s, W, X, Y, Z, R, aa int32
	var ab, u int32
	i = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = i
	y = i
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y != 0 {
		u = i
		goto c
	}
	if uint32(l2) < uint32(k) {
		h = k
		goto a
	}
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l1 + e
	j = l2 - e
	if uint32(j) <= 7 {
		goto h
	}
	z = (c + 3) & -4
	if z == c {
		goto i
	}
	l = z - c
	n = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	if S == 10 {
		r = n
		goto b
	}
	A = n + 1
	if l != A {
		n = A
		goto j
	}
	B = j - 8
	if uint32(B) < uint32(l) {
		f = l
		goto d
	}
	D = B
	E = l
k:
	p = E
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 16843008
	G = p + c
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	I = 168430090
	J = *(*int32)(unsafe.Add(b, uint32(G+4)))
	K = -2139062144
	if (F-(H^I)|H)&(F-(J^I)|J)&K != K {
		f = p
		goto d
	}
	t = p + 8
	if uint32(t) <= uint32(D) {
		p = t
		goto l
	}
	f = t
d:
	if f == j {
		goto m
	}
	q = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q+(f+c)))))
	if U == 10 {
		goto o
	}
	L = q + 1
	if l2-f-e != L {
		q = L
		goto n
	}
	h = l2
a:
	if l2 == d {
		u = i
		goto c
	}
	O = d
	P = h
	Q = 1
	s = l2
p:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W != 0 {
		goto q
	}
r:
	if s != d {
		goto s
	}
	R = 0
t:
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(R)
	aa = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, w, l1+d, s-d)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		k = P
		y = Q
		d = O
		goto f
	}
u:
	u = 1
c:
	m.StepsLeft = a
	return u
v:
	h = g
	goto a
b:
	N = r + e
	g = N + 1
	if uint32(l2) <= uint32(N) {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r+c))))
	if V != 10 {
		goto e
	}
	O = g
	P = g
	Q = 0
	s = g
	goto p
i:
	D = j - 8
	E = 0
	goto k
w:
	o = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o+c))))
	if T == 10 {
		r = o
		goto b
	}
	C = o + 1
	if j != C {
		o = C
		goto x
	}
	h = l2
	goto a
h:
	if l2 != e {
		goto w
	}
	h = l2
	goto a
m:
	h = l2
	goto a
o:
	r = q + f
	goto b
e:
	if uint32(g) <= uint32(l2) {
		e = g
		goto g
	}
	goto v
q:
	X = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, w, 21521898, 4)
	b = m.M
	a = m.StepsLeft
	if Y != 0 {
		goto u
	}
	goto r
s:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l1+s-1))))
	R = base.B2i32(Z == 10)
	goto t
}
func Fn357(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var x, y, aH, z, aI, A, B, aJ, aK, C, D, i, aL, E, F, aM int32
	var aN, G, H, j, aO, I, J, K, aP, L, N, O, P, aQ, aR, Q int32
	var aS, R, S, aT, aU, aV, d, T, aW, U, h, V, aX, f, g, W int32
	var X, aY, aZ, Y, a0, a1, a2, Z, a3, a4, a5, a6, aa, a7, ab, ac int32
	var ad, a8, ae, af, ag, a9, ah, ai, b, k, aj, ba, l, ak, bb, n int32
	var al, bc, o, am, an, bd, p, ao, be, q, ap, bf, aq, bg, r, ar int32
	var bh, s, as, bi, t, at, bj, u, au, av, bk, v, aw, bl, w, ax int32
	var bm, ay, bn, az, aA, aB, aC, bo, aD, aE, bp, c int32
	var bq, aF, aG int64
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y == aH {
		goto c
	}
d:
	aV = m.G0
	d = aV - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 21525133
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 21525220
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	aW = m.G0
	U = 16
	h = aW - U
	m.G0 = h
	V = d + 20
	bq = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bq
	aX = m.G0
	f = aX - U
	m.G0 = f
	g = h + 4
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X&T != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	m.StepsLeft = e - 1
	Fn535(m, f, 25335264, a2, a3, a4)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = e
	return c & 65535
f:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	c = base.I32_popcnt(bp&4095) + 348
	goto a
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = base.I32_rem_s(aC, int32(25))
	if bo != 0 {
		goto h
	}
	aD = 15
i:
	if aD&aC != 0 {
		goto j
	}
	aE = 366
k:
	c = aE
	goto a
l:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= 1501 {
		goto b
	}
	if 2488 <= uint32(b) {
		goto m
	}
	k = 0
n:
	aj = k + 19
	ba = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[1])))
	if b < ba {
		goto o
	}
	l = aj
p:
	ak = l + 10
	bb = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[1])))
	if b < bb {
		goto q
	}
	n = ak
r:
	al = n + 5
	bc = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[1])))
	if b < bc {
		goto s
	}
	o = al
t:
	am = 2
	an = o + am
	bd = *(*int32)(unsafe.Add(a, uint32(an<<(uint(am)%32))+uint32(_consts[1])))
	if b < bd {
		goto u
	}
	p = an
v:
	ao = p + 1
	be = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[1])))
	if b < be {
		goto w
	}
	q = ao
x:
	ap = q + 1
	bf = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[1])))
	if b < bf {
		goto y
	}
	aq = ap
z:
	bg = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[1])))
	if b != bg {
		goto A
	}
	az = 0
B:
	aA = az
C:
	if aA != 0 {
		goto D
	}
	aB = 365
E:
	c = aB
	goto a
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = base.I32_rem_s(ag, int32(25))
	if a9 != 0 {
		goto G
	}
	ah = 15
H:
	if ah&ag != 0 {
		goto I
	}
	ai = 366
J:
	c = ai
	goto a
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = base.I32_rem_s(ad, int32(25))
	if a8 != 0 {
		goto L
	}
	ae = 15
M:
	if ae&ad != 0 {
		goto N
	}
	af = 366
O:
	c = af
	goto a
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = base.I32_rem_s(aa, int32(25))
	if a7 != 0 {
		goto Q
	}
	ab = 15
R:
	if ab&aa != 0 {
		goto S
	}
	ac = 366
T:
	c = ac
	goto a
U:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	c = base.I32_popcnt(a6&4095) + 348
	goto a
V:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	c = base.I32_popcnt(a5&4095) + 348
	goto a
c:
	switch y - 1 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto V
	case 9:
		goto U
	case 10:
		goto P
	case 11:
		goto K
	case 12:
		goto F
	case 13:
		goto l
	case 14:
		goto g
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = base.I32_rem_s(z, int32(25))
	if aI != 0 {
		goto ae
	}
	A = 15
af:
	if A&z != 0 {
		goto ag
	}
	B = 366
ah:
	c = B
	goto a
ad:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aT == aU {
		goto f
	}
	goto d
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = aR + 78
	aS = base.I32_rem_s(Q, int32(25))
	if aS != 0 {
		goto ai
	}
	R = 15
aj:
	if R&Q != 0 {
		goto ak
	}
	S = 366
al:
	c = S
	goto a
ab:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 6 < uint32(O) {
		goto am
	}
	P = 354
an:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[2]))))
	c = P + aQ
	goto a
aa:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = base.I32_rem_s(K, int32(25))
	if aP != 0 {
		goto ao
	}
	L = 15
ap:
	if L&K != 0 {
		goto aq
	}
	N = 366
ar:
	c = N
	goto a
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 3
	if aO&I == I {
		goto as
	}
	J = 365
at:
	c = J
	goto a
Y:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+10))))
	G = aM | aN<<16
	H = 13
	if int32(uint32(G)>>(uint(H)%32))&15 != 0 {
		goto au
	}
	j = 12
av:
	c = base.I32_popcnt(G&int32(int64(int32(-1)<<(uint(j)%32))^int64(int32(-1)))) + j*29
	goto a
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 3
	if aL&E == E {
		goto aw
	}
	F = 365
ax:
	c = F
	goto a
W:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+10))))
	C = aJ | aK<<16
	D = 13
	if int32(uint32(C)>>(uint(D)%32))&15 != 0 {
		goto ay
	}
	i = 12
az:
	c = base.I32_popcnt(C&int32(int64(int32(-1)<<(uint(i)%32))^int64(int32(-1)))) + i*29
	goto a
ae:
	A = 3
	goto af
ag:
	B = 365
	goto ah
ay:
	i = D
	goto az
aw:
	F = 366
	goto ax
au:
	j = H
	goto av
as:
	J = 366
	goto at
ao:
	L = 3
	goto ap
aq:
	N = 365
	goto ar
am:
	P = 384
	goto an
ai:
	R = 3
	goto aj
ak:
	S = 365
	goto al
e:
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(X) >> 1)
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+9)))
	m.StepsLeft = e - 1
	Fn535(m, f, 25335236, aZ, a0, a1)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ab = 3
	goto R
S:
	ac = 365
	goto T
L:
	ae = 3
	goto M
N:
	af = 365
	goto O
G:
	ah = 3
	goto H
I:
	ai = 365
	goto J
b:
	aF = 33
	aG = base.I64_rem_s(base.I64_extend_i32_s(b)*25+11, aF)
	aA = base.B2i32(uint64(aG>>63&aF+aG) < 8)
	goto C
m:
	k = 39
	goto n
o:
	l = k
	goto p
q:
	n = l
	goto r
s:
	o = n
	goto t
u:
	p = o
	goto v
w:
	q = p
	goto x
y:
	aq = q
	goto z
A:
	if b == 1502 {
		goto b
	}
	if 2489 <= uint32(b) {
		goto aA
	}
	r = 0
aB:
	ar = r + 19
	bh = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[1])))
	if bh < b {
		goto aC
	}
	s = r
aD:
	as = s + 10
	bi = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[1])))
	if bi < b {
		goto aE
	}
	t = s
aF:
	at = t + 5
	bj = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[1])))
	if bj < b {
		goto aG
	}
	u = t
aH:
	au = 2
	av = u + au
	bk = *(*int32)(unsafe.Add(a, uint32(av<<(uint(au)%32))+uint32(_consts[1])))
	if bk < b {
		goto aI
	}
	v = u
aJ:
	aw = v + 1
	bl = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[1])))
	if bl < b {
		goto aK
	}
	w = v
aL:
	ax = w + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[1])))
	if bm < b {
		goto aM
	}
	ay = w
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[1])))
	if bn != b-1 {
		goto b
	}
	az = 1
	goto B
aA:
	r = 39
	goto aB
aC:
	s = ar
	goto aD
aE:
	t = as
	goto aF
aG:
	u = at
	goto aH
aI:
	v = av
	goto aJ
aK:
	w = aw
	goto aL
aM:
	ay = ax
	goto aN
D:
	aB = 366
	goto E
h:
	aD = 3
	goto i
j:
	aE = 365
	goto k
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var D, a, g, d, E, r, F, l, G, n, H, o, e, s, I, J int32
	var t, f, u, v, h, p, w, x, y, i, K, z, A, B, L, j int32
	var q, N, C, O, P, Q int32
	var k int64
	_, _, _ = E, F, N
	D = m.G0
	a = D - 112
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	d = g & 74
	E = base.B2i32(d == 8)
	if d == 8 {
		goto f
	}
	r = 10
g:
	F = base.B2i32(d == 64)
	if l4 < 0 {
		goto h
	}
	n = a + 80
	if base.B2i32(g&2048 == 0)|base.B2i32(d == 8) != 0 {
		o = n
		goto e
	}
	if d == 64 {
		e = n
		k = l4
		goto a
	}
	H = 43
	*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(H)
	o = n | 1
e:
	e = o
	k = l4
a:
	if d == 64 {
		goto i
	}
	s = r
j:
	if base.B2i32(g&512 == 0)|base.B2i32(l4 == 0) != 0 {
		f = e
		goto b
	}
	if d == 64 {
		goto k
	}
	if d != 8 {
		f = e
		goto b
	}
	J = 48
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(J)
	if g&16384 != 0 {
		goto l
	}
	t = 120
m:
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(t)
	f = e + 2
b:
	m.StepsLeft = c - 1
	Fn736(m, a+72, f, a+104, k, s)
	b = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(b, uint32(a)+72))
	v = 16392
	if base.B2i32(f == u)|base.B2i32(g&v != v) == 0 {
		goto n
	}
	i = u
o:
	K = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	z = K&176 - 16
	if z != 0 {
		goto p
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
	switch A - 43 {
	case 0, 2:
		goto q
	default:
	}
	B = a + 80
	if base.B2i32(A != 48)|base.B2i32(i-B < 2) != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(a)+81)))
	if L|32 != 120 {
		goto c
	}
	j = B | 2
d:
	q = a + 4
	m.StepsLeft = c - 1
	N = Fn805(m, q, l2+28)
	b = m.M
	c = m.StepsLeft
	C = a + 16
	m.StepsLeft = c - 1
	Fn733(m, a+80, j, i, C, a+12, a+8, q)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn806(m, q)
	b = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(b, uint32(a)+12))
	P = *(*int32)(unsafe.Add(b, uint32(a)+8))
	m.StepsLeft = c - 1
	Q = Fn734(m, l1, C, O, P, l2, l3)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 112
	m.StepsLeft = c
	return Q
f:
	r = 16
	goto g
h:
	l = a + 80
	if d == 8 {
		o = l
		goto e
	}
	if d == 64 {
		e = l
		k = l4
		goto a
	}
	G = 45
	*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(G)
	e = l | 1
	k = 0 - l4
	goto a
i:
	s = 8
	goto j
k:
	I = 48
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(I)
	f = e + 1
	goto b
l:
	t = 88
	goto m
n:
	h = f
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((p-97)&255) < 6 {
		goto s
	}
	w = p
t:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(w)
	x = h + 1
	y = *(*int32)(unsafe.Add(b, uint32(a)+72))
	if x != y {
		h = x
		goto r
	}
	i = y
	goto o
s:
	w = p - 32
	goto t
c:
	j = a + 80
	goto d
p:
	if z != 16 {
		goto c
	}
	j = i
	goto d
q:
	j = a + 80 | 1
	goto d
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var D, a, g, d, E, p, F, q, G, r, H, l, e, h, s, t int32
	var I, J, u, f, v, w, i, n, x, y, z, j, K, A, B, L int32
	var k, o, N, C, O, P, Q int32
	_, _, _ = E, F, N
	D = m.G0
	a = D - 144
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	d = g & 74
	E = base.B2i32(d == 8)
	if d == 8 {
		goto f
	}
	p = 10
g:
	F = base.B2i32(d == 64)
	if l4 < 0 {
		goto h
	}
	r = a + 131
	if base.B2i32(g&2048 == 0)|base.B2i32(d == 8) != 0 {
		l = r
		goto e
	}
	if d == 64 {
		e = r
		h = l4
		goto a
	}
	H = 43
	*(*uint8)(unsafe.Add(b, uint32(a)+131)) = uint8(H)
	l = a + 132
e:
	e = l
	h = l4
a:
	if d == 64 {
		goto i
	}
	s = p
j:
	t = 0
	if base.B2i32(l4 == t)|base.B2i32(g&512 == t) != 0 {
		f = e
		goto b
	}
	if d == 64 {
		goto k
	}
	if d != 8 {
		f = e
		goto b
	}
	J = 48
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(J)
	if g&16384 != 0 {
		goto l
	}
	u = 120
m:
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(u)
	f = e + 2
b:
	m.StepsLeft = c - 1
	Fn732(m, a+120, f, a+144, h, s)
	b = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(a)+120))
	w = 16392
	if base.B2i32(f == v)|base.B2i32(g&w != w) == 0 {
		goto n
	}
	j = v
o:
	K = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	A = K&176 - 16
	if A != 0 {
		goto p
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a)+131)))
	switch B - 43 {
	case 0, 2:
		goto q
	default:
	}
	if base.B2i32(B != 48)|base.B2i32(j-(a+131) < 2) != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(a)+132)))
	if L|32 != 120 {
		goto c
	}
	k = a + 133
d:
	o = a + 4
	m.StepsLeft = c - 1
	N = Fn805(m, o, l2+28)
	b = m.M
	c = m.StepsLeft
	C = a + 16
	m.StepsLeft = c - 1
	Fn748(m, a+131, k, j, C, a+12, a+8, o)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn806(m, o)
	b = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(b, uint32(a)+12))
	P = *(*int32)(unsafe.Add(b, uint32(a)+8))
	m.StepsLeft = c - 1
	Q = Fn749(m, l1, C, O, P, l2, l3)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 144
	m.StepsLeft = c
	return Q
f:
	p = 16
	goto g
h:
	q = a + 131
	if d == 8 {
		l = q
		goto e
	}
	if d == 64 {
		e = q
		h = l4
		goto a
	}
	G = 45
	*(*uint8)(unsafe.Add(b, uint32(a)+131)) = uint8(G)
	e = a + 132
	h = 0 - l4
	goto a
i:
	s = 8
	goto j
k:
	I = 48
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(I)
	f = e + 1
	goto b
l:
	u = 88
	goto m
n:
	i = f
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if uint32((n-97)&255) < 6 {
		goto s
	}
	x = n
t:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(x)
	y = i + 1
	z = *(*int32)(unsafe.Add(b, uint32(a)+120))
	if y != z {
		i = y
		goto r
	}
	j = z
	goto o
s:
	x = n - 32
	goto t
c:
	k = a + 131
	goto d
p:
	if A != 16 {
		goto c
	}
	k = j
	goto d
q:
	k = a + 132
	goto d
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var D, a, g, d, E, r, F, l, G, n, H, o, e, s, I, J int32
	var t, f, u, v, h, p, w, x, y, i, K, z, A, B, L, j int32
	var q, N, C, O, P, Q int32
	var k int64
	_, _, _ = E, F, N
	D = m.G0
	a = D - 240
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	d = g & 74
	E = base.B2i32(d == 8)
	if d == 8 {
		goto f
	}
	r = 10
g:
	F = base.B2i32(d == 64)
	if l4 < 0 {
		goto h
	}
	n = a + 208
	if base.B2i32(g&2048 == 0)|base.B2i32(d == 8) != 0 {
		o = n
		goto e
	}
	if d == 64 {
		e = n
		k = l4
		goto a
	}
	H = 43
	*(*uint8)(unsafe.Add(b, uint32(a)+208)) = uint8(H)
	o = n | 1
e:
	e = o
	k = l4
a:
	if d == 64 {
		goto i
	}
	s = r
j:
	if base.B2i32(g&512 == 0)|base.B2i32(l4 == 0) != 0 {
		f = e
		goto b
	}
	if d == 64 {
		goto k
	}
	if d != 8 {
		f = e
		goto b
	}
	J = 48
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(J)
	if g&16384 != 0 {
		goto l
	}
	t = 120
m:
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(t)
	f = e + 2
b:
	m.StepsLeft = c - 1
	Fn736(m, a+200, f, a+232, k, s)
	b = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(b, uint32(a)+200))
	v = 16392
	if base.B2i32(f == u)|base.B2i32(g&v != v) == 0 {
		goto n
	}
	i = u
o:
	K = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	z = K&176 - 16
	if z != 0 {
		goto p
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+208)))
	switch A - 43 {
	case 0, 2:
		goto q
	default:
	}
	B = a + 208
	if base.B2i32(A != 48)|base.B2i32(i-B < 2) != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(a)+209)))
	if L|32 != 120 {
		goto c
	}
	j = B | 2
d:
	q = a + 4
	m.StepsLeft = c - 1
	N = Fn805(m, q, l2+28)
	b = m.M
	c = m.StepsLeft
	C = a + 16
	m.StepsLeft = c - 1
	Fn748(m, a+208, j, i, C, a+12, a+8, q)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn806(m, q)
	b = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(b, uint32(a)+12))
	P = *(*int32)(unsafe.Add(b, uint32(a)+8))
	m.StepsLeft = c - 1
	Q = Fn749(m, l1, C, O, P, l2, l3)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 240
	m.StepsLeft = c
	return Q
f:
	r = 16
	goto g
h:
	l = a + 208
	if d == 8 {
		o = l
		goto e
	}
	if d == 64 {
		e = l
		k = l4
		goto a
	}
	G = 45
	*(*uint8)(unsafe.Add(b, uint32(a)+208)) = uint8(G)
	e = l | 1
	k = 0 - l4
	goto a
i:
	s = 8
	goto j
k:
	I = 48
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(I)
	f = e + 1
	goto b
l:
	t = 88
	goto m
n:
	h = f
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((p-97)&255) < 6 {
		goto s
	}
	w = p
t:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(w)
	x = h + 1
	y = *(*int32)(unsafe.Add(b, uint32(a)+200))
	if x != y {
		h = x
		goto r
	}
	i = y
	goto o
s:
	w = p - 32
	goto t
c:
	j = a + 208
	goto d
p:
	if z != 16 {
		goto c
	}
	j = i
	goto d
q:
	j = a + 208 | 1
	goto d
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, q, r, f, s, g, t, u, v, h, w, i, j int32
	var k, d, l, x, y, z, A, B, n, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var ae, af, ag int64
	o = m.G0
	c = o - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 != 0 {
		goto b
	}
	t = 25946656
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[5]))))
	if u != -1 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	h = v - 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((w-i)>>2) <= uint32(h) {
		goto a
	}
	j = h
	k = i
e:
	d = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if d == 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	n = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, n, d)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+28))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, n, d)
	a = m.M
	b = m.StepsLeft
g:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l8)+11)))
	if H < 0 {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l8)+8)) = J
	ae = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l8))) = ae
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, c+12, d)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if T < 0 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = V
	af = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l6))) = af
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, c+12, d)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if Y < 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = aa
	ag = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l7))) = ag
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l9))) = ad
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = 25946664
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[3]))))
	if q != -1 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	f = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((s-g)>>2) <= uint32(f) {
		goto a
	}
	j = f
	k = g
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946664, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946656, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto d
f:
	l = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, l, d)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l, d)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, q, r, f, s, g, t, u, v, h, w, i, j int32
	var k, d, l, x, y, z, A, B, n, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var ae, af, ag int64
	o = m.G0
	c = o - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 != 0 {
		goto b
	}
	t = 25946672
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[9]))))
	if u != -1 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	h = v - 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((w-i)>>2) <= uint32(h) {
		goto a
	}
	j = h
	k = i
e:
	d = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if d == 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	n = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, n, d)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+28))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, n, d)
	a = m.M
	b = m.StepsLeft
g:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l8)+11)))
	if H < 0 {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l8)+8)) = J
	ae = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l8))) = ae
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l5))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, c+12, d)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if T < 0 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = V
	af = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l6))) = af
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, c+12, d)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if Y < 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = aa
	ag = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l7))) = ag
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l9))) = ad
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = 25946680
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[7]))))
	if q != -1 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	f = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((s-g)>>2) <= uint32(f) {
		goto a
	}
	j = f
	k = g
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946680, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946672, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto d
f:
	l = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, l, d)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l, d)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, b, o, p, e, f, A, B, q, r, s, l, t, C, D, E int32
	var u, n, v, F, G, H, g, w, I, J, K, L, N, x, O, y int32
	var P, z, Q, R, S, T, U, c int32
	var j, k, h int64
	i = m.G0
	b = i + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	e = l0 + p
	f = *(*int32)(unsafe.Add(a, uint32(o-4)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A == B {
		goto d
	}
	if l3 < 0 {
		goto b
	}
	n = l0 - l3
	if n < e {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = k
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = d - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, f, i+-60, e, e, 1, v)
	a = m.M
	d = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H != 0 {
		c = n
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+51)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m.StepsLeft = d - 1
	m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32))(m, f, i+-60, e, w, g)
	a = m.M
	d = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch K {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = g
	}
a:
	m.G0 = b - -64
	m.StepsLeft = d
	return c
d:
	q = 0
	if q <= l3 {
		goto g
	}
	if l3 == -2 {
		c = q
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = j
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	t = 1
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = d - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, i+-60, e, e, t, l)
	a = m.M
	d = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E == t {
		goto h
	}
	u = l
i:
	c = u
	goto a
g:
	r = 0
	if p == r-l3 {
		goto j
	}
	s = r
k:
	c = s
	goto a
j:
	s = e
	goto k
h:
	u = e
	goto i
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 1 {
		goto l
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = U
	goto a
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N == 1 {
		goto m
	}
	x = 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O == 1 {
		goto o
	}
	y = 0
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if P == 1 {
		goto q
	}
	z = 0
r:
	c = z
	goto a
m:
	x = L
	goto n
o:
	y = x
	goto p
q:
	z = y
	goto r
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		c = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != 1 {
		c = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T != 1 {
		c = g
		goto a
	}
	goto c
	goto c
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ab, ac, s, t, j, u, v, k, l, n, g, w, o, p, ad int32
	var ae, af, x, y, ag, z, A, ah, ai, aj, ak, al, am, B, q, C int32
	var D, E, an, ao, F, G, H, ap, aq, I, J, K, L, h, N, O int32
	var c, d, ar, as, at, au, av, r, P, Q, aw, ax, R, S, T, ay int32
	var az, U, V, W, X, Y, Z, e, f, aa, aA, aB int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto h
	}
	if l0 == i {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(j == 0)|base.B2i32(j != u) != 0 {
		o = j
		p = u
		goto d
	}
	v = 1
	k = s + v
	l = t + v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == 0 {
		o = g
		p = n
		goto d
	}
	w = 1
	if g == n {
		k = k + w
		l = l + w
		goto i
	}
	o = g
	p = n
d:
	if o-p != 0 {
		goto e
	}
c:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != ae {
		goto a
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(af)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x == 0 {
		goto j
	}
	if x == l2 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ai + 1
f:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(aj)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(am)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = q >> 8
	D = l0 + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if q&1 != 0 {
		goto l
	}
	F = C
m:
	G = 2
	if q&G != 0 {
		goto n
	}
	H = G
o:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, E, l1, l2, F+l3, H, l5)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	J = al | I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	L = ak | K
	if uint32(B) < 2 {
		e = J
		f = L
		goto b
	}
	h = l0 + 24
	N = K
	O = I
	c = J
	d = L
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if ar != 0 {
		e = c
		f = d
		goto b
	}
	if O&1 != 0 {
		goto q
	}
	if N&1 == 0 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if au&1 == 0 {
		e = c
		f = d
		goto b
	}
g:
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(av)
	r = *(*int32)(unsafe.Add(a, uint32(h+4)))
	P = r >> 8
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if r&1 != 0 {
		goto r
	}
	R = P
s:
	S = 2
	if r&S != 0 {
		goto t
	}
	T = S
u:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, Q, l1, l2, R+l3, T, l5)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	V = 1
	W = (U | d) & V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	Y = (X | c) & V
	Z = h + 8
	if uint32(Z) < uint32(D+B<<3) {
		h = Z
		N = U
		O = X
		c = Y
		d = W
		goto p
	}
	e = Y
	f = W
b:
	aa = 1
	aA = f & aa
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(aA)
	aB = e & aa
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(aB)
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab == ac {
		goto c
	}
	goto e
j:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != y {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ag == 1 {
		goto f
	}
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if z == 2 {
		goto v
	}
	A = z
w:
	if A != 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ah == 1 {
		goto f
	}
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	A = l4
	goto w
l:
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+C)))
	F = ao
	goto m
n:
	H = l4
	goto o
q:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if as == 1 {
		e = c
		f = d
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if at&2 != 0 {
		goto g
	}
	e = c
	f = d
	goto b
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+P)))
	R = ax
	goto s
t:
	T = l4
	goto u
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, o, T, U, p, V, W, X, y, Y, d, k, z, A, Z int32
	var l, q, B, r, aa, j, s, C, D, ab, t, ac, E, ad, u, ae int32
	var F, G, af, f, ag, ah, v, ai, H, aj, ak, al, am, an, I, w int32
	var ao, ap, aq, ar, g, J, as, K, at, au, av, aw, ax, ay, e, x int32
	var az, L, aA, N, O, aB, aC, P, Q, aD, aE, i, h, aF, aG, aH int32
	var aI, R, aJ int32
	var aK, n, aL int64
	S = m.G0
	c = S - 80
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 62 {
		goto g
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(o*12)+uint32(_consts[11]))))
	y = 1
	if uint32((X-y)&65535) <= uint32(y) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11038(m, l1, o, 0, 1)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return 0
g:
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aK | -498216206336
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn6416(m, l1, 0, c+72, 25355324)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)+64))
	W = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn11038(m, l1, U, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto j
h:
	Y = m.G0
	d = Y - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = k & 7
	if z == 0 {
		goto k
	}
	A = 1
	if k&A != 0 {
		n = base.I64_extend_i32_u(int32(uint32(k)>>(uint(A)%32))) | -541165879296
		goto d
	}
	if z != 4 {
		n = -523986010112
		goto d
	}
	n = base.I64_extend_i32_u(k&-8) | -485331304448
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 52
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	m.StepsLeft = b - 1
	l = Fn6046(m, l1, d+8)
	a = m.M
	b = m.StepsLeft
	q = 0
	if l == q {
		f = q
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B&16 == 0 {
		goto l
	}
	j = l
	s = B
m:
	C = j + 8
	D = s & 64
	if s&1024 != 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D != 0 {
		goto o
	}
	u = ad
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u + ae<<1
	F = d + 28
	m.StepsLeft = b - 1
	Fn6418(m, F, l1, d+20)
	a = m.M
	b = m.StepsLeft
	G = F
q:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	f = af
e:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	m.G0 = d + 32
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 60 {
		goto r
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(v*12)+uint32(_consts[11]))))
	if aq == 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b - 1
	Fn11038(m, l1, v, c+48, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	n = base.I64_extend_i32_u(k) | -489626271744
	goto d
l:
	m.StepsLeft = b - 1
	r = Fn5955(m, l, l1)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		f = q
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	j = r
	s = aa
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D != 0 {
		goto t
	}
	t = ab
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t + ac
	E = d + 28
	m.StepsLeft = b - 1
	Fn6424(m, E, l1, d+20)
	a = m.M
	b = m.StepsLeft
	G = E
	goto q
t:
	t = C
	goto u
o:
	u = C
	goto p
r:
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aL | -498216206336
	H = c + 72
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if al&48 != 0 {
		goto v
	}
w:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	m.StepsLeft = b - 1
	w = Fn6416(m, l1, I, H, 25355324)
	a = m.M
	b = m.StepsLeft
	if w == I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	Fn11038(m, l1, an, c+16, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
f:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	m.StepsLeft = b - 1
	am = Fn6883(m, l1, l2, H)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto f
	}
	goto w
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = ar
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if as&48 != 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if at != 25437567 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+672))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if av == ax {
		goto A
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if ay != 0 {
		i = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if e == 0 {
		i = e
		goto a
	}
	x = e & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if az != 0 {
		i = e
		goto a
	}
	L = x - -64
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(e)>>6)&16380-256)))))
	N = int32(uint32(e) >> 3)
	if int32(uint32(aA)>>(uint(N)%32))&1 != 0 {
		i = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	if aB != 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if aC == 1 {
		i = e
		goto a
	}
	P = 1
	Q = N&131071 + P
	aD = 0
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(Q)>>3)&32764-256)))))
	if int32(uint32(aE)>>(uint(Q)%32))&P == aD {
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
c:
	if h != 0 {
		goto C
	}
D:
	if h != 0 {
		goto E
	}
	R = 8429958
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	m.StepsLeft = b - 1
	Fn11038(m, l1, aJ, c+32, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	h = g
	goto c
z:
	h = g
	goto c
A:
	h = g
	goto c
B:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
C:
	if g != h {
		g = h
		goto x
	}
	goto D
E:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	R = aI
	goto F
}
func Fn1131(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, w, x, c, y, ah, h, z, A, ai, B, aj, C, ak, D int32
	var i, E, al, F, G, H, I, J, K, e, L, f, N, l, n, O int32
	var o, P, Q, R, p, S, T, q, U, V, r, s, W, X, Y, Z int32
	var g, d, aa, am, an, ao, ap, aq, t, u, ab, ac, ad int32
	var ae, af, ag, ar, as, v int64
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae + 256
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == j {
		goto a
	}
	w = 32 - base.I32_wrap_i64(ae)&255
	x = int32(1) << (uint(w) % 32)
	if 2 <= uint32(w) {
		goto c
	}
	i = k
	E = x
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al & -2
	F = E - 1
	if F != 0 {
		i = i + 4
		E = F
		goto d
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	H = base.I32_wrap_i64(af) & 255
	I = 32 - H
	J = I
	K = H
	e = G
	L = int32(1) << (uint(I) % 32)
	f = j
	ag = af
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 2
	l = e + f<<(uint(N)%32)
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	O = 0
	if base.B2i32(uint32(N) <= uint32(n))&base.B2i32(n&1 == O) == O {
		goto g
	}
	o = int32(uint32(n) >> (uint(K) % 32))
	P = e + o<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&1 != 0 {
		goto h
	}
	r = o
	s = P
	W = Q
i:
	if r == f {
		goto b
	}
	X = 2
	Y = e + L<<(uint(X)%32)
	Z = 3
	g = Y + r<<(uint(Z)%32)
	d = Y + f<<(uint(Z)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if uint32(X) <= uint32(W) {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	*(*int32)(unsafe.Add(a, uint32(s))) = ao | 1
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = aq
	u = f
	v = as
k:
	if t == 0 {
		goto a
	}
	ab = base.I32_wrap_i64(v) & 255
	ac = 32 - ab
	ad = int32(1) << (uint(ac) % 32)
	if uint32(u) < uint32(ad) {
		J = ac
		K = ab
		e = t
		L = ad
		f = u
		ag = v
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	c = k
	y = x & -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	h = -2
	*(*int32)(unsafe.Add(a, uint32(c))) = ah & h
	z = 4
	A = c + z
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ai & h
	B = c + 8
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aj & h
	C = c + 12
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ak & h
	D = y - z
	if D != 0 {
		c = c + 16
		y = D
		goto l
	}
	goto e
g:
	t = e
	u = f + 1
	v = ag
	goto k
h:
	R = -1
	p = 1
	S = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	q = (p + S) & int32(int64(R<<(uint(J)%32))^int64(R))
	U = e + q<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V&T != 0 {
		p = p + T
		S = q
		goto m
	}
	r = q
	s = U
	W = V
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	goto b
}
func Fn1167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, K, L, N, n, o, O, e, P, p, ad, d, q, Q int32
	var r, s, f, g, R, t, ae, u, c, af, S, ag, ah, v, w, ai int32
	var aj, ak, al, am, an, ao, ap, h, x, aq, y, z, T, A, B, U int32
	var V, C, D, ar, as, at, au, av, aw, ax, ay, i, E, az, aA, F int32
	var W, G, H, I, X, Y, Z, aB, aa, ab, ac, J int32
	var aC, aD int64
	j = 1
	if l1 != j {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 8 {
		goto n
	}
	o = j
	O = l0 + 4
o:
	e = o << 3
	m.StepsLeft = b - 1
	P = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		y = 8
		z = P
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto p
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(ad)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return J
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	J = 1
	goto a
j:
	if W == 0 {
		goto q
	}
	H = F
	I = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aD
	X = 8
	Y = H + X
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Y) < uint32(Z+aB<<3) {
		H = Y
		I = I + X
		goto r
	}
	aa = Z
s:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = G
	ac = f
	goto i
t:
	C = 0
	D = t & -2
	ar = *(*int32)(unsafe.Add(a, uint32(D)+112))
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as+172)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+968))
	if av != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, ar+832)
	a = m.M
	b = m.StepsLeft
	switch C {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto x
	}
y:
	ab = z
	ac = o
	goto i
p:
	v = 0
	w = p & -2
	ai = *(*int32)(unsafe.Add(a, uint32(w)+112))
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+968))
	if am != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ai+832)
	a = m.M
	b = m.StepsLeft
	switch v {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u&1 != 0 {
		goto C
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+74)) = uint8(ah)
	m.StepsLeft = b
	return 0
e:
	g = f << 3
	m.StepsLeft = b - 1
	R = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		F = r
		W = s
		G = R
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t&1 != 0 {
		goto t
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(ae)
	m.StepsLeft = b
	return 0
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto D
	}
	if 134217727 < uint32(d) {
		goto d
	}
	q = 1
	Q = d << 4
	r = n
	s = d
	f = d<<(uint(q)%32) | base.B2i32(7 < uint32(q<<(uint(0-base.I32_clz(Q-q))%32)-Q))
	goto e
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = k + l1
	if base.B2i32(uint32(l) < uint32(k))|base.B2i32(134217727 < uint32(l)) != 0 {
		goto d
	}
	K = (0 - base.I32_clz(l<<3-1)) & 31
	if uint32(K) <= 2 {
		goto d
	}
	L = int32(uint32(int32(1)<<(uint(K)%32)) >> 3)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N != 8 {
		r = N
		s = k
		f = L
		goto e
	}
	o = L
	O = l0 + 4
	goto o
D:
	r = n
	s = 0
	f = j
	goto e
C:
	c = u & -2
	if c != 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return 0
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)+160))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = af + S
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ag - S
	goto F
G:
	if x == 0 {
		J = v
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	y = aq
	z = x
	goto h
k:
	goto G
c:
	x = 0
	goto k
f:
	if h != 0 {
		x = h
		goto k
	}
	if w == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, w)
	a = m.M
	b = m.StepsLeft
	goto c
z:
	m.StepsLeft = b - 1
	ap = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	h = ap
	goto f
B:
	m.StepsLeft = b - 1
	ao = Fn1064(m, v, e)
	a = m.M
	b = m.StepsLeft
	h = ao
	goto f
A:
	m.StepsLeft = b - 1
	an = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	h = an
	goto f
x:
	A = y
	B = z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(B))) = aC
	U = 8
	V = A + U
	if uint32(V) < uint32(y+T<<3) {
		A = V
		B = B + U
		goto H
	}
	goto y
I:
	if E == 0 {
		J = C
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = aA
	W = az
	G = E
	goto j
l:
	goto I
b:
	E = 0
	goto l
g:
	if i != 0 {
		E = i
		goto l
	}
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, D)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	m.StepsLeft = b - 1
	ay = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	i = ay
	goto g
w:
	m.StepsLeft = b - 1
	ax = Fn1064(m, C, g)
	a = m.M
	b = m.StepsLeft
	i = ax
	goto g
v:
	m.StepsLeft = b - 1
	aw = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	i = aw
	goto g
q:
	aa = F
	goto s
}
func Fn1399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, az, N, aA, n, O, P, aB, aC, x, aD, Q, aE, aF, aG int32
	var aH, d, aI, R, aJ, aK, aL, S, aM, aN, aO, aP, y, T, i, U int32
	var j, aQ, aR, V, o, aS, aT, z, e, W, k, X, aU, aV, Y, A int32
	var B, C, Z, aW, aX, aY, aZ, a0, t, p, f, aa, l, ab, a1, a2 int32
	var ac, D, E, F, ad, a3, a4, a5, a6, a7, ae, a8, h, u, af, q int32
	var v, a9, G, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, g, ag, bk int32
	var bl, bm, H, ah, ai, bn, bo, bp, bq, br, r, s, aj, ak, bs, w int32
	var al, bt, bu, bv, bw, bx, by, bz, I, bA, bB, bC, bD, am, an, ao int32
	var bE, bF, ap, aq, ar, J, bG, bH int32
	var bI, as, at, au, av, K, L, aw, ax, bJ, bK int64
	_ = aE
	ay = m.G0
	c = ay - 80
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(az-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 52
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aA
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(N+24))))
	if bI == 1 {
		goto m
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aC) <= 1 {
		goto n
	}
	x = aB + 8
o:
	m.StepsLeft = b - 1
	aD = Fn1394(m, l0, x)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		J = P
		goto h
	}
	Q = 0
	aE = 8637760
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	if R == Q {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aO = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	aP = Fn5881(m, l0, 25515592, aN, R, aO, 0)
	a = m.M
	b = m.StepsLeft
	y = aP
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	if y != 0 {
		goto i
	}
	j = 0
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	if j != 0 {
		goto r
	}
	ap = P
	aq = V
	ar = n
s:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	J = ap
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	m.G0 = c + 80
	m.StepsLeft = b
	return J
m:
	O = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 808, O, 1)
	a = m.M
	b = m.StepsLeft
	J = O
	goto h
n:
	x = 8637704
	goto o
i:
	T = 0
	m.StepsLeft = b - 1
	i = Fn3237(m, l0, 1, 0, d+20)
	a = m.M
	b = m.StepsLeft
	if i == T {
		j = T
		goto j
	}
	as = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = as | -541165879296
	if base.B2i32(as&96 == 0) == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(489))
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, d+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i+32))) = 0
u:
	U = *(*int32)(unsafe.Add(a, uint32(aG+448)))
	if U != 0 {
		goto v
	}
w:
	j = i
	goto j
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+56)))
	S = *(*int32)(unsafe.Add(a, uint32(aL+908)))
	if S == 0 {
		m.StepsLeft = b - 1
		aM = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		y = aM
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	goto i
t:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(i+32))) = at
	au = int64(*(*uint32)(unsafe.Add(a, _consts[13])))
	if au == at {
		goto x
	}
	av = au | -498216206336
y:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = av
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, d+24)
	a = m.M
	b = m.StepsLeft
	goto u
x:
	av = -532575944704
	goto y
v:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(U) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, i, 3, d+24)
	a = m.M
	b = m.StepsLeft
	goto w
r:
	o = 4
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT != 0 {
		goto z
	}
	z = 8637704
A:
	K = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(j+48))) = K
	if uint64(K) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if e == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if W != j {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(k) {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Y = aV + k
	if uint32(Y) < uint32(o) {
		goto e
	}
	A = 5
	B = Y
C:
	if uint32(o) < uint32(k) {
		goto D
	}
	C = k
E:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = C
	if uint32(A) < uint32(B) {
		goto F
	}
	Z = A
G:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = Z - C
H:
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = 5
	L = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(t+56))) = L
	if uint64(L) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)&-1048576)))
	if f == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aa != t {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(p) < uint32(l) {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ac = a2 + l
	if uint32(ac) < uint32(p) {
		goto f
	}
	D = 6
	E = ac
J:
	if uint32(p) < uint32(l) {
		goto K
	}
	F = l
L:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = F
	if uint32(D) < uint32(E) {
		goto M
	}
	ad = D
N:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ad - F
O:
	ae = c + 60
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	aw = *(*int64)(unsafe.Add(a, uint32(a8+16)))
	if aw&-4294967296 == -523986010112 {
		goto P
	}
	r = base.I32_wrap_i64(aw)
d:
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	if s == 0 {
		goto Q
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ | -498216206336
	ak = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 8
	w = 0
	al = c + 72
	m.StepsLeft = b - 1
	bt = Fn1395(m, l0, w, c+16, al)
	a = m.M
	b = m.StepsLeft
	if bt == w {
		goto R
	}
	m.StepsLeft = b - 1
	bw = Fn1173(m, l0, c+36, al)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if bw == 0 {
		I = w
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(bz-16))) = bK
	I = 1
k:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = I
	an = bD
	ao = bC
S:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = am
	aq = bE
	ar = bF
	goto s
z:
	z = aS
	goto A
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto H
e:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aW != 1 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if aX != 0 {
		goto a
	}
	if W != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aZ) < uint32(a0) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	X = 5
	if uint32(X) < uint32(k) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+196))
	A = X
	B = aU + k
	goto C
D:
	C = o
	goto E
F:
	Z = B
	goto G
U:
	m.StepsLeft = b - 1
	aY = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto T
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto O
f:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if a3 != 1 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if a4 != 0 {
		goto b
	}
	if aa != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = t
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(a6) < uint32(a7) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	ab = 6
	if uint32(ab) < uint32(l) {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	D = ab
	E = a1 + l
	goto J
K:
	F = p
	goto L
M:
	ad = E
	goto N
X:
	m.StepsLeft = b - 1
	a5 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto W
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	h = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto aa
	}
	u = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = u + 16
	ax = *(*int64)(unsafe.Add(a, uint32(af)))
	if uint64(ax) < 18446743571198377984 {
		goto c
	}
	q = base.I32_wrap_i64(ax)
	v = q & -1048576
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a9 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if ba == 0 {
		goto c
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bb)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if bc == 1 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bh, q, bj)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(h) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if g == 0 {
		r = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if ag != u {
		goto ad
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch bk {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
ad:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if bn != 1 {
		r = h
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if bo != 0 {
		r = h
		goto d
	}
	if ag != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = u
	bq = *(*int32)(unsafe.Add(a, uint32(g)+172))
	br = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(bq) < uint32(br) {
		r = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	s = h
	goto g
aa:
	s = 0
	goto g
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if be != bg {
		goto c
	}
	goto ac
l:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	ah = 1
	if uint32(H) <= uint32(ah) {
		goto ai
	}
	ai = H
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ai
	s = h
	goto g
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+196))
	H = bm
	goto l
af:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+196))
	H = bl + 1
	goto l
ai:
	ai = ah
	goto aj
ag:
	m.StepsLeft = b - 1
	bp = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto Z
	}
	goto ah
Q:
	am = 0
	an = aj
	ao = n
	goto S
R:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	I = w
	goto k
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, q, r, s, ai, t, u, c, v, w, x, y int32
	var g, z, A, h, B, i, j, C, aj, D, E, F, ak, al, am, G int32
	var an, H, ao, ap, I, J, aq, k, K, L, ar, N, O, P, as, Q int32
	var R, d, S, T, U, V, l, W, X, n, Y, o, p, Z, at, aa int32
	var ab, ac, au, av, aw, ax, ad, ay, e int32
	f = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ae) < 2 {
		e = f
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = 32 - ap
	J = int32(1) << (uint(I) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq != 0 {
		goto e
	}
	k = 0
f:
	if uint32(H+ao) < uint32(int32(uint32(k*3)>>2)) {
		goto a
	}
	K = 2
	if uint32(H) < uint32(int32(uint32(k)>>(uint(K)%32))) {
		goto g
	}
	L = J
h:
	m.StepsLeft = b - 1
	ar = Fn1135(m, l0, L)
	a = m.M
	b = m.StepsLeft
	switch ar - 1 {
	case 0:
		goto i
	case 1:
		e = f
		goto b
	default:
	}
a:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ad = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay + ad
	e = ad
b:
	m.StepsLeft = b
	return e
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ah = Fn1135(m, l0, int32(1)<<(uint(32-ag)%32))
	a = m.M
	b = m.StepsLeft
	if ah == 2 {
		e = f
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = 32 - q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(uint32(ai) >> (uint(q) % 32))
	u = 2
	c = s + t<<(uint(u)%32)
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(v) < uint32(u) {
		goto j
	}
	x = -1
	y = c
	g = 1
	z = t
	A = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = A | h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = (g + z) & int32(int64(x<<(uint(r)%32))^int64(x))
	j = B + i<<2
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(h) < uint32(C) {
		y = j
		g = g + h
		z = i
		A = C
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	D = 2
	E = j
	F = B + int32(1)<<(uint(32-aj)%32)<<(uint(D)%32) + i<<(uint(D)%32)
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto a
j:
	if s != 0 {
		goto m
	}
	w = 0
n:
	E = c
	F = c + w<<2
	goto l
m:
	w = int32(1) << (uint(r) % 32)
	goto n
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am - G
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an | G
	goto a
e:
	k = J
	goto f
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = 32 - N
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = int32(uint32(as) >> (uint(N) % 32))
	R = 2
	d = P + Q<<(uint(R)%32)
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(S) < uint32(R) {
		goto o
	}
	U = -1
	V = d
	l = 1
	W = Q
	X = S
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = X | n
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = (l + W) & int32(int64(U<<(uint(O)%32))^int64(U))
	p = Y + o<<2
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(n) < uint32(Z) {
		V = p
		l = l + n
		W = o
		X = Z
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aa = 2
	ab = p
	ac = Y + int32(1)<<(uint(32-at)%32)<<(uint(aa)%32) + o<<(uint(aa)%32)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto a
g:
	L = K << (uint(I) % 32)
	goto h
o:
	if P != 0 {
		goto r
	}
	T = 0
s:
	ab = d
	ac = d + T<<2
	goto q
r:
	T = int32(1) << (uint(O) % 32)
	goto s
}
func Fn1540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, af, ag, f, z, A, l, ah, ai, aj, B, ak, al, am, an, C int32
	var ao, ap, n, aq, ar, as, D, c, E, p, F, G, q, H, I, J int32
	var at, h, K, L, au, av, aw, ax, N, O, ay, az, P, aA, r, aB int32
	var Q, s, R, aC, aD, S, T, aE, aF, U, V, t, d, u, W, aG int32
	var i, aH, X, e, Y, g, aI, aJ, aK, aL, Z, aM, aN, aO, aP, aQ int32
	var aa, v, o, ab, ac, ad, w, x, aR, ae, j, k int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+112)))
	if af == ag {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = f + 4
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if ah == 1 {
		goto g
	}
	if l == A {
		goto h
	}
	C = l
i:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = 10
	*(*uint16)(unsafe.Add(a, uint32(ao+C<<1))) = uint16(ap)
j:
	n = 1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq + n
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+104))
	if as != n {
		goto k
	}
	if l1 == 0 {
		k = n
		goto a
	}
	t = l1 - 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+112)))
	i = W + aG
	aH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	X = W + aH
	e = X - i
	Y = d + 4
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aI == 1 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aO-g) < uint32(e) {
		goto n
	}
	aa = g
o:
	v = aa + e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	if uint32(v) < uint32(g) {
		goto p
	}
	if i != 0 {
		goto q
	}
	o = 1
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != 0 {
		goto s
	}
	ac = 2
t:
	ad = g<<1 + ac
	if uint32(e) <= 15 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn315(m, o, e, ad, v-g)
	a = m.M
	b = m.StepsLeft
b:
	j = 1
d:
	if j == 0 {
		k = j
		goto a
	}
	if t != 0 {
		t = t - 1
		goto l
	}
	k = j
a:
	m.StepsLeft = b
	return k
f:
	m.StepsLeft = b
	return 1
g:
	if l == A {
		goto v
	}
	B = l
w:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = 10
	*(*uint8)(unsafe.Add(a, uint32(B+ak))) = uint8(al)
	goto j
v:
	m.StepsLeft = b - 1
	ai = Fn1105(m, z, 1)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
		B = aj
		goto w
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	am = Fn1106(m, z, 1)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(f)+16))
		C = an
		goto i
	}
	m.StepsLeft = b
	return 0
k:
	if l1 == 0 {
		k = n
		goto a
	}
	D = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = c + 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = 1
	H = F + G<<(uint(q)%32)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	J = F + I<<(uint(q)%32)
	at = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if at != q {
		r = J
		goto e
	}
	if uint32(G) <= uint32(I) {
		goto c
	}
	h = J
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(K) <= 255 {
		goto z
	}
	m.StepsLeft = b - 1
	aA = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		r = h
		goto e
	}
	m.StepsLeft = b
	return 0
A:
	k = U
	goto a
c:
	U = 1
	V = D + U
	if V != l1 {
		D = V
		goto x
	}
	goto A
e:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = H - r
	s = int32(uint32(Q) >> 1)
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aB) < uint32(s+R) {
		goto B
	}
	S = R
C:
	T = Q & -2
	if T != 0 {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF + s
	goto c
z:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if L == au {
		goto F
	}
	N = K
	O = L
G:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(ay+O))) = uint8(N)
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az + 1
	P = h + 2
	if uint32(P) < uint32(H) {
		h = P
		goto y
	}
	goto c
F:
	m.StepsLeft = b - 1
	av = Fn1105(m, E, 1)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		N = ax
		O = aw
		goto G
	}
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	aC = Fn1106(m, E, s)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
		S = aD
		goto C
	}
	m.StepsLeft = b
	return 0
D:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, aE+S<<1, r, T)
	goto E
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aJ) < uint32(e+g) {
		goto H
	}
	Z = g
I:
	if e != 0 {
		goto J
	}
K:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN + e
	goto b
H:
	m.StepsLeft = b - 1
	aK = Fn1105(m, Y, e)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
		Z = aL
		goto I
	}
	j = 0
	goto d
J:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, aM+Z, i, e)
	goto K
n:
	m.StepsLeft = b - 1
	aP = Fn1106(m, Y, e)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
		aa = aQ
		goto o
	}
	j = 0
	goto d
q:
	o = i
	goto r
s:
	ac = ab
	goto t
u:
	if i == X {
		goto b
	}
	w = ad
	x = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(aR)
	ae = x + 1
	if uint32(ae) < uint32(e+o) {
		w = w + 2
		x = ae
		goto L
	}
	goto b
	goto b
}
func Fn1745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, v, w, x, y, z, o, g, p, A, i, h, j, q int32
	var c, d, T, B, U, C, V, D, W, E, X, F, Y, G, Z, H int32
	var I, r, s, J, t, e, f, aa, K, ab, L, ac, N, ad, O, ae int32
	var P, af, Q, ag, R, S, u int32
	k = 1
	if l1 != k {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 28 {
		r = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto f
	}
	if 38347922 < uint32(g) {
		goto g
	}
	p = 1
	A = g * 56
	i = g
	h = o
	j = g<<(uint(p)%32) | base.B2i32(27 < uint32(p<<(uint(0-base.I32_clz(A-p))%32)-A))
b:
	m.StepsLeft = b - 1
	q = Fn1061(m, j*28)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto h
	}
	if i != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
k:
	u = 1
c:
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b - 1
	s = Fn1061(m, r*28)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto k
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = l1 + l
	if base.B2i32(uint32(n) < uint32(l))|base.B2i32(38347922 < uint32(n)) != 0 {
		u = 0
		goto c
	}
	v = 0
	w = (v - base.I32_clz(n*28-1)) & 31
	if uint32(w) < 5 {
		u = v
		goto c
	}
	x = 28
	y = base.I32_div_u_s(int32(1)<<(uint(w)%32), x)
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != x {
		i = l
		h = z
		j = y
		goto b
	}
	r = y
	goto a
f:
	i = 0
	h = o
	j = k
	goto b
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
i:
	c = h
	d = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	B = 4
	U = *(*int32)(unsafe.Add(a, uint32(c+B)))
	*(*int32)(unsafe.Add(a, uint32(d+B))) = U
	C = 8
	V = *(*int32)(unsafe.Add(a, uint32(c+C)))
	*(*int32)(unsafe.Add(a, uint32(d+C))) = V
	D = 12
	W = *(*int32)(unsafe.Add(a, uint32(c+D)))
	*(*int32)(unsafe.Add(a, uint32(d+D))) = W
	E = 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(X)
	F = 20
	Y = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, uint32(d+F))) = Y
	G = 24
	Z = *(*int32)(unsafe.Add(a, uint32(c+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = Z
	H = 28
	I = c + H
	if uint32(I) < uint32(h+i*28) {
		c = I
		d = d + H
		goto n
	}
	goto j
l:
	m.StepsLeft = b
	return 0
m:
	t = 28
	e = t
	f = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	K = 4
	ab = *(*int32)(unsafe.Add(a, uint32(e+K)))
	*(*int32)(unsafe.Add(a, uint32(f+K))) = ab
	L = 8
	ac = *(*int32)(unsafe.Add(a, uint32(e+L)))
	*(*int32)(unsafe.Add(a, uint32(f+L))) = ac
	N = 12
	ad = *(*int32)(unsafe.Add(a, uint32(e+N)))
	*(*int32)(unsafe.Add(a, uint32(f+N))) = ad
	O = 16
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+O))))
	*(*uint8)(unsafe.Add(a, uint32(f+O))) = uint8(ae)
	P = 20
	af = *(*int32)(unsafe.Add(a, uint32(e+P)))
	*(*int32)(unsafe.Add(a, uint32(f+P))) = af
	Q = 24
	ag = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	*(*int32)(unsafe.Add(a, uint32(f+Q))) = ag
	R = 28
	S = e + R
	if uint32(S) < uint32(J*t+t) {
		e = S
		f = f + R
		goto o
	}
	goto d
	goto d
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, al, G, g, H, am, an, h, t, I, J, ao, f, K, k, l int32
	var L, N, O, ap, aq, P, u, ar, as, at, Q, R, S, T, au, U int32
	var av, aw, ax, r, ay, az, aA, V, W, e, v, p, c, X, aB, aC int32
	var aD, w, Y, Z, aE, aF, aG, aH, aI, aJ, aa, aK, aL, i, ab, aM int32
	var aN, aO, aP, aQ, x, ac, aR, aS, aT, y, aU, aV, q, d, ad, s int32
	var aW, aX, ae, z, af, ag, ah, aY, aZ, a0, a1, a2, a3, ai, a4, a5 int32
	var j, aj, a6, a7, a8, a9, ba, A, ak, bb, bc, bd, B, be, bf, bg int32
	var n, C, bh, bi, o, D, bj int32
	var E int64
	_, _, _, _ = aL, aU, a5, be
	F = 0
	al = m.G0
	G = 16
	g = al - G
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	H = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	am = 25373408
	an = m.G0
	h = an - G
	m.G0 = h
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if I == H {
		goto l
	}
	f = I
m:
	switch f {
	case 0, 9, 10, 11:
		goto n
	case 1:
		goto o
	case 2, 3, 4:
		k = 0
		l = f
		goto a
	case 5, 6, 7:
		goto p
	default:
	case 13, 14, 15:
		goto q
	case 17, 18, 19:
		goto r
	case 21, 22, 23:
		goto s
	case 25, 26, 27:
		K = f
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bi = m.G0
	o = bi - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8579281
	D = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, D, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	bj = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, bj, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = D
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bg = m.G0
	n = bg - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8579281
	C = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, C, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	bh = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, bh, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = C
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
v:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto w
	}
	p = e + 16
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(v) | -489626271744
	c = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if c == 0 {
		q = p
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if X != e {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch aB {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aE != 1 {
		q = p
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aF != 0 {
		q = p
		goto c
	}
	if X != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aH) < uint32(aI) {
		q = p
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if aJ == 0 {
		goto C
	}
D:
	i = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+144))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+968))
	if aN == 3 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+204))
	if aO != 99 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = aQ - 1
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ac) <= uint32(x) {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+x<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(i))) = aS - -1048576
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	aU = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(y)+1260)), base.Ui32(int32(1))))
	aV = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+1276)), uint32(aV))
	m.StepsLeft = b - 1
	Fn7353(m, y)
	a = m.M
	b = m.StepsLeft
g:
	q = p
c:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = E
	if uint64(E) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if d == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ad != e {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 2 <= uint32(s) {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ae = aX + s
	if ae == 0 {
		goto d
	}
	z = ae
G:
	af = base.B2i32(s != 0)
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = af
	ag = 2
	if uint32(z) <= uint32(ag) {
		goto H
	}
	ah = z
I:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ah - af
	goto b
a:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	if N == L {
		u = L
		goto h
	}
	O = 0
	ap = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if ap == O {
		u = O
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aq&128 != 0 {
		goto J
	}
	P = 1
K:
	u = P
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Q = Fn5881(m, l0, am, ar, as, k, at)
	a = m.M
	b = m.StepsLeft
	R = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	if Q != 0 {
		goto L
	}
	V = S
	W = R
	e = F
M:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	m.G0 = h + 16
	goto v
p:
	k = 2
	l = f
	goto a
f:
	k = 16
	l = K
	goto a
l:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if 16 < uint32(J) {
		K = 25
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[20]))))
	f = ao
	goto m
s:
	k = 12
	l = f
	goto a
r:
	k = 8
	l = f
	goto a
o:
	k = 7
	l = f
	goto a
q:
	k = 6
	l = f
	goto a
n:
	k = 4
	l = f
	goto a
J:
	P = 2
	goto K
L:
	T = 1
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if au != 0 {
		r = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	if U == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if av == 0 {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aw&16 == 0 {
		r = T
		goto e
	}
i:
	if t == 0 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = ax & 1
e:
	m.StepsLeft = b - 1
	ay = Fn1633(m, l0, (l+u)&255, r, h+12, t)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = aA
	W = az
	e = ay
	goto M
N:
	r = 0
	goto e
w:
	q = e + 16
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	Y = 1
	if uint32(w) <= uint32(Y) {
		goto O
	}
	Z = w
P:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = Z
	q = p
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = aD
	goto j
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = aC + 1
	goto j
O:
	Z = Y
	goto P
A:
	m.StepsLeft = b - 1
	aG = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto u
	}
	goto B
C:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(aa)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aK)+2284)), base.Ui32(aa)))
	goto D
E:
	m.StepsLeft = b - 1
	Fn10874(m, x, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aY != 1 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aZ != 0 {
		goto b
	}
	if ad != 0 {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = e
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(a1) < uint32(a2) {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if a3 == 0 {
		goto S
	}
T:
	j = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+144))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+968))
	if a7 == 3 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+204))
	if a8 != 99 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	A = ba - 1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ak) <= uint32(A) {
		goto U
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+A<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(j))) = bc - -1048576
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	be = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B)+1260)), base.Ui32(int32(1))))
	bf = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+1276)), uint32(bf))
	m.StepsLeft = b - 1
	Fn7353(m, B)
	a = m.M
	b = m.StepsLeft
k:
	goto b
F:
	if s != 2 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+196))
	z = aW + 2
	goto G
H:
	ah = ag
	goto I
Q:
	m.StepsLeft = b - 1
	a0 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto t
	}
	goto R
S:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(ai)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+252))
	a5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a4)+2284)), base.Ui32(ai)))
	goto T
U:
	m.StepsLeft = b - 1
	Fn10874(m, A, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, d, B, C, D, n, E, F, G, e, H, I, J, K, L int32
	var N, o, O, p, P, q, r, Q, s, R, g, S, h, T, t, u int32
	var v, w, U, V, i, W, j, x, f, X, Y, y, Z, k, aa, ab int32
	var ac int32
	var l, z int64
	_, _, _ = F, I, aa
	A = m.G0
	b = A - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto d
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	O = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = base.B2i32(uint32(O) <= uint32(o))
	if p == 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if q != 0 {
		goto h
	}
i:
	g = 1
b:
	if p == 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1304)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1304)) = uint8(t)
	u = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, u, t)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(v < 2)|base.B2i32(v == 3) == 0 {
		goto l
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(h)+1304)) = uint8(T)
	y = u
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Z - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto o
	}
p:
	m.G0 = b + 32
	m.StepsLeft = c
	return y
d:
	B = 8506469
	C = 8519969
	D = b + 28
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(E) <= uint32(n) {
		goto q
	}
r:
	F = 4
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = G + n*40
	H = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(C))
	I = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(D))
	J = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(H))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	L = K + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(L))
	goto e
q:
	m.StepsLeft = c - 1
	Fn5250(m, d)
	a = m.M
	c = m.StepsLeft
	goto r
c:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = l & -4294967296
	if z == -498216206336 {
		goto s
	}
	if l&-17179869184 == -532575944704 {
		goto t
	}
	m.StepsLeft = c - 1
	V = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	i = V
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 12
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	j = 0
	if i == j {
		f = j
		goto a
	}
	m.StepsLeft = c - 1
	x = Fn1815(m, l0, b+24)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		f = j
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(x) | -489626271744
	f = 1
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	y = f
	goto n
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(P) < uint32(b) {
		goto c
	}
	goto g
h:
	r = 2
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(Q)+568))
	if s == 0 {
		g = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if R != s {
		g = r
		goto b
	}
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0+92+g<<2)))
	if uint32(S) < uint32(b) {
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto m
s:
	i = base.I32_wrap_i64(l)
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if z == -532575944704 {
		goto v
	}
	w = 8529440
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	f = 0
	goto a
v:
	w = 8480040
	goto w
o:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(ac))
	goto p
}
func Fn1963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, b, f, n, aa, g, o, ab, ac, ad, x, ae, h, y, af, ag int32
	var ah, ai, aj, ak, d, p, al, z, am, A, q, an, ao, B, C, ap int32
	var aq, D, ar, E, F, as, at, G, au, i, av, j, r, aw, H, ax int32
	var ay, I, az, aA, aB, s, aC, aD, J, aE, K, k, L, aF, aG, t int32
	var aH, aI, aJ, aK, u, aL, aM, N, O, aN, aO, aP, P, Q, R, aQ int32
	var aR, aS, aT, aU, S, aV, aW, e int32
	var l, T, U, V, v, aX, aY, w, W, X, Y, aZ int64
	Z = m.G0
	b = Z - 96
	m.G0 = b
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if base.I32_wrap_i64(l)&f != 0 {
		e = f
		goto a
	}
	if base.B2i32(l&8 == 0) == 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(n+32)))
	if T&-4294967296 == -523986010112 {
		e = f
		goto a
	}
	g = base.I32_wrap_i64(T)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ab&48 != 0 {
		j = g
		r = o
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad != 25437567 {
		j = g
		r = o
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ae&48 != 0 {
		i = g
		goto d
	}
	h = g
	y = x
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag != 25437567 {
		i = h
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+672))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai == ak {
		i = h
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d == 0 {
		goto b
	}
	p = d & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al != 0 {
		goto b
	}
	z = p - -64
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(d)>>6)&16380-256)))))
	A = int32(uint32(d) >> 3)
	if int32(uint32(am)>>(uint(A)%32))&1 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if an != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ar == 1 {
		goto b
	}
	E = 1
	F = A&131071 + E
	as = 0
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(F)>>3)&32764-256)))))
	if int32(uint32(at)>>(uint(F)%32))&E == as {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
b:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if au&48 == 0 {
		h = d
		y = G
		goto h
	}
	i = d
d:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	j = i
	r = av
f:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	H = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(H != 25515568)&base.B2i32(H != 25515592) != 0 {
		e = f
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if ax&96 != 0 {
		e = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if ay != 1013 {
		e = f
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(j+56)))
	if U&-4294967296 == -523986010112 {
		e = f
		goto a
	}
	V = U & 4294967295
	if V == 0 {
		e = f
		goto a
	}
	I = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V | -498216206336
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = b + 32
	m.StepsLeft = c - 1
	aC = Fn1079(m, aB, l0, s)
	a = m.M
	c = m.StepsLeft
	if aC != 0 {
		goto j
	}
	S = 0
k:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	e = S
a:
	m.G0 = b + 96
	m.StepsLeft = c
	return e
g:
	if l&16 != 0 {
		e = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n+16))) = l&4294967278 | -541165879280
	m.StepsLeft = c - 1
	aa = Fn1951(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	e = aa
	goto a
i:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = 7
	C = d & B
	if C == B {
		goto l
	}
	D = C
m:
	m.StepsLeft = c - 1
	Fn3508(m, ao, d&-8, D)
	a = m.M
	c = m.StepsLeft
	goto b
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[15])))
	D = aq
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	k = b + 40
	L = 16
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(aF-L))) = aY
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(aG-J))) = w
	if w&-4294967296 != -498216206336 {
		goto e
	}
	t = base.I32_wrap_i64(w)
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+6)))
	if aK&2 == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(s)))
	if W&-4294967296 != -498216206336 {
		goto c
	}
	u = base.I32_wrap_i64(W)
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(N != 25515568)&base.B2i32(N != 25515592) != 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(u+16)))
	if X&96 != 0 {
		goto c
	}
	O = base.I32_wrap_i64(X)
	if O&128|base.B2i32(O&7 == 6) != 0 {
		goto c
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(u+32))))
	if Y == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y))+8)))
	if aN&14 == 0 {
		goto e
	}
c:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(t+56)))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+840))
	if P != 0 {
		goto n
	}
	Q = t
o:
	*(*int64)(unsafe.Add(a, uint32(aO-8))) = base.I64_extend_i32_u(Q) | -498216206336
e:
	m.StepsLeft = c - 1
	R = Fn5155(m, l0, k, 0, K)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto p
	}
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	S = R
	goto k
n:
	Q = P
	goto o
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int64)(unsafe.Add(a, uint32(aQ-16)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aZ
	goto q
}
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, X, j, a3, a4, a5, a6, Y, a7, a8, a9, ba, bb, Z, D int32
	var r, aa, ab, ac, E, F, bc, ad, G, o, c, ae, f, H, af, s int32
	var bd, be, bf, ag, bg, bh, bi, ah, bj, q, ai, aj, t, bk, bl, bm int32
	var ak, bn, bo, bp, bq, al, br, bs, I, bt, am, bu, bv, an, bw, bx int32
	var ao, by, ap, bz, bA, bB, aq, u, k, bC, bD, bE, ar, J, v, as int32
	var at, au, K, L, bF, av, bG, bH, bI, aw, ax, bJ, ay, bK, g, bL int32
	var d, N, bM, az, bN, bO, aA, bP, bQ, aB, bR, aC, bS, bT, bU, aD int32
	var w, l, bV, bW, bX, aE, O, x, aF, aG, aH, P, Q, bY, aI, bZ int32
	var b0, b1, aJ, aK, b2, aL, b3, h, aM, y, b4, b5, b6, aN, b7, b8 int32
	var b9, ca, aO, cb, cc, p, cd, R, S, ce, aP, cf, cg, aQ, ch, ci int32
	var aR, cj, aS, ck, cl, cm, aT, z, n, cn, co, cp, aU, T, A, aV int32
	var aW, aX, U, V, cq, aY, cr, cs, ct, aZ, a0, cu, cv, i, B, a1 int32
	var a2, W int32
	C = l1 + l5
	e = C - l5
	X = l0 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if a3 == 1 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a9-j) < uint32(e) {
		goto n
	}
	Z = j
o:
	D = Z + e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	if uint32(D) < uint32(j) {
		goto p
	}
	if l5 != 0 {
		goto q
	}
	r = 1
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa != 0 {
		goto s
	}
	ab = 2
t:
	ac = j<<1 + ab
	if uint32(e) <= 15 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn315(m, r, e, ac, D-j)
	a = m.M
	b = m.StepsLeft
f:
	G = 1
h:
	if G == 0 {
		goto a
	}
	if uint32(l6) <= uint32(l1) {
		W = 1
		goto i
	}
	o = l0 + 4
	c = l3 - l2
	ae = l5 + l6
	f = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(H == 36)&base.B2i32(f != ae-1) == 0 {
		goto w
	}
	q = f + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ai - 36 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	if ai == 96 {
		goto B
	}
y:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b4 == 1 {
		goto C
	}
	if aM == y {
		goto D
	}
	aO = y
E:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cc = 36
	*(*uint16)(unsafe.Add(a, uint32(cb+aO<<1))) = uint16(cc)
	p = f
e:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cd + 1
	B = p
g:
	a1 = 1
	a2 = B + a1
	if uint32(a2) < uint32(ae) {
		f = a2
		goto v
	}
	W = a1
i:
	m.StepsLeft = b
	return W
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a4) < uint32(e+j) {
		goto F
	}
	Y = j
G:
	if e != 0 {
		goto H
	}
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a8 + e
	goto f
F:
	m.StepsLeft = b - 1
	a5 = Fn1105(m, X, e)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Y = a6
		goto G
	}
	G = 0
	goto h
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, a7+Y, l5, e)
	goto I
n:
	m.StepsLeft = b - 1
	ba = Fn1106(m, X, e)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Z = bb
		goto o
	}
	G = 0
	goto h
q:
	r = l5
	goto r
s:
	ab = aa
	goto t
u:
	if l5 == C {
		goto f
	}
	E = ac
	F = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(bc)
	ad = F + 1
	if uint32(ad) < uint32(e+r) {
		E = E + 2
		F = ad
		goto J
	}
	goto f
B:
	R = 0
	S = l0 + 4
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ce != 1 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aP&1024 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cl = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto j
	}
	i = 0
b:
	if i == 0 {
		W = R
		goto i
	}
	B = q
	goto g
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bd == 1 {
		goto L
	}
	if af == s {
		goto M
	}
	ah = s
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint16)(unsafe.Add(a, uint32(bj+ah<<1))) = uint16(H)
	p = f
	goto e
L:
	if af == s {
		goto O
	}
	ag = s
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(ag+bg))) = uint8(H)
	p = f
	goto e
O:
	m.StepsLeft = b - 1
	be = Fn1105(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = bf
	goto P
M:
	m.StepsLeft = b - 1
	bh = Fn1106(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = bi
	goto N
A:
	bL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = bL - l3
	N = l0 + 4
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bM != 1 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l4)))
	if az&1024 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bT = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto k
	}
	h = 0
c:
	if h != 0 {
		B = q
		goto g
	}
	goto a
z:
	I = l0 + 4
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bt != 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if am&1024 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bA = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto l
	}
	g = 0
d:
	if g != 0 {
		B = q
		goto g
	}
	goto a
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bk == 1 {
		goto S
	}
	if aj == t {
		goto T
	}
	al = t
U:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = 36
	*(*uint16)(unsafe.Add(a, uint32(br+al<<1))) = uint16(bs)
	p = q
	goto e
S:
	if aj == t {
		goto V
	}
	ak = t
W:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = 36
	*(*uint8)(unsafe.Add(a, uint32(ak+bn))) = uint8(bo)
	p = q
	goto e
V:
	m.StepsLeft = b - 1
	bl = Fn1105(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = bm
	goto W
T:
	m.StepsLeft = b - 1
	bp = Fn1106(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = bq
	goto U
l:
	bB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aq&64 != 0 {
		goto X
	}
	u = bB
Y:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq&1024 != 0 {
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bG) < uint32(c+k) {
		goto aa
	}
	aw = k
ab:
	ax = c << 1
	if ax != 0 {
		goto ac
	}
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bK + c
ae:
	g = 1
	goto d
R:
	bu = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bv) < uint32(an+c) {
		goto af
	}
	ao = an
ag:
	if c != 0 {
		goto ah
	}
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bz + c
	g = 1
	goto d
af:
	m.StepsLeft = b - 1
	bw = Fn1105(m, I, c)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ao = bx
		goto ag
	}
	g = 0
	goto d
ah:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am&64 != 0 {
		goto aj
	}
	ap = bu
ak:
	base.MemoryCopy(m, by+ao, ap+l2, c)
	goto ai
aj:
	ap = l4 + 8
	goto ak
X:
	u = l4 + 8
	goto Y
al:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bC-k) < uint32(c) {
		goto am
	}
	ar = k
an:
	J = ar + c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	if uint32(J) < uint32(k) {
		goto al
	}
	if u != 0 {
		goto ao
	}
	v = 1
ap:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if as != 0 {
		goto aq
	}
	at = 2
ar:
	au = k<<1 + at
	if uint32(c) <= 15 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn315(m, v, c, au, J-k)
	a = m.M
	b = m.StepsLeft
	g = 1
	goto d
am:
	m.StepsLeft = b - 1
	bD = Fn1106(m, I, c)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ar = bE
		goto an
	}
	g = 0
	goto d
ao:
	v = u + l2
	goto ap
aq:
	at = as
	goto ar
as:
	if c == 0 {
		goto at
	}
	K = au
	L = v
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(bF)
	av = L + 1
	if uint32(av) < uint32(v+c) {
		K = K + 2
		L = av
		goto au
	}
	goto ae
at:
	g = 1
	goto d
aa:
	m.StepsLeft = b - 1
	bH = Fn1106(m, I, c)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aw = bI
		goto ab
	}
	g = 0
	goto d
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = 1
	base.MemoryCopy(m, bJ+aw<<(uint(ay)%32), u+l2<<(uint(ay)%32), ax)
	goto ad
k:
	bU = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aD&64 != 0 {
		goto av
	}
	w = bU
aw:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aD&1024 != 0 {
		goto ax
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bZ) < uint32(d+l) {
		goto ay
	}
	aJ = l
az:
	aK = d << 1
	if aK != 0 {
		goto aA
	}
aB:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b3 + d
aC:
	h = 1
	goto c
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bO) < uint32(aA+d) {
		goto aD
	}
	aB = aA
aE:
	if d != 0 {
		goto aF
	}
aG:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bS + d
	h = 1
	goto c
aD:
	m.StepsLeft = b - 1
	bP = Fn1105(m, N, d)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aB = bQ
		goto aE
	}
	h = 0
	goto c
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if az&64 != 0 {
		goto aH
	}
	aC = bN
aI:
	base.MemoryCopy(m, bR+aB, aC+l3, d)
	goto aG
aH:
	aC = l4 + 8
	goto aI
av:
	w = l4 + 8
	goto aw
aJ:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bV-l) < uint32(d) {
		goto aK
	}
	aE = l
aL:
	O = aE + d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	if uint32(O) < uint32(l) {
		goto aJ
	}
	if w != 0 {
		goto aM
	}
	x = 1
aN:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aF != 0 {
		goto aO
	}
	aG = 2
aP:
	aH = l<<1 + aG
	if uint32(d) <= 15 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn315(m, x, d, aH, O-l)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto c
aK:
	m.StepsLeft = b - 1
	bW = Fn1106(m, N, d)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aE = bX
		goto aL
	}
	h = 0
	goto c
aM:
	x = w + l3
	goto aN
aO:
	aG = aF
	goto aP
aQ:
	if d == 0 {
		goto aR
	}
	P = aH
	Q = x
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(bY)
	aI = Q + 1
	if uint32(aI) < uint32(x+d) {
		P = P + 2
		Q = aI
		goto aS
	}
	goto aC
aR:
	h = 1
	goto c
ay:
	m.StepsLeft = b - 1
	b0 = Fn1106(m, N, d)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aJ = b1
		goto az
	}
	h = 0
	goto c
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = 1
	base.MemoryCopy(m, b2+aJ<<(uint(aL)%32), w+l3<<(uint(aL)%32), aK)
	goto aB
C:
	if aM == y {
		goto aT
	}
	aN = y
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = 36
	*(*uint8)(unsafe.Add(a, uint32(aN+b7))) = uint8(b8)
	p = f
	goto e
aT:
	m.StepsLeft = b - 1
	b5 = Fn1105(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = b6
	goto aU
D:
	m.StepsLeft = b - 1
	b9 = Fn1106(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = ca
	goto E
j:
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aT&64 != 0 {
		goto aV
	}
	z = cm
aW:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aT&1024 != 0 {
		goto aX
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cr) < uint32(l2+n) {
		goto aY
	}
	aZ = n
aZ:
	a0 = l2 << 1
	if a0 != 0 {
		goto a0
	}
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cv + l2
a2:
	i = 1
	goto b
K:
	cf = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(cg) < uint32(aQ+l2) {
		goto a3
	}
	aR = aQ
a4:
	if l2 != 0 {
		goto a5
	}
a6:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck + l2
	i = 1
	goto b
a3:
	m.StepsLeft = b - 1
	ch = Fn1105(m, S, l2)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aR = ci
		goto a4
	}
	i = 0
	goto b
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aP&64 != 0 {
		goto a7
	}
	aS = cf
a8:
	base.MemoryCopy(m, cj+aR, aS+R, l2)
	goto a6
a7:
	aS = l4 + 8
	goto a8
aV:
	z = l4 + 8
	goto aW
a9:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cn-n) < uint32(l2) {
		goto ba
	}
	aU = n
bb:
	T = aU + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	if uint32(T) < uint32(n) {
		goto a9
	}
	if z != 0 {
		goto bc
	}
	A = 1
bd:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aV != 0 {
		goto be
	}
	aW = 2
bf:
	aX = n<<1 + aW
	if uint32(l2) <= 15 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn315(m, A, l2, aX, T-n)
	a = m.M
	b = m.StepsLeft
	i = 1
	goto b
ba:
	m.StepsLeft = b - 1
	co = Fn1106(m, S, l2)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aU = cp
		goto bb
	}
	i = 0
	goto b
bc:
	A = z + R
	goto bd
be:
	aW = aV
	goto bf
bg:
	if l2 == 0 {
		goto bh
	}
	U = aX
	V = A
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(cq)
	aY = V + 1
	if uint32(aY) < uint32(A+l2) {
		U = U + 2
		V = aY
		goto bi
	}
	goto a2
bh:
	i = 1
	goto b
aY:
	m.StepsLeft = b - 1
	cs = Fn1106(m, S, l2)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aZ = ct
		goto aZ
	}
	i = 0
	goto b
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, cu+aZ<<1, z+0, a0)
	goto a1
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, b, V, r, W, X, e, Y, Z, aa, ab, ac, ad, ae, af, v int32
	var ag, w, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, g, k int32
	var at, x, y, au, z, l, n, A, B, av, aw, ax, ay, az, C, D int32
	var o, aA, c, E, F, aB, G, j, aC, aD, aE, aF, aG, H, aH, aI int32
	var aJ, aK, aL, I, J, K, aM, aN, aO, aP, aQ, aR, aS, s, L, N int32
	var O, P, Q, R, S, p, aT, aU, q, aV, aW int32
	var T, t, U, u, aX, h, i, aY int64
	f = m.G0
	b = f + -64
	m.G0 = b
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	r = l2 + 16
	if l1 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = x
f:
	if T == -506806140923 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(y) | -489626271744
	q = 1
b:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	m.G0 = b - -64
	m.StepsLeft = d
	return q
e:
	t = *(*int64)(unsafe.Add(a, uint32(r)))
	U = t & -4294967296
	if base.B2i32(T == -506806140923)|base.B2i32(U != -485331304448) == 0 {
		goto h
	}
	if U == -489626271744 {
		goto i
	}
	X = m.G0
	e = X - 16
	m.G0 = e
	u = *(*int64)(unsafe.Add(a, uint32(r)))
	if u&-4294967296 == -498216206336 {
		goto j
	}
	h = u
k:
	i = h & -4294967296
	if i != -541165879296 {
		goto l
	}
	m.StepsLeft = d - 1
	ac = Fn1778(m, l0, base.I32_wrap_i64(h), 0)
	a = m.M
	d = m.StepsLeft
	g = ac
a:
	m.G0 = e + 16
	k = g
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k != 0 {
		y = k
		goto f
	}
	q = 0
	goto b
h:
	m.StepsLeft = d - 1
	W = Fn6031(m, l0, base.I32_wrap_i64(t), l2)
	a = m.M
	d = m.StepsLeft
	q = W
	goto b
i:
	k = base.I32_wrap_i64(t)
	goto m
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+1300))
	g = as
	goto a
o:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	g = 0
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	m.StepsLeft = d - 1
	Z = Fn6869(m, l0, 3, e+8)
	a = m.M
	d = m.StepsLeft
	if Z == 0 {
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	h = aX
	goto k
p:
	if uint64(h) <= 18446743528248705023 {
		goto q
	}
	if i <= -493921239041 {
		goto r
	}
	if i != -493921239040 {
		goto s
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	m.StepsLeft = d - 1
	ai = Fn5390(m, l0, e+8, 10)
	a = m.M
	d = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	g = ai
	goto a
l:
	if i != -489626271744 {
		goto p
	}
	g = base.I32_wrap_i64(h)
	goto a
q:
	m.StepsLeft = d - 1
	ad = Fn1790(m, l0, base.F64_reinterpret_i64(h), 10)
	a = m.M
	d = m.StepsLeft
	g = ad
	goto a
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+2112))
	g = an
	goto a
r:
	if i == -532575944704 {
		goto n
	}
	if i != -515396075520 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	if base.I32_wrap_i64(h) != 0 {
		goto t
	}
	v = 544
u:
	ag = *(*int32)(unsafe.Add(a, uint32(af+v)))
	g = ag
	goto a
t:
	v = 1876
	goto u
s:
	if i != -485331304448 {
		goto d
	}
	w = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 634, w)
	a = m.M
	d = m.StepsLeft
	g = w
	goto a
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = f + -52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	A = f + -44
	B = *(*int32)(unsafe.Add(a, uint32(r+l1<<3)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B != av {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	az = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 37383395344384
	m.StepsLeft = d - 1
	C = Fn6851(m, l0, 25380952, A, f+-28)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if C != 0 {
		goto x
	}
	Q = D
	R = n
y:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	p = l
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	q = p
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -28
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	m.StepsLeft = d - 1
	aw = Fn6852(m, l0, f+-20, 10, A)
	a = m.M
	d = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if aw == 0 {
		p = l
		goto c
	}
	goto w
z:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if S == 0 {
		p = l
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(S) | -498216206336
	p = 1
	goto c
x:
	o = f + -4
	aA = m.G0
	c = aA - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if aB&15 == 0 {
		goto A
	}
	s = E
B:
	L = *(*int32)(unsafe.Add(a, uint32(f+-32)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(L) | -489626271744
	m.StepsLeft = d - 1
	Fn1206(m, s, 0, c+32)
	a = m.M
	d = m.StepsLeft
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(L)+4)))
	*(*int64)(unsafe.Add(a, uint32(s+24))) = aY | -541165879296
	N = 1
C:
	m.G0 = c + 48
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N != 0 {
		goto z
	}
	Q = P
	R = O
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	G = 20
	j = l0 + G
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 48
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aG
	H = 0
	m.StepsLeft = d - 1
	aH = Fn5896(m, l0, o, c+40, 1, H)
	a = m.M
	d = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aH == H {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if I != 0 {
		goto E
	}
	K = J
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	N = 0
	goto C
E:
	m.StepsLeft = d - 1
	Fn5903(m, l0, c+16)
	a = m.M
	d = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	s = aS
	goto B
D:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	K = aK
	goto F
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, t, L, u, N, O, v, l, w, P, Q, R, x, y, S int32
	var T, z, U, V, n, W, X, Y, A, Z, g, B, aa, o, C, c int32
	var i, h, j, ab, p, ac, ad, ae, af, ag, ah, ai, aj, ak, al, k int32
	var q, am, D, E, an, ao, ap, F, r, aq, ar, G, H, as, I, at int32
	var au, av, aw, e, f int32
	var ax, J, s int64
	K = m.G0
	d = K - 32
	m.G0 = d
	t = 1
	L = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if L != t {
		f = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(u)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N+56)))
	v = *(*int32)(unsafe.Add(a, uint32(O)+88))
	if v == 0 {
		goto f
	}
	y = v
g:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = T - 8
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(z)+4)))
	if ax<<32 != -498216206336 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(y) | -498216206336
	m.StepsLeft = b - 1
	U = Fn6525(m, l0, z, d+16, d+31)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if V != 0 {
		goto h
	}
d:
	G = 590
i:
	H = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(as-8)))
	if 18446743528248705024 <= uint64(s) {
		goto j
	}
	I = H
k:
	switch I {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto l
	case 6:
		goto m
	case 8:
		goto n
	case 10:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
f:
	l = 0
	w = u + 72
	m.StepsLeft = b - 1
	P = Fn6632(m, l0, w, 11, 1)
	a = m.M
	b = m.StepsLeft
	if P == l {
		f = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	x = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if x == 0 {
		f = l
		goto b
	}
	y = x
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	W = *(*int32)(unsafe.Add(a, uint32(n)+72))
	X = *(*int32)(unsafe.Add(a, uint32(W+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+920))
	if Y != 0 {
		goto e
	}
	A = 0
	Z = m.G0
	g = Z - 16
	m.G0 = g
	m.StepsLeft = b - 1
	B = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if B == A {
		goto t
	}
	c = B
u:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 42949672960
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = J
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	m.StepsLeft = b - 1
	Fn2303(m, c+100, g+12)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if h == i {
		goto c
	}
	j = h & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if ac == 0 {
		goto c
	}
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ad)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ae == 1 {
		goto v
	}
w:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, aj, h, al)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = -1
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	m.StepsLeft = b - 1
	Fn2303(m, c+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = k
	q = c
x:
	m.G0 = g + 16
	if q == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+72))
	D = *(*int32)(unsafe.Add(a, uint32(am+56)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+920))
	*(*int32)(unsafe.Add(a, uint32(D)+920)) = q
	if E == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn6637(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
e:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+920))
	if F == 0 {
		goto z
	}
	r = 1
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aq != r {
		f = r
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+124)))
	if ar&1 == 0 {
		f = r
		goto b
	}
	G = 591
	goto i
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = 0
	m.StepsLeft = b - 1
	C = Fn5610(m, aa, o, 128, o, l0)
	a = m.M
	b = m.StepsLeft
	if C == o {
		q = A
		goto x
	}
	c = C
	goto u
v:
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if ag != ai {
		goto c
	}
	goto w
y:
	f = 0
	goto b
z:
	f = 0
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn11038(m, l0, G, d, 1)
	a = m.M
	b = m.StepsLeft
	f = H
	goto b
n:
	e = 8477382
	goto a
o:
	e = 8534366
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto a
q:
	e = 8411591
	goto a
s:
	e = 8479425
	goto a
r:
	e = 8493787
	goto a
l:
	e = 8480040
	goto a
m:
	e = 8529440
	goto a
j:
	I = base.I32_wrap_i64(int64(uint64(s)>>32)) & 15
	goto k
}
func Fn2376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var ab uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ac, i, B, C, ad, ae, af int64
	var ag, D, ah, j, ai, aj, ak, d, E, al, am, an, ao, ap, aq, ar int32
	var p, k, as, at, q, h, F, au, av, aw, G, ax, ay, az, aA, aB int32
	var g, H, aC, I, aD, aE, J, aF, aG, K, aH, r, aI, aJ, c, aK int32
	var aL, aM, L, s, N, O, t, u, P, Q, R, l, v, S, w, aN int32
	var aO, x, T, aP, y, z, U, V, W, aQ, e, aR, X, aS, Y, n int32
	var aT, Z, aU, aV, aa, aW, f, A, aX int32
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	if o&-4294967296 != -485331304448 {
		i = o
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if ag != 0 {
		i = o
		goto f
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(D)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ah)+2321)) = uint8(D)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = ac
f:
	if i&-4294967296 != -498216206336 {
		goto a
	}
	j = base.I32_wrap_i64(i)
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if aj&48 != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 0 {
		goto a
	}
	d = j
h:
	ab++
	if ab&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if al&48 != 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 25437567 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+672))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ap == ar {
		goto k
	}
	p = 0
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if k == p {
		h = p
		goto b
	}
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if as&1 != 0 {
		goto l
	}
	q = k
m:
	if q != 0 {
		d = q
		goto h
	}
	h = p
b:
	if h == j {
		goto n
	}
o:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(G)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ax)+2320)) = uint8(G)
a:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 18446743571198377984 <= uint64(B) {
		goto p
	}
q:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(C) < 18446743571198377984 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&-1048576)))
	if az == 0 {
		goto c
	}
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aA == 0 {
		goto s
	}
t:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aH != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(aI)>>1)) <= uint32(r) {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aJ == r {
		goto u
	}
	Z = r
v:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aU+Z<<3))) = af
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aV + 1
	m.StepsLeft = b
	return
i:
	h = d
	goto b
j:
	h = d
	goto b
k:
	h = d
	goto b
l:
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	q = at & -8
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+148))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto a
	}
	goto o
w:
	aW = m.G0
	f = aW - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8446657
	A = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, A, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, aX, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = A
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return
p:
	ay = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B)&-1048576)))
	if ay != 0 {
		goto r
	}
	goto q
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if H == aC {
		goto x
	}
	J = H
y:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(aF+J<<2))) = l0
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = aG + K
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(K)
	goto t
x:
	I = 3
	m.StepsLeft = b - 1
	aD = Fn11080(m, g+6840, 1, 4, 2, I, I, 268435455)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	J = aE
	goto y
g:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aa
	goto c
u:
	c = l0 - -64
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 8 {
		goto z
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto A
	}
	w = 1
B:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	x = Fn3406(m, aN+996, w<<3, aO)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP == 0 {
		goto D
	}
	y = x
	z = T
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(y))) = ae
	U = 8
	V = z + U
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(V) < uint32(W+aQ<<3) {
		y = y + U
		z = V
		goto E
	}
	e = W
F:
	if e == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aR + 996
	if e&1048575 == 0 {
		goto G
	}
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e&-1048576|int32(uint32(e)>>17)&4)+192))))
	if int32(uint32(aS)>>(uint(int32(uint32(e)>>14))%32))&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3417(m, X, e)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	Y = 1
H:
	n = Y
e:
	if n == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = aT
	goto v
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = 0
	m.StepsLeft = b - 1
	s = Fn3408(m, aL+996, 8, aM, L)
	a = m.M
	b = m.StepsLeft
	if s == L {
		Y = 0
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto I
	}
J:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	n = R
	goto e
I:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = s
	u = O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ad
	P = 8
	Q = u + P
	if uint32(Q) < uint32(O+N<<3) {
		t = t + P
		u = Q
		goto K
	}
	goto J
A:
	if !(134217727 < uint32(l)) {
		v = 1
		S = l << 4
		w = l<<(uint(v)%32) | base.B2i32(7 < uint32(v<<(uint(0-base.I32_clz(S-v))%32)-S))
		goto B
	}
	n = 0
	goto e
C:
	n = 0
	goto e
D:
	e = T
	goto F
G:
	m.StepsLeft = b - 1
	Fn3416(m, X, e)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn2549(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, n, y, o, f, g, p, z, d, h, A, j, B, C, D int32
	var E, F, G, H, I, J, c, e, K, L, q, N, O, P, r, Q int32
	var R, S, T, U, V, W, s, t, X, Y, Z, u, aa, ab, k, l int32
	var ac, ad, ae int32
	var v, af, w int64
	_, _ = ab, ae
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		goto c
	}
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(t)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Y != 0 {
		goto e
	}
f:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u != 0 {
		goto g
	}
	w = v
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = w&-256 + 286
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l != 4 {
		goto i
	}
j:
	m.StepsLeft = b
	return
c:
	x = m.G1
	n = x + 172
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	o = int32(1) << (uint(32-y) % 32)
	f = i
	g = i + o<<2
	p = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(z) < 2 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if d == 0 {
		goto b
	}
	h = d & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if B == 0 {
		goto b
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if D == 1 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, H, d, J)
	a = m.M
	b = m.StepsLeft
b:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c-8)))
	q = L & -4
o:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if O == 0 {
		goto a
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(P)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if Q == 1 {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, U, c, W)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	s = p - 1
	if s != 0 {
		f = f + 4
		g = g + 8
		p = s
		goto k
	}
	goto d
l:
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != G {
		goto b
	}
	goto m
n:
	q = e + 32
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != T {
		goto a
	}
	goto q
e:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Z)
	goto f
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+48)), base.Ui32(int32(12)<<(uint(32-base.I32_wrap_i64(v)&255)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	af = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	w = af
	goto h
i:
	if l != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 4
	goto j
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ac)+48)), base.Ui32(ad<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn2662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, r, c, s, V, W, l, X, t, u, v, w, Y, x, y int32
	var Z, aa, z, ab, e, A, B, C, ac, D, E, ad, ae, F, h, G int32
	var H, I, J, af, K, L, ag, ah, N, i, O, P, ai, Q, R, aj int32
	var S, ak, al, T, am, an, j, ao, ap, k, n, o, p, aq, ar, q int32
	var as, at, d, au, av, aw, g, ax, ay int32
	var az, aA int64
	f = 0
	U = m.G0
	r = 16
	c = U - r
	m.G0 = c
	s = l0 + 628
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(s+V<<5))))
	W = 12
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + r
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.StepsLeft = b - 1
	t = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if t == f {
		g = f
		goto a
	}
	u = l0 + 948
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn3324(m, u, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		g = f
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	z = aa
f:
	if z != 35 {
		goto g
	}
	ab = m.G0
	e = ab - 16
	m.G0 = e
	A = l0 + 948
	B = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if B != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn3324(m, A, e+14, 2)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	F = ae
j:
	if F&255 == 15 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
i:
	i = 0
b:
	m.G0 = e + 16
	if i == 0 {
		g = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if O != 0 {
		goto l
	}
	R = c + 15
	m.StepsLeft = b - 1
	aj = Fn3324(m, u, R, 1)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		g = f
		goto a
	}
	S = R
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ak != 2 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = *(*int64)(unsafe.Add(a, uint32(s+an<<5)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(ao) <= 23 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = (0-n)&7 + n
	p = o + 24
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(aq) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	if o != 0 {
		d = o
		goto d
	}
c:
	m.StepsLeft = b - 1
	ar = Fn2611(m, j, 24)
	a = m.M
	b = m.StepsLeft
	q = ar
q:
	if q != 0 {
		d = q
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+73)) = uint8(at)
	g = f
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	m.G0 = c + 16
	m.StepsLeft = b
	return g
e:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - w
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = (Y + w) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(y)
	z = y
	goto f
g:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 309, 0, 1)
	a = m.M
	b = m.StepsLeft
	g = f
	goto a
k:
	h = 0
	G = 1
	m.StepsLeft = b - 1
	H = Fn2649(m, l0, h, l1, G, h, G)
	a = m.M
	b = m.StepsLeft
	if H == h {
		i = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ag = Fn3324(m, A, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		i = h
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	N = ah
s:
	if N != 16 {
		goto t
	}
	i = H
	goto b
h:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = B - C
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = (ac + C) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(E)
	F = E
	goto j
r:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	af = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (af + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(L)
	N = L
	goto s
t:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	i = h
	goto b
l:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O - P
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = (ai + P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Q
	S = l0 + Q<<5 + 624
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al + T
	am = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (am - T) & 3
	goto o
d:
	au = 1053
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aw = av & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aA&-4294967296 | az
	g = d
	goto a
p:
	m.StepsLeft = b - 1
	ap = Fn2612(m, j, 24)
	a = m.M
	b = m.StepsLeft
	q = ap
	goto q
}
func Fn2727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, B, C, g, l, n, o, D, E, p, e, F, G, H, h int32
	var I, J, i, q, r, s, K, L, t, d, N, O, P, j, Q, R int32
	var k, u, v, w, S, T, x, c, U, V, W, X, Y, Z, z, aa int32
	var ab int32
	var A, ac, ad int64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(B) <= 15 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = (0-l)&7 + l
	o = n + 16
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(D) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	if n != 0 {
		e = n
		goto b
	}
a:
	m.StepsLeft = b - 1
	E = Fn2611(m, f, 16)
	a = m.M
	b = m.StepsLeft
	p = E
i:
	if p != 0 {
		e = p
		goto b
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+73)) = uint8(ab)
	m.StepsLeft = b
	return 0
b:
	F = 1073
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	H = G & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(H)
	A = base.I64_extend_i32_u(y) | base.I64_extend_i32_u(y+1)<<32
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = A
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(I) <= 23 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = (0-q)&7 + q
	s = r + 24
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(K) < uint32(s))|base.B2i32(uint32(s) < uint32(q)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	if r != 0 {
		d = r
		goto e
	}
d:
	m.StepsLeft = b - 1
	L = Fn2611(m, h, 24)
	a = m.M
	b = m.StepsLeft
	t = L
k:
	if t != 0 {
		d = t
		goto e
	}
	goto c
h:
	m.StepsLeft = b - 1
	C = Fn2612(m, f, 16)
	a = m.M
	b = m.StepsLeft
	p = C
	goto i
e:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	N = 1148
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	P = O & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ac | ad<<32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(Q) <= 19 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = (0-u)&7 + u
	w = v + 20
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(S) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	if v != 0 {
		c = v
		goto g
	}
f:
	m.StepsLeft = b - 1
	T = Fn2611(m, j, 20)
	a = m.M
	b = m.StepsLeft
	x = T
m:
	if x != 0 {
		c = x
		goto g
	}
	goto c
j:
	m.StepsLeft = b - 1
	J = Fn2612(m, h, 24)
	a = m.M
	b = m.StepsLeft
	t = J
	goto k
g:
	U = 1074
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = A
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	W = V & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Y == l1+16 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = Z + z
	m.StepsLeft = b
	return z
l:
	m.StepsLeft = b - 1
	R = Fn2612(m, j, 20)
	a = m.M
	b = m.StepsLeft
	x = R
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 12
	goto o
}
func Fn2746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, ah, ai, aj, t, u, v, ak, w, x, c, y, z, A, B int32
	var h, C, D, i, E, j, k, F, al, G, l, H, I, am, an, J int32
	var ao, ap, K, aq, ar, L, N, as, n, O, P, at, Q, R, S, au int32
	var T, U, d, V, W, X, Y, o, Z, aa, p, ab, q, r, ac, av int32
	var ad, s, ae, e, aw, ax, ay, af, az, f int32
	g = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ag) < 2 {
		f = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if am == 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = 32 - ar
	N = int32(1) << (uint(L) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != 0 {
		goto e
	}
	n = 0
f:
	if uint32(K+aq) < uint32(int32(uint32(n*3)>>2)) {
		e = I
		goto b
	}
	O = 2
	if uint32(K) < uint32(int32(uint32(n)>>(uint(O)%32))) {
		goto g
	}
	P = N
h:
	m.StepsLeft = b - 1
	at = Fn1135(m, l0, P)
	a = m.M
	b = m.StepsLeft
	if at == 2 {
		f = g
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = 32 - Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(uint32(au) >> (uint(Q) % 32))
	U = 2
	d = S + T<<(uint(U)%32)
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(V) < uint32(U) {
		goto i
	}
	X = -1
	Y = d
	o = 1
	Z = T
	aa = V
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa | p
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = (o + Z) & int32(int64(X<<(uint(R)%32))^int64(X))
	r = ab + q<<2
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(p) < uint32(ac) {
		Y = r
		o = o + p
		Z = q
		aa = ac
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = 2
	s = r
	ae = ab + int32(1)<<(uint(32-av)%32)<<(uint(ad)%32) + q<<(uint(ad)%32)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	e = s
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	af = 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az + af
	f = af
a:
	m.StepsLeft = b
	return f
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	aj = Fn1135(m, l0, int32(1)<<(uint(32-ai)%32))
	a = m.M
	b = m.StepsLeft
	if aj == 2 {
		f = g
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = 32 - t
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(uint32(ak) >> (uint(t) % 32))
	x = 2
	c = v + w<<(uint(x)%32)
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(y) < uint32(x) {
		goto l
	}
	A = -1
	B = c
	h = 1
	C = w
	D = y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = D | i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = (h + C) & int32(int64(A<<(uint(u)%32))^int64(A))
	k = E + j<<2
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(i) < uint32(F) {
		B = k
		h = h + i
		C = j
		D = F
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	G = 2
	l = k
	H = E + int32(1)<<(uint(32-al)%32)<<(uint(G)%32) + j<<(uint(G)%32)
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	e = l
	goto b
l:
	if v != 0 {
		goto o
	}
	z = 0
p:
	l = c
	H = c + z<<2
	goto n
o:
	z = int32(1) << (uint(u) % 32)
	goto p
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an - J
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao | J
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = ap
	goto b
e:
	n = N
	goto f
g:
	P = O << (uint(L) % 32)
	goto h
i:
	if S != 0 {
		goto q
	}
	W = 0
r:
	s = d
	ae = d + W<<2
	goto k
q:
	W = int32(1) << (uint(R) % 32)
	goto r
}
func Fn2850(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, r, c, s, V, W, l, X, t, u, v, w, Y, x, y int32
	var Z, aa, z, ab, e, A, B, C, ac, D, E, ad, ae, F, h, G int32
	var H, I, J, af, K, L, ag, ah, N, i, O, P, ai, Q, R, aj int32
	var S, ak, al, T, am, an, j, ao, ap, k, n, o, p, aq, ar, q int32
	var as, at, d, au, av, aw, g, ax, ay int32
	var az, aA int64
	f = 0
	U = m.G0
	r = 16
	c = U - r
	m.G0 = c
	s = l0 + 628
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(s+V<<5))))
	W = 12
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + r
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.StepsLeft = b - 1
	t = Fn2866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if t == f {
		g = f
		goto a
	}
	u = l0 + 948
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn3351(m, u, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		g = f
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	z = aa
f:
	if z != 35 {
		goto g
	}
	ab = m.G0
	e = ab - 16
	m.G0 = e
	A = l0 + 948
	B = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if B != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn3351(m, A, e+14, 2)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	F = ae
j:
	if F&255 == 15 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
i:
	i = 0
b:
	m.G0 = e + 16
	if i == 0 {
		g = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if O != 0 {
		goto l
	}
	R = c + 15
	m.StepsLeft = b - 1
	aj = Fn3351(m, u, R, 1)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		g = f
		goto a
	}
	S = R
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ak != 2 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = *(*int64)(unsafe.Add(a, uint32(s+an<<5)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(ao) <= 23 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = (0-n)&7 + n
	p = o + 24
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(aq) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	if o != 0 {
		d = o
		goto d
	}
c:
	m.StepsLeft = b - 1
	ar = Fn2611(m, j, 24)
	a = m.M
	b = m.StepsLeft
	q = ar
q:
	if q != 0 {
		d = q
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+73)) = uint8(at)
	g = f
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	m.G0 = c + 16
	m.StepsLeft = b
	return g
e:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - w
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = (Y + w) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(y)
	z = y
	goto f
g:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 309, 0, 1)
	a = m.M
	b = m.StepsLeft
	g = f
	goto a
k:
	h = 0
	G = 1
	m.StepsLeft = b - 1
	H = Fn2838(m, l0, h, l1, G, h, G)
	a = m.M
	b = m.StepsLeft
	if H == h {
		i = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ag = Fn3351(m, A, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		i = h
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	N = ah
s:
	if N != 16 {
		goto t
	}
	i = H
	goto b
h:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = B - C
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = (ac + C) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(E)
	F = E
	goto j
r:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	af = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (af + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(L)
	N = L
	goto s
t:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	i = h
	goto b
l:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O - P
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = (ai + P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Q
	S = l0 + Q<<5 + 624
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al + T
	am = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (am - T) & 3
	goto o
d:
	au = 1053
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aw = av & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aA&-4294967296 | az
	g = d
	goto a
p:
	m.StepsLeft = b - 1
	ap = Fn2612(m, j, 24)
	a = m.M
	b = m.StepsLeft
	q = ap
	goto q
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, f, n, o, A, B, C, p, D, q, E, g, F, h, r int32
	var G, H, I, s, J, K, L, i, N, O, c, t, P, Q, R, S int32
	var T, u, U, V, W, X, j, v, w, Y, x, Z, aa, y, ab, ac int32
	var k, ad, l, e, ae, af int32
	_ = Y
	d = 0
	m.StepsLeft = b - 1
	z = Fn3000(m, l0, base.F64_convert_i32_u(l2))
	a = m.M
	b = m.StepsLeft
	if z == d {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = f + 1
	if n < 0 {
		goto b
	}
	o = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == A {
		goto d
	}
	p = n
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(q)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	g = E + q
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(F) < uint32(g) {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = h + 1
	if r < 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == G {
		goto h
	}
	s = r
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(J+h))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	i = L + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(N) < uint32(i) {
		goto j
	}
k:
	O = 153
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = c + 5
	if t < 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(R-c) <= 4 {
		goto m
	}
	u = t
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	U = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if U&1 != 0 {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(W+c))) = uint8(O)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != -1 {
		goto q
	}
	w = 0
r:
	*(*int32)(unsafe.Add(a, uint32(c+X)+1)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Y = 25498184
	x = int32(*(*int8)(unsafe.Add(a, _consts[28])))
	if 0 <= x {
		y = x
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z+c)+1)))
	y = aa + 2
s:
	ab = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	k = ab + (ac - y)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = k
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ad) < uint32(k) {
		goto t
	}
u:
	l = 1
c:
	e = l
a:
	m.StepsLeft = b
	return e
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+74)) = uint8(af)
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	B = Fn11124(m, o, 1, 128)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		e = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = C + 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = g
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn11124(m, o, 1, 128)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		e = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = I + 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+74)) = uint8(Q)
	l = 0
	goto c
m:
	m.StepsLeft = b - 1
	S = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		u = T + 5
		goto n
	}
	l = 0
	goto c
o:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = V + 1
	goto p
v:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = j - c
	if base.B2i32(v < j) != base.B2i32(0 < c) {
		goto v
	}
	w = v
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = k
	goto u
}
func Fn3089(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, i, j, k, C, D, l, n, o, E, F, p, q, r, G, H int32
	var s, t, u, v, b, e, w, I, J, K, x, L, N, O, f, P int32
	var c, g, y, Q, R, S, z, T, U, V, h, W, A, X, Y int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	switch B - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4, 6:
		goto b
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 8
	m.StepsLeft = d
	return 1
c:
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+74)) = uint8(Y)
	m.StepsLeft = d
	return 0
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch v - 131 {
	case 0, 3:
		goto h
	default:
	}
	if v&253 != 133 {
		goto i
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = e + 1
	if w < 0 {
		A = b
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == I {
		goto j
	}
	x = w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 130
	*(*uint8)(unsafe.Add(a, uint32(L+e))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(b)+184))
	f = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(f) <= uint32(P) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	goto a
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if G != 0 {
		goto l
	}
m:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	t = s - 117
	if int32(1)<<(uint(t)%32)&49 != 0 {
		goto n
	}
	u = 0
o:
	if u|base.B2i32(s&252 == 124) != 0 {
		goto a
	}
	goto b
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E != 0 {
		goto p
	}
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	q = p - 117
	if int32(1)<<(uint(q)%32)&49 != 0 {
		goto r
	}
	r = 0
s:
	if r != 0 {
		goto a
	}
	if p&252 != 124 {
		goto b
	}
	goto a
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C != 0 {
		goto t
	}
u:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	n = l - 117
	if int32(1)<<(uint(n)%32)&49 != 0 {
		goto v
	}
	o = 0
w:
	if o != 0 {
		goto a
	}
	if l&252 != 124 {
		goto b
	}
	goto a
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	j = i - 117
	if int32(1)<<(uint(j)%32)&49 != 0 {
		goto x
	}
	k = 0
y:
	if k != 0 {
		goto a
	}
	if i&252 != 124 {
		goto b
	}
	goto a
x:
	k = base.B2i32(uint32(j) <= 5)
	goto y
t:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(D)
	goto u
v:
	o = base.B2i32(uint32(n) <= 5)
	goto w
p:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(F)
	goto q
r:
	r = base.B2i32(uint32(q) <= 5)
	goto s
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(H)
	goto m
n:
	u = base.B2i32(uint32(t) <= 5)
	goto o
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = g + 1
	if y < 0 {
		A = c
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == Q {
		goto z
	}
	z = y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T+g))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+184))
	h = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = h
	W = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(h) <= uint32(W) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = h
	goto a
j:
	m.StepsLeft = d - 1
	J = Fn11124(m, b+12, 1, 128)
	a = m.M
	d = m.StepsLeft
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+20))
		x = K + 1
		goto k
	}
	m.StepsLeft = d
	return 0
z:
	m.StepsLeft = d - 1
	R = Fn11124(m, c+12, 1, 128)
	a = m.M
	d = m.StepsLeft
	if R != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(c)+20))
		z = S + 1
		goto A
	}
	m.StepsLeft = d
	return 0
}
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, D, q, E, F, aa, ab, G, j, ac, ad, f, ae, c, H int32
	var af, I, g, h, ag, J, K, L, r, s, t, ah, ai, u, N, O int32
	var P, Q, v, w, x, aj, ak, k, R, y, S, T, z, i, al, U int32
	var l, A, am, an, V, W, X, n, B, ao, ap, Y, Z, o, e, aq int32
	var p, ar int32
	d = 0
	C = -268435456
	D = 268435456
	if base.B2i32(l1&C == D)&base.B2i32(l3&C == D) == d {
		goto d
	}
	q = l1 & 268435455
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(q) < uint32(E) {
		goto e
	}
	aq = m.G0
	p = aq - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	m.StepsLeft = b - 1
	ar = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ar
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return base.B2i32(l1 == l3)
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = l3 & 268435455
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+140))
	if uint32(aa) <= uint32(F) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = 2
	j = *(*int32)(unsafe.Add(a, uint32(ab+q<<(uint(G)%32))))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	f = *(*int32)(unsafe.Add(a, uint32(ad+F<<(uint(G)%32))))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac != ae {
		e = d
		goto a
	}
	c = j + 12
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if af&1 == 0 {
		goto g
	}
	S = f + 12
	T = 1
	z = c + H<<(uint(T)%32)
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if al&T != 0 {
		goto h
	}
	if i == 0 {
		o = c
		goto b
	}
	X = i
	n = c
	B = S
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(n) {
		e = d
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ao != ap {
		e = d
		goto a
	}
	Y = 1
	Z = X - Y
	if Z != 0 {
		X = Z
		n = n + 2
		B = B + Y
		goto i
	}
	o = c + i<<1
b:
	e = base.B2i32(uint32(z) <= uint32(o))
a:
	m.StepsLeft = b
	return e
g:
	I = f + 12
	g = c + H
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ag&1 != 0 {
		goto j
	}
	if h == 0 {
		y = c
		goto c
	}
	O = g - c
	if uint32(O) <= uint32(g) {
		goto k
	}
	P = 0
l:
	Q = h
	v = c
	w = P
	x = I
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		e = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aj != ak {
		e = d
		goto a
	}
	k = 1
	R = Q - k
	if R != 0 {
		Q = R
		v = v + k
		w = w - k
		x = x + k
		goto m
	}
	y = h + c
c:
	m.StepsLeft = b
	return base.B2i32(uint32(g) <= uint32(y))
j:
	if h == 0 {
		y = c
		goto c
	}
	J = g - c
	if uint32(J) <= uint32(g) {
		goto n
	}
	K = 0
o:
	L = h
	r = c
	s = K
	t = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		e = d
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ah != ai {
		e = d
		goto a
	}
	u = 1
	N = L - u
	if N != 0 {
		L = N
		r = r + u
		s = s - u
		t = t + 2
		goto p
	}
	m.StepsLeft = b
	return base.B2i32(uint32(g) <= uint32(h+c))
n:
	K = J
	goto o
k:
	P = O
	goto l
h:
	if i == 0 {
		o = c
		goto b
	}
	U = i
	l = c
	A = S
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(l) {
		e = d
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if am != an {
		e = d
		goto a
	}
	V = 2
	W = U - 1
	if W != 0 {
		U = W
		l = l + V
		A = A + V
		goto q
	}
	o = c + i<<1
	goto b
}
func Fn3196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var I, c, J, o, K, L, p, N, q, O, r, P, s, Q, t, u int32
	var g, R, S, v, T, w, x, y, z, A, e, U, B, V, W, C int32
	var X, D, Y, Z, d, aa, h, E, i, ab, F, j, f, ac, ad, k int32
	var G, l, ae, H, n, af int32
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I&-513 | J&512
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	if o&7 == 1 {
		goto d
	}
	t = l2 & 254
	if t == 6 {
		goto e
	}
	v = o
f:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+33)))
	w = 2
	x = v & 6
	if x == 4 {
		goto g
	}
	y = 0
h:
	if x == 2 {
		goto i
	}
	z = y
j:
	A = T&-4 | z
	e = A | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(e)
	if l2 == 7 {
		goto k
	}
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(W)
	if t != 4 {
		goto l
	}
	C = e & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(C)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X | 1048576
	if l2 != 5 {
		d = C
		goto a
	}
	D = e & 65523
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(D)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	Z = Y & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+88)) = uint16(Z)
	d = D
a:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if aa&16 != 0 {
		goto m
	}
	h = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if E == h {
		j = h
		goto b
	}
	i = E
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ab == 4 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if F != 0 {
		i = F
		goto n
	}
	j = h
b:
	f = j | d&-17
p:
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(f)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if ac&32 != 0 {
		goto q
	}
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if G == k {
		n = k
		goto c
	}
	l = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ae == 14 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H != 0 {
		l = H
		goto r
	}
	n = k
c:
	af = n | f&65503
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(af)
	m.StepsLeft = b
	return
d:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+33)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	p = K&-2 | L&1
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(p)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	q = p&-3 | N&2
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(q)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	r = q&-5 | O&4
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(r)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	s = r&-9 | P&8
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(s)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(Q)
	d = s
	goto a
e:
	u = l1 + 16
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if R != 14 {
		u = g + 4
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	v = S
	goto f
g:
	y = w
	goto h
i:
	z = w
	goto j
k:
	U = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(U)
	B = A | 5
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(B)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V | 524288
	d = B
	goto a
l:
	d = e
	goto a
m:
	f = d | 16
	goto p
o:
	j = 16
	goto b
q:
	ad = f | 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(ad)
	m.StepsLeft = b
	return
s:
	n = 32
	goto c
}
func Fn3444(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var k, ah, h, l, x, y, c, z, ai, i, A, B, aj, C, ak, D int32
	var al, E, j, F, am, G, H, I, J, K, L, d, e, N, O, n int32
	var o, P, p, Q, R, S, q, T, U, r, V, W, s, t, X, Y int32
	var Z, aa, f, g, an, ao, ap, u, v, ab, ac, ad int32
	var ae, af, ag, aq, ar, as, at, au, av, aw, ax, ay, w int64
	k = 0
	ah = m.G0
	h = ah - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae + 256
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == k {
		goto a
	}
	x = 32 - base.I32_wrap_i64(ae)&255
	y = int32(1) << (uint(x) % 32)
	if 2 <= uint32(x) {
		goto c
	}
	j = l
	F = y
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am & -2
	G = F - 1
	if G != 0 {
		j = j + 4
		F = G
		goto d
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	I = base.I32_wrap_i64(af) & 255
	J = 32 - I
	K = J
	L = I
	d = H
	e = k
	N = int32(1) << (uint(J) % 32)
	ag = af
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 2
	n = d + e<<(uint(O)%32)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	P = 0
	if base.B2i32(uint32(O) <= uint32(o))&base.B2i32(o&1 == P) == P {
		goto g
	}
	p = int32(uint32(o) >> (uint(L) % 32))
	Q = d + p<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R&1 != 0 {
		goto h
	}
	s = p
	t = Q
	X = R
i:
	if s == e {
		goto b
	}
	Y = 2
	Z = d + N<<(uint(Y)%32)
	aa = 4
	f = Z + e<<(uint(aa)%32)
	g = Z + s<<(uint(aa)%32)
	if uint32(Y) <= uint32(X) {
		goto j
	}
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ax
b:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	*(*int32)(unsafe.Add(a, uint32(t))) = an | 1
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = ap
	v = e
	w = ay
k:
	if u == 0 {
		goto a
	}
	ab = base.I32_wrap_i64(w) & 255
	ac = 32 - ab
	ad = int32(1) << (uint(ac) % 32)
	if uint32(v) < uint32(ad) {
		K = ac
		L = ab
		d = u
		e = v
		N = ad
		ag = w
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	c = l
	z = y & -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	i = -2
	*(*int32)(unsafe.Add(a, uint32(c))) = ai & i
	A = 4
	B = c + A
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aj & i
	C = c + 8
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ak & i
	D = c + 12
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = al & i
	E = z - A
	if E != 0 {
		c = c + 16
		z = E
		goto l
	}
	goto e
g:
	u = d
	v = e + 1
	w = ag
	goto k
h:
	S = -1
	q = 1
	T = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	r = (q + T) & int32(int64(S<<(uint(K)%32))^int64(S))
	V = d + r<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W&U != 0 {
		q = q + U
		T = r
		goto m
	}
	s = r
	t = V
	X = W
	goto i
j:
	aq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	au = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = av
	goto b
}
func Fn3456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, e, u, aL, j, f, k, O, v, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, P, c, aW, aX, aY, g, Q, w, R, l, S, T, U int32
	var V, x, W, X, Y, aZ, Z, aa, ab, ac, ad, y, z, A, ae, a0 int32
	var af, ag, ah, B, C, ai, a1, a2, aj, ak, a3, a4, n, a5, a6, o int32
	var h, p, al, D, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, am, d int32
	var bh, bi, bj, i, an, E, ao, q, ap, aq, ar, as, F, at, au, av int32
	var bk, aw, ax, ay, az, aA, G, H, I, aB, bl, aC, aD, aE, J, K int32
	var aF, bm, bn, aG, aH, bo, bp, r, bq, br int32
	var s, aI, L, t, aJ, N int64
	_, _ = a5, bq
	aK = m.G0
	e = aK - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aL&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(t) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(t)
	p = h & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al == 0 {
		goto h
	}
	d = al
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bh != 1 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if o == bi {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bj == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = -2
	E = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ao = E * -480352335
	if uint32(ao) <= 1 {
		goto k
	}
	q = ao & an
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aq = int32(uint32(q) >> (uint(ap) % 32))
	ar = aq << 2
	as = i + ar
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if F == 0 {
		goto a
	}
	at = 32 - ap
	if i != 0 {
		goto m
	}
	au = 0
n:
	av = i + au<<2
	if q == F&-2 {
		goto o
	}
p:
	aw = -1
	ax = int32(int64(aw<<(uint(at)%32)) ^ int64(aw))
	ay = ax & (aq + 1)
	az = i + ay<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto a
	}
	G = 2
	H = aA
	I = ay
	aB = az
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == H&-2 {
		goto r
	}
s:
	aC = (G + I) & ax
	aD = i + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		G = G + 1
		H = aE
		I = aC
		aB = aD
		goto q
	}
a:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = br - 1
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(s) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(s)
	k = f & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == 0 {
		goto t
	}
	c = O
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aW != 1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == aX {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = -2
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	R = w * -480352335
	if uint32(R) <= 1 {
		goto w
	}
	l = R & Q
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = int32(uint32(l) >> (uint(S) % 32))
	U = T << 2
	V = g + U
	x = *(*int32)(unsafe.Add(a, uint32(V)))
	if x == 0 {
		goto b
	}
	W = 32 - S
	if g != 0 {
		goto y
	}
	X = 0
z:
	Y = g + X<<2
	if l == x&-2 {
		goto A
	}
B:
	Z = -1
	aa = int32(int64(Z<<(uint(W)%32)) ^ int64(Z))
	ab = aa & (T + 1)
	ac = g + ab<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto b
	}
	y = 2
	z = ad
	A = ab
	ae = ac
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == z&-2 {
		goto D
	}
E:
	af = (y + A) & aa
	ag = g + af<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		y = y + 1
		z = ah
		A = af
		ae = ag
		goto C
	}
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6 + 1
	goto a
t:
	v = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aM == 0 {
		goto b
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aN)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		L = s
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aO == 1 {
		goto F
	}
G:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, aT, f, aV)
	a = m.M
	b = m.StepsLeft
	aI = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(aI) < 18446743571198377984 {
		goto b
	}
	L = aI
c:
	P = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)&-1048576)))
	if P == 0 {
		goto b
	}
	c = P
	goto u
F:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+172)))
	if aQ != aS {
		L = s
		goto c
	}
	goto G
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
w:
	l = Q
	goto x
y:
	X = int32(1) << (uint(W) % 32)
	goto z
d:
	if uint32(B) < 2 {
		goto b
	}
	if B&1 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = 1
	ak = a2 - aj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 != 0 {
		goto J
	}
	n = 0
K:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(ak)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn1135(m, c, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(U+Y)))
	if aZ == w {
		B = x
		C = V
		goto d
	}
	goto B
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(Y+A<<2)))
	if a0 == w {
		B = z
		C = ae
		goto d
	}
	goto E
H:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1 + ai
	goto I
J:
	n = aj << (uint(32-a3) % 32)
	goto K
h:
	D = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if a7 == 0 {
		goto a
	}
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(a8)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		N = t
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if a9 == 1 {
		goto L
	}
M:
	be = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, be, h, bg)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(aJ) < 18446743571198377984 {
		goto a
	}
	N = aJ
e:
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if am == 0 {
		goto a
	}
	d = am
	goto i
L:
	ba = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+68))
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc+172)))
	if bb != bd {
		N = t
		goto e
	}
	goto M
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto a
k:
	q = an
	goto l
m:
	au = int32(1) << (uint(at) % 32)
	goto n
f:
	if uint32(J) < 2 {
		goto a
	}
	if J&1 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
O:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = 1
	aH = bn - aG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != 0 {
		goto P
	}
	r = 0
Q:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aH)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn1135(m, d, int32(uint32(r)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
o:
	bk = *(*int32)(unsafe.Add(a, uint32(ar+av)))
	if bk == E {
		J = F
		K = as
		goto f
	}
	goto p
r:
	bl = *(*int32)(unsafe.Add(a, uint32(av+I<<2)))
	if bl == E {
		J = H
		K = aB
		goto f
	}
	goto s
N:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm + aF
	goto O
P:
	r = aG << (uint(32-bo) % 32)
	goto Q
}
func Fn3491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, o, c, Q, R, S, T, g, U, p, V, W, X, Y, h, Z int32
	var q, aa, ab, ac, ad, r, ae, e, s, t, u, af, v, d, ag, w int32
	var ah, i, x, ai, y, aj int32
	var z, A, B, ak, al, am, C, D, E, an, ao, ap, F, l, j, G int64
	var f, H, I, J, n, K, k, L, N, O int64
	P = m.G0
	o = 16
	c = P - o
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 3
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = S
	T = m.G0
	g = T - o
	m.G0 = g
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	p = Fn918(m, U, 1, g+8)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	A = 1000000000
	B = base.I64_div_u_s(z, A)
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	ak = z - B*A
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ak)
d:
	m.G0 = g + 16
	al = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.G0
	h = Y - 16
	m.G0 = h
	Z = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	q = Fn918(m, Z, 1, h+8)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(h)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	an = C - E*D
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(an)
f:
	m.G0 = h + 16
	ao = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	F = 1000000000
	l = ao + ap*F
	j = al + am*F
	G = l - j
	if uint64(G) <= uint64(l) {
		goto g
	}
	f = 0
h:
	if 9223372036854775807 <= uint64(f) {
		goto i
	}
	H = f
j:
	if 0 < f {
		goto k
	}
	I = f
l:
	if uint64(j) < uint64(l) {
		goto m
	}
	J = I
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = J
	n = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ad)
	K = 9223372036854775807
	k = j - n
	if uint64(K) <= uint64(k) {
		goto o
	}
	L = k
p:
	if 0 < k {
		goto q
	}
	N = k
r:
	if uint64(n) < uint64(j) {
		goto s
	}
	O = N
t:
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	r = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, 45, c)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 3 <= uint32(ae) {
		goto u
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+2868))
	if Q == 2 {
		goto v
	}
	u = s
w:
	af = *(*int32)(unsafe.Add(a, uint32(e)+2864))
	if uint32(af) <= uint32(u) {
		goto b
	}
	v = e + 2872
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == v {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	i = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 300
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(i)+304))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+304)) = d
	m.StepsLeft = b - 1
	Fn6647(m, i, l2)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+2868))
	y = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e)+2868)) = y
	aj = *(*int32)(unsafe.Add(a, uint32(e)+2864))
	if uint32(y) < uint32(aj) {
		goto x
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = R
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = p
	goto d
e:
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(aa+40))) = q
	goto f
g:
	f = G
	goto h
i:
	H = 9223372036854775807
	goto j
k:
	I = int64(-9223372036854775807 - 1)
	goto l
m:
	J = H
	goto n
u:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
o:
	L = K
	goto p
q:
	N = int64(-9223372036854775807 - 1)
	goto r
s:
	O = L
	goto t
v:
	t = s - 1
	*(*int32)(unsafe.Add(a, uint32(e)+2868)) = t
	u = t
	goto w
}
func Fn3533(m *base.Module, l0 int32, l1 int32) {
	var p uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ah, g, h, e, z, ai, aj, A, q, ak, al, am, an, B, C int32
	var D, i, E, F, ao, G, r, ap, aq, ar, as, d, H, at, I, s int32
	var au, av, aw, ax, J, K, j, L, N, ay, O, t, az, aA, aB, aC int32
	var P, Q, aD, aE, aF, u, R, f, S, T, aG, U, aH, V, W, l int32
	var n, X, Y, aI, aJ, Z, aK, aL, v, o, aa, ab, k, w, ac, ad int32
	var ae, aM, x, aN, y, af, aO, ag, aP, aQ int32
	_, _, _ = aq, aA, aN
	c = l0 + 36
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = h & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai != 0 {
		d = 0
		goto c
	}
	aj = 0
	A = int32(1) << (uint(int32(uint32(h)>>3)) % 32)
	q = z + int32(uint32(h)>>6)&16380 - 192
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if A&ak != 0 {
		d = aj
		goto c
	}
	al = 0
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	an = int32(int64(am) | int64(A))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(an))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&16 == al {
		d = h
		goto c
	}
	C = 0
	if B&32 == C {
		d = C
		goto c
	}
	D = h
f:
	p++
	if p&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E&16 == 0 {
		goto d
	}
	F = i & -1048576
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if ao != 0 {
		goto d
	}
	G = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	r = F + int32(uint32(i)>>6)&16380 - 192
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if G&ap != 0 {
		goto d
	}
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	as = int32(int64(ar) | int64(G))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(as))
	if E&32 != 0 {
		D = i
		goto f
	}
d:
	d = 0
c:
	H = e & -1048576
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if at != 0 {
		goto a
	}
	I = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	s = H + int32(uint32(e)>>6)&16380 - 192
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if I&au != 0 {
		goto a
	}
	av = 0
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	ax = int32(int64(aw) | int64(I))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(ax))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J&16 == av {
		goto g
	}
	if J&32 == 0 {
		goto a
	}
	K = e
h:
	p++
	if p&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L&16 == 0 {
		goto a
	}
	N = j & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if ay != 0 {
		goto a
	}
	O = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	t = N + int32(uint32(j)>>6)&16380 - 192
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if O&az != 0 {
		goto a
	}
	aA = 0
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	aC = int32(int64(aB) | int64(O))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(aC))
	if L&32 != 0 {
		K = j
		goto h
	}
a:
	if d != 0 {
		g = d
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ah != P {
		Q = P - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
		aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+Q<<2)))
		g = aE & -8
		goto b
	}
	m.StepsLeft = b
	return
g:
	if d == 0 {
		g = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aF) < uint32(u+1) {
		goto i
	}
	Z = u
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(aK+Z<<2))) = d | 5
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aL + 1
	g = e
	goto b
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = o + 5352
	m.StepsLeft = b - 1
	ab = Fn1044(m, aa)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto l
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(aP+40))) = ab
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = 1
	f = R << (uint(0-base.I32_clz(u)) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == S {
		l = f
		n = R
		goto e
	}
	T = 0
	if 1073741823 < uint32(f) {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	U = Fn1064(m, aG, f<<2)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) < uint32(V) {
		goto o
	}
	W = f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	l = f
	n = 1
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = l - X
	if Y != 0 {
		goto q
	}
r:
	if n == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = aJ
	goto j
m:
	l = S
	n = T
	goto e
n:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = aH
	n = T
	goto e
o:
	W = V
	goto p
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, aI+X<<2, int32(159), Y)
	goto r
s:
	g = e
	goto b
t:
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQ+40))) = ag
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = d & -4096
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w&2 == 0 {
		goto u
	}
	x = w
v:
	aN = base.B2i32(v == 2)
	if v == 2 {
		goto w
	}
	y = 8
x:
	if x&y == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	ag = Fn1046(m, aa)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto t
	}
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+3456))
	ad = w | 2
	if ac != 0 {
		goto A
	}
	ae = ad
B:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+3456)) = k
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = aM
	goto v
A:
	ae = int32(uint32(ac)>>8)&16777200 | ad&15
	goto B
w:
	y = 4
	goto x
y:
	if v == 2 {
		goto C
	}
	af = -9
D:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x&af | y
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+3460)) = uint8(aO)
	goto z
C:
	af = -5
	goto D
}
func Fn3565(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, G, a4, a5, Z, a6, a7, a8, aa, g, a9, ba, n, bb, ab int32
	var bc, ac, ad, ae, bd, af, ag, ah, ai, aj, be, bf, bg, bh, bi, o int32
	var ak, bj, bk, al, bl, p, am, bm, an, bn, ao, ap, bo, q, bp, H int32
	var bq, br, i, bs, f, aq, bt, bu, bv, bw, bx, ar, r, by, I, bz int32
	var x, bA, bB, as, c, at, s, j, J, au, bC, t, bD, av, u, h int32
	var K, aw, bE, k, bF, ax, ay, bG, bH, az, l, bI, v, bJ, aA, bK int32
	var aB, aC, aD, bL, aE, aF, aG, aH, bM, aI, bN, bO, bP, e, aJ, L int32
	var N, bQ, O, bR, aK, bS, bT, bU, bV, bW, w, bX, P, bY, y, bZ int32
	var b0, b1, aL, aM, aN int32
	var b2, b3, aO, Q, z, b4, R, aP, A, aQ, aR, S, b5, b6, b7, b8 int64
	var b9, ca, T, aS, B, cb, cc, aT, U, C, cd, V, aU, D, aV, aW int64
	var W, ce, cf, aX, cg, aY, ch, ci, aZ, E, a0, a1, a2, cj, ck, cl int64
	var cm, X, a3, F int64
	_, _, _, _, _, _, _ = bb, bt, bx, bJ, bR, bS, bW
	Y = 0
	if l1 != 0 {
		goto n
	}
	c = Y
o:
	m.StepsLeft = b - 1
	Fn3559(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	if at == 0 {
		goto f
	}
	s = Y
	j = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = J << 8 & -4096
	if J&12 == 0 {
		goto q
	}
	if s != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2624)) = j
s:
	t = j
t:
	if au != 0 {
		s = t
		j = au
		goto p
	}
	if t == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bD & 15
u:
	m.StepsLeft = b - 1
	Fn3559(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	if av == 0 {
		goto g
	}
	u = 0
	h = av
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = K << 8 & -4096
	if K&12 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K & 1
	k = u
h:
	if aw != 0 {
		u = k
		h = aw
		goto v
	}
	if k == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bF & 15
	if l1 != 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
n:
	d = l0 + 144
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if G == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+G-1))))
	if a5 != 0 {
		goto b
	}
	Z = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	aa = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(a8+Z-aa))))
	*(*uint8)(unsafe.Add(a, uint32(a6+a7))) = uint8(g)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = a9 + aa
	ba = m.G0
	n = ba - 16
	m.G0 = n
	m.StepsLeft = b - 1
	bb = Fn914(m, 25349928, n)
	a = m.M
	b = m.StepsLeft
	if uint32(g) < 127 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = m.G0
	o = bi - 16
	m.G0 = o
	switch int32(-45) {
	case 0:
		goto z
	case 1:
		i = 128
		goto c
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ak != 0 {
		goto A
	}
	al = 127
B:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	p = bl
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(p) {
		goto D
	}
	am = p << 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[33]))))
	if bm == al {
		i = p
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[34]))))
	if an != 127 {
		p = an
		goto C
	}
	m.StepsLeft = b - 1
	bn = Fn3719(m, 21)
	a = m.M
	b = m.StepsLeft
	ao = 66
	ap = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ap == 0 {
		H = ao
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(bo+ap-1))))
	if base.B2i32(q == 0)|base.B2i32(q == 127) != 0 {
		H = ao
		goto j
	}
	if 127 <= uint32(q) {
		goto E
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q<<4)+uint32(_consts[35]))))
	H = bp
j:
	m.StepsLeft = b - 1
	bq = Fn3719(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	m.StepsLeft = b - 1
	br = Fn10873(m, 8451942, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = br
	base.Wasm_trap_unreachable()
	for {
	}
F:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	bg = 128
	*(*uint8)(unsafe.Add(a, uint32(be+bf))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = bh + 1
	goto b
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aj != 0 {
		Z = aj
		goto x
	}
	goto F
H:
	ai = 0
	m.StepsLeft = b - 1
	Fn10874(m, ai, ai)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ah = 0
	m.StepsLeft = b - 1
	Fn10874(m, ah, ah)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b2 = int64(*(*int32)(unsafe.Add(a, uint32(n)+8)))
	b3 = *(*int64)(unsafe.Add(a, uint32(n)))
	aO = b2 + b3*1000000000
	ab = d - -64 + g<<3
	Q = *(*int64)(unsafe.Add(a, uint32(ab)))
	if uint64(aO) < uint64(Q) {
		goto J
	}
	z = aO
K:
	if g != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = z
	ad = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ad == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ad - 1
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	R = b4
M:
	aP = 9223372036854775807
	A = z - R
	if uint64(aP) <= uint64(A) {
		goto N
	}
	aQ = A
O:
	if 0 < A {
		goto P
	}
	aR = A
Q:
	if uint64(R) < uint64(z) {
		goto R
	}
	S = aR
S:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ae != 0 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
	ag = d + g<<3
	b6 = *(*int64)(unsafe.Add(a, uint32(ag)+1104))
	*(*int64)(unsafe.Add(a, uint32(ag)+1104)) = b6 + S
	m.G0 = n + 16
	goto G
J:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(bc)
	z = Q
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ac == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ac - 1
	R = Q
	goto M
N:
	aQ = aP
	goto O
P:
	aR = int64(-9223372036854775807 - 1)
	goto Q
R:
	S = aQ
	goto S
T:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	af = bd + ae*2176 + g<<3 - 2072
	b5 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af))) = b5 + S
	goto U
V:
	bs = m.G0
	f = bs - 16
	m.G0 = f
	aq = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aq == 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aq-1))))
	m.StepsLeft = b - 1
	bx = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	ca = *(*int64)(unsafe.Add(a, uint32(f)))
	T = b9 + ca*1000000000
	ar = 127
	r = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if bw == ar {
		goto X
	}
	if r == 0 {
		as = ar
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(by+r-1))))
	if 127 <= uint32(I) {
		as = I
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(d - -64 + I<<3)))
	if uint64(aS) <= uint64(T) {
		goto Y
	}
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(bz)
	x = r
	B = aS
d:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bA+x))) = uint8(i)
	bB = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = bB + 1
	if 127 <= uint32(i) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(d+i<<3)+64)) = B
	m.G0 = f + 16
	c = d
	goto o
D:
	m.StepsLeft = b - 1
	Fn10874(m, p, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = o + 16
	goto V
z:
	i = 127
	goto c
A:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+ak-1))))
	al = bk
	goto B
E:
	m.StepsLeft = b - 1
	Fn10874(m, q, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn10874(m, i, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn10874(m, as, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	bt = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	b8 = *(*int64)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	x = bu
	B = b7 + b8*1000000000
	goto d
X:
	x = r
	B = T
	goto d
Y:
	x = r
	B = T
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2624)) = 0
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J & 1
	t = s
	goto t
r:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bC&15 | int32(uint32(j)>>8)&16777200
	goto s
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ay != 0 {
		goto aa
	}
	az = 127
ab:
	l = az & 255
	bI = m.G0
	v = bI - 16
	m.G0 = v
	m.StepsLeft = b - 1
	bJ = Fn914(m, 25349928, v)
	a = m.M
	b = m.StepsLeft
	if uint32(l) < 127 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn10874(m, l, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2624)) = ax
	if l1 == ax {
		goto a
	}
	goto i
w:
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+2624)) = h
		k = h
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bE&15 | int32(uint32(h)>>8)&16777200
	k = h
	goto h
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+ay-1))))
	az = bH
	goto ab
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bM != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aI == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+aI-1))))
	if bO != 128 {
		goto a
	}
	bP = m.G0
	e = bP - 16
	m.G0 = e
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aJ != 0 {
		goto ae
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn10874(m, aM, aM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aH = 0
	m.StepsLeft = b - 1
	Fn10874(m, aH, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aG = 0
	m.StepsLeft = b - 1
	Fn10874(m, aG, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cb = int64(*(*int32)(unsafe.Add(a, uint32(v)+8)))
	cc = *(*int64)(unsafe.Add(a, uint32(v)))
	aT = cb + cc*1000000000
	aA = c - -64 + l<<3
	U = *(*int64)(unsafe.Add(a, uint32(aA)))
	if uint64(aT) < uint64(U) {
		goto ah
	}
	C = aT
ai:
	if l != 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = C
	aC = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aC == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aC - 1
	cd = *(*int64)(unsafe.Add(a, uint32(c)+64))
	V = cd
ak:
	aU = 9223372036854775807
	D = C - V
	if uint64(aU) <= uint64(D) {
		goto al
	}
	aV = D
am:
	if 0 < D {
		goto an
	}
	aW = D
ao:
	if uint64(V) < uint64(C) {
		goto ap
	}
	W = aW
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aD != 0 {
		goto ar
	}
as:
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	aF = c + l<<3
	cf = *(*int64)(unsafe.Add(a, uint32(aF)+1104))
	*(*int64)(unsafe.Add(a, uint32(aF)+1104)) = cf + W
	m.G0 = v + 16
	goto ad
ah:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bK)
	C = U
	goto ai
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aB == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aB - 1
	V = U
	goto ak
al:
	aV = aU
	goto am
an:
	aW = int64(-9223372036854775807 - 1)
	goto ao
ap:
	W = aV
	goto aq
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = bL + aD*2176 + l<<3 - 2072
	ce = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = ce + W
	goto as
l:
	m.StepsLeft = b - 1
	Fn10874(m, aN, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = L
	if L == 0 {
		goto m
	}
	N = L
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+N-1))))
	if uint32((O-127)&255) < 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = N - 1
	if O != 0 {
		goto au
	}
	aX = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	bR = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	cg = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	aY = 9223372036854775807
	ch = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ci = *(*int64)(unsafe.Add(a, uint32(e)))
	aZ = ch + ci*1000000000
	E = aZ - aX
	if uint64(aY) <= uint64(E) {
		goto av
	}
	a0 = E
aw:
	if 0 < E {
		goto ax
	}
	a1 = E
ay:
	if uint64(aX) < uint64(aZ) {
		goto az
	}
	a2 = a1
aA:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = cg + a2
	aK = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aK == 0 {
		goto aB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+aK-1))))
	m.StepsLeft = b - 1
	bW = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	cl = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	X = cl + cm*1000000000
	w = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bV == 127 {
		goto aC
	}
	if w == 0 {
		goto aD
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(bX+w-1))))
	if 127 <= uint32(P) {
		aN = P
		goto l
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(c - -64 + P<<3)))
	if uint64(a3) <= uint64(X) {
		goto aE
	}
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bY)
	y = w
	F = a3
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(bZ+y))) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = F
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b1 + 1
aF:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aL != 0 {
		N = aL
		goto at
	}
m:
	m.G0 = e + 16
	goto a
au:
	m.StepsLeft = b - 1
	Fn3730(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto aF
av:
	a0 = aY
	goto aw
ax:
	a1 = int64(-9223372036854775807 - 1)
	goto ay
az:
	a2 = a0
	goto aA
aB:
	m.StepsLeft = b - 1
	bS = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	cj = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ck = *(*int64)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	y = bT
	F = cj + ck*1000000000
	goto e
aC:
	y = w
	F = X
	goto e
aD:
	aN = 127
	goto l
aE:
	y = w
	F = X
	goto e
}
func Fn3693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, d, v, w, x, y, z, A, B, e, f, C, g int32
	var D, h, E, F, G, i, H, I, j, k, l, n, o, p, q, J int32
	var K int32
	var L, r, N, O, P, Q, R, S, T, U, V int64
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 4 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	} else {
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	r = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = r&-256 + 286
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	O = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
	e = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 4 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = C << 2
		if g == 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			base.MemoryCopy(m, int32(4), D, g)
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(e))) = R
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = S
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	T = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = T&-256 + 286
	i = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = L
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u
	k = l1 + 20
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = V
	l = 4
	if d == l {
		n = l
	} else {
		n = d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if o != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = r
	p = l1 - -64
	q = c + 8
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(K)
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn3795(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, aX, d, aY, Y, Z, u, G, aZ, aa, a0, ab, ac, H, I, ad int32
	var J, v, ae, e, af, f, a1, ag, a2, ah, a3, a4, a5, a6, a7, a8 int32
	var ai, a9, ba, bb, aj, ak, o, w, al, bc, bd, am, an, be, bf, x int32
	var y, bg, ao, bh, bi, bj, ap, aq, ar, as, K, at, bk, p, z, r int32
	var L, s, bl, au, av, bm, bn, aw, ax, bo, bp, A, B, bq, ay, br int32
	var bs, bt, az, aA, aB, aC, N, bu, bv, O, C, k, l, aD, aE, aF int32
	var g, aG, h, bw, aH, bx, aI, by, bz, bA, bB, bC, bD, aJ, bE, bF int32
	var bG, aK, aL, t, P, bH, i, aM, j, bI, aN, bJ, aO, bK, bL, bM int32
	var bN, bO, bP, aP, bQ, bR, bS, aQ, aR, bT, c, bU, n, Q, aS, R int32
	var q, aT, bV, bW, aU, S, T, U, aV, bX, bY, bZ, b0, b1 int32
	var D, V, E, W, F, X int64
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+83)) = uint8(aW)
	d = aX & -2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aY&1 != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = 48
	if w&al == al {
		goto q
	}
	am = 1023
	an = int32(uint32(w)>>11) & am
	if an != am {
		p = w
		z = an
		r = o
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(bf+5))))
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if y == 0 {
		K = x
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = bg&15 - 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bh&8 != 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y+ao<<2)+44))
	ap = bj
s:
	aq = int32(uint32(ap) >> 8)
	if aq == 16777215 {
		K = x
		goto k
	}
	ar = aq + 1
	if uint32(x) < uint32(ar) {
		goto t
	}
	as = x
u:
	K = as
k:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	p = bk
	z = K
	r = at
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(L) {
		goto v
	}
	s = L
w:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = bl + L
	av = 48
	if p&av == av {
		goto x
	}
	aw = 1023
	ax = int32(uint32(p)>>11) & aw
	if ax != aw {
		O = p
		C = ax
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(bp+5))))
	B = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if B == 0 {
		N = A
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ay = bq&15 - 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if br&8 != 0 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B+ay<<2)+44))
	az = bt
z:
	aA = int32(uint32(az) >> 8)
	if aA == 16777215 {
		N = A
		goto m
	}
	aB = aA + 1
	if uint32(A) < uint32(aB) {
		goto A
	}
	aC = A
B:
	N = aC
m:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	O = bv
	C = N
l:
	if uint32(C) < uint32(au) {
		goto C
	}
	k = au
D:
	l = int32(uint32(O)>>6) & 31
	if uint32(l) <= uint32(s) {
		t = s
		goto n
	}
	if s == k {
		t = l
		goto n
	}
	if uint32(k) < uint32(l) {
		goto E
	}
	aD = l
F:
	aE = 3
	aF = s << (uint(aE) % 32)
	g = d + 16 + aF
	aG = aD<<(uint(aE)%32) - aF
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(E) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(E)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h&-1048576)+8)))
	if bw != 4 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH&1 != 0 {
		goto H
	}
	W = E & -4294967296
	if W != -502511173632 {
		goto I
	}
	m.StepsLeft = b - 1
	bF = Fn3791(m, l1, h)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(bF) | -502511173632
b:
	aK = 8
	aL = aG - aK
	if aL != 0 {
		g = g + aK
		aG = aL
		goto G
	}
	t = l
n:
	if base.B2i32(k == t)|base.B2i32(uint32(k) <= uint32(l)) != 0 {
		goto g
	}
	P = 3
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = bH + (t-l)<<(uint(P)%32)
	aM = k<<(uint(P)%32) - t<<(uint(P)%32)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(F) < 18446743571198377984 {
		goto c
	}
	j = base.I32_wrap_i64(F)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j&-1048576)+8)))
	if bI != 4 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN&1 != 0 {
		goto K
	}
	X = F & -4294967296
	if X != -502511173632 {
		goto L
	}
	m.StepsLeft = b - 1
	bR = Fn3791(m, l1, j)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bR) | -502511173632
d:
	aQ = 8
	aR = aM - aQ
	if aR != 0 {
		i = i + aQ
		aM = aR
		goto J
	}
g:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+83)))
	if bT == 1 {
		goto M
	}
N:
	m.StepsLeft = b
	return
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = Y - 16
	u = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = G + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = int32(uint32(a0) >> 21)
	ac = aa - ab
	if uint32(ac) <= uint32(aa) {
		goto O
	}
	H = 0
P:
	if uint32(u) < uint32(H) {
		goto Q
	}
	I = H
R:
	ad = G - ab
	if uint32(ad) <= uint32(G) {
		goto S
	}
	J = 0
T:
	if uint32(u) < uint32(J) {
		goto U
	}
	v = J
V:
	if I == v {
		goto g
	}
	ae = 3
	e = Y + v<<(uint(ae)%32)
	af = (I - v) << (uint(ae) % 32)
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(D) < 18446743571198377984 {
		goto e
	}
	f = base.I32_wrap_i64(D)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f&-1048576)+8)))
	if a1 != 4 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag&1 != 0 {
		goto X
	}
	V = D & -4294967296
	if V != -502511173632 {
		goto Y
	}
	m.StepsLeft = b - 1
	ba = Fn3791(m, l1, f)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ba) | -502511173632
f:
	aj = 8
	ak = af - aj
	if ak != 0 {
		e = e + aj
		af = ak
		goto W
	}
	goto g
O:
	H = ac
	goto P
Q:
	I = u
	goto R
S:
	J = ad
	goto T
U:
	v = u
	goto V
e:
	goto f
X:
	a2 = 0
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ah&-8) | D&-4294967296
	a3 = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if a3 == a2 {
		goto e
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+83)) = uint8(a4)
	goto f
Z:
	m.StepsLeft = b - 1
	bb = Fn3789(m, l1, f)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(bb) | -493921239040
	goto e
Y:
	if V == -489626271744 {
		m.StepsLeft = b - 1
		a9 = Fn3786(m, l1, f)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(a9) | -489626271744
		goto f
	}
	if V != -498216206336 {
		goto Z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 25377512 {
		goto aa
	}
	m.StepsLeft = b - 1
	a8 = Fn3784(m, l1, f)
	a = m.M
	b = m.StepsLeft
	ai = a8
ab:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ai) | -498216206336
	goto f
aa:
	m.StepsLeft = b - 1
	a7 = Fn3783(m, l1, f)
	a = m.M
	b = m.StepsLeft
	ai = a7
	goto ab
q:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc-12)))
	p = w
	z = bd
	r = o
	goto j
r:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(y+ao<<1)+36)))
	ap = bi
	goto s
t:
	as = ar
	goto u
v:
	s = z
	goto w
x:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm-12)))
	O = p
	C = bn
	goto l
y:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(B+ay<<1)+36)))
	az = bs
	goto z
A:
	aC = aB
	goto B
C:
	k = C
	goto D
E:
	aD = k
	goto F
a:
	goto b
H:
	bx = 0
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aI&-8) | E&-4294967296
	by = *(*int32)(unsafe.Add(a, uint32(aI&-1048576)))
	if by == bx {
		goto a
	}
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+83)) = uint8(bz)
	goto b
ac:
	m.StepsLeft = b - 1
	bG = Fn3789(m, l1, h)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(bG) | -493921239040
	goto a
I:
	if W == -489626271744 {
		m.StepsLeft = b - 1
		bE = Fn3786(m, l1, h)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(bE) | -489626271744
		goto b
	}
	if W != -498216206336 {
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aH)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB == 25377512 {
		goto ad
	}
	m.StepsLeft = b - 1
	bD = Fn3784(m, l1, h)
	a = m.M
	b = m.StepsLeft
	aJ = bD
ae:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aJ) | -498216206336
	goto b
ad:
	m.StepsLeft = b - 1
	bC = Fn3783(m, l1, h)
	a = m.M
	b = m.StepsLeft
	aJ = bC
	goto ae
c:
	goto d
K:
	bJ = 0
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aO&-8) | F&-4294967296
	bK = *(*int32)(unsafe.Add(a, uint32(aO&-1048576)))
	if bK == bJ {
		goto c
	}
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+83)) = uint8(bL)
	goto d
af:
	m.StepsLeft = b - 1
	bS = Fn3789(m, l1, j)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bS) | -493921239040
	goto c
L:
	if X == -489626271744 {
		m.StepsLeft = b - 1
		bQ = Fn3786(m, l1, j)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bQ) | -489626271744
		goto d
	}
	if X != -498216206336 {
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aN)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 25377512 {
		goto ag
	}
	m.StepsLeft = b - 1
	bP = Fn3784(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aP = bP
ah:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aP) | -498216206336
	goto d
ag:
	m.StepsLeft = b - 1
	bO = Fn3783(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aP = bO
	goto ah
M:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	R = d | bU&1
	if aS != R {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if uint32(n) < uint32(q) {
		goto ai
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	aU = bW + q
	if uint32(aU) < uint32(n) {
		goto h
	}
	S = n + Q
	T = aU
aj:
	if uint32(n) < uint32(q) {
		goto ak
	}
	U = q
al:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = U
	if uint32(S) < uint32(T) {
		goto am
	}
	aV = S
an:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = aV - U
ao:
	goto N
h:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	if bX != 1 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if bY != 0 {
		goto i
	}
	if aS != 0 {
		goto ap
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = R
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if uint32(b0) < uint32(b1) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, c+6864, 21)
	a = m.M
	b = m.StepsLeft
i:
	goto ao
ai:
	aT = n + Q
	if uint32(aT) < uint32(q) {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	S = aT
	T = bV + q
	goto aj
ak:
	U = n
	goto al
am:
	aV = T
	goto an
aq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	bZ = Fn1126(m, c+7024, c+7052)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto aq
	}
	goto o
	goto o
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, j, A, O, s, P, Q, f, R, k, g, S, T, t, U, B int32
	var V, h, C, W, X, D, Y, E, u, Z, aa, F, ab, G, l, ac int32
	var c, H, v, ad, ae, af, I, d, n, w, x, o, ag, ah, J, ai int32
	var aj, ak, al, am, K, y, an, ao, ap, i, aq, e, ar, p, q, as int32
	var at, au, r, av, aw, L, ax, ay, z int32
	var az, aA, aB, aC, aD, aE int64
	_ = U
	N = m.G0
	j = N - 16
	m.G0 = j
	m.StepsLeft = b - 1
	A = Fn656(m, j+4, l0)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if O != 1 {
		goto b
	}
	s = l1 + l2
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-12)))
	f = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R&176 == 32 {
		goto e
	}
	k = l1
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if S == 1 {
		goto g
	}
	t = j + 12
	m.StepsLeft = b - 1
	U = Fn805(m, t, f+28)
	a = m.M
	b = m.StepsLeft
	B = 25946928
	V = m.G0
	h = V - 16
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[42]))))
	if W != -1 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, _consts[43]))
	D = X - 1
	Y = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(D) < uint32((Y-E)>>2) {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn657(m, A)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 16
	m.StepsLeft = b
	return l0
e:
	k = s
	goto f
c:
	l = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	if g == l {
		i = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = k - l1
	if 0 < v {
		goto l
	}
m:
	I = s - l1
	if I < H {
		goto n
	}
	K = l
o:
	y = s - k
	if 0 < y {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	i = g
a:
	m.G0 = c + 16
	if i != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at-12)))
	r = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+24))
	L = av | 5 | base.B2i32(aw == 0)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	ax = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ax&L != 0 {
		goto r
	}
	goto b
g:
	T = *(*int32)(unsafe.Add(a, uint32(f)+76))
	G = T
	goto c
s:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	m.StepsLeft = b - 1
	F = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, u, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = F
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(ab)
	G = F
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.StepsLeft = b - 1
	Fn605(m, B, h+8, 186)
	a = m.M
	b = m.StepsLeft
	goto i
t:
	m.G0 = h + 16
	goto s
j:
	u = *(*int32)(unsafe.Add(a, uint32(E+D<<2)))
	if u != 0 {
		goto t
	}
	goto k
u:
	aq = m.G0
	e = aq + -64
	m.G0 = e
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(ar)
	az = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	if n == 0 {
		goto d
	}
	p = n
	q = 32
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(as)
	if uint32(p) < 16 {
		goto d
	}
	if 17 < uint32(q) {
		p = int32(uint32(p) >> 4)
		q = q - 1
		goto v
	}
d:
	m.StepsLeft = b - 1
	Fn10871(m, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, v)
	a = m.M
	b = m.StepsLeft
	if af != v {
		i = l
		goto a
	}
	goto m
n:
	d = H - I
	if 2147483639 <= uint32(d) {
		goto w
	}
	if 11 <= uint32(d) {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	x = c + 4
y:
	if d != 0 {
		goto z
	}
A:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+x))) = uint8(o)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if ah < o {
		goto B
	}
	J = c + 4
C:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, g, J, d)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if al < 0 {
		goto D
	}
E:
	if d != ak {
		i = o
		goto a
	}
	K = o
	goto o
x:
	n = d | 7 + 1
	m.StepsLeft = b - 1
	w = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n | -2147483648
	x = w
	goto y
z:
	base.MemoryFill(m, x, base.I32_extend8_s(G), d)
	goto A
B:
	J = ag
	goto C
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto E
p:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+48))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, g, k, y)
	a = m.M
	b = m.StepsLeft
	if ap != y {
		i = K
		goto a
	}
	goto q
r:
	ay = m.G0
	z = ay - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3917(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, d, c, p, bb, q, bc, F, bd, aa, ab, g, be, G, r, H int32
	var s, k, ac, ad, ae, af, ag, t, ah, bf, I, ai, aj, ak, bg, bh int32
	var al, am, bi, bj, bk, bl, an, J, u, ao, ap, l, aq, ar, as, at int32
	var e, au, av, aw, K, v, bm, w, bn, bo, x, L, N, O, bp, bq int32
	var P, i, br, bs, bt, ax, bu, ay, bv, bw, az, aA, aB, aC, aD, aE int32
	var bx, by, Q, bz, aF, aG, h, bA, R, y, S, z, n, aH, aI, aJ int32
	var aK, aL, A, aM, bB, T, aN, aO, aP, bC, bD, aQ, aR, bE, bF, aS int32
	var U, B, aT, aU, o, aV, aW, aX, aY, f, aZ, a0, a1, V, C, bG int32
	var D, bH, bI, E, W, X, Y, bJ, bK, Z, j, bL, bM, bN, a2, bO int32
	var a3, bP, bQ, a4, a5, a6, a7, a8, a9, bR, bS, bT int32
	var bU, bV int64
	ba = m.G0
	d = ba - 16
	m.G0 = d
	c = l0 + 32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p == bb {
		goto k
	}
	Q = p + 8
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bz-aF) < uint32(Q) {
		goto l
	}
	aQ = aF
	aR = p
m:
	bE = 16
	*(*uint8)(unsafe.Add(a, uint32(aR+aQ))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aS = bF + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	if l1 != 0 {
		goto n
	}
	U = l0 + 72
o:
	B = *(*int32)(unsafe.Add(a, uint32(U)))
	if B&1 != 0 {
		goto p
	}
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aS << (uint(a7) % 32)
	if uint32(B) < 4294967294 {
		goto q
	}
	a8 = 0
r:
	a9 = a8
s:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bR+bS+4))) = a9
t:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bT + 8
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = q
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	F = q + 8
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bd-aa) < uint32(F) {
		goto u
	}
	al = aa
	am = q
v:
	bi = 47
	*(*uint8)(unsafe.Add(a, uint32(am+al))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(bj+bk+2))) = uint16(bc)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = bl + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	if l1 != 0 {
		goto w
	}
	J = l0 + 72
x:
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	if u&1 != 0 {
		goto y
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = an << (uint(aC) % 32)
	if uint32(u) < 4294967294 {
		goto z
	}
	aD = 0
A:
	aE = aD
B:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bx+by+4))) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -1
	goto t
u:
	ab = 1024
	if uint32(F) < uint32(ab) {
		g = ab
		goto c
	}
	if uint32(F) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(q+7)) % 32)
		goto c
	}
	g = (q + 1048583) & -1048576
c:
	be = m.G0
	G = be - 32
	m.G0 = G
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = r - H
	if uint32(s) < uint32(g) {
		goto C
	}
	if uint32(s) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + H
a:
	m.G0 = G + 32
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = bg
	am = bh
	goto v
D:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = g - s
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) <= uint32(ac-r) {
		goto E
	}
	if g < 0 {
		goto D
	}
	ad = ac - H
	ae = ad << 1
	if uint32(g) < uint32(ae) {
		goto F
	}
	af = g
G:
	if 1073741823 <= uint32(ad) {
		goto H
	}
	ag = af
I:
	m.StepsLeft = b - 1
	t = Fn3894(m, G+12, ag, s, l0+48)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if k != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ah + k
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = bf + (I - ai)
	ak = ai - I
	if ak != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	bU = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bU
	goto a
E:
	if k != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + k
	goto a
N:
	base.MemoryFill(m, r, int32(0), k)
	goto O
F:
	af = ae
	goto G
H:
	ag = 2147483647
	goto I
J:
	base.MemoryFill(m, ah, int32(0), k)
	goto K
L:
	base.MemoryCopy(m, aj, I, ak)
	goto M
w:
	J = l1
	goto x
y:
	ao = int32(uint32(u) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = d + 8
	l = l0 + 56
	aq = d + 4
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ar == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(aq)))
	e = ar
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if at < au {
		goto Q
	}
	if at <= au {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw != 0 {
		e = aw
		goto d
	}
	K = e
	v = e + 4
e:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(bn) <= 23 {
		goto S
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = (0-L)&7 + L
	O = N + 24
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bp) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	if N != 0 {
		i = N
		goto T
	}
f:
	m.StepsLeft = b - 1
	bq = Fn2611(m, w, 24)
	a = m.M
	b = m.StepsLeft
	P = bq
U:
	if P == 0 {
		goto V
	}
	i = P
T:
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)))
	if ax != 0 {
		goto W
	}
	ay = i
X:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bv, ay)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bw + az
	aA = i
	aB = az
Y:
	*(*uint8)(unsafe.Add(a, uint32(ap)+4)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(ap))) = aA
	aE = ao
	goto B
V:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	as = l0 + 60
	K = as
	v = as
	goto e
Q:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av != 0 {
		e = av
		goto d
	}
	K = e
	v = e
	goto e
R:
	aA = e
	aB = 0
	goto Y
S:
	m.StepsLeft = b - 1
	bo = Fn2612(m, w, 24)
	a = m.M
	b = m.StepsLeft
	P = bo
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = bu
	goto X
z:
	aD = int32(uint32(u) >> (uint(aC) % 32))
	goto A
l:
	aG = 1024
	if uint32(Q) < uint32(aG) {
		h = aG
		goto g
	}
	if uint32(Q) <= 1048576 {
		h = int32(1) << (uint(0-base.I32_clz(p+7)) % 32)
		goto g
	}
	h = (p + 1048583) & -1048576
g:
	bA = m.G0
	R = bA - 32
	m.G0 = R
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = y - S
	if uint32(z) < uint32(h) {
		goto Z
	}
	if uint32(z) <= uint32(h) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + S
b:
	m.G0 = R + 32
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aQ = bC
	aR = bD
	goto m
aa:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	n = h - z
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(n) <= uint32(aH-y) {
		goto ab
	}
	if h < 0 {
		goto aa
	}
	aI = aH - S
	aJ = aI << 1
	if uint32(h) < uint32(aJ) {
		goto ac
	}
	aK = h
ad:
	if 1073741823 <= uint32(aI) {
		goto ae
	}
	aL = aK
af:
	m.StepsLeft = b - 1
	A = Fn3894(m, R+12, aL, z, l0+48)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if n != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aM + n
	bB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = bB + (T - aN)
	aP = aN - T
	if aP != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	bV = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bV
	goto b
ab:
	if n != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + n
	goto b
ak:
	base.MemoryFill(m, y, int32(0), n)
	goto al
ac:
	aK = aJ
	goto ad
ae:
	aL = 2147483647
	goto af
ag:
	base.MemoryFill(m, aM, int32(0), n)
	goto ah
ai:
	base.MemoryCopy(m, aO, T, aP)
	goto aj
n:
	U = l1
	goto o
p:
	aT = int32(uint32(B) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	aU = d + 8
	o = l0 + 56
	aV = d + 4
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aW == 0 {
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aV)))
	f = aW
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aY < aZ {
		goto an
	}
	if aY <= aZ {
		goto ao
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a1 != 0 {
		f = a1
		goto h
	}
	V = f
	C = f + 4
i:
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	D = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(bH) <= 23 {
		goto ap
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+4))
	X = (0-W)&7 + W
	Y = X + 24
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(bJ) < uint32(Y))|base.B2i32(uint32(Y) < uint32(W)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Y
	if X != 0 {
		j = X
		goto aq
	}
j:
	m.StepsLeft = b - 1
	bK = Fn2611(m, D, 24)
	a = m.M
	b = m.StepsLeft
	Z = bK
ar:
	if Z == 0 {
		goto as
	}
	j = Z
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if a2 != 0 {
		goto at
	}
	a3 = j
au:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bP, a3)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bQ + a4
	a5 = j
	a6 = a4
av:
	*(*uint8)(unsafe.Add(a, uint32(aU)+4)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(aU))) = a5
	a9 = aT
	goto s
as:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aX = l0 + 60
	V = aX
	C = aX
	goto i
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a0 != 0 {
		f = a0
		goto h
	}
	V = f
	C = f
	goto i
ao:
	a5 = f
	a6 = 0
	goto av
ap:
	m.StepsLeft = b - 1
	bI = Fn2612(m, D, 24)
	a = m.M
	b = m.StepsLeft
	Z = bI
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	a3 = bO
	goto au
q:
	a8 = int32(uint32(B) >> (uint(a7) % 32))
	goto r
}
func Fn3977(m *base.Module, l0 int32, l1 int32) {
	j := m.StepsLeft
	a := m.M
	var A, n, b, B, c, o, r, C, D, g, s, E, k, F, G, w int32
	var d, H, I, h, t, p, J, K, x, y, e, u, L, l, N, O int32
	var z, f, P, Q, i, v, q, R int32
	A = base.B2i32(l0 == l1)
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(A)
	if l0 == l1 {
		goto a
	}
	n = l1
c:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == b {
		goto d
	}
	if o == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if K != 0 {
		goto b
	}
	x = o
e:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(l0 == c))
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(y)
	if c != l0 {
		n = c
		goto c
	}
a:
	m.StepsLeft = j
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != n {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto h
	}
	l = c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = e
	f = O
l:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(P)
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(Q)
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	if v != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if R == f {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	goto a
b:
	goto f
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto q
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if C == 0 {
		x = r
		goto e
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == n {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if s != 0 {
		goto s
	}
	k = c
t:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == b {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = g
	d = G
w:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(H)
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(I)
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto x
	}
y:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J == d {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = j
	return
r:
	w = b
	d = c
	goto w
s:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = E
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	goto A
g:
	z = b
	f = c
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = L
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	goto p
}
func Fn4050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, i, j, g, k, v, w, x, y, z, l, A, B, C, D, E int32
	var c, n, F, o, p, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, h, V, W, q, e, f, d, X, Y, Z, aa, r, ab int32
	var ac, ad, ae, af, ag, s, ah, ai, aj, ak, t int32
	_, _ = x, y
	u = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if u == 1 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(l&3 != 2)|l&4 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if D == 0 {
		goto e
	}
a:
	m.StepsLeft = b - 1
	E = Fn3985(m, l2, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return E
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = *(*int32)(unsafe.Add(a, uint32(i)+20))
	k = 13
	m.StepsLeft = b - 1
	v = Fn3887(m, g, 8628560, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn3887(m, v, 8520451, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn3887(m, w, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn3986(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
f:
	m.StepsLeft = b - 1
	y = Fn3887(m, g, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, j, l2)
	a = m.M
	b = m.StepsLeft
	goto g
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	n = Fn3991(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	switch n {
	case 0:
		t = n
		goto h
	default:
	case 2:
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = F + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p&o != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32))(m, c, L, N, O)
	a = m.M
	b = m.StepsLeft
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if R == 1 {
		goto l
	}
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if T&144 == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if U != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	W = m.G0
	q = 16
	e = W - q
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -2
	f = e + 8
	d = 1
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+204))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, h, f, d, d, h)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32, int32, int32))(m, c, 56320, 57343, f)
	a = m.M
	b = m.StepsLeft
	r = h - d
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+204))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, r, f, d, d, r)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, c, 55296, 56319, V)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+28))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + q
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, s, l1, l2)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ak - 1
	t = aj
h:
	m.StepsLeft = b
	return t
i:
	m.StepsLeft = b
	return 1
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+64))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, G, H, base.B2i32(p&144 != 0), I)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = S&-4 | 2
	goto m
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, e, c, n, o, aq, bf, ar, bg, f, u, as, at, au, av, N int32
	var A, v, O, P, aw, ax, ay, az, j, B, C, bh, bi, bj, aA, aB int32
	var aC, bk, d, aD, bl, g, p, q, w, aE, aF, x, Q, aG, aH, R int32
	var aI, aJ, aK, aL, S, T, aM, aN, aO, U, D, bm, bn, aP, h, E int32
	var V, aQ, aR, W, X, Y, F, aS, Z, aa, r, k, s, t, y, aT int32
	var aU, z, ab, aV, aW, ac, aX, aY, aZ, a0, ad, ae, a1, a2, a3, G int32
	var af, bo, a4, a5, ag, bp, ah, a6, a7, ai, bq, a8, i, H, aj, a9 int32
	var ba, ak, al, am, I, bb, an, ao, l, br, bs, J, bt, bc, bu, bv int32
	var bd, K, L, bw, bx int32
	var ap int64
	_, _ = br, bw
	be = m.G0
	e = be - 160
	m.G0 = e
	if l1 == 28672 {
		goto r
	}
	c = l1
s:
	if c < 0 {
		goto d
	}
	if uint32(c) < 76 {
		n = 0
		o = 4
		goto e
	}
	if uint32(c) < 4096 {
		goto d
	}
	if uint32(c) < 4123 {
		goto t
	}
	if uint32(c) < 8192 {
		goto d
	}
	if c == 8192 {
		goto u
	}
	if uint32(c) < 12288 {
		goto d
	}
	if c == 12288 {
		goto v
	}
	if uint32(c) < 16384 {
		goto d
	}
	if uint32(c) < 16398 {
		goto w
	}
	if c&2147483646 != 28672 {
		goto d
	}
	n = -28672
	o = 252
e:
	aq = *(*int32)(unsafe.Add(a, uint32((n+c)<<3+o<<2)+uint32(_consts[53])))
	if aq == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[53])))
	ar = 0
	bg = m.G0
	f = bg - 16
	m.G0 = f
	u = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	as = bf + 25550928
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	if l2 == ar {
		d = u
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if at == 0 {
		d = u
		goto c
	}
	au = at
	av = l2
	N = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = au
	v = av + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((A-65)&255) < 26 {
		goto z
	}
	O = A
A:
	P = O & 255
	switch P - 32 {
	case 0, 13:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto B
	default:
	}
	if P == 95 {
		goto k
	}
B:
	if 4 < uint32((O-9)&255) {
		goto C
	}
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		A = aw
		v = v + 1
		goto y
	}
	az = N
D:
	if az < 2 {
		d = u
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(uint32(B) >> 1)
	if uint32(B) <= 161 {
		goto E
	}
	if uint32(B) <= 215 {
		goto F
	}
	if uint32(B) <= 251 {
		goto G
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if C == 126 {
		goto H
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	d = bk | (aB<<16 | aC<<24 | aA<<8)
c:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD != 25542640 {
		goto I
	}
J:
	m.G0 = f + 16
	if d != -1 {
		goto K
	}
d:
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bl)
l:
	m.G0 = e + 160
	m.StepsLeft = b
	return
K:
	g = 0
	if c < g {
		h = g
		goto a
	}
	if uint32(c) < 76 {
		p = g
		q = 4
		goto f
	}
	if uint32(c) < 4096 {
		h = g
		goto a
	}
	if uint32(c) < 4123 {
		goto L
	}
	if uint32(c) < 8192 {
		h = g
		goto a
	}
	if c == 8192 {
		goto M
	}
	if uint32(c) < 12288 {
		h = g
		goto a
	}
	if c == 12288 {
		goto N
	}
	if uint32(c) < 16384 {
		h = g
		goto a
	}
	if uint32(c) < 16398 {
		goto O
	}
	if c&2147483646 != 28672 {
		h = g
		goto a
	}
	p = -28672
	q = 252
f:
	w = *(*int32)(unsafe.Add(a, uint32(q<<2+(c+p)<<3)+uint32(_consts[53])))
	if w == 0 {
		goto g
	}
	aE = 2
	aF = w + aE
	x = *(*int32)(unsafe.Add(a, uint32(w<<(uint(aE)%32))+uint32(_consts[54])))
	if x <= 15 {
		goto P
	}
	S = aF
	T = w<<2 + 25544888
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if d < aM {
		goto g
	}
	if d == aM {
		goto R
	}
	aN = S + 1
	if aN < w+x-14 {
		S = aN
		T = T + 4
		goto Q
	}
g:
	E = 0
S:
	if E != 0 {
		goto T
	}
U:
	r = 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	if c < k {
		i = k
		goto b
	}
	if uint32(c) < 76 {
		s = k
		t = 4
		goto h
	}
	if uint32(c) < 4096 {
		i = k
		goto b
	}
	if uint32(c) < 4123 {
		goto W
	}
	if uint32(c) < 8192 {
		i = k
		goto b
	}
	if c == 8192 {
		goto X
	}
	if uint32(c) < 12288 {
		i = k
		goto b
	}
	if c == 12288 {
		goto Y
	}
	if uint32(c) < 16384 {
		i = k
		goto b
	}
	if uint32(c) < 16398 {
		goto Z
	}
	if c&2147483646 != 28672 {
		i = k
		goto b
	}
	s = -28672
	t = 252
h:
	y = *(*int32)(unsafe.Add(a, uint32(t<<2+(c+s)<<3)+uint32(_consts[53])))
	if y == 0 {
		goto i
	}
	aT = 2
	aU = y + aT
	z = *(*int32)(unsafe.Add(a, uint32(y<<(uint(aT)%32))+uint32(_consts[54])))
	if z <= 15 {
		goto aa
	}
	ad = aU
	ae = y<<2 + 25544888
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d < a1 {
		goto i
	}
	if d == a1 {
		goto ac
	}
	a2 = ad + 1
	if a2 < y+z-14 {
		ad = a2
		ae = ae + 4
		goto ab
	}
i:
	H = 0
ad:
	if H == 0 {
		goto ae
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(aj == 0)|base.B2i32(aj != a9) != 0 {
		an = aj
		ao = a9
		goto m
	}
	ba = 1
	ak = l2 + ba
	al = H + ba
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if I == 0 {
		an = I
		ao = am
		goto m
	}
	bb = 1
	if I == am {
		ak = ak + bb
		al = al + bb
		goto af
	}
	an = I
	ao = am
m:
	if an-ao != 0 {
		r = r + 1
		goto V
	}
ag:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = l
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = ap
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 56
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = ap
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = ap
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 4785074604081152
	m.StepsLeft = b - 1
	br = Fn8732(m, e+4, l1, d, e+156)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if l < bs {
		K = l
		L = l
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bt == 1 {
		goto ah
	}
	if J != 0 {
		goto n
	}
	bd = 0
ai:
	K = bd
	L = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	m.StepsLeft = b - 1
	bw = Fn8674(m, e+4)
	a = m.M
	b = m.StepsLeft
	goto l
r:
	c = 4106
	goto s
t:
	n = -4096
	o = 158
	goto e
u:
	n = -8192
	o = 214
	goto e
v:
	n = -12288
	o = 218
	goto e
w:
	n = -16384
	o = 222
	goto e
C:
	if N&1 == 0 {
		d = u
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn8531(m, f, P)
	a = m.M
	b = m.StepsLeft
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ay != 0 {
		au = ay
		av = v
		N = ax
		goto x
	}
	az = ax
	goto D
z:
	O = A | 32
	goto A
E:
	d = C - 16
	goto c
F:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	d = bh | C<<8 - 20736
	goto c
G:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	d = bi | (C<<16 | bj<<8) - 7077888
	goto c
H:
	d = aB<<8 | aC<<16 | aA
	goto c
I:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto J
ae:
	bx = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bx)
	goto l
a:
	E = h
	goto S
L:
	p = -4096
	q = 158
	goto f
M:
	p = -8192
	q = 214
	goto f
N:
	p = -12288
	q = 218
	goto f
O:
	p = -16384
	q = 222
	goto f
o:
	U = 0
	D = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[53])))
	if base.B2i32(D == U)|0 != 0 {
		h = U
		goto a
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(D)+uint32(_consts[55]))))
	if bm <= g {
		h = U
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[56]))))
	if bn != 0 {
		goto aj
	}
	aP = 0
ak:
	h = aP
	goto a
P:
	if x <= 0 {
		goto g
	}
	Q = aF
	aG = x + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = Q << 2
	R = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[53])))
	if d < R {
		goto g
	}
	aI = Q + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[54])))
	if d < aJ {
		aO = aI + d - R
		goto o
	}
	aK = 1
	aL = aG - aK
	if aK < aL {
		Q = aI - R + aJ
		aG = aL
		goto al
	}
	goto g
R:
	aO = S + x - 16
	goto o
aj:
	aP = D + 25567233
	goto ak
T:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(V == 0)|base.B2i32(V != aQ) != 0 {
		Z = V
		aa = aQ
		goto p
	}
	aR = 1
	W = l2 + aR
	X = E + aR
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if F == 0 {
		Z = F
		aa = Y
		goto p
	}
	aS = 1
	if F == Y {
		W = W + aS
		X = X + aS
		goto am
	}
	Z = F
	aa = Y
p:
	if Z-aa == 0 {
		goto ag
	}
	goto U
b:
	H = i
	goto ad
W:
	s = -4096
	t = 158
	goto h
X:
	s = -8192
	t = 214
	goto h
Y:
	s = -12288
	t = 218
	goto h
Z:
	s = -16384
	t = 222
	goto h
q:
	G = 0
	af = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[53])))
	if base.B2i32(af == G)|base.B2i32(r < G) != 0 {
		i = G
		goto b
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(af)+uint32(_consts[55]))))
	if bo <= r {
		i = G
		goto b
	}
	a4 = af + 25567233
	if r != 0 {
		goto an
	}
	ai = a4
ao:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bq != 0 {
		goto ap
	}
	a8 = 0
aq:
	i = a8
	goto b
aa:
	if z <= 0 {
		goto i
	}
	ab = aU
	aV = z + 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = ab << 2
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[53])))
	if d < ac {
		goto i
	}
	aX = ab + 2
	aY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[54])))
	if d < aY {
		a3 = aX + d - ac
		goto q
	}
	aZ = 1
	a0 = aV - aZ
	if aZ < a0 {
		ab = aX - ac + aY
		aV = a0
		goto ar
	}
	goto i
ac:
	a3 = ad + z - 16
	goto q
an:
	a5 = r + 1
	ag = a4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bp = Fn1018(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a6 = bp + ag + ah
	a7 = a5 - ah
	if uint32(ah) < uint32(a7) {
		a5 = a7
		ag = a6
		goto as
	}
	ai = a6
	goto ao
ap:
	a8 = ai
	goto aq
n:
	bv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bd = base.B2i32(bv != 0)
	goto ai
at:
	bc = 0
	bu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bu == bc {
		K = l
		L = bc
		goto j
	}
	goto n
ah:
	if J != 0 {
		goto at
	}
	K = l
	L = 0
	goto j
}
func Fn4301(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, g, u, S, au, j, av, aw, k, v, w, x, ax, ay, y, z int32
	var az, aA, A, aB, l, aC, aD, n, B, C, D, aE, aF, E, c, T int32
	var o, F, h, U, aG, aH, aI, V, W, X, p, Y, Z, aa, aJ, ab int32
	var ac, ad, i, aK, aL, G, ae, aM, aN, aO, af, aP, H, ag, ah, ai int32
	var aQ, aR, aS, q, aT, aU, r, I, J, K, aV, aW, L, d, aX, aj int32
	var N, ak, aY, s, aZ, a0, al, am, O, an, a1, a2, ao, ap, P, aq int32
	var ar, a3, t, a4, e, Q, a5, a6, f, R, a7 int32
	var as int64
	at = m.G0
	g = at - 16
	m.G0 = g
	m.StepsLeft = b - 1
	Fn4274(m, l0)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	switch S {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(aC) <= 11 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = (0-B)&7 + B
	D = C + 12
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aE) < uint32(D))|base.B2i32(uint32(D) < uint32(B)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	if C != 0 {
		c = C
		goto j
	}
b:
	m.StepsLeft = b - 1
	aF = Fn2611(m, l, 12)
	a = m.M
	b = m.StepsLeft
	E = aF
k:
	if E == 0 {
		goto l
	}
	c = E
j:
	T = *(*int32)(unsafe.Add(a, uint32(g+4)))
	as = *(*int64)(unsafe.Add(a, uint32(g+8)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	F = base.I32_wrap_i64(int64(uint64(as) >> 32))
	h = F & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h == o {
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn3989(m, T, h)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = aH
	W = aG
	X = aI
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	p = h + X
	if V < p {
		goto o
	}
p:
	if h == 0 {
		goto c
	}
	ab = base.I32_wrap_i64(as)
	ac = 0
	if h != 1 {
		goto q
	}
	ag = ac
r:
	ah = 2
	ai = ag << (uint(ah) % 32)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(ai+ab)))
	*(*int32)(unsafe.Add(a, uint32(ai+(aQ+aR<<(uint(ah)%32))))) = aS
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aT) <= 15 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	J = (0-I)&7 + I
	K = J + 16
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aV) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = K
	if J != 0 {
		d = J
		goto t
	}
d:
	m.StepsLeft = b - 1
	aW = Fn2611(m, q, 16)
	a = m.M
	b = m.StepsLeft
	L = aW
u:
	if L == 0 {
		goto v
	}
	d = L
t:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 25408528
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX <= 0 {
		t = d
		goto a
	}
	aj = 0
	N = aj
	ak = aj
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(aY+N)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	m.StepsLeft = b - 1
	al = m.T0[a0].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = al + am
	if base.B2i32(al < 0)^base.B2i32(O < am) != 0 {
		goto x
	}
	an = O
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	m.StepsLeft = b - 1
	ao = m.T0[a2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = ao + ap
	if base.B2i32(ao < 0)^base.B2i32(P < ap) != 0 {
		goto z
	}
	aq = P
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	ar = ak + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < a3 {
		N = N + 4
		ak = ar
		goto w
	}
	t = d
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
v:
	a6 = m.G0
	f = a6 - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8402548
	R = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, R, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, a7, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = R
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a4 = m.G0
	e = a4 - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8402548
	Q = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, Q, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	a5 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, a5, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	t = aA
	goto a
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(av) <= 3 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = (0-v)&7 + v
	x = w + 4
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(ax) < uint32(x))|base.B2i32(uint32(x) < uint32(v)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	if w != 0 {
		z = w
		goto D
	}
e:
	m.StepsLeft = b - 1
	ay = Fn2611(m, j, 4)
	a = m.M
	b = m.StepsLeft
	y = ay
E:
	if y == 0 {
		goto B
	}
	z = y
D:
	*(*int32)(unsafe.Add(a, uint32(z))) = 25410496
	t = z
	goto a
C:
	m.StepsLeft = b - 1
	aw = Fn2612(m, j, 4)
	a = m.M
	b = m.StepsLeft
	y = aw
	goto E
l:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	aD = Fn2612(m, l, 12)
	a = m.M
	b = m.StepsLeft
	E = aD
	goto k
m:
	U = 0
	V = o
	W = U
	X = U
	goto n
o:
	m.StepsLeft = b - 1
	Y = Fn3989(m, T, p)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z <= 0 {
		goto f
	}
	aa = Z << 2
	if aa == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, Y, aJ, aa)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	goto p
q:
	ad = ac
	i = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 2
	ae = i + ab
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(aK+aL<<(uint(G)%32)+i))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = 4
	aP = *(*int32)(unsafe.Add(a, uint32(ae+af)))
	*(*int32)(unsafe.Add(a, uint32(aN+aO<<(uint(G)%32)+i+af))) = aP
	H = ad + G
	if F&1073741822 != H {
		ad = H
		i = i + 8
		goto F
	}
	if F&1 == 0 {
		goto c
	}
	ag = H
	goto r
s:
	m.StepsLeft = b - 1
	aU = Fn2612(m, q, 16)
	a = m.M
	b = m.StepsLeft
	L = aU
	goto u
x:
	an = O>>31 ^ -2147483648
	goto y
z:
	aq = P>>31 ^ -2147483648
	goto A
}
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, r, A, B, ag, ah, ai, C, aj, ak, al, D, am, an, s int32
	var ao, ap, aq, E, ar, as, at, au, av, aw, F, e, ax, G, f, g int32
	var c, ay, h, p, az, H, t, I, aA, J, K, aB, L, u, N, aC int32
	var O, P, v, aD, k, aE, aF, Q, R, aG, aH, S, T, i, U, d int32
	var q, V, aI, aJ, aK, W, aL, aM, aN, X, aO, aP, w, aQ, aR, aS int32
	var Y, aT, aU, aV, aW, aX, Z, aY, aZ, a0, aa, a1, a2, a3, ab, a4 int32
	var a5, x, a6, a7, a8, ac, a9, ba, bb, bc, bd, ad, y, ae, l int32
	var j, af, be int64
	var n float64
	o = 0
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	af = j & -4294967296
	if uint64(j) <= 18446743536838639615 {
		goto d
	}
	if af != -489626271744 {
		l = o
		goto c
	}
	e = base.I32_wrap_i64(j)
	ax = m.G0
	G = 16
	f = ax - G
	m.G0 = f
	g = -1
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c&G == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	if c&8 != 0 {
		goto e
	}
	if c&2048 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(v-11) < 4294967286 {
		d = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c&64 != 0 {
		goto g
	}
	k = aD
h:
	if c&1024 != 0 {
		goto i
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if 10 <= uint32((aG-48)&65535) {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn5966(m, k, v, f+12)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		d = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if S < 0 {
		goto j
	}
	T = S
k:
	d = T
a:
	m.G0 = f + 16
	if d < 0 {
		l = o
		goto c
	}
	q = l0 + 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if V == aI {
		goto l
	}
	W = V
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(W+aL))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = aN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	w = X
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aQ == w {
		goto o
	}
	Y = w
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+aT))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + 1
q:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aX + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z == aY {
		goto r
	}
	aa = Z
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = 65
	*(*uint8)(unsafe.Add(a, uint32(aa+a1))) = uint8(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab
	x = ab
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a6 == x {
		goto u
	}
	ac = x
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+a9))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bb + 1
w:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bd + ad
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y + ad
	m.StepsLeft = b - 1
	Fn4706(m, l0, y)
	a = m.M
	b = m.StepsLeft
	ae = y
x:
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(ae)
	l = 1
c:
	m.StepsLeft = b
	return l
d:
	if af == -541165879296 {
		goto y
	}
	n = base.F64_reinterpret_i64(j)
	z = 0
	if base.B2i32(base.F64_ge(n, float64(-2.147483648e+09)) == z)|base.B2i32(9218868437227405311 < uint64(j&9223372036854775807))|(base.B2i32(base.F64_le(n, float64(2.147483647e+09)) == z)|base.F64_ne(n, base.F64_trunc(n))) != 0 {
		l = o
		goto c
	}
	r = base.I32_trunc_sat_f64_s(n)
z:
	if r < 0 {
		l = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	if be&-4294967296 == -541165879296 {
		goto A
	}
	m.StepsLeft = b - 1
	aw = Fn4795(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	F = aw
B:
	ae = F
	goto x
y:
	r = base.I32_wrap_i64(j)
	goto z
A:
	A = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == ag {
		goto C
	}
	C = B
D:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = 11
	*(*uint8)(unsafe.Add(a, uint32(C+aj))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = al + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	s = D
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ao == s {
		goto F
	}
	E = s
G:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(E+ar))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at + 1
H:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = av + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	F = l2
	goto B
I:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = an
	goto E
C:
	m.StepsLeft = b - 1
	ah = Fn1773(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = ai
	goto D
J:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	goto H
F:
	m.StepsLeft = b - 1
	ap = Fn1773(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = aq
	goto G
b:
	if i < 0 {
		goto K
	}
	U = i
L:
	d = U
	goto a
e:
	if c&512 == 0 {
		d = g
		goto a
	}
	if c&2048 != 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c&64 != 0 {
		goto N
	}
	h = ay
O:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c&1024 != 0 {
		goto P
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	L = (aB + 208) & 255
	if uint32(p) < 2 {
		i = L
		goto b
	}
	u = h + 2
	N = L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	O = N*10 + (aC+208)&255
	P = u + 2
	if uint32(P) < uint32(h+p<<1) {
		u = P
		N = O
		goto Q
	}
	i = O
	goto b
M:
	i = int32(uint32(c) >> 16)
	goto b
N:
	h = e + 8
	goto O
P:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = (az - 48) & 255
	if uint32(p) < 2 {
		i = H
		goto b
	}
	t = h + 1
	I = H
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	J = I*10 + (aA-48)&255
	K = t + 1
	if uint32(K) < uint32(p+h) {
		t = K
		I = J
		goto R
	}
	i = J
	goto b
f:
	i = int32(uint32(c) >> 16)
	goto b
g:
	k = e + 8
	goto h
i:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((aE-48)&255) {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn5965(m, k, v, f+12)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		d = g
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q < 0 {
		goto S
	}
	R = Q
T:
	d = R
	goto a
S:
	R = -1
	goto T
j:
	T = -1
	goto k
K:
	U = -1
	goto L
U:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = aP
	goto n
l:
	m.StepsLeft = b - 1
	aJ = Fn11088(m, q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = aK
	goto m
V:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aW)
	goto q
o:
	m.StepsLeft = b - 1
	aR = Fn11088(m, q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto V
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = aS
	goto p
W:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = a5
	goto t
r:
	m.StepsLeft = b - 1
	aZ = Fn11088(m, q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = a0
	goto s
X:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bc)
	goto w
u:
	m.StepsLeft = b - 1
	a7 = Fn11088(m, q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto X
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = a8
	goto v
}
func Fn4854(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, S, i, T, r, s, U, V, l, W, X, n, Y, t, Z, aa int32
	var o, g, e, ab, ac, u, v, w, x, y, d, z, A, ad, ae, af int32
	var ag, B, ah, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at int32
	var p, D, E, F, G, au, av, aw, ax, ay, H, I, J, K, c int32
	var L, N, O, P, Q, h, q, az, k, R int64
	var j float64
	b = 0
	S = m.G0
	i = S - 16
	m.G0 = i
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if T == b {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if Y != 3 {
		c = b
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(n)))
	if P&-4294967296 != -498216206336 {
		c = b
		goto a
	}
	t = base.I32_wrap_i64(P)
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(uint32(o) < 25493792)|base.B2i32(25494656 <= uint32(o)) != 0 {
		c = b
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if 18446743536838639615 < uint64(Q) {
		c = b
		goto a
	}
	h = Q
	g = o
	e = t
f:
	ab = base.B2i32(uint32(g) < 25494368)
	ac = base.B2i32(uint32(g) < 25494080)
	if ab&base.B2i32(ac == 0) != 0 {
		c = b
		goto a
	}
	if uint32(g) < 25494368 {
		goto g
	}
	u = 25494368
h:
	if uint32(g) < 25494080 {
		goto i
	}
	v = u
j:
	w = base.I32_div_s(g-v, int32(24))
	if uint32(w) <= 14 {
		goto k
	}
l:
	if 18446743532543672320 <= uint64(h) {
		goto m
	}
	if 18446743528248705023 < uint64(h) {
		c = b
		goto a
	}
	j = base.F64_reinterpret_i64(h)
	y = 0
	if base.B2i32(base.F64_ge(j, float64(-9.223372036854776e+18)) == y)|base.B2i32(9218868437227405311 < uint64(h&9223372036854775807))|(base.B2i32(base.F64_le(j, float64(9.223372036854775e+18)) == y)|base.F64_ne(j, base.F64_trunc(j))) != 0 {
		c = b
		goto a
	}
	q = base.I64_trunc_sat_f64_s(j)
n:
	if q < 0 {
		c = b
		goto a
	}
	d = i + 8
	z = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if z != 0 {
		goto o
	}
	m.StepsLeft = f - 1
	ae = Fn5319(m, e)
	a = m.M
	f = m.StepsLeft
	if ae != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af-16))))
	if ag&8 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 25489056 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if ak == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(B+16)))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	an = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = f - 1
	ao = Fn5317(m, e)
	a = m.M
	f = m.StepsLeft
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(C)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(C)
	aq = base.I32_div_u_s(am-an, ao)
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if ar == 0 {
		c = b
		goto a
	}
	az = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if uint64(az) <= uint64(q) {
		c = b
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	p = *(*int32)(unsafe.Add(a, uint32(at)))
	D = 25494368
	if uint32(p) < uint32(D) {
		goto q
	}
	E = D
r:
	if uint32(p) < 25494080 {
		goto s
	}
	F = E
t:
	G = base.I32_div_s(p-F, int32(24))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if au == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = ay
v:
	k = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if 14 < uint32(G) {
		goto d
	}
	I = int32(1) << (uint(G) % 32)
	if I&27135 == 0 {
		goto w
	}
	if base.B2i32(k&-17179869184 == -532575944704)|base.B2i32(uint64(k) < 18446743536838639616) != 0 {
		goto x
	}
	R = k & -4294967296
	J = base.B2i32(R == -515396075520) | base.B2i32(R == -489626271744)
y:
	K = J
z:
	c = K
a:
	m.G0 = i + 16
	m.StepsLeft = f
	return c
A:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if base.I32_wrap_i64(L) != 3 {
		c = b
		goto a
	}
	r = base.I32_wrap_i64(int64(uint64(L) >> 32))
	N = *(*int64)(unsafe.Add(a, uint32(r)))
	if N&-4294967296 != -498216206336 {
		c = b
		goto a
	}
	s = base.I32_wrap_i64(N)
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		c = b
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if uint64(O) < 18446743536838639616 {
		h = O
		g = l
		e = s
		goto f
	}
	c = b
	goto a
g:
	u = 25494080
	goto h
i:
	v = 25493792
	goto j
k:
	x = int32(1) << (uint(w) % 32)
	if x&2496 != 0 {
		c = b
		goto a
	}
	if x&28672 != 0 {
		goto A
	}
	goto l
m:
	q = base.I64_extend32_s(h)
	goto n
o:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(A)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(A)
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	goto c
q:
	E = 25494080
	goto r
s:
	F = 25493792
	goto t
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = av
	goto v
d:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if I&1536 == 0 {
		goto d
	}
	K = base.B2i32(k&-4294967296 == -493921239040)
	goto z
x:
	J = 1
	goto y
}
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var L uint32
	e := m.StepsLeft
	a := m.M
	var r, N, s, t, O, b, P, u, v, w, x, y, z, A, B, j int32
	var C, k, f, D, c, E, Q, R, S, T, U, g, l, n, V, W int32
	var X, o, Y, Z, h, aa, ab, F, ac, p, G, ad, ae, af, d, ag int32
	var H, ah, ai, i, aj, ak, I, al, q, am, an, ao, ap, J, K int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if r != 0 {
		goto d
	}
	s = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	t = l2 - s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	O = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	b = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	u = P + b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	w = int32(uint32(v)>>4) & 3
	if w != 0 {
		goto f
	}
	x = b
g:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 2
	A = int32(uint32(v)>>(uint(z)%32)) & 3
	if A != 0 {
		goto h
	}
	B = b
i:
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	C = b + j
	if C != 0 {
		goto j
	}
	k = 4
k:
	if k != 0 {
		goto l
	}
	f = 4
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	D = y - j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + D
	if y == j {
		goto a
	}
	c = f + 16
	E = D
n:
	L++
	if L&2047 == 0 {
		base.SpinRelax()
	}
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c-4)))
	R = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if uint32(t-R) < uint32(Q) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	J = 16
	K = E - J
	if K != 0 {
		c = c + J
		E = K
		goto n
	}
a:
	m.StepsLeft = e
	return l0
d:
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = N + 33
	goto e
f:
	x = u - w<<2
	goto g
h:
	B = u - A<<(uint(z)%32)
	goto i
j:
	k = C
	goto k
l:
	f = k
	goto m
q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620601
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if S == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = *(*int32)(unsafe.Add(a, uint32(U)+12))
	l = g & 3
	if 2 <= uint32(l) {
		goto t
	}
	o = g & -4
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if Y&1 != 0 {
		goto u
	}
	h = o
v:
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if aa&1 != 0 {
		goto w
	}
	F = h
x:
	ac = *(*int32)(unsafe.Add(a, uint32(F+32)))
	p = ac
b:
	G = int32(uint32(T-48) >> 3)
	ad = *(*int32)(unsafe.Add(a, uint32(p)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(G) < uint32(af) {
		goto q
	}
	d = g & -4
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	H = ag & 1
	if l == 2 {
		goto y
	}
	if H != 0 {
		goto z
	}
	i = d
A:
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if aj&1 != 0 {
		goto B
	}
	I = i
C:
	al = *(*int32)(unsafe.Add(a, uint32(I+32)))
	q = al
c:
	am = *(*int32)(unsafe.Add(a, uint32(c-12)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if uint32(am) <= uint32(G-ap) {
		goto a
	}
	goto p
t:
	if l == 3 {
		goto r
	}
	n = g & -4
	V = 0
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if W&1 == V {
		p = n
		goto b
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	p = X & -8
	goto b
u:
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	h = Z & -8
	goto v
w:
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	F = ab & -8
	goto x
y:
	if H == 0 {
		q = d
		goto c
	}
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	q = ah & -8
	goto c
z:
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	i = ai & -8
	goto A
B:
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	I = ak & -8
	goto C
}
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, S, T, U, V, f, n, W, w, X, x, o, Y, Z, y int32
	var z, aa, ab, A, ac, B, C, ad, ae, p, af, ag, i, ah, q, ai int32
	var j, k, aj, d, l, D, g, ak, al, am, E, an, ao, ap, F, G int32
	var r, H, aq, ar, s, as, t, I, at, au, u, av, aw, J, ax, K int32
	var ay, L, az, N, aA, aB, aC, O, P, aD, aE, Q, aF, aG, h, v int32
	var aH, R, aI, aJ, aK, aL, aM int32
	var aN, aO, aP int64
	e = m.G0
	b = e + -64
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1 + 48
	T = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = e + -24
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if f == 0 {
		goto a
	}
	n = f & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W != 0 {
		goto a
	}
	w = n - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(f)>>6)&16380-256)))))
	x = int32(uint32(f) >> 3)
	if int32(uint32(X)>>(uint(x)%32))&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if Y != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac == 1 {
		goto a
	}
	B = 1
	C = x&131071 + B
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(C)>>3)&32764-256)))))
	if int32(uint32(ae)>>(uint(C)%32))&B == ad {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	i = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+792))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = ah + q
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ai
	j = 0
	k = e + -16
	aj = m.G0
	d = aj - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	switch l & 7 {
	case 0:
		goto g
	default:
		s = q
	case 4:
		goto h
	}
d:
	m.G0 = d + 16
	if s == 0 {
		h = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if I&128 != 0 {
		goto i
	}
	u = I
j:
	if u&256 != 0 {
		goto k
	}
	J = u
l:
	if J&64 != 0 {
		goto m
	}
n:
	K = e + -48
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 + 12
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	N = e + -4
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	O = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if O == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	aD = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, N, k, K, l5)
	a = m.M
	c = m.StepsLeft
	Q = aD
o:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	h = Q
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = p
	if p != 0 {
		goto p
	}
	R = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = R
	if v != 0 {
		goto r
	}
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	m.G0 = b - -64
	m.StepsLeft = c
	return h
f:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = 7
	z = f & y
	if z == y {
		goto t
	}
	A = z
u:
	m.StepsLeft = c - 1
	Fn3508(m, Z, f&-8, A)
	a = m.M
	c = m.StepsLeft
	goto a
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[15])))
	A = ab
	goto u
h:
	D = 4
	g = l ^ D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if al != -1 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if E == an {
		r = g
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if ao != 1 {
		goto w
	}
	F = g
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	m.StepsLeft = c - 1
	G = Fn6029(m, l1, d+12)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		r = G
		goto c
	}
	H = 0
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	s = H
	goto d
g:
	m.StepsLeft = c - 1
	Fn3402(m, l1, l)
	a = m.M
	c = m.StepsLeft
	s = q
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = r | 4
	H = 1
	goto y
v:
	m.StepsLeft = c - 1
	Fn3403(m, l1, g)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = am
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ap
	goto x
i:
	m.StepsLeft = c - 1
	at = Fn6436(m, t, l1, e+-44)
	a = m.M
	c = m.StepsLeft
	if at == 0 {
		h = j
		goto b
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	u = au
	goto j
k:
	m.StepsLeft = c - 1
	av = Fn6436(m, t, l1, e+-40)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		h = j
		goto b
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	J = aw
	goto l
m:
	m.StepsLeft = c - 1
	ax = Fn1079(m, t, l1, e+-32)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		h = j
		goto b
	}
	goto n
e:
	m.StepsLeft = c - 1
	aE = Fn7000(m, l1, N, k, K, l5)
	a = m.M
	c = m.StepsLeft
	Q = aE
	goto o
p:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = aH
	goto q
r:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+792))
	*(*int32)(unsafe.Add(a, uint32(v)+792)) = aI - 1
	goto s
}
func Fn5357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, y, f, b, g, z, A, l, n, B, d, C, D, E, F, G int32
	var h, o, H, I, p, J, K, q, i, L, N, O, P, Q, R, ak int32
	var S, T, j, r, al, U, am, k, V, W, X, s, t, Y, u, Z int32
	var aa, v, ab, ac, ad, w, x, ae, af int32
	var ag, ah, ai, aj int64
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if 1 < uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(c, _consts[12])) = 8595808
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = 0
	f = base.I32_clz(l1)
	b = l1 << (uint(f) % 32)
	g = base.I32_clz(b)
	if g != 0 {
		goto b
	}
	z = y
c:
	A = -1
	l = int32(int64(z) | int64(int32(int64(b)^int64(A))<<(uint(g)%32)))
	n = b << (uint(g) % 32)
	B = 16
	d = int32(uint32(n) >> (uint(B) % 32))
	C = base.I32_div_u_s(l, d)
	D = 65535
	E = n & D
	F = A << (uint(g) % 32)
	G = int32(uint32(F) >> (uint(B) % 32))
	h = C
	o = l - C*d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(h) <= 65535)&base.B2i32(uint32(h*E) <= uint32(o<<16|G)) == 0 {
		goto e
	}
	p = h
f:
	J = l<<16 | G - p*n
	K = base.I32_div_u_s(J, d)
	q = J - K*d
	i = K
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(i) <= 65535)&base.B2i32(uint32(i*E) <= uint32(q<<16|F&D)) == 0 {
		goto h
	}
	O = i
i:
	P = O + p<<16
	Q = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if f != 0 {
		goto j
	}
	u = e<<2 + Q - 4
	Z = 0
	aa = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = base.I64_extend_i32_u(Z)
	aj = ai * base.I64_extend_i32_u(P)
	v = *(*int32)(unsafe.Add(c, uint32(u)))
	ab = v + base.I32_wrap_i64(aj)
	ac = b*(base.I32_wrap_i64(int64(uint64(aj)>>32)+ai+base.I64_extend_i32_u(base.B2i32(uint32(ab) < uint32(v))))^-1) + v
	if uint32(ab) < uint32(ac) {
		goto l
	}
	ad = 0
m:
	w = ad + ac
	if uint32(b) <= uint32(w) {
		goto n
	}
	x = w
o:
	ae = aa - 1
	if ae != 0 {
		u = u - 4
		Z = x
		aa = ae
		goto k
	}
	af = x
p:
	m.StepsLeft = a
	return int32(uint32(af) >> (uint(f) % 32))
b:
	z = int32(base.Ui32(int32(-1)) >> (uint(y-g) % 32))
	goto c
e:
	H = h - 1
	I = o + d
	if uint32(I) < 65536 {
		h = H
		o = I
		goto d
	}
	p = H
	goto f
h:
	L = i - 1
	N = q + d
	if uint32(N) < 65536 {
		q = N
		i = L
		goto g
	}
	O = L
	goto i
j:
	R = Q + e<<2
	ak = *(*int32)(unsafe.Add(c, uint32(R-4)))
	S = 32 - f
	T = int32(uint32(ak) >> (uint(S) % 32))
	j = R - 8
	r = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = *(*int32)(unsafe.Add(c, uint32(j+4)))
	U = al << (uint(f) % 32)
	if r != 1 {
		goto r
	}
	k = U
s:
	ag = base.I64_extend_i32_u(T)
	ah = ag * base.I64_extend_i32_u(P)
	V = k + base.I32_wrap_i64(ah)
	W = b*(base.I32_wrap_i64(int64(uint64(ah)>>32)+ag+base.I64_extend_i32_u(base.B2i32(uint32(V) < uint32(k))))^-1) + k
	if uint32(V) < uint32(W) {
		goto t
	}
	X = 0
u:
	s = X + W
	if uint32(b) <= uint32(s) {
		goto v
	}
	t = s
w:
	Y = r - 1
	if Y != 0 {
		T = t
		j = j - 4
		r = Y
		goto q
	}
	af = t
	goto p
r:
	am = *(*int32)(unsafe.Add(c, uint32(j)))
	k = int32(int64(int32(uint32(am)>>(uint(S)%32))) | int64(U))
	goto s
t:
	X = b
	goto u
v:
	t = s - b
	goto w
l:
	ad = b
	goto m
n:
	x = w - b
	goto o
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, b1, d, A, b2, b3, aC, aD, n, b4, P, o, b5, Q, aE, aF int32
	var b6, aG, aH, b7, b8, b9, f, aI, ca, aJ, p, aK, R, B, aL, cb int32
	var S, aM, cc, T, aN, g, cd, ce, U, aO, cf, C, cg, aP, aQ, ch int32
	var q, ci, V, r, cj, W, aR, aS, ck, aT, aU, cl, cm, cn, c, aV int32
	var co, aW, D, h, cp, aX, aY, cq, aZ, a0, cr, a1, a2, a3, X, a4 int32
	var i, E, cs, Y, Z, aa, ab, ct, s, ac, ad, a5, a6, t, F, G int32
	var a7, j, a8, a9, ba, bb, bc, bd, ae, u, be, bf, af, ag, bg, v int32
	var ah, bh, bi, ai, bj, bk, k, cu, bl, w, e, x, bm, aj, ak, l int32
	var bn, bo, bp, al, bq, br, y, am, bs, bt, an, bu, bv, ao, z, bw int32
	var bx, by, bz, bA, bB, bC, bD, cv, bE, ap, bF, H, aq, cw, bG, cx int32
	var I, J, bH, bI, K, cy, ar, bJ, as, at, bK, bL, bM, bN, au, bO int32
	var av, bP, aw, L, bQ, bR, N, cz, ax, bS, ay, az, bT, bU, bV, bW int32
	var aA, aB int32
	var cA, cB, bX, bY, bZ, b0 int64
	_, _ = cy, cz
	O = 0
	b1 = m.G0
	d = b1 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	if l2 == 1 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aO == 0 {
		goto l
	}
	E = aO
m:
	cs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(Y) < 3 {
		goto n
	}
	Z = cs
o:
	if Z != 0 {
		goto p
	}
	aa = 4
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	s = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(s) < 3 {
		goto r
	}
	ac = ct
s:
	if ac != 0 {
		goto t
	}
	ad = 4
u:
	if uint32(s) <= 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	cA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cB
	bk = d + 8
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1 < uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8595808
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return aB
i:
	aB = 1
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if l5 == int32(uint32(b2&8)>>3) {
		U = A
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if b3 == 0 {
		U = A
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if aD == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	aJ = 0
	m.StepsLeft = b - 1
	p = Fn5350(m, l0, aD, int32(uint32(ca&8)>>3), aJ)
	a = m.M
	b = m.StepsLeft
	if p == aJ {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aK == B {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	goto i
a:
	if g == 0 {
		aB = O
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = cd ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ce))
	U = g
	goto c
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if b4 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	b9 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = b9
d:
	if f == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aI = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aI))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	g = f
	goto a
A:
	P = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = Q + 24
	if !(uint32(aE) <= uint32(b5)) {
		m.StepsLeft = b - 1
		b8 = Fn3395(m, l0, 1, 42, 16, P)
		a = m.M
		b = m.StepsLeft
		f = b8
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aF
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	aG = b6 + aF
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = aG
	aH = Q + 8
	if aG != 200 {
		f = aH
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = b7
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = P
	f = aH
	goto d
B:
	g = 0
	goto a
y:
	g = 0
	goto a
z:
	if B == 0 {
		goto j
	}
	aL = B << 2
	if aL == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aK) < 3 {
		goto C
	}
	S = cb
D:
	if S != 0 {
		goto E
	}
	aM = 4
F:
	cc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(B) < 3 {
		goto G
	}
	T = cc
H:
	if T != 0 {
		goto I
	}
	aN = 4
J:
	base.MemoryCopy(m, aM, aN, aL)
j:
	g = p
	goto a
C:
	S = p + 8
	goto D
E:
	aM = S
	goto F
G:
	T = R + 8
	goto H
I:
	aN = T
	goto J
l:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if 32769 <= uint32(C) {
		goto K
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1313)))
	if 0 < uint32(ci) {
		goto L
	}
	m.StepsLeft = b - 1
	cn = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = cn
e:
	if c != 0 {
		goto M
	}
N:
	a4 = 0
O:
	i = a4
f:
	if i == 0 {
		aB = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	E = i
	goto m
K:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cg + aP
	aQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aQ)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ch - aP
	i = aQ
	goto f
L:
	V = q + 1424
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = W + 24
	if !(uint32(aR) <= uint32(cj)) {
		m.StepsLeft = b - 1
		cm = Fn3395(m, l0, 1, 42, 16, V)
		a = m.M
		b = m.StepsLeft
		c = cm
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aS
	ck = *(*int32)(unsafe.Add(a, uint32(q)+1440))
	aT = ck + aS
	*(*int32)(unsafe.Add(a, uint32(q)+1440)) = aT
	aU = W + 8
	if aT != 200 {
		c = aU
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)+156))
	*(*int32)(unsafe.Add(a, uint32(q)+1432)) = cl
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = V
	c = aU
	goto e
M:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l5 != 0 {
		goto P
	}
	aV = 0
Q:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(aV))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if uint32(C) < 3 {
		a4 = c
		goto O
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	D = (C<<2 + 7) & 524280
	if base.B2i32(aW == 0)|base.B2i32(1024 < uint32(D)) != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = aX + D
	if uint32(cp) < uint32(aY) {
		goto R
	}
	a1 = aX
	a2 = aY
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	i = c
	goto f
P:
	aV = 8
	goto Q
g:
	m.StepsLeft = b - 1
	a3 = Fn3406(m, co+996, D, base.B2i32(aW != 0))
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(X))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	goto N
R:
	m.StepsLeft = b - 1
	cq = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if cq != 99 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = aZ + D
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(cr) < uint32(a0) {
		goto g
	}
	a1 = aZ
	a2 = a0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	i = c
	goto f
n:
	Z = E + 8
	goto o
p:
	aa = Z
	goto q
r:
	ac = ab + 8
	goto s
t:
	ad = ac
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aA
	goto i
v:
	if uint32(s) <= uint32(Y) {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a6 = 0
	t = base.I32_clz(l2)
	if t != 0 {
		goto W
	}
	F = a6
X:
	G = l2 << (uint(t) % 32)
	a7 = 16
	j = int32(uint32(G) >> (uint(a7) % 32))
	a8 = base.I32_div_u_s(F, j)
	a9 = a5 << (uint(t) % 32)
	ba = 65535
	bb = a9 & ba
	bc = int32(uint32(a9) >> (uint(a7) % 32))
	bd = G & ba
	ae = F - a8*j
	u = a8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(u) <= 65535)&base.B2i32(uint32(u*bd) <= uint32(ae<<16|bc)) == 0 {
		goto Z
	}
	af = u
aa:
	ag = F<<16 | bc - af*G
	bg = base.I32_div_u_s(ag, j)
	v = bg
	ah = ag - bg*j
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(v) <= 65535)&base.B2i32(uint32(v*bd) <= uint32(ah<<16|bb)) == 0 {
		goto ac
	}
	ai = v
ad:
	bj = 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = ai + af<<(uint(bj)%32)
	aA = int32(uint32(ag<<(uint(bj)%32)|bb-ai*G) >> (uint(t) % 32))
	goto h
U:
	if s != 0 {
		goto V
	}
	aA = 0
	goto h
W:
	F = int32(uint32(a5) >> (uint(a6-t) % 32))
	goto X
Z:
	be = u - 1
	bf = j + ae
	if uint32(bf) < 65536 {
		ae = bf
		u = be
		goto Y
	}
	af = be
	goto aa
ac:
	bh = v - 1
	bi = j + ah
	if uint32(bi) < 65536 {
		v = bh
		ah = bi
		goto ab
	}
	ai = bh
	goto ad
ae:
	aA = int32(uint32(bW) >> (uint(w) % 32))
	goto h
af:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cu) < uint32(k) {
		goto af
	}
	bl = 0
	w = base.I32_clz(l2)
	e = l2 << (uint(w) % 32)
	x = base.I32_clz(e)
	if x != 0 {
		goto ag
	}
	bm = bl
ah:
	aj = int32(int64(bm) | int64(int32(int64(e)^int64(int32(-1)))<<(uint(x)%32)))
	ak = e << (uint(x) % 32)
	l = int32(uint32(ak) >> 16)
	bn = base.I32_div_u_s(aj, l)
	bo = ak & 65535
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bp != 0 {
		goto ai
	}
	al = 4
aj:
	bq = int32(-1) << (uint(x) % 32)
	br = int32(uint32(bq) >> 16)
	y = bn
	am = aj - bn*l
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(y) <= 65535)&base.B2i32(uint32(y*bo) <= uint32(am<<16|br)) == 0 {
		goto al
	}
	an = y
am:
	bu = aj<<16 | br - an*ak
	bv = base.I32_div_u_s(bu, l)
	ao = bu - bv*l
	z = bv
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(z) <= 65535)&base.B2i32(uint32(z*bo) <= uint32(ao<<16|bq&65535)) == 0 {
		goto ao
	}
	by = z
ap:
	bz = by + an<<16
	bA = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if w != 0 {
		goto aq
	}
	bN = k<<2 - 4
	au = bA + bN
	bO = 0
	av = bN + al
	bP = k
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = base.I64_extend_i32_u(bO)
	b0 = bZ * base.I64_extend_i32_u(bz)
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	L = aw + base.I32_wrap_i64(b0)
	bQ = base.I32_wrap_i64(int64(uint64(b0)>>32) + bZ + base.I64_extend_i32_u(base.B2i32(uint32(L) < uint32(aw))))
	bR = bQ + 1
	N = aw - bR*e
	cz = base.B2i32(uint32(L) < uint32(N))
	if uint32(L) < uint32(N) {
		goto as
	}
	ax = bR
at:
	if uint32(L) < uint32(N) {
		goto au
	}
	bS = 0
av:
	ay = bS + N
	if uint32(e) <= uint32(ay) {
		goto aw
	}
	az = ay
	bT = ax
ax:
	*(*int32)(unsafe.Add(a, uint32(av))) = bT
	bU = 4
	bV = bP - 1
	if bV != 0 {
		au = au - bU
		bO = az
		av = av - bU
		bP = bV
		goto ar
	}
	bW = az
ay:
	goto ae
ag:
	bm = int32(base.Ui32(int32(-1)) >> (uint(bl-x) % 32))
	goto ah
ai:
	al = bp
	goto aj
al:
	bs = y - 1
	bt = l + am
	if uint32(bt) < 65536 {
		y = bs
		am = bt
		goto ak
	}
	an = bs
	goto am
ao:
	bw = z - 1
	bx = ao + l
	if uint32(bx) < 65536 {
		ao = bx
		z = bw
		goto an
	}
	by = bw
	goto ap
aq:
	bB = k << 2
	bC = bA + bB
	bD = 4
	cv = *(*int32)(unsafe.Add(a, uint32(bC-bD)))
	bE = 32 - w
	ap = bB + al - bD
	bF = int32(uint32(cv) >> (uint(bE) % 32))
	H = bC - 8
	aq = k
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bG = cw << (uint(w) % 32)
	if aq != 1 {
		goto aA
	}
	I = bG
aB:
	bX = base.I64_extend_i32_u(bF)
	bY = bX * base.I64_extend_i32_u(bz)
	J = I + base.I32_wrap_i64(bY)
	bH = base.I32_wrap_i64(int64(uint64(bY)>>32) + bX + base.I64_extend_i32_u(base.B2i32(uint32(J) < uint32(I))))
	bI = bH + 1
	K = I - bI*e
	cy = base.B2i32(uint32(J) < uint32(K))
	if uint32(J) < uint32(K) {
		goto aC
	}
	ar = bI
aD:
	if uint32(J) < uint32(K) {
		goto aE
	}
	bJ = 0
aF:
	as = bJ + K
	if uint32(e) <= uint32(as) {
		goto aG
	}
	at = as
	bK = ar
aH:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK
	bL = 4
	bM = aq - 1
	if bM != 0 {
		ap = ap - bL
		bF = at
		H = H - bL
		aq = bM
		goto az
	}
	bW = at
	goto ay
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(int64(int32(uint32(cx)>>(uint(bE)%32))) | int64(bG))
	goto aB
aC:
	ar = bH
	goto aD
aE:
	bJ = e
	goto aF
aG:
	at = as - e
	bK = ar + 1
	goto aH
as:
	ax = bQ
	goto at
au:
	bS = e
	goto av
aw:
	az = ay - e
	bT = ax + 1
	goto ax
}
func Fn5406(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, n, h, z, A, c, e, i, U, o, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, B, ah, p, C, D, j, ai, E, F, aj int32
	var q, G, ak, f, k, al, r, am, an, ao, ap, aq, ar, as, at, au int32
	var H, av, I, aw, g, s, l, t, J, K, ax, ay, L, az, d, u int32
	var aA, N, aB, v, O, aC, aD, aE, P, aF, Q, R, S int32
	var w, aG, x, aH, aI, T int64
	_ = aB
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int64)(unsafe.Add(a, uint32(y)))
	n = y - 16
	h = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if h == 1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z&2 != 0 {
		goto d
	}
	if 4292870144 <= uint32(z) {
		goto f
	}
	c = n
	x = w
g:
	if uint64(x) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(x)
	i = e & -1048576
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if V == 0 {
		goto a
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(W)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if X == 1 {
		goto h
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, ac, e, ae)
	a = m.M
	b = m.StepsLeft
a:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 2097152
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag - B
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah - B
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + C
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	aI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aI
	*(*int64)(unsafe.Add(a, uint32(p-C))) = aH
	m.StepsLeft = b
	return w
d:
	D = 1
	j = h - D
	m.StepsLeft = b - 1
	Fn1177(m, l0, 0, D, j)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = ai - 16
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(j) < uint32(F) {
		goto j
	}
	I = E
k:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	aw = m.G0
	g = aw - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(s == 25516576)|base.B2i32(s == 25516600) != 0 {
		goto c
	}
	l = s - 16
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t&1 != 0 {
		goto c
	}
	if uint32(t) < 2097152 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = int32(uint32(t) >> 21)
	ax = base.I32_div_u_s(J+K+2, int32(3))
	if uint32(ax) <= uint32(J) {
		d = K
		u = l
		goto e
	}
	m.StepsLeft = b - 1
	Fn6982(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = ay - 16
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	d = int32(uint32(az) >> 21)
	u = L
e:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	m.StepsLeft = b - 1
	aB = Fn6990(m, l1, j+d, N, g+12)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = d + aA + 2
	if v == O {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = aE - 16
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 3
	m.StepsLeft = b - 1
	R = Fn3686(m, aC, aD, l0, P-int32(uint32(aF)>>18)&16376, O<<(uint(Q)%32), v<<(uint(Q)%32))
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto m
	}
	S = R + d<<3
	*(*int32)(unsafe.Add(a, uint32(S+8))) = v - d - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S + 16
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return w
f:
	m.StepsLeft = b - 1
	Fn6982(m, l0)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int64)(unsafe.Add(a, uint32(A)))
	c = A - 16
	x = aG
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if Z != ab {
		goto a
	}
	goto i
j:
	aj = m.G1
	q = h<<3 - 8
	G = F - h + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int64)(unsafe.Add(a, uint32(ak+q)))
	if uint64(T) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(T)
	k = f & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+32))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if am == 0 {
		goto b
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(an)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ao == 1 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, as, f, au)
	a = m.M
	b = m.StepsLeft
b:
	H = G - 1
	if H != 0 {
		q = q + 8
		G = H
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = av - 16
	goto k
o:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	if aq != ar {
		goto b
	}
	goto p
l:
	d = 0
	u = l
	goto e
m:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l1)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5608(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var v, w, h int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606619468846596096) <= 854320534781951 {
		goto a
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(v-32752) <= 4294934559 {
		goto b
	}
	i = d
c:
	j = i - 4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	H = *(*float64)(unsafe.Add(a, _consts[68]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[73]))
	O = *(*float64)(unsafe.Add(a, _consts[74]))
	P = *(*float64)(unsafe.Add(a, _consts[75]))
	Q = *(*float64)(unsafe.Add(a, _consts[76]))
	R = *(*float64)(unsafe.Add(a, _consts[77]))
	S = *(*float64)(unsafe.Add(a, _consts[78]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[57]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[58]))
	y = *(*float64)(unsafe.Add(a, _consts[59]))
	z = *(*float64)(unsafe.Add(a, _consts[60]))
	A = *(*float64)(unsafe.Add(a, _consts[61]))
	B = *(*float64)(unsafe.Add(a, _consts[62]))
	C = *(*float64)(unsafe.Add(a, _consts[63]))
	D = *(*float64)(unsafe.Add(a, _consts[64]))
	E = *(*float64)(unsafe.Add(a, _consts[65]))
	F = *(*float64)(unsafe.Add(a, _consts[66]))
	G = *(*float64)(unsafe.Add(a, _consts[67]))
	return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		u = l0
		goto d
	}
	w = 32752
	if base.B2i32(v&w != w)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn5680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, D, aq, E, ar, as, F, G, q, r, H, I, f, d, J int32
	var at, h, K, s, L, N, t, O, P, u, g, v, au, av, w, i int32
	var Q, aw, j, R, k, S, l, x, T, ax, ay, y, az, aA, U, V int32
	var W, X, z, Y, Z, aB, aC, aa, n, o, ab, aD, aE, aF, ac, ad int32
	var ae, af, ag, A, ah, aG, e, aH, ai, aI, aJ, p, aK, aj, aL, aM int32
	var B, aN, aO, ak, aP, al, am, aQ, aR, an, aS, aT, C, aU, aV, ao int32
	var aW, aX int32
	var aY, aZ, a0, a1, a2 int64
	ap = m.G0
	c = ap - 144
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = 8
	aY = *(*int64)(unsafe.Add(a, uint32(aq+D<<3-E)))
	*(*uint32)(unsafe.Add(a, uint32(c)+140)) = uint32(aY)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0 + 24
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 28
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | G
	q = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	H = r - G
	if 500001 <= uint32(H) {
		goto g
	}
	f = r + 1
	if 8 <= uint32(r) {
		goto h
	}
	U = q
	V = 0
i:
	W = 3
	X = U + V<<(uint(W)%32)
	z = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = -523986010112
	Y = z + 8
	if uint32(Y) < uint32(X+f<<(uint(W)%32)) {
		z = Y
		goto j
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB + f
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa != 1 {
		goto k
	}
l:
	af = c + 140
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = 8
	ah = 16
	aG = m.G0
	e = aG - 32
	m.G0 = e
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + A
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+56)))
	p = *(*int32)(unsafe.Add(a, uint32(aJ)+844))
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn6985(m, e+24, p, l0, aK)
	a = m.M
	b = m.StepsLeft
	aj = e + ah
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aL != 0 {
		goto m
	}
	am = 0
	m.StepsLeft = b - 1
	aQ = Fn6640(m, l0, ai+72, af, aj)
	a = m.M
	b = m.StepsLeft
	if aQ == am {
		an = am
		goto n
	}
o:
	m.StepsLeft = b - 1
	aR = Fn5157(m, l0, aj, ag-A, c+A, ag-ah, 0)
	a = m.M
	b = m.StepsLeft
	an = aR
n:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = e + 32
	C = an
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != ao {
		goto p
	}
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	m.G0 = c + 144
	m.StepsLeft = b
	return C
g:
	I = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 118, I, 1)
	a = m.M
	b = m.StepsLeft
	C = I
	goto a
h:
	d = c + 40
	J = c + 64
	if f == 1 {
		goto r
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 1
	if f == K {
		goto t
	}
	t = f + h
	if base.B2i32(uint32(t) < uint32(f))|base.B2i32(134217727 < uint32(t)) != 0 {
		u = 0
		goto b
	}
	O = 1
	P = 3
	u = int32(uint32(O<<(uint(0-base.I32_clz(t<<(uint(P)%32)-O))%32)) >> (uint(P) % 32))
b:
	g = u
c:
	if g == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av != J {
		goto v
	}
	w = g
w:
	m.StepsLeft = b - 1
	i = Fn163(m, d, w)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto x
	}
y:
	y = base.B2i32(i != 0)
d:
	if y == 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = aA
	V = az
	goto i
v:
	m.StepsLeft = b - 1
	k = Fn163(m, d, g)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto A
	}
B:
	y = base.B2i32(k != 0)
	goto d
r:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at == J {
		w = 16
		goto w
	}
	goto s
t:
	if h == 0 {
		u = K
		goto b
	}
	if 134217727 < uint32(h) {
		g = 0
		goto c
	}
	s = 1
	L = h << (uint(s) % 32)
	N = L << 3
	g = base.B2i32(7 < uint32(s<<(uint(0-base.I32_clz(N-s))%32)-N)) | L
	goto c
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&1 != 0 {
		goto C
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+74)) = uint8(au)
D:
	y = 0
	goto d
C:
	m.StepsLeft = b - 1
	Fn6732(m, v&-2)
	a = m.M
	b = m.StepsLeft
	goto D
x:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = j + Q
	if !(uint32(R) < uint32(Q+aw<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(j+i))) = aZ
	j = j + 8
	goto E
A:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = 0
	x = S
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = l + S
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(T) < uint32(x+ax<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, x)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
		goto B
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l+k))) = a0
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = l + 8
	x = ay
	goto F
z:
	C = 0
	goto a
k:
	n = Z
	o = 0
	ab = aa
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(uint32(aD) <= uint32(o))|base.B2i32(uint32(ab) <= uint32(o)) != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(aF+n)))
	*(*int64)(unsafe.Add(a, uint32(aE+n))) = a1
	ac = 1
	ad = o + ac
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ad) < uint32(ae-ac) {
		n = n + 8
		o = ad
		ab = ae
		goto G
	}
	goto l
m:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	B = int32(uint32(aM) >> 8)
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ak = int32(uint32(aO)>>6) & 31
	if uint32(B) < uint32(ak) {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = aP + (B-ak)<<3
I:
	a2 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a2
	goto o
H:
	al = p + B<<3 + 16
	goto I
p:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn5797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, z, b, A, B, C, j, D, s, k, l, E, t, n, h, o int32
	var F, G, H, I, J, K, L, N, p, u, O, P, Q, R, f, v int32
	var S, q, w, x, T, U, V, W, X, y, r, Y, Z, aa int32
	var d, g, i int64
	_ = G
	e = 0
	z = m.G0
	b = z - 400
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 132
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	j = b + 192
	D = m.G0
	s = D - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d
	m.G0 = s + 16
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = g
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = k
	l = b + 288
	E = m.G0
	t = E - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = g
	m.G0 = t + 16
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = i
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = n
	h = b + 128
	m.StepsLeft = c - 1
	Fn4940(m, h, n)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6591(m, b+8)
	a = m.M
	c = m.StepsLeft
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		goto b
	}
	if o != 2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F != 2 {
		goto c
	}
	m.StepsLeft = c - 1
	G = Fn6593(m, b+8)
	a = m.M
	c = m.StepsLeft
	goto e
b:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
f:
	switch o - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		goto b
	}
c:
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(r) | -515396075520
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25432296
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if 3 <= uint32(Y) {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	m.G0 = b + 400
	m.StepsLeft = c
	return 1
j:
	N = m.G0
	p = N - 272
	m.G0 = p
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if u == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+216))
	P = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if uint32(P) <= uint32(O) {
		goto d
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	m.StepsLeft = c - 1
	f = Fn4957(m, p, R, h)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4946(m, f)
	a = m.M
	c = m.StepsLeft
	v = 0
	S = *(*int32)(unsafe.Add(a, uint32(f)+244))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	w = 4
	if base.B2i32(uint32(q-76) < uint32(w))|base.B2i32(uint32(q-201) < uint32(w)) == v {
		goto k
	}
	x = v
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25432296
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+268)))
	if 3 <= uint32(T) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	y = x
n:
	m.G0 = p + 272
	r = y
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	r = L & 1
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch H {
	case 0, 7:
		goto j
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = base.B2i32(J&3 == 1)
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	y = base.B2i32(X&3 == 1)
	goto n
k:
	x = base.B2i32(uint32((q+125)&255) < 5)
	goto l
i:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, k int64
	var h, d, D, l, i, j, E, n, F, G, H, I, J, K, L, N int32
	var O, P, b, w, g, x, Q, R, y, o, p, q, z, S, T, U int32
	var V, W, X, A, Y, Z, e, B, aa, ab, ac, ad, ae, r, C, af int32
	var ag, ah, s, ai, aj, ak, f, t, al int32
	_, _ = Z, ai
	if 1 < uint32(l1) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G0
	f = ak - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8579281
	t = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, t, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	Fn973(m, al, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = t
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622566
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if u&-4294967296 != -541165879296 {
		goto h
	}
	if l1 == 2 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = base.I32_wrap_i64(u)
	if uint32(d) <= 15 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = D + d<<3 - 128
j:
	v = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(v) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(v)
	j = i & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if F == 0 {
		goto b
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if H == 1 {
		goto k
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, N, i, P)
	a = m.M
	c = m.StepsLeft
b:
	k = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = k
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if b == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if w != h {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(d) < uint32(g) {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+196))
	y = R + g
	if uint32(y) < uint32(d) {
		goto c
	}
	o = d + 1
	p = y
n:
	if uint32(d) < uint32(g) {
		goto o
	}
	q = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	if uint32(o) < uint32(p) {
		goto q
	}
	z = o
r:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = z - q
a:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	m.StepsLeft = c
	return 1
i:
	l = h + d<<3 + 16
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if J != L {
		goto b
	}
	goto l
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if S != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if T != 0 {
		goto a
	}
	if w != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	W = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(V) < uint32(W) {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if X == 0 {
		goto u
	}
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+256))
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+968))
	if ab == 3 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if ac != 99 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = ae - 1
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(C) <= uint32(r) {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af+r<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(e))) = ag - -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	s = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	ai = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s)+1260)), base.Ui32(int32(1))))
	aj = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+1276)), uint32(aj))
	m.StepsLeft = c - 1
	Fn7353(m, s)
	a = m.M
	c = m.StepsLeft
d:
	goto a
m:
	x = d + 1
	if uint32(x) < uint32(g) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+196))
	o = x
	p = Q + g
	goto n
o:
	q = d
	goto p
q:
	z = p
	goto r
s:
	m.StepsLeft = c - 1
	U = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto f
	}
	goto t
u:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(A)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Y)+2284)), base.Ui32(A)))
	goto v
w:
	m.StepsLeft = c - 1
	Fn10874(m, r, C)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aa, x, ab, h, ac, k, ad, ae, y, af, c, ag, g, z, A int32
	var B, l, C, D, i, n, o, p, E, ah, F, G, q, H, r, I int32
	var s, J, K, t, L, ai, u, N, v, O, e, f, aj, P, Q, ak int32
	var al, am, R, an, ao, S, T, ap, aq, j, ar, U, d, as, V, at int32
	var au, av, W, aw, X, ax int32
	var Y, Z, ay int64
	_, _, _, _, _, _ = ae, ak, al, ar, aw, ay
	w = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	Y = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	if base.B2i32(Y == 0) == w {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8609482
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[79]))) = Y - 1
	Z = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if Z&-4294967296 != -523986010112 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	h = base.I32_wrap_i64(Z)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 1 {
		goto g
	}
h:
	y = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	c = *(*int32)(unsafe.Add(a, uint32(af&-1048576)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ag == y {
		e = y
		f = w
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+104))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	A = 32 - z
	if g != 0 {
		goto i
	}
	B = 0
j:
	l = g + B<<2
	C = -2
	D = h * -480352335
	if uint32(D) <= 1 {
		goto k
	}
	i = D & C
l:
	n = int32(uint32(i) >> (uint(z) % 32))
	o = l + n*12
	p = g + n<<2
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == 0 {
		e = o
		f = p
		goto a
	}
	if i == E&-2 {
		goto m
	}
n:
	F = -1
	G = int32(int64(F<<(uint(A)%32)) ^ int64(F))
	q = G & (n + 1)
	H = l + q*12
	r = g + q<<2
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		e = H
		f = r
		goto a
	}
	s = H
	J = r
	K = q
	t = 2
	L = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == L&-2 {
		goto p
	}
q:
	u = (K + t) & G
	N = l + u*12
	v = g + u<<2
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O != 0 {
		s = N
		J = v
		K = u
		t = t + 1
		L = O
		goto o
	}
	e = N
	f = v
a:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+56)), base.Ui32(Q)))
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+48)), base.Ui32(Q)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if am&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+108))
	S = 1
	T = ao - S
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = T
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aq != 0 {
		goto t
	}
	j = 0
u:
	if base.B2i32(uint32(j) < 5)|base.B2i32(uint32(int32(uint32(j)>>2)) < uint32(T)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ar = Fn1127(m, c+96, int32(uint32(j)>>1))
	a = m.M
	b = m.StepsLeft
b:
	U = l1 + 16
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	if as != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	ad = base.I32_rem_u_s(ab, k)
	ae = base.I32_rem_u_s(k-ad, k)
	goto h
i:
	B = int32(1) << (uint(A) % 32)
	goto j
k:
	i = C
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah == h {
		e = o
		f = p
		goto a
	}
	goto n
p:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai == h {
		e = s
		f = J
		goto a
	}
	goto q
r:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	an = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = an + R
	goto s
t:
	j = S << (uint(32-ap) % 32)
	goto u
c:
	*(*int64)(unsafe.Add(a, uint32(U))) = -523986010112
	goto f
w:
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax+40))) = X
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
v:
	V = 1
	at = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(V)))
	if at == V {
		goto x
	}
y:
	goto c
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, d+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+88))
	W = *(*int32)(unsafe.Add(a, _consts[80]))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	m.StepsLeft = b - 1
	X = Fn932(m, d+24)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1210(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d-W+96)
	a = m.M
	b = m.StepsLeft
	ay = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[81])), base.Ui64(base.I64_extend_i32_u(W+av))))
	goto c
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, ag, ah, ai, B, aj, ak, al, c, am, k, C, an, ao, ap int32
	var e, aq, ar, as, D, at, au, av, f, aw, ax, ay, az, q, E, r int32
	var s, aA, aB, g, F, l, h, G, aC, i, H, I, n, J, o, t int32
	var K, L, u, aD, N, O, P, Q, v, p, w, aE, R, S, T, U int32
	var V, aF, aG, W, X, aH, aI, aJ, x, Y, aK, Z, aL, aa, ab, aM int32
	var aN, y, z, ac, aO, aP, aQ, aR, aS, aT int32
	var aU, A, ad, aV, ae, aW, aX, af int64
	_ = aj
	j = m.G0
	d = j + -64
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j + -24
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai&128 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	c = Fn6497(m, j+-56, l1, l0, l2)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if am != 0 {
		goto c
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+40)))
	if az&4 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = 16
	r = *(*int32)(unsafe.Add(a, uint32(q-E)))
	s = r + E
	A = *(*int64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(A&32 == 0) == 0 {
		goto j
	}
	if A&64 == 0 {
		y = q
		goto d
	}
	if A&8 == 0 {
		goto k
	}
	g = j + -12
	F = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(r+48)))
	if ad&-4294967296 == -489626271744 {
		goto l
	}
	l = 0
m:
	h = F
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if G != 0 {
		h = G
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)+396))
	if aC == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+392))
	H = -2
	I = l * -480352335
	if uint32(I) <= 1 {
		goto o
	}
	n = I & H
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+384)))
	o = int32(uint32(n) >> (uint(J) % 32))
	t = *(*int32)(unsafe.Add(a, uint32(i+o<<2)))
	if t == 0 {
		goto b
	}
	K = 32 - J
	if i != 0 {
		goto q
	}
	L = 0
r:
	u = i + L<<2
	if n == t&-2 {
		goto s
	}
t:
	N = -1
	O = int32(int64(N<<(uint(K)%32)) ^ int64(N))
	P = O & (o + 1)
	Q = *(*int32)(unsafe.Add(a, uint32(i+P<<2)))
	if Q == 0 {
		goto b
	}
	v = 2
	p = P
	w = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == w&-2 {
		goto v
	}
w:
	R = (v + p) & O
	S = *(*int32)(unsafe.Add(a, uint32(i+R<<2)))
	if S != 0 {
		v = v + 1
		p = R
		w = S
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
x:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if aG == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+52))
	X = *(*int32)(unsafe.Add(a, uint32(F)+376))
	aH = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if uint32(aH) <= uint32(W) {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(X)+88))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+W*36)+1)))
	if aJ&128 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Y = 16
	aK = *(*int32)(unsafe.Add(a, uint32(x-Y)))
	Z = aK + Y
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aL&32 == 0 {
		y = x
		goto d
	}
	aa = Z
	ab = x
A:
	aM = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+41)))
	if aN&64 != 0 {
		goto a
	}
	y = ab
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z&1 == 0 {
		goto a
	}
	ac = y - 8
	ae = *(*int64)(unsafe.Add(a, uint32(ac)))
	if ae&-4294967296 != -498216206336 {
		goto a
	}
	if z&16 == 0 {
		goto B
	}
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	if aX<<32 == -498216206336 {
		goto a
	}
	af = ae
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = z | 16
a:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = d - -64
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aj = 8
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	al = ak - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(al))
	goto h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5166(m, l1, c)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch C - 9 {
	case 0, 3:
		goto e
	default:
	case 4:
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aq == 0 {
		D = C
		goto E
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int64)(unsafe.Add(a, uint32(ar+16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(aU)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	D = as
E:
	if D&254 != 12 {
		goto F
	}
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	if base.B2i32(f == 25511560)|base.B2i32(f == 25511672)|(base.B2i32(f == 25511648)|base.B2i32(f == 25511608))|(base.B2i32(f == 25511536)|base.B2i32(f == 25511512)|(base.B2i32(f == 25511488)|base.B2i32(f == 25511584)))|base.B2i32(f == 25511464) != 0 {
		goto H
	}
F:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
H:
	m.StepsLeft = b - 1
	Fn6496(m, c)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ax != 0 {
		goto c
	}
	goto i
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584)))|base.B2i32(e == 25511464) != 0 {
		goto e
	}
	goto G
z:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+41)))
	if aB&128 == 0 {
		aa = s
		ab = q
		goto A
	}
	goto a
l:
	l = base.I32_wrap_i64(ad)
	goto m
o:
	n = H
	goto p
q:
	L = int32(1) << (uint(K) % 32)
	goto r
f:
	if uint32(U) < 2 {
		goto b
	}
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+9)) = uint16(V)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(V)
	aV = *(*int64)(unsafe.Add(a, uint32(u+T*12)+4))
	*(*int64)(unsafe.Add(a, uint32(g))) = aV
	goto x
s:
	aD = *(*int32)(unsafe.Add(a, uint32(u+o*12)))
	if aD == l {
		T = o
		U = t
		goto f
	}
	goto t
v:
	aE = *(*int32)(unsafe.Add(a, uint32(u+p*12)))
	if aE == l {
		T = p
		U = w
		goto f
	}
	goto w
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -523986010112
	aW = *(*int64)(unsafe.Add(a, uint32(ac)))
	af = aW
	goto C
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aK, b, aL, I, aM, J, K, L, aN, x, N, i, aO, O, l, aP int32
	var aQ, aR, aS, P, aT, aU, aV, aW, aX, aY, Q, R, S, T, p, aZ int32
	var a0, a1, a2, q, a3, U, d, V, j, a4, a5, a6, a7, W, a8, a9 int32
	var ba, bb, bc, X, y, r, Y, Z, aa, z, A, bd, ab, B, ac, ad int32
	var s, be, bf, bg, ae, bh, bi, bj, bk, af, bl, bm, bn, C, bo, bp int32
	var ag, f, D, bq, ah, br, bs, ai, n, bt, bu, aj, bv, ak, bw, bx int32
	var by, al, t, k, e, bz, bA, bB, am, E, u, an, ao, ap, F, G int32
	var bC, aq, bD, bE, bF, ar, as, bG, bH, g, bI, at, au, v, bJ, bK int32
	var bL, av, bM, bN, bO, aw, bP, bQ, bR, ax, H, ay, az, bS, bT, bU int32
	var bV, o, bW, aA, aB, bX, aC, bY, bZ, b0, w, h, b1, aD, aE, aF int32
	var b2, b3, aG, aH, aI, aJ, b4, b5 int32
	_ = aO
	aK = m.G0
	b = aK - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0 + 52
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	I = b + 136
	m.StepsLeft = c - 1
	aM = Fn6883(m, l0, l1, I)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		goto l
	}
	aJ = 0
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	m.G0 = b + 144
	m.StepsLeft = c
	return aJ
l:
	m.StepsLeft = c - 1
	J = Fn6046(m, l0, I)
	a = m.M
	c = m.StepsLeft
	K = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	if J == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25954168
	aN = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 343597383688
	x = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 | N
	i = 0
	aO = 8628210
	O = b + 4
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == N {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aW-l) <= 3 {
		goto p
	}
	Q = l
q:
	R = Q + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	if uint32(l) <= uint32(R) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aG
	aJ = aH
	goto m
n:
	aG = L
	aH = 0
	aI = K
	goto g
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch b1 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aG = b3
	aH = h
	aI = b2
	goto g
d:
	if q == 0 {
		h = i
		goto a
	}
	m.StepsLeft = c - 1
	a3 = Fn1018(m, l2)
	a = m.M
	c = m.StepsLeft
	U = a3 + l2
	d = U - l2
	V = b + 4
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 1 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ba-j) < uint32(d) {
		goto v
	}
	X = j
w:
	y = X + d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if uint32(y) < uint32(j) {
		goto x
	}
	if l2 != 0 {
		goto y
	}
	r = 1
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != 0 {
		goto A
	}
	Z = 2
B:
	aa = j<<1 + Z
	if uint32(d) <= 15 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn315(m, r, d, aa, y-j)
	a = m.M
	c = m.StepsLeft
e:
	B = 1
h:
	if B == 0 {
		h = i
		goto a
	}
	ac = b + 4
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be == 1 {
		goto D
	}
	if s == ad {
		goto E
	}
	af = s
F:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = 40
	*(*uint16)(unsafe.Add(a, uint32(bl+af<<1))) = uint16(bm)
G:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn + 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bo&16 == 0 {
		goto H
	}
	f = C
I:
	D = b + 4
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bq != 1 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah&1024 != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bx = Fn5134(m, b)
	a = m.M
	c = m.StepsLeft
	if bx != 0 {
		goto i
	}
	g = 0
b:
	if g == 0 {
		h = i
		goto a
	}
	bI = 41
	at = b + 4
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bJ == 1 {
		goto K
	}
	if v == au {
		goto L
	}
	aw = v
M:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bQ = 41
	*(*uint16)(unsafe.Add(a, uint32(bP+aw<<1))) = uint16(bQ)
N:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR + ax
	H = ax
j:
	if H == 0 {
		h = i
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ay == az {
		goto O
	}
	if 1073741823 <= uint32(ay-az) {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bY == 1 {
		goto Q
	}
	m.StepsLeft = c - 1
	b0 = Fn5138(m, b, aC, 0)
	a = m.M
	c = m.StepsLeft
	w = b0
f:
	h = w
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aQ) < uint32(l+4) {
		goto R
	}
	P = l
S:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(P+aT))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV + 4
	q = 1
	goto d
R:
	m.StepsLeft = c - 1
	aR = Fn1105(m, O, 4)
	a = m.M
	c = m.StepsLeft
	if aR != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
		P = aS
		goto S
	}
	q = 0
	goto d
p:
	m.StepsLeft = c - 1
	aX = Fn1106(m, O, 4)
	a = m.M
	c = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Q = aY
		goto q
	}
	q = 0
	goto d
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 0 {
		goto T
	}
	T = 2
U:
	p = l<<1 + T
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(a2)
	q = 1
	goto d
T:
	T = S
	goto U
x:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(a5) < uint32(d+j) {
		goto V
	}
	W = j
W:
	if d != 0 {
		goto X
	}
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9 + d
	goto e
V:
	m.StepsLeft = c - 1
	a6 = Fn1105(m, V, d)
	a = m.M
	c = m.StepsLeft
	if a6 != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		W = a7
		goto W
	}
	B = 0
	goto h
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, a8+W, l2, d)
	goto Y
v:
	m.StepsLeft = c - 1
	bb = Fn1106(m, V, d)
	a = m.M
	c = m.StepsLeft
	if bb != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
		X = bc
		goto w
	}
	B = 0
	goto h
y:
	r = l2
	goto z
A:
	Z = Y
	goto B
C:
	if l2 == U {
		goto e
	}
	z = aa
	A = r
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bd)
	ab = A + 1
	if uint32(ab) < uint32(d+r) {
		z = z + 2
		A = ab
		goto Z
	}
	goto e
D:
	if s == ad {
		goto aa
	}
	ae = s
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = 40
	*(*uint8)(unsafe.Add(a, uint32(ae+bh))) = uint8(bi)
	goto G
aa:
	m.StepsLeft = c - 1
	bf = Fn1105(m, ac, 1)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		h = i
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = bg
	goto ab
E:
	m.StepsLeft = c - 1
	bj = Fn1106(m, ac, 1)
	a = m.M
	c = m.StepsLeft
	if bj == 0 {
		h = i
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = bk
	goto F
H:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	ag = Fn5955(m, C, bp)
	a = m.M
	c = m.StepsLeft
	if ag == 0 {
		h = i
		goto a
	}
	f = ag
	goto I
i:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al&64 != 0 {
		goto ac
	}
	t = by
ad:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al&1024 != 0 {
		goto ae
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bD) < uint32(e+k) {
		goto af
	}
	ar = k
ag:
	as = e << 1
	if as != 0 {
		goto ah
	}
ai:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH + e
aj:
	g = 1
	goto b
J:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(bs) < uint32(ai+n) {
		goto ak
	}
	aj = ai
al:
	if n != 0 {
		goto am
	}
an:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw + n
	g = 1
	goto b
ak:
	m.StepsLeft = c - 1
	bt = Fn1105(m, D, n)
	a = m.M
	c = m.StepsLeft
	if bt != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aj = bu
		goto al
	}
	g = 0
	goto b
am:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah&64 != 0 {
		goto ao
	}
	ak = br
ap:
	base.MemoryCopy(m, bv+aj, ak, n)
	goto an
ao:
	ak = f + 8
	goto ap
ac:
	t = f + 8
	goto ad
aq:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bz-k) < uint32(e) {
		goto ar
	}
	am = k
as:
	E = am + e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	if uint32(E) < uint32(k) {
		goto aq
	}
	if t != 0 {
		goto at
	}
	u = 1
au:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an != 0 {
		goto av
	}
	ao = 2
aw:
	ap = k<<1 + ao
	if uint32(e) <= 15 {
		goto ax
	}
	m.StepsLeft = c - 1
	Fn315(m, u, e, ap, E-k)
	a = m.M
	c = m.StepsLeft
	g = 1
	goto b
ar:
	m.StepsLeft = c - 1
	bA = Fn1106(m, D, e)
	a = m.M
	c = m.StepsLeft
	if bA != 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
		am = bB
		goto as
	}
	g = 0
	goto b
at:
	u = t
	goto au
av:
	ao = an
	goto aw
ax:
	if e == 0 {
		goto ay
	}
	F = ap
	G = u
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bC)
	aq = G + 1
	if uint32(aq) < uint32(u+e) {
		F = F + 2
		G = aq
		goto az
	}
	goto aj
ay:
	g = 1
	goto b
af:
	m.StepsLeft = c - 1
	bE = Fn1106(m, D, e)
	a = m.M
	c = m.StepsLeft
	if bE != 0 {
		bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
		ar = bF
		goto ag
	}
	g = 0
	goto b
ah:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, bG+ar<<1, t, as)
	goto ai
K:
	if v == au {
		goto aA
	}
	av = v
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+bM))) = uint8(bI)
	goto N
aA:
	m.StepsLeft = c - 1
	bK = Fn1105(m, at, 1)
	a = m.M
	c = m.StepsLeft
	if bK != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
		av = bL
		goto aB
	}
	H = 0
	goto j
L:
	m.StepsLeft = c - 1
	bN = Fn1106(m, at, 1)
	a = m.M
	c = m.StepsLeft
	if bN != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aw = bO
		goto M
	}
	H = 0
	goto j
O:
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[0])))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+448))
	w = bV
	goto f
P:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+160))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = bW + aA
	aB = 0
	m.StepsLeft = c - 1
	Fn1069(m, o, 129, aB)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = bX - aA
	w = aB
	goto f
Q:
	m.StepsLeft = c - 1
	bZ = Fn5137(m, b, aC, 0)
	a = m.M
	c = m.StepsLeft
	w = bZ
	goto f
k:
	m.StepsLeft = c - 1
	Fn1062(m, aF)
	a = m.M
	c = m.StepsLeft
	goto c
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aE == x {
		goto c
	}
	aF = aE
	goto k
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aD != x {
		aF = aD
		goto k
	}
	goto c
	goto c
}
func Fn6195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, c, h, g, y, l, aG, H, I, aH, aI, z, J, aJ, K, A int32
	var L, n, aK, o, aL, d, N, O, aM, aN, aO, aP, P, aQ, aR, Q int32
	var R, aS, S, aT, B, C, T, p, aU, e, U, V, aV, aW, aX, aY int32
	var W, aZ, a0, X, Y, a1, Z, a2, aa, q, a3, f, ab, ac, a4, a5 int32
	var a6, a7, ad, a8, a9, ae, af, ba, ag, bb, r, bc, ah, bd, ai int32
	var aj, be, ak, al, am, s, an, ao, t, ap, aq, ar, as, u, at, au int64
	var v, av, aw, D, ax, w, ay, az, x, aA, aB int64
	var i, E, aC, j, F, aD, k, G, aE float64
	aF = m.G0
	c = aF - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y == 45 {
		goto h
	}
	I = y - 48
	if uint32(I&255) < 10 {
		K = g
		A = I
		goto e
	}
	if h-g == 3 {
		goto i
	}
j:
	z = g
k:
	if h-z != 8 {
		goto f
	}
	be = *(*int64)(unsafe.Add(a, uint32(z)))
	if be != 8751735898823355977 {
		goto f
	}
l:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = J
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	L = 0
	n = K + 1
	if base.B2i32(A&255 == L)&base.B2i32(h != n) == L {
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aK == 46 {
		goto n
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto a
f:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto a
h:
	l = g + 1
	if h == l {
		goto o
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = aG - 48
	if 10 <= uint32(H&255) {
		z = l
		goto k
	}
	K = l
	A = H
	goto e
o:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
i:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if aH^24910|(aI^78) == 0 {
		goto l
	}
	goto j
g:
	r = l0 + 9
	if y == 45 {
		goto p
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = ai
	goto a
q:
	B = n
	ar = al
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	T = C - 48
	if 10 <= uint32(T&255) {
		goto s
	}
	D = ar*10 + base.I64_extend_i32_u(T)&255
	if uint64(D) < 9007199254740992 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	q = c + 8
	a3 = m.G0
	f = a3 - 48
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	k = Fn1802(m, ab, ac, f+44)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if a4 != ac {
		goto u
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	m.StepsLeft = b - 1
	a5 = Fn1788(m, f+8, k, f+4)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = a6 - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad == a8 {
		goto v
	}
w:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
b:
	m.G0 = f + 48
	goto a
m:
	al = base.I64_extend_i32_u(A) & 255
	if uint32(h) <= uint32(n) {
		aB = al
		goto g
	}
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	o = c + 24
	aL = m.G0
	d = aL - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	i = Fn1802(m, N, O, d+44)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aM != O {
		goto x
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	m.StepsLeft = b - 1
	aN = Fn1788(m, d+8, i, d+4)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	P = aO - aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P == aQ {
		goto y
	}
z:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
c:
	m.G0 = d + 48
	goto a
x:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto c
A:
	ao = base.I64_reinterpret_f64(i)
	t = ao & 9223372036854775807
	Q = base.B2i32(ao < 0)
	ap = 9218868437227405312
	E = float64(0)
	if base.F64_eq(i, E) != 0 {
		goto B
	}
	aC = base.F64_add(base.F64_trunc(i), E)
C:
	if base.B2i32(base.B2i32(uint64(t-1) < 4503599627370495)&Q|base.B2i32(t == ap)|base.B2i32(uint64(ap) < uint64(t))|base.B2i32(uint64(t-4503599627370496) < 9214364837600034816)&Q == 0)&base.F64_eq(aC, i) == 0 {
		goto D
	}
	if base.F64_ge(i, float64(9.007199254740992e+15)) != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(i)
	goto c
y:
	m.StepsLeft = b - 1
	aR = Fn1011(m, N, aN, P)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto A
	}
	goto z
B:
	aC = E
	goto C
D:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = R
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	goto c
E:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = S
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	goto c
s:
	if base.B2i32(C != 101)&base.B2i32(C != 46) != 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
		*(*int64)(unsafe.Add(a, uint32(l0))) = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	p = c + 16
	aU = m.G0
	e = aU - 48
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	j = Fn1802(m, U, V, e+44)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aV != V {
		goto F
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	m.StepsLeft = b - 1
	aW = Fn1788(m, e+8, j, e+4)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	W = aX - aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W == aZ {
		goto G
	}
H:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
d:
	m.G0 = e + 48
	goto a
F:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto d
I:
	au = base.I64_reinterpret_f64(j)
	v = au & 9223372036854775807
	X = base.B2i32(au < 0)
	av = 9218868437227405312
	F = float64(0)
	if base.F64_eq(j, F) != 0 {
		goto J
	}
	aD = base.F64_add(base.F64_trunc(j), F)
K:
	if base.B2i32(base.B2i32(uint64(v-1) < 4503599627370495)&X|base.B2i32(v == av)|base.B2i32(uint64(av) < uint64(v))|base.B2i32(uint64(v-4503599627370496) < 9214364837600034816)&X == 0)&base.F64_eq(aD, j) == 0 {
		goto L
	}
	if base.F64_ge(j, float64(9.007199254740992e+15)) != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(j)
	goto d
G:
	m.StepsLeft = b - 1
	a0 = Fn1011(m, U, aW, W)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto I
	}
	goto H
J:
	aD = F
	goto K
L:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = Y
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	goto d
M:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = Z
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	goto d
t:
	aa = B + 1
	if aa == h {
		aB = D
		goto g
	}
	B = aa
	ar = D
	goto r
u:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto b
N:
	az = base.I64_reinterpret_f64(k)
	x = az & 9223372036854775807
	ae = base.B2i32(az < 0)
	aA = 9218868437227405312
	G = float64(0)
	if base.F64_eq(k, G) != 0 {
		goto O
	}
	aE = base.F64_add(base.F64_trunc(k), G)
P:
	if base.B2i32(base.B2i32(uint64(x-1) < 4503599627370495)&ae|base.B2i32(x == aA)|base.B2i32(uint64(aA) < uint64(x))|base.B2i32(uint64(x-4503599627370496) < 9214364837600034816)&ae == 0)&base.F64_eq(aE, k) == 0 {
		goto Q
	}
	if base.F64_ge(k, float64(9.007199254740992e+15)) != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(k)
	goto b
v:
	m.StepsLeft = b - 1
	a9 = Fn1011(m, ab, a5, ad)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto N
	}
	goto w
O:
	aE = G
	goto P
Q:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = af
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	goto b
R:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = ag
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	goto b
p:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = ah
	goto a
}
func Fn6314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var u, o, F, S, T, U, V, W, X, p int64
	var q float64
	var Y, Z, aG, aH, aa, i, aI, aJ, ab, aK, aL, aM, aN, c, ac, aO int32
	var aP, ad, aQ, aR, aS, aT, aU, aV, aW, aX, aY, r, ae, af, ag, G int32
	var aZ, ah, a0, ai, a1, v, a2, aj, ak, j, a3, a4, al, a5, a6, a7 int32
	var a8, d, am, a9, ba, an, bb, bc, bd, be, bf, bg, bh, bi, bj, s int32
	var ao, ap, aq, H, bk, ar, bl, as, I, e, k, f, w, bm, at, x int32
	var J, y, bn, au, z, K, A, bo, L, B, N, C, bp, av, aw, g int32
	var h, t, ax, bq, D, O, br, ay, az, aA, aB, P, aC, Q, l, n int32
	var E, aD, bs, aE, aF, R int32
	u = -1
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 18446743536838639615 < uint64(o) {
		p = u
		goto f
	}
	if 18446743532543672320 <= uint64(o) {
		goto i
	}
	q = base.F64_reinterpret_i64(o)
	Y = 0
	if base.B2i32(base.F64_ge(q, float64(-9.223372036854776e+18)) == Y)|base.B2i32(9218868437227405311 < uint64(o&9223372036854775807))|(base.B2i32(base.F64_le(q, float64(9.223372036854775e+18)) == Y)|base.F64_ne(q, base.F64_trunc(q))) != 0 {
		p = u
		goto f
	}
	F = base.I64_trunc_sat_f64_s(q)
j:
	if 255 < uint64(F) {
		p = u
		goto f
	}
	Z = base.I32_wrap_i64(F)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG-16))))
	if aH&8 != 0 {
		goto k
	}
	if uint32(l2) <= uint32(l1) {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ak != 0 {
		goto m
	}
	j = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		d = j
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if U&-4294967296 == -515396075520 {
		d = j
		goto a
	}
	al = base.I32_wrap_i64(U)
	if al == 0 {
		d = j
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(al+40)))
	if base.B2i32(V&8 == 0) == 0 {
		goto n
	}
	if V&16 == 0 {
		d = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a5 != 0 {
		d = j
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if a6 != 0 {
		d = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if a7 != 0 {
		d = 1
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(a8 != 0)
a:
	am = d
o:
	if am != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 25489056 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if be == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)+8))))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto p
	}
	ao = 25494368
	if uint32(s) < uint32(ao) {
		goto q
	}
	ap = ao
r:
	if uint32(s) < 25494080 {
		goto s
	}
	aq = ap
t:
	H = base.I32_div_s(s-aq, int32(24))
	if base.B2i32(14 < uint32(H))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(H)%32))&1 == 0) != 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[86])))
	ar = bk
v:
	bl = base.I32_div_u_s(bg-bh, ar)
	as = bl
w:
	if uint32(as) < uint32(l2) {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if W&-4294967296 != -523986010112 {
		goto x
	}
	I = 0
y:
	e = I + l1
	k = base.I32_extend8_s(Z)
	f = l2 - l1
	w = 0
	if base.B2i32(e&3 == w)|base.B2i32(f == w) == w {
		goto z
	}
	g = e
	h = f
	t = base.B2i32(f != w)
g:
	if t == 0 {
		goto h
	}
	ax = k & 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(ax == bq)|base.B2i32(uint32(h) < 4) == 0 {
		goto A
	}
	aC = g
	Q = h
B:
	if Q == 0 {
		goto h
	}
	l = aC
	n = Q
d:
	E = l
	aD = n
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if k&255 == bs {
		goto D
	}
	aE = 1
	aF = aD - aE
	if aF != 0 {
		E = E + aE
		aD = aF
		goto C
	}
h:
	R = 0
E:
	if R != 0 {
		goto F
	}
	X = -1
G:
	p = X
f:
	m.StepsLeft = b
	return p
c:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = base.I64_extend32_s(o)
	goto j
k:
	if uint32(l2) <= uint32(l1) {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aa != 0 {
		goto I
	}
	i = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI-16))))
	if aJ&8 != 0 {
		c = i
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if S&-4294967296 == -515396075520 {
		c = i
		goto b
	}
	ab = base.I32_wrap_i64(S)
	if ab == 0 {
		c = i
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(ab+40)))
	if base.B2i32(T&8 == 0) == 0 {
		goto J
	}
	if T&16 == 0 {
		c = i
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aK != 0 {
		c = i
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aL != 0 {
		c = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aM != 0 {
		c = 1
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(aN != 0)
b:
	ac = c
K:
	if ac != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO-16))))
	if aP&8 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != 25489056 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aT == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto L
	}
	ae = 25494368
	if uint32(r) < uint32(ae) {
		goto M
	}
	af = ae
N:
	if uint32(r) < 25494080 {
		goto O
	}
	ag = af
P:
	G = base.I32_div_s(r-ag, int32(24))
	if base.B2i32(14 < uint32(G))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(G)%32))&1 == 0) != 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[86])))
	ah = aZ
R:
	a0 = base.I32_div_u_s(aV-aW, ah)
	ai = a0
S:
	if uint32(ai) < uint32(l2) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	v = l1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+v))))
	if Z&255 != a2 {
		goto U
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(v)
I:
	ai = aa
	goto S
J:
	ac = 1
	goto K
Q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ah = 1
	goto R
M:
	af = 25494080
	goto N
O:
	ag = 25493792
	goto P
U:
	aj = v + 1
	if l2 != aj {
		v = aj
		goto T
	}
	p = u
	goto f
m:
	as = ak
	goto w
n:
	am = 1
	goto o
u:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ar = 1
	goto v
q:
	ap = 25494080
	goto r
s:
	aq = 25493792
	goto t
x:
	I = base.I32_wrap_i64(W)
	goto y
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bm == k&255 {
		goto V
	}
	at = 1
	x = f - at
	J = 0
	y = e + at
	if base.B2i32(y&3 == J)|base.B2i32(x == J) != 0 {
		g = y
		h = x
		t = base.B2i32(x != J)
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bn == k&255 {
		l = y
		n = x
		goto d
	}
	au = 2
	z = f - au
	K = 0
	A = e + au
	if base.B2i32(A&3 == K)|base.B2i32(z == K) != 0 {
		g = A
		h = z
		t = base.B2i32(z != K)
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bo == k&255 {
		l = A
		n = z
		goto d
	}
	L = 3
	B = f - L
	N = 0
	C = e + L
	if base.B2i32(C&L == N)|base.B2i32(B == N) != 0 {
		g = C
		h = B
		t = base.B2i32(B != N)
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bp == k&255 {
		l = C
		n = B
		goto d
	}
	av = 4
	aw = f - av
	g = e + av
	h = aw
	t = base.B2i32(aw != 0)
	goto g
V:
	l = e
	n = f
	goto d
A:
	D = g
	O = h
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = br ^ ax*16843009
	az = -2139062144
	if (16843008-ay|ay)&az != az {
		l = D
		n = O
		goto d
	}
	aA = 4
	aB = D + aA
	P = O - aA
	if 3 < uint32(P) {
		D = aB
		O = P
		goto W
	}
	aC = aB
	Q = P
	goto B
D:
	R = E
	goto E
F:
	X = base.I64_extend_i32_s(R - I)
	goto G
}
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, h, d, i, j, k, e, f, l, n, o, p, g, q, r int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if 64512 < uint32(a) {
		h = a
		goto b
	}
	if base.I32_extend16_s(a) < 0 {
		goto l
	}
	h = a | -32768
b:
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
	if 64512 < uint32(c) {
		i = c
		goto c
	}
	if base.I32_extend16_s(c) < 0 {
		i = c ^ -1
		goto c
	}
	i = c | -32768
c:
	if uint32(i&65535) <= uint32(h&65535) {
		goto m
	}
	if 64512 < uint32(d) {
		o = d
		goto d
	}
	if base.I32_extend16_s(d) < 0 {
		o = d ^ -1
		goto d
	}
	o = d | -32768
d:
	if 64512 < uint32(a) {
		p = a
		goto e
	}
	if base.I32_extend16_s(a) < 0 {
		p = a ^ -1
		goto e
	}
	p = a | -32768
e:
	if uint32(o&65535) < uint32(p&65535) {
		goto n
	}
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(c)
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
	if 64512 < uint32(g) {
		q = g
		goto f
	}
	if base.I32_extend16_s(g) < 0 {
		goto o
	}
	q = g | -32768
f:
	if 64512 < uint32(c) {
		r = c
		goto g
	}
	if base.I32_extend16_s(c) < 0 {
		r = c ^ -1
		goto g
	}
	r = c | -32768
g:
	if uint32(r&65535) <= uint32(q&65535) {
		goto a
	}
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(g)
p:
	*(*uint16)(unsafe.Add(b, uint32(l2))) = uint16(c)
a:
	return
l:
	h = a ^ -1
	goto b
m:
	if 64512 < uint32(d) {
		j = d
		goto h
	}
	if base.I32_extend16_s(d) < 0 {
		j = d ^ -1
		goto h
	}
	j = d | -32768
h:
	if 64512 < uint32(a) {
		k = a
		goto i
	}
	if base.I32_extend16_s(a) < 0 {
		k = a ^ -1
		goto i
	}
	k = a | -32768
i:
	if uint32(k&65535) <= uint32(j&65535) {
		goto a
	}
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(l2))) = uint16(a)
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if 64512 < uint32(f) {
		l = f
		goto j
	}
	if base.I32_extend16_s(f) < 0 {
		goto q
	}
	l = f | -32768
j:
	if 64512 < uint32(e) {
		n = e
		goto k
	}
	if base.I32_extend16_s(e) < 0 {
		n = e ^ -1
		goto k
	}
	n = e | -32768
k:
	if uint32(n&65535) <= uint32(l&65535) {
		goto a
	}
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(f)
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(e)
	return
q:
	l = f ^ -1
	goto j
n:
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(d)
	goto p
o:
	q = g ^ -1
	goto f
}
func Fn6504(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, c, bD, f, i, ak, al, bE, bF, bG, am, bH, bI, bJ, bK, an int32
	var G, bL, j, ao, ap, t, aq, u, H, ar, as, I, bM, at, au, av int32
	var aw, v, J, K, bN, ax, ay, az, aA, k, L, aB, aC, aD, w, N int32
	var aE, O, P, aF, aG, Q, d, aH, aI, l, aJ, aK, bO, bP, bQ, aL int32
	var bR, bS, bT, bU, aM, R, bV, n, aN, aO, x, aP, y, S, aQ, aR int32
	var T, bW, aS, aT, aU, aV, z, U, V, bX, aW, aX, aY, aZ, o, W int32
	var bY, bZ, a0, a1, b0, a2, a3, X, a4, a5, a6, Y, Z, A, a7, a8 int32
	var e, a9, ba, p, bb, bc, b1, b2, b3, bd, b4, b5, b6, b7, be, aa int32
	var b8, q, bf, bg, B, bh, C, ab, bi, bj, ac, b9, bk, bl, bm, bn int32
	var D, ad, ae, ca, bo, bp, bq, br, r, af, cb, cc, ag, cd, bs, bt int32
	var ah, bu, bv, s, E, ce, cf, cg, F, ch, ci, g, ai, cj, ck, h int32
	var aj, cl int32
	var bw, cm, bx, cn, by, co, bz, cp, cq, bA, cr, bB, cs, ct int64
	bC = m.G0
	c = bC - 16
	m.G0 = c
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bD == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto t
	}
	w = -2
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	O = int32(uint32(w) >> (uint(aE) % 32))
	P = N + O<<2
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	if aF == 0 {
		goto a
	}
	if aF&-2 != w {
		goto f
	}
	if N != 0 {
		goto v
	}
	aG = 0
w:
	Q = N + aG<<2 + O*24
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == aH {
		s = P
		E = Q
		goto e
	}
	aI = 0
	if base.B2i32(d == aI)|base.B2i32(aH == aI) != 0 {
		goto f
	}
	l = 0
	aJ = d & -1048576
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == l {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aL = bQ & 3
y:
	if aL != 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	if bS&16 == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int64)(unsafe.Add(a, uint32(bT-8)))
	if 1 < uint64(by) {
		bz = by
		goto i
	}
	W = 0
j:
	if W == 0 {
		goto f
	}
	cp = *(*int64)(unsafe.Add(a, uint32(c)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bZ = Fn1423(m, bY, c+8)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto z
	}
	cq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cp == cq {
		s = P
		E = Q
		goto e
	}
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = -1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a2 = 32 - b0
	a3 = int32(int64(a1<<(uint(a2)%32)) ^ int64(a1))
	X = a3 & (O + 1)
	a4 = a0 + X<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 0 {
		goto a
	}
	a6 = 2
	Y = a4
	Z = a6
	A = a0 + int32(1)<<(uint(a2)%32)<<(uint(a6)%32) + X*24
	a7 = a5
	a8 = X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7&-2 != w {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == a9 {
		s = Y
		E = A
		goto e
	}
	ba = 0
	if base.B2i32(e == ba)|base.B2i32(a9 == ba) != 0 {
		goto g
	}
	p = 0
	bb = e & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == p {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bd = b3 & 3
C:
	if bd != 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	if b5&16 == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(b6-8)))
	if 1 < uint64(bA) {
		bB = bA
		goto l
	}
	af = 0
m:
	if af == 0 {
		goto g
	}
	cs = *(*int64)(unsafe.Add(a, uint32(c)))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cc = Fn1423(m, cb, c+8)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto D
	}
	ct = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cs == ct {
		s = Y
		E = A
		goto e
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ag != 0 {
		goto E
	}
	bs = 0
F:
	bt = 2
	ah = (Z + a8) & a3
	bu = ag + ah<<(uint(bt)%32)
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		Y = bu
		Z = Z + 1
		A = ag + bs<<(uint(bt)%32) + ah*24
		a7 = bv
		a8 = ah
		goto A
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
D:
	ck = m.G0
	h = ck - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8524949
	aj = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, aj, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	cl = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, cl, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ci = m.G0
	g = ci - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8524949
	ai = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, ai, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, cj, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ai
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = 0
	ak = f & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == i {
		goto G
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f-8)))
	am = bG & 3
H:
	if am != 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if bI&16 == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(bJ-8)))
	if 1 < uint64(bw) {
		bx = bw
		goto o
	}
	L = 0
p:
	if L == 0 {
		goto a
	}
	aB = -2
	cn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aC = base.I32_wrap_i64(cn) * -1640531527
	if uint32(aC) <= 1 {
		goto I
	}
	aD = aC & aB
J:
	w = aD
	goto u
b:
	L = k
	goto p
o:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = bx
	k = 1
	goto b
n:
	if al != 0 {
		goto K
	}
	an = ak + 32
L:
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	bL = *(*int32)(unsafe.Add(a, uint32(G)+1724))
	if bL == 0 {
		goto M
	}
	j = *(*int32)(unsafe.Add(a, uint32(G)+1720))
	ao = -2
	ap = f * -480352335
	if uint32(ap) <= 1 {
		goto N
	}
	t = ap & ao
O:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1712)))
	u = int32(uint32(t) >> (uint(aq) % 32))
	H = *(*int32)(unsafe.Add(a, uint32(j+u<<2)))
	if H == 0 {
		k = i
		goto b
	}
	ar = 32 - aq
	if j != 0 {
		goto P
	}
	as = 0
Q:
	I = j + as<<2
	if t == H&-2 {
		goto R
	}
S:
	at = -1
	au = int32(int64(at<<(uint(ar)%32)) ^ int64(at))
	av = au & (u + 1)
	aw = *(*int32)(unsafe.Add(a, uint32(j+av<<2)))
	if aw == 0 {
		k = i
		goto b
	}
	v = av
	J = aw
	K = 2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == J&-2 {
		goto U
	}
V:
	ax = (v + K) & au
	ay = *(*int32)(unsafe.Add(a, uint32(j+ax<<2)))
	if ay != 0 {
		v = ax
		J = ay
		K = K + 1
		goto T
	}
	k = i
	goto b
G:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<2)+uint32(_consts[87])))
	am = bF
	goto H
K:
	bK = *(*int32)(unsafe.Add(a, uint32(f-8)))
	an = bK & -4
	goto L
M:
	L = 0
	goto p
N:
	t = ao
	goto O
P:
	as = int32(1) << (uint(ar) % 32)
	goto Q
q:
	if uint32(aA) < 2 {
		k = i
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(I+az<<4)+8))
	bx = cm
	goto o
R:
	bM = *(*int32)(unsafe.Add(a, uint32(I+u<<4)))
	if bM == f {
		az = u
		aA = H
		goto q
	}
	goto S
U:
	bN = *(*int32)(unsafe.Add(a, uint32(I+v<<4)))
	if bN == f {
		az = v
		aA = J
		goto q
	}
	goto V
I:
	aD = aB
	goto J
e:
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ce) < 2 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(E) | base.I64_extend_i32_u(s)<<32
	m.StepsLeft = b - 1
	Fn6507(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cg != 0 {
		goto W
	}
	F = 0
X:
	if uint32(F) < 5 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(int32(uint32(F)>>2)) < uint32(ch) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6508(m, l0, int32(uint32(F)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
v:
	aG = int32(1) << (uint(32-aE) % 32)
	goto w
c:
	W = o
	goto j
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = bz
	o = 1
	goto c
h:
	if aK != 0 {
		goto Y
	}
	aM = aJ + 32
Z:
	R = *(*int32)(unsafe.Add(a, uint32(aM)))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+1724))
	if bV == 0 {
		goto aa
	}
	n = *(*int32)(unsafe.Add(a, uint32(R)+1720))
	aN = -2
	aO = d * -480352335
	if uint32(aO) <= 1 {
		goto ab
	}
	x = aO & aN
ac:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1712)))
	y = int32(uint32(x) >> (uint(aP) % 32))
	S = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	if S == 0 {
		o = l
		goto c
	}
	aQ = 32 - aP
	if n != 0 {
		goto ad
	}
	aR = 0
ae:
	T = n + aR<<2
	if x == S&-2 {
		goto af
	}
ag:
	aS = -1
	aT = int32(int64(aS<<(uint(aQ)%32)) ^ int64(aS))
	aU = aT & (y + 1)
	aV = *(*int32)(unsafe.Add(a, uint32(n+aU<<2)))
	if aV == 0 {
		o = l
		goto c
	}
	z = aU
	U = aV
	V = 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == U&-2 {
		goto ai
	}
aj:
	aW = (z + V) & aT
	aX = *(*int32)(unsafe.Add(a, uint32(n+aW<<2)))
	if aX != 0 {
		z = aW
		U = aX
		V = V + 1
		goto ah
	}
	o = l
	goto c
x:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[87])))
	aL = bP
	goto y
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aM = bU & -4
	goto Z
aa:
	W = 0
	goto j
ab:
	x = aN
	goto ac
ad:
	aR = int32(1) << (uint(aQ) % 32)
	goto ae
r:
	if uint32(aZ) < 2 {
		o = l
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(T+aY<<4)+8))
	bz = co
	goto i
af:
	bW = *(*int32)(unsafe.Add(a, uint32(T+y<<4)))
	if bW == d {
		aY = y
		aZ = S
		goto r
	}
	goto ag
ai:
	bX = *(*int32)(unsafe.Add(a, uint32(T+z<<4)))
	if bX == d {
		aY = z
		aZ = U
		goto r
	}
	goto aj
d:
	af = r
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	r = 1
	goto d
k:
	if bc != 0 {
		goto ak
	}
	be = bb + 32
al:
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+1724))
	if b8 == 0 {
		goto am
	}
	q = *(*int32)(unsafe.Add(a, uint32(aa)+1720))
	bf = -2
	bg = e * -480352335
	if uint32(bg) <= 1 {
		goto an
	}
	B = bg & bf
ao:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1712)))
	C = int32(uint32(B) >> (uint(bh) % 32))
	ab = *(*int32)(unsafe.Add(a, uint32(q+C<<2)))
	if ab == 0 {
		r = p
		goto d
	}
	bi = 32 - bh
	if q != 0 {
		goto ap
	}
	bj = 0
aq:
	ac = q + bj<<2
	if B == ab&-2 {
		goto ar
	}
as:
	bk = -1
	bl = int32(int64(bk<<(uint(bi)%32)) ^ int64(bk))
	bm = bl & (C + 1)
	bn = *(*int32)(unsafe.Add(a, uint32(q+bm<<2)))
	if bn == 0 {
		r = p
		goto d
	}
	D = bm
	ad = bn
	ae = 2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == ad&-2 {
		goto au
	}
av:
	bo = (D + ae) & bl
	bp = *(*int32)(unsafe.Add(a, uint32(q+bo<<2)))
	if bp != 0 {
		D = bo
		ad = bp
		ae = ae + 1
		goto at
	}
	r = p
	goto d
B:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[87])))
	bd = b2
	goto C
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(e-8)))
	be = b7 & -4
	goto al
am:
	af = 0
	goto m
an:
	B = bf
	goto ao
ap:
	bj = int32(1) << (uint(bi) % 32)
	goto aq
s:
	if uint32(br) < 2 {
		r = p
		goto d
	}
	cr = *(*int64)(unsafe.Add(a, uint32(ac+bq<<4)+8))
	bB = cr
	goto l
ar:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac+C<<4)))
	if b9 == e {
		bq = C
		br = ab
		goto s
	}
	goto as
au:
	ca = *(*int32)(unsafe.Add(a, uint32(ac+D<<4)))
	if ca == e {
		bq = D
		br = ad
		goto s
	}
	goto av
E:
	bs = int32(1) << (uint(32-cd) % 32)
	goto F
W:
	F = int32(1) << (uint(32-cf) % 32)
	goto X
}
func Fn6507(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, g, u, aI, o, e, h, aJ, aK, J, aL, aM, aN, K, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, L, i, aW, aX, c, aY, j, N, v, O int32
	var p, P, Q, R, S, w, T, U, V, aZ, W, X, Y, Z, aa, x int32
	var y, z, ab, a0, ac, ad, ae, A, B, af, a1, a2, ag, ah, a3, a4 int32
	var q, a5, a6, ai, r, f, k, a7, a8, aj, a9, ba, bb, ak, bc, bd int32
	var be, bf, bg, bh, bi, bj, al, l, bk, bl, d, bm, n, am, C, an int32
	var s, ao, ap, aq, ar, D, as, at, au, bn, av, aw, ax, ay, az, E int32
	var F, G, aA, bo, aB, aC, aD, H, I, aE, bp, bq, aF, aG, br, bs int32
	var t, bt, bu int32
	_, _ = a5, bt
	aH = m.G0
	g = aH - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aI&1 != 0 {
		goto g
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if f == ai {
		goto c
	}
	k = f & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f-8)))
	aj = a8 & -4
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)+8))))
	if ba == 0 {
		goto c
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bb)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if bc == 1 {
		goto j
	}
k:
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bh, f, bj)
	a = m.M
	b = m.StepsLeft
c:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if bk != 1 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if r == bl {
		goto l
	}
	d = l + 128
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bm == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = -2
	C = *(*int32)(unsafe.Add(a, uint32(g+12)))
	an = C * -480352335
	if uint32(an) <= 1 {
		goto m
	}
	s = an & am
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = int32(uint32(s) >> (uint(ao) % 32))
	aq = ap << 2
	ar = n + aq
	D = *(*int32)(unsafe.Add(a, uint32(ar)))
	if D == 0 {
		goto a
	}
	as = 32 - ao
	if n != 0 {
		goto o
	}
	at = 0
p:
	au = n + at<<2
	if s == D&-2 {
		goto q
	}
r:
	av = -1
	aw = int32(int64(av<<(uint(as)%32)) ^ int64(av))
	ax = aw & (ap + 1)
	ay = n + ax<<2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 0 {
		goto a
	}
	E = 2
	F = az
	G = ax
	aA = ay
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == F&-2 {
		goto t
	}
u:
	aB = (E + G) & aw
	aC = n + aB<<2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		E = E + 1
		F = aD
		G = aB
		aA = aC
		goto s
	}
a:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu - 1
	m.G0 = g + 16
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if e == 0 {
		goto d
	}
	h = e & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e-8)))
	J = aK & -4
w:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	if aM == 0 {
		goto d
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aN)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if aO == 1 {
		goto x
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, aT, e, aV)
	a = m.M
	b = m.StepsLeft
d:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(L&-1048576)))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aW != 1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if o == aX {
		goto z
	}
	c = i + 128
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = -2
	v = *(*int32)(unsafe.Add(a, uint32(g+8)))
	O = v * -480352335
	if uint32(O) <= 1 {
		goto A
	}
	p = O & N
B:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = int32(uint32(p) >> (uint(P) % 32))
	R = Q << 2
	S = j + R
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	if w == 0 {
		goto b
	}
	T = 32 - P
	if j != 0 {
		goto C
	}
	U = 0
D:
	V = j + U<<2
	if p == w&-2 {
		goto E
	}
F:
	W = -1
	X = int32(int64(W<<(uint(T)%32)) ^ int64(W))
	Y = X & (Q + 1)
	Z = j + Y<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto b
	}
	x = 2
	y = aa
	z = Y
	ab = Z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == y&-2 {
		goto H
	}
I:
	ac = (x + z) & X
	ad = j + ac<<2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		x = x + 1
		y = ae
		z = ac
		ab = ad
		goto G
	}
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6 + 1
	goto a
v:
	J = h + 32
	goto w
x:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+172)))
	if aQ != aS {
		goto d
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 0
	goto b
A:
	p = N
	goto B
C:
	U = int32(1) << (uint(T) % 32)
	goto D
e:
	if uint32(A) < 2 {
		goto b
	}
	if A&1 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = 1
	ah = a2 - ag
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 != 0 {
		goto L
	}
	q = 0
M:
	if base.B2i32(uint32(q) < 5)|base.B2i32(uint32(int32(uint32(q)>>2)) < uint32(ah)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn1135(m, c, int32(uint32(q)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(R+V)))
	if aZ == v {
		A = w
		B = S
		goto e
	}
	goto F
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(V+z<<2)))
	if a0 == v {
		A = y
		B = ab
		goto e
	}
	goto I
J:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1 + af
	goto K
L:
	q = ag << (uint(32-a3) % 32)
	goto M
h:
	aj = k + 32
	goto i
j:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if be != bg {
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = 0
	goto a
m:
	s = am
	goto n
o:
	at = int32(1) << (uint(as) % 32)
	goto p
f:
	if uint32(H) < 2 {
		goto a
	}
	if H&1 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
O:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = 1
	aG = bq - aF
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs != 0 {
		goto P
	}
	t = 0
Q:
	if base.B2i32(uint32(t) < 5)|base.B2i32(uint32(int32(uint32(t)>>2)) < uint32(aG)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn1135(m, d, int32(uint32(t)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
q:
	bn = *(*int32)(unsafe.Add(a, uint32(aq+au)))
	if bn == C {
		H = D
		I = ar
		goto f
	}
	goto r
t:
	bo = *(*int32)(unsafe.Add(a, uint32(au+G<<2)))
	if bo == C {
		H = F
		I = aA
		goto f
	}
	goto u
N:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp + aE
	goto O
P:
	t = aF << (uint(32-br) % 32)
	goto Q
}
func Fn6513(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, r, g, e, D, a4, Y, a5, Z, s, t, aa, a6, h, u, a7 int32
	var E, a8, a9, ba, bb, bc, bd, be, bf, bg, i, v, bh, F, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, ab, ac, br, bs, bt, G, bu, ad, w int32
	var k, ae, bv, af, l, bw, bx, c, by, n, ag, H, ah, x, ai, aj int32
	var ak, al, I, am, an, ao, bz, ap, aq, ar, as, at, J, K, L, au int32
	var bA, av, aw, ax, N, O, ay, bB, bC, az, aA, bD, bE, y, bF, aB int32
	var bG, z, P, Q, bH, bI, aC, j, A, aD, bJ, f, o, bK, bL, aE int32
	var bM, bN, bO, aF, bP, bQ, bR, bS, bT, bU, bV, aG, p, bW, bX, d int32
	var bY, q, aH, R, aI, B, aJ, aK, aL, aM, S, aN, aO, aP, bZ, aQ int32
	var aR, aS, aT, aU, T, U, V, aV, b0, aW, aX, aY, W, X, aZ, b1 int32
	var b2, a0, a1, b3, b4, C, b5, a2 int32
	_, _ = bF, b5
	a3 = m.G0
	r = a3 - 16
	m.G0 = r
	g = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if g != 0 {
		goto h
	}
i:
	m.G0 = r + 16
	m.StepsLeft = b
	return
h:
	e = g + 8
	D = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if D != 0 {
		goto j
	}
k:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 0
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(ac)
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bs != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if G != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(g)+108)) = 0
	bG = m.G0
	z = bG - 16
	m.G0 = z
	P = g + 120
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if Q != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(P)+20)) = 0
	m.G0 = z + 16
	goto i
j:
	a4 = m.G1
	Y = a4 + 172
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	Z = int32(1) << (uint(32-a5) % 32)
	s = D
	t = D + Z<<2
	aa = Z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(a6) < 2 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if h == 0 {
		goto d
	}
	u = h & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a7 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+32))
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a8 == 0 {
		goto d
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(a9)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if ba == 1 {
		goto s
	}
t:
	be = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, be, h, bg)
	a = m.M
	b = m.StepsLeft
d:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		goto c
	}
	v = i & -1048576
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if bh != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if bi == 0 {
		goto c
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bj)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if bk == 1 {
		goto u
	}
v:
	bo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bo, i, bq)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	ab = aa - 1
	if ab != 0 {
		s = s + 4
		t = t + 8
		aa = ab
		goto r
	}
	goto k
s:
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bc != bd {
		goto d
	}
	goto t
u:
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bm != bn {
		goto c
	}
	goto v
l:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bt)
	goto m
n:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	ad = int32(1) << (uint(32-bu) % 32)
	w = G
	k = ad<<2 + G + 16
	ae = ad
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bv) < 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if bw != 1 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if bx == k {
		goto x
	}
	c = l + 128
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = -2
	H = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ah = H * -480352335
	if uint32(ah) <= 1 {
		goto y
	}
	x = ah & ag
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aj = int32(uint32(x) >> (uint(ai) % 32))
	ak = aj << 2
	al = n + ak
	I = *(*int32)(unsafe.Add(a, uint32(al)))
	if I == 0 {
		goto a
	}
	am = 32 - ai
	if n != 0 {
		goto A
	}
	an = 0
B:
	ao = n + an<<2
	if x == I&-2 {
		goto C
	}
D:
	ap = -1
	aq = int32(int64(ap<<(uint(am)%32)) ^ int64(ap))
	ar = aq & (aj + 1)
	as = n + ar<<2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto a
	}
	J = 2
	K = at
	L = ar
	au = as
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == K&-2 {
		goto F
	}
G:
	av = (J + L) & aq
	aw = n + av<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		J = J + 1
		K = ax
		L = av
		au = aw
		goto E
	}
a:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aB = ae - 1
	if aB != 0 {
		w = w + 4
		k = k + 24
		ae = aB
		goto w
	}
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = 0
	goto a
y:
	x = ag
	goto z
A:
	an = int32(1) << (uint(am) % 32)
	goto B
f:
	if uint32(N) < 2 {
		goto a
	}
	if N&1 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
I:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 1
	aA = bC - az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE != 0 {
		goto J
	}
	y = 0
K:
	if base.B2i32(uint32(y) < 5)|base.B2i32(uint32(int32(uint32(y)>>2)) < uint32(aA)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn1135(m, c, int32(uint32(y)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
C:
	bz = *(*int32)(unsafe.Add(a, uint32(ak+ao)))
	if bz == H {
		N = I
		O = al
		goto f
	}
	goto D
F:
	bA = *(*int32)(unsafe.Add(a, uint32(ao+L<<2)))
	if bA == H {
		N = K
		O = au
		goto f
	}
	goto G
H:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ay
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bB + ay
	goto I
J:
	y = az << (uint(32-bD) % 32)
	goto K
p:
	bH = m.G1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	aC = int32(1) << (uint(32-bI) % 32)
	j = Q + aC<<2
	A = Q
	aD = aC
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bJ) < 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if f == 0 {
		goto e
	}
	o = f & -1048576
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f-8)))
	aE = bL & -4
N:
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM)+8))))
	if bN == 0 {
		goto e
	}
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bO)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if bP == 1 {
		goto O
	}
P:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bT, f, bV)
	a = m.M
	b = m.StepsLeft
e:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(aG&-1048576)))
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if bW != 1 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if bX == j {
		goto Q
	}
	d = p + 128
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bY == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = -2
	R = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aI = R * -480352335
	if uint32(aI) <= 1 {
		goto R
	}
	B = aI & aH
S:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aK = int32(uint32(B) >> (uint(aJ) % 32))
	aL = aK << 2
	aM = q + aL
	S = *(*int32)(unsafe.Add(a, uint32(aM)))
	if S == 0 {
		goto b
	}
	aN = 32 - aJ
	if q != 0 {
		goto T
	}
	aO = 0
U:
	aP = q + aO<<2
	if B == S&-2 {
		goto V
	}
W:
	aQ = -1
	aR = int32(int64(aQ<<(uint(aN)%32)) ^ int64(aQ))
	aS = aR & (aK + 1)
	aT = q + aS<<2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		goto b
	}
	T = 2
	U = aU
	V = aS
	aV = aT
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == U&-2 {
		goto Y
	}
Z:
	aW = (T + V) & aR
	aX = q + aW<<2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		T = T + 1
		U = aY
		V = aW
		aV = aX
		goto X
	}
b:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	a2 = aD - 1
	if a2 != 0 {
		j = j + 24
		A = A + 4
		aD = a2
		goto L
	}
	goto q
M:
	aE = o + 32
	goto N
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+68))
	bS = *(*int32)(unsafe.Add(a, uint32(bH+172)))
	if bR != bS {
		goto e
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = 0
	goto b
R:
	B = aH
	goto S
T:
	aO = int32(1) << (uint(aN) % 32)
	goto U
g:
	if uint32(W) < 2 {
		goto b
	}
	if W&1 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = 1
	a1 = b2 - a0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 != 0 {
		goto ac
	}
	C = 0
ad:
	if base.B2i32(uint32(C) < 5)|base.B2i32(uint32(int32(uint32(C)>>2)) < uint32(a1)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	b5 = Fn1135(m, d, int32(uint32(C)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(aL+aP)))
	if bZ == R {
		W = S
		X = aM
		goto g
	}
	goto W
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP+V<<2)))
	if b0 == R {
		W = U
		X = aV
		goto g
	}
	goto Z
aa:
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b1 + aZ
	goto ab
ac:
	C = a0 << (uint(32-b3) % 32)
	goto ad
}
func Fn6525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, H, I, J int64
	var q, t, u, K, L float64
	var k, h, N, ao, ap, O, aq, P, g, ar, Q, f, l, R, S, i int32
	var r, as, T, at, U, au, av, V, aw, W, v, w, x, X, Y, Z int32
	var aa, ax, y, ay, ab, az, aA, ac, z, A, B, ad, ae, af, ag, s int32
	var n, o, p, ah, j, aB, aC, aD, aE, aF, C, ai, aG, D, aj, E int32
	var F, G, ak, al, am, an, c int32
	_ = aF
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	q = base.F64_reinterpret_i64(d)
	if base.B2i32(uint64(d) <= 18446743528248705023)&base.F64_ne(q, q) == 0 {
		goto g
	}
	t = base.F64_reinterpret_i64(e)
	if base.B2i32(18446743528248705023 < uint64(e))|base.F64_eq(t, t) != 0 {
		u = t
		goto d
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(c)
	m.StepsLeft = b
	return 1
d:
	H = -549755813889
	if base.B2i32(uint64(d) <= uint64(H))&base.B2i32(uint64(e) <= uint64(H))|base.B2i32(uint64(e^d) < 4294967296) == 0 {
		goto h
	}
	J = d & -4294967296
	if J == -489626271744 {
		goto i
	}
	if uint64(d) <= 18446743528248705023 {
		goto j
	}
	if J == -493921239040 {
		goto k
	}
	c = base.B2i32(e == d)
	goto a
g:
	u = base.F64_reinterpret_i64(e)
	goto d
h:
	I = -536870912001
	if base.B2i32(uint64(I) < uint64(d))|base.B2i32(uint64(I) < uint64(e)) != 0 {
		c = 0
		goto a
	}
	if uint64(d) < 18446743528248705024 {
		goto l
	}
	K = base.F64_convert_i32_s(base.I32_wrap_i64(d))
m:
	if uint64(e) < 18446743528248705024 {
		goto n
	}
	L = base.F64_convert_i32_s(base.I32_wrap_i64(e))
o:
	c = base.F64_eq(K, L)
	goto a
l:
	K = q
	goto m
n:
	L = u
	goto o
i:
	k = base.I32_wrap_i64(d)
	h = base.I32_wrap_i64(e)
	if k == h {
		goto p
	}
	N = 0
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ao != ap {
		c = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O&8 != 0 {
		goto q
	}
r:
	if O&16 != 0 {
		g = k
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn5955(m, k, l0)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		g = P
		goto e
	}
	m.StepsLeft = b
	return 0
p:
	c = 1
	goto a
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aq&8 != 0 {
		c = N
		goto a
	}
	goto r
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ar&16 != 0 {
		f = h
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		f = Q
		goto f
	}
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	R = 1024
	S = l & R
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r&R == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r&64 != 0 {
		goto t
	}
	y = ax
u:
	if S != 0 {
		goto v
	}
	if i == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l&64 != 0 {
		goto x
	}
	ac = aA
y:
	z = ac
	A = i - 1
	B = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	af = base.B2i32(ad == ae)
	if ad != ae {
		s = af
		goto c
	}
	ag = 1
	if A != 0 {
		z = z + 2
		A = A - ag
		B = B + ag
		goto z
	}
	s = af
c:
	n = s
b:
	c = n
	goto a
s:
	if S == 0 {
		goto A
	}
	if i == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l&64 != 0 {
		goto C
	}
	V = av
D:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r&64 != 0 {
		goto E
	}
	W = aw
F:
	v = W
	w = i - 1
	x = V
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Z = base.B2i32(X == Y)
	if X != Y {
		s = Z
		goto c
	}
	aa = 1
	if w != 0 {
		v = v + 2
		w = w - aa
		x = x + aa
		goto G
	}
	s = Z
	goto c
A:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r&64 != 0 {
		goto H
	}
	T = as
I:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l&64 != 0 {
		goto J
	}
	U = at
K:
	m.StepsLeft = b - 1
	au = Fn1011(m, T, U, i<<1)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(au == 0)
	goto b
H:
	T = g + 8
	goto I
J:
	U = f + 8
	goto K
B:
	n = 1
	goto b
C:
	V = f + 8
	goto D
E:
	W = g + 8
	goto F
t:
	y = g + 8
	goto u
v:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l&64 != 0 {
		goto L
	}
	ab = ay
M:
	m.StepsLeft = b - 1
	az = Fn1011(m, y, ab, i)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(az == 0)
	goto b
L:
	ab = f + 8
	goto M
w:
	n = 1
	goto b
x:
	ac = f + 8
	goto y
j:
	c = base.F64_eq(q, u)
	goto a
k:
	o = base.I32_wrap_i64(d)
	p = base.I32_wrap_i64(e)
	if o == p {
		c = 1
		goto a
	}
	ah = 0
	j = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if j != aB {
		c = ah
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if (aC^aD)&8 != 0 {
		c = ah
		goto a
	}
	if j == 0 {
		c = 1
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aF = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto N
	}
	C = aE
O:
	if C != 0 {
		goto P
	}
	ai = 4
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(j) < 3 {
		goto R
	}
	D = aG
S:
	if D != 0 {
		goto T
	}
	aj = 4
U:
	E = aj
	F = ai
	G = j - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = base.B2i32(ak == al)
	if ak != al {
		c = am
		goto a
	}
	an = 4
	if G != 0 {
		E = E + an
		F = F + an
		G = G - 1
		goto V
	}
	c = am
	goto a
N:
	C = p + 8
	goto O
P:
	ai = C
	goto Q
R:
	D = o + 8
	goto S
T:
	aj = D
	goto U
}
func Fn6719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, q, r, s, ai, t, u, c, v, w, x, y int32
	var g, z, A, h, B, i, j, C, aj, D, E, F, ak, al, am, G int32
	var an, H, ao, ap, I, J, aq, k, K, L, ar, N, O, P, as, Q int32
	var R, d, S, T, U, V, l, W, X, n, Y, o, p, Z, at, aa int32
	var ab, ac, au, av, aw, ax, ad, ay, e int32
	f = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ae) < 2 {
		e = f
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = 32 - ap
	J = int32(1) << (uint(I) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq != 0 {
		goto e
	}
	k = 0
f:
	if uint32(H+ao) < uint32(int32(uint32(k*3)>>2)) {
		goto a
	}
	K = 2
	if uint32(H) < uint32(int32(uint32(k)>>(uint(K)%32))) {
		goto g
	}
	L = J
h:
	m.StepsLeft = b - 1
	ar = Fn3768(m, l0, L)
	a = m.M
	b = m.StepsLeft
	switch ar - 1 {
	case 0:
		goto i
	case 1:
		e = f
		goto b
	default:
	}
a:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ad = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay + ad
	e = ad
b:
	m.StepsLeft = b
	return e
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ah = Fn3768(m, l0, int32(1)<<(uint(32-ag)%32))
	a = m.M
	b = m.StepsLeft
	if ah == 2 {
		e = f
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = 32 - q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(uint32(ai) >> (uint(q) % 32))
	u = 2
	c = s + t<<(uint(u)%32)
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(v) < uint32(u) {
		goto j
	}
	x = -1
	y = c
	g = 1
	z = t
	A = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = A | h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = (g + z) & int32(int64(x<<(uint(r)%32))^int64(x))
	j = B + i<<2
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(h) < uint32(C) {
		y = j
		g = g + h
		z = i
		A = C
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	D = 2
	E = j
	F = B + int32(1)<<(uint(32-aj)%32)<<(uint(D)%32) + i<<(uint(D)%32)
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto a
j:
	if s != 0 {
		goto m
	}
	w = 0
n:
	E = c
	F = c + w<<2
	goto l
m:
	w = int32(1) << (uint(r) % 32)
	goto n
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am - G
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an | G
	goto a
e:
	k = J
	goto f
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = 32 - N
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = int32(uint32(as) >> (uint(N) % 32))
	R = 2
	d = P + Q<<(uint(R)%32)
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(S) < uint32(R) {
		goto o
	}
	U = -1
	V = d
	l = 1
	W = Q
	X = S
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = X | n
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = (l + W) & int32(int64(U<<(uint(O)%32))^int64(U))
	p = Y + o<<2
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(n) < uint32(Z) {
		V = p
		l = l + n
		W = o
		X = Z
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aa = 2
	ab = p
	ac = Y + int32(1)<<(uint(32-at)%32)<<(uint(aa)%32) + o<<(uint(aa)%32)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto a
g:
	L = K << (uint(I) % 32)
	goto h
o:
	if P != 0 {
		goto r
	}
	T = 0
s:
	ab = d
	ac = d + T<<2
	goto q
r:
	T = int32(1) << (uint(O) % 32)
	goto s
}
func Fn6744(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var z, b, r, A, B, C, s, l, n, D, t, f, E, h, o, i int32
	var p, j, F, G, q, u, c, d, v, w, x, g, y, H, k, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	z = m.G0
	b = z + -64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == A {
		goto c
	}
	s = r
d:
	l = 1
	n = s + l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = 56
	f = D + n*t - t
	J = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E != 0 {
		g = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		g = l
		goto a
	}
	o = 56
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != o {
		goto f
	}
	if i == 56 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 56
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	j = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	q = 1
	if h == q {
		g = q
		goto a
	}
	u = 56
	c = j + h*u - u
	d = j
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	R = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	v = 56
	w = d + v
	x = c - v
	if uint32(w) < uint32(x) {
		c = x
		d = w
		goto h
	}
	g = q
a:
	m.G0 = b - -64
	m.StepsLeft = e
	return g
e:
	y = 0
	H = m.G0
	k = H - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	m.StepsLeft = e - 1
	I = Fn10873(m, 8584077, k)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = I
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = e - 1
	B = Fn2043(m, l0+16)
	a = m.M
	e = m.StepsLeft
	if B == 0 {
		g = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = C
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	goto g
f:
	if i != 56 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	j = o
	goto b
}
func Fn6793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, o, p, A, B, d, q, r, h, s, C, t, D, e, E int32
	var u, F, G, H, I, J, K, L, v, N, f, w, x, O, P, Q int32
	var g, i, R, S, T, U, j, k, l int32
	var n, y int64
	z = m.G0
	b = z - 48
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = n & -4294967296
	if y == -498216206336 {
		goto f
	}
	if n&-17179869184 == -532575944704 {
		goto g
	}
	m.StepsLeft = c - 1
	B = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	d = B
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if d == 0 {
		goto i
	}
	h = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	s = 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + s
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.B2i32(e == 25515568)|base.B2i32(e == 25515592) != 0 {
		f = e
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if E&48 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if N == 0 {
		goto a
	}
	f = e
b:
	if base.B2i32(f == 25515568)|base.B2i32(f == 25515592) == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	P = Fn6755(m, l0, h, 1)
	a = m.M
	c = m.StepsLeft
	g = P
c:
	if g == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -489626271744
	i = 1
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = U
	k = i
	l = T
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	m.G0 = b + 48
	m.StepsLeft = c
	return k
f:
	d = base.I32_wrap_i64(n)
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8428180
	if y == -532575944704 {
		goto m
	}
	o = 8529440
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = 16
	m.StepsLeft = c - 1
	Fn11038(m, l0, p, b+p, 1)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	j = A
	k = 0
	l = l0 + 12
	goto e
m:
	o = 8480040
	goto n
i:
	j = r
	k = 0
	l = q
	goto e
a:
	m.StepsLeft = c - 1
	Q = Fn1815(m, l0, h)
	a = m.M
	c = m.StepsLeft
	g = Q
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+132))
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, u, d)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = L
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if w == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if x != 0 {
		m.StepsLeft = c - 1
		O = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, 1)
		a = m.M
		c = m.StepsLeft
		g = O
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b))) = 8471581
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	i = 0
	goto d
l:
	i = 0
	goto d
}
func Fn6873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, t, o, u, p, L, f, g, N, e, k, O, v, w int32
	var q, P, x, y, Q, z, A, r, R, B, C, s, l, D, E, F int32
	var i, S, d, G, h, T, U, H, V, W, X, Y, I int32
	var Z, n, j, aa, ab int64
	J = m.G0
	c = J - 16
	m.G0 = c
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	if Z&-17179869184 == -532575944704 {
		goto g
	}
	m.StepsLeft = b - 1
	V = Fn6871(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = V
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return I
a:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	I = 0
	goto h
e:
	m.StepsLeft = b - 1
	Fn6735(m, l0, l1, l2, t)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	m.StepsLeft = b - 1
	W = Fn6727(m, l0, l3, t)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto a
	}
	goto e
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	t = c + 12
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	j = n & -4294967296
	if j <= -489626271745 {
		goto i
	}
	if j == -485331304448 {
		goto j
	}
	if j != -489626271744 {
		goto c
	}
	o = base.I32_wrap_i64(n)
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if u&8 == 0 {
		goto k
	}
	f = u
	g = o
l:
	if f&512 == 0 {
		i = g
		goto b
	}
	if f&2048 != 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f&64 != 0 {
		goto n
	}
	e = N
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f&1024 != 0 {
		goto p
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	z = (Q + 208) & 255
	if uint32(k) < 2 {
		l = z
		goto d
	}
	A = z
	r = e + 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	B = A*10 + (R+208)&255
	C = r + 2
	if uint32(C) < uint32(e+k<<1) {
		A = B
		r = C
		goto q
	}
	s = B
r:
	if s < 0 {
		i = g
		goto b
	}
	l = s
d:
	D = 1
	i = l<<(uint(D)%32) | D
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	goto e
s:
	S = m.G0
	d = S - 48
	m.G0 = d
	if l2 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, l2, l1, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn1015(m, h, 8529440)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 19, d+16)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = d + 48
	goto a
j:
	i = base.I32_wrap_i64(n) | 4
	goto b
x:
	E = base.I32_wrap_i64(n)
	if E < 0 {
		goto c
	}
	F = 1
	i = E<<(uint(F)%32) | F
	goto b
i:
	if j == -541165879296 {
		goto x
	}
	if j == -498216206336 {
		goto s
	}
	goto c
k:
	m.StepsLeft = b - 1
	p = Fn6706(m, l0, o)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	f = L
	g = p
	goto l
m:
	l = int32(uint32(f) >> 16)
	goto d
n:
	e = g + 8
	goto o
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = (O - 48) & 255
	if uint32(k) < 2 {
		l = v
		goto d
	}
	w = v
	q = e + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = w*10 + (P-48)&255
	y = q + 1
	if uint32(y) < uint32(e+k) {
		w = x
		q = y
		goto y
	}
	s = x
	goto r
t:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8428180
	if aa<<32 == -532575944704 {
		goto z
	}
	G = 8529440
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Fn1069(m, l0, 16, d)
	a = m.M
	b = m.StepsLeft
	goto f
z:
	G = 8480040
	goto A
B:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	if ab<<32 == -532575944704 {
		goto C
	}
	H = 8529440
D:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	m.StepsLeft = b - 1
	Fn1071(m, l0, 53, d+32)
	a = m.M
	b = m.StepsLeft
	goto w
u:
	m.StepsLeft = b - 1
	U = Fn1015(m, h, 8480040)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto B
	}
	goto v
C:
	H = 8480040
	goto D
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, ah, ai, aj, t, u, v, ak, w, x, c, y, z, A, B int32
	var h, C, D, i, E, j, k, F, al, G, l, H, I, am, an, J int32
	var ao, ap, K, aq, ar, L, N, as, n, O, P, at, Q, R, S, au int32
	var T, U, d, V, W, X, Y, o, Z, aa, p, ab, q, r, ac, av int32
	var ad, s, ae, e, aw, ax, ay, az, af, aA, f int32
	g = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ag) < 2 {
		f = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if am == 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = 32 - ar
	N = int32(1) << (uint(L) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != 0 {
		goto e
	}
	n = 0
f:
	if uint32(K+aq) < uint32(int32(uint32(n*3)>>2)) {
		e = I
		goto b
	}
	O = 2
	if uint32(K) < uint32(int32(uint32(n)>>(uint(O)%32))) {
		goto g
	}
	P = N
h:
	m.StepsLeft = b - 1
	at = Fn1135(m, l0, P)
	a = m.M
	b = m.StepsLeft
	if at == 2 {
		f = g
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = 32 - Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(uint32(au) >> (uint(Q) % 32))
	U = 2
	d = S + T<<(uint(U)%32)
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(V) < uint32(U) {
		goto i
	}
	X = -1
	Y = d
	o = 1
	Z = T
	aa = V
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa | p
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = (o + Z) & int32(int64(X<<(uint(R)%32))^int64(X))
	r = ab + q<<2
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(p) < uint32(ac) {
		Y = r
		o = o + p
		Z = q
		aa = ac
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = 2
	s = r
	ae = ab + int32(1)<<(uint(32-av)%32)<<(uint(ad)%32) + q<<(uint(ad)%32)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	e = s
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az
	af = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA + af
	f = af
a:
	m.StepsLeft = b
	return f
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	aj = Fn1135(m, l0, int32(1)<<(uint(32-ai)%32))
	a = m.M
	b = m.StepsLeft
	if aj == 2 {
		f = g
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = 32 - t
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(uint32(ak) >> (uint(t) % 32))
	x = 2
	c = v + w<<(uint(x)%32)
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(y) < uint32(x) {
		goto l
	}
	A = -1
	B = c
	h = 1
	C = w
	D = y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = D | i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = (h + C) & int32(int64(A<<(uint(u)%32))^int64(A))
	k = E + j<<2
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(i) < uint32(F) {
		B = k
		h = h + i
		C = j
		D = F
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	G = 2
	l = k
	H = E + int32(1)<<(uint(32-al)%32)<<(uint(G)%32) + j<<(uint(G)%32)
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	e = l
	goto b
l:
	if v != 0 {
		goto o
	}
	z = 0
p:
	l = c
	H = c + z<<2
	goto n
o:
	z = int32(1) << (uint(u) % 32)
	goto p
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an - J
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao | J
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = ap
	goto b
e:
	n = N
	goto f
g:
	P = O << (uint(L) % 32)
	goto h
i:
	if S != 0 {
		goto q
	}
	W = 0
r:
	s = d
	ae = d + W<<2
	goto k
q:
	W = int32(1) << (uint(R) % 32)
	goto r
}
func Fn6982(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, q, f, g, k, c, d, H, r, s, t, e, u, I, J, K int32
	var L, l, v, n, w, N, x, O, y, z, P, o, A, Q, h, i int32
	var R, p, S, T, U, V, W, X, Y, Z, aa, B, ab, C int32
	var D, E, j, F int64
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 16
	f = G - q
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int64)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	c = f - int32(uint32(k)>>18)&16376
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_wrap_i64(E) & 2097151
	d = int32(uint32(k) >> 21)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + base.I32_wrap_i64(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + q
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H + d
	if uint32(k) < 2097152 {
		goto b
	}
	r = 3
	s = d & r
	t = 0
	if uint32(r) <= uint32(d-1) {
		goto d
	}
	v = t
e:
	n = v << 3
	w = s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(N+n))) = -523986010112
	x = w - 1
	if x != 0 {
		n = n + 8
		w = x
		goto f
	}
b:
	m.StepsLeft = b - 1
	Fn1177(m, l0, 0, d, g)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = O - 16
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(g) < uint32(z) {
		goto g
	}
	C = y
h:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	m.StepsLeft = b
	return
d:
	e = 24
	u = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = -523986010112
	*(*int64)(unsafe.Add(a, uint32(I+e-24))) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(J+e-16))) = j
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(K+e-8))) = j
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(L+e))) = j
	l = u + 4
	if d&2044 != l {
		e = e + 32
		u = l
		goto i
	}
	if s == 0 {
		goto b
	}
	v = l
	goto e
g:
	P = m.G1
	o = g << 3
	A = z - g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int64)(unsafe.Add(a, uint32(Q+o)))
	if uint64(F) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(F)
	i = h & -1048576
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+32))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if S == 0 {
		goto a
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(T)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if U == 1 {
		goto k
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, Y, h, aa)
	a = m.M
	b = m.StepsLeft
a:
	B = A - 1
	if B != 0 {
		o = o + 8
		A = B
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = ab - 16
	goto h
k:
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if W != X {
		goto a
	}
	goto c
	goto c
}
func Fn7007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, V, b, W, s, t, X, Y, g, k, l, Z, aa, u, ab, v int32
	var ac, w, x, y, z, A, ad, ae, e, af, f, ag, ah, n, o, ai int32
	var aj, B, ak, C, D, al, am, p, an, q, ao, ap, aq, ar, d, E int32
	var as, F, G, H, I, at, au, J, K, L, N, O, h, P, av, Q int32
	var R, S, T, aw, ax, ay, i int32
	var az, aA, U, aB, r, aC int64
	j = 0
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
	m.StepsLeft = c - 1
	W = Fn6997(m, l0, l1, l2, b+24)
	a = m.M
	c = m.StepsLeft
	if W == j {
		i = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	switch s {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = ae
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	f = b + 16
	switch s&255 - 3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if e&24 == 0 {
		goto j
	}
	if e&16 == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if p == 25358736 {
		goto l
	}
	if p == 25454128 {
		goto m
	}
	if p != 25454104 {
		goto n
	}
	m.StepsLeft = c - 1
	ap = Fn5265(m, l1, l2, f)
	a = m.M
	c = m.StepsLeft
	if ap != 0 {
		goto c
	}
	d = 0
a:
	if d != 0 {
		goto o
	}
p:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	i = d
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g&8 == 0 {
		e = g
		goto g
	}
	k = int32(uint32(g) >> 8)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	u = int32(uint32(aa)>>6) & 31
	if uint32(k) < uint32(u) {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = ab + (k-u)<<3
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int64)(unsafe.Add(a, uint32(ac)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+25)) = w
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = w
	if g&2 != 0 {
		goto s
	}
	y = 388
t:
	z = 1
	if g&z != 0 {
		goto u
	}
	A = z
v:
	ad = y | A
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(ad)
	i = x
	goto b
e:
	t = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if X == 0 {
		i = t
		goto b
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(Y)
	i = t
	goto b
q:
	v = l + k<<3 + 16
	goto r
s:
	y = 396
	goto t
u:
	A = 3
	goto v
n:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8615185
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 1
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aB = *(*int64)(unsafe.Add(a, uint32(ar+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aB
	goto c
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	ah = Fn6154(m, ag, l0, e, f)
	a = m.M
	c = m.StepsLeft
	d = ah
	goto a
j:
	n = int32(uint32(e) >> 8)
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	B = int32(uint32(aj)>>6) & 31
	if uint32(n) < uint32(B) {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	C = ak + (n-B)<<3
x:
	aA = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aA
	d = 1
	goto a
w:
	C = o + n<<3 + 16
	goto x
l:
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = *(*int32)(unsafe.Add(a, uint32(an-4)))
	if q < 0 {
		goto y
	}
	U = base.I64_extend_i32_u(q) | -541165879296
z:
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	d = 1
	goto a
y:
	U = base.I64_reinterpret_f64(base.F64_convert_i32_u(q))
	goto z
m:
	m.StepsLeft = c - 1
	ao = Fn5259(m, l0, l1, l2, f)
	a = m.M
	c = m.StepsLeft
	if ao != 0 {
		goto c
	}
	d = 0
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	switch base.I32_wrap_i64(int64(uint64(r)>>32))&255 - 3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	N = base.I32_wrap_i64(r) & 3
	if r&12 == 4 {
		goto C
	}
	O = N
D:
	h = O
d:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+25)) = P
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(av)
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = P
	if h&2 != 0 {
		goto E
	}
	Q = 68
F:
	R = 1
	if h&R != 0 {
		goto G
	}
	S = R
H:
	if h&4 != 0 {
		goto I
	}
	T = 16
J:
	aw = Q | S | T
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aw)
	goto p
B:
	I = 7
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	J = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(J) < 25494368 {
		goto K
	}
	K = I
L:
	if uint32(J) < 25494080 {
		goto M
	}
	L = K
N:
	h = L
	goto d
A:
	as = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = *(*int32)(unsafe.Add(a, uint32(as-16)))
	if F&32 != 0 {
		goto O
	}
	G = 7
P:
	if F&64 != 0 {
		goto Q
	}
	H = G
R:
	h = H
	goto d
O:
	G = 6
	goto P
Q:
	H = 2
	goto R
K:
	K = 2
	goto L
M:
	L = I
	goto N
C:
	O = N | 4
	goto D
E:
	Q = 76
	goto F
G:
	S = 3
	goto H
I:
	T = 48
	goto J
}
func Fn7061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, f, c, R, S, T, U, o, p, q, r, s, j, k, t, u int32
	var V, W, v, w, x, y, z, l, n, A, B, X, Y, C, D, Z int32
	var aa, g, e, E, ab, ac, ad, F, ae, d, G, af, H, I, J, K int32
	var L, N, O, P, ag, h, ah, i, ai int32
	var aj, ak int64
	Q = m.G0
	f = Q - 16
	m.G0 = f
	m.StepsLeft = b - 1
	Fn7062(m, f+12, l0, 1)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if R != 0 {
		goto g
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = l1 + 16
	if o == p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 68719476736
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = W
	v = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	w = l1 + 160
	if v == w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(l1)+148)) = 68719476736
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = X
	m.StepsLeft = b - 1
	Y = Fn7063(m, l0)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto j
	}
	g = 0
k:
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e == 0 {
		h = g
		goto a
	}
	E = 1
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(E)))
	if ab != E {
		h = g
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac == 1 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F != 0 {
		goto n
	}
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ae != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	h = g
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
r:
	ah = m.G0
	i = ah - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	m.StepsLeft = b - 1
	ai = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ai
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619757
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = 0
	goto a
h:
	q = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = q
	k = s
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aj
	t = 8
	u = k + t
	if uint32(u) < uint32(s+r<<3) {
		j = j + t
		k = u
		goto s
	}
	goto c
i:
	x = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	l = x
	n = z
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ak
	A = 8
	B = n + A
	if uint32(B) < uint32(z+y<<3) {
		l = l + A
		n = B
		goto t
	}
	goto d
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = C - 1
	if C == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+D<<2)))
	g = aa
	goto k
l:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ad)
	m.StepsLeft = b - 1
	Fn3820(m, e)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto o
p:
	d = e + 16
	G = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	switch af - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
b:
	P = G + 1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(P) < uint32(ag) {
		d = d + 312
		G = P
		goto u
	}
	goto q
e:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	J = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if J != 4 {
		goto x
	}
y:
	K = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if K != d+60 {
		goto z
	}
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if L != d+40 {
		goto B
	}
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N == 16 {
		goto b
	}
	O = N
	goto e
v:
	H = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if H != d+176 {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I != d+32 {
		O = I
		goto e
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto E
x:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn7069(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, u, h, i, v, k, w, l, j, d, x, e, R, y, z int32
	var S, A, B, n, C, D, E, F, o, G, H, T, p, q, I, J int32
	var c, f, U, K, V, r, L, N, O, s, P, Q int32
	var W, X int64
	t = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 20 {
		goto c
	}
	u = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == u {
		k = 1
		w = u
		goto d
	}
	if 53687091 < uint32(h) {
		goto e
	}
	i = 1
	v = h * 40
	k = h<<(uint(i)%32) | base.B2i32(19 < uint32(i<<(uint(0-base.I32_clz(v-i))%32)-v))
	w = i
d:
	m.StepsLeft = b - 1
	l = Fn1061(m, k*20)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto f
	}
	if w == 0 {
		p = g
		goto a
	}
	j = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = j + l
	x = 4
	e = g + j
	R = *(*int32)(unsafe.Add(a, uint32(e+x)))
	*(*int32)(unsafe.Add(a, uint32(d+x))) = R
	y = 8
	z = e + y
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d+y))) = S
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
i:
	B = 12
	W = *(*int64)(unsafe.Add(a, uint32(e+B)))
	*(*int64)(unsafe.Add(a, uint32(d+B))) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 20
	E = n + C*D
	F = j + D
	if uint32(g+F) < uint32(E) {
		j = F
		goto g
	}
	if C == 0 {
		goto j
	}
	o = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != 1 {
		goto l
	}
m:
	H = o + 20
	if uint32(H) < uint32(E) {
		o = H
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = T
a:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
n:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	q = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		goto b
	}
	J = 20
	c = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = c + q
	U = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = U
	K = c + 28
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = V
	r = c + 20
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if L == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 1
r:
	X = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = X
	if uint32(c+40) < uint32(I*J+J) {
		c = r
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = O
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P != 1 {
		goto t
	}
u:
	Q = s + 20
	if uint32(Q) < uint32(O+N*20) {
		s = Q
		goto s
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto n
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto i
j:
	p = n
	goto a
l:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto m
o:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto r
t:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn7084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, i, s, j, t, k, u, l, v, n, w, o, x, p int32
	var y, q, z, r, A, f, c int32
	var B, C, D, E, F, G, H, I, J, K, g, h, L int64
	d = 0
	B = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == b {
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	s = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	if 0 <= i {
		f = i
		g = B
		h = B
		goto b
	}
	if e == s {
		c = d
		goto a
	}
	C = base.I64_extend_i32_u(i) & 127
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	t = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	if 0 <= j {
		goto d
	}
	if t == e {
		c = d
		goto a
	}
	D = base.I64_extend_i32_u(j)&127<<7 | C
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	u = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	if 0 <= k {
		goto e
	}
	if u == e {
		c = d
		goto a
	}
	E = base.I64_extend_i32_u(k)&127<<14 | D
	l = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	v = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	if 0 <= l {
		goto f
	}
	if v == e {
		c = d
		goto a
	}
	F = base.I64_extend_i32_u(l)&127<<21 | E
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	w = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	if 0 <= n {
		goto g
	}
	if w == e {
		c = d
		goto a
	}
	G = base.I64_extend_i32_u(n)&127<<28 | F
	o = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	x = b + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	if 0 <= o {
		goto h
	}
	if x == e {
		c = d
		goto a
	}
	H = base.I64_extend_i32_u(o)&127<<35 | G
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	y = b + 7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	if 0 <= p {
		goto i
	}
	if y == e {
		c = d
		goto a
	}
	I = base.I64_extend_i32_u(p)&127<<42 | H
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	z = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	if 0 <= q {
		goto j
	}
	if z == e {
		c = d
		goto a
	}
	J = base.I64_extend_i32_u(q)&127<<49 | I
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	A = b + 9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	if 0 <= r {
		goto k
	}
	if A == e {
		c = d
		goto a
	}
	K = int64(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 10
	if 1 < uint64(K) {
		c = d
		goto a
	}
	L = K<<63 | base.I64_extend_i32_u(r)&127<<56 | J
l:
	*(*int64)(unsafe.Add(a, uint32(l1))) = L
	c = 1
a:
	return c
c:
	return 0
b:
	L = base.I64_extend_i32_s(f)<<(uint(h)%64) | g
	goto l
d:
	f = j
	g = C
	h = 7
	goto b
e:
	f = k
	g = D
	h = 14
	goto b
f:
	f = l
	g = E
	h = 21
	goto b
g:
	f = n
	g = F
	h = 28
	goto b
h:
	f = o
	g = G
	h = 35
	goto b
i:
	f = p
	g = H
	h = 42
	goto b
j:
	f = q
	g = I
	h = 49
	goto b
k:
	f = r
	g = J
	h = 56
	goto b
}
func Fn7108(m *base.Module, l0 int32, l1 int32) int32 {
	var r uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aI, c, O, P, Q, R, S, aJ, aK, aL, aM, aN, s, h, T int32
	var aO, U, V, i, aP, W, X, Y, Z, t, u, v, w, x, aQ, y int32
	var j, aR, z, A, f, d, B, k, aa, aS, ab, ac, l, aT, ad, ae int32
	var af, ag, C, D, E, F, G, aU, H, n, aV, I, J, aW, ah, ai int32
	var aj, ak, g, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var aX, ay, az, aY, aZ, aA, a0, a1, aB, a2, a3, a4, a5, K, a6, a7 int32
	var aC, a8, a9, o, p, q, aD, e, aE, ba, bb, aF, bc, bd, aG, be int32
	var bf, bg, bh, L, bi, bj, aH, bk int32
	_, _, _, _, _, _ = aR, aV, a6, a8, bi, bk
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	O = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto l
	}
	aX = m.G1
	ay = 40
	*(*int32)(unsafe.Add(a, uint32(aX+ay))) = O
	az = 8530256
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+ay)))
	m.StepsLeft = b - 1
	aA = Fn927(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a0 < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	a1 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aB = a1
n:
	a2 = *(*int32)(unsafe.Add(a, _consts[89]))
	a3 = *(*int32)(unsafe.Add(a, _consts[90]))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if a4 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	a5 = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	K = 25925896
	m.StepsLeft = b - 1
	a6 = Fn985(m, az, a5, 1, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, K)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	a7 = Fn1018(m, aA)
	a = m.M
	b = m.StepsLeft
	aC = 25925896
	m.StepsLeft = b - 1
	a8 = Fn985(m, aA, a7, 1, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[90])) = a3
	*(*int32)(unsafe.Add(a, _consts[89])) = a2
	if base.B2i32(aB == 0) == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = 8530192
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba+40)))
	m.StepsLeft = b - 1
	aF = Fn927(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, _consts[88]))
	if bc < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bd = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aG = bd
s:
	be = *(*int32)(unsafe.Add(a, _consts[89]))
	bf = *(*int32)(unsafe.Add(a, _consts[90]))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if bg == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bh = Fn1018(m, aE)
	a = m.M
	b = m.StepsLeft
	L = 25925896
	m.StepsLeft = b - 1
	bi = Fn985(m, aE, bh, 1, L)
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
t:
	m.StepsLeft = b - 1
	bj = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	aH = 25925896
	m.StepsLeft = b - 1
	bk = Fn985(m, aF, bj, 1, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[90])) = bf
	*(*int32)(unsafe.Add(a, _consts[89])) = be
	if base.B2i32(aG == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return e
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	e = 1
	goto a
b:
	aD = int32(int64(p<<(uint(o)%32)) | int64(q))
	goto h
w:
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a9+40))) = A
	goto g
x:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = 5
	Q = aI - N
	if uint32(P) <= uint32(Q) {
		goto y
	}
	R = Q
z:
	S = N + R
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aJ) < uint32(S) {
		goto i
	}
A:
	s = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	T = h & 128
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = h & 15
	if U == s {
		u = s
		v = s
		goto c
	}
	V = m.G1
	i = V + 52
	aP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP != W&1073741823 {
		z = 63
		goto d
	}
	if h&3 != 1 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X - 1
	A = 0
B:
	if A != 0 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == d {
		m.StepsLeft = b
		return 0
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ai = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = ah & 255
	ak = 0
	if ak <= ah {
		goto C
	}
	g = 0
	if ai == f {
		e = g
		goto a
	}
	al = aj & 127
	am = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	an = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = am & 255
	if 0 <= am {
		goto D
	}
	if f == an {
		e = g
		goto a
	}
	ap = ao<<7&16256 | al
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	ar = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = aq & 255
	if 0 <= aq {
		goto E
	}
	if f == ar {
		e = g
		goto a
	}
	at = as<<14&2080768 | ap
	au = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	av = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = au & 255
	if 0 <= au {
		goto F
	}
	if f == av {
		e = g
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 5
	if 15 < uint32(ax) {
		e = g
		goto a
	}
	aD = aw<<21&266338304 | ax<<28 | at
	goto h
G:
	B = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = k & 128
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = k & 15
	if ab == B {
		D = B
		E = B
		goto e
	}
	ac = m.G1
	l = ac + 52
	aT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aT != ad&1073741823 {
		I = 63
		goto f
	}
	if k&3 != 1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae - 1
	J = 0
H:
	if J == 0 {
		goto I
	}
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(aW+40))) = J
	goto g
y:
	R = P
	goto z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if aL != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aM = Fn1039(m, c+28, c, 0)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aN) < uint32(S) {
		goto i
	}
	goto A
d:
	A = z
	goto B
c:
	w = c + 4
J:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(x), base.Ui32(u)))
	if x != aQ {
		goto J
	}
	y = 0
	if base.B2i32(U == y)|base.B2i32(T == y) == y {
		goto K
	}
L:
	j = 0
	if base.B2i32(aO == j)&base.B2i32(j <= x) != 0 {
		z = j
		goto d
	}
	aR = base.AtomicNotify(m, w, int32(0), int32(1))
	z = j
	goto d
j:
	if T != 0 {
		goto M
	}
N:
	Y = W << 1 & (h << 29) >> 31 & 2147483647
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	if t == V+124 {
		u = Y
		v = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t-4))) = Z
	u = Y
	v = i
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = c + 16
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = 0
	goto L
f:
	J = I
	goto H
e:
	F = c + 4
O:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(G), base.Ui32(D)))
	if G != aU {
		goto O
	}
	H = 0
	if base.B2i32(ab == H)|base.B2i32(aa == H) == H {
		goto P
	}
Q:
	n = 0
	if base.B2i32(aS == n)&base.B2i32(n <= G) != 0 {
		I = n
		goto f
	}
	aV = base.AtomicNotify(m, F, int32(0), int32(1))
	I = n
	goto f
k:
	if aa != 0 {
		goto R
	}
S:
	af = ad << 1 & (k << 29) >> 31 & 2147483647
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	if C == ac+124 {
		D = af
		E = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C-4))) = ag
	D = af
	E = l
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = c + 16
	goto S
P:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = 0
	goto Q
I:
	m.StepsLeft = b
	return 0
C:
	o = 0
	p = aj
	q = ak
	goto b
D:
	o = 7
	p = ao
	q = al
	goto b
E:
	o = 14
	p = as
	q = ap
	goto b
F:
	o = 21
	p = aw
	q = at
	goto b
m:
	aB = 0
	goto n
p:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	aG = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, u, R, v, w, x, S, T, U, V, y, q, W, z, c, A int32
	var X, d, g, r, B, h, e, C, D, i, j, E, F, G, H, k int32
	var l, I, J, n, Y, K, L, s, Z, N, o, aa, t, O, ab, p int32
	var ac int32
	var P, ad, f, ae, af, ag, ah int64
	Q = l1
	u = 0
	P = 0
	R = m.G0
	v = R - 16
	m.G0 = v
	w = base.I32_wrap_i64(l2)
	if w&3 != 2 {
		f = P
		goto a
	}
	x = w & -4
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	switch S {
	case 0:
		f = P
		goto a
	case 1:
		goto g
	default:
	}
	f = l2 & 4294967295
a:
	m.StepsLeft = b - 1
	U = Fn7123(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		t = u
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = base.I32_wrap_i64(f)
	q = y & 3
	if 2 <= uint32(q) {
		goto h
	}
	z = q
i:
	c = l0 + 560
	A = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+568))
	if A == X {
		goto j
	}
	K = A
k:
	L = 1
	s = K + L
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = s
	if s == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 4
	o = Z + s<<(uint(N)%32)
	*(*uint8)(unsafe.Add(a, uint32(o-3))) = uint8(Q)
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(o-N))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(o-8))) = V - z
	*(*int64)(unsafe.Add(a, uint32(o-16))) = l2
	t = L
c:
	m.G0 = v + 16
	m.StepsLeft = b
	return t
g:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = *(*int64)(unsafe.Add(a, uint32(T)))
	f = ad<<2 | 1
	goto a
l:
	O = 0
	ab = m.G0
	p = ab - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	m.StepsLeft = b - 1
	ac = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if q != 3 {
		W = *(*int32)(unsafe.Add(a, uint32(y&-4)+4))
		z = W
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == l0+576 {
		h = 32
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		h = 1
		goto d
	}
	if 67108863 < uint32(g) {
		n = 0
		goto b
	}
	r = 1
	B = g << 5
	h = g<<(uint(r)%32) | base.B2i32(15 < uint32(r<<(uint(0-base.I32_clz(B-r))%32)-B))
d:
	m.StepsLeft = b - 1
	e = Fn1061(m, h<<4)
	a = m.M
	b = m.StepsLeft
	if l0+576 == d {
		goto m
	}
	G = 0
	if e == G {
		n = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 0 {
		goto n
	}
e:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	n = 1
b:
	if n == 0 {
		t = u
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	K = Y
	goto k
m:
	C = 0
	if e == C {
		n = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D == 0 {
		goto f
	}
	i = e
	j = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = af
	E = 16
	F = j + E
	if uint32(F) < uint32(d+D<<4) {
		i = i + E
		j = F
		goto o
	}
	goto f
n:
	k = d
	l = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ah
	I = 16
	J = k + I
	if uint32(J) < uint32(d+H<<4) {
		k = J
		l = l + I
		goto p
	}
	goto e
	goto e
}
func Fn7133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, O, q, r, s, P, Q, t, R, i, u, v, S, w int32
	var j, k, T, x, y, d, l, n, U, e, z, A, f, g, V, h int32
	var B, W, o, C, X, D, E, F, Y, p, G, Z, H, I int32
	var aa, J, K int64
	_ = V
	L = m.G0
	c = L - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N-4))))
	if O&1 == 0 {
		goto d
	}
	q = -1048576
	r = *(*int32)(unsafe.Add(a, uint32(l1&q)))
	s = l0 & q
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if r|P == 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	if R != 3 {
		goto f
	}
	i = 0
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	J = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if 238 <= uint64(J&510) {
		goto g
	}
	u = i
h:
	v = u & 255
	if uint32(v) <= 16 {
		goto i
	}
	w = 0
j:
	K = aa * base.I64_extend_i32_u(w)
	j = base.I32_wrap_i64(K)
	k = j + 8
	T = base.B2i32(uint32(k) < uint32(j))
	if uint32(k) < uint32(j) {
		goto k
	}
	x = k
l:
	y = base.I32_wrap_i64(int64(uint64(K) >> 32))
	if y != 0 {
		goto m
	}
	d = x
n:
	l = d - base.B2i32(d != 0)
	n = l&-8 + 8
	U = base.B2i32(uint32(n) < uint32(l))
	if uint32(n) < uint32(l) {
		goto o
	}
	e = n
p:
	if base.B2i32(uint32(e) < 8)|U|(y|base.B2i32(d == 0))|T != 0 {
		goto q
	}
	z = e - 8
	if 1987654322 <= uint32(z) {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = A - 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	V = Fn3700(m, c+12, l0, e)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 8
	if z == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	if B != 0 {
		goto t
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	if F == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	p = Y
	G = F << 2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(f-Z) <= 1048575 {
		goto c
	}
	H = 4
	I = G - H
	if I != 0 {
		p = p + H
		G = I
		goto u
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8613000
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612813
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8583145
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l0 + 24
	goto a
g:
	u = base.I32_wrap_i64(int64(uint64(J)>>1)) - 111
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[96])))
	w = S
	goto j
k:
	x = i
	goto l
m:
	d = 8
	goto n
o:
	e = i
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(A-4))) = h | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 849
	goto a
t:
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	o = W
	C = B << 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(f-X) <= 1048575 {
		goto c
	}
	D = 4
	E = C - D
	if E != 0 {
		o = o + D
		C = E
		goto v
	}
	goto b
	goto b
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var aT uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aU, U, o, aV, p, y, f, d, q, aW, aX, z, A, aY, aZ int32
	var g, a0, h, V, a1, B, W, r, X, s, C, Y, Z, D, a2, aa int32
	var ab, ac, ad, E, t, F, a3, ae, af, ag, ah, a4, i, j, G, a5 int32
	var ai, e, aj, a6, H, I, J, K, a7, a8, a9, ak, al, am, ba, L int32
	var an, bb, ao, ap, aq, bc, N, ar, bd, as, at, au, av, c, aw, be int32
	var ax, O, bf, ay, az, aA, bg, aB, P, bh, aC, aD, bi, k, aE, aF int32
	var u, aG, v, Q, aH, aI, R, bj, aJ, aK, aL, aM, S, w, T, bk int32
	var aN, aO, aP, aQ, aR, l, bl, aS, bm, bn, x, bo int32
	_, _, _ = aU, aY, aZ
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+280)), base.Ui32(int32(1))))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+276))))
	o = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if o != 0 {
		goto j
	}
k:
	aY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+280)), base.Ui32(int32(1))))
	m.StepsLeft = b
	return
l:
	bn = m.G0
	x = bn - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	m.StepsLeft = b - 1
	bo = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bo
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+280)), base.Ui32(int32(1))))
	g = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+924))
	if a0 == g {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+920))
	V = -2
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = l2 - a1
	W = B * -1640531527
	if uint32(W) <= 1 {
		goto o
	}
	r = W & V
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+912)))
	s = int32(uint32(r) >> (uint(X) % 32))
	C = *(*int32)(unsafe.Add(a, uint32(h+s<<2)))
	if C == 0 {
		i = g
		goto b
	}
	Y = 32 - X
	if h != 0 {
		goto q
	}
	Z = 0
r:
	D = h + Z<<2
	if r == C&-2 {
		goto s
	}
t:
	aa = -1
	ab = int32(int64(aa<<(uint(Y)%32)) ^ int64(aa))
	ac = ab & (s + 1)
	ad = *(*int32)(unsafe.Add(a, uint32(h+ac<<2)))
	if ad == 0 {
		i = g
		goto b
	}
	E = 2
	t = ac
	F = ad
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == F&-2 {
		goto v
	}
w:
	ae = (E + t) & ab
	af = *(*int32)(unsafe.Add(a, uint32(h+ae<<2)))
	if af != 0 {
		E = E + 1
		t = ae
		F = af
		goto u
	}
	i = g
b:
	j = i
x:
	if j == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G&262143 == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ai = a5 + int32(uint32(G)>>16)&16380 - G<<2&1048572
	e = 0
y:
	aT++
	if aT&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(j+4+int32(uint32(e)>>(uint(aj)%32))&1073741820)))
	switch int32(uint32(a6)>>(uint(e<<1)%32))&3 - aj {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
a:
	aS = e + 1
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aS) < uint32(bm&262143) {
		e = aS
		goto y
	}
e:
	m.StepsLeft = b
	return
j:
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	p = 0
	y = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(uint32(y-p)>>1) + p
	if uint32(o) <= uint32(f) {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(aV+f<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = base.B2i32(uint32(l2) < uint32(q))
	if aW == 0 {
		goto C
	}
D:
	if uint32(l2) < uint32(q) {
		goto E
	}
	z = y
F:
	if uint32(l2) < uint32(q) {
		goto G
	}
	A = f + 1
H:
	if z != A {
		p = A
		y = z
		goto B
	}
	goto k
C:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l2) < uint32(q+aX) {
		goto m
	}
	goto D
E:
	z = f
	goto F
G:
	A = p
	goto H
n:
	j = 0
	goto x
o:
	r = V
	goto p
q:
	Z = int32(1) << (uint(Y) % 32)
	goto r
f:
	if uint32(ah) < 2 {
		i = g
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D+ag<<3)+4))
	i = a4
	goto b
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(D+s<<3)))
	if a2 == B {
		ag = s
		ah = C
		goto f
	}
	goto t
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(D+t<<3)))
	if a3 == B {
		ag = t
		ah = F
		goto f
	}
	goto w
z:
	av = ai + e<<2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	if c&1048575 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aw != 0 {
		goto I
	}
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if aA == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	aB = aA << 2
	P = bg
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(c-bh) <= 1048575 {
		goto g
	}
	aC = 4
	aD = aB - aC
	if aD != 0 {
		aB = aD
		P = P + aC
		goto K
	}
d:
	goto a
A:
	H = ai + e<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I-4)))
	if J&1 == 0 {
		goto L
	}
	al = I - 8
	am = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if am != 0 {
		goto M
	}
N:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if aq == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	N = bc
	ar = aq << 2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(al-bd) <= 1048575 {
		goto h
	}
	as = 4
	at = ar - as
	if at != 0 {
		N = N + as
		ar = at
		goto O
	}
	goto a
L:
	K = I - 24
	a7 = 0
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if a8&1 == a7 {
		goto a
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	ak = a9 & -8
	if K == ak {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 24
	goto a
h:
	if J == 849 {
		goto a
	}
	au = J & -2
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 8
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 849
	goto a
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	L = ba
	an = am << 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(al-bb) <= 1048575 {
		goto h
	}
	ao = 4
	ap = an - ao
	if ap != 0 {
		L = L + ao
		an = ap
		goto P
	}
	goto N
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+788))
	if bi == 0 {
		l = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+784))
	aE = -2
	aF = c * -480352335
	if uint32(aF) <= 1 {
		goto Q
	}
	u = aF & aE
R:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+776)))
	v = int32(uint32(u) >> (uint(aG) % 32))
	Q = *(*int32)(unsafe.Add(a, uint32(k+v<<2)))
	if Q == 0 {
		l = c
		goto c
	}
	aH = 32 - aG
	if k != 0 {
		goto S
	}
	aI = 0
T:
	R = k + aI<<2
	if u == Q&-2 {
		goto U
	}
V:
	aJ = -1
	aK = int32(int64(aJ<<(uint(aH)%32)) ^ int64(aJ))
	aL = aK & (v + 1)
	aM = *(*int32)(unsafe.Add(a, uint32(k+aL<<2)))
	if aM == 0 {
		l = c
		goto c
	}
	S = aM
	w = aL
	T = 2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == S&-2 {
		goto X
	}
Y:
	aN = (w + T) & aK
	aO = *(*int32)(unsafe.Add(a, uint32(k+aN<<2)))
	if aO != 0 {
		S = aO
		w = aN
		T = T + 1
		goto W
	}
	l = c
c:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bl
	goto d
I:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ax = aw << 2
	O = be
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(c-bf) <= 1048575 {
		goto g
	}
	ay = 4
	az = ax - ay
	if az != 0 {
		ax = az
		O = O + ay
		goto Z
	}
	goto J
Q:
	u = aE
	goto R
S:
	aI = int32(1) << (uint(aH) % 32)
	goto T
i:
	if 1 < uint32(aP) {
		goto aa
	}
	aR = c
ab:
	l = aR
	goto c
U:
	bj = *(*int32)(unsafe.Add(a, uint32(R+v<<3)))
	if bj == c {
		aP = Q
		aQ = v
		goto i
	}
	goto V
X:
	bk = *(*int32)(unsafe.Add(a, uint32(R+w<<3)))
	if bk == c {
		aP = S
		aQ = w
		goto i
	}
	goto Y
aa:
	aR = R + aQ<<3 + 4
	goto ab
}
func Fn7289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, k, D, E, c, p, F, G, H, I, l, q, f, r, s int32
	var J, n, t, d, u, K, L, N, O, g, v, P, w, h, x, Q int32
	var y, i, z, R, A, S, B, T, U, j, o, V, W int32
	_, _ = I, O
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 25519924
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25519876
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if C != 0 {
		goto a
	}
	e = l0 + 100
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == e {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c == 0 {
		goto b
	}
	p = 1
	F = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4)), base.Ui32(p)))
	if F != p {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q != 0 {
		goto h
	}
	n = l
i:
	if n != 4 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	if t != 0 {
		goto l
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d == 0 {
		goto c
	}
	u = 1
	K = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(u)))
	if K != u {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto d
	}
	v = 1
	P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(v)))
	if P != v {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w != 1 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto e
	}
	x = 1
	Q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(x)))
	if Q != x {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y != 1 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto f
	}
	z = 1
	R = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(z)))
	if R != z {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if S == 1 {
		goto t
	}
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if U != 0 {
		goto g
	}
	j = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == j {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
g:
	m.StepsLeft = b
	return l0
h:
	f = l
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if r != 0 {
		goto w
	}
x:
	s = f + 4
	if uint32(s) < uint32(l+q<<2) {
		f = s
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = J
	goto i
w:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto x
j:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto s
y:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if T == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, B+88)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn7355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, p, q, I, J, K, L, N, r, k, l, O, n, s, o, t int32
	var g, h, ar, P, Q, as, R, at, u, S, v, T, U, w, e, au int32
	var V, av, W, x, aw, c, X, ax, ay, az, Y, aA, y, Z, aa, aB int32
	var ab, aC, z, A, B, ac, C, i, j, aD, ad, ae, aE, af, aF, ag int32
	var ah, ai, aj, D, f, aG, ak, aH, al, E, aI, d, am, aJ, aK, aL int32
	var an, aM, F, ao, ap, aN, aq, G int32
	H = 1
	if l1 != H {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 12 {
		A = H
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		n = r
		s = 0
		o = 1
		goto b
	}
	if 89478485 < uint32(k) {
		goto j
	}
	l = 1
	O = k * 24
	n = r
	s = l
	o = k<<(uint(l)%32) | base.B2i32(11 < uint32(l<<(uint(0-base.I32_clz(O-l))%32)-O))
b:
	m.StepsLeft = b - 1
	t = Fn1061(m, o*12)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto k
	}
	if s == 0 {
		z = n
		goto c
	}
	g = t
	h = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	P = 4
	Q = h + P
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g+P))) = as
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = 8
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+R))))
	*(*uint8)(unsafe.Add(a, uint32(g+R))) = uint8(at)
	u = 12
	S = h + u
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = v + T*u
	if uint32(S) < uint32(U) {
		g = g + u
		h = S
		goto l
	}
	if T == 0 {
		goto m
	}
	w = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if e != 0 {
		goto o
	}
p:
	ab = w + 12
	if uint32(ab) < uint32(U) {
		w = ab
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aC
c:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
q:
	G = 1
d:
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b - 1
	B = Fn1061(m, A*12)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ac == 0 {
		goto e
	}
	C = 12
	i = B
	j = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	ad = 4
	ae = j + ad
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(i+ad))) = aE
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j+af))))
	*(*uint8)(unsafe.Add(a, uint32(i+af))) = uint8(aF)
	ag = 12
	ah = j + ag
	if uint32(ah) < uint32(ac*C+C) {
		i = i + ag
		j = ah
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = aj
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if f != 0 {
		goto u
	}
v:
	aq = D + 12
	if uint32(aq) < uint32(aj+ai*12) {
		D = aq
		goto t
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	goto q
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = p + l1
	if base.B2i32(uint32(q) < uint32(p))|base.B2i32(89478485 < uint32(q)) != 0 {
		G = 0
		goto d
	}
	I = 0
	J = (I - base.I32_clz(q*12-1)) & 31
	if uint32(J) < 4 {
		G = I
		goto d
	}
	K = 12
	L = base.I32_div_u_s(int32(1)<<(uint(J)%32), K)
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != K {
		n = N
		s = p
		o = L
		goto b
	}
	A = L
	goto a
j:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return 0
m:
	z = v
	goto c
o:
	au = 0
	V = 1
	av = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(V)))
	if av == V {
		goto w
	}
x:
	goto p
w:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W != e+20 {
		goto y
	}
z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	c = x - aw
	X = 1
	ax = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(X)))
	if ax != X {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay == 1 {
		goto A
	}
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != 0 {
		goto C
	}
D:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(az)
	m.StepsLeft = b - 1
	Fn3820(m, c)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto D
E:
	y = c + 16
	Z = au
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, y)
	a = m.M
	b = m.StepsLeft
	aa = Z + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aa) < uint32(aB) {
		y = y + 312
		Z = aa
		goto G
	}
	goto F
r:
	m.StepsLeft = b
	return 0
u:
	aG = 0
	ak = 1
	aH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(ak)))
	if aH == ak {
		goto H
	}
I:
	goto v
H:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al != f+20 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	d = E - aI
	am = 1
	aJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(am)))
	if aJ != am {
		goto g
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aK == 1 {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an != 0 {
		goto N
	}
O:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM != 0 {
		goto P
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aL)
	m.StepsLeft = b - 1
	Fn3820(m, d)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto O
P:
	F = d + 16
	ao = aG
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, F)
	a = m.M
	b = m.StepsLeft
	ap = ao + 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ap) < uint32(aN) {
		F = F + 312
		ao = ap
		goto Q
	}
	goto h
	goto h
}
func Fn7364(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, h, W, bb, e, X, bc, bd, be, Y, bf, c, Z, bg, aa, ab int32
	var ac, ad, ae, af, ag, ah, bh, B, ai, i, bi, q, d, aj, r, s int32
	var bj, C, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, ak, j, t, u int32
	var k, bu, bv, al, bw, D, am, E, bx, an, v, ao, by, F, ap, l int32
	var bz, bA, f, bB, n, aq, G, ar, w, as, at, au, av, H, aw, ax int32
	var ay, bC, az, aA, aB, aC, aD, I, J, K, aE, bD, aF, aG, aH, L int32
	var N, aI, bE, bF, aJ, aK, bG, bH, x, bI, aL, bJ, y, O, bK, bL int32
	var aM, o, aN, bM, bN, g, bO, p, aO, P, aP, z, aQ, aR, aS, aT int32
	var Q, aU, aV, aW, bP, aX, aY, aZ, a0, a1, R, S, T, a2, bQ, a3 int32
	var a4, a5, U, V, a6, bR, bS, a7, a8, bT, bU, A, bV int32
	var a9 int64
	_, _ = bI, bV
	ba = m.G0
	h = ba - 16
	m.G0 = h
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if a9&510 != 200 {
		goto f
	}
	W = base.I32_wrap_i64(int64(uint64(a9) >> 9))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	e = W - bb
	X = 1
	bc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(X)))
	if bc != X {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bd == 1 {
		goto l
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Y != 0 {
		goto n
	}
o:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bf != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ai != 0 {
		goto r
	}
	D = B
s:
	if D != 4 {
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if am != 8 {
		goto v
	}
w:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E != 0 {
		goto x
	}
y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bJ != 0 {
		goto g
	}
	y = l0 + 12
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if O == y {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bK))) = O
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(aM&-1048576)))
	if o == 0 {
		goto b
	}
	aN = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if bM != 1 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if aN == bN {
		goto z
	}
	g = o + 128
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bO == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = -2
	P = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aP = P * -480352335
	if uint32(aP) <= 1 {
		goto A
	}
	z = aP & aO
B:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aR = int32(uint32(z) >> (uint(aQ) % 32))
	aS = aR << 2
	aT = p + aS
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if Q == 0 {
		goto b
	}
	aU = 32 - aQ
	if p != 0 {
		goto C
	}
	aV = 0
D:
	aW = p + aV<<2
	if z == Q&-2 {
		goto E
	}
F:
	aX = -1
	aY = int32(int64(aX<<(uint(aU)%32)) ^ int64(aX))
	aZ = aY & (aR + 1)
	a0 = p + aZ<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 0 {
		goto b
	}
	R = 2
	S = a1
	T = aZ
	a2 = a0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == S&-2 {
		goto H
	}
I:
	a3 = (R + T) & aY
	a4 = p + a3<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 0 {
		R = R + 1
		S = a5
		T = a3
		a2 = a4
		goto G
	}
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return l0
l:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(be)
	m.StepsLeft = b - 1
	Fn3820(m, e)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto o
p:
	c = e + 16
	Z = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	switch bg - 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
d:
	ah = Z + 1
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ah) < uint32(bh) {
		c = c + 312
		Z = ah
		goto J
	}
	goto q
h:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto d
L:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ac != 4 {
		goto M
	}
N:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ad != c+60 {
		goto O
	}
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ae != c+40 {
		goto Q
	}
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af == 16 {
		goto d
	}
	ag = af
	goto h
K:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if aa != c+176 {
		goto S
	}
T:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ab != c+32 {
		ag = ab
		goto h
	}
	goto d
S:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto T
M:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto R
r:
	i = B
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G0
	q = bi - 16
	m.G0 = q
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto c
	}
	aj = 1
	r = d & (d<<(uint(aj)%32) ^ -1) & 3
	switch r - aj {
	case 0:
		t = d
		u = r
		goto e
	default:
	case 2:
		goto V
	}
	s = d & -1048576
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if bj != 0 {
		t = d
		u = r
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if bk == 0 {
		t = d
		u = r
		goto e
	}
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(bl)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		j = d
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if bm == 1 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, br, d&-4, bt)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak == 0 {
		goto c
	}
	j = ak
i:
	t = j
	u = j & (j<<1 ^ -1) & 3
e:
	switch u - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto Y
	}
	k = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bu != 1 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)+228))
	if i == bv {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, k+200, q+12)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = q + 16
	al = i + 4
	if uint32(al) < uint32(B+ai<<2) {
		i = al
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	D = bw
	goto s
V:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+68))
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp+172)))
	if bo != bq {
		j = d
		goto i
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+228)) = 0
	goto c
t:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	an = int32(1) << (uint(32-bx) % 32)
	v = E
	ao = an
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(by) < 2 {
		goto a
	}
	F = v + an<<2
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(ap&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if bz != 1 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if bA == F {
		goto ab
	}
	f = l + 128
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bB == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = -2
	G = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ar = G * -480352335
	if uint32(ar) <= 1 {
		goto ac
	}
	w = ar & aq
ad:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	at = int32(uint32(w) >> (uint(as) % 32))
	au = at << 2
	av = n + au
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if H == 0 {
		goto a
	}
	aw = 32 - as
	if n != 0 {
		goto ae
	}
	ax = 0
af:
	ay = n + ax<<2
	if w == H&-2 {
		goto ag
	}
ah:
	az = -1
	aA = int32(int64(az<<(uint(aw)%32)) ^ int64(az))
	aB = aA & (at + 1)
	aC = n + aB<<2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto a
	}
	I = 2
	J = aD
	K = aB
	aE = aC
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == J&-2 {
		goto aj
	}
ak:
	aF = (I + K) & aA
	aG = n + aF<<2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		I = I + 1
		J = aH
		K = aF
		aE = aG
		goto ai
	}
a:
	aL = ao - 1
	if aL != 0 {
		v = v + 4
		ao = aL
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto y
ab:
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = 0
	goto a
ac:
	w = aq
	goto ad
ae:
	ax = int32(1) << (uint(aw) % 32)
	goto af
j:
	if uint32(L) < 2 {
		goto a
	}
	if L&1 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
am:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = 1
	aK = bF - aJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bH != 0 {
		goto an
	}
	x = 0
ao:
	if base.B2i32(uint32(x) < 5)|base.B2i32(uint32(int32(uint32(x)>>2)) < uint32(aK)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn1135(m, f, int32(uint32(x)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(au+ay)))
	if bC == G {
		L = H
		N = av
		goto j
	}
	goto ah
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(ay+K<<2)))
	if bD == G {
		L = J
		N = aE
		goto j
	}
	goto ak
al:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bE + aI
	goto am
an:
	x = aJ << (uint(32-bG) % 32)
	goto ao
z:
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = 0
	goto b
A:
	z = aO
	goto B
C:
	aV = int32(1) << (uint(aU) % 32)
	goto D
k:
	if uint32(U) < 2 {
		goto b
	}
	if U&1 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = 1
	a8 = bS - a7
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bU != 0 {
		goto ar
	}
	A = 0
as:
	if base.B2i32(uint32(A) < 5)|base.B2i32(uint32(int32(uint32(A)>>2)) < uint32(a8)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bV = Fn1135(m, g, int32(uint32(A)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
E:
	bP = *(*int32)(unsafe.Add(a, uint32(aS+aW)))
	if bP == P {
		U = Q
		V = aT
		goto k
	}
	goto F
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(aW+T<<2)))
	if bQ == P {
		U = S
		V = a2
		goto k
	}
	goto I
ap:
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	bR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bR + a6
	goto aq
ar:
	A = a7 << (uint(32-bT) % 32)
	goto as
}
func Fn7386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aq, f, ar int64
	var as, c, K, at, L, N, o, p, q, r, O, s, P, g, au, Q int32
	var av, R, aw, t, ax, h, u, v, S, l, w, T, U, x, ay, V int32
	var W, X, Y, y, z, n, az, Z, aa, ab, ac, d, ad, aA, ae, af int32
	var A, B, C, D, ag, E, ah, i, aB, ai, aC, aD, aj, aE, aF, e int32
	var ak, aG, al, am, F, G, H, I, an, J, ao, j, aH, ap, aI, aJ int32
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k&510 == 200 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aG) < uint32(ak+1) {
		goto g
	}
	ap = ak
h:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = int64(uint64(k) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(ap+aI))) = uint8(ar)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ + 1
i:
	m.StepsLeft = b
	return 1
a:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620192
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8611844
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(at) < uint32(K+1) {
		goto k
	}
	Q = K
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&1 == 0 {
		goto m
	}
	R = 99
n:
	*(*uint8)(unsafe.Add(a, uint32(Q+av))) = uint8(R)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if ax == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+40))
	u = base.I32_wrap_i64(int64(uint64(k) >> 9))
	v = u * -480352335
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	l = int32(uint32(v) >> (uint(S) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(h+l<<2)))
	if w == 0 {
		goto a
	}
	T = 32 - S
	if h != 0 {
		goto o
	}
	U = 0
p:
	x = h + U<<2
	if v == w&-2 {
		goto q
	}
r:
	V = -1
	W = int32(int64(V<<(uint(T)%32)) ^ int64(V))
	X = W & (l + 1)
	Y = *(*int32)(unsafe.Add(a, uint32(h+X<<2)))
	if Y == 0 {
		goto a
	}
	y = 2
	z = Y
	n = X
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == z&-2 {
		goto t
	}
u:
	Z = (y + n) & W
	aa = *(*int32)(unsafe.Add(a, uint32(h+Z<<2)))
	if aa != 0 {
		y = y + 1
		z = aa
		n = Z
		goto s
	}
	goto a
k:
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 1 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto w
	}
	if 1073741823 < uint32(o) {
		goto x
	}
	p = 1
	q = o << (uint(p) % 32)
	r = q | base.B2i32(q != p<<(uint(0-base.I32_clz(q-p))%32))
y:
	m.StepsLeft = b - 1
	O = Fn1064(m, N, r)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	g = 1
b:
	if g == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = au
	goto l
v:
	m.StepsLeft = b - 1
	s = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	g = 1
	goto b
w:
	r = 1
	goto y
x:
	g = 0
	goto b
z:
	g = 0
	goto b
B:
	g = 0
	goto b
C:
	base.MemoryCopy(m, s, int32(1), P)
	goto D
A:
	m.StepsLeft = b
	return 0
m:
	R = 100
	goto n
o:
	U = int32(1) << (uint(T) % 32)
	goto p
e:
	if uint32(ab) <= 1 {
		goto a
	}
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(x+ac<<3)+4)))
	f = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad == aA {
		goto F
	}
	ai = ad
G:
	aC = base.B2i32(uint64(f) < 64)
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint64(f) < 64 {
		goto H
	}
	aj = -128
I:
	aE = base.I32_wrap_i64(f)&127 | aj
	*(*uint8)(unsafe.Add(a, uint32(aD+ai))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF + 1
	if aC == 0 {
		f = int64(uint64(f) >> 7)
		goto E
	}
	goto i
q:
	ay = *(*int32)(unsafe.Add(a, uint32(x+l<<3)))
	if ay == u {
		ab = w
		ac = l
		goto e
	}
	goto r
t:
	az = *(*int32)(unsafe.Add(a, uint32(x+n<<3)))
	if az == u {
		ab = z
		ac = n
		goto e
	}
	goto u
F:
	ae = 1
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af == 1 {
		goto J
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 0 {
		goto K
	}
	if 1073741823 < uint32(A) {
		goto L
	}
	B = 1
	C = A << (uint(B) % 32)
	D = C | base.B2i32(C != B<<(uint(0-base.I32_clz(C-B))%32))
M:
	m.StepsLeft = b - 1
	ag = Fn1064(m, af, D)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	i = 1
c:
	if i == 0 {
		goto O
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = aB
	goto G
J:
	m.StepsLeft = b - 1
	E = Fn1061(m, ae)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	i = 1
	goto c
K:
	D = 1
	goto M
L:
	i = 0
	goto c
N:
	i = 0
	goto c
P:
	i = 0
	goto c
Q:
	base.MemoryCopy(m, E, int32(1), ah)
	goto R
O:
	m.StepsLeft = b
	return 0
H:
	aj = 0
	goto I
g:
	al = 1
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 1 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F == 0 {
		goto T
	}
	if 1073741823 < uint32(F) {
		goto U
	}
	G = 1
	H = F << (uint(G) % 32)
	I = H | base.B2i32(H != G<<(uint(0-base.I32_clz(H-G))%32))
V:
	m.StepsLeft = b - 1
	an = Fn1064(m, am, I)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	j = 1
d:
	if j == 0 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = aH
	goto h
S:
	m.StepsLeft = b - 1
	J = Fn1061(m, al)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	j = 1
	goto d
T:
	I = 1
	goto V
U:
	j = 0
	goto d
W:
	j = 0
	goto d
Y:
	j = 0
	goto d
Z:
	base.MemoryCopy(m, J, int32(1), ao)
	goto aa
X:
	m.StepsLeft = b
	return 0
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bt, ae, c, j, bu, x, t, bv, e, af, bw, bx, ag, by, y int32
	var h, I, ah, bz, J, ai, bA, K, aj, ak, bB, al, L, bC, bD, am int32
	var bE, an, bF, ao, f, ap, bG, g, bH, aq, ar, N, as, at, au, av int32
	var bI, z, A, B, aw, O, bJ, l, n, ax, ay, P, bK, az, bL, Q int32
	var aA, bM, aB, R, bN, aC, aD, aE, aF, S, bO, aG, bP, aH, aI, aJ int32
	var o, aK, bQ, p, u, bR, d, bS, bT, bU, aL, bV, C, k, T, aM int32
	var aN, bW, U, aO, bX, V, aP, aQ, bY, aR, W, bZ, b0, aS, b1, aT int32
	var b2, aU, b3, X, Y, Z, aV, aW, aX, q, aY, b4, aZ, a0, b5, a1 int32
	var a2, b6, a3, a4, b7, aa, a5, D, a6, a7, b8, a8, b9, ca, r, i int32
	var s, E, a9, v, ba, bb, cb, bc, cc, cd, ce, ab, ac, bd, be, ad int32
	var bf, bg, cf, bh, bi, bj, F, cg, bk, bl, bm, bn, bo, bp, ch, ci int32
	var bq, cj, br, ck, cl, G, H, bs int32
	w = 0
	bt = m.G0
	ae = 96
	c = bt - ae
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 | 1
	j = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 32
	t = c + 92
	bv = m.G0
	e = bv - ae
	m.G0 = e
	af = -1
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if w < bw {
		f = af
		goto c
	}
	if j == 0 {
		goto s
	}
	bx = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 25837860
	m.StepsLeft = b - 1
	Fn8779(m, e+32, j, x)
	a = m.M
	b = m.StepsLeft
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25872676
	m.StepsLeft = b - 1
	Fn9226(m, bu, l2, e+32, e+16)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(e)+40))
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+36)))
	if y < ag {
		goto t
	}
	h = y >> 5
u:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < I {
		goto e
	}
	ah = 1
	if base.B2i32(j == 0)&1|y&ah != 0 {
		L = ah
		goto k
	}
	if base.B2i32(x < h)|base.B2i32(h <= 0) != 0 {
		K = I
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if y&2 != 0 {
		goto v
	}
	J = bz
w:
	if J == j {
		K = I
		goto l
	}
	ai = h << 1
	if ai != 0 {
		goto x
	}
y:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	K = bA
l:
	aj = 0
	if base.B2i32(h < aj)|base.B2i32(aj < K) != 0 {
		goto e
	}
	if uint32(h) < uint32(x) {
		goto z
	}
	if x == h {
		goto A
	}
	al = 15
B:
	L = al
k:
	*(*int32)(unsafe.Add(a, uint32(t))) = L
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 25837860
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if bC&4 == 0 {
		f = h
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+48))
	am = bD - 4
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bE - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		f = h
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ao = bF - 4
	if ao == 25542640 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	f = h
c:
	m.G0 = e + 96
	ap = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ap == 15 {
		goto C
	}
	X = ap
D:
	if X <= 0 {
		goto E
	}
	if X != 7 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	H = w
f:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != bs {
		goto H
	}
I:
	m.G0 = c + 96
	m.StepsLeft = b
	return H
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	f = af
	goto c
t:
	h = by
	goto u
v:
	J = e + 38
	goto w
x:
	base.MemoryCopy(m, j, J, ai)
	goto y
z:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(j+h<<1))) = uint16(ak)
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if bB == -124 {
		L = ak
		goto k
	}
	goto e
A:
	al = -124
	goto B
F:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	H = w
	goto f
C:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bG) < uint32(f) {
		goto J
	}
K:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aK
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = c + 92
	bR = m.G0
	d = bR - 96
	m.G0 = d
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if aK < bS {
		goto d
	}
	if p == 0 {
		goto L
	}
	if 0 <= f {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
d:
	m.G0 = d + 96
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	X = b3
	goto D
J:
	g = c + 12
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = f - bH
	if aq != 1 {
		goto O
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z == c+28 {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A == 0 {
		goto Q
	}
	if 536870911 < uint32(A) {
		goto g
	}
	B = 1
	aw = A << 2
	l = A<<(uint(B)%32) | base.B2i32(uint32(B) < uint32(B<<(uint(0-base.I32_clz(aw-B))%32)-aw))
	n = z
h:
	if c+28 == n {
		goto R
	}
	aD = 1
	aE = l << (uint(aD) % 32)
	m.StepsLeft = b - 1
	aF = Fn1064(m, n, aE)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		aI = aF
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S&1 == 0 {
		goto S
	}
	aG = S & -2
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	m.StepsLeft = b - 1
	aH = Fn5610(m, bP, 2, aE, n, aG)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		aI = aH
		goto m
	}
	o = 0
b:
	if o == 0 {
		goto G
	}
	goto K
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O&1 != 0 {
		goto T
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+74)) = uint8(bJ)
	o = 0
	goto b
O:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = ar + aq
	if base.B2i32(uint32(N) < uint32(ar))|base.B2i32(536870911 < uint32(N)) != 0 {
		goto g
	}
	as = 0
	at = 1
	au = (as - base.I32_clz(N<<(uint(at)%32)-at)) & 31
	if au == as {
		goto g
	}
	av = 1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = int32(uint32(av<<(uint(au)%32)) >> (uint(av) % 32))
	n = bI
	goto h
P:
	l = 64
	n = z
	goto h
Q:
	l = 1
	n = z
	goto h
T:
	m.StepsLeft = b - 1
	Fn6732(m, O&-2)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto b
n:
	o = aJ
	goto b
R:
	ax = l << 1
	m.StepsLeft = b - 1
	ay = Fn1061(m, ax)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto U
	}
	aB = n
	R = ay
V:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = bN << 1
	if aC != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = R
	o = 1
	goto b
U:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P&1 == 0 {
		goto Y
	}
	az = P & -2
	bL = *(*int32)(unsafe.Add(a, uint32(az)+112))
	Q = 0
	m.StepsLeft = b - 1
	aA = Fn5610(m, bL, Q, ax, Q, az)
	a = m.M
	b = m.StepsLeft
	if aA == Q {
		aJ = 0
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = bM
	R = aA
	goto V
Y:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+73)) = uint8(bK)
	o = 0
	goto b
W:
	base.MemoryCopy(m, R, aB, aC)
	goto X
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aI
	aJ = aD
	goto n
S:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+73)) = uint8(bO)
	o = 0
	goto b
o:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aL
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25872676
	m.StepsLeft = b - 1
	Fn9226(m, bQ, l2, d+32, d+16)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	C = int32(*(*int16)(unsafe.Add(a, uint32(d)+36)))
	if C < aL {
		goto Z
	}
	k = C >> 5
aa:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < T {
		goto i
	}
	aM = 1
	aN = 0
	if base.B2i32(p == aN)&base.B2i32(f != aN)|C&aM != 0 {
		W = aM
		goto p
	}
	if base.B2i32(f < k)|base.B2i32(k <= 0) != 0 {
		V = T
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if C&2 != 0 {
		goto ab
	}
	U = bW
ac:
	if U == p {
		V = T
		goto q
	}
	aO = k << 1
	if aO != 0 {
		goto ad
	}
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	V = bX
q:
	aP = 0
	if base.B2i32(k < aP)|base.B2i32(aP < V) != 0 {
		goto i
	}
	if uint32(k) < uint32(f) {
		goto af
	}
	if f == k {
		goto ag
	}
	aR = 15
ah:
	W = aR
p:
	*(*int32)(unsafe.Add(a, uint32(u))) = W
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25837860
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if bZ&4 == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aS = b0 - 4
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aU = b2 - 4
	if aU == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto d
M:
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25837860
	m.StepsLeft = b - 1
	Fn8779(m, d+32, p, f)
	a = m.M
	b = m.StepsLeft
	goto o
L:
	if f != 0 {
		goto N
	}
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25837860
	goto o
Z:
	k = bV
	goto aa
ab:
	U = d + 38
	goto ac
ad:
	base.MemoryCopy(m, p, U, aO)
	goto ae
af:
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(p+k<<1))) = uint16(aQ)
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if bY == -124 {
		W = aQ
		goto p
	}
	goto i
ag:
	aR = -124
	goto ah
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f != 0 {
		goto ai
	}
	r = Y
	i = 0
aj:
	s = 0
	if r != 0 {
		goto ak
	}
	E = 2
al:
	if uint32(i) <= 15 {
		goto am
	}
	m.StepsLeft = b - 1
	ch = Fn330(m, E, i)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		goto j
	}
	if uint32(i) < 1073741823 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ci + bq
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cj - bq
	br = s
an:
	G = br
r:
	if G == 0 {
		H = w
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(G) | -489626271744
	H = 1
	goto f
ai:
	if Y != 0 {
		goto ao
	}
	Z = 2
ap:
	aV = f & 3
	aW = 0
	if 4 <= uint32(f) {
		goto aq
	}
	a5 = aW
ar:
	D = Z + a5<<1
	a6 = aV
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if base.B2i32(a7 != 8239)&base.B2i32(a7 != 8201) == 0 {
		goto at
	}
au:
	a8 = a6 - 1
	if a8 != 0 {
		D = D + 2
		a6 = a8
		goto as
	}
av:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = b9
	i = ca
	goto aj
ao:
	Z = Y
	goto ap
aq:
	aX = aW
	q = Z
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if base.B2i32(aY != 8239)&base.B2i32(aY != 8201) == 0 {
		goto ax
	}
ay:
	aZ = q + 2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if base.B2i32(a0 != 8239)&base.B2i32(a0 != 8201) == 0 {
		goto az
	}
aA:
	a1 = q + 4
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if base.B2i32(a2 != 8239)&base.B2i32(a2 != 8201) == 0 {
		goto aB
	}
aC:
	a3 = q + 6
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if base.B2i32(a4 != 8239)&base.B2i32(a4 != 8201) == 0 {
		goto aD
	}
aE:
	aa = aX + 4
	if f&-4 != aa {
		aX = aa
		q = q + 8
		goto aw
	}
	if aV == 0 {
		goto av
	}
	a5 = aa
	goto ar
ax:
	b4 = 32
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(b4)
	goto ay
az:
	b5 = 32
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(b5)
	goto aA
aB:
	b6 = 32
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(b6)
	goto aC
aD:
	b7 = 32
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(b7)
	goto aE
at:
	b8 = 32
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(b8)
	goto au
ak:
	E = r
	goto al
j:
	m.StepsLeft = b - 1
	cl = Fn5975(m, l0, r, i, s)
	a = m.M
	b = m.StepsLeft
	G = cl
	goto r
a:
	m.StepsLeft = b - 1
	ck = Fn5976(m, l0, r, i, s)
	a = m.M
	b = m.StepsLeft
	G = ck
	goto r
am:
	if i == 0 {
		goto j
	}
	a9 = i & 3
	if 4 <= uint32(i) {
		goto aF
	}
	bd = s
	be = s
aG:
	ad = E + be<<1
	bf = bd
	bg = a9
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bh = cf | bf
	bi = bg - 1
	if bi != 0 {
		ad = ad + 2
		bf = bh
		bg = bi
		goto aH
	}
	bj = bh
aI:
	if uint32(bj&65535) <= 255 {
		goto j
	}
	if 2 < uint32(i) {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[98])))
	if i == 1 {
		goto aJ
	}
	if 127 < uint32(F) {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[99]))))
	if bl == 255 {
		goto a
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if 127 < uint32(bm) {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[99]))))
	if bn == 255 {
		goto a
	}
	bo = bk + bl<<8 + bn<<2
aK:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		br = bp
		goto an
	}
	goto a
aF:
	v = E
	ba = s
	bb = s
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(v+6))))
	bc = 4
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(v+bc))))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ab = cb | (cc | (cd | (ce | ba)))
	ac = bb + bc
	if i&12 != ac {
		v = v + 8
		ba = ab
		bb = ac
		goto aL
	}
	if a9 == 0 {
		bj = ab
		goto aI
	}
	bd = ab
	be = ac
	goto aG
aJ:
	if 255 < uint32(F) {
		goto a
	}
	bo = bk + F<<2 + 16384
	goto aK
H:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto I
}
func Fn7643(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var bv, b, w, bw, aj, r, c, e, l, bx, by, ak, g, al, p, C int32
	var bz, D, bA, am, an, n, s, E, F, bB, ao, G, H, bC, ap, aq int32
	var I, x, J, ar, K, L, N, O, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, P, y, bD, aL, t int32
	var bE, h, i, bF, bG, aM, u, bH, aN, j, q, Q, bI, R, bJ, aO int32
	var aP, o, v, S, T, bK, aQ, U, V, bL, aR, aS, W, z, X, aT int32
	var Y, Z, aa, ab, ac, ad, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, ae, A, bM, a9, B, ba, bb, af, bc, ag, bd int32
	var be, ah, bf, bg, bh, ai, bN, bi, bj, bk, bl, f, k, bO, bm, bP int32
	var bn, bQ, bo, bR, bp, bS, bT, bU, bq, bV, br int32
	var bW, bs, bX, bt, bu int64
	_, _, _, _ = bA, bC, bJ, bL
	bv = m.G0
	b = bv - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj&64 != 0 {
		goto u
	}
	r = bw
v:
	c = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aj&1024 != 0 {
		goto w
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if r != 0 {
		goto x
	}
	h = 2
y:
	i = 0
	if uint32(c) < 4 {
		goto b
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bF == 45 {
		j = 2
		goto a
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if bG == 45 {
		j = 3
		goto a
	}
	aM = c << 1
	u = i
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(h+u))))
	if bH == 45 {
		goto A
	}
	aN = u + 2
	if aM != aN {
		u = aN
		goto z
	}
	ac = c
	ad = 0
c:
	aU = ac
	aV = ad
	aW = i
	aX = i
	aY = i
	aZ = 0
B:
	a0 = 0
	a1 = aU
	a2 = aV
	a3 = aZ
	a4 = aW
	a5 = a0
	a6 = aX
	a7 = aY
	a8 = a0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7&255 | a6<<8
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) < uint32(ae) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bM = base.B2i32(A == -1)
	a9 = c - ae
	if base.B2i32(bM == 0)&base.B2i32(uint32(a9) < uint32(A)) != 0 {
		goto d
	}
	if A == -1 {
		goto D
	}
	B = A
E:
	if B != 0 {
		goto F
	}
	bt = 0
G:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	bu = bt
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = bu
	m.G0 = b + 48
	m.StepsLeft = d
	return
u:
	r = w + 8
	goto v
d:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if r != 0 {
		goto I
	}
	e = 1
J:
	l = 0
	if uint32(c) < 4 {
		goto f
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bx == 45 {
		g = 2
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if by == 45 {
		g = 3
		goto g
	}
	m.StepsLeft = d - 1
	ak = Fn1010(m, e, 45, c)
	a = m.M
	d = m.StepsLeft
	if ak == 0 {
		goto f
	}
	g = ak - e
g:
	if uint32(c) <= uint32(g) {
		goto K
	}
	p = g + 1
	C = g + 5
	if C == c {
		goto h
	}
	if uint32(c) <= uint32(C) {
		goto L
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+C))))
	if bz == 45 {
		goto h
	}
	n = p
	s = l
i:
	if uint32(c) <= uint32(n) {
		x = 0
		J = l
		goto j
	}
	E = 2
	F = n + E
	if F == c {
		I = E
		goto k
	}
	if uint32(c) <= uint32(F) {
		goto l
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e+F))))
	if bB != 45 {
		goto M
	}
	I = E
k:
	x = n
	J = I
j:
	if s == 0 {
		goto N
	}
	K = 4
	L = int32(uint32(s) >> 8)
	N = s
	O = 1
O:
	if x == 0 {
		goto P
	}
	aD = g
	aE = O
	aF = x
	aG = K
	aH = J
	aI = L
	aJ = N
	aK = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ&255 | aI<<8
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) < uint32(P) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = base.B2i32(y == -1)
	aL = c - P
	if base.B2i32(bD == 0)&base.B2i32(uint32(aL) < uint32(y)) != 0 {
		goto e
	}
	if y == -1 {
		goto R
	}
	t = y
S:
	if t != 0 {
		goto T
	}
	bs = 0
U:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	bu = bs
	goto H
I:
	e = r
	goto J
m:
	aC = 0
	aD = aw
	aE = ax
	aF = aB
	aG = ay
	aH = aC
	aI = az
	aJ = aA
	aK = aC
	goto Q
n:
	aw = at
	ax = av
	ay = au
	az = l
	aA = l
	aB = 0
	goto m
f:
	as = 0
	at = c
	au = as
	av = as
	goto n
K:
	al = 0
	at = g
	au = al
	av = al
	goto n
l:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ao = 3
	G = n + ao
	if G == c {
		I = ao
		goto k
	}
	if uint32(c) <= uint32(G) {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	bC = base.B2i32(H == 45)
	if H == 45 {
		goto V
	}
	ap = 0
W:
	if H == 45 {
		goto X
	}
	aq = 0
Y:
	x = ap
	J = aq
	goto j
Z:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if uint32(c) <= uint32(p) {
		goto Z
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	bA = base.B2i32(uint32((D&223-65)&255) < 26)
	if uint32((D&223-65)&255) < 26 {
		goto aa
	}
	am = p
ab:
	if uint32((D&223-65)&255) < 26 {
		goto ac
	}
	an = 0
ad:
	n = am
	s = an
	goto i
L:
	n = p
	s = l
	goto i
aa:
	am = g + 6
	goto ab
ac:
	an = p
	goto ad
V:
	ap = n
	goto W
X:
	aq = 3
	goto Y
N:
	ar = 0
	K = ar
	L = l
	N = l
	O = ar
	goto O
P:
	aw = g
	ax = O
	ay = K
	az = L
	aA = N
	aB = 0
	goto m
R:
	t = aL
	goto S
T:
	if t != 0 {
		goto ae
	}
af:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bs = bW
	goto U
ae:
	base.MemoryCopy(m, b+32, P+e, t)
	goto af
x:
	h = r
	goto y
b:
	ac = c
	ad = 0
	goto c
a:
	if uint32(c) <= uint32(j) {
		goto ag
	}
	q = j + 1
	Q = j + 5
	if Q == c {
		goto o
	}
	if uint32(c) <= uint32(Q) {
		goto ah
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(h+Q<<1))))
	if bI == 45 {
		goto o
	}
	o = q
	v = i
p:
	if uint32(c) <= uint32(o) {
		z = 0
		X = i
		goto q
	}
	S = 2
	T = o + S
	if T == c {
		W = S
		goto r
	}
	if uint32(c) <= uint32(T) {
		goto s
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(h+T<<1))))
	if bK != 45 {
		goto ai
	}
	W = S
r:
	z = o
	X = W
q:
	if v == 0 {
		goto aj
	}
	Y = 4
	Z = int32(uint32(v) >> 8)
	aa = v
	ab = 1
ak:
	if z == 0 {
		goto al
	}
	a1 = j
	a2 = ab
	a3 = z
	a4 = Y
	a5 = X
	a6 = Z
	a7 = aa
	a8 = 1
	goto C
A:
	if u == aM {
		goto b
	}
	j = u >> 1
	goto a
ag:
	ac = j
	ad = 0
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aQ = 3
	U = o + aQ
	if U == c {
		W = aQ
		goto r
	}
	if uint32(c) <= uint32(U) {
		goto s
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(h+U<<1))))
	bL = base.B2i32(V == 45)
	if V == 45 {
		goto am
	}
	aR = 0
an:
	if V == 45 {
		goto ao
	}
	aS = 0
ap:
	z = aR
	X = aS
	goto q
aq:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(c) <= uint32(q) {
		goto aq
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h+q<<1))))
	bJ = base.B2i32(uint32((R&65503-65)&65535) < 26)
	if uint32((R&65503-65)&65535) < 26 {
		goto ar
	}
	aO = q
as:
	if uint32((R&65503-65)&65535) < 26 {
		goto at
	}
	aP = 0
au:
	o = aO
	v = aP
	goto p
ah:
	o = q
	v = i
	goto p
ar:
	aO = j + 6
	goto as
at:
	aP = q
	goto au
am:
	aR = o
	goto an
ao:
	aS = 3
	goto ap
aj:
	aT = 0
	Y = aT
	Z = i
	aa = i
	ab = aT
	goto ak
al:
	aU = j
	aV = ab
	aW = Y
	aX = Z
	aY = aa
	aZ = 0
	goto B
D:
	B = a9
	goto E
F:
	ba = b + 32
	bb = 1
	af = h + ae<<(uint(bb)%32)
	bc = B << (uint(bb) % 32)
	ag = bc - 2
	bd = 14
	if ag&bd != bd {
		goto av
	}
	bk = af
	bl = ba
aw:
	if 14 <= uint32(ag) {
		goto ax
	}
t:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+33))
	bt = bX
	goto G
av:
	be = 1
	ah = af
	bf = ba
	bg = 0 - (int32(uint32(ag)>>(uint(be)%32))+be)&7
ay:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bh = 1
	ai = bf + bh
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bN)
	bi = ah + 2
	bj = bg + bh
	if bj != 0 {
		ah = bi
		bf = ai
		bg = bj
		goto ay
	}
	bk = bi
	bl = ai
	goto aw
ax:
	f = bk
	k = bl
az:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(bO)
	bm = 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f+bm))))
	*(*uint8)(unsafe.Add(a, uint32(k+bm))) = uint8(bP)
	bn = 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+bn))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(bQ)
	bo = 6
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f+bo))))
	*(*uint8)(unsafe.Add(a, uint32(k+bn))) = uint8(bR)
	bp = 8
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f+bp))))
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	*(*uint8)(unsafe.Add(a, uint32(k+bo))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	*(*uint8)(unsafe.Add(a, uint32(k+7))) = uint8(bU)
	bq = k + bp
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(bV)
	br = f + 16
	if br != af+bc {
		f = br
		k = bq
		goto az
	}
	goto t
	goto t
}
func Fn7719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, af, ag, y, e, z, A, f, ah, g, h, i, B, C, D, j int32
	var E, F, G, H, I, ai, k, l, n, J, K, o, L, N, O, P int32
	var p, Q, q, r, s, R, S, t, T, U, V, W, aj, u, v, w int32
	var X, Y, Z, x, aa, ab, ac, ad, ae, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d != af {
		c = 0
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y&64 != 0 {
		goto b
	}
	e = ag
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if y&1024 != 0 {
		goto d
	}
	p = 1
	if z&p != 0 {
		goto e
	}
	if d == 0 {
		c = p
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l1)))
	u = e
	v = aj
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	if uint32((w-97)&65535) < 26 {
		goto g
	}
	X = w
h:
	Y = 65535
	Z = X & Y
	x = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if uint32((x-97)&Y) < 26 {
		goto i
	}
	aa = x
j:
	ab = aa & 65535
	ac = base.B2i32(Z == ab)
	if ab != Z {
		c = ac
		goto a
	}
	ad = 2
	ae = u + ad
	if uint32(ae) < uint32(e+d<<1) {
		u = ae
		v = v + ad
		goto f
	}
	c = ac
a:
	m.StepsLeft = a
	return c
b:
	e = l0 + 8
	goto c
d:
	A = e + d
	f = 1
	if z&f != 0 {
		goto k
	}
	if d == 0 {
		c = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = e
	l = ai
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if uint32((n-97)&65535) < 26 {
		goto m
	}
	J = n
n:
	K = J & 65535
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if uint32((o-97)&255) < 26 {
		goto o
	}
	L = o
p:
	N = L & 255
	O = base.B2i32(K == N)
	if N != K {
		c = O
		goto a
	}
	P = k + 1
	if uint32(P) < uint32(A) {
		k = P
		l = l + 2
		goto l
	}
	c = O
	goto a
k:
	if d == 0 {
		c = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = e
	h = ah
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if uint32((i-97)&255) < 26 {
		goto r
	}
	B = i
s:
	C = 255
	D = B & C
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((j-97)&C) < 26 {
		goto t
	}
	E = j
u:
	F = E & 255
	G = base.B2i32(D == F)
	if F != D {
		c = G
		goto a
	}
	H = 1
	I = g + H
	if uint32(I) < uint32(A) {
		g = I
		h = h + H
		goto q
	}
	c = G
	goto a
r:
	B = i - 32
	goto s
t:
	E = j - 32
	goto u
m:
	J = n - 32
	goto n
o:
	L = o - 32
	goto p
e:
	if d == 0 {
		c = p
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = e
	r = Q
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if uint32((s-97)&65535) < 26 {
		goto w
	}
	R = s
x:
	S = R & 65535
	t = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if uint32((t-97)&255) < 26 {
		goto y
	}
	T = t
z:
	U = T & 255
	V = base.B2i32(S == U)
	if U != S {
		c = V
		goto a
	}
	W = r + 1
	if uint32(W) < uint32(Q+d) {
		q = q + 2
		r = W
		goto v
	}
	c = V
	goto a
w:
	R = s - 32
	goto x
y:
	T = t - 32
	goto z
g:
	X = w - 32
	goto h
i:
	aa = x - 32
	goto j
}
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, d, g, j, k, l, n, e, o, w, p, x, h, y, f int32
	var q, r, s, z, A, B, t, i, C, D, u int32
	var E, F int64
	v = m.G0
	b = v - 144
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if g == 0 {
		goto h
	}
	if d&384 == 0 {
		e = 8519562
		goto a
	}
	j = g & 255
	if uint32(j-5) < 11 {
		goto e
	}
	switch j - 1 {
	case 0, 2:
		goto e
	case 1, 3:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 144
	m.StepsLeft = c
	return u
d:
	o = b + 32
	base.MemoryCopy(m, o, l2, int32(108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16 | p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25536196
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x | 1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	m.StepsLeft = c - 1
	y = Fn7796(m, l0, g, o, l3, b+p)
	a = m.M
	c = m.StepsLeft
	if y == h {
		i = h
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(f+271820) < 547580 {
		goto b
	}
	if f < 0 {
		goto j
	}
	if f != 275760 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 10 {
		goto k
	}
	s = base.B2i32(r < 10)
l:
	if s != 0 {
		goto b
	}
c:
	t = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 760, t, 1)
	a = m.M
	c = m.StepsLeft
	i = t
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	u = i
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn11038(m, l0, 745, b, 1)
	a = m.M
	c = m.StepsLeft
	u = 0
	goto f
h:
	if d&8192 == 0 {
		e = 8464644
		goto a
	}
	if d&384 != 0 {
		goto d
	}
	e = 8488334
	goto a
e:
	k = 2
	l = d & k
	if int32(uint32(l)>>1) != int32(uint32(d&4)>>(uint(k)%32)) {
		goto m
	}
	if d&8196 != 0 {
		goto d
	}
	e = 8464920
	goto a
i:
	if d&8192 != 0 {
		goto d
	}
	e = 8464644
	goto a
m:
	if l != 0 {
		goto n
	}
	n = 8536996
o:
	e = n
	goto a
n:
	n = 8464920
	goto o
b:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = B
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l4))) = F
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = E
	i = 1
	goto g
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < A {
		goto c
	}
	goto b
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= 0 {
		goto c
	}
	goto b
j:
	if f != -271821 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 4 {
		goto p
	}
	s = base.B2i32(3 < q)
	goto l
}
func Fn7956(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, b, x, n, o, i, y, p, j, k, q, r, z, A, e int32
	var B, s, C, f, t, D, E, F, G, l, H, I, u, J, K, L int32
	var N int32
	var O, g, d, v, P int64
	h = 0
	w = m.G0
	b = w - 224
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 8
	o = *(*int32)(unsafe.Add(a, uint32(x-n)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25536256
	i = *(*int32)(unsafe.Add(a, uint32(o+16)))
	O = *(*int64)(unsafe.Add(a, uint32(o+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y
	p = 56
	j = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i & 255
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = int32(uint32(i)>>(uint(n)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25536196
	k = b + p
	base.MemoryFill(m, k, h, int32(112))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | q
	g = -1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 168 | q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	r = b + 200
	m.StepsLeft = c - 1
	z = Fn7794(m, l0, r, b+184, h, k)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
		*(*int32)(unsafe.Add(a, uint32(b))) = 25536136
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
		e = 0
		m.StepsLeft = c - 1
		B = Fn7805(m, l0, r, k, e, b+16)
		a = m.M
		c = m.StepsLeft
		if B == e {
			l = e
		} else {
			s = 0
			*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
			C = 45
			*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(C)
			*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
			m.StepsLeft = c - 1
			f = Fn6851(m, l0, 25540512, 8637760, b+208)
			a = m.M
			c = m.StepsLeft
			if f == s {
				l = e
			} else {
				t = 16
				D = *(*int32)(unsafe.Add(a, uint32(b)+24))
				E = *(*int32)(unsafe.Add(a, uint32(b)+20))
				F = *(*int32)(unsafe.Add(a, uint32(b)+16))
				*(*int64)(unsafe.Add(a, uint32(f+t))) = base.I64_extend_i32_u(D|(E<<8|F<<12)) | -541165879296
				P = *(*int64)(unsafe.Add(a, uint32(b)+32))
				*(*int64)(unsafe.Add(a, uint32(f+24))) = P
				G = *(*int32)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(G-t))) = base.I64_extend_i32_u(f) | -498216206336
				l = 1
			}
		}
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(H))) = I
		u = l
	} else {
		u = h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+172))
	N = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	m.G0 = b + 224
	m.StepsLeft = c
	return u
}
func Fn7959(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, b, x, n, o, i, y, p, j, k, q, r, z, A, e int32
	var B, s, C, f, t, D, E, F, G, l, H, I, u, J, K, L int32
	var N int32
	var O, g, d, v, P int64
	h = 0
	w = m.G0
	b = w - 224
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 8
	o = *(*int32)(unsafe.Add(a, uint32(x-n)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25536256
	i = *(*int32)(unsafe.Add(a, uint32(o+16)))
	O = *(*int64)(unsafe.Add(a, uint32(o+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y
	p = 56
	j = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i & 255
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = int32(uint32(i)>>(uint(n)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25536196
	k = b + p
	base.MemoryFill(m, k, h, int32(112))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | q
	g = -1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 168 | q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	r = b + 200
	m.StepsLeft = c - 1
	z = Fn7794(m, l0, r, b+184, h, k)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
		*(*int32)(unsafe.Add(a, uint32(b))) = 25536156
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
		e = 0
		m.StepsLeft = c - 1
		B = Fn7803(m, l0, r, k, e, b+16)
		a = m.M
		c = m.StepsLeft
		if B == e {
			l = e
		} else {
			s = 0
			*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
			C = 45
			*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(C)
			*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
			m.StepsLeft = c - 1
			f = Fn6851(m, l0, 25540536, 8637760, b+208)
			a = m.M
			c = m.StepsLeft
			if f == s {
				l = e
			} else {
				t = 16
				D = *(*int32)(unsafe.Add(a, uint32(b)+24))
				E = *(*int32)(unsafe.Add(a, uint32(b)+20))
				F = *(*int32)(unsafe.Add(a, uint32(b)+16))
				*(*int64)(unsafe.Add(a, uint32(f+t))) = base.I64_extend_i32_u(D|(E<<8|F<<12)) | -541165879296
				P = *(*int64)(unsafe.Add(a, uint32(b)+32))
				*(*int64)(unsafe.Add(a, uint32(f+24))) = P
				G = *(*int32)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(G-t))) = base.I64_extend_i32_u(f) | -498216206336
				l = 1
			}
		}
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(H))) = I
		u = l
	} else {
		u = h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+172))
	N = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	m.G0 = b + 224
	m.StepsLeft = c
	return u
}
func Fn8425(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, Y, b, Z, w, e, x, aa, ab, ac, y, f, ad, g, ae, af int32
	var i, ag, ah, j, z, A, B, ai, aj, k, ak, C, D, E, al, am int32
	var an, h, l, n, F, ao, G, ap, H, d, I, o, J, K, p, L int32
	var N, O, P, Q, aq, R, S, ar, T, as, q, r, at, s, au, av int32
	var aw, ax, ay, t, U, V, W, X, u int64
	var az float64
	v = 0
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 8
	e = *(*int32)(unsafe.Add(a, uint32(Z-w)))
	aw = int64(*(*int8)(unsafe.Add(a, uint32(e+40))))
	az = *(*float64)(unsafe.Add(a, uint32(e+16)))
	x = 24
	ax = *(*int64)(unsafe.Add(a, uint32(e+x)))
	ay = *(*int64)(unsafe.Add(a, uint32(e+32)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + w | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(ay)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_trunc_sat_f64_s(az)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw&4294967295 | -541165879296
	m.StepsLeft = c - 1
	ab = Fn8290(m, l0, b+x, b)
	a = m.M
	c = m.StepsLeft
	if ab == v {
		s = v
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(ac)
	if 0 <= t {
		goto e
	}
	y = 45
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(y)
	U = t >> 63
	V = t ^ U - U
	W = 1000000000
	X = base.I64_div_u_s(V, W)
	f = base.I32_wrap_i64(X)
	ad = base.I32_div_s(f, int32(36000))
	g = 48
	ae = ad + g
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(ae)
	af = base.I32_div_s(f, int32(3600))
	i = 10
	ag = base.I32_rem_s(af, i)
	ah = ag + g
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(ah)
	j = 60
	z = base.I32_div_s(f, j)
	A = base.I32_rem_s(z, j)
	B = base.I32_div_s(base.I32_extend8_s(A), i)
	ai = B + g
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ai)
	aj = A - B*i + g
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aj)
	k = f - z*j
	u = V - X*W
	if k|base.B2i32(u != 0) == 0 {
		goto g
	}
	ak = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(ak)
	C = 10
	D = base.I32_div_s(base.I32_extend8_s(k), C)
	E = 48
	al = D + E
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(al)
	am = k - D*C + E
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(am)
	if u == 0 {
		goto h
	}
	an = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(an)
	h = 100000000
	l = 10
	n = base.I32_wrap_i64(u)
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = base.I32_div_u_s(n, h)
	ao = F + 48
	*(*uint8)(unsafe.Add(a, uint32(b - -64 + l))) = uint8(ao)
	G = l + 1
	ap = base.I32_div_u_s(h, int32(10))
	H = n - h*F
	if H != 0 {
		h = ap
		l = G
		n = H
		goto i
	}
	d = G
d:
	I = 0
	o = b - -64
	if uint32(d) <= 2 {
		goto j
	}
	if uint32(d) < 1073741823 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aq + R
	S = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, S)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ar - R
	r = S
k:
	if r == 0 {
		s = I
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(at-16))) = base.I64_extend_i32_u(r) | -489626271744
	s = 1
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	m.G0 = b + 96
	m.StepsLeft = c
	return s
e:
	y = 43
	goto f
g:
	d = 6
	goto d
h:
	d = 9
	goto d
b:
	r = q
	goto k
a:
	m.StepsLeft = c - 1
	as = Fn5977(m, l0, o, d, I)
	a = m.M
	c = m.StepsLeft
	q = as
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	if T != 0 {
		q = T
		goto b
	}
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if d == 1 {
		goto m
	}
	if base.I32_extend8_s(p) < 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[99]))))
	if L == 255 {
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	if N < 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[99]))))
	if O == 255 {
		goto a
	}
	P = K + L<<8 + O<<2
n:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto a
	}
	q = Q
	goto b
m:
	P = K + p<<2 + 16384
	goto n
}
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, e, x, p, q, j, h, S, l, T, y, U, n, z, A int32
	var r, s, B, V, W, t, i, k, C, u, v, D, w, X, E, F int32
	var G, H, I, J, K, c, L, d, Y, N, Z, O, aa, P, ab, o int32
	var ac, ad, ae, af, Q, f, ag int32
	g = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == g {
		goto f
	}
	m.StepsLeft = b - 1
	p = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		f = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = q << 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto g
	}
	z = j + 14
	if z == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		s = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = g
a:
	if l1 != 0 {
		goto i
	}
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	f = g
	goto a
b:
	k = t + 4
	if i < 0 {
		f = k
		goto a
	}
	C = i + 1
	u = C & 7
	if u == 0 {
		goto k
	}
	v = k
	D = u
	w = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(X)
	E = v + 2
	F = 1
	G = w + F
	H = D - F
	if H != 0 {
		v = E
		D = H
		w = G
		goto l
	}
	I = E
	J = i - u + 1
	K = G
m:
	if uint32(i) < 7 {
		f = k
		goto a
	}
	c = I
	L = J + 8
	d = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	N = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(c+N))) = uint16(Z)
	O = 4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+N))))
	*(*uint16)(unsafe.Add(a, uint32(c+O))) = uint16(aa)
	P = 6
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(c+P))) = uint16(ab)
	o = 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	*(*uint16)(unsafe.Add(a, uint32(c+o))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+P))))
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(af)
	Q = L - o
	if o < Q {
		c = c + 16
		L = Q
		d = d + o
		goto n
	}
	f = k
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = j + 10
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = V
	i = W
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if j+2 <= S {
		t = h
		i = q
		goto b
	}
	l = j + 14
	if h == 25542640 {
		goto o
	}
	if l != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
q:
	y = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	B = y
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		B = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = g
	goto a
p:
	m.StepsLeft = b - 1
	U = Fn1064(m, h, l)
	a = m.M
	b = m.StepsLeft
	n = U
	goto e
o:
	if l == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	T = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	n = T
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = j + 10
	t = s
	i = q
	goto b
h:
	A = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	s = A
	goto c
k:
	I = k
	J = C
	K = p
	goto m
i:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto j
}
func Fn8680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, c, S, i, B, T, r, C, D, e, s, U, E, t, u int32
	var V, F, W, X, G, Y, Z, H, aa, d, I, j, v, J, w, ab int32
	var ac, ad, x, ae, k, l, K, af, L, n, N, y, ag, o, p, O int32
	var q, P, ah, z, A, ai, Q, g, h int32
	_ = ag
	f = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i < f {
		goto f
	}
	B = i >> 5
g:
	switch B - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		h = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if U == 0 {
		goto j
	}
	E = -1
	if s <= 0 {
		g = E
		goto a
	}
	t = 0
	u = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(V+u)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto l
	}
	G = t + 1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G < Y {
		t = G
		u = u + 4
		goto k
	}
	g = E
a:
	h = base.B2i32(0 <= g)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
j:
	P = -1
	if s <= 0 {
		g = P
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = ah
	A = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai == l1 {
		goto n
	}
	Q = A + 1
	if s != Q {
		z = z + 4
		A = Q
		goto m
	}
	g = P
	goto a
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 0 {
		goto o
	}
	w = I
p:
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, w, d)
	a = m.M
	b = m.StepsLeft
	h = ad
	goto b
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&2 != 0 {
		goto q
	}
	H = Z
r:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	d = aa
	goto e
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&2 != 0 {
		goto s
	}
	r = T
t:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if C&64512 != 55296 {
		goto d
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if D&64512 != 56320 {
		goto d
	}
	d = C<<10 + D - 56613888
	goto e
f:
	B = S
	goto g
s:
	r = l1 + 6
	goto t
l:
	g = t
	goto a
q:
	H = l1 + 6
	goto r
u:
	if 1114111 < uint32(d) {
		h = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if d < ae {
		q = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = k - 1
	K = 2
	if base.B2i32(k == K)|base.B2i32(k < K) != 0 {
		q = l
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(x+k<<2-8)))
	if af <= d {
		q = l
		goto c
	}
	L = 0
	n = int32(uint32(l) >> 1)
	N = l
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+n<<2)))
	ag = base.B2i32(d < y)
	if d < y {
		goto w
	}
	o = n
x:
	if d < y {
		goto y
	}
	p = N
z:
	O = int32(uint32(o+p) >> 1)
	if o != O {
		L = o
		n = O
		N = p
		goto v
	}
	q = p
c:
	h = q & 1
	goto b
o:
	j = l0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if v == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if J == 0 {
		j = v + 4
		goto A
	}
	w = J
	goto p
w:
	o = L
	goto x
y:
	p = n
	goto z
n:
	g = A
	goto a
}
func Fn8722(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ae, af, B, c, ag, C, D, ah, q, r, E, ai, F, b, s, t int32
	var g, aj, u, ak, G, al, i, v, j, H, k, I, am, h, w, an int32
	var ao, ap, e, J, K, aq, x, L, l, n, ar, as, at, y, N, o int32
	var au, O, av, P, Q, aw, R, S, ax, T, U, ay, V, W, az, X int32
	var Y, aA, Z, aB, f, z, aC, aa, aD, ab, ac, aE, ad int32
	var p, A int64
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae <= 0 {
		goto j
	}
	ad = 0
k:
	m.StepsLeft = d
	return ad
j:
	af = *(*int32)(unsafe.Add(a, _consts[100]))
	if af == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, _consts[102]))
	if ac <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
d:
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
	ad = aE
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B <= 0 {
		goto m
	}
	ab = B
n:
	*(*int32)(unsafe.Add(a, _consts[102])) = ab
	goto d
m:
	m.StepsLeft = d - 1
	c = Fn1061(m, 32)
	a = m.M
	d = m.StepsLeft
	if c == 0 {
		goto o
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag <= 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
e:
	*(*int32)(unsafe.Add(a, _consts[101])) = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aB <= 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if z != 0 {
		goto q
	}
r:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if aC != 0 {
		goto s
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa != 25542640 {
		goto t
	}
u:
	m.StepsLeft = d - 1
	Fn1062(m, c)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
f:
	*(*int32)(unsafe.Add(a, _consts[103])) = 4838
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = aD
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto f
p:
	C = 0
	m.StepsLeft = d - 1
	D = Fn8614(m, C, 8403854, 8487735, 4839, c, l0)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C < ah {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	E = 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ai != 0 {
		goto v
	}
	F = r
w:
	b = q + F&65535
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s <= 39 {
		goto x
	}
	t = 0
	g = b + s
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = aj - s
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak <= t {
		goto y
	}
	N = t
z:
	o = N
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < au {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O < av {
		goto A
	}
	P = 0
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q < aw {
		goto C
	}
	R = 0
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S < ax {
		goto E
	}
	T = 0
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U < ay {
		goto G
	}
	V = 0
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W < az {
		goto I
	}
	X = 0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y < aA {
		goto K
	}
	Z = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
g:
	goto e
v:
	F = r<<(uint(E)%32) | int32(uint32(r)>>(uint(E)%32))
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	o = 0
	goto c
y:
	G = 0
	if g&3|(G|base.B2i32(u <= 0)|G) != 0 {
		goto M
	}
	if uint32(u) <= 15 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al != 1416784179 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if i&56 != 0 {
		goto a
	}
	v = int32(uint32(i)>>6) & 3
	if 1 < uint32(v) {
		goto a
	}
	j = i & 7
	H = 0
	if base.B2i32(3 <= uint32(j))|base.B2i32(base.B2i32(base.B2i32(2 != j)&1 == H)&(base.B2i32(t == v)|0) == H) != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	I = k<<1 + 16
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	h = am | i<<4&983040
	switch j {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	w = h + I
h:
	if uint32(u) < uint32(w) {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	m.StepsLeft = d - 1
	e = Fn1061(m, 40)
	a = m.M
	d = m.StepsLeft
	if e == 0 {
		goto P
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(v)
	K = an << 9
	aq = int32(uint32(K+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(J)
	x = i<<8&983040 | ao
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*uint16)(unsafe.Add(a, uint32(e)+30)) = uint16(ap)
	L = g + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	l = L + k<<1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	if uint32(x) < uint32(h) {
		goto Q
	}
	n = h - 2
R:
	switch j - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l+n<<1))))
	y = ar
i:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	N = e
	goto z
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = 0
	goto c
O:
	w = h<<2 + I
	goto h
N:
	w = (h+k)<<1 + 16
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	o = 0
	goto c
Q:
	n = x
	goto R
T:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	y = at
	goto i
S:
	as = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	y = as
	goto i
A:
	P = b + O
	goto B
C:
	R = b + Q
	goto D
E:
	T = b + S
	goto F
G:
	V = b + U
	goto H
I:
	X = b + W
	goto J
K:
	Z = b + Y
	goto L
q:
	if z != 25542640 {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto r
U:
	m.StepsLeft = d - 1
	Fn1062(m, z)
	a = m.M
	d = m.StepsLeft
	goto V
s:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn1062(m, f)
	a = m.M
	d = m.StepsLeft
	goto b
t:
	m.StepsLeft = d - 1
	Fn1062(m, aa)
	a = m.M
	d = m.StepsLeft
	goto u
}
func Fn8896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, t, u, v, n, h, c, e, w, x, P, Q, o, p, y int32
	var q, r, z, R, A, B, C, s, D, E, F, G, i, H, j, k int32
	var S, I, T, g, U, J, V, K, L, f, N, O int32
	d = l3
	if d < 0 {
		goto e
	}
	if uint32(d) < 32 {
		goto f
	}
	if base.B2i32(65535 < uint32(d))|base.B2i32(l2 <= l1) == 0 {
		goto g
	}
	if uint32(d) < 65536 {
		goto h
	}
	v = 2
i:
	n = d
	h = v
j:
	if l7 == 0 {
		c = h
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn8470(m, l7, l5, h)
	b = m.M
	a = m.StepsLeft
	c = h
	e = n
b:
	if l1^2147483647 < c {
		f = -1
		goto a
	}
	if l2 <= l1 {
		goto c
	}
	if 0 <= e {
		goto k
	}
	o = l1 + c
	if l2 < o {
		f = o
		goto a
	}
	if c <= 0 {
		goto l
	}
	p = c & 3
	if p == 0 {
		goto m
	}
	y = l1 + p
	q = l0 + l1<<1
	r = l4
	z = p
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint16)(unsafe.Add(b, uint32(r))))
	*(*uint16)(unsafe.Add(b, uint32(q))) = uint16(R)
	A = 2
	B = r + A
	C = z - 1
	if C != 0 {
		q = q + A
		r = B
		z = C
		goto n
	}
	s = y
	D = c & -4
	E = y
	F = B
o:
	if uint32(c) < 4 {
		f = E
		goto a
	}
	G = s
	i = 0
	H = D + 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + s<<1 + i
	k = F + i
	S = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(S)
	I = 2
	T = int32(*(*uint16)(unsafe.Add(b, uint32(k+I))))
	*(*uint16)(unsafe.Add(b, uint32(j+I))) = uint16(T)
	g = 4
	U = int32(*(*uint16)(unsafe.Add(b, uint32(k+g))))
	*(*uint16)(unsafe.Add(b, uint32(j+g))) = uint16(U)
	J = 6
	V = int32(*(*uint16)(unsafe.Add(b, uint32(k+J))))
	*(*uint16)(unsafe.Add(b, uint32(j+J))) = uint16(V)
	K = G + g
	L = H - g
	if g < L {
		G = K
		i = i + 8
		H = L
		goto p
	}
	f = K
a:
	m.StepsLeft = a
	return f
d:
	O = 1
	*(*uint16)(unsafe.Add(b, uint32(l0+l1<<(uint(O)%32)))) = uint16(N)
	m.StepsLeft = a
	return l1 + O
e:
	if l7 != 0 {
		goto q
	}
r:
	if l6&16384 != 0 {
		goto s
	}
	l = d ^ -1
	if l2 <= l1 {
		goto t
	}
	if uint32(d) < 4294901760 {
		goto u
	}
	N = l
	goto d
q:
	m.StepsLeft = a - 1
	Fn8469(m, l7, l5)
	b = m.M
	a = m.StepsLeft
	goto r
s:
	m.StepsLeft = a
	return l1
t:
	c = l5
	e = l
	goto b
u:
	c = l5
	e = l
	goto b
f:
	n = -1
	h = d
	goto j
g:
	t = 1
	*(*uint16)(unsafe.Add(b, uint32(l0+l1<<(uint(t)%32)))) = uint16(d)
	u = l1 + t
	if l7 == 0 {
		f = u
		goto a
	}
	m.StepsLeft = a - 1
	Fn8470(m, l7, l5, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return u
h:
	v = 1
	goto i
c:
	f = l1 + c
	goto a
k:
	if uint32(e) <= 65535 {
		N = e
		goto d
	}
	if 1114111 < uint32(e) {
		goto c
	}
	w = l1 + 1
	if l2 <= w {
		goto c
	}
	x = 1
	P = e&1023 | 56320
	*(*uint16)(unsafe.Add(b, uint32(l0+w<<(uint(x)%32)))) = uint16(P)
	Q = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(b, uint32(l0+l1<<(uint(x)%32)))) = uint16(Q)
	m.StepsLeft = a
	return l1 + 2
l:
	m.StepsLeft = a
	return l1
m:
	s = l1
	D = c
	E = o
	F = l4
	goto o
}
func Fn9098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, u, g, h, l, n, v, R, e, i, S, w, o, x, p int32
	var f, q, j, T, U, y, V, z, A, W, B, r, C, D, E, X int32
	var F, Y, Z, aa, s, t, G, ab, H, ac, ad, ae, k, d, af, I int32
	var J, K, ag, ah, L, ai, N, aj, O, ak, P int32
	_, _ = ac, ag
	Q = m.G0
	c = Q - 192
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if u == -1 {
		goto a
	}
	g = u
	h = 0
	l = c - -64
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 10
	v = base.I32_div_u_s(g, n)
	R = g - v*n | 48
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(R)
	e = l + 2
	i = h + 1
	if uint32(g) < uint32(n) {
		goto d
	}
	if uint32(h) < 63 {
		g = v
		h = i
		l = e
		goto c
	}
d:
	if uint32(h) <= 62 {
		goto e
	}
f:
	w = 0
	if 4 <= uint32(i) {
		goto g
	}
	C = w
h:
	D = C << 1
	E = e - D - 2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	F = c - -64 + D
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(Y)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(X)
b:
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	if aa == 0 {
		goto a
	}
	s = c - -64 | 2
	t = -1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = t + 1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if ab != 0 {
		s = s + 2
		t = G
		goto i
	}
	if 2147483646 < uint32(G) {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	ac = Fn8749(m, c, c - -64, H, t+2)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = base.I32_extend16_s(ae)
	if k < H {
		goto j
	}
	d = k >> 5
k:
	if d != 0 {
		goto l
	}
	L = k
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if L&4 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aj - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = ak - 4
	if P == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 192
	m.StepsLeft = b
	return l1
e:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(S)
	if i == 1 {
		goto b
	}
	goto f
g:
	o = 1
	x = int32(uint32(i) >> (uint(o) % 32))
	if uint32(x) <= uint32(o) {
		goto n
	}
	p = x
o:
	f = c - -64
	q = w
	j = e - 2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(U)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(T)
	y = e + (q^2147483646)<<1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	z = 2
	A = f + z
	W = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(V)
	B = 4
	r = q + z
	if p&2147483646 != r {
		f = f + B
		q = r
		j = j - B
		goto p
	}
	if p&1 == 0 {
		goto b
	}
	C = r
	goto h
n:
	p = o
	goto o
j:
	d = ad
	goto k
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k&2 != 0 {
		goto q
	}
	I = af
r:
	J = 0
	if J < d {
		goto s
	}
	K = J
t:
	m.StepsLeft = b - 1
	ag = Fn8749(m, l1, I, d>>31&d, K)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	L = ah
	goto m
q:
	I = c + 6
	goto r
s:
	K = d
	goto t
}
func Fn9146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, au, q, av, c, J, aw, ax, ay, az, aA, f, C, K, L int32
	var N, D, i, aB, O, aC, P, aD, E, e, Q, aE, g, r, R, aF int32
	var j, S, T, aG, U, V, W, aH, X, aI, aJ, s, t, F, u, aK int32
	var aL, aM, aN, aO, v, aP, aQ, Y, aR, Z, k, l, aS, aa, aT, h int32
	var w, ab, aU, n, ac, ad, aV, ae, af, ag, aW, ah, aX, aY, x, y int32
	var G, z, aZ, a0, a1, a2, a3, A, a4, a5, ai, a6, aj, o, B, a7 int32
	var ak, a8, a9, al, ba, H, bb, bc, am, bd, an, p, be, I, bf, ao int32
	var ap, aq, ar, as float64
	at = m.G0
	d = at - 32
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < au {
		goto a
	}
	q = l1 - 2440588
	if l1 <= q {
		goto m
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	J = d + 20
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+232))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32, int32))(m, J, l0, l2)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ay {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9137(m, d+4, J, c, q, l2)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < az {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(aA)
	f = c - 1
	if f < c {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(K <= 10)|base.B2i32(5 < av) == 0 {
		goto q
	}
	L = f + 1
	if f <= L {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
n:
	C = c + 2636
	if c <= C {
		goto p
	}
	goto o
f:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = 60
	aC = base.I32_div_u_s(i-1, O)
	P = 0
	aD = base.I32_div_u_s(P-i, O)
	if P < i {
		goto t
	}
	E = aD ^ -1
u:
	e = d + 20
	Q = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q < aE {
		k = Q
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 5111
	*(*int32)(unsafe.Add(a, _consts[105])) = 1363
	m.StepsLeft = b - 1
	j = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	l = U
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aS {
		goto a
	}
	if q < l {
		goto y
	}
	ak = l
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+152))
	m.StepsLeft = b - 1
	al = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 0)
	a = m.M
	b = m.StepsLeft
	if al <= D {
		H = D
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ba&16 != 0 {
		H = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
q:
	D = f
	i = C
	goto f
r:
	N = c + 2637
	if C <= N {
		D = L
		i = N
		goto f
	}
	goto s
t:
	E = aC
	goto u
b:
	l = k
	goto d
h:
	m.StepsLeft = b - 1
	W = Fn8593(m, V, c)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aH {
		goto A
	}
	if W != 0 {
		k = W
		goto b
	}
	X = c - 1
	if c <= X {
		goto B
	}
	m.StepsLeft = b - 1
	aI = Fn9140(m, e, X, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn9140(m, e, c, l2)
	a = m.M
	b = m.StepsLeft
	s = 0
	t = 1
	m.StepsLeft = b - 1
	F = Fn9135(m, g, base.F64_convert_i32_s(aI+t), t, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn9135(m, g, base.F64_convert_i32_s(F+25), t, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aK = Fn9135(m, g, base.F64_convert_i32_s(aJ+t), s, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < aL {
		k = s
		goto b
	}
	ap = base.F64_div(base.F64_convert_i32_s(aK-F), float64(29.530588853))
	if base.F64_ge(ap, float64(0)) != 0 {
		goto C
	}
	aq = float64(-0.5)
D:
	if base.I32_trunc_sat_f64_s(base.F64_add(ap, aq)) != 12 {
		v = u
		goto i
	}
	m.StepsLeft = b - 1
	aM = Fn9141(m, g, F, l2)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	aO = Fn9135(m, g, base.F64_convert_i32_s(u+25), 1, l2)
	a = m.M
	b = m.StepsLeft
	v = aO
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aP {
		k = s
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn9164(m, aQ, c, v, l2)
	a = m.M
	b = m.StepsLeft
	Y = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR <= Y {
		goto G
	}
	Z = Y
H:
	k = Z
	goto b
v:
	aF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	V = aF
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25866080
	S = 0
	m.StepsLeft = b - 1
	T = Fn8588(m, 5112, 4746, S, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aG <= S {
		V = T
		goto h
	}
	m.StepsLeft = b - 1
	Fn9166(m, j)
	a = m.M
	b = m.StepsLeft
	goto x
A:
	l = 0
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	l = 0
	goto d
C:
	aq = float64(0.5)
	goto D
E:
	m.StepsLeft = b - 1
	aN = Fn9141(m, g, u, l2)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		v = u
		goto i
	}
	goto F
G:
	Z = v
	goto H
y:
	aa = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa < aT {
		o = aa
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 5111
	*(*int32)(unsafe.Add(a, _consts[105])) = 1363
	m.StepsLeft = b - 1
	n = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	B = ae
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a7 {
		goto a
	}
	ak = B
	goto z
c:
	B = o
	goto e
j:
	m.StepsLeft = b - 1
	ag = Fn8593(m, af, f)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aW {
		goto L
	}
	if ag != 0 {
		o = ag
		goto c
	}
	ah = f - 1
	if f <= ah {
		goto M
	}
	m.StepsLeft = b - 1
	aX = Fn9140(m, e, ah, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn9140(m, e, f, l2)
	a = m.M
	b = m.StepsLeft
	x = 0
	y = 1
	m.StepsLeft = b - 1
	G = Fn9135(m, h, base.F64_convert_i32_s(aX+y), y, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn9135(m, h, base.F64_convert_i32_s(G+25), y, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZ = Fn9135(m, h, base.F64_convert_i32_s(aY+y), x, l2)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < a0 {
		o = x
		goto c
	}
	ar = base.F64_div(base.F64_convert_i32_s(aZ-G), float64(29.530588853))
	if base.F64_ge(ar, float64(0)) != 0 {
		goto N
	}
	as = float64(-0.5)
O:
	if base.I32_trunc_sat_f64_s(base.F64_add(ar, as)) != 12 {
		A = z
		goto k
	}
	m.StepsLeft = b - 1
	a1 = Fn9141(m, h, G, l2)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	a3 = Fn9135(m, h, base.F64_convert_i32_s(z+25), 1, l2)
	a = m.M
	b = m.StepsLeft
	A = a3
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a4 {
		o = x
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn9164(m, a5, f, A, l2)
	a = m.M
	b = m.StepsLeft
	ai = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a6 <= ai {
		goto R
	}
	aj = ai
S:
	o = aj
	goto c
I:
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	af = aU
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25866080
	ac = 0
	m.StepsLeft = b - 1
	ad = Fn8588(m, 5112, 4746, ac, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aV <= ac {
		af = ad
		goto j
	}
	m.StepsLeft = b - 1
	Fn9166(m, n)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	B = 0
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	B = 0
	goto e
N:
	as = float64(0.5)
	goto O
P:
	m.StepsLeft = b - 1
	a2 = Fn9141(m, h, z, l2)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		A = z
		goto k
	}
	goto Q
R:
	aj = A
	goto S
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+152))
	m.StepsLeft = b - 1
	am = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 3)
	a = m.M
	b = m.StepsLeft
	if H <= am {
		an = H
		goto l
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bd&16 != 0 {
		an = am
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
l:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(p)
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = be
	I = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+122)) = uint16(I)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bf
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + p
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E*-60 + i
	ao = q + p
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao - aB
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ao - ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K - p
	goto a
}
func Fn9303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, d, aa, e, n, ab, o, ac, p, u, q, r, v, ad, w int32
	var x, y, z, A, B, C, f, g, D, ae, E, af, F, ag, G, ah int32
	var k, ai, aj, ak, al, H, I, J, am, an, ao, K, ap, L, aq, N int32
	var ar, as, at, au, av, aw, ax, ay, h, az, aA, s, O, aB, aC, i int32
	var aD, l, t, P, aE, aF, aG, j, Q, R, S, aH, aI, aJ, T, aK int32
	var U, aL, V, aM, aN, W, aO, X, aP, Y int32
	_ = aA
	Z = m.G0
	c = Z - 160
	m.G0 = c
	d = c + 88
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if l1 != 0 {
		goto g
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[106])))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	av = Fn8593(m, au, d)
	a = m.M
	b = m.StepsLeft
	if av == 1 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[106])))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	h = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = s
	m.StepsLeft = b - 1
	Fn8594(m, c+24, ay, c+20, c+16, s, l4)
	a = m.M
	b = m.StepsLeft
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = O
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	m.StepsLeft = b - 1
	i = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+156, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	if i == O {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if -1 <= l {
		goto k
	}
l:
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if R&1 != 0 {
		goto m
	}
	S = R & 30
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(S)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn9276(m, aH, c+24, d, 1, l0+8, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aI&4 == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = aJ - 4
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = aL - 4
	if V == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aM&4 == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = aN - 4
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aO - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = aP - 4
	if Y == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 160
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	e = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	n = 0
	m.StepsLeft = b - 1
	ab = Fn8754(m, d, e, e, n, n, n)
	a = m.M
	b = m.StepsLeft
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ab != 0 {
		goto o
	}
	if o&4 == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = ao - 4
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ap - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = aq - 4
	if N == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
d:
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto b
o:
	if 0 < e {
		goto p
	}
	J = o
q:
	am = J&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(am)
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	an = I | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(an)
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o&2 != 0 {
		goto s
	}
	p = ac
t:
	u = e & 7
	if u == 0 {
		goto u
	}
	q = l1
	r = p
	v = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ad)
	w = r + 2
	x = 1
	y = q + x
	z = v - x
	if z != 0 {
		q = y
		r = w
		v = z
		goto v
	}
	A = y
	B = w
	C = e & -8
w:
	if 8 <= uint32(e) {
		goto x
	}
y:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(e) {
		goto r
	}
	J = I
	goto q
s:
	p = c + 94
	goto t
u:
	A = l1
	B = p
	C = e
	goto w
x:
	f = A
	g = B
	D = C + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ae)
	E = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+E))) = uint16(af)
	F = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	*(*uint16)(unsafe.Add(a, uint32(g+F))) = uint16(ag)
	G = 6
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+G))) = uint16(ah)
	k = 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+G))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(al)
	H = D - k
	if k < H {
		f = f + k
		g = g + 16
		D = H
		goto z
	}
	goto y
h:
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	m.StepsLeft = b - 1
	aA = Fn8750(m, h, d, 0)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aD)
	goto e
f:
	if j <= 1023 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	Q = 65512
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j + 1
	goto e
k:
	if l == -1 {
		goto C
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(i+l<<1))))
	if aF == 0 {
		j = l
		goto f
	}
	goto l
C:
	t = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = t + 2
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(t+i))))
	if aE != 0 {
		t = P
		goto D
	}
	j = (P - 2) >> 1
	goto f
A:
	Q = j<<5 | 8
	goto B
m:
	S = 2
	goto n
}
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, E, b, F, G, d, h, u, H, I, i, e, v, J, j, w int32
	var x, K, k, r, l, L, s, n, N, t, O, o, p, y, z, P int32
	var f, g, A, Q, B, R, C, S, D, T int32
	var U int64
	q = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	F = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25882852
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q < G {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if h == 0 {
		goto a
	}
	u = 1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if H == 0 {
		k = u
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if I == 0 {
		k = u
		goto b
	}
	i = d
	e = 3
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e < 0 {
		goto f
	}
	if e == 0 {
		goto c
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = J
	w = e - 1
g:
	x = 26
	if 127 < uint32(j&65535) {
		k = x
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[107])))
	if int32(uint32(K)>>(uint(j)%32))&1 != 0 {
		i = i + 2
		e = w
		goto e
	}
	k = x
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 377962889304
	r = 88
	p = r
	y = r
	z = r
h:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[107])))
	f = y
	g = z
	A = (0 - int32(uint32(P)>>(uint(p)%32))&1) & p
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(A)
	if uint32(f&65535) <= 127 {
		goto j
	}
k:
	B = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(B)
	if uint32(g&65535) <= 127 {
		goto m
	}
d:
	C = 0
n:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(C)
	D = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	m.StepsLeft = c - 1
	T = Fn1018(m, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	m.StepsLeft = c - 1
	Fn9512(m, l0, b+8)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return l0
c:
	if uint32((h-97)&65535) < 26 {
		goto o
	}
	l = h
p:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(l)
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if uint32((s-97)&65535) < 26 {
		goto q
	}
	n = s
r:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(n)
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(O)
	if uint32((t-97)&65535) < 26 {
		goto s
	}
	o = t
t:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(o)
	if 127 < uint32(l&65535) {
		f = n
		g = o
		A = 0
		goto i
	}
	p = l
	y = n
	z = o
	goto h
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if v != 0 {
		j = v
		w = e
		goto g
	}
	goto c
o:
	l = h - 32
	goto p
q:
	n = s - 32
	goto r
s:
	o = t - 32
	goto t
j:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[107])))
	if int32(uint32(Q)>>(uint(f)%32))&1 != 0 {
		B = f
		goto l
	}
	goto k
m:
	R = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[107])))
	if int32(uint32(R)>>(uint(g)%32))&1 != 0 {
		C = g
		goto n
	}
	goto d
	goto d
}
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aO, c, d, P, aP, Q, aQ, g, aR, C, R, S, T, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, U, a4, h, a5, D, V int32
	var W, X, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, u int32
	var i, v, bj, j, bk, E, Y, Z, aa, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, ab, ac, by, k, bz, F, ad, ae, af, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, f, ag, bM, l, bN int32
	var G, ah, ai, aj, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var ak, b0, n, b1, H, al, am, an, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, ao, I, cf, cg, e, r, w, x, ch, ap, ci int32
	var aq, cj, ar, ck, as, at, cl, cm, au, cn, av, co, aw, cp, cq, ax int32
	var cr, ay, cs, az, J, aA, ct, s, aB, cu, cv, cw, q, aC, cx, K int32
	var cy, L, cz, aD, o, aE, y, cA, aF, N, aG, z, aH, aI, cB, cC int32
	var p, aJ, A, cD, aK, O, aL, B, aM, aN, cE, cF int32
	var cG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aP, aZ, a3, bd, bh, bs, bw, bH, bL, bV, bZ, b9, cd
	t = 0
	aO = m.G0
	c = aO - 304
	m.G0 = c
	d = c + 184
	P = 112
	base.MemoryFill(m, d, t, P)
	base.MemoryFill(m, c+72, t, P)
	m.StepsLeft = b - 1
	aP = Fn8848(m, d, t, 8445268, 2, l3)
	a = m.M
	b = m.StepsLeft
	Q = 8536773
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	if l3 == t {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aR {
		goto a
	}
	if d == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(C&-268435456 != 536870912)&base.B2i32(C&-536870912 != 1073741824) == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
a:
	m.G0 = g + 16
	U = 8440773
	a4 = m.G0
	h = a4 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	if l3 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a5 {
		goto b
	}
	if d == 0 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(D&-268435456 != 536870912)&base.B2i32(D&-536870912 != 1073741824) == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
b:
	m.G0 = h + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bi {
	case 0:
		u = 8637602
		goto h
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
x:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = g + 8
	m.StepsLeft = b - 1
	T = Fn8891(m, R+20, C, g+4, S)
	a = m.M
	b = m.StepsLeft
	if T == -1 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	a3 = Fn8846(m, R, T, a0, -1, a1, a2, 0, d, l3)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if aS == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aT = Fn8856(m, d, S, g+12, l3)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aU {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c+196)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	aZ = Fn8846(m, aT, aV, aW, -1, aX, aY, 0, d, l3)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
z:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = h + 8
	m.StepsLeft = b - 1
	X = Fn8891(m, V+20, D, h+4, W)
	a = m.M
	b = m.StepsLeft
	if X == -1 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bg = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	bh = Fn8846(m, V, X, be, -1, bf, bg, 0, d, l3)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if a6 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	a7 = Fn8856(m, d, W, h+12, l3)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a8 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	bd = Fn8846(m, a7, a9, ba, -1, bb, bc, 0, d, l3)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	i = c + 184
	v = c + 72
	bj = m.G0
	j = bj - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	if l3 == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bk {
		goto c
	}
	if i == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(E&-268435456 != 536870912)&base.B2i32(E&-536870912 != 1073741824) == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
c:
	m.G0 = j + 16
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx == 2 {
		goto G
	}
H:
	f = c + 72
	ag = 8522306
	bM = m.G0
	l = bM - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ag
	if l3 == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bN {
		goto d
	}
	if f == 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(G&-268435456 != 536870912)&base.B2i32(G&-536870912 != 1073741824) == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
d:
	m.G0 = l + 16
	ak = 8463373
	b0 = m.G0
	n = b0 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ak
	if l3 == 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b1 {
		goto e
	}
	if f == 0 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(H&-268435456 != 536870912)&base.B2i32(H&-536870912 != 1073741824) == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
e:
	m.G0 = n + 16
	ce = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = ao
	m.StepsLeft = b - 1
	I = Fn8857(m, f, l2, c+300, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	cf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao < cf {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = I
	e = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(c)+300))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if w&16 == 0 {
		goto N
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	cu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cu <= 0 {
		goto O
	}
P:
	cv = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	K = cw
o:
	if K&4 == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = cz - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aD
	if aD != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
g:
	o = c + 72
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aE != 0 {
		goto Q
	}
R:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = 0
	if base.B2i32(N == aG)|base.B2i32(N == 25542640) == aG {
		goto S
	}
T:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aH = 0
	if base.B2i32(z == 25542640)|base.B2i32(z == aH)|base.B2i32(z == c+92) == aH {
		goto U
	}
V:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aI
	cB = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(cB != 19700503) != 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if cC != 19641227 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
p:
	p = c + 184
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aJ != 0 {
		goto W
	}
X:
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = 0
	if base.B2i32(O == aL)|base.B2i32(O == 25542640) == aL {
		goto Y
	}
Z:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aM = 0
	if base.B2i32(B == 25542640)|base.B2i32(B == aM)|base.B2i32(B == c+204) == aM {
		goto aa
	}
ab:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = aN
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aN
	cE = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(cE != 19700503) != 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if cF != 19641227 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = c + 304
	m.StepsLeft = b
	return
A:
	u = l1 + 5
	goto h
B:
	u = l1 + 5
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
F:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = j + 8
	m.StepsLeft = b - 1
	aa = Fn8891(m, Y+20, E, j+4, Z)
	a = m.M
	b = m.StepsLeft
	if aa == -1 {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bv = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	bw = Fn8846(m, Y, aa, bt, -1, bu, bv, 0, v, l3)
	a = m.M
	b = m.StepsLeft
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if bl == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bm = Fn8856(m, i, Z, j+12, l3)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c+196)))
	br = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	bs = Fn8846(m, bm, bo, bp, -1, bq, br, 0, v, l3)
	a = m.M
	b = m.StepsLeft
	goto c
G:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab
	ac = 8409831
	by = m.G0
	k = by - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	if l3 == ab {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bz {
		goto f
	}
	if i == 0 {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(F&-268435456 != 536870912)&base.B2i32(F&-536870912 != 1073741824) == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
f:
	m.G0 = k + 16
	goto H
ad:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = k + 8
	m.StepsLeft = b - 1
	af = Fn8891(m, ad+20, F, k+4, ae)
	a = m.M
	b = m.StepsLeft
	if af == -1 {
		goto af
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	bL = Fn8846(m, ad, af, bI, -1, bJ, bK, 0, v, l3)
	a = m.M
	b = m.StepsLeft
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if bA == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bB = Fn8856(m, i, ae, k+12, l3)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bC {
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bG = *(*int32)(unsafe.Add(a, uint32(c+200)))
	m.StepsLeft = b - 1
	bH = Fn8846(m, bB, bD, bE, -1, bF, bG, 0, v, l3)
	a = m.M
	b = m.StepsLeft
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
J:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = l + 8
	m.StepsLeft = b - 1
	aj = Fn8891(m, ah+20, G, l+4, ai)
	a = m.M
	b = m.StepsLeft
	if aj == -1 {
		goto ag
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(c+84)))
	bY = *(*int32)(unsafe.Add(a, uint32(c+88)))
	m.StepsLeft = b - 1
	bZ = Fn8846(m, ah, aj, bW, -1, bX, bY, 0, f, l3)
	a = m.M
	b = m.StepsLeft
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ag
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if bO == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bP = Fn8856(m, f, ai, l+12, l3)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bQ {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c+84)))
	bU = *(*int32)(unsafe.Add(a, uint32(c+88)))
	m.StepsLeft = b - 1
	bV = Fn8846(m, bP, bR, bS, -1, bT, bU, 0, f, l3)
	a = m.M
	b = m.StepsLeft
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
L:
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = n + 8
	m.StepsLeft = b - 1
	an = Fn8891(m, al+20, H, n+4, am)
	a = m.M
	b = m.StepsLeft
	if an == -1 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(c+84)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+88)))
	m.StepsLeft = b - 1
	cd = Fn8846(m, al, an, ca, -1, cb, cc, 0, f, l3)
	a = m.M
	b = m.StepsLeft
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ak
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if b2 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	b3 = Fn8856(m, f, am, n+12, l3)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b4 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+84)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	m.StepsLeft = b - 1
	b9 = Fn8846(m, b3, b5, b6, -1, b7, b8, 0, f, l3)
	a = m.M
	b = m.StepsLeft
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	q = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
	if q&2 != 0 {
		goto ai
	}
	cG = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cG
	if 0 <= q {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cx
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	cg = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cg)
	goto P
N:
	x = *(*int32)(unsafe.Add(a, uint32(c+296)))
	if x == 0 {
		goto aj
	}
	as = -1
	at = base.B2i32(r == as)
	if at&0|base.B2i32(r < as) == 0 {
		goto ak
	}
al:
	if w&4 == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = cm - 4
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	av = cn - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = co - 4
	if aw == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
j:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto i
aj:
	if w&4 == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = ch - 4
	ci = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ci - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = cj - 4
	if ar == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
k:
	ck = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ck)
	goto i
v:
	if w&4 == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = cq - 4
	cr = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cr - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = cs - 4
	if az == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
l:
	if r == -1 {
		goto am
	}
	s = r
an:
	if s <= 1023 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	aB = 65512
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s + 1
	goto i
ak:
	if at|0 != 0 {
		goto v
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(x+r<<1))))
	if cl == 0 {
		goto v
	}
	goto al
am:
	J = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = J + 2
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(x+J))))
	if ct != 0 {
		J = aA
		goto aq
	}
	s = (aA - 2) >> 1
	goto an
ao:
	aB = s<<5 | 8
	goto ap
ai:
	aC = q >> 5 << 1
	if aC == 0 {
		K = q
		goto o
	}
	base.MemoryCopy(m, l0+6, c+14, aC)
	K = q
	goto o
Q:
	y = aE
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)+64))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = cA - 1
	aF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if aF != 0 {
		y = aF
		goto ar
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	A = aJ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)+64))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = cD - 1
	aK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aK != 0 {
		A = aK
		goto as
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bD, c, bE, bF, s, bG, bH, bI, bJ, bK, D, bL, E, bM, d, e int32
	var t, j, F, ad, G, H, ae, bN, I, af, ag, ah, ai, aj, ak, f int32
	var g, al, bO, am, bP, an, bQ, ao, bR, ap, bS, aq, bT, ar, bU, as int32
	var bV, u, at, bW, bX, bY, bZ, au, v, w, av, aw, ax, J, ay, b0 int32
	var K, az, b1, b2, k, aA, aB, b3, aC, aD, b4, aE, aF, b5, aG, aH int32
	var b6, aI, x, aJ, aK, aL, aM, aN, aO, L, aP, b7, aQ, N, aR, aS int32
	var aT, aU, n, O, aV, o, p, P, aW, aX, aY, l, aZ, a0, a1, Q int32
	var a2, R, S, b8, a3, a4, a5, a6, a7, a8, y, h, i, a9, b9, ba int32
	var ca, bb, cb, bc, cc, bd, cd, be, ce, bf, cf, z, cg, bg, bh, ch int32
	var T, ci, bi, U, cj, A, bj, bk, bl, ck, bm, cl, cm, V, bn, W int32
	var X, bo, Y, cn, Z, bp, bq, co, cp, cq, cr, br, cs, q, ct, cu int32
	var cv, aa, B, bs, bt, ab, bu, cw, bv, r, bw, cx, C, bx, by, bz int32
	var bA, bB, cy, cz, cA, cB, cC, ac int32
	var cD, bC, cE int64
	bD = m.G0
	c = bD - 32
	m.G0 = c
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = bE - bF + 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bG != 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bH != 1 {
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bI&112 != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s <= bJ {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	ac = bK | 1024
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D | 4096
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = s - bL
	if E <= 0 {
		goto k
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cD
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bC
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bM
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cE
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d - E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(bC) - E
	e = l0 + 9
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = d - t
	if j <= 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bY + j
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bZ | 2048
	au = 1
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= au {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	if t < 0 {
		goto c
	}
	w = au
n:
	if j == 1 {
		n = e
		O = w
		aV = 0
		goto o
	}
	av = d + (t ^ -1)
	aw = 3
	ax = av & aw
	if uint32(aw) <= uint32(j-2) {
		goto p
	}
	aM = e
	aN = w
q:
	aO = ax
	L = aM
	aP = aN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b7 != 0 {
		goto s
	}
	N = aP
t:
	aR = 1
	aS = aO - aR
	if aS != 0 {
		aO = aS
		L = L + aR
		aP = N
		goto r
	}
	aT = N
u:
	aU = j - 1
	n = e + aU
	O = aT
	aV = aU
o:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = j - aV
	P = p - 1
	if P == 0 {
		goto v
	}
	bh = P << 2
	ch = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[108])))
	T = int32(uint32(ch*int32(uint32(o)>>(uint(P)%32))) >> 17)
	ci = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	if o != T*ci {
		goto w
	}
	bi = O
x:
	U = int32(uint32(T*6554) >> 16)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(T+U*-10)+uint32(_consts[110]))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + cj
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	bj = 1 - p
	if A-bj <= 0 {
		goto b
	}
	bk = 1
	bl = 2
	ck = *(*int32)(unsafe.Add(a, uint32(bj<<(uint(bl)%32))+uint32(_consts[109])))
	bm = p << (uint(bl) % 32)
	cl = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[109])))
	cm = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[108])))
	V = n + bk
	bn = U
	W = l0 + 9
	X = A - bk
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	Y = int32(uint32(int32(uint32(bo)>>(uint(p)%32))*cm) >> 17)
	cn = bn + (bo-Y*cl)*ck
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cn)
	if X <= 0 {
		goto b
	}
	Z = 1
	bp = W + Z
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(Y)
	bq = X - Z
	if 0 < p+bq {
		V = V + Z
		bn = Y
		W = bp
		X = bq
		goto y
	}
b:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cp == 0 {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cq | 32
d:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn9899(m, l0, c, cr, l3)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if br&32 != 0 {
		goto z
	}
A:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s < cs {
		goto B
	}
C:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cA != 1 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cB&112 != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l3)))
	ac = cC | 1024
	goto g
k:
	if D&32 == 0 {
		goto a
	}
	ac = D | 12288
	goto g
l:
	F = l0 + 9
	if e != F {
		goto D
	}
E:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bW == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bX | 2080
	goto d
D:
	if d <= 0 {
		goto i
	}
	ad = d & 7
	if ad == 0 {
		goto F
	}
	G = e
	H = F
	ae = ad
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bN)
	I = 1
	af = G + I
	ag = H + I
	ah = ae - I
	if ah != 0 {
		G = af
		H = ag
		ae = ah
		goto G
	}
	ai = af
	aj = ag
	ak = d & -8
H:
	if uint32(d) < 8 {
		goto i
	}
	f = ai
	g = aj
	al = ak + 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bO)
	am = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f+am))))
	*(*uint8)(unsafe.Add(a, uint32(g+am))) = uint8(bP)
	an = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+an))))
	*(*uint8)(unsafe.Add(a, uint32(g+an))) = uint8(bQ)
	ao = 3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f+ao))))
	*(*uint8)(unsafe.Add(a, uint32(g+ao))) = uint8(bR)
	ap = 4
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f+ap))))
	*(*uint8)(unsafe.Add(a, uint32(g+ap))) = uint8(bS)
	aq = 5
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f+aq))))
	*(*uint8)(unsafe.Add(a, uint32(g+aq))) = uint8(bT)
	ar = 6
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f+ar))))
	*(*uint8)(unsafe.Add(a, uint32(g+ar))) = uint8(bU)
	as = 7
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f+as))))
	*(*uint8)(unsafe.Add(a, uint32(g+as))) = uint8(bV)
	u = 8
	at = al - u
	if u < at {
		f = f + u
		g = g + u
		al = at
		goto I
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto E
F:
	ai = e
	aj = F
	ak = d
	goto H
p:
	k = e
	aA = w
	aB = av & -4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if b3 != 0 {
		goto K
	}
	aD = aA
L:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if b4 != 0 {
		goto M
	}
	aF = aD
N:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if b5 != 0 {
		goto O
	}
	aH = aF
P:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if b6 != 0 {
		goto Q
	}
	x = aH
R:
	aJ = 4
	aK = k + aJ
	aL = aB - aJ
	if aL != 0 {
		k = aK
		aA = x
		aB = aL
		goto J
	}
	if ax == 0 {
		aT = x
		goto u
	}
	aM = aK
	aN = x
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(b2)
	goto d
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b1 | 32
	goto j
S:
	if v == 1 {
		goto c
	}
	if 0 < d {
		goto T
	}
U:
	if v == 0 {
		goto j
	}
	goto c
m:
	if t < 0 {
		goto S
	}
	w = v
	goto n
T:
	J = e
	ay = d + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b0 != 0 {
		goto W
	}
	K = 1
	az = ay - K
	if K < az {
		J = J + K
		ay = az
		goto V
	}
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
K:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aC
	aD = aC
	goto L
M:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE
	aF = aE
	goto N
O:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	aH = aG
	goto P
Q:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	x = aI
	goto R
s:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ
	N = aQ
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(co)
	goto b
v:
	if 5 <= uint32(o) {
		goto X
	}
	if o == 0 {
		goto Y
	}
	aY = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
Y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	aZ = l0 + 9
	a0 = l & 7
	if a0 == 0 {
		goto aa
	}
	a1 = n
	Q = aZ
	a2 = a0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = a1 + R
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(b8)
	a3 = Q + R
	a4 = a2 - R
	if a4 != 0 {
		a1 = S
		Q = a3
		a2 = a4
		goto ab
	}
	a5 = S
	a6 = a3
	a7 = l & -8
ac:
	if uint32(l) < 8 {
		goto b
	}
	a8 = a7 + 8
	y = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = a6 + y
	i = a5 + y
	a9 = 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a9))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b9)
	ba = 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i+ba))))
	*(*uint8)(unsafe.Add(a, uint32(h+a9))) = uint8(ca)
	bb = 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+bb))))
	*(*uint8)(unsafe.Add(a, uint32(h+ba))) = uint8(cb)
	bc = 4
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i+bc))))
	*(*uint8)(unsafe.Add(a, uint32(h+bb))) = uint8(cc)
	bd = 5
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i+bd))))
	*(*uint8)(unsafe.Add(a, uint32(h+bc))) = uint8(cd)
	be = 6
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i+be))))
	*(*uint8)(unsafe.Add(a, uint32(h+bd))) = uint8(ce)
	bf = 7
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+bf))))
	*(*uint8)(unsafe.Add(a, uint32(h+be))) = uint8(cf)
	z = 8
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint8)(unsafe.Add(a, uint32(h+bf))) = uint8(cg)
	bg = a8 - z
	if z < bg {
		a8 = bg
		y = y + z
		goto ad
	}
	goto b
X:
	aW = 5
	if o != aW {
		goto ae
	}
	aX = O + aW
af:
	aY = aX
	goto Z
ae:
	aX = 7
	goto af
aa:
	a5 = n
	a6 = aZ
	a7 = l
	goto ac
w:
	bi = 1
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = br | 8192
	goto A
B:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= 0 {
		goto ag
	}
	if uint32(q) <= 49 {
		goto ah
	}
	aa = q
ai:
	B = aa + 10
	bs = l0 + aa + 7
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = l0 + B
	ab = 1
	bu = 2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bt-bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt-ab))) = uint8(cw)
	bv = bs - ab
	r = B - ab
	if 9 < B-bu {
		B = r
		bs = bv
		goto aj
	}
	if r < 10 {
		goto e
	}
	bw = l0 + r
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(bw-1))) = uint8(cx)
	if r == 10 {
		goto e
	}
	C = l0 + 8
	bx = C - bv
	if uint32(bx) <= uint32(C) {
		goto ak
	}
	by = 0
al:
	bz = r + by - 10
	if bz == 0 {
		goto e
	}
	bA = bw - 3
	if uint32(bA) < uint32(C) {
		goto am
	}
	bB = C
an:
	base.MemoryFill(m, bB+1, int32(0), bz)
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy - 1
	goto C
ag:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cu = ct * 10
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cu)
	goto e
ah:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))))
	aa = cv
	goto ai
ak:
	by = bx
	goto al
am:
	bB = bA
	goto an
}
func Fn9901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	a := m.M
	var u, H, I, J, v, b, K, L, N, O, P, Q, h, w, R, x int32
	var k, l, S, y, z, T, e, i, U, A, B, n, o, V, C, D int32
	var p, E, W, q, d, X, Y, f, r, s, F, Z, aa, ab, G, g int32
	var ac, t, j, ad, ae int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u&16 != 0 {
		goto d
	}
	if l2 == 0 {
		b = l1
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I&16 != 0 {
		goto e
	}
	if u&32 != 0 {
		goto f
	}
	v = l2
g:
	b = v
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K <= L {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	e = l0 + 9
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i <= 49 {
		goto i
	}
	A = i
j:
	B = 9
	n = e
	o = b + B
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	C = 1
	D = n + C
	if uint32(D) < uint32(l0+A+B) {
		n = D
		o = o + C
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 49 < p {
		q = p
		goto l
	}
	E = p
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[111]))))
	q = W
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q <= d {
		goto a
	}
	if d <= 0 {
		goto n
	}
	if uint32(d) <= 49 {
		goto o
	}
	f = d
p:
	r = 1
	s = f + e - r
	F = d - f + r
	if F != r {
		goto q
	}
r:
	if uint32(s) < uint32(e) {
		j = f
		goto c
	}
	G = l0 + 8
	g = f
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(G+g))))
	if ac|base.B2i32(g == 1) != 0 {
		j = g
		goto c
	}
	t = g - 1
	if uint32(e) <= uint32(G+t) {
		g = t
		goto s
	}
	j = t
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ae = ad&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ae)
	m.StepsLeft = c
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = H | 1073741952
	b = l1
	goto b
e:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J | 1073741952
	b = l2
	goto b
f:
	v = l1
	goto g
h:
	if l0 == b {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(Q)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < 2 {
		goto a
	}
	w = 10
	if uint32(h) <= 49 {
		goto t
	}
	x = h
u:
	k = b + w
	l = l0 + w
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	y = 1
	z = k + y
	if uint32(z) < uint32(x+b+9) {
		k = z
		l = l + y
		goto v
	}
	goto a
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))))
	x = R
	goto u
w:
	E = 0
	goto m
i:
	if i == 0 {
		goto w
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[111]))))
	A = U
	goto j
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(X)
	j = 1
	goto c
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[111]))))
	f = Y
	goto p
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aa = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[109])))
	ab = base.I32_rem_u_s(Z, aa)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ab)
	goto r
}
func Fn9950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, an, L, ao, u, c, N, ap, O, aq, d, ar, P, as, v, Q int32
	var at, au, R, w, av, aw, ax, S, T, f, x, U, y, ay, az, aA int32
	var z, aB, g, h, V, aC, i, W, X, A, aD, j, k, Y, l, Z int32
	var aE, aa, aF, e, aG, ab, aH, B, ac, aI, aJ, ad, C, aK, aL, aM int32
	var ae, af, n, D, ag, E, aN, aO, aP, F, aQ, o, p, ah, aR, q int32
	var ai, aj, G, aS, r, s, ak, t, al, am, H, aT int32
	var I, J, aU int64
	_, _, _, _, _, _, _, _ = au, av, ax, aD, aJ, aK, aM, aS
	if 12 <= uint32(l2) {
		goto f
	}
	c = l1
	N = l2
g:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if ap != 0 {
		goto h
	}
	O = 0
i:
	if c < O {
		goto a
	}
	aq = m.G0
	d = aq - 160
	m.G0 = d
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if ar == 0 {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, _consts[114]))
	m.G0 = d + 160
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if T == 0 {
		goto l
	}
	y = T
m:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, y, c)
	a = m.M
	b = m.StepsLeft
	Z = aA
n:
	if Z == 0 {
		goto d
	}
	H = 25892716
e:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(N+H))))
	m.StepsLeft = b
	return aT
f:
	K = 12
	an = base.I32_div_u_s(l2, K)
	L = -1
	ao = base.I32_div_u_s(l2^L, K)
	if 0 <= l2 {
		goto o
	}
	u = ao ^ L
p:
	c = u + l1
	N = u*-12 + l2
	goto g
o:
	u = an
	goto p
a:
	aU = base.I64_rem_s(base.I64_extend_i32_s(c)*25+11, int64(33))
	if 7 < aU {
		goto q
	}
	am = 25892704
r:
	H = am
	goto e
h:
	O = 1502
	goto i
d:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if aE != 0 {
		goto s
	}
	aa = 0
t:
	if c <= aa {
		goto a
	}
	aF = m.G0
	e = aF - 160
	m.G0 = e
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if aG == 0 {
		goto u
	}
v:
	ae = *(*int32)(unsafe.Add(a, _consts[114]))
	m.G0 = e + 160
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if af == 0 {
		goto w
	}
	E = af
x:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, E, c-1)
	a = m.M
	b = m.StepsLeft
	al = aP
y:
	if al == 0 {
		goto a
	}
	H = 25892704
	goto e
z:
	if 1114111 < c {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if c < aB {
		l = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = g - 1
	V = 2
	if base.B2i32(g == V)|base.B2i32(g < V) != 0 {
		l = h
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z+g<<2-8)))
	if aC <= c {
		l = h
		goto b
	}
	i = int32(uint32(h) >> 1)
	W = h
	X = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+i<<2)))
	aD = base.B2i32(c < A)
	if c < A {
		goto B
	}
	j = i
C:
	if c < A {
		goto D
	}
	k = W
E:
	Y = int32(uint32(j+k) >> 1)
	if j != Y {
		i = Y
		W = k
		X = j
		goto A
	}
	l = k
b:
	Z = l & 1
	goto n
j:
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(P)
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(P)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = I
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 60
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4785074604081152
	v = -156
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = d + 8
	at = int32(*(*int16)(unsafe.Add(a, uint32(v)+uint32(_consts[115]))))
	m.StepsLeft = b - 1
	au = Fn8669(m, Q, at)
	a = m.M
	b = m.StepsLeft
	R = v + 2
	if R != 0 {
		v = R
		goto F
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	aw = Fn8705(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[105])) = 1363
	*(*int32)(unsafe.Add(a, _consts[114])) = aw
	*(*int32)(unsafe.Add(a, _consts[116])) = 5798
	m.StepsLeft = b - 1
	ax = Fn8674(m, d+8)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	m.StepsLeft = b - 1
	av = Fn8671(m, w, Q)
	a = m.M
	b = m.StepsLeft
	goto H
l:
	f = S
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if x == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if U == 0 {
		f = x + 4
		goto I
	}
	y = U
	goto m
B:
	j = X
	goto C
D:
	k = i
	goto E
s:
	aa = 1502
	goto t
J:
	if 1114112 < c {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if c <= aQ {
		t = 0
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = o - 1
	ah = 2
	if base.B2i32(o == ah)|base.B2i32(o < ah) != 0 {
		t = p
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F+o<<2-8)))
	if aR < c {
		t = p
		goto c
	}
	q = int32(uint32(p) >> 1)
	ai = p
	aj = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+q<<2)))
	aS = base.B2i32(G < c)
	if G < c {
		goto L
	}
	r = aj
M:
	if G < c {
		goto N
	}
	s = q
O:
	ak = int32(uint32(r+s) >> 1)
	if r != ak {
		q = ak
		ai = s
		aj = r
		goto K
	}
	t = s
c:
	al = t & 1
	goto y
u:
	ab = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(ab)
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(ab)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = J
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 60
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4785074604081152
	B = -156
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = e + 8
	aI = int32(*(*int16)(unsafe.Add(a, uint32(B)+uint32(_consts[115]))))
	m.StepsLeft = b - 1
	aJ = Fn8669(m, ac, aI)
	a = m.M
	b = m.StepsLeft
	ad = B + 2
	if ad != 0 {
		B = ad
		goto P
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	aL = Fn8705(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[105])) = 1363
	*(*int32)(unsafe.Add(a, _consts[114])) = aL
	*(*int32)(unsafe.Add(a, _consts[116])) = 5798
	m.StepsLeft = b - 1
	aM = Fn8674(m, e+8)
	a = m.M
	b = m.StepsLeft
	goto v
Q:
	m.StepsLeft = b - 1
	aK = Fn8671(m, C, ac)
	a = m.M
	b = m.StepsLeft
	goto R
w:
	n = ae
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if D == 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if ag == 0 {
		n = D + 4
		goto S
	}
	E = ag
	goto x
L:
	r = q
	goto M
N:
	s = ai
	goto O
q:
	am = 25892716
	goto r
}
func Fn9963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, l, W, X, u, g, Y, v, w, x, e, c, j, n, o int32
	var y, Z, z, aa, A, ab, ac, ad, B, C, D, E, F, G, H, I int32
	var J, p, K, L, q, N, h, i, k, O, r, ae, P, af, s, f int32
	var Q, R, ag, S, T, U, ah, ai, aj, V int32
	_, _, _ = Z, aa, ab
	t = m.G0
	d = t + -64
	m.G0 = d
	if l0 == l1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto i
	}
j:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == u {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
e:
	if g == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
d:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	if w < x {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 212)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto k
	}
	j = 0
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(n)
	o = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 25893160
	y = 4
	m.StepsLeft = b - 1
	Z = Fn8750(m, c+y, e+y, j)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	z = 76
	m.StepsLeft = b - 1
	aa = Fn8750(m, c+z, e+z, j)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = o
	A = 140
	m.StepsLeft = b - 1
	ab = Fn8750(m, c+A, e+A, j)
	a = m.M
	b = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+204)))
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+205)))
	*(*uint8)(unsafe.Add(a, uint32(c)+205)) = uint8(ad)
	B = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = B
	if j < B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if C == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	E = Fn9985(m, D, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 0 < F {
		p = F
		goto h
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn1061(m, 212)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	I = Fn9964(m, H, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)+208))
	if J <= 0 {
		goto b
	}
	p = J
h:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	K = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if K <= 0 {
		goto f
	}
	L = K
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = N
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	h = t + -40
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(q)+48))
	k = i * 12
	if 4 <= i {
		goto o
	}
	P = h
p:
	if k != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = i
	s = i
s:
	m.StepsLeft = b - 1
	f = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < ai {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aj == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return l0
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	L = 7
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	p = 7
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
	s = 0
	goto s
o:
	if k == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	O = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto u
	}
	r = O
w:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	P = r
	goto p
v:
	r = 25542640
	goto w
q:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, P, af, k)
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ag)
	if h == Q {
		goto x
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
y:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = s
	goto c
x:
	S = 12
	T = f + S
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	U = R * S
	if U == 0 {
		goto y
	}
	base.MemoryCopy(m, T, h, U)
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = s
	goto c
}
func Fn10104(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, B, d, C, X, i, j, D, e, o, Y, E, Z, F int32
	var aa, G, H, p, q, r, I, J, K, s, L, t, g, k, l, u int32
	var ab, v, n, N, O, w, P, ac, x, y, z, A, ad, Q, ae, R int32
	var af, S, T, ag, U, ah, V, ai, W, aj int32
	f = m.G0
	h = f + -64
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	d = base.I32_extend16_s(B)
	if B&1 != 0 {
		goto h
	}
	i = d >> 5
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	e = base.I32_extend16_s(D)
	if D&1 != 0 {
		g = e
		k = i
		l = j
		goto b
	}
	if d < 0 {
		goto i
	}
	o = i
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if e < 0 {
		goto k
	}
	E = e >> 5
l:
	if o != E {
		g = e
		k = i
		l = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto m
	}
	F = Z
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if e&2 != 0 {
		goto o
	}
	G = aa
p:
	H = o << 1
	p = 0
	if H == p {
		t = p
		goto e
	}
	q = F
	r = G
	I = H
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if J == K {
		goto r
	}
	t = J - K
e:
	if t == 0 {
		goto a
	}
	g = e
	k = i
	l = j
b:
	if d < 0 {
		goto s
	}
	u = k
t:
	if 0 < u {
		goto u
	}
	if g&4 == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+396))
	U = ag - 4
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ah - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+396))
	W = ai - 4
	if W == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
c:
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	m.StepsLeft = c - 1
	Fn10059(m, l0, f+-60)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = h - -64
	m.StepsLeft = c
	return
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	if C&1 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = C
	k = d >> 5
	l = X
	goto b
i:
	o = j
	goto j
k:
	E = Y
	goto l
m:
	F = l1 + 6
	goto n
o:
	G = b + 386
	goto p
r:
	s = 1
	L = I - s
	if L != 0 {
		q = q + s
		r = r + s
		I = L
		goto q
	}
	t = p
	goto e
s:
	u = l
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto v
	}
	v = ab
w:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	N = 34
	O = f + -60
	if base.B2i32(u == 1)|base.B2i32(n&64512 != 55296) != 0 {
		x = N
		y = n
		z = O
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if w&64512 != 56320 {
		x = N
		y = n
		z = O
		goto g
	}
	P = n<<10 + w - 56613888
	if 1114111 < uint32(P) {
		A = 2
		goto x
	}
	ac = int32(uint32(P)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ac)
	x = 66
	y = w&1023 | -9216
	z = f + -58
g:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(y)
	A = x
x:
	if g&4 == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Q = ad - 4
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ae - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+396))
	S = af - 4
	if S == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, S)
	a = m.M
	c = m.StepsLeft
d:
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(A)
	T = int32(uint32(A)>>4) & 6
	if T == 0 {
		goto f
	}
	base.MemoryCopy(m, b+386, f+-60, T)
	goto f
v:
	v = l1 + 6
	goto w
}
func Fn10309(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, d, i, B, e, C, D, E, f, j, F, k, G, H int32
	var I, l, J, n, K, o, L, N, p, O, q, P, r, Q, R, s int32
	var S, t, T, u, U, V, v, W, w, X, x, Y, Z, y, aa, z int32
	var ab, A int32
	_ = G
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
	if c < g {
		h = g
		d = c
		i = c
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			B = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
			e = *(*int32)(unsafe.Add(a, uint32(B+d)))
			if e != 0 {
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				D = *(*int32)(unsafe.Add(a, uint32(C)+4))
				m.StepsLeft = b - 1
				m.T0[D].(func(*base.Module, int32))(m, e)
				a = m.M
				b = m.StepsLeft
				E = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
				f = E
			} else {
				f = h
			}
			j = i + 1
			if j < f {
				h = f
				d = d + 4
				i = j
				continue
			}
			break
			break
		}
	} else {
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1228)))
	if F == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
		if k == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b - 1
	G = Fn10310(m, l0+376)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 25898948
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+312)))
	if H&4 == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		l = I - 4
		J = *(*int32)(unsafe.Add(a, uint32(l)))
		n = J - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			o = K - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 25898948
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if L&4 == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+252))
		p = N - 4
		O = *(*int32)(unsafe.Add(a, uint32(p)))
		q = O - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+252))
			r = P - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 25898948
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	if Q&4 == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		s = R - 4
		S = *(*int32)(unsafe.Add(a, uint32(s)))
		t = S - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			T = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			u = T - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 25898948
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U&4 == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		v = V - 4
		W = *(*int32)(unsafe.Add(a, uint32(v)))
		w = W - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			x = X - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25898948
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Y&4 == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		y = Z - 4
		aa = *(*int32)(unsafe.Add(a, uint32(y)))
		z = aa - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			A = ab - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn10377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dE, cl, dF, dG, dH, d, aN, X, dI, aO, aP, dJ, aQ, e, aR, dK int32
	var aS, dL, aT, dM, dN, cm, aU, cn, dO, K, dP, L, aV, co, dQ, aW int32
	var aX, cp, Y, Z, dR, aY, aZ, dS, a0, f, a1, cq, aa, cr, g, dT int32
	var a2, ab, cs, N, ct, dU, cu, dV, dW, h, dX, ac, a3, cv, dY, a4 int32
	var a5, cw, ad, ae, dZ, a6, a7, d0, a8, i, a9, cx, af, cy, j, d1 int32
	var ba, ag, cz, O, cA, d2, cB, d3, d4, k, cC, bb, bc, cD, d5, bd int32
	var be, cE, ah, ai, d6, bf, bg, d7, bh, l, bi, cF, aj, cG, n, d8 int32
	var bj, ak, cH, P, cI, d9, cJ, ea, eb, o, cK, bk, bl, cL, ec, bm int32
	var bn, cM, al, am, ed, bo, bp, ee, bq, p, br, cN, an, cO, q, ef int32
	var bs, ao, cP, Q, cQ, eg, cR, eh, ei, r, cS, bt, bu, cT, ej, bv int32
	var bw, cU, ap, aq, ek, bx, by, el, bz, s, bA, cV, ar, cW, t, em int32
	var bB, as, cX, R, cY, en, cZ, eo, ep, u, c0, bC, bD, c1, eq, bE int32
	var bF, c2, at, au, er, bG, bH, es, bI, v, bJ, c3, av, c4, w, et int32
	var bK, aw, c5, S, c6, eu, c7, ev, ew, x, c8, bL, bM, c9, ex, bN int32
	var bO, da, ax, ay, ey, bP, bQ, ez, bR, y, bS, db, az, dc, z, eA int32
	var bT, aA, dd, T, de, eB, df, eC, eD, A, dg, bU, bV, dh, eE, bW int32
	var bX, di, aB, aC, eF, bY, bZ, eG, b0, B, b1, dj, aD, dk, C, eH int32
	var b2, aE, dl, U, dm, eI, dn, eJ, eK, D, do, b3, b4, dp, eL, b5 int32
	var b6, dq, aF, aG, eM, b7, b8, eN, b9, E, ca, dr, aH, ds, F, eO int32
	var cb, aI, dt, V, du, eP, dv, eQ, eR, G, dw, cc, cd, dx, eS, ce int32
	var cf, dy, aJ, aK, eT, cg, ch, eU, ci, H, cj, dz, aL, dA, I, eV int32
	var ck, aM, dB, W, dC, eW, dD, eX, eY, J, c int32
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dE != 0 {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if cl != 0 {
		m.StepsLeft = b - 1
		dF = Fn10566(m, l1, cl)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return dF
	}
S:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	dH = Fn10566(m, l1, dG)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		goto T
	}
	d = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(X)+4)))
	if aO < 0 {
		goto U
	}
	aP = aO >> 5
V:
	if uint32(aN) < uint32(aP) {
		goto W
	}
	aU = 65535
	cn = 0
X:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aU)>>4)&4094+cn<<1)+uint32(_consts[117]))))
	K = aU&31 + dO<<2
l:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[117]))))
	if dP&31 == 9 {
		c = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if L == 0 {
		goto Y
	}
	aV = 0
	co = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if co&1 != 0 {
		h = aV
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aW = base.I32_extend16_s(co)
	if aW < 0 {
		goto Z
	}
	aX = aW >> 5
aa:
	if aX == 0 {
		h = aV
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cp == Y {
		h = aV
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if aY < 0 {
		goto ab
	}
	aZ = aY >> 5
ac:
	if uint32(aZ) <= uint32(Y) {
		aa = 65535
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aY&2 != 0 {
		goto ad
	}
	a0 = dS
ae:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(a0+Y<<1))))
	if f&64512 != 55296 {
		aa = f
		goto m
	}
	a1 = Y + 1
	if cp <= a1 {
		aa = f
		goto m
	}
	if a1 == aZ {
		g = f
		goto n
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(a0+a1<<1))))
	if cq&64512 != 56320 {
		g = f
		goto n
	}
	g = f<<10 + cq - 56613888
n:
	dT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if aW&2 != 0 {
		goto af
	}
	a2 = dT
ag:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if base.B2i32(aX == 1)|base.B2i32(ab&64512 != 55296) != 0 {
		N = ab
		goto G
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+2)))
	if cs&64512 != 56320 {
		N = ab
		goto G
	}
	N = ab<<10 + cs - 56613888
G:
	ct = base.B2i32(N == g)
	if N == g {
		h = ct
		goto b
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dU&1 == 0 {
		h = ct
		goto b
	}
	cu = 1
	m.StepsLeft = b - 1
	dV = Fn8555(m, g, cu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dW = Fn8555(m, N, cu)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(dV == dW)
b:
	if h != 0 {
		c = d
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ac = dX - -64
	a3 = 0
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	if cv&1 != 0 {
		k = a3
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a4 = base.I32_extend16_s(cv)
	if a4 < 0 {
		goto ah
	}
	a5 = a4 >> 5
ai:
	if a5 == 0 {
		k = a3
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cw == ad {
		k = a3
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(ae)+4)))
	if a6 < 0 {
		goto aj
	}
	a7 = a6 >> 5
ak:
	if uint32(a7) <= uint32(ad) {
		af = 65535
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if a6&2 != 0 {
		goto al
	}
	a8 = d0
am:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(a8+ad<<1))))
	if i&64512 != 55296 {
		af = i
		goto o
	}
	a9 = ad + 1
	if cw <= a9 {
		af = i
		goto o
	}
	if a9 == a7 {
		j = i
		goto p
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a8+a9<<1))))
	if cx&64512 != 56320 {
		j = i
		goto p
	}
	j = i<<10 + cx - 56613888
p:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if a4&2 != 0 {
		goto an
	}
	ba = d1
ao:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if base.B2i32(a5 == 1)|base.B2i32(ag&64512 != 55296) != 0 {
		O = ag
		goto H
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+2)))
	if cz&64512 != 56320 {
		O = ag
		goto H
	}
	O = ag<<10 + cz - 56613888
H:
	cA = base.B2i32(O == j)
	if O == j {
		k = cA
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if d2&1 == 0 {
		k = cA
		goto c
	}
	cB = 1
	m.StepsLeft = b - 1
	d3 = Fn8555(m, j, cB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d4 = Fn8555(m, O, cB)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(d3 == d4)
c:
	if k != 0 {
		c = d
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bb = cC + 128
	bc = 0
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+4)))
	if cD&1 != 0 {
		o = bc
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bd = base.I32_extend16_s(cD)
	if bd < 0 {
		goto ap
	}
	be = bd >> 5
aq:
	if be == 0 {
		o = bc
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cE == ah {
		o = bc
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(ai)+4)))
	if bf < 0 {
		goto ar
	}
	bg = bf >> 5
as:
	if uint32(bg) <= uint32(ah) {
		aj = 65535
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if bf&2 != 0 {
		goto at
	}
	bh = d7
au:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(bh+ah<<1))))
	if l&64512 != 55296 {
		aj = l
		goto q
	}
	bi = ah + 1
	if cE <= bi {
		aj = l
		goto q
	}
	if bi == bg {
		n = l
		goto r
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(bh+bi<<1))))
	if cF&64512 != 56320 {
		n = l
		goto r
	}
	n = l<<10 + cF - 56613888
r:
	d8 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if bd&2 != 0 {
		goto av
	}
	bj = d8
aw:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if base.B2i32(be == 1)|base.B2i32(ak&64512 != 55296) != 0 {
		P = ak
		goto I
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+2)))
	if cH&64512 != 56320 {
		P = ak
		goto I
	}
	P = ak<<10 + cH - 56613888
I:
	cI = base.B2i32(P == n)
	if P == n {
		o = cI
		goto d
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if d9&1 == 0 {
		o = cI
		goto d
	}
	cJ = 1
	m.StepsLeft = b - 1
	ea = Fn8555(m, n, cJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eb = Fn8555(m, P, cJ)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(ea == eb)
d:
	if o != 0 {
		c = d
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bk = cK + 192
	bl = 0
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+4)))
	if cL&1 != 0 {
		r = bl
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	bm = base.I32_extend16_s(cL)
	if bm < 0 {
		goto ax
	}
	bn = bm >> 5
ay:
	if bn == 0 {
		r = bl
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cM == al {
		r = bl
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bo = int32(*(*int16)(unsafe.Add(a, uint32(am)+4)))
	if bo < 0 {
		goto az
	}
	bp = bo >> 5
aA:
	if uint32(bp) <= uint32(al) {
		an = 65535
		goto s
	}
	ee = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if bo&2 != 0 {
		goto aB
	}
	bq = ee
aC:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(bq+al<<1))))
	if p&64512 != 55296 {
		an = p
		goto s
	}
	br = al + 1
	if cM <= br {
		an = p
		goto s
	}
	if br == bp {
		q = p
		goto t
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(bq+br<<1))))
	if cN&64512 != 56320 {
		q = p
		goto t
	}
	q = p<<10 + cN - 56613888
t:
	ef = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if bm&2 != 0 {
		goto aD
	}
	bs = ef
aE:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if base.B2i32(bn == 1)|base.B2i32(ao&64512 != 55296) != 0 {
		Q = ao
		goto J
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+2)))
	if cP&64512 != 56320 {
		Q = ao
		goto J
	}
	Q = ao<<10 + cP - 56613888
J:
	cQ = base.B2i32(Q == q)
	if Q == q {
		r = cQ
		goto e
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if eg&1 == 0 {
		r = cQ
		goto e
	}
	cR = 1
	m.StepsLeft = b - 1
	eh = Fn8555(m, q, cR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ei = Fn8555(m, Q, cR)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(eh == ei)
e:
	if r != 0 {
		c = d
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bt = cS + 256
	bu = 0
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+4)))
	if cT&1 != 0 {
		u = bu
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bv = base.I32_extend16_s(cT)
	if bv < 0 {
		goto aF
	}
	bw = bv >> 5
aG:
	if bw == 0 {
		u = bu
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cU == ap {
		u = bu
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(aq)+4)))
	if bx < 0 {
		goto aH
	}
	by = bx >> 5
aI:
	if uint32(by) <= uint32(ap) {
		ar = 65535
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if bx&2 != 0 {
		goto aJ
	}
	bz = el
aK:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bz+ap<<1))))
	if s&64512 != 55296 {
		ar = s
		goto u
	}
	bA = ap + 1
	if cU <= bA {
		ar = s
		goto u
	}
	if bA == by {
		t = s
		goto v
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(bz+bA<<1))))
	if cV&64512 != 56320 {
		t = s
		goto v
	}
	t = s<<10 + cV - 56613888
v:
	em = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if bv&2 != 0 {
		goto aL
	}
	bB = em
aM:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if base.B2i32(bw == 1)|base.B2i32(as&64512 != 55296) != 0 {
		R = as
		goto K
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+2)))
	if cX&64512 != 56320 {
		R = as
		goto K
	}
	R = as<<10 + cX - 56613888
K:
	cY = base.B2i32(R == t)
	if R == t {
		u = cY
		goto f
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if en&1 == 0 {
		u = cY
		goto f
	}
	cZ = 1
	m.StepsLeft = b - 1
	eo = Fn8555(m, t, cZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ep = Fn8555(m, R, cZ)
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(eo == ep)
f:
	if u != 0 {
		c = d
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bC = c0 + 320
	bD = 0
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+4)))
	if c1&1 != 0 {
		x = bD
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	bE = base.I32_extend16_s(c1)
	if bE < 0 {
		goto aN
	}
	bF = bE >> 5
aO:
	if bF == 0 {
		x = bD
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c2 == at {
		x = bD
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(au)+4)))
	if bG < 0 {
		goto aP
	}
	bH = bG >> 5
aQ:
	if uint32(bH) <= uint32(at) {
		av = 65535
		goto w
	}
	es = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if bG&2 != 0 {
		goto aR
	}
	bI = es
aS:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(bI+at<<1))))
	if v&64512 != 55296 {
		av = v
		goto w
	}
	bJ = at + 1
	if c2 <= bJ {
		av = v
		goto w
	}
	if bJ == bH {
		w = v
		goto x
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bI+bJ<<1))))
	if c3&64512 != 56320 {
		w = v
		goto x
	}
	w = v<<10 + c3 - 56613888
x:
	et = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if bE&2 != 0 {
		goto aT
	}
	bK = et
aU:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if base.B2i32(bF == 1)|base.B2i32(aw&64512 != 55296) != 0 {
		S = aw
		goto L
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+2)))
	if c5&64512 != 56320 {
		S = aw
		goto L
	}
	S = aw<<10 + c5 - 56613888
L:
	c6 = base.B2i32(S == w)
	if S == w {
		x = c6
		goto g
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if eu&1 == 0 {
		x = c6
		goto g
	}
	c7 = 1
	m.StepsLeft = b - 1
	ev = Fn8555(m, w, c7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ew = Fn8555(m, S, c7)
	a = m.M
	b = m.StepsLeft
	x = base.B2i32(ev == ew)
g:
	if x != 0 {
		c = d
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bL = c8 + 384
	bM = 0
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+4)))
	if c9&1 != 0 {
		A = bM
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	bN = base.I32_extend16_s(c9)
	if bN < 0 {
		goto aV
	}
	bO = bN >> 5
aW:
	if bO == 0 {
		A = bM
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if da == ax {
		A = bM
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	ey = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(ay)+4)))
	if bP < 0 {
		goto aX
	}
	bQ = bP >> 5
aY:
	if uint32(bQ) <= uint32(ax) {
		az = 65535
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if bP&2 != 0 {
		goto aZ
	}
	bR = ez
a0:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(bR+ax<<1))))
	if y&64512 != 55296 {
		az = y
		goto y
	}
	bS = ax + 1
	if da <= bS {
		az = y
		goto y
	}
	if bS == bQ {
		z = y
		goto z
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(bR+bS<<1))))
	if db&64512 != 56320 {
		z = y
		goto z
	}
	z = y<<10 + db - 56613888
z:
	eA = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if bN&2 != 0 {
		goto a1
	}
	bT = eA
a2:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if base.B2i32(bO == 1)|base.B2i32(aA&64512 != 55296) != 0 {
		T = aA
		goto M
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+2)))
	if dd&64512 != 56320 {
		T = aA
		goto M
	}
	T = aA<<10 + dd - 56613888
M:
	de = base.B2i32(T == z)
	if T == z {
		A = de
		goto h
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if eB&1 == 0 {
		A = de
		goto h
	}
	df = 1
	m.StepsLeft = b - 1
	eC = Fn8555(m, z, df)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eD = Fn8555(m, T, df)
	a = m.M
	b = m.StepsLeft
	A = base.B2i32(eC == eD)
h:
	if A != 0 {
		c = d
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bU = dg + 448
	bV = 0
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	if dh&1 != 0 {
		D = bV
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bW = base.I32_extend16_s(dh)
	if bW < 0 {
		goto a3
	}
	bX = bW >> 5
a4:
	if bX == 0 {
		D = bV
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if di == aB {
		D = bV
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(aC)+4)))
	if bY < 0 {
		goto a5
	}
	bZ = bY >> 5
a6:
	if uint32(bZ) <= uint32(aB) {
		aD = 65535
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if bY&2 != 0 {
		goto a7
	}
	b0 = eG
a8:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b0+aB<<1))))
	if B&64512 != 55296 {
		aD = B
		goto A
	}
	b1 = aB + 1
	if di <= b1 {
		aD = B
		goto A
	}
	if b1 == bZ {
		C = B
		goto B
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b0+b1<<1))))
	if dj&64512 != 56320 {
		C = B
		goto B
	}
	C = B<<10 + dj - 56613888
B:
	eH = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if bW&2 != 0 {
		goto a9
	}
	b2 = eH
ba:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if base.B2i32(bX == 1)|base.B2i32(aE&64512 != 55296) != 0 {
		U = aE
		goto N
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+2)))
	if dl&64512 != 56320 {
		U = aE
		goto N
	}
	U = aE<<10 + dl - 56613888
N:
	dm = base.B2i32(U == C)
	if U == C {
		D = dm
		goto i
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if eI&1 == 0 {
		D = dm
		goto i
	}
	dn = 1
	m.StepsLeft = b - 1
	eJ = Fn8555(m, C, dn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eK = Fn8555(m, U, dn)
	a = m.M
	b = m.StepsLeft
	D = base.B2i32(eJ == eK)
i:
	if D != 0 {
		c = d
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	b3 = do + 512
	b4 = 0
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+4)))
	if dp&1 != 0 {
		G = b4
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	b5 = base.I32_extend16_s(dp)
	if b5 < 0 {
		goto bb
	}
	b6 = b5 >> 5
bc:
	if b6 == 0 {
		G = b4
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dq == aF {
		G = b4
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	eM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(aG)+4)))
	if b7 < 0 {
		goto bd
	}
	b8 = b7 >> 5
be:
	if uint32(b8) <= uint32(aF) {
		aH = 65535
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if b7&2 != 0 {
		goto bf
	}
	b9 = eN
bg:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b9+aF<<1))))
	if E&64512 != 55296 {
		aH = E
		goto C
	}
	ca = aF + 1
	if dq <= ca {
		aH = E
		goto C
	}
	if ca == b8 {
		F = E
		goto D
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b9+ca<<1))))
	if dr&64512 != 56320 {
		F = E
		goto D
	}
	F = E<<10 + dr - 56613888
D:
	eO = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if b5&2 != 0 {
		goto bh
	}
	cb = eO
bi:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if base.B2i32(b6 == 1)|base.B2i32(aI&64512 != 55296) != 0 {
		V = aI
		goto O
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+2)))
	if dt&64512 != 56320 {
		V = aI
		goto O
	}
	V = aI<<10 + dt - 56613888
O:
	du = base.B2i32(V == F)
	if V == F {
		G = du
		goto j
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if eP&1 == 0 {
		G = du
		goto j
	}
	dv = 1
	m.StepsLeft = b - 1
	eQ = Fn8555(m, F, dv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn8555(m, V, dv)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(eQ == eR)
j:
	if G != 0 {
		c = d
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cc = dw + 576
	cd = 0
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(cc)+4)))
	if dx&1 != 0 {
		J = cd
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	ce = base.I32_extend16_s(dx)
	if ce < 0 {
		goto bj
	}
	cf = ce >> 5
bk:
	if cf == 0 {
		J = cd
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dy == aJ {
		J = cd
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(aK)+4)))
	if cg < 0 {
		goto bl
	}
	ch = cg >> 5
bm:
	if uint32(ch) <= uint32(aJ) {
		aL = 65535
		goto E
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if cg&2 != 0 {
		goto bn
	}
	ci = eU
bo:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(ci+aJ<<1))))
	if H&64512 != 55296 {
		aL = H
		goto E
	}
	cj = aJ + 1
	if dy <= cj {
		aL = H
		goto E
	}
	if cj == ch {
		I = H
		goto F
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ci+cj<<1))))
	if dz&64512 != 56320 {
		I = H
		goto F
	}
	I = H<<10 + dz - 56613888
F:
	eV = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if ce&2 != 0 {
		goto bp
	}
	ck = eV
bq:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if base.B2i32(cf == 1)|base.B2i32(aM&64512 != 55296) != 0 {
		W = aM
		goto P
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ck)+2)))
	if dB&64512 != 56320 {
		W = aM
		goto P
	}
	W = aM<<10 + dB - 56613888
P:
	dC = base.B2i32(W == I)
	if W == I {
		J = dC
		goto k
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if eW&1 == 0 {
		J = dC
		goto k
	}
	dD = 1
	m.StepsLeft = b - 1
	eX = Fn8555(m, I, dD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eY = Fn8555(m, W, dD)
	a = m.M
	b = m.StepsLeft
	J = base.B2i32(eX == eY)
k:
	c = J
a:
	m.StepsLeft = b
	return c
T:
	m.StepsLeft = b
	return 1
U:
	aP = dI
	goto V
W:
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if aO&2 != 0 {
		goto br
	}
	aQ = dJ
bs:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+aN<<1))))
	if e&64512 != 55296 {
		goto Q
	}
	aR = aN + 1
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dK <= aR {
		goto Q
	}
	if aR == aP {
		goto R
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+aR<<1))))
	if aS&64512 == 56320 {
		goto bt
	}
R:
	if uint32(e) < 56320 {
		goto bu
	}
	cm = 0
bv:
	aU = e
	cn = cm
	goto X
bt:
	aT = e<<10 + aS - 56613888
	if 1114111 < uint32(aT) {
		K = 4756
		goto l
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aT)>>10)&4194302)+uint32(_consts[118]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aT)>>4)&126+dM<<1)+uint32(_consts[117]))))
	K = aS&31 + dN<<2
	goto l
Q:
	if e&63488 == 55296 {
		K = 4756
		goto l
	}
	if 55295 < uint32(e) {
		goto R
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&4094)+uint32(_consts[117]))))
	K = e&31 + dL<<2
	goto l
br:
	aQ = X + 6
	goto bs
bu:
	cm = 320
	goto bv
Y:
	m.StepsLeft = b
	return 0
Z:
	aX = dQ
	goto aa
m:
	if aa&63488 == 55296 {
		goto bw
	}
	cr = aa
bx:
	g = cr
	goto n
ab:
	aZ = dR
	goto ac
ad:
	a0 = Z + 6
	goto ae
bw:
	cr = -1
	goto bx
af:
	a2 = L + 6
	goto ag
ah:
	a5 = dY
	goto ai
o:
	if af&63488 == 55296 {
		goto by
	}
	cy = af
bz:
	j = cy
	goto p
aj:
	a7 = dZ
	goto ak
al:
	a8 = ae + 6
	goto am
by:
	cy = -1
	goto bz
an:
	ba = ac + 6
	goto ao
ap:
	be = d5
	goto aq
q:
	if aj&63488 == 55296 {
		goto bA
	}
	cG = aj
bB:
	n = cG
	goto r
ar:
	bg = d6
	goto as
at:
	bh = ai + 6
	goto au
bA:
	cG = -1
	goto bB
av:
	bj = cC + 134
	goto aw
ax:
	bn = ec
	goto ay
s:
	if an&63488 == 55296 {
		goto bC
	}
	cO = an
bD:
	q = cO
	goto t
az:
	bp = ed
	goto aA
aB:
	bq = am + 6
	goto aC
bC:
	cO = -1
	goto bD
aD:
	bs = cK + 198
	goto aE
aF:
	bw = ej
	goto aG
u:
	if ar&63488 == 55296 {
		goto bE
	}
	cW = ar
bF:
	t = cW
	goto v
aH:
	by = ek
	goto aI
aJ:
	bz = aq + 6
	goto aK
bE:
	cW = -1
	goto bF
aL:
	bB = cS + 262
	goto aM
aN:
	bF = eq
	goto aO
w:
	if av&63488 == 55296 {
		goto bG
	}
	c4 = av
bH:
	w = c4
	goto x
aP:
	bH = er
	goto aQ
aR:
	bI = au + 6
	goto aS
bG:
	c4 = -1
	goto bH
aT:
	bK = c0 + 326
	goto aU
aV:
	bO = ex
	goto aW
y:
	if az&63488 == 55296 {
		goto bI
	}
	dc = az
bJ:
	z = dc
	goto z
aX:
	bQ = ey
	goto aY
aZ:
	bR = ay + 6
	goto a0
bI:
	dc = -1
	goto bJ
a1:
	bT = c8 + 390
	goto a2
a3:
	bX = eE
	goto a4
A:
	if aD&63488 == 55296 {
		goto bK
	}
	dk = aD
bL:
	C = dk
	goto B
a5:
	bZ = eF
	goto a6
a7:
	b0 = aC + 6
	goto a8
bK:
	dk = -1
	goto bL
a9:
	b2 = dg + 454
	goto ba
bb:
	b6 = eL
	goto bc
C:
	if aH&63488 == 55296 {
		goto bM
	}
	ds = aH
bN:
	F = ds
	goto D
bd:
	b8 = eM
	goto be
bf:
	b9 = aG + 6
	goto bg
bM:
	ds = -1
	goto bN
bh:
	cb = do + 518
	goto bi
bj:
	cf = eS
	goto bk
E:
	if aL&63488 == 55296 {
		goto bO
	}
	dA = aL
bP:
	I = dA
	goto F
bl:
	ch = eT
	goto bm
bn:
	ci = aK + 6
	goto bo
bO:
	dA = -1
	goto bP
bp:
	ck = dw + 582
	goto bq
}
func Fn10453(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, c, F, p, G, H, d, q, g, I, J, K, L, N, r int32
	var h, O, P, Q, R, S, s, t, u, v, T, U, V, W, X, w int32
	var x, Y, Z, aa, ab, y, z, i, ac, ad, ae, af, ag, A, j, ah int32
	var ai, aj, ak, al, B, C, k, am, an, ao, ap, aq, e int32
	var l, n, o, ar, D float64
	f = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if F == f {
		e = f
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if G == p {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(l1, l) == 0 {
		goto g
	}
	if l3 == d {
		goto b
	}
h:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = l
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if g != 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = N
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if h != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = S
b:
	s = l0 + 132
	t = l0 + 128
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	T = *(*int32)(unsafe.Add(a, uint32(v)+68))
	U = *(*int32)(unsafe.Add(a, uint32(v)+72))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+36))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, u, l1, T, U, l2, c+16)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	m.StepsLeft = b - 1
	y = m.T0[ab].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, w, l1, Y, Z, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto m
	}
	if y != 0 {
		goto n
	}
	e = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b - 1
	Fn10454(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < H {
		e = f
		goto a
	}
	goto f
g:
	if base.B2i32(l2 == 0)|base.B2i32(l3 == d) != 0 {
		goto b
	}
	if base.F64_eq(l1, l) != 0 {
		goto h
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	goto l
c:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if k != 0 {
		goto o
	}
p:
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aq
	e = 1
	goto a
d:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = D
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if j != 0 {
		goto q
	}
r:
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = al
	B = s
	goto c
n:
	ar = *(*float64)(unsafe.Add(a, uint32(c)+8))
	D = ar
	goto d
s:
	if base.F64_gt(n, o) != 0 {
		D = o
		goto d
	}
	e = 0
	goto a
m:
	n = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		goto t
	}
u:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = n
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if i != 0 {
		goto v
	}
w:
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = ag
	B = t
	goto c
t:
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(n, o) == 0 {
		goto s
	}
	goto u
v:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	goto w
q:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	goto r
o:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn10597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, at, c, au, av, y, e, K, L, N, t, h, aw, u, ax, ay int32
	var l, az, aA, aB, aC, aD, aE, aF, aG, aH, f, aI, O, d, n, v int32
	var w, aJ, P, aK, Q, aL, R, aM, S, T, aN, aO, U, aP, V, aQ int32
	var W, aR, aS, X, aT, Y, aU, Z, z, aa, aV, o, ab, p, ac, j int32
	var aW, i, ad, ae, af, ag, k, aX, A, aY, q, ah, r, aZ, B, C int32
	var a0, ai, aj, ak, D, E, al, am, an, ao, ap, aq, g, a1, F, G int32
	var ar, s, H, a2, I, a3, as, x int32
	_ = a1
	J = 0
	at = m.G0
	c = at - 80
	m.G0 = c
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if l0 == J {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < av {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if y <= 0 {
		goto c
	}
	e = int32(uint32(y) >> 1)
	K = 2
	L = y
	N = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = c + 12
	h = 0
	aw = m.G0
	u = aw - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	if l2 == h {
		f = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ax {
		f = h
		goto a
	}
	if l0 == 0 {
		goto m
	}
	if e < 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ay <= e {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch int32(uint32(l) >> 28) {
	case 0, 6:
		goto n
	case 1, 7, 14:
		goto o
	case 2, 4, 5:
		goto p
	case 3:
		goto q
	case 8, 9:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = h
a:
	m.G0 = u + 16
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	O = 16
	d = c + O
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if v&O == 0 {
		goto t
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	j = base.I32_extend16_s(ac)
	if ac&1 != 0 {
		goto u
	}
	if p&1 != 0 {
		g = 255
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p < 0 {
		goto v
	}
	i = p >> 5
w:
	ad = i & (i >> 31)
	ae = i - ad
	if i < ae {
		goto x
	}
	af = ae
y:
	ag = 0
	if ag <= i {
		goto z
	}
	k = ag
A:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j&2 != 0 {
		goto B
	}
	A = aX
C:
	if A == 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j < 0 {
		goto E
	}
	q = j >> 5
F:
	ah = 0
	if ah < q {
		goto G
	}
	r = ah
H:
	aZ = base.B2i32(k < r)
	B = base.B2i32(r < k) - aZ
	if k < r {
		goto I
	}
	C = r
J:
	if C <= 0 {
		g = B
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p&2 != 0 {
		goto K
	}
	ai = a0
L:
	aj = ad<<1 + ai
	ak = A + q>>31&q<<1
	if aj == ak {
		g = B
		goto b
	}
	D = aj
	E = ak
	al = C + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if am == an {
		goto N
	}
	g = int32(uint32(am-an)>>15) | 1
b:
	if g&255 == 0 {
		s = e
		H = j
		goto j
	}
	a1 = base.B2i32(base.I32_extend8_s(g) < 0)
	if base.I32_extend8_s(g) < 0 {
		goto O
	}
	F = e
P:
	if base.I32_extend8_s(g) < 0 {
		goto Q
	}
	G = L
R:
	ar = int32(uint32(F+G) >> 1)
	if base.B2i32(e == ar) == 0 {
		e = ar
		K = j
		L = G
		N = F
		goto l
	}
	s = -1
	H = j
j:
	if H&4 == 0 {
		x = s
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = a2 - 4
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	as = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = as
	if as != 0 {
		x = s
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	x = s
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return x
c:
	x = -1
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = h
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	f = h
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	f = h
	goto a
q:
	m.StepsLeft = b - 1
	aH = Fn8843(m, l0, l, e, t, l2)
	a = m.M
	b = m.StepsLeft
	f = aH
	goto a
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aF = Fn8894(m, aE+20, l, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn8843(m, l0, aF, e, t, l2)
	a = m.M
	b = m.StepsLeft
	f = aG
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aC = Fn8892(m, aB+20, l, e, u+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn8843(m, l0, aC, e, t, l2)
	a = m.M
	b = m.StepsLeft
	f = aD
	goto a
n:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aA = Fn8876(m, az+20, l, t)
	a = m.M
	b = m.StepsLeft
	f = aA
	goto a
s:
	s = -1
	H = K
	goto j
t:
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if w == 0 {
		goto S
	}
	S = -1
	T = base.B2i32(n == S)
	if T&0|base.B2i32(n < S) == 0 {
		goto T
	}
U:
	if v&4 == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = aO - 4
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aP - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = aQ - 4
	if W == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
f:
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aR)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
S:
	if v&4 == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = aJ - 4
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aK - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aL - 4
	if R == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
g:
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aM)
	goto d
k:
	if v&4 == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = aS - 4
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aT - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = aU - 4
	if Z == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
h:
	if n == -1 {
		goto V
	}
	o = n
W:
	if o <= 1023 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	ab = 65512
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + 1
	goto d
T:
	if T|0 != 0 {
		goto k
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<1))))
	if aN == 0 {
		goto k
	}
	goto U
V:
	z = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = z + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(w+z))))
	if aV != 0 {
		z = aa
		goto Z
	}
	o = (aa - 2) >> 1
	goto W
X:
	ab = o<<5 | 8
	goto Y
u:
	g = (p ^ -1) & 1
	goto b
v:
	i = aW
	goto w
x:
	af = i
	goto y
z:
	k = af
	goto A
B:
	A = c + 22
	goto C
D:
	g = base.B2i32(k != 0)
	goto b
E:
	q = aY
	goto F
G:
	r = q
	goto H
I:
	C = k
	goto J
K:
	ai = l1 + 6
	goto L
N:
	ao = 2
	ap = 1
	aq = al - ap
	if ap < aq {
		D = D + ao
		E = E + ao
		al = aq
		goto M
	}
	g = B
	goto b
O:
	F = N
	goto P
Q:
	G = e
	goto R
}
func Fn10704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, av, f, aw, ax, ay, g, az, G, O, P, Q, R, aA, r, o int32
	var aB, S, T, U, s, aC, aD, x, V, aE, aF, aG, W, y, aH, t int32
	var aI, u, X, z, Y, A, H, p, aJ, Z, aK, aa, aL, ab, q, i int32
	var d, e, ac, aM, k, aN, I, ad, ae, af, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, c, n, h, a0, B, a1, a2, v, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, l, bc, ag, C, bd, ah, J, ai, D int32
	var aj, ak, be, bf, al, E, bg, am, K, an, F, ao, ap, bh, bi, j int32
	var bj, bk, aq, ar, L, bl, as, bm, at, bn, au, N int32
	var bo, bp, bq int64
	w = 0
	av = m.G0
	f = av - 80
	m.G0 = f
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w < aw {
		N = w
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax != 0 {
		q = w
		goto d
	}
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25837860
	m.StepsLeft = b - 1
	g = Fn10715(m, l2, f+8)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	if G < 0 {
		goto n
	}
	O = G >> 5
o:
	if O <= 0 {
		H = G
		p = w
		goto i
	}
	P = 0
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if Q&17 != 0 {
		t = P
		goto e
	}
	R = g + 6
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = base.I32_extend16_s(Q)
	if r < 0 {
		goto p
	}
	o = r >> 5
q:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = r & 2
	if S != 0 {
		goto r
	}
	T = aB
s:
	if o < T {
		goto t
	}
	if o == 2147483647 {
		t = P
		goto e
	}
j:
	x = 0
	V = 1
	m.StepsLeft = b - 1
	aE = Fn8754(m, g, o+V, -1, V, x, x)
	a = m.M
	b = m.StepsLeft
	if aE == x {
		t = x
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aG&2 != 0 {
		goto u
	}
	W = aF
v:
	y = W
k:
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(y+o<<1))) = uint16(aH)
	t = y
e:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	if u < 0 {
		goto w
	}
	X = u >> 5
x:
	z = X<<1 + 2
	if z == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto z
	}
	A = Y
A:
	if z == 0 {
		H = u
		p = A
		goto i
	}
	base.MemoryCopy(m, A, t, z)
	H = u
	p = A
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	if H&4 == 0 {
		q = p
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Z = aJ - 4
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aK - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		q = p
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = aL - 4
	if ab == 25542640 {
		q = p
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	q = p
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	d = f + 8
	m.StepsLeft = b - 1
	e = Fn8848(m, i, i, 8575778, 2, d)
	a = m.M
	b = m.StepsLeft
	ac = 8445920
	aM = m.G0
	k = aM - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	if d == i {
		c = i
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aN {
		c = i
		goto b
	}
	if e == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(I&-268435456 != 536870912)&base.B2i32(I&-536870912 != 1073741824) == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	c = i
b:
	m.G0 = k + 16
	m.StepsLeft = b - 1
	n = Fn10597(m, c, l2, d)
	a = m.M
	b = m.StepsLeft
	h = 0
	a0 = m.G0
	B = a0 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	if d == h {
		l = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a1 {
		l = h
		goto a
	}
	if c == 0 {
		goto D
	}
	if n < 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if a2 <= n {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch int32(uint32(v) >> 28) {
	case 0, 6:
		goto E
	case 1, 7, 14:
		goto F
	case 2, 4, 5:
		goto G
	case 3:
		goto H
	case 8, 9:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	l = h
a:
	m.G0 = B + 16
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag != 0 {
		goto J
	}
K:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = 0
	if base.B2i32(J == ai)|base.B2i32(J == 25542640) == ai {
		goto L
	}
M:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = 0
	if base.B2i32(D == 25542640)|base.B2i32(D == aj)|base.B2i32(D == c+20) == aj {
		goto N
	}
O:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	be = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(be != 19700503) != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bf != 19641227 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
f:
	if e == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al != 0 {
		goto P
	}
Q:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = 0
	if base.B2i32(K == an)|base.B2i32(K == 25542640) == an {
		goto R
	}
S:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = 0
	if base.B2i32(F == 25542640)|base.B2i32(F == ao)|base.B2i32(F == e+20) == ao {
		goto T
	}
U:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	bh = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(bh != 19700503) != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if bi != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	j = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto V
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(bj)
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bq
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bk
	if q != 0 {
		goto W
	}
	aq = 0
X:
	*(*uint8)(unsafe.Add(a, uint32(j)+29)) = uint8(aq)
	ar = 0
	if bc <= ar {
		goto Y
	}
	L = ar
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = j
	m.StepsLeft = b - 1
	Fn8594(m, f+8, l0, f+4, f, 3, l3)
	a = m.M
	b = m.StepsLeft
	N = j
h:
	m.G0 = f + 80
	m.StepsLeft = b
	return N
c:
	N = 0
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	if u&4 == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = bl - 4
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bm - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = bn - 4
	if au == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	O = az
	goto o
p:
	o = aA
	goto q
r:
	T = 29
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if S != 0 {
		goto aa
	}
	s = U
ab:
	if r&8 != 0 {
		goto ac
	}
	if r&4 == 0 {
		y = s
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U-4)))
	if aD != 1 {
		goto j
	}
	y = s
	goto k
aa:
	s = R
	goto ab
ac:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s+o<<1))))
	if aC != 0 {
		goto j
	}
	t = s
	goto e
u:
	W = R
	goto v
w:
	X = aI
	goto x
y:
	A = 25542640
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = i
	goto b
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = k + 8
	m.StepsLeft = b - 1
	af = Fn8891(m, ad+20, I, k+4, ae)
	a = m.M
	b = m.StepsLeft
	if af == -1 {
		goto ad
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	aZ = Fn8846(m, ad, af, aW, -1, aX, aY, 0, i, d)
	a = m.M
	b = m.StepsLeft
	c = aZ
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	c = i
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if aO == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aP = Fn8856(m, e, ae, k+12, d)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aQ {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	aV = Fn8846(m, aP, aR, aS, -1, aT, aU, 0, i, d)
	a = m.M
	b = m.StepsLeft
	c = aV
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	l = h
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	l = h
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	l = h
	goto a
H:
	m.StepsLeft = b - 1
	bb = Fn8843(m, c, v, n, h, d)
	a = m.M
	b = m.StepsLeft
	l = bb
	goto a
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	a9 = Fn8894(m, a8+20, v, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn8843(m, c, a9, n, h, d)
	a = m.M
	b = m.StepsLeft
	l = ba
	goto a
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	a6 = Fn8892(m, a5+20, v, n, B+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn8843(m, c, a6, n, h, d)
	a = m.M
	b = m.StepsLeft
	l = a7
	goto a
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	a4 = Fn8876(m, a3+20, v, h)
	a = m.M
	b = m.StepsLeft
	l = a4
	goto a
J:
	C = ag
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)+64))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bd - 1
	ah = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ah != 0 {
		C = ah
		goto ae
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	E = al
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+64))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bg - 1
	am = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if am != 0 {
		E = am
		goto af
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	aq = 1
	goto X
Y:
	L = l
	goto Z
}
func Fn10716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, h, aw, x, y, ax, e, ay, az, z, A, aA, aB, aC, B int32
	var aD, aE, C, i, D, E, aF, r, F, j, G, H, aG, I, J, aH int32
	var K, aI, k, L, N, aJ, s, O, l, P, Q, aK, R, S, T, aL int32
	var aM, aN, U, V, aO, f, aP, aQ, W, X, aR, aS, aT, Y, aU, aV int32
	var Z, n, aa, ab, aW, t, ac, o, ad, ae, aX, af, ag, aY, ah, aZ int32
	var p, ai, aj, a0, u, ak, q, al, am, a1, an, ao, ap, a2, a3, a4 int32
	var aq, a5, ar, a6, as, a7, g, a8, a9, at, au, ba, bb, bc, v, d int32
	var w, bd, be int32
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 25907732
	h = l0 + 56
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aw != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if x != 0 {
		goto l
	}
m:
	y = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if y < ax {
		d = y
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if e != 0 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aE {
		goto b
	}
	C = l0 + 56
	i = -1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+28))
	r = i*D + D
	F = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = F + 1
	if aF <= j {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = r + 12
	aG = *(*int32)(unsafe.Add(a, uint32(G+r)))
	if aG < 0 {
		r = H
		F = j
		goto p
	}
	I = H + G
	J = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if J == 25907828 {
		i = j
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I-4)))
	K = 0
	m.StepsLeft = b - 1
	Fn10719(m, J, aH, K, C, l4)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aI <= K {
		i = j
		goto d
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aN != 0 {
		goto r
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if U != 0 {
		goto t
	}
u:
	V = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if V < aO {
		d = V
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if f != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn10718(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aV {
		goto c
	}
	Z = l0 + 56
	n = -1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	t = n*aa + aa
	ac = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ac + 1
	if aW <= o {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = t + 12
	aX = *(*int32)(unsafe.Add(a, uint32(ad+t)))
	if aX < 0 {
		t = ae
		ac = o
		goto x
	}
	af = ae + ad
	ag = *(*int32)(unsafe.Add(a, uint32(af-8)))
	if ag == 25907828 {
		n = o
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(af-4)))
	ah = 0
	m.StepsLeft = b - 1
	Fn10719(m, ag, aY, ah, Z, l4)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aZ <= ah {
		n = o
		goto e
	}
c:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(a4)
	aq = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aq < a5 {
		d = aq
		goto a
	}
	ar = l0 + 56
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a6 != 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if as != 0 {
		goto B
	}
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a7 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if g == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if at < 0 {
		goto D
	}
	au = at >> 5
E:
	if au-l2 == a8 {
		v = g
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ba != 0 {
		v = g
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
f:
	v = 0
g:
	d = v
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25907732
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto F
	}
G:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
j:
	m.StepsLeft = b - 1
	Fn10689(m, h, l4)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn10690(m, h, x, l1, l2, l2, c, l4)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if z < 0 {
		goto H
	}
	A = z >> 5
I:
	if ay == A-l2 {
		d = e
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aA != 0 {
		d = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	B = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B < aD {
		d = B
		goto a
	}
	goto o
H:
	A = az
	goto I
q:
	k = -1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 12
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+28))
	s = k*L + L
	O = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = O + 1
	if aJ <= l {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = s + 12
	aK = *(*int32)(unsafe.Add(a, uint32(P+s)))
	if aK < 0 {
		s = Q
		O = l
		goto J
	}
	R = Q + P
	S = *(*int32)(unsafe.Add(a, uint32(R-8)))
	if S == 25907828 {
		k = l
		goto h
	}
	T = 0
	aL = *(*int32)(unsafe.Add(a, uint32(R-4)))
	m.StepsLeft = b - 1
	Fn10719(m, S, T, aL, C, l4)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aM <= T {
		k = l
		goto h
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn10689(m, h, l4)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	Fn10690(m, h, U, l1, l2, l2, c, l4)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if W < 0 {
		goto K
	}
	X = W >> 5
L:
	if aP == X-l2 {
		d = f
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aR != 0 {
		d = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	Y = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < aU {
		d = Y
		goto a
	}
	goto w
K:
	X = aQ
	goto L
y:
	p = -1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 12
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	u = p*ai + ai
	ak = p
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = ak + 1
	if a0 <= q {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	am = u + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(al+u)))
	if a1 < 0 {
		u = am
		ak = q
		goto M
	}
	an = am + al
	ao = *(*int32)(unsafe.Add(a, uint32(an-8)))
	if ao == 25907828 {
		p = q
		goto i
	}
	ap = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(an-4)))
	m.StepsLeft = b - 1
	Fn10719(m, ao, ap, a2, Z, l4)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a3 <= ap {
		p = q
		goto i
	}
	goto c
z:
	m.StepsLeft = b - 1
	Fn10689(m, ar, l4)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn10690(m, ar, as, l1, l2, l2, c, l4)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	au = a9
	goto E
F:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn10839(m *base.Module, l0 float64) float64 {
	h := m.M
	var f int64
	var i, c, j, k, e, l int32
	var n, d, a, g, b, o, p, t, u, q, r, s float64
	f = base.I64_reinterpret_f64(l0)
	i = base.I32_wrap_i64(int64(uint64(f) >> 32))
	c = i & 2147483647
	if 1141899264 <= uint32(c) {
		goto b
	}
	if uint32(c) <= 1071382527 {
		goto c
	}
	d = base.F64_abs(l0)
	if uint32(c) <= 1072889855 {
		goto d
	}
	if uint32(c) <= 1073971199 {
		goto e
	}
	a = base.F64_div(float64(-1), d)
	e = 3
a:
	g = base.F64_mul(a, a)
	b = base.F64_mul(g, g)
	o = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	p = base.F64_mul(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(c) <= 1071382527 {
		goto f
	}
	l = e << 3
	t = *(*float64)(unsafe.Add(h, uint32(l)+uint32(_consts[120])))
	u = *(*float64)(unsafe.Add(h, uint32(l)+uint32(_consts[121])))
	q = base.F64_sub(t, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(o, p)), u), a))
	if f < 0 {
		goto g
	}
	r = q
h:
	s = r
i:
	return s
b:
	j = 0
	k = 2146435072
	if (base.B2i32(base.I32_wrap_i64(f) == j)|base.B2i32(c != k))&base.B2i32(uint32(c) <= uint32(k)) == j {
		goto j
	}
	n = *(*float64)(unsafe.Add(h, _consts[119]))
	if 0 < i {
		goto k
	}
	return base.F64_sub(float64(-1.5707963267948966), n)
j:
	return base.F64_add(l0, l0)
k:
	return base.F64_add(n, float64(1.5707963267948966))
c:
	if base.B2i32(base.F64_gt(base.F64_add(l0, float64(1e+300)), float64(1)) == 0)|base.B2i32(1044381696 <= uint32(c)) != 0 {
		a = l0
		e = -1
		goto a
	}
	s = l0
	goto i
d:
	if !(uint32(c) <= 1072037887) {
		a = base.F64_div(base.F64_add(d, float64(-1)), base.F64_add(d, float64(1)))
		e = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(d, d), float64(-1)), base.F64_add(d, float64(2)))
	e = 0
	goto a
e:
	a = base.F64_div(base.F64_add(d, float64(-1.5)), base.F64_add(base.F64_mul(d, float64(1.5)), float64(1)))
	e = 2
	goto a
f:
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(o, p)))
g:
	r = base.F64_neg(q)
	goto h
}
func Fn10905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, N, d, f, o, g, h, i, p, q, e, r, s, t, j, u int32
	var v, k, w, x, y, z, A, O, B, P, Q, R, S, C, T, U int32
	var V, D, E, F, G, W, H, X, Y, Z, aa, I, ab, ac, ad, ae int32
	var af, ag, ah, J, l, K, ai, L, aj, ak, al, c int32
	n = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(n)
	f = 1
	if l5&f != 0 {
		h = f
		i = n
		goto b
	}
	if 15 < uint32(l6) {
		g = 45
		goto c
	}
	if l6&2 != 0 {
		g = 43
		goto c
	}
	o = 0
	if l6&4 == o {
		h = f
		i = o
		goto b
	}
	g = 32
c:
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(g)
	h = 0
	i = 1
b:
	p = base.B2i32(l2 < l4) & base.B2i32(0 < l4) & base.B2i32(l5 != 8)
	if p != 0 {
		goto d
	}
	q = l2
e:
	e = i + q
	if l6&8 == 0 {
		goto f
	}
	r = (base.B2i32(l5 == 8) | base.B2i32(l4 < 0)) & base.B2i32(e < l3)
	if r != 0 {
		goto g
	}
	s = e
h:
	if r != 0 {
		goto i
	}
	t = 0
j:
	j = s
	u = t
k:
	if p != 0 {
		goto l
	}
	v = 0
m:
	if j < l3 {
		goto n
	}
	k = 0
o:
	w = 0
	x = l6 & 1
	if x != 0 {
		goto p
	}
	y = k
q:
	z = y + 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z - 1
	if A <= 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	B = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = O + B
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+8))
	m.StepsLeft = a - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 8629913, B)
	b = m.M
	a = m.StepsLeft
	if R != 0 {
		z = A
		goto r
	}
	c = 0
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	q = l4
	goto e
f:
	j = e
	u = 0
	goto k
g:
	s = l3
	goto h
i:
	t = l3 - e
	goto j
l:
	v = l4 - l2
	goto m
n:
	k = l3 - j
	goto o
p:
	y = w
	goto q
s:
	if h != 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	C = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = S + C
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	U = *(*int32)(unsafe.Add(b, uint32(T)+8))
	m.StepsLeft = a - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+15, C)
	b = m.M
	a = m.StepsLeft
	if V == 0 {
		c = 0
		goto a
	}
t:
	D = v + 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = D - 1
	if E <= 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	I = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = aa + I
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	m.StepsLeft = a - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l0, 8578998, I)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		D = E
		goto u
	}
	c = 0
	goto a
w:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = ae + l2
	af = *(*int32)(unsafe.Add(b, uint32(l0)))
	ag = *(*int32)(unsafe.Add(b, uint32(af)+8))
	m.StepsLeft = a - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto x
	}
	J = k&(w-x) + 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = J - 1
	K = base.B2i32(l <= 0)
	if l <= 0 {
		c = K
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	L = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = ai + L
	aj = *(*int32)(unsafe.Add(b, uint32(l0)))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	m.StepsLeft = a - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, 8629913, L)
	b = m.M
	a = m.StepsLeft
	if al != 0 {
		J = l
		goto y
	}
	c = K
	goto a
v:
	F = u + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = F - 1
	if G <= 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	H = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = W + H
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+8))
	m.StepsLeft = a - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, 8578998, H)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		F = G
		goto z
	}
	c = 0
	goto a
x:
	c = 0
	goto a
}
