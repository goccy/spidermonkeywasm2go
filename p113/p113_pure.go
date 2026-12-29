//go:build !arm64 && !amd64

package p113

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p112"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn26(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k, t, O, ax, ay, az, aA, aB, z, A, P, Q, aC, aD, R int64
	var S int64
	var aE, c, T, U, V, W, l, aF, u, aG, aH, B, C, aI, D, aJ int32
	var n, aK, E, aL, o, aM, d, aN, aO, aP, aQ, aR, aS, p, X, Y int32
	var aT, aU, F, aV, g, h, aW, Z, aa, aX, v, aY, aZ, i, G, H int32
	var ab, w, ac, ad, a0, ae, j, a1, a2, a3, a4, af, ag, a5, a6, a7 int32
	var ah, a8, a9, ai, aj, ak, ba, al, q, am, bb, x, bc, f, I, an int32
	var ao, r, J, K, ap, bd, be, bf, bg, aq, ar, as, bh, bi, at, L int32
	var bj, bk, bl, bm, bn, s, e, N, au, av, aw int32
	_, _, _, _, _, _, _ = aA, aK, aM, a2, bj, bm, bn
	y = 0
	aE = m.G0
	c = aE - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	T = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	U = l0
	V = T
	k = y
	t = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(U) {
		goto c
	}
	W = 16
	l = c + W
	aF = m.G0
	u = aF - W
	m.G0 = u
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(aH) <= uint32(aG) {
		C = 0
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn33(m, l, u+8)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		C = B
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(u)+8))
	ax = int64(uint64(O) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(ax)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = base.I32_wrap_i64(O) & 7
	C = B
d:
	m.G0 = u + 16
	if C == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch aI - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	d = c + 16
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch aN {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	case 5:
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aS
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	X = p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Y) < uint32(X) {
		goto r
	}
s:
	z = k
	A = t
e:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = aU
	V = aT
	k = z
	t = A
	goto j
t:
	F = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	h = base.I32_wrap_i64(t)
	if h == F {
		s = F
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 0 {
		s = F
		goto a
	}
	Z = h - -64
	m.StepsLeft = b - 1
	aa = Fn1044(m, Z)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+120))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+116))
	i = aZ
	G = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aY {
		goto w
	}
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	if k == aC {
		goto x
	}
	ai = G
y:
	i = i + 16
	G = ai
	goto v
c:
	goto t
l:
	E = 16
	aL = m.G0
	o = aL - E
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = b - 1
	aM = Fn33(m, c+E, o+8)
	a = m.M
	b = m.StepsLeft
	az = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + E
	z = az
	A = t
	goto e
k:
	D = 16
	aJ = m.G0
	n = aJ - D
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	aK = Fn33(m, c+D, n+8)
	a = m.M
	b = m.StepsLeft
	ay = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + D
	z = k
	A = ay
	goto e
p:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aR + 4
	goto b
o:
	m.StepsLeft = b - 1
	aB = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aQ + base.I32_wrap_i64(aB)
	goto b
n:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aP + 8
	goto b
m:
	m.StepsLeft = b - 1
	aA = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	X = aO
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	goto s
a:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	e = c + 4
	if s != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	R = base.I64_extend_i32_u(au) | base.I64_extend_i32_u(N)<<32
C:
	S = R
D:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw != 0 {
		goto E
	}
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return S
u:
	aX = m.G0
	v = aX - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	m.StepsLeft = b - 1
	Fn624(m, 8627643, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	bj = Fn1046(m, Z)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		s = L
		goto a
	}
	bk = 0
	bl = 25945264
	bm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[0])), base.Ui32(int32(1))))
	bn = base.AtomicNotify(m, bk, bl, int32(2147483647))
	s = L
	goto a
g:
	at = 0
	L = 1
	goto f
G:
	aj = 8
	ak = g + aj
	ba = m.G0
	al = 16
	q = ba - al
	m.G0 = q
	am = q + aj
	bb = m.G0
	x = bb - al
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h + 140
	bc = m.G0
	f = bc - 32
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(x+12)))
	m.StepsLeft = b - 1
	Fn186(m, f+24, I, ak)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		goto H
	}
	r = f + 12
	m.StepsLeft = b - 1
	J = Fn10869(m, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(ap)
	aD = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aD
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn171(m, I, bd, an, be)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	aq = bf
	ar = ap
I:
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(am))) = aq
	m.G0 = f + 32
	as = 16
	m.G0 = x + as
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bi)
	m.G0 = q + as
	goto g
w:
	if G != 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(g+8)))
	H = h + 132
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 0
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	if w == ab {
		ac = ab
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if uint64(P) < uint64(Q) {
		H = w
		goto h
	}
	if P == Q {
		goto J
	}
	H = w + 4
	goto h
i:
	if ac != 0 {
		goto G
	}
	at = 1
	L = 0
	goto f
J:
	ac = 1
	goto i
x:
	ad = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	base.AtomicStore32_8(m, a0, int32(16), ad)
	ae = 8
	j = *(*int32)(unsafe.Add(a, uint32(i+ae)))
	a1 = 0
	a2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(j)+1260)), base.Ui32(ae)))
	a3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+1276)), uint32(a3))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	m.StepsLeft = b - 1
	af = Fn1044(m, a4)
	a = m.M
	b = m.StepsLeft
	if af == a1 {
		goto K
	}
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a8+40))) = af
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ai = ad
	goto y
M:
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a9+40))) = ah
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+1268))
	if base.B2i32(ag == 2)|base.B2i32(uint32(ag-4) < 4294967293) == 0 {
		goto O
	}
P:
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	m.StepsLeft = b - 1
	ah = Fn1046(m, a7)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn7353(m, j)
	a = m.M
	b = m.StepsLeft
	goto L
O:
	*(*int32)(unsafe.Add(a, uint32(j)+1268)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1264))
	m.StepsLeft = b - 1
	a6 = Fn1033(m, a5)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		goto N
	}
	goto P
H:
	aq = ao
	ar = 0
	goto I
z:
	m.StepsLeft = b - 1
	Fn34(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, e, base.I64_extend_i32_u(s))
	a = m.M
	b = m.StepsLeft
	goto A
B:
	if N == 0 {
		R = 0
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	S = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto F
}
func Fn71(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, C, O, an, ao, ap, aq, P, ar, as, Q, R int64
	var j, g, S, T, U, k, at, s, au, av, D, E, aw, ax, V, o int32
	var ay, e, az, aA, aB, aC, aD, aE, p, W, X, aF, aG, h, aH, c int32
	var i, t, Y, aI, aJ, aK, Z, u, v, aL, aM, aN, w, aO, aP, aQ int32
	var aR, aS, x, aa, aT, y, aU, aV, F, q, aW, aX, l, aY, aZ, a0 int32
	var a1, a2, a3, a4, z, a5, G, a6, A, ab, a7, a8, H, r, a9, ba int32
	var n, bb, bc, bd, be, bf, bg, bh, I, J, K, bi, ac, bj, bk, bl int32
	var ad, f, d, bm, bn, bo, bp, bq, ae, af, br, ag, ah, bs, B, bt int32
	var ai, bu, aj, bv, bw, L, ak, al, am, bx, by int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ap, ay, aW, aX, aY, aZ, a0, a9, ba, bb, bc, bd, bt
	N = 0
	j = m.G0
	g = j + -64
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = l0
	S = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = S
	T = l0
	U = S
	C = N
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(T) {
		goto b
	}
	k = j + -16
	at = m.G0
	s = at - 16
	m.G0 = s
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(av) <= uint32(au) {
		E = 0
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn33(m, k, s+8)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		E = D
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(s)+8))
	an = int64(uint64(O) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(an)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = base.I32_wrap_i64(O) & 7
	E = D
c:
	m.G0 = s + 16
	if E == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if aw == 1 {
		goto f
	}
	e = j + -16
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch az {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	case 5:
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = aE
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	W = p
k:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(X) < uint32(W) {
		goto l
	}
m:
	P = C
n:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+48))
	T = aG
	U = aF
	C = P
	goto e
o:
	h = j + -28
	aH = m.G0
	c = aH - 48
	m.G0 = c
	i = base.I32_wrap_i64(C)
	if i != 0 {
		goto p
	}
q:
	Y = 8393617
	m.StepsLeft = b - 1
	aI = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, h, Y, aI)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = c + 48
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	f = j + -40
	d = j + -52
	bm = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if ad <= bm {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn618(m, d, bo, bp)
	a = m.M
	b = m.StepsLeft
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ae < 0 {
		goto u
	}
	af = ae
v:
	if af != 0 {
		goto w
	}
x:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if bv < 0 {
		goto y
	}
z:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ak == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	Q = base.I64_extend_i32_u(ak) | base.I64_extend_i32_u(L)<<32
B:
	R = Q
C:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am != 0 {
		goto D
	}
E:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if bx < 0 {
		goto F
	}
G:
	m.G0 = g - -64
	m.StepsLeft = b
	return R
b:
	goto o
f:
	ax = m.G0
	V = 16
	o = ax - V
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = b - 1
	ay = Fn33(m, k, o+8)
	a = m.M
	b = m.StepsLeft
	ao = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + V
	P = ao
	goto n
j:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aD + 4
	goto a
i:
	m.StepsLeft = b - 1
	aq = Fn28(m, e)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aC + base.I32_wrap_i64(aq)
	goto a
h:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aB + 8
	goto a
g:
	m.StepsLeft = b - 1
	ap = Fn28(m, e)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	W = aA
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c + 36
	u = c + 28
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	aL = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	w = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = w
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn6738(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+1100))
	if 1 < aS {
		goto I
	}
	z = c + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	ar = Fn5432(m, a5)
	a = m.M
	b = m.StepsLeft
	if 0 <= ar {
		goto J
	}
	G = 8578998
K:
	m.StepsLeft = b - 1
	a6 = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, z, G, a6)
	a = m.M
	b = m.StepsLeft
	A = c + 4
	ab = 8637602
	m.StepsLeft = b - 1
	a7 = Fn1018(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, A, ab, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.G0
	H = a8 - 16
	m.G0 = H
	m.StepsLeft = b - 1
	r = Fn40(m, h, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a9 = Fn612(m, r, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn612(m, r, 8582551)
	a = m.M
	b = m.StepsLeft
	n = H + 4
	m.StepsLeft = b - 1
	Fn85(m, n, 8415160, z, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, r, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn610(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, n, 8455847, A, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, r, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bc = Fn610(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bd = Fn612(m, r, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + 16
	be = int32(*(*int8)(unsafe.Add(a, uint32(A)+11)))
	if be < 0 {
		goto L
	}
M:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(z)+11)))
	if bg < 0 {
		goto N
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+88))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = K
	if K != 0 {
		goto O
	}
	ac = 0
P:
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = ac
	if J != 0 {
		goto Q
	}
R:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	goto r
p:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t != 0 {
		goto H
	}
	goto q
I:
	x = c + 16
	aa = 8637602
	m.StepsLeft = b - 1
	aT = Fn1018(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, x, aa, aT)
	a = m.M
	b = m.StepsLeft
	y = c + 4
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn84(m, y, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.G0
	F = aV - 16
	m.G0 = F
	m.StepsLeft = b - 1
	q = Fn40(m, h, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aW = Fn612(m, q, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aX = Fn612(m, q, 8582551)
	a = m.M
	b = m.StepsLeft
	l = F + 4
	m.StepsLeft = b - 1
	Fn85(m, l, 8415160, x, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, q, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn610(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, l, 8455847, y, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, q, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZ = Fn610(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn612(m, q, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + 16
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(y)+11)))
	if a1 < 0 {
		goto S
	}
T:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(x)+11)))
	if a3 < 0 {
		goto U
	}
V:
	goto d
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto V
J:
	G = 8578224
	goto K
L:
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto d
O:
	bi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = bi
	goto P
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+792))
	*(*int32)(unsafe.Add(a, uint32(J)+792)) = bj - 1
	goto R
s:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bn
	as = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d))) = as
	goto t
u:
	af = bq
	goto v
w:
	m.StepsLeft = b - 1
	Fn34(m, f, 1, 2)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ag < 0 {
		goto W
	}
	ah = ag
X:
	m.StepsLeft = b - 1
	Fn35(m, f, base.I64_extend_i32_u(ah))
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	bt = base.B2i32(B < 0)
	if B < 0 {
		goto Y
	}
	ai = d
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B < 0 {
		goto aa
	}
	aj = B
ab:
	m.StepsLeft = b - 1
	Fn46(m, f, ai, aj)
	a = m.M
	b = m.StepsLeft
	goto x
W:
	ah = br
	goto X
Y:
	ai = bs
	goto Z
aa:
	aj = bu
	goto ab
y:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if L == 0 {
		Q = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	al = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	R = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto E
F:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn330(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = 256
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
	G = base.B2i32(uint32(n&65535) < 256)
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
func Fn338(m *base.Module, l0 int32) int64 {
	c := m.StepsLeft
	p := m.M
	var q, r, f, s, a, t, d, i, u, j, v, w, k, x, y, g int32
	var z, A, B, C, l, D, E, F, G, H, I, n, J, K, L, N int32
	var b, O, e, S, h, T, P, Q int32
	var R, o, U, V int64
	_ = T
	q = 0
	r = *(*int32)(unsafe.Add(p, uint32(l0)))
	f = r + 78
	s = base.I32_rem_s(f, int32(25))
	a = int32(*(*uint8)(unsafe.Add(p, uint32(l0)+4)))
	if uint32(a) < 2 {
		b = q
		goto a
	}
	if s != 0 {
		goto b
	}
	t = 15
c:
	if t&f != 0 {
		goto d
	}
	d = 31
e:
	if a == 2 {
		b = d
		goto a
	}
	if uint32(a) < 4 {
		goto f
	}
	if a == 4 {
		goto g
	}
	if uint32(a) < 6 {
		goto h
	}
	if a == 6 {
		goto i
	}
	i = d + 155
	if uint32(a) < 8 {
		b = i
		goto a
	}
	u = 7
	j = a - u
	v = j & 3
	if 11 <= uint32(a) {
		goto j
	}
	F = i
	G = u
k:
	H = 0
	I = F
	n = G
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(n&255) < 13 {
		goto m
	}
	J = 0
n:
	K = I + J
	L = 1
	N = H + L
	if N&255 != v {
		H = N
		I = K
		n = n + L
		goto l
	}
	b = K
a:
	if s != 0 {
		goto o
	}
	O = 15
p:
	if O&f != 0 {
		goto q
	}
	e = 366
r:
	S = int32(*(*uint8)(unsafe.Add(p, uint32(l0)+5)))
	h = b + S + 80
	T = base.B2i32(uint32(e) < uint32(h&65535))
	if uint32(e) < uint32(h&65535) {
		goto s
	}
	P = f
t:
	R = base.I64_extend_i32_s(P)
	if uint32(e) < uint32(h&65535) {
		goto u
	}
	Q = 0
v:
	o = R + 2147483999
	U = base.I64_div_u_s(o, int64(100))
	V = base.I64_div_u_s(o, int64(400))
	m.StepsLeft = c
	return R*365 + base.I64_extend_i32_u(h-Q)&65535 - U + int64(uint64(o)>>2) + V - 520765235
b:
	t = 3
	goto c
d:
	d = 30
	goto e
f:
	b = d + 31
	goto a
g:
	b = d + 62
	goto a
h:
	b = d + 93
	goto a
i:
	b = d + 124
	goto a
j:
	w = 7
	k = w
	x = i
	y = q
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = k & 255
	if uint32(g) < 13 {
		goto x
	}
	z = 0
y:
	if uint32(g) < 12 {
		goto z
	}
	A = 0
A:
	if uint32(g) < 11 {
		goto B
	}
	B = 0
C:
	if uint32(g) < 10 {
		goto D
	}
	C = 0
E:
	l = x + z + A + B + C
	D = 4
	E = y + D
	if E&255 != j&252 {
		k = k + D
		x = l
		y = E
		goto w
	}
	if v == 0 {
		b = l
		goto a
	}
	F = l
	G = j&-4 + w
	goto k
x:
	z = 30
	goto y
z:
	A = 30
	goto A
B:
	B = 30
	goto C
D:
	C = 30
	goto E
m:
	J = 30
	goto n
o:
	O = 3
	goto p
q:
	e = 365
	goto r
s:
	P = r + 79
	goto t
u:
	Q = e
	goto v
}
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	k := m.StepsLeft
	e := m.M
	var f, o, p, l, q, h, r, s, v, n, t, b, w, x, i, A int32
	var y, u, B, z, C, a, g, j, D, E, c, d int32
	f = 0
	o = int32(*(*uint8)(unsafe.Add(e, uint32(l1)+1)))
	if int32(uint32(o)>>(uint(l3)%32))&1 == f {
		c = l2
		d = f
		goto a
	}
	p = l1 + 2
	l = p + l2
	q = o & 63
	if q != 0 {
		goto f
	}
	b = p
	w = q
g:
	if l3&255 == 6 {
		goto h
	}
	x = 64
i:
	if o&x == 0 {
		goto j
	}
	if b == l {
		c = w
		d = f
		goto a
	}
	i = int32(*(*int8)(unsafe.Add(e, uint32(b))))
	if 0 <= i {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(e, uint32(b)+1)))
	y = A & 63
	u = i & 31
	if uint32(i) <= 4294967263 {
		goto l
	}
	B = int32(*(*uint8)(unsafe.Add(e, uint32(b)+2)))
	z = B&63 | y<<6
	if uint32(i) < 4294967280 {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(e, uint32(b)+3)))
	a = u<<18&1835008 | (C&63 | z<<6)
	g = b + 4
b:
	j = l - g
	if l3&255 == 6 {
		goto n
	}
	if a == 0 {
		goto d
	}
	if uint32(j) <= uint32(a) {
		goto o
	}
	E = int32(*(*int8)(unsafe.Add(e, uint32(g+a))))
	if E <= -65 {
		c = a
		d = f
		goto a
	}
d:
	c = j - a
	d = g + a
a:
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(e, uint32(l0))) = d
	m.StepsLeft = k
	return
f:
	h = p
	r = base.I32_popcnt(q)
p:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	if h == l {
		c = r
		d = f
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(e, uint32(h))))
	if 0 <= s {
		n = h + 1
		goto e
	}
	if uint32(s) < 4294967264 {
		n = h + 2
		goto e
	}
	if 4294967279 < uint32(s) {
		goto q
	}
	v = 3
r:
	n = h + v
e:
	t = r - 1
	if t != 0 {
		h = n
		r = t
		goto p
	}
	b = n
	w = t
	goto g
q:
	v = 4
	goto r
h:
	x = -128
	goto i
j:
	c = l - b
	d = b
	goto a
k:
	a = i & 255
	g = b + 1
	goto b
l:
	a = u<<6 | y
	g = b + 2
	goto b
m:
	a = z | u<<12
	g = b + 3
	goto b
c:
	c = a
	d = g
	goto a
n:
	if a == 0 {
		goto c
	}
	if uint32(j) <= uint32(a) {
		goto s
	}
	D = int32(*(*int8)(unsafe.Add(e, uint32(g+a))))
	if -65 < D {
		goto c
	}
	c = a
	d = f
	goto a
s:
	if a == j {
		goto c
	}
	c = a
	d = f
	goto a
o:
	if a == j {
		goto d
	}
	c = a
	d = f
	goto a
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, E, g, h, n, F, G, s, t, u, H, I, J, i, K int32
	var o, L, v, w, x, N, j, O, P, k, y, z, Q, l, R, p int32
	var S, A, q, T, c, U, d, V, e int32
	var W, B, C, D int64
	_, _, _ = G, K, R
	f = l1 + 116
	r = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if 10 < uint32(g) {
		goto b
	}
	h = g
c:
	if h != l2+1 {
		goto d
	}
	if l2 == -1 {
		goto e
	}
	G = base.B2i32(10 < uint32(g))
	if 10 < uint32(g) {
		goto f
	}
	s = 196
g:
	*(*int32)(unsafe.Add(a, uint32(l1+s))) = l2
	if 10 < uint32(g) {
		goto h
	}
	t = f
i:
	u = l2<<3 + t
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	Fn449(m, l1, H, I)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	K = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto j
	}
	o = i
k:
	if uint32(o) <= uint32(l2) {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(i) {
		goto m
	}
	v = f
n:
	q = v
a:
	W = *(*int64)(unsafe.Add(a, uint32(q+l2<<3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	m.StepsLeft = b
	return
o:
	V = m.G0
	e = V - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	D = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+8) | D
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+12) | D
	m.StepsLeft = b - 1
	Fn197(m, 8389145, e+16, 21663840)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	U = m.G0
	d = U - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	C = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+8) | C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+12) | C
	m.StepsLeft = b - 1
	Fn197(m, 8389145, d+16, 21663824)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	B = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+8) | B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+12) | B
	m.StepsLeft = b - 1
	Fn197(m, 8389145, c+16, 21663856)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn197(m, 25311940, 59, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = n + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	N = *(*int32)(unsafe.Add(a, uint32(x)+16))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O+int32(uint32(j)>>5)&6))))
	k = *(*int32)(unsafe.Add(a, uint32(N+(j&63+P)<<2)))
	if k&1073741568 == 55552 {
		goto r
	}
	if k&1073741312 == 55296 {
		goto s
	}
	y = 0
t:
	z = y | j
u:
	m.StepsLeft = b - 1
	Fn449(m, l1, z, k)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	R = base.B2i32(10 < uint32(l))
	if 10 < uint32(l) {
		goto v
	}
	p = l
w:
	if uint32(p) <= uint32(l2) {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(l) {
		goto x
	}
	A = f
y:
	q = A
	goto a
z:
	if uint32(h) <= uint32(l2) {
		goto p
	}
	if 10 < uint32(g) {
		goto A
	}
	w = f
B:
	q = w
	goto a
b:
	h = E
	goto c
d:
	if l2 != h {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if n != F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
f:
	s = 120
	goto g
h:
	t = r
	goto i
j:
	o = J
	goto k
m:
	v = L
	goto n
A:
	w = r
	goto B
r:
	z = j | -16777216
	goto u
s:
	y = k << 24
	goto t
v:
	p = Q
	goto w
x:
	A = S
	goto y
}
func Fn924(m *base.Module) {
	var o uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, d, G, s, H, g, I, t, J, u, K, L, i, N, O, P int32
	var v, h, Q, R, S, e, T, w, x, j, y, z, k, f, U, A int32
	var B, c, V, C, p, W, q, l, X, D, r, Y, Z, n, aa, ab int32
	var E int64
	_, _ = O, ab
	F = m.G0
	d = F - 16
	m.G0 = d
	G = base.AtomicLoad32_8u(m, int32(25948568), int32(0))
	if G&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1029(m, 25948556)
	b = m.M
	a = m.StepsLeft
	s = 0
	H = base.AtomicLoad32_8u(m, int32(25948568), s)
	if H&1 == s {
		goto h
	}
	Y = 25948556
	Z = *(*int32)(unsafe.Add(b, _consts[6]))
	if 0 <= Z {
		goto a
	}
i:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, _consts[6]))
	aa = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[6])), base.Ui32(n), base.Ui32(n+2147483647)))
	if n != aa {
		goto i
	}
	if n == -2147483647 {
		goto a
	}
	ab = base.AtomicNotify(m, Y, int32(0), int32(1))
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
h:
	g = 3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = m.Wasi_snapshot_preview1.Fd_prestat_get(m, g, d+8)
	b = m.M
	a = m.StepsLeft
	t = I & 65535
	if t != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if P == 0 {
		goto l
	}
m:
	g = g + 1
	goto j
c:
	m.StepsLeft = a - 1
	Fn923(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = a - 1
	Fn923(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto n
k:
	if t != 8 {
		goto d
	}
	J = 1
	u = 0
	base.AtomicStore32_8(m, int32(25948568), u, J)
	K = 25948556
	L = *(*int32)(unsafe.Add(b, _consts[6]))
	if u <= L {
		goto e
	}
o:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, _consts[6]))
	N = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[6])), base.Ui32(i), base.Ui32(i+2147483647)))
	if i != N {
		goto o
	}
	if i == -2147483647 {
		goto e
	}
	O = base.AtomicNotify(m, K, int32(0), int32(1))
e:
	goto a
l:
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	h = Fn1061(m, v+1)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Q = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, g, h, v)
	b = m.M
	a = m.StepsLeft
	if Q&65535 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+12))
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(h+R))) = uint8(S)
	e = *(*int32)(unsafe.Add(b, _consts[3]))
	T = *(*int32)(unsafe.Add(b, _consts[4]))
	if e == T {
		goto p
	}
q:
	c = h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch V - 46 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	p = 0
	m.StepsLeft = a - 1
	W = Fn1018(m, c)
	b = m.M
	a = m.StepsLeft
	q = W + 1
	m.StepsLeft = a - 1
	l = Fn1061(m, q)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(l == p)|base.B2i32(q == p) == p {
		goto u
	}
v:
	if l == 0 {
		r = -1
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[3])) = e + 1
	X = *(*int32)(unsafe.Add(b, _consts[5]))
	D = X + e<<3
	*(*int32)(unsafe.Add(b, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(D))) = l
	r = 0
f:
	m.StepsLeft = a - 1
	Fn1062(m, h)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto c
	}
	goto m
p:
	w = *(*int32)(unsafe.Add(b, _consts[5]))
	x = 8
	if e != 0 {
		goto w
	}
	j = 4
x:
	E = base.I64_extend_i32_u(x) * base.I64_extend_i32_u(j)
	y = base.I32_wrap_i64(E)
	if uint32(x|j) < 65536 {
		k = y
		goto y
	}
	if base.I32_wrap_i64(int64(uint64(E)>>32)) != 0 {
		goto z
	}
	z = y
A:
	k = z
y:
	m.StepsLeft = a - 1
	f = Fn1061(m, k)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(f-4))))
	A = 0
	if base.B2i32(U&3 == A)|base.B2i32(k == A) != 0 {
		goto g
	}
	base.MemoryFill(m, f, int32(0), k)
g:
	if f == 0 {
		r = -1
		goto f
	}
	B = e << 3
	if B != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, _consts[4])) = j
	*(*int32)(unsafe.Add(b, _consts[5])) = f
	m.StepsLeft = a - 1
	Fn1062(m, w)
	b = m.M
	a = m.StepsLeft
	goto q
w:
	j = e << 1
	goto x
z:
	z = -1
	goto A
B:
	base.MemoryCopy(m, f, w, B)
	goto C
r:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if C == 0 {
		c = c + 1
		goto b
	}
	if C != 47 {
		goto t
	}
	c = c + 2
	goto b
s:
	c = c + 1
	goto b
u:
	base.MemoryCopy(m, l, c, q)
	goto v
}
func Fn1104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, l, z, A, n, e, B, C, o, D, p, E, F, G, q int32
	var f, d, c, H, I, J, r, i, g, s, t, u, j, k, K, v int32
	var L, N, O, w, x, P, Q int32
	h = l0 + 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y != 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&1024 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q&64 != 0 {
		goto c
	}
	f = G
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q&1024 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(L) < uint32(c+d) {
		goto f
	}
	w = d
g:
	x = c << 1
	if x != 0 {
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q + c
j:
	m.StepsLeft = b
	return 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(A) < uint32(n+e) {
		goto k
	}
	o = n
l:
	if e != 0 {
		goto m
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E + e
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b - 1
	B = Fn1105(m, h, e)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		o = C
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l&64 != 0 {
		goto o
	}
	p = z
p:
	base.MemoryCopy(m, D+o, p, e)
	goto n
o:
	p = l1 + 8
	goto p
c:
	f = l1 + 8
	goto d
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(H-d) < uint32(c) {
		goto r
	}
	r = d
s:
	i = r + c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	if uint32(i) < uint32(d) {
		goto q
	}
	if f != 0 {
		goto t
	}
	g = 1
u:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != 0 {
		goto v
	}
	t = 2
w:
	u = d<<1 + t
	if uint32(c) <= 15 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn316(m, g, c, u, i-d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
r:
	m.StepsLeft = b - 1
	I = Fn1106(m, h, c)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		r = J
		goto s
	}
	m.StepsLeft = b
	return 0
t:
	g = f
	goto u
v:
	t = s
	goto w
x:
	if c == 0 {
		goto y
	}
	j = u
	k = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
	v = k + 1
	if uint32(v) < uint32(g+c) {
		j = j + 2
		k = v
		goto z
	}
	goto j
y:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	N = Fn1106(m, h, c)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		w = O
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, P+w<<1, f, x)
	goto i
}
func Fn1115(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, n, s, t, f, d, u, o, g, F, v, w, x, y, h int32
	var i, G, H, z, I, j, p, J, A, B, q, C, D, k, l, K int32
	var L, E, N, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == l0+12 {
		f = 2
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		f = 1
		goto b
	}
	if 268435455 < uint32(e) {
		goto d
	}
	n = 1
	s = 3
	t = e << (uint(s) % 32)
	f = e<<(uint(n)%32) | base.B2i32(uint32(s) < uint32(n<<(uint(0-base.I32_clz(t-n))%32)-t))
b:
	m.StepsLeft = a - 1
	d = Fn1061(m, f<<2)
	b = m.M
	a = m.StepsLeft
	if l0+12 == c {
		goto e
	}
	if d == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if I == 0 {
		r = c
		goto c
	}
	j = c
	p = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = J
	A = 4
	B = j + A
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	D = q + C<<2
	if uint32(B) < uint32(D) {
		j = B
		p = p + A
		goto g
	}
	if C == 0 {
		goto h
	}
	k = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	if l != 0 {
		goto j
	}
k:
	E = k + 4
	if uint32(E) < uint32(D) {
		k = E
		goto i
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = N
c:
	m.StepsLeft = a - 1
	Fn1062(m, r)
	b = m.M
	a = m.StepsLeft
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u == 0 {
		goto a
	}
	o = d
	g = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = F
	v = 4
	w = g + v
	if uint32(w) < uint32(c+u<<2) {
		o = o + v
		g = w
		goto m
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = y
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	if i != 0 {
		goto o
	}
p:
	z = h + 4
	if uint32(z) < uint32(y+x<<2) {
		h = z
		goto n
	}
	goto a
l:
	m.StepsLeft = a
	return 0
o:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i)+28)))
	if G&1 != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn1062(m, i)
	b = m.M
	a = m.StepsLeft
	goto p
q:
	H = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn1062(m, H)
	b = m.M
	a = m.StepsLeft
	goto r
f:
	m.StepsLeft = a
	return 0
h:
	r = q
	goto c
j:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l)+28)))
	if K&1 != 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn1062(m, l)
	b = m.M
	a = m.StepsLeft
	goto k
s:
	L = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	Fn1062(m, L)
	b = m.M
	a = m.StepsLeft
	goto t
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, d, A, B, C, r, D, E, F, e, G, H, I, J, K int32
	var s, L, N, f, t, u, g, O, P, Q, R, v, S, i, T, U int32
	var V, h, W, X, j, k, l, n, Y, Z, aa int32
	var o, w, ab, ac, p, x, q, y int64
	_, _, _ = E, H, Y
	z = m.G0
	b = z - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto c
	}
d:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = o & -4294967296
	if w == -498216206336 {
		goto e
	}
	if o&-17179869184 == -532575944704 {
		goto f
	}
	m.StepsLeft = c - 1
	N = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	f = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if f == 0 {
		goto h
	}
	g = b + 24
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 25358736 {
		goto i
	}
	v = 0
	m.StepsLeft = c - 1
	S = Fn1138(m, l0, g, b+8)
	a = m.M
	c = m.StepsLeft
	if S == v {
		h = v
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = ac
j:
	x = 0
	if p == x {
		goto k
	}
	i = 0
	q = p - 1
	m.StepsLeft = c - 1
	T = Fn1160(m, l0, g, q, l2)
	a = m.M
	c = m.StepsLeft
	if T == i {
		h = i
		goto a
	}
	m.StepsLeft = c - 1
	U = Fn1164(m, l0, g, q)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		h = i
		goto a
	}
	y = q
l:
	m.StepsLeft = c - 1
	V = Fn1146(m, l0, g, y)
	a = m.M
	c = m.StepsLeft
	h = V
a:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = h
	k = X
	l = W
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n != 0 {
		goto m
	}
n:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
c:
	A = 8506399
	B = 8466454
	C = b + 28
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(D) <= uint32(r) {
		goto o
	}
p:
	E = 4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = F + r*40
	G = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(A))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(B))
	H = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(C))
	I = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(I))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(G))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	K = J + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(K))
	goto d
o:
	m.StepsLeft = c - 1
	Fn5250(m, d)
	a = m.M
	c = m.StepsLeft
	goto p
e:
	f = base.I32_wrap_i64(o)
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if w == -532575944704 {
		goto q
	}
	s = 8529440
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	j = 0
	k = L
	l = l0 + 12
	goto b
q:
	s = 8480040
	goto r
h:
	j = 0
	k = u
	l = t
	goto b
i:
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(R-4))))
	p = ab
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	y = x
	goto l
m:
	Y = 8
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	aa = Z - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(aa))
	goto n
}
func Fn1221(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, u, k, v, l, n, w, g, o, p, x, h, y, z int32
	var i, A, q, f, j int64
	var B, d, r, e float64
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int64)(unsafe.Add(a, uint32(t-8)))
	if i&-4294967296 != -493921239040 {
		goto f
	}
	q = i
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 20
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	k = 10
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		g = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l)))
	j = f & -4294967296
	if j == -523986010112 {
		g = k
		goto a
	}
	if j == -541165879296 {
		e = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto b
	}
	if uint64(f) < 18446743528248705024 {
		goto h
	}
	if j != -489626271744 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if n&2048 == 0 {
		goto c
	}
	e = base.F64_convert_i32_u(int32(uint32(n) >> 16))
b:
	if base.F64_lt(e, float64(2)) != 0 {
		goto d
	}
	if base.F64_gt(e, float64(36)) == 0 {
		goto i
	}
d:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 112, 0, 1)
	a = m.M
	c = m.StepsLeft
j:
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 32
	m.StepsLeft = c
	return h
f:
	A = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)+16)))
	q = A
	goto g
a:
	o = 0
	m.StepsLeft = c - 1
	p = Fn5390(m, l0, b+28, g)
	a = m.M
	c = m.StepsLeft
	if p == o {
		h = o
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(x-16))) = base.I64_extend_i32_u(p) | -489626271744
	h = 1
	goto e
i:
	g = base.I32_trunc_sat_f64_u(e)
	goto a
h:
	d = base.F64_reinterpret_i64(f)
k:
	if base.F64_eq(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(d, d) != 0 {
		goto l
	}
	r = float64(0)
m:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		e = r
		goto b
	}
	e = base.F64_add(base.F64_trunc(d), float64(0))
	goto b
c:
	m.StepsLeft = c - 1
	w = Fn1672(m, l0, l, b+8)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto j
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+8))
	d = B
	goto k
l:
	r = d
	goto m
}
func Fn1444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, j, y, z, k, A, B, l, C, n, D, E, F, o, d int32
	var c, G, H, I, p, g, e, q, r, s, h, i, J, t, K, L int32
	var N, u, v, O, w, P int32
	f = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if x != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j&1024 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o&64 != 0 {
		goto c
	}
	d = F
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&1024 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(K) < uint32(l3+c) {
		goto f
	}
	u = c
g:
	v = l3 << 1
	if v != 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P + l3
j:
	m.StepsLeft = b
	return 1
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(z) < uint32(k+l3) {
		goto k
	}
	l = k
l:
	if l3 != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + l3
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b - 1
	A = Fn1105(m, f, l3)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		l = B
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j&64 != 0 {
		goto o
	}
	n = y
p:
	base.MemoryCopy(m, C+l, n+l2, l3)
	goto n
o:
	n = l1 + 8
	goto p
c:
	d = l1 + 8
	goto d
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G-c) < uint32(l3) {
		goto r
	}
	p = c
s:
	g = p + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if uint32(g) < uint32(c) {
		goto q
	}
	if d != 0 {
		goto t
	}
	e = 1
u:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto v
	}
	r = 2
w:
	s = c<<1 + r
	if uint32(l3) <= 15 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn316(m, e, l3, s, g-c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
r:
	m.StepsLeft = b - 1
	H = Fn1106(m, f, l3)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		p = I
		goto s
	}
	m.StepsLeft = b
	return 0
t:
	e = d + l2
	goto u
v:
	r = q
	goto w
x:
	if l3 == 0 {
		goto y
	}
	h = s
	i = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	t = i + 1
	if uint32(t) < uint32(e+l3) {
		h = h + 2
		i = t
		goto z
	}
	goto j
y:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	L = Fn1106(m, f, l3)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		u = N
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = 1
	base.MemoryCopy(m, O+u<<(uint(w)%32), d+l2<<(uint(w)%32), v)
	goto i
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, o, b, g, p, h, i, q, j, r, s, k, t, u, l, v int32
	var w, x, y, z, n, A, B, C, e, D, E, d, F, G, H, I int32
	var J, K int32
	var L, N int64
	_ = E
	f = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	g = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	i = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	s = *(*int32)(unsafe.Add(a, uint32(r)+1848))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	k = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	u = *(*int32)(unsafe.Add(a, uint32(t)+1812))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	l = b + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	m.StepsLeft = c - 1
	v = Fn6978(m, l0, l2, b - -64, b+28, b+40)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if v == f {
		d = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
		y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l | 4
		N = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
		*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
		z = 119
		*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(z)
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
		n = b + 16
		m.StepsLeft = c - 1
		A = Fn7000(m, l0, l2, n, b+72, b+52)
		a = m.M
		c = m.StepsLeft
		B = *(*int32)(unsafe.Add(a, uint32(b)+60))
		C = *(*int32)(unsafe.Add(a, uint32(b)+64))
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		e = 0
		if A == e {
			d = e
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(b)+52))
			if D == 0 {
				d = 1
			} else {
				m.StepsLeft = c - 1
				E = Fn1070(m, b+52, l0, l2, n)
				a = m.M
				c = m.StepsLeft
				d = e
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = b + 96
	m.StepsLeft = c
	return d
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z int32
	var A, e, B, C, f, D, E, g, F int64
	_, _, _, _ = l, p, s, v
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if i == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		B = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == B {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = d - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, l2)
	a = m.M
	d = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = d - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+28, l2)
	a = m.M
	d = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = d - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	d = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = d - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	C = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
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
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		D = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == D {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	E = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if z == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+24))
		F = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if g == F {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, h, p, i, z, g, f, A, j, q, r, d, B int32
	var C int32
	var k, s, e, l, n, t int64
	var D, E, o, u, v float64
	w = m.G0
	c = w - 16
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	s = k & -4294967296
	if s == -498216206336 {
		goto d
	}
	l = k
	n = s
e:
	t = base.I64_rotl(n+532575944704, int64(31))
	if 5 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 3:
		goto b
	case 4:
		goto h
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	d = 1
a:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	m.G0 = c + 16
	m.StepsLeft = b
	return d
i:
	if uint64(e) < 18446743528248705024 {
		goto j
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(e))
k:
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	d = 1
	goto a
d:
	m.StepsLeft = b - 1
	y = Fn6869(m, l0, 4, c+8)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto l
	}
	e = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(e) < 18446743536838639616 {
		goto i
	}
	l = e
	n = e & -4294967296
	goto e
l:
	d = 0
	goto a
b:
	if n == -493921239040 {
		goto m
	}
	r = 635
n:
	m.StepsLeft = b - 1
	Fn11038(m, l0, r, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	d = 1
	goto a
g:
	if base.I32_wrap_i64(l) != 0 {
		goto o
	}
	u = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	d = 1
	goto a
h:
	h = base.I32_wrap_i64(l)
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p&16 == 0 {
		goto q
	}
	g = h
	f = p
r:
	if f&2048 != 0 {
		o = base.F64_convert_i32_u(int32(uint32(f) >> 16))
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f&64 != 0 {
		goto s
	}
	j = A
t:
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f&1024 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	E = Fn1803(m, j, q)
	a = m.M
	b = m.StepsLeft
	o = E
c:
	*(*float64)(unsafe.Add(a, uint32(l2))) = o
	d = 1
	goto a
q:
	m.StepsLeft = b - 1
	i = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		g = i
		f = z
		goto r
	}
	d = 0
	goto a
s:
	j = g + 8
	goto t
u:
	m.StepsLeft = b - 1
	D = Fn1801(m, j, q)
	a = m.M
	b = m.StepsLeft
	o = D
	goto c
o:
	u = float64(1)
	goto p
m:
	r = 693
	goto n
j:
	v = base.F64_reinterpret_i64(e)
	goto k
}
func Fn1822(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, r, s, t, g, h, u, v, i, w, j, x, l, y, z, A int32
	var B, C, k, n, o, D, b, E, p, F, G, H, q, I, c, J int32
	var K, L, e int32
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	g = l1
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if u&16 == 0 {
		e = f
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v&8 != 0 {
		e = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if j == 0 {
		k = i
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if x == 0 {
		k = i
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if l == 0 {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	m.StepsLeft = d - 1
	A = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, z, t|4, g)
	a = m.M
	d = m.StepsLeft
	if A != 0 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = C
c:
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if n != 0 {
		g = n
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	b = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == 25377512 {
		c = 1348
		goto a
	}
	if b == 25358736 {
		goto f
	}
	if base.B2i32(b == 25515568)|base.B2i32(b == 25515592) != 0 {
		c = 1336
		goto a
	}
	if b == 25380952 {
		goto g
	}
	if b == 25377272 {
		goto h
	}
	if b == 25358648 {
		goto i
	}
	if b == 25361976 {
		goto j
	}
	if b == 25457472 {
		goto k
	}
	if base.B2i32(b == 25454128)|base.B2i32(b == 25454104) != 0 {
		c = 1312
		goto a
	}
	if base.B2i32(uint32(b) < 25511696)|base.B2i32(25512032 <= uint32(b)) == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if E&48 == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if I != 0 {
		c = 1336
		goto a
	}
d:
	c = 1348
a:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	L = *(*int32)(unsafe.Add(a, uint32(K+c)))
	e = L
b:
	m.StepsLeft = d
	return e
f:
	c = 1316
	goto a
g:
	c = 1356
	goto a
h:
	c = 1344
	goto a
i:
	c = 1324
	goto a
j:
	c = 1328
	goto a
k:
	c = 1352
	goto a
l:
	c = 1332
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+132))
	m.StepsLeft = d - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, p, l1)
	a = m.M
	d = m.StepsLeft
	if H == 0 {
		goto d
	}
	c = 1336
	goto a
}
func Fn1891(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, l, F, n, d, P, G, Q, R, g, c, h, o, S, p int32
	var q, T, U, V, W, X, Y, Z, aa, i, r, ab, j, s, H, t int32
	var u, I, J, v, ac, w, x, ad, ae, af, ag, ah, ai, aj, ak, k int32
	var y, al, z, A, am, B, C, K, L, N, an, O, D, E int32
	var ao, ap int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == l0+16 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto k
	}
	if uint32(f) <= 134217727 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 != 0 {
		goto m
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+74)) = uint8(R)
	m.StepsLeft = b
	return 0
a:
	c = g << 3
	m.StepsLeft = b - 1
	h = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if l0+16 == e {
		goto n
	}
	if h == 0 {
		goto o
	}
	z = h
	A = e
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		goto q
	}
	B = A
	C = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(C))) = ap
	K = 8
	L = B + K
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L) < uint32(N+an<<3) {
		B = L
		C = C + K
		goto r
	}
	O = N
s:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	D = z
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	E = 1
g:
	m.StepsLeft = b
	return E
j:
	g = 32
	goto a
k:
	g = 1
	goto a
l:
	l = 1
	F = f << 4
	g = f<<(uint(l)%32) | base.B2i32(7 < uint32(l<<(uint(0-base.I32_clz(F-l))%32)-F))
	goto a
m:
	d = n & -2
	if d != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return 0
t:
	P = *(*int32)(unsafe.Add(a, uint32(d)+160))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = P + G
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = Q - G
	goto u
n:
	if h == 0 {
		goto v
	}
	j = h
	s = e
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		D = j
		goto f
	}
	t = s
	u = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(u))) = ao
	I = 8
	J = t + I
	if uint32(J) < uint32(s+H<<3) {
		t = J
		u = u + I
		goto x
	}
	D = j
	goto f
v:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 == 0 {
		goto y
	}
	p = 0
	q = o & -2
	T = *(*int32)(unsafe.Add(a, uint32(q)+112))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+968))
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, T+832)
	a = m.M
	b = m.StepsLeft
	switch p {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(S)
	m.StepsLeft = b
	return 0
C:
	if r == 0 {
		E = p
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = r
	s = ab
	goto w
h:
	goto C
b:
	r = 0
	goto h
c:
	if i != 0 {
		r = i
		goto h
	}
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, q)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	m.StepsLeft = b - 1
	aa = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto c
B:
	m.StepsLeft = b - 1
	Z = Fn1064(m, p, c)
	a = m.M
	b = m.StepsLeft
	i = Z
	goto c
A:
	m.StepsLeft = b - 1
	Y = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	i = Y
	goto c
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 == 0 {
		goto D
	}
	w = 0
	x = v & -2
	ad = *(*int32)(unsafe.Add(a, uint32(x)+112))
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae+172)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+968))
	if ah != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, ad+832)
	a = m.M
	b = m.StepsLeft
	switch w {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(ac)
	m.StepsLeft = b
	return 0
H:
	if y == 0 {
		E = w
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y
	A = al
	goto p
i:
	goto H
d:
	y = 0
	goto i
e:
	if k != 0 {
		y = k
		goto i
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, x)
	a = m.M
	b = m.StepsLeft
	goto d
E:
	m.StepsLeft = b - 1
	ak = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	k = ak
	goto e
G:
	m.StepsLeft = b - 1
	aj = Fn1064(m, w, c)
	a = m.M
	b = m.StepsLeft
	k = aj
	goto e
F:
	m.StepsLeft = b - 1
	ai = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	k = ai
	goto e
q:
	O = A
	goto s
}
func Fn2024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, am, an, j, ao, c, k, ap, s, G, aq, H, I, ar, t int32
	var as, l, J, u, K, L, at, au, N, av, aw, ax, ay, e, az, v int32
	var O, P, aA, Q, aB, w, R, S, aC, aD, T, U, aE, q, x, V int32
	var aF, y, aG, f, aH, n, aI, d, o, aJ, z, W, aK, X, Y, aL int32
	var A, aM, p, Z, B, aa, ab, aN, aO, ac, aP, aQ, aR, aS, g, aT int32
	var C, ad, ae, aU, af, aV, D, ag, ah, aW, aX, ai, aj, aY, r, E int32
	var ak, aZ, F, a0, h, a1 int32
	i = l1
	if 1048576 <= uint32(i-65536) {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1312)))
	if aI != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	h = a0
e:
	if h == 0 {
		goto k
	}
	a1 = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(a1))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = int32(uint32(i)>>10) + 55232 | i<<16&67043328 | -603979776
	m.StepsLeft = b
	return h
i:
	if uint32(i&65535) <= 255 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1312)))
	if ao != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	f = aG
f:
	if f == 0 {
		goto n
	}
	aH = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aH))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	m.StepsLeft = b
	return f
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9])))
	an = *(*int32)(unsafe.Add(a, uint32(am+i&255<<2)+uint32(_consts[10])))
	m.StepsLeft = b
	return an
m:
	c = j + 1448
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	G = s + 24
	if uint32(G) <= uint32(ap) {
		goto o
	}
	t = 2
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	J = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if J == 99 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aw+832, J)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(as+ax))))
	if ay != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	O = v + 8
	P = v + 24
	if uint32(P) <= uint32(az) {
		goto q
	}
	m.StepsLeft = b - 1
	aB = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if aB != 99 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	R = w + 8
	S = w + 24
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aC) < uint32(S) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = t | c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	if T != 200 {
		q = R
		goto b
	}
	U = R
r:
	x = e
	V = U
s:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = c
	y = V
g:
	f = y
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(s))) = c | 2
	aq = *(*int32)(unsafe.Add(a, uint32(j)+1464))
	H = aq + 1
	*(*int32)(unsafe.Add(a, uint32(j)+1464)) = H
	I = s + 8
	if H != 200 {
		f = I
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1456)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = c
	f = I
	goto f
b:
	y = q
	goto g
p:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	K = u + 8
	L = u + 24
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(at) < uint32(L) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	*(*int32)(unsafe.Add(a, uint32(u))) = t | c
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = au + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	if N != 200 {
		q = K
		goto b
	}
	x = l
	V = K
	goto s
t:
	y = 0
	goto g
a:
	m.StepsLeft = b - 1
	aE = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	q = aE
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(v))) = t | c
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	if Q == 200 {
		U = O
		goto r
	}
	q = O
	goto b
n:
	m.StepsLeft = b
	return 0
j:
	d = n + 1448
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	W = z + 24
	if uint32(W) <= uint32(aJ) {
		goto u
	}
	A = 2
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Z = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if Z == 99 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aP != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aQ+832, Z)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aR))))
	if aS != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = C + 8
	ae = C + 24
	if uint32(ae) <= uint32(aT) {
		goto w
	}
	m.StepsLeft = b - 1
	aV = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if aV != 99 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = D + 8
	ah = D + 24
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aW) < uint32(ah) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	*(*int32)(unsafe.Add(a, uint32(D))) = A | d
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	if ai != 200 {
		r = ag
		goto d
	}
	aj = ag
x:
	E = g
	ak = aj
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = d
	F = ak
h:
	h = F
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	*(*int32)(unsafe.Add(a, uint32(z))) = d | 2
	aK = *(*int32)(unsafe.Add(a, uint32(n)+1464))
	X = aK + 1
	*(*int32)(unsafe.Add(a, uint32(n)+1464)) = X
	Y = z + 8
	if X != 200 {
		h = Y
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1456)) = aL
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = d
	h = Y
	goto e
d:
	F = r
	goto h
v:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = B + 8
	ab = B + 24
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(aN) < uint32(ab) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	*(*int32)(unsafe.Add(a, uint32(B))) = A | d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	if ac != 200 {
		r = aa
		goto d
	}
	E = p
	ak = aa
	goto y
z:
	F = 0
	goto h
c:
	m.StepsLeft = b - 1
	aY = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	r = aY
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*int32)(unsafe.Add(a, uint32(C))) = A | d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = aU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	if af == 200 {
		aj = ad
		goto x
	}
	r = ad
	goto d
k:
	m.StepsLeft = b
	return 0
}
func Fn2083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z int32
	var A, e, B, C, f, D, E, g, F int64
	_, _, _, _ = l, t, w, z
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if i == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		B = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == B {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = d - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if o == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		D = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == D {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	E = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if q == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+24))
		F = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if g == F {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = d - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+48, l2)
	a = m.M
	d = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = d - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+52, l2)
	a = m.M
	d = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = d - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+56, l2)
	a = m.M
	d = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn2134(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, d, aQ, F, aR, aS, aT, G, H, I, s, c, t, o, aU, J int32
	var K, aV, i, p, L, aW, aX, u, aY, v, w, j, aZ, x, k, a0 int32
	var y, N, a1, O, P, a2, a3, Q, a4, a5, a6, h, a7, l, a8, b int32
	var a9, ba, R, z, bb, bc, bd, S, be, bf, A, bg, T, U, V, W int32
	var bh, bi, B, bj, X, Y, Z, aa, bk, bl, C, bm, ab, ac, ad, D int32
	var bn, ae, af, ag, ah, bo, bp, q, bq, ai, aj, ak, br, al, am, an int32
	var ao, bs, bt, E, bu, ap, aq, ar, r, bv, as, at, au, bw, av, aw int32
	var ax, ay, bx, by, n, bz, az, aA, aB, bA, aC, aD, aE, bB, aF, aG int32
	var aH, aI, bC, bD, g, aJ, bE, bF, bG, aK, aL, bH, bI, aM, bJ, bK int32
	var aN, aO, aP, bL, bM int32
	f = m.G0
	d = f + -64
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -48
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	H = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if I == 0 {
		goto h
	}
	s = l0 + 48
	c = 0
	t = 1
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aU&16 != 0 {
		i = o
		p = c
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(c) < uint32(K) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = aV
	p = c - K
e:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L&16 == 0 {
		goto k
	}
	u = L
l:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if u&64 != 0 {
		goto m
	}
	v = aY
n:
	if u&1024 == 0 {
		goto o
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
	Q = a3
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(aT+Q<<2)+uint32(_consts[10])))
	l = a4
c:
	if l == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(l) | -489626271744
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f + -36
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8
	if 0 <= c {
		goto q
	}
	b = f + -10
	if uint32(c) <= 999999 {
		goto r
	}
	if uint32(c) <= 99999999 {
		goto s
	}
	E = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto t
	}
	n = 1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(n)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bz)
	az = c - E*100000000
	aA = 1000000
	aB = base.I32_div_u_s(az, aA)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<(uint(n)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bA)
	aC = az - aB*aA
	aD = 10000
	aE = base.I32_div_u_s(aC, aD)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<(uint(n)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bB)
	aF = aC - aE*aD
	aG = 65535
	aH = 100
	aI = base.I32_div_u_s(aF&aG, aH)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<(uint(n)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32((aF-aI*aH)&aG<<(uint(n)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bD)
	g = f + 0
a:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	m.StepsLeft = e - 1
	aJ = Fn6707(m, l0, b, g-b, f+-24)
	a = m.M
	e = m.StepsLeft
	if aJ == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aJ
v:
	m.StepsLeft = e - 1
	bE = Fn6838(m, l0, l1, f+-28, f+-56, 15)
	a = m.M
	e = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bE == 0 {
		goto d
	}
	aK = 1
	aL = c + aK
	if I == aL {
		aM = aK
		goto f
	}
	c = aL
	t = t + 2
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	m.G0 = d - -64
	m.StepsLeft = e
	return aN
h:
	aN = 1
	aO = G
	aP = H
	goto g
f:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = aM
	aO = bK
	aP = bJ
	goto g
d:
	aM = 0
	goto f
u:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	goto d
j:
	i = J
	p = c
	goto e
k:
	m.StepsLeft = e - 1
	aW = Fn5955(m, i, l0)
	a = m.M
	e = m.StepsLeft
	if aW != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(i)))
		u = aX
		goto l
	}
	l = 0
	goto c
m:
	v = i + 8
	goto n
b:
	if h == 0 {
		goto w
	}
	a7 = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(a7))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	l = h
	goto c
x:
	m.StepsLeft = e - 1
	a6 = Fn3396(m, l0, 44)
	a = m.M
	e = m.StepsLeft
	h = a6
	goto b
y:
	m.StepsLeft = e - 1
	a5 = Fn3395(m, l0, 2, 44, 16, x)
	a = m.M
	e = m.StepsLeft
	h = a5
	goto b
o:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+p<<1))))
	if uint32(w) < 256 {
		Q = w
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1312)))
	if aZ == 0 {
		goto x
	}
	x = j + 1448
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	N = y + 24
	if uint32(a0) < uint32(N) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(y))) = x | 2
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+1464))
	O = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(j)+1464)) = O
	P = y + 8
	if O != 200 {
		h = P
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1456)) = a2
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = x
	h = P
	goto b
w:
	l = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	goto v
r:
	if uint32(c) <= 9999 {
		goto z
	}
	A = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto A
	}
	B = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(B)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bj)
	X = c - A*10000
	Y = 65535
	Z = 100
	aa = base.I32_div_u_s(X&Y, Z)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<(uint(B)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32((X-aa*Z)&Y<<(uint(B)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bl)
	g = f + -4
	goto a
z:
	if uint32(c) <= 99 {
		goto B
	}
	R = c & 65535
	z = base.I32_div_u_s(R, int32(100))
	if uint32(c) <= 999 {
		goto C
	}
	S = 1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(S)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(be)
	bf = int32(*(*uint16)(unsafe.Add(a, uint32((c-z*100)&65535<<(uint(S)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bf)
	g = f + -6
	goto a
B:
	if !(uint32(c) <= 9) {
		ba = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[12]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ba)
		g = f + -8
		goto a
	}
	a9 = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a9)
	g = f + -9
	goto a
C:
	bb = z | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bb)
	bc = base.I32_rem_u_s(R, int32(100))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bd)
	g = f + -7
	goto a
A:
	bg = A | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bg)
	T = base.I32_rem_u_s(c, int32(10000))
	U = 100
	V = base.I32_div_u_s(T, U)
	W = 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(W)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bh)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32((T-V*U)&65535<<(uint(W)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bi)
	g = f + -5
	goto a
s:
	C = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		q = 1
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(q)%32))+uint32(_consts[12]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bq)
		ai = c - C*1000000
		aj = 10000
		ak = base.I32_div_u_s(ai, aj)
		br = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(q)%32))+uint32(_consts[12]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(br)
		al = ai - ak*aj
		am = 65535
		an = 100
		ao = base.I32_div_u_s(al&am, an)
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(q)%32))+uint32(_consts[12]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bs)
		bt = int32(*(*uint16)(unsafe.Add(a, uint32((al-ao*an)&am<<(uint(q)%32))+uint32(_consts[12]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bt)
		g = f + -2
		goto a
	}
	bm = C + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bm)
	ab = base.I32_rem_u_s(c, int32(1000000))
	ac = 10000
	ad = base.I32_div_u_s(ab, ac)
	D = 1
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(D)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bn)
	ae = ab - ad*ac
	af = 65535
	ag = 100
	ah = base.I32_div_u_s(ae&af, ag)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<(uint(D)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32((ae-ah*ag)&af<<(uint(D)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bp)
	g = f + -3
	goto a
t:
	bu = E | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bu)
	ap = base.I32_rem_u_s(c, int32(100000000))
	aq = 1000000
	ar = base.I32_div_u_s(ap, aq)
	r = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<(uint(r)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bv)
	as = ap - ar*aq
	at = 10000
	au = base.I32_div_u_s(as, at)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(au<<(uint(r)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bw)
	av = as - au*at
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(av&aw, ax)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(r)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32((av-ay*ax)&aw<<(uint(r)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(by)
	g = f + -1
	goto a
}
func Fn2167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, n, x, y, z, A, L, f, g, h, B, o, e, N, C, O int32
	var P, c, d, i, D, p, Q, q, R, E, S, T, U, V, W, X int32
	var Y, j, r, Z, F, s, aa, G, H, k, I, t, ab, u, ac, ad int32
	var ae, af, ag, ah, ai, aj, l, v, J, K int32
	if l1 != 1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == l0+16 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto m
	}
	if 536870911 < uint32(g) {
		goto a
	}
	h = 1
	B = g << 2
	c = g<<(uint(h)%32) | base.B2i32(uint32(h) < uint32(h<<(uint(0-base.I32_clz(B-h))%32)-B))
	d = f
b:
	if l0+16 == d {
		goto n
	}
	H = 1
	k = c << (uint(H) % 32)
	m.StepsLeft = b - 1
	I = Fn1064(m, d, k)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		J = I
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t&1 == 0 {
		goto o
	}
	u = t & -2
	ac = *(*int32)(unsafe.Add(a, uint32(u)+112))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+968))
	if ag != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ac+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 != 0 {
		goto s
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+74)) = uint8(P)
	m.StepsLeft = b
	return 0
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = w + l1
	if base.B2i32(uint32(n) < uint32(w))|base.B2i32(536870911 < uint32(n)) != 0 {
		goto a
	}
	x = 0
	y = 1
	z = (x - base.I32_clz(n<<(uint(y)%32)-y)) & 31
	if z == x {
		goto a
	}
	A = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = int32(uint32(A<<(uint(z)%32)) >> (uint(A) % 32))
	d = L
	goto b
l:
	c = 64
	d = f
	goto b
m:
	c = 1
	d = f
	goto b
s:
	e = o & -2
	if e != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return 0
t:
	N = *(*int32)(unsafe.Add(a, uint32(e)+160))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = N + C
	m.StepsLeft = b - 1
	Fn1069(m, e, 129, 0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = O - C
	goto u
h:
	m.StepsLeft = b
	return K
n:
	i = c << 1
	m.StepsLeft = b - 1
	D = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto v
	}
	F = d
	s = D
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = aa << 1
	if G != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	m.StepsLeft = b
	return 1
v:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 == 0 {
		goto z
	}
	q = p & -2
	R = *(*int32)(unsafe.Add(a, uint32(q)+112))
	E = 0
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+112))
	V = *(*int32)(unsafe.Add(a, uint32(U)+968))
	if V != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, R+832)
	a = m.M
	b = m.StepsLeft
	switch E {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(Q)
	m.StepsLeft = b
	return 0
D:
	if r == 0 {
		K = 0
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = Z
	s = r
	goto w
i:
	goto D
d:
	r = 0
	goto i
e:
	if j != 0 {
		r = j
		goto i
	}
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, q)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	m.StepsLeft = b - 1
	Y = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	j = Y
	goto e
C:
	m.StepsLeft = b - 1
	X = Fn1064(m, E, i)
	a = m.M
	b = m.StepsLeft
	j = X
	goto e
B:
	m.StepsLeft = b - 1
	W = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	j = W
	goto e
x:
	base.MemoryCopy(m, s, F, G)
	goto y
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = H
	goto h
o:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(ab)
	m.StepsLeft = b
	return 0
E:
	if v != 0 {
		J = v
		goto g
	}
	m.StepsLeft = b
	return 0
j:
	goto E
c:
	v = 0
	goto j
f:
	if l != 0 {
		v = l
		goto j
	}
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	m.StepsLeft = b - 1
	aj = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	l = aj
	goto f
r:
	m.StepsLeft = b - 1
	ai = Fn1064(m, d, k)
	a = m.M
	b = m.StepsLeft
	l = ai
	goto f
q:
	m.StepsLeft = b - 1
	ah = Fn1063(m, k, 1)
	a = m.M
	b = m.StepsLeft
	l = ah
	goto f
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, c, d, at, e, k, H, N, l, g, O, n, o, P, au int32
	var Q, R, S, p, q, T, av, U, V, r, aw, ax, W, X, s, ay int32
	var az, aA, Y, Z, aB, aC, f, t, I, aa, u, h, ab, v, w, ac int32
	var aD, ad, ae, af, x, y, ag, aE, ah, ai, z, aF, aG, aj, ak, al int32
	var aH, am, an, ao, ap, J, i, K, A, aI, B, aq, aJ, aK, L, aL int32
	var ar, aM, aN, as, aO, C, aP, aQ, D, aR, aS, E, aT, aU, F, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3 int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = l1 - j
	c = base.I32_div_s(G, int32(9))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == d {
		goto g
	}
	if d == 0 {
		goto h
	}
	Y = 9
	Z = j + d*Y
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z-Y))))
	aZ = *(*int64)(unsafe.Add(a, uint32(Z-8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == d {
		goto i
	}
	aj = j
	ak = d
j:
	al = ak*9 + aj
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(al)+1)) = aZ
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = 1
	an = aH + am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	ao = d - am
	if uint32(c) < uint32(ao) {
		goto k
	}
	L = an
l:
	if uint32(L) <= uint32(c) {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = aL + G
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+1))
	*(*int64)(unsafe.Add(a, uint32(ar)+1)) = a3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aM)
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + G
o:
	aU = m.G0
	F = aU - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	m.StepsLeft = b - 1
	aV = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aV
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aS = m.G0
	E = aS - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E))) = i - 1
	m.StepsLeft = b - 1
	aT = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aT
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aQ = m.G0
	D = aQ - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	m.StepsLeft = b - 1
	aR = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aR
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = 0
	aO = m.G0
	C = aO - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C))) = as
	m.StepsLeft = b - 1
	aP = Fn10873(m, 8584077, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at == c {
		goto q
	}
	W = j
	X = c
r:
	s = W + X*9
	*(*int64)(unsafe.Add(a, uint32(s)+1)) = 0
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ay)
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+1))
	*(*int64)(unsafe.Add(a, uint32(s)+1)) = aY
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA + 1
	goto n
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == l0+12 {
		l = 3
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		l = 1
		goto c
	}
	if 119304647 < uint32(k) {
		goto s
	}
	H = 1
	N = k * 18
	l = k<<(uint(H)%32) | base.B2i32(8 < uint32(H<<(uint(0-base.I32_clz(N-H))%32)-N))
c:
	m.StepsLeft = b - 1
	g = Fn1061(m, l*9)
	a = m.M
	b = m.StepsLeft
	if l0+12 == e {
		goto t
	}
	if g == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	r = 1
a:
	if r == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = ax
	X = aw
	goto r
s:
	r = 0
	goto a
t:
	if g == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		goto d
	}
	n = g
	o = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	aW = *(*int64)(unsafe.Add(a, uint32(o+P)))
	*(*int64)(unsafe.Add(a, uint32(n+P))) = aW
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(au)
	Q = 9
	R = o + Q
	if uint32(R) < uint32(e+O*9) {
		n = n + Q
		o = R
		goto z
	}
	goto d
y:
	r = 0
	goto a
u:
	r = 0
	goto a
v:
	p = e
	q = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	aX = *(*int64)(unsafe.Add(a, uint32(p+T)))
	*(*int64)(unsafe.Add(a, uint32(q+T))) = aX
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(av)
	U = 9
	V = p + U
	if uint32(V) < uint32(e+S*9) {
		p = V
		q = q + U
		goto A
	}
	goto w
x:
	m.StepsLeft = b
	return 0
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == l0+12 {
		u = 3
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		u = 1
		goto e
	}
	if 119304647 < uint32(t) {
		goto B
	}
	I = 1
	aa = t * 18
	u = t<<(uint(I)%32) | base.B2i32(8 < uint32(I<<(uint(0-base.I32_clz(aa-I))%32)-aa))
e:
	m.StepsLeft = b - 1
	h = Fn1061(m, u*9)
	a = m.M
	b = m.StepsLeft
	if l0+12 == f {
		goto C
	}
	if h == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	z = 1
b:
	if z == 0 {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = aF
	ak = aG
	goto j
B:
	z = 0
	goto b
C:
	if h == 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ab == 0 {
		goto f
	}
	v = h
	w = f
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	a0 = *(*int64)(unsafe.Add(a, uint32(w+ac)))
	*(*int64)(unsafe.Add(a, uint32(v+ac))) = a0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aD)
	ad = 9
	ae = w + ad
	if uint32(ae) < uint32(f+ab*9) {
		v = v + ad
		w = ae
		goto I
	}
	goto f
H:
	z = 0
	goto b
D:
	z = 0
	goto b
E:
	x = f
	y = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	a1 = *(*int64)(unsafe.Add(a, uint32(x+ag)))
	*(*int64)(unsafe.Add(a, uint32(y+ag))) = a1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aE)
	ah = 9
	ai = x + ah
	if uint32(ai) < uint32(f+af*9) {
		x = ai
		y = y + ah
		goto J
	}
	goto F
G:
	m.StepsLeft = b
	return 0
k:
	ap = 9
	J = d*ap - ap
	i = ao
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = i - 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) <= uint32(K) {
		goto p
	}
	if uint32(A) <= uint32(i) {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = aI + J
	a2 = *(*int64)(unsafe.Add(a, uint32(B-8)))
	*(*int64)(unsafe.Add(a, uint32(B+1))) = a2
	aq = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B-aq))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aJ)
	if uint32(c) < uint32(K) {
		J = J - aq
		i = K
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = aK
	goto l
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var I, u, J, v, c, i, j, k, l, d, e, w, x, K, L, t int32
	var N, O, y, P, Q, z, R, S, n, A, B, C, D, f, o, p int32
	var E, q, F, r, s, T, U, G, H, g, h, V, W int32
	if uint32(l0) < uint32(l2) {
		goto c
	}
	I = base.B2i32(l3 == -1)
	u = l0 - l2
	if base.B2i32(I == 0)&base.B2i32(uint32(u) < uint32(l3)) != 0 {
		goto c
	}
	if uint32(l0) < uint32(l4) {
		goto d
	}
	J = base.B2i32(l5 == -1)
	v = l0 - l4
	if base.B2i32(J == 0)&base.B2i32(uint32(v) < uint32(l5)) != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	c = 1
f:
	if l1 != 0 {
		goto g
	}
	i = 1
h:
	if l5 == -1 {
		goto i
	}
	j = l5
j:
	if l3 == -1 {
		goto k
	}
	k = l3
l:
	if j < k {
		goto m
	}
	l = k
n:
	if uint32(l) < 4 {
		goto o
	}
	d = i
	e = c
	w = c
	x = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K != L {
		goto q
	}
	t = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e+t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	if N != O {
		f = t
		goto a
	}
	y = 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	if P != Q {
		goto r
	}
	z = 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+z))))
	if R != S {
		goto s
	}
	n = 4
	A = d + n
	B = e + n
	C = w + n
	D = x - n
	if 3 < uint32(D) {
		d = A
		e = B
		w = C
		x = D
		goto p
	}
	o = A
	p = B
	E = C
t:
	q = l + c
	if q == p {
		g = o
		h = q
		goto b
	}
	F = q - E
	r = o
	s = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if T != U {
		goto v
	}
	G = 1
	H = s + G
	if H != q {
		r = r + G
		s = H
		goto u
	}
	g = o + F
	h = p + F
b:
	if g == i+j {
		goto w
	}
	if k+c == h {
		goto x
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b
	return base.B2i32(V < W)
a:
	g = d + f
	h = e + f
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l1 + l2
	goto f
g:
	i = l1 + l4
	goto h
i:
	j = v
	goto j
k:
	k = u
	goto l
m:
	l = j
	goto n
o:
	o = i
	p = c
	E = c
	goto t
q:
	f = 0
	goto a
r:
	f = 2
	goto a
s:
	f = 3
	goto a
v:
	g = r
	h = s
	goto b
w:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b
	return 1
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aJ, c, aK, s, aL, aM, aN, aO, d, aP, aQ, aR, aS, Y, Z int32
	var H, aT, aU, aV, aW, aX, aa, aY, aZ, a0, a1, a2, a3, a4, a5, z int32
	var a6, a7, I, a8, a9, ba, bb, J, bc, ab, bd, i, be, bf, e, bg int32
	var bh, bi, bj, bk, bl, bm, bn, ac, bo, ad, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, j, A, ae, bB, bC, bD, bE, af, ag, k int32
	var ah, t, ai, u, B, bF, K, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, f, aj, p, ak, bQ, bR, al, L, N, O, am, bS, bT, bU, bV int32
	var bW, an, v, C, bX, P, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var h, ao, D, b8, b9, ap, Q, aq, ar, as, ca, cb, cc, cd, ce, at int32
	var E, w, au, x, F, cf, R, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, g, av, q, aw, cq, cr, ax, S, T, U, ay, cs, ct, cu, cv int32
	var cw, y, cx, cy int32
	var cz, G, az, cA, l, aA, aB, V, cB, n, o, cC, aC, W, aD, aE int64
	var aF, aG, aH, aI, X int64
	r = 0
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	s = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if cz<<32 == -523986010112 {
		goto p
	}
	aO = m.G0
	d = aO - 16
	m.G0 = d
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = G & -4294967296
	if az != -489626271744 {
		goto q
	}
	J = base.I32_wrap_i64(G)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bc&8 != 0 {
		i = J
		goto a
	}
	ab = J
r:
	m.StepsLeft = b - 1
	bd = Fn6706(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	i = bd
a:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	if i == 0 {
		y = r
		goto i
	}
s:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(be)
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	aB = aA & -4294967296
	if aB != -523986010112 {
		goto t
	}
	af = 0
u:
	m.StepsLeft = b - 1
	ag = Fn2281(m, l0, c+28, af)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		y = r
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c))) = -523986010112
	t = 3
	ai = k + 40
	aC = *(*int64)(unsafe.Add(a, uint32(ai)))
	if uint64(aC) < 18446743571198377984 {
		goto e
	}
	u = base.I32_wrap_i64(aC)
	B = u & -1048576
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if bF != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+32))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bG == 0 {
		goto e
	}
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(bH)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bI == 1 {
		goto v
	}
w:
	bN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bN, u, bP)
	a = m.M
	b = m.StepsLeft
e:
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = W
	if uint64(W) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W)&-1048576)))
	if f == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aj != k {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(t) < uint32(p) {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+196))
	al = bR + p
	if uint32(al) < uint32(t) {
		goto j
	}
	L = 4
	N = al
y:
	if uint32(t) < uint32(p) {
		goto z
	}
	O = p
A:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = O
	if uint32(L) < uint32(N) {
		goto B
	}
	am = L
C:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = am - O
D:
	an = k + 24
	aD = *(*int64)(unsafe.Add(a, uint32(an)))
	if uint64(aD) < 18446743571198377984 {
		goto f
	}
	v = base.I32_wrap_i64(aD)
	C = v & -1048576
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if bX != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bY == 0 {
		goto f
	}
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(bZ)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if b0 == 1 {
		goto E
	}
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, b5, v, b7)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(an))) = base.I64_extend_i32_u(ah) | -489626271744
	h = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if h == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if ao != k {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 2 <= uint32(D) {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	ap = b9 + D
	if ap == 0 {
		goto k
	}
	Q = ap
H:
	aq = base.B2i32(D != 0)
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aq
	ar = 2
	if uint32(Q) <= uint32(ar) {
		goto I
	}
	as = Q
J:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = as - aq
K:
	at = k + 32
	aE = -541165879296
	aF = *(*int64)(unsafe.Add(a, uint32(at)))
	if aF&-4294967296 != aE {
		goto L
	}
	aG = aF & 4294967040
M:
	*(*int64)(unsafe.Add(a, uint32(at))) = cC | aG | -541165879296
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = -502511173632
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ag) | aH
	w = 3
	au = E + 40
	aI = *(*int64)(unsafe.Add(a, uint32(au)))
	if uint64(aI) < uint64(aH) {
		goto h
	}
	x = base.I32_wrap_i64(aI)
	F = x & -1048576
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if cf != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if cg == 0 {
		goto h
	}
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(ch)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto h
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if ci == 1 {
		goto N
	}
O:
	cn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, cn, x, cp)
	a = m.M
	b = m.StepsLeft
h:
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(au))) = X
	if uint64(X) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X)&-1048576)))
	if g == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if av != E {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(w) < uint32(q) {
		goto P
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ax = cr + q
	if uint32(ax) < uint32(w) {
		goto l
	}
	S = 4
	T = ax
Q:
	if uint32(w) < uint32(q) {
		goto R
	}
	U = q
S:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = U
	if uint32(S) < uint32(T) {
		goto T
	}
	ay = S
U:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ay - U
V:
	y = 1
i:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	m.G0 = c + 32
	m.StepsLeft = b
	return y
p:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+448))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	goto s
q:
	if az == -498216206336 {
		goto W
	}
	l = G
X:
	Y = 0
	if 18446743528248705024 <= uint64(l) {
		goto Y
	}
	Z = Y
Z:
	switch Z {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	case 4:
		goto ac
	case 6:
		goto ad
	case 8:
		goto ae
	case 13:
		goto af
	case 14:
		goto ag
	case 15:
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	i = 0
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	m.StepsLeft = b - 1
	aQ = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto ai
	}
	cA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	l = cA
	goto X
af:
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	m.StepsLeft = b - 1
	z = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto aj
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a6&8 != 0 {
		I = z
		goto m
	}
	m.StepsLeft = b - 1
	a7 = Fn6706(m, l0, z)
	a = m.M
	b = m.StepsLeft
	I = a7
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	i = I
	goto a
ah:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	b = m.StepsLeft
	i = Y
	goto a
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[7])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+2112))
	i = a4
	goto a
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+1300))
	i = a1
	goto a
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	if base.I32_wrap_i64(l) != 0 {
		goto ak
	}
	aa = 544
al:
	aY = *(*int32)(unsafe.Add(a, uint32(aX+aa)))
	i = aY
	goto a
aa:
	m.StepsLeft = b - 1
	aV = Fn1794(m, l0, base.F64_reinterpret_i64(l))
	a = m.M
	b = m.StepsLeft
	i = aV
	goto a
ab:
	m.StepsLeft = b - 1
	aU = Fn1780(m, l0, base.I32_wrap_i64(l))
	a = m.M
	b = m.StepsLeft
	i = aU
	goto a
ag:
	H = base.I32_wrap_i64(l)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aT&8 == 0 {
		ab = H
		goto r
	}
	i = H
	goto a
Y:
	Z = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto Z
ak:
	aa = 1876
	goto al
aj:
	I = 0
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	y = r
	goto i
t:
	if aB == -489626271744 {
		goto an
	}
	bf = m.G0
	e = bf - 16
	m.G0 = e
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	if V&-4294967296 == -498216206336 {
		goto ao
	}
	n = V
ap:
	o = n & -4294967296
	if o != -541165879296 {
		goto aq
	}
	m.StepsLeft = b - 1
	bk = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	b = m.StepsLeft
	j = bk
b:
	m.G0 = e + 16
	A = j
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	if A == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bB = Fn5556(m, l0, A, c+19)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bB == 0 {
		y = r
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	af = bE
	goto u
an:
	A = base.I32_wrap_i64(aA)
	goto ar
as:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+1300))
	j = bA
	goto b
at:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	j = 0
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bg
	m.StepsLeft = b - 1
	bh = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto at
	}
	cB = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	n = cB
	goto ap
au:
	if uint64(n) <= 18446743528248705023 {
		goto av
	}
	if o <= -493921239041 {
		goto aw
	}
	if o != -493921239040 {
		goto ax
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bp
	m.StepsLeft = b - 1
	bq = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	j = bq
	goto b
aq:
	if o != -489626271744 {
		goto au
	}
	j = base.I32_wrap_i64(n)
	goto b
av:
	m.StepsLeft = b - 1
	bl = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	b = m.StepsLeft
	j = bl
	goto b
n:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[7])))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+2112))
	j = bv
	goto b
aw:
	if o == -532575944704 {
		goto as
	}
	if o != -515396075520 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7])))
	if base.I32_wrap_i64(n) != 0 {
		goto ay
	}
	ac = 544
az:
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ac)))
	j = bo
	goto b
ay:
	ac = 1876
	goto az
ax:
	if o != -485331304448 {
		goto n
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ad)
	a = m.M
	b = m.StepsLeft
	j = ad
	goto b
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+68))
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL+172)))
	if bK != bM {
		goto e
	}
	goto w
aA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto D
j:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bS != 1 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if bT != 0 {
		goto c
	}
	if aj != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bV) < uint32(bW) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	ak = 4
	if uint32(ak) < uint32(p) {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+196))
	L = ak
	N = bQ + p
	goto y
z:
	O = t
	goto A
B:
	am = N
	goto C
aB:
	m.StepsLeft = b - 1
	bU = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto aA
	}
	goto aC
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+68))
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+172)))
	if b2 != b4 {
		goto f
	}
	goto F
aD:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto K
k:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ca != 1 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cb != 0 {
		goto g
	}
	if ao != 0 {
		goto aE
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = k
	cd = *(*int32)(unsafe.Add(a, uint32(h)+172))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(cd) < uint32(ce) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto g
G:
	if D != 2 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	Q = b8 + 2
	goto H
I:
	as = ar
	goto J
aE:
	m.StepsLeft = b - 1
	cc = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto aD
	}
	goto aF
L:
	aG = aE
	goto M
N:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+68))
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl+172)))
	if ck != cm {
		goto h
	}
	goto O
aG:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto V
l:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cs != 1 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if ct != 0 {
		goto d
	}
	if av != 0 {
		goto aH
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = E
	cv = *(*int32)(unsafe.Add(a, uint32(g)+172))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cv) < uint32(cw) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
P:
	aw = 4
	if uint32(aw) < uint32(q) {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+196))
	S = aw
	T = cq + q
	goto Q
R:
	U = w
	goto S
T:
	ay = T
	goto U
aH:
	m.StepsLeft = b - 1
	cu = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto aG
	}
	goto o
	goto o
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, h, i, l, D, E, F, e, q, G, r, H, I, J, K, L int32
	var N, c, n, O, s, P, t, u, Q, R, v, w, S, T, g, d int32
	var U, j, o, V, W, X, Y, x, Z, aa, y, z, ab, ac, ad, ae int32
	var f, A, k int32
	var B, af, p int64
	C = m.G0
	h = C - 16
	m.G0 = h
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(B)
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if D&48 != 0 {
		j = i
		o = l
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 25437567 {
		j = i
		o = l
		goto f
	}
	e = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if G&48 != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if H != 25437567 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+672))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == L {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if N != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	n = c & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != 0 {
		g = c
		goto b
	}
	s = n - -64
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(P)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if Q != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if R == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	S = 0
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(T)>>(uint(w)%32))&v == S {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
b:
	d = g
c:
	if d != 0 {
		goto l
	}
m:
	if d == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	j = d
	o = U
f:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 25457472 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	x = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if j != aa {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	k = 1
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return k
n:
	A = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, A, 1)
	a = m.M
	b = m.StepsLeft
	k = A
	goto e
d:
	y = 0
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743528248705024 <= uint64(p) {
		goto p
	}
	z = y
q:
	switch z {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = e
	goto c
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
l:
	if e != d {
		e = d
		goto g
	}
	goto m
o:
	af = *(*int64)(unsafe.Add(a, uint32(j+32)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = af&1 | -515396075520
	k = 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505574
	m.StepsLeft = b - 1
	Fn11038(m, l0, 584, h, 2)
	a = m.M
	b = m.StepsLeft
	k = y
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = ae
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	z = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto q
}
func Fn2516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, L, c, e, au, o, h, p, av, i, j, aw, v, q, ax, N int32
	var k, O, ay, az, w, aA, aB, P, x, aC, aD, aE, aF, aG, y, Q int32
	var aH, r, d, R, aI, aJ, S, T, z, U, aK, V, s, A, W, B int32
	var C, X, Y, Z, D, aa, ab, E, ac, F, G, H, aL, ad, ae, I int32
	var aM, af, ag, aN, ah, aO, aP, aQ, ai, t, aj, l, f, aR, n, aS int32
	var ak, g, al, aT, aU, am, an, aV, J, ao, ap, aW, aX, u, aY, aq int32
	var ar, aZ, K, a0, a1, a2 int32
	var as, a3 int64
	_, _ = aE, a2
	at = m.G0
	L = 32
	c = at - L
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto d
	}
	o = 0
e:
	h = e + o<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = h + o<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if e == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(av) {
		v = e
		q = h
		goto c
	}
	i = o<<2 + e + 8
	j = e + 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(i) {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aw) < 2 {
		i = i + 8
		j = j + 4
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	v = j
	q = i
c:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if q != p {
		goto i
	}
j:
	n = c + 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	if aS != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = a3 + 256
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	am = 32 - aU
	an = int32(1) << (uint(am) % 32)
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aV != 0 {
		goto k
	}
	J = 0
l:
	if uint32(al+aT) < uint32(int32(uint32(J*3)>>2)) {
		goto a
	}
	ao = 2
	if uint32(al) < uint32(int32(uint32(J)>>(uint(ao)%32))) {
		goto m
	}
	ap = an
n:
	m.StepsLeft = b - 1
	aW = Fn2503(m, g, ap, 0)
	a = m.M
	b = m.StepsLeft
	if aW != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2583(m, g)
	a = m.M
	b = m.StepsLeft
a:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	if aX != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aq = aY << 2
	if 12 <= uint32(aq) {
		goto o
	}
	K = 4
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a0 == 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if int32(uint32(K)>>(uint(32-a1)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a2 = Fn2503(m, u, K, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	o = int32(1) << (uint(L-au) % 32)
	goto e
f:
	v = 0
	q = h
	goto c
i:
	N = v
	k = q
	O = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn2604(m, ay, l1)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	w = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aA == w {
		goto r
	}
	P = w
	x = w
s:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aF != aG {
		goto v
	}
	ai = N
	t = O
	aj = k
w:
	l = ai + 4
	f = aj + 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(f) {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aR) < 2 {
		l = l + 4
		f = f + 8
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f != t {
		N = l
		k = f
		O = t
		goto q
	}
	goto j
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	P = aB
	x = l1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(x)+104)) = P
	goto u
v:
	y = c + 4
	Q = c + 28
	aH = m.G0
	r = aH - 16
	m.G0 = r
	d = *(*int32)(unsafe.Add(a, uint32(y)+16))
	as = *(*int64)(unsafe.Add(a, uint32(y)))
	R = base.I32_wrap_i64(as)
	aI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = as
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn2547(m, d, r+8)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	T = 32 - S
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = -2
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = aK * -480352335
	if uint32(V) <= 1 {
		goto z
	}
	s = V & U
A:
	A = int32(uint32(s) >> (uint(S) % 32))
	W = 2
	B = z + A<<(uint(W)%32)
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) < uint32(W) {
		goto B
	}
	Y = -1
	Z = A
	D = 1
	aa = B
	ab = C
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab | E
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = (Z + D) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	G = ac + F<<2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(E) < uint32(H) {
		Z = F
		D = D + E
		aa = G
		ab = H
		goto C
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ad = G
	ae = H
	I = ac + int32(1)<<(uint(32-aL)%32)<<2 + F<<3
D:
	if ae == 1 {
		goto E
	}
	ag = s
F:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + ah
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(ah)
	m.G0 = r + 16
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = aO
	t = aP
	aj = aQ
	goto w
z:
	s = U
	goto A
B:
	if z != 0 {
		goto G
	}
	X = 0
H:
	ad = B
	ae = C
	I = z + X<<2 + A<<3
	goto D
G:
	X = int32(1) << (uint(T) % 32)
	goto H
E:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aM - af
	ag = s | af
	goto F
k:
	J = an
	goto l
m:
	ap = ao << (uint(am) % 32)
	goto n
o:
	ar = 1
	aZ = base.I32_div_u_s(aq|2, int32(3))
	K = ar << (uint(0-base.I32_clz(aZ-ar)) % 32)
	goto p
}
func Fn2518(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, L, c, e, au, o, h, p, av, i, j, aw, v, q, ax, N int32
	var k, O, ay, az, w, aA, aB, P, x, aC, aD, aE, aF, aG, y, Q int32
	var aH, r, d, R, aI, aJ, S, T, z, U, aK, V, s, A, W, B int32
	var C, X, Y, Z, D, aa, ab, E, ac, F, G, H, aL, ad, ae, I int32
	var aM, af, ag, aN, ah, aO, aP, aQ, ai, t, aj, l, f, aR, n, aS int32
	var ak, g, al, aT, aU, am, an, aV, J, ao, ap, aW, aX, u, aY, aq int32
	var ar, aZ, K, a0, a1, a2 int32
	var as, a3 int64
	_, _ = aE, a2
	at = m.G0
	L = 32
	c = at - L
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto d
	}
	o = 0
e:
	h = e + o<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = h + o<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if e == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(av) {
		v = e
		q = h
		goto c
	}
	i = o<<2 + e + 8
	j = e + 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(i) {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aw) < 2 {
		i = i + 8
		j = j + 4
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	v = j
	q = i
c:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if q != p {
		goto i
	}
j:
	n = c + 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	if aS != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = a3 + 256
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	am = 32 - aU
	an = int32(1) << (uint(am) % 32)
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aV != 0 {
		goto k
	}
	J = 0
l:
	if uint32(al+aT) < uint32(int32(uint32(J*3)>>2)) {
		goto a
	}
	ao = 2
	if uint32(al) < uint32(int32(uint32(J)>>(uint(ao)%32))) {
		goto m
	}
	ap = an
n:
	m.StepsLeft = b - 1
	aW = Fn2497(m, g, ap, 0)
	a = m.M
	b = m.StepsLeft
	if aW != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2534(m, g)
	a = m.M
	b = m.StepsLeft
a:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	if aX != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aq = aY << 2
	if 12 <= uint32(aq) {
		goto o
	}
	K = 4
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a0 == 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if int32(uint32(K)>>(uint(32-a1)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a2 = Fn2497(m, u, K, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	o = int32(1) << (uint(L-au) % 32)
	goto e
f:
	v = 0
	q = h
	goto c
i:
	N = v
	k = q
	O = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn2604(m, ay, l1)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	w = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aA == w {
		goto r
	}
	P = w
	x = w
s:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aF != aG {
		goto v
	}
	ai = N
	t = O
	aj = k
w:
	l = ai + 4
	f = aj + 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(f) {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aR) < 2 {
		l = l + 4
		f = f + 8
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f != t {
		N = l
		k = f
		O = t
		goto q
	}
	goto j
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	P = aB
	x = l1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(x)+104)) = P
	goto u
v:
	y = c + 4
	Q = c + 28
	aH = m.G0
	r = aH - 16
	m.G0 = r
	d = *(*int32)(unsafe.Add(a, uint32(y)+16))
	as = *(*int64)(unsafe.Add(a, uint32(y)))
	R = base.I32_wrap_i64(as)
	aI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = as
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn2560(m, d, r+8)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	T = 32 - S
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = -2
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = aK * -480352335
	if uint32(V) <= 1 {
		goto z
	}
	s = V & U
A:
	A = int32(uint32(s) >> (uint(S) % 32))
	W = 2
	B = z + A<<(uint(W)%32)
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) < uint32(W) {
		goto B
	}
	Y = -1
	Z = A
	D = 1
	aa = B
	ab = C
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab | E
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = (Z + D) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	G = ac + F<<2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(E) < uint32(H) {
		Z = F
		D = D + E
		aa = G
		ab = H
		goto C
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ad = G
	ae = H
	I = ac + int32(1)<<(uint(32-aL)%32)<<2 + F<<3
D:
	if ae == 1 {
		goto E
	}
	ag = s
F:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + ah
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(ah)
	m.G0 = r + 16
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = aO
	t = aP
	aj = aQ
	goto w
z:
	s = U
	goto A
B:
	if z != 0 {
		goto G
	}
	X = 0
H:
	ad = B
	ae = C
	I = z + X<<2 + A<<3
	goto D
G:
	X = int32(1) << (uint(T) % 32)
	goto H
E:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aM - af
	ag = s | af
	goto F
k:
	J = an
	goto l
m:
	ap = ao << (uint(am) % 32)
	goto n
o:
	ar = 1
	aZ = base.I32_div_u_s(aq|2, int32(3))
	K = ar << (uint(0-base.I32_clz(aZ-ar)) % 32)
	goto p
}
func Fn2538(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, u, v, g, w, x, k, y, z, h, l, e, A, B int32
	var C, i, D, E, j, n, o, F, G, H, I, J int32
	var p, q, r, s, K, t, L int64
	_ = J
	d = m.G0
	c = d + -64
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if p&-4294967296 == -523986010112 {
	} else {
		f = base.I32_wrap_i64(p)
		if f == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(f)))
			v = *(*int32)(unsafe.Add(a, uint32(u)+20))
			m.StepsLeft = b - 1
			m.T0[v].(func(*base.Module, int32, int32))(m, f, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if q&-4294967296 == -523986010112 {
	} else {
		g = base.I32_wrap_i64(q)
		if g == 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(g)))
			x = *(*int32)(unsafe.Add(a, uint32(w)+20))
			m.StepsLeft = b - 1
			m.T0[x].(func(*base.Module, int32, int32))(m, g, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	if r&-4294967296 == -523986010112 {
	} else {
		k = 0
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		if y == k {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
			h = l0
			l = z
		} else {
			h = k
			l = 0
		}
		e = base.I32_wrap_i64(r)
		s = *(*int64)(unsafe.Add(a, uint32(e)))
		if uint64(s) < 18446743571198377984 {
		} else {
			m.StepsLeft = b - 1
			A = Fn3523(m, l0, l1, base.I32_wrap_i64(s))
			a = m.M
			b = m.StepsLeft
			if A == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
				*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8426540
				K = *(*int64)(unsafe.Add(a, uint32(e)))
				*(*int64)(unsafe.Add(a, uint32(c)+48)) = K
				B = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
				m.StepsLeft = b - 1
				Fn3522(m, d+-40, d+-16, d+-52)
				a = m.M
				b = m.StepsLeft
				C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
				if C == 0 {
				} else {
					t = *(*int64)(unsafe.Add(a, uint32(c)+24))
					L = *(*int64)(unsafe.Add(a, uint32(c)+48))
					if t == L {
					} else {
						*(*int64)(unsafe.Add(a, uint32(e))) = t
					}
				}
			}
		}
		if h != 0 {
			*(*int32)(unsafe.Add(a, uint32(h)+104)) = l
		} else {
		}
		i = 0
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		if D == i {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
			j = l0
			n = E
		} else {
			j = i
			n = i
		}
		o = e + 8
		F = *(*int32)(unsafe.Add(a, uint32(o)))
		m.StepsLeft = b - 1
		G = Fn3523(m, l0, l1, F)
		a = m.M
		b = m.StepsLeft
		if G != 0 {
			H = *(*int32)(unsafe.Add(a, uint32(l0)))
			I = *(*int32)(unsafe.Add(a, uint32(H)+16))
			m.StepsLeft = b - 1
			J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, 8409454)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if j == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(j)+104)) = n
		}
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn2588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aV, aW, aX, aY, I, aZ, a0, ai, d, t, a1, k, aj, ak, u int32
	var al, J, K, am, an, ao, ap, a2, aq, ar, as, at, L, N, O, au int32
	var a3, av, aw, ax, P, a4, a5, a6, e, v, Q, a7, w, i, a8, a9 int32
	var ba, bb, bc, l, x, bd, ay, y, be, z, R, n, g, A, bf, bg int32
	var S, T, bh, bi, B, bj, C, bk, D, U, j, E, bl, V, W, bm int32
	var h, az, aA, aB, bn, bo, bp, bq, br, X, bs, bt, aC, f, F, bu int32
	var o, aD, aE, G, aF, Y, Z, aG, aH, aI, aJ, bv, aK, aL, aM, aN int32
	var aa, ab, ac, aO, bw, aP, aQ, aR, ad, bx, by, bz, c, aS, p, ae int32
	var bA, af, aT, ag, bB, bC, bD, ah, bE, bF, H, bG, bH, aU, bI, bJ int32
	var q, bK, r int32
	_, _, _, _ = bd, bh, bi, bl
	s = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch aV {
	case 0:
		r = s
		goto d
	case 1:
		goto h
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return r
e:
	ae = p & -4
	switch p & 3 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	q = bJ
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = base.B2i32(bK == q)
	goto d
n:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	aC = bs - bt
	f = 0
	F = *(*int32)(unsafe.Add(a, uint32(br)+48))
	if F == f {
		c = f
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bu == 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aD = -2
	aE = X * -480352335
	if uint32(aE) <= 1 {
		goto o
	}
	G = aE & aD
p:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	Y = int32(uint32(G) >> (uint(aF) % 32))
	Z = *(*int32)(unsafe.Add(a, uint32(o+Y<<2)))
	if Z == 0 {
		c = f
		goto a
	}
	aG = 32 - aF
	if o != 0 {
		goto q
	}
	aH = 0
r:
	aI = o + aH<<2
	if G == Z&-2 {
		goto s
	}
t:
	aK = -1
	aL = int32(int64(aK<<(uint(aG)%32)) ^ int64(aK))
	aM = aL & (Y + 1)
	aN = *(*int32)(unsafe.Add(a, uint32(o+aM<<2)))
	if aN == 0 {
		c = f
		goto a
	}
	aa = 2
	ab = aN
	ac = aM
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == ab&-2 {
		goto v
	}
w:
	aP = (aa + ac) & aL
	aQ = *(*int32)(unsafe.Add(a, uint32(o+aP<<2)))
	if aQ != 0 {
		aa = aa + 1
		ab = aQ
		ac = aP
		goto u
	}
	c = f
a:
	if c != 0 {
		goto x
	}
	aS = 0
y:
	p = aS
	goto e
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = bq
	goto e
g:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = 2
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if base.B2i32(az == aA)&base.B2i32(aB == aA) != 0 {
		r = s
		goto d
	}
	switch az - 1 {
	case 0:
		goto h
	case 1:
		goto A
	default:
		goto z
	}
B:
	v = l1 + 44
	Q = 0
	a7 = m.G0
	w = a7 - 32
	m.G0 = w
	i = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+292))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+12)))
	if a9 != 1 {
		h = Q
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	if ba&1 != 0 {
		h = Q
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+320))
	if uint32(bb) < uint32(bc) {
		h = Q
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)+44))
	x = 1
	bd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+280)), base.Ui32(x)))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+276))))
	y = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if y != 0 {
		goto C
	}
D:
	bh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+280)), base.Ui32(int32(1))))
	h = x
c:
	m.G0 = w + 32
	if h == 0 {
		r = s
		goto d
	}
	goto g
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if aW != 1 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aX == 1 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	ai = aZ - a0
	d = 0
	t = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if t == d {
		e = d
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a1 == 0 {
		e = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aj = -2
	ak = I * -480352335
	if uint32(ak) <= 1 {
		goto E
	}
	u = ak & aj
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	J = int32(uint32(u) >> (uint(al) % 32))
	K = *(*int32)(unsafe.Add(a, uint32(k+J<<2)))
	if K == 0 {
		e = d
		goto b
	}
	am = 32 - al
	if k != 0 {
		goto G
	}
	an = 0
H:
	ao = k + an<<2
	if u == K&-2 {
		goto I
	}
J:
	aq = -1
	ar = int32(int64(aq<<(uint(am)%32)) ^ int64(aq))
	as = ar & (J + 1)
	at = *(*int32)(unsafe.Add(a, uint32(k+as<<2)))
	if at == 0 {
		e = d
		goto b
	}
	L = 2
	N = at
	O = as
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == N&-2 {
		goto L
	}
M:
	av = (L + O) & ar
	aw = *(*int32)(unsafe.Add(a, uint32(k+av<<2)))
	if aw != 0 {
		L = L + 1
		N = aw
		O = av
		goto K
	}
	e = d
b:
	if e != 0 {
		goto g
	}
	r = s
	goto d
E:
	u = aj
	goto F
G:
	an = int32(1) << (uint(am) % 32)
	goto H
i:
	if uint32(ax) < 2 {
		e = d
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if uint32(a4) <= uint32(ai) {
		e = d
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ai<<2)))
	e = a6
	goto b
I:
	ap = ao + J*20
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a2 == I {
		ax = K
		P = ap
		goto i
	}
	goto J
L:
	au = ao + O*20
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a3 == I {
		ax = N
		P = au
		goto i
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn10874(m, j, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn10874(m, n, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bi = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+280)), base.Ui32(int32(1))))
	B = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if B == 0 {
		h = x
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = l - bj
	bk = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = 0
	U = B
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(uint32(U-D)>>1) + D
	if uint32(B) <= uint32(j) {
		goto N
	}
	E = *(*int32)(unsafe.Add(a, uint32(bk+j<<2)))
	if E != C {
		goto R
	}
	m.StepsLeft = b - 1
	Fn7090(m, w+12, g+104, j, g+84)
	a = m.M
	b = m.StepsLeft
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	h = base.B2i32(bm != 7)
	goto c
C:
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = 0
	R = y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(uint32(R-z)>>1) + z
	if uint32(y) <= uint32(n) {
		goto O
	}
	g = *(*int32)(unsafe.Add(a, uint32(be+n<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = base.B2i32(uint32(l) < uint32(A))
	if bf == 0 {
		goto T
	}
U:
	if uint32(l) < uint32(A) {
		goto V
	}
	S = R
W:
	if uint32(l) < uint32(A) {
		goto X
	}
	T = n + 1
Y:
	if S != T {
		z = T
		R = S
		goto S
	}
	goto D
T:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(l) < uint32(A+bg) {
		goto P
	}
	goto U
V:
	S = n
	goto W
X:
	T = z
	goto Y
R:
	bl = base.B2i32(uint32(C) < uint32(E))
	if uint32(C) < uint32(E) {
		goto Z
	}
	V = U
aa:
	if uint32(C) < uint32(E) {
		goto ab
	}
	W = j + 1
ac:
	if V != W {
		D = W
		U = V
		goto Q
	}
	h = x
	goto c
Z:
	V = j
	goto aa
ab:
	W = D
	goto ac
A:
	if aB != 1 {
		bp = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		p = bp - 32 | 3
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bn != 1 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = bo - 48 | 1
	goto e
o:
	G = aD
	goto p
q:
	aH = int32(1) << (uint(aG) % 32)
	goto r
j:
	if uint32(aR) < 2 {
		c = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if uint32(bx) <= uint32(aC) {
		c = f
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by+aC<<2)))
	c = bz
	goto a
s:
	aJ = aI + Y*20
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bv == X {
		aR = Z
		ad = aJ
		goto j
	}
	goto t
v:
	aO = aI + ac*20
	bw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bw == X {
		aR = ab
		ad = aO
		goto j
	}
	goto w
x:
	aS = c | 2
	goto y
m:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	aT = af & 3
	if 2 <= uint32(aT) {
		goto ad
	}
	ah = af & -4
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if bE&1 != 0 {
		goto ae
	}
	H = ah
af:
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bG&1 != 0 {
		goto ag
	}
	aU = H
ah:
	bI = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	q = bI
	goto f
l:
	bA = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	q = bA
	goto f
ai:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if aT == 3 {
		goto ai
	}
	ag = af & -4
	bB = 0
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if bC&1 == bB {
		q = ag
		goto f
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	q = bD & -8
	goto f
ae:
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	H = bF & -8
	goto af
ag:
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	aU = bH & -8
	goto ah
}
func Fn2681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, q, r, s, h, i, F, G, j, n, t, u, H, I, J int32
	var o, K, f, v, w, L, x, y, N, z, A, B, g, p, O, C int32
	var P, Q, R, S, c, T, U, V, D, W, X, d, Y, Z, k, aa int32
	var l, ab int32
	E = m.G0
	e = E - 32
	m.G0 = e
	q = l0 + 624
	r = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	s = r << 5
	h = q + s
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((i-17)&255) <= 1 {
		goto e
	}
	x = 255
	y = (i&x - 25) & x
	if uint32(y) <= 81 {
		goto f
	}
	z = 0
g:
	A = i
	B = s
	g = z
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0+B+628)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if P&1 == 0 {
		goto i
	}
j:
	if g == 536871040 {
		goto k
	}
	if g != 536870925 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432773
	R = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	m.StepsLeft = b - 1
	T = Fn2739(m, l0, c+4, 171, c+12)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 3 <= uint32(U) {
		goto l
	}
	m.G0 = c + 16
	if T == 0 {
		goto b
	}
	k = 536870925
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return k
m:
	aa = m.G0
	l = aa - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.StepsLeft = b - 1
	ab = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j&-268435456 == 268435456 {
		goto n
	}
	o = j & -268238848
	if o != 537001984 {
		goto o
	}
	f = 2
a:
	if f != G-F {
		goto p
	}
	v = i
q:
	w = r << 5
	L = *(*int32)(unsafe.Add(a, uint32(q+w)+16))
	A = v
	B = w
	g = L
	goto h
n:
	n = j & 268435455
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+276))
	if uint32(u) <= uint32(n) {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+272))
	I = *(*int32)(unsafe.Add(a, uint32(H+n<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = J
	goto a
r:
	f = 3
	goto a
o:
	if o == 536936448 {
		f = 1
		goto a
	}
	if o != 536870912 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(j&65535*12)+uint32(_consts[14])))
	f = K
	goto a
p:
	v = 126
	goto q
f:
	N = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[15])))
	z = N
	goto g
b:
	k = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8482065
	D = 16
	W = 0
	X = m.G0
	d = X - D
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(W)
	m.StepsLeft = b - 1
	Y = Fn2739(m, l0, d+4, 171, d+12)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 3 <= uint32(Z) {
		goto s
	}
	m.G0 = d + 16
	if Y != 0 {
		k = 536871040
		goto c
	}
	goto b
d:
	m.StepsLeft = b - 1
	V = Fn2679(m, l0, g, p, l1, A&255)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto b
	}
	k = g
	goto c
i:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(C)+33)))
	if Q&64 == 0 {
		goto d
	}
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, O, aw, c, r, ax, d, f, ay, P, Q, k, R, n, S int32
	var s, T, t, U, V, u, az, aA, W, v, X, w, x, Y, Z, aB int32
	var i, y, z, A, B, aa, ab, C, aC, ac, ad, ae, af, l, aD, aE int32
	var ag, ah, ai, aF, aj, ak, D, E, al, aG, am, F, G, H, an, aH int32
	var aI, aJ, aK, aL, aM, ao, aN, aO, aP, I, aQ, aR, aS, g, aT, aU int32
	var aV, aW, J, aX, ap, aY, aZ, h, aq, a0, ar, a1, a2, as, a3, K int32
	var a4, at, a5, a6, a7, j int32
	var au, a8, a9, ba, L, N, bb, bc, o, p, bd, q int64
	av = m.G0
	e = av - 32
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+92)))
	if aw != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return j
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+73)) = uint8(a7)
	j = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(aZ)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aq == a0 {
		goto n
	}
	as = aq
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(a3+as<<2))) = l1
	K = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a4 + K
	if l1 == 536870925 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = l1
	j = K
	goto a
f:
	j = 0
	goto a
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+92)))
	if aX == 0 {
		goto m
	}
	ap = 0
	m.StepsLeft = b - 1
	aY = Fn2726(m, J+60, J, e+4, l1, ap, l2, ap)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto e
	}
	goto f
k:
	c = e + 4
	r = 0
	ax = m.G0
	d = ax - 16
	f = *(*int32)(unsafe.Add(a, uint32(O+60)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if ay != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = ad << 4
	if ad != 0 {
		goto r
	}
s:
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aF)
	aj = ae + f + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
g:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aH == 1 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(aL) < 2 {
		goto b
	}
u:
	if l3 != 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+5)))
	if aN&1 == 0 {
		goto w
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	I = Fn3183(m, aP+240, l1)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	aS = m.G0
	g = aS - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aT)
	m.StepsLeft = b - 1
	aU = Fn2739(m, l0, g+4, 214, g+12)
	a = m.M
	b = m.StepsLeft
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if 3 <= uint32(aV) {
		goto z
	}
	m.G0 = g + 16
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto f
	}
A:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aW)
	goto e
c:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	goto g
d:
	D = base.I32_wrap_i64(int64(uint64(q) >> 32))
	E = base.I32_wrap_i64(q)
	if E == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1 < uint32(aG) {
		goto C
	}
	am = 0
D:
	F = E
	G = D
	H = am
	goto c
q:
	P = -2
	Q = l1 * -1640531527
	if uint32(Q) <= 1 {
		goto E
	}
	k = Q & P
F:
	R = 0
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n == R {
		F = r
		G = r
		H = R
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	S = base.I32_wrap_i64(au) & 255
	s = int32(uint32(k) >> (uint(S) % 32))
	T = 2
	t = n + s<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	U = 32 - S
	V = n + int32(1)<<(uint(U)%32)<<(uint(T)%32) + s<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto G
	}
	if u&-2 != k {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if l1 != az {
		goto h
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	q = a9
	goto d
E:
	k = P
	goto F
G:
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	q = a8
	goto d
h:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aA)
	W = -1
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	v = n
	X = s
	w = 1
	x = u
	Y = t
	Z = r
	L = au
	N = ba
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z != 0 {
		i = v
		y = d
		o = L
		p = N
		z = 1
		goto i
	}
	if x == 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = x | 1
	bc = *(*int64)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = aB
	y = d + 8
	o = bc
	p = N
	z = 0
i:
	A = (X + w) & int32(int64(W<<(uint(U)%32))^int64(W))
	B = i + A<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	if i != 0 {
		goto J
	}
	aa = 0
K:
	ab = i + aa<<2 + A<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		goto L
	}
	ac = y
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	bd = *(*int64)(unsafe.Add(a, uint32(ac)))
	q = bd
	goto d
I:
	bb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	i = v
	y = d
	o = L
	p = bb
	z = 1
	goto i
J:
	aa = int32(1) << (uint(32-base.I32_wrap_i64(o)&255) % 32)
	goto K
j:
	v = i
	X = A
	w = w + 1
	x = C
	Y = B
	Z = z
	L = o
	N = p
	goto H
L:
	if C&-2 != k {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l1 != aC {
		goto j
	}
	ac = d + 8
	goto M
r:
	af = ae
	l = f + 8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD == l1 {
		goto O
	}
	ah = 16
	ai = af - ah
	if ai != 0 {
		af = ai
		l = l + ah
		goto N
	}
	goto s
O:
	aE = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	goto g
B:
	al = 0
	F = al
	G = D
	H = al
	goto c
C:
	am = E
	goto D
t:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if aI != 0 {
		goto u
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
w:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+33)))
	if aO&64 == 0 {
		goto A
	}
	goto x
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+73)) = uint8(aR)
	j = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = 3
	m.StepsLeft = b - 1
	a1 = Fn11094(m, h, 2, ar, ar, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = a2
	goto o
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)+168))
	*(*int32)(unsafe.Add(a, uint32(at)+168)) = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	j = K
	goto a
}
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, B, g, e, h, k, l, C, n, o, D, p, f, E int32
	var q, F, G, r, H, I, s, J, i, K, t, u, L, v, w, N int32
	var O, x, j, P, y, c int32
	z = m.G0
	d = z - 16
	m.G0 = d
	if l2 == 11 {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn2816(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	g = B
c:
	e = 0
	if g == e {
		c = e
		goto a
	}
	h = 0
	if base.B2i32(l3 == h)|base.B2i32(l5 == h) == h {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	N = Fn3341(m, l0+936, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		c = e
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	x = O
g:
	if x&255 != 110 {
		goto h
	}
	j = 0
	m.StepsLeft = b - 1
	P = Fn2781(m, l0, base.B2i32(l5 != j), l4, 1, j)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto i
	}
	y = j
j:
	c = y
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	A = Fn2815(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	g = A
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if k != 0 {
		goto k
	}
	o = d + 14
	m.StepsLeft = b - 1
	D = Fn3341(m, l0+936, o, 1)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		c = e
		goto a
	}
	p = o
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(f == 65)|base.B2i32(f == 94) == 0 {
		goto m
	}
n:
	if f != 94 {
		goto o
	}
	I = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(I)
	s = 0
	m.StepsLeft = b - 1
	J = Fn2780(m, l0, s, l4, 1, s)
	a = m.M
	b = m.StepsLeft
	i = J
p:
	if i == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	c = g
	goto a
k:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n = (C + l) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = n
	p = l0 + n<<5 + 624
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E + q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (F - q) & 3
	goto n
q:
	K = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(K)
	goto e
o:
	if f != 65 {
		goto q
	}
	G = 1094
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(G)
	r = 0
	m.StepsLeft = b - 1
	H = Fn2781(m, l0, r, l4, 1, r)
	a = m.M
	b = m.StepsLeft
	i = H
	goto p
f:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = t - u
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = (L + u) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(w)
	x = w
	goto g
h:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 160, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = e
	goto a
i:
	y = 33
	goto j
}
func Fn2865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, Y, Z, F, G, h, f, d, k, aa, l, ab, n, ac int32
	var o, ad, p, H, q, x, I, J, r, y, ae, z, s, A, B, i int32
	var K, af, L, ag, ah, C, N, O, P, Q, R, ai, aj, S, T, t int32
	var U, V, ak, al, am, an, g, ao, ap, D, W, u, v, aq, ar, X int32
	var as, E, at, w, au int32
	_ = ae
	j = m.G0
	e = j + -64
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	G = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	h = l0 + 88
	f = *(*int32)(unsafe.Add(a, uint32(h)+532))
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(f) < uint32(d) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10874(m, f, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G0
	w = at - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	m.StepsLeft = b - 1
	au = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = au
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+73)) = uint8(Z)
	goto a
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(K) <= uint32(i) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	L = af + i
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+i<<2)))
	C = l3 - ah
	if i != 0 {
		goto h
	}
	Q = 1073741823
	if uint32(C-Q) < 3221225472 {
		t = Q
		goto c
	}
	R = 1073741823
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	S = aj + C
	if uint32(R) <= uint32(S) {
		goto i
	}
	T = S
j:
	t = T
c:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	U = j + -11
	m.StepsLeft = b - 1
	Fn11121(m, U, 8406691, j+-32, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	V = j + -22
	m.StepsLeft = b - 1
	Fn11121(m, V, 8406691, j+-48, 10, 11)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	m.StepsLeft = b - 1
	am = Fn1116(m, c, al, ak, L, t, l2, e)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W != 0 {
		goto l
	}
	E = D
m:
	if E != G {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	m.StepsLeft = b - 1
	Fn10874(m, r, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	if uint32(aa) <= uint32(l3) {
		goto t
	}
	p = F
u:
	H = d - 2
	if uint32(H) <= uint32(p) {
		goto v
	}
	q = p
	x = H
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = int32(uint32(x-q)>>(uint(I)%32)) + q
	r = J + I
	if uint32(d) <= uint32(r) {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+r<<2)))
	ae = base.B2i32(uint32(l3) < uint32(y))
	if uint32(l3) < uint32(y) {
		goto x
	}
	z = x
y:
	if uint32(l3) < uint32(y) {
		goto z
	}
	s = r
A:
	if uint32(s) < uint32(z) {
		q = s
		x = z
		goto w
	}
	A = s
B:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = A
	B = A
d:
	i = B
	goto b
t:
	l = f + 1
	if uint32(d) <= uint32(l) {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(l3) < uint32(ab) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = l
	n = f + 2
	if uint32(d) <= uint32(n) {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(l3) < uint32(ac) {
		B = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = n
	o = f + 3
	if uint32(d) <= uint32(o) {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k+o<<2)))
	if uint32(l3) < uint32(ad) {
		B = n
		goto d
	}
	p = o
	goto u
C:
	i = f
	goto b
v:
	A = p
	goto B
x:
	z = J
	goto y
z:
	s = q
	goto A
h:
	N = 1073741823
	O = C + 1
	if uint32(N) <= uint32(O) {
		goto D
	}
	P = O
E:
	t = P
	goto c
D:
	P = N
	goto E
i:
	T = R
	goto j
k:
	an = m.G0
	g = an - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ao)
	m.StepsLeft = b - 1
	Fn2771(m, l0, c, g+4, l1, g+12)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if !(3 <= uint32(ap)) {
		m.G0 = g + 16
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = D
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if v != 0 {
		goto G
	}
H:
	X = u + 4
	if uint32(X) < uint32(D+W<<2) {
		u = X
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as
	goto m
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if aq&1 != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto J
n:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn2941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, B, g, e, h, k, l, C, n, o, D, p, f, E int32
	var q, F, G, r, H, I, s, J, i, K, t, u, L, v, w, N int32
	var O, x, j, P, y, c int32
	z = m.G0
	d = z - 16
	m.G0 = d
	if l2 == 11 {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn2939(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	g = B
c:
	e = 0
	if g == e {
		c = e
		goto a
	}
	h = 0
	if base.B2i32(l3 == h)|base.B2i32(l5 == h) == h {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	N = Fn3359(m, l0+936, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		c = e
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	x = O
g:
	if x&255 != 110 {
		goto h
	}
	j = 0
	m.StepsLeft = b - 1
	P = Fn2907(m, l0, base.B2i32(l5 != j), l4, 1, j)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto i
	}
	y = j
j:
	c = y
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	A = Fn2938(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	g = A
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if k != 0 {
		goto k
	}
	o = d + 14
	m.StepsLeft = b - 1
	D = Fn3359(m, l0+936, o, 1)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		c = e
		goto a
	}
	p = o
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(f == 65)|base.B2i32(f == 94) == 0 {
		goto m
	}
n:
	if f != 94 {
		goto o
	}
	I = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(I)
	s = 0
	m.StepsLeft = b - 1
	J = Fn2906(m, l0, s, l4, 1, s)
	a = m.M
	b = m.StepsLeft
	i = J
p:
	if i == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	c = g
	goto a
k:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n = (C + l) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = n
	p = l0 + n<<5 + 624
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E + q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (F - q) & 3
	goto n
q:
	K = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(K)
	goto e
o:
	if f != 65 {
		goto q
	}
	G = 1094
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(G)
	r = 0
	m.StepsLeft = b - 1
	H = Fn2907(m, l0, r, l4, 1, r)
	a = m.M
	b = m.StepsLeft
	i = H
	goto p
f:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = t - u
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = (L + u) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(w)
	x = w
	goto g
h:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 160, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = e
	goto a
i:
	y = 33
	goto j
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, j, r, f, d, g, k, s, t, h, u, v, w, l int32
	var x, n, y, o, z, A, i, B, e int32
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if r != 1036 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l2 != 0 {
		goto e
	}
	if f == 536871450 {
		goto f
	}
	if f == 536871530 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8476544
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511519
	m.StepsLeft = b - 1
	Fn2962(m, l0, l1, 53, c)
	a = m.M
	b = m.StepsLeft
	e = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8414268
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8511519
	m.StepsLeft = b - 1
	Fn2962(m, l0, l1, 53, c+16)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = g + 2
	if k < 0 {
		goto h
	}
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(u-g) <= uint32(h) {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = x + n
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = y + g
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(d)
	z = 116
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	i = A + n
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	B = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(i) <= uint32(B) {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	e = h
	goto b
g:
	d = 7
	goto a
e:
	switch f - 536871452 {
	case 0:
		d = 0
		goto a
	case 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 41:
		goto c
	case 7:
		goto k
	case 39:
		goto l
	case 40:
		goto m
	case 42:
		goto n
	default:
	}
	if f != 536871512 {
		goto c
	}
	d = 2
	goto a
m:
	d = 4
	goto a
k:
	d = 3
	goto a
l:
	d = 1
	goto a
n:
	d = 5
	goto a
f:
	d = 6
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(t)
	e = 0
	goto b
i:
	m.StepsLeft = b - 1
	v = Fn11124(m, l0+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = w + 2
		goto j
	}
	e = 0
	goto b
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var h, i, q, U, r, s, t, u, c, V, W, d, v, w, e, x int32
	var j, k, y, z, A, B, X, C, D, E, F, l, n, o, G, Y int32
	var H, I, J, f, K, Z, L, N, O, P, Q, p, R, S, aa int32
	var g, T int64
	h = 0
	if l1 != l3 {
		goto d
	}
	t = h
e:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	if V != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 0 {
		goto a
	}
	f = c + 8
	K = J << 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z == l2 {
		Q = f
		p = h
		goto b
	}
	L = 16
	N = K - L
	if N != 0 {
		f = f + L
		K = N
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	i = l1
	q = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	r = q + U
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s != l3 {
		i = s
		q = r
		goto h
	}
	t = r
	goto e
b:
	if p != 0 {
		goto i
	}
	R = Q
j:
	g = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if g&255 == 6 {
		goto k
	}
	T = g
l:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(S)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto a
c:
	if uint32(O) <= 1 {
		goto a
	}
	Q = 0
	p = P
	goto b
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = -2
	w = l2 * -1640531527
	if uint32(w) <= 1 {
		goto m
	}
	e = w & v
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = int32(uint32(e) >> (uint(x) % 32))
	k = *(*int32)(unsafe.Add(a, uint32(d+j<<2)))
	if k == 0 {
		goto a
	}
	y = 32 - x
	if d != 0 {
		goto o
	}
	z = 0
p:
	A = d + z<<2
	if e == k&-2 {
		goto q
	}
r:
	C = -1
	D = int32(int64(C<<(uint(y)%32)) ^ int64(C))
	E = D & (j + 1)
	F = *(*int32)(unsafe.Add(a, uint32(d+E<<2)))
	if F == 0 {
		goto a
	}
	l = 2
	n = E
	o = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == o&-2 {
		goto t
	}
u:
	H = (l + n) & D
	I = *(*int32)(unsafe.Add(a, uint32(d+H<<2)))
	if I != 0 {
		l = l + 1
		n = H
		o = I
		goto s
	}
	goto a
m:
	e = v
	goto n
o:
	z = int32(1) << (uint(y) % 32)
	goto p
q:
	B = A + j<<4
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if l2 == X {
		O = k
		P = B
		goto c
	}
	goto r
t:
	G = A + n<<4
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if l2 == Y {
		O = o
		P = G
		goto c
	}
	goto u
i:
	R = p
	goto j
k:
	T = g&72057589743025920 | base.I64_extend_i32_u(t+int32(uint32(base.I32_wrap_i64(g))>>16))&65535<<16 | 6
	goto l
}
func Fn3128(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aa, e, ab, ac, A, g, ad, ae, af, ag, ah, ai, h, b, B, C int32
	var w, i, D, j, E, aj, ak, al, am, an, ao, F, ap, aq, G, ar int32
	var as, k, l, H, I, at, n, J, K, x, o, L, N, p, c, O int32
	var P, y, q, Q, r, R, au, av, aw, ax, ay, az, S, aA, aB, T int32
	var aC, aD, f, s, U, V, aE, t, W, X, z, u, Y, Z, v int32
	aa = m.G0
	e = aa - 16
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ac == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A != 0 {
		goto j
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ai)
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == -1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	C = e + 8
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if i == B {
		goto g
	}
	D = i + 5
	if D < i {
		goto l
	}
	if w != D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	k = 1
c:
	if k == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = l - h
	I = 0
	if base.B2i32(H < l)^base.B2i32(I < h) == I {
		goto n
	}
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+140))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(ad+ae<<2))) = A
	af = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto k
b:
	m.G0 = e + 16
	m.StepsLeft = d
	return v
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == -1 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	P = e + 12
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if q == O {
		goto h
	}
	Q = q + 5
	if Q < q {
		goto p
	}
	if y != Q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	f = 1
d:
	if f == 0 {
		v = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = s - p
	V = 0
	if base.B2i32(U < s)^base.B2i32(V < p) == V {
		goto q
	}
i:
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(C))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = j + 5
	if E < 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+300))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(am-j) <= 4 {
		goto s
	}
	F = E
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = 151
	*(*uint8)(unsafe.Add(a, uint32(ap+j))) = uint8(aq)
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(ar) < uint32(G) {
		goto u
	}
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(as+j)+1)) = al
	k = 1
	goto c
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+74)) = uint8(ak)
	k = 0
	goto c
s:
	m.StepsLeft = d - 1
	an = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
		F = ao + 5
		goto t
	}
	k = 0
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	goto v
m:
	v = 0
	goto b
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = h
	J = H
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	K = n + (at + 1)
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if x == 0 {
		goto f
	}
	o = n + x
	if base.B2i32(x < 0) != base.B2i32(o < n) {
		goto a
	}
	L = l - o
	N = 0
	if base.B2i32(L < l)^base.B2i32(N < o) == N {
		n = o
		J = L
		goto w
	}
	goto a
o:
	v = 1
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = y
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = r + 5
	if R < 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+300))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ax-r) <= 4 {
		goto y
	}
	S = R
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = 151
	*(*uint8)(unsafe.Add(a, uint32(aA+r))) = uint8(aB)
	T = *(*int32)(unsafe.Add(a, uint32(c)+184))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(aC) < uint32(T) {
		goto A
	}
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+r)+1)) = aw
	f = 1
	goto d
x:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+74)) = uint8(av)
	f = 0
	goto d
y:
	m.StepsLeft = d - 1
	ay = Fn2959(m, c+12, 5)
	a = m.M
	d = m.StepsLeft
	if ay != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(c)+20))
		S = az + 5
		goto z
	}
	f = 0
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = T
	goto B
q:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = p
	W = U
C:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	X = t + (aE + 1)
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	if z == 0 {
		v = f
		goto b
	}
	u = t + z
	if base.B2i32(z < 0) != base.B2i32(u < t) {
		goto a
	}
	Y = s - u
	Z = 0
	if base.B2i32(Y < s)^base.B2i32(Z < u) == Z {
		t = u
		W = Y
		goto C
	}
	goto i
	goto i
}
func Fn3130(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, U, f, V, W, x, g, X, Y, Z, aa, ab, ac, c, ad, y int32
	var e, z, ae, af, ag, ah, ai, A, aj, ak, al, am, r, B, C, an int32
	var D, ao, ap, E, aq, ar, s, as, t, b, h, F, G, u, i, H int32
	var j, I, at, au, av, aw, ax, ay, J, az, aA, K, aB, aC, k, l int32
	var L, N, aD, n, O, P, v, o, Q, R, aE, S, aF, T, aG, aH int32
	var p, aI, aJ, aK, aL, q int32
	_ = an
	w = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V != 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if W == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x != 0 {
		goto g
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ac)
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 153
	y = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = e + 5
	if z < 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ag-e) <= 4 {
		goto j
	}
	A = z
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aj&1 != 0 {
		goto l
	}
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(al+e))) = uint8(ad)
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	if r != -1 {
		goto n
	}
	C = 0
o:
	*(*int32)(unsafe.Add(a, uint32(e+am)+1)) = C
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	an = 25498184
	D = int32(*(*int8)(unsafe.Add(a, _consts[17])))
	if 0 <= D {
		E = D
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+e)+1)))
	E = ap + 2
p:
	aq = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+184))
	s = aq + (ar - E)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = s
	as = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(as) < uint32(s) {
		goto q
	}
r:
	t = 1
d:
	if t == 0 {
		q = w
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != -1 {
		goto s
	}
	S = b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+184)) = aF
	T = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG != 0 {
		q = T
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if aH != 0 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 424
	aI = *(*int32)(unsafe.Add(a, uint32(p)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(p)+424)) = l0 + 20
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+80))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aK
	q = T
a:
	m.G0 = f + 16
	m.StepsLeft = d
	return q
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, uint32(g)+140))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(X+Y<<2))) = x
	Z = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto h
u:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+74)) = uint8(af)
	t = 0
	goto d
j:
	m.StepsLeft = d - 1
	ah = Fn2959(m, c+12, 5)
	a = m.M
	d = m.StepsLeft
	if ah != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
		A = ai + 5
		goto k
	}
	t = 0
	goto d
l:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = ak + 1
	goto m
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	B = r - e
	if base.B2i32(B < r) != base.B2i32(0 < e) {
		goto w
	}
	C = B
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = s
	goto r
s:
	F = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	G = f + 12
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if i == F {
		goto e
	}
	H = i + 5
	if H < i {
		goto x
	}
	if u != H {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	k = 1
b:
	if k == 0 {
		q = w
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = l - h
	N = 0
	if base.B2i32(L < l)^base.B2i32(N < h) == N {
		goto y
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = j + 5
	if I < 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(aw-j) <= 4 {
		goto A
	}
	J = I
B:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = 151
	*(*uint8)(unsafe.Add(a, uint32(az+j))) = uint8(aA)
	K = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(aB) < uint32(K) {
		goto C
	}
D:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aC+j)+1)) = av
	k = 1
	goto b
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+74)) = uint8(au)
	k = 0
	goto b
A:
	m.StepsLeft = d - 1
	ax = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if ax != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
		J = ay + 5
		goto B
	}
	k = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aE
	goto t
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = h
	O = L
F:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = n + (aD + 1)
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if v == 0 {
		goto E
	}
	o = n + v
	if base.B2i32(v < 0) != base.B2i32(o < n) {
		goto v
	}
	Q = l - o
	R = 0
	if base.B2i32(Q < l)^base.B2i32(R < o) == R {
		n = o
		O = Q
		goto F
	}
	goto f
	goto f
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var bC, c, bD, bE, g, J, bF, bG, d, K, bH, e, h, bI, av, aw int32
	var n, ax, x, ay, L, az, N, aA, aB, O, bJ, bK, aC, P, aD, Q int32
	var R, aE, aF, bL, j, S, T, U, V, aG, aH, W, bM, aI, aJ, aK int32
	var aL, o, bN, bO, aM, aN, aO, bP, aP, aQ, X, Y, aR, bQ, aS, Z int32
	var aa, ab, aT, bR, bS, bT, bU, bV, aU, bW, aV, p, aW, bX, aX, y int32
	var bY, bZ, b0, q, b1, z, b2, b3, r, aY, aZ, A, a0, B, ac, a1 int32
	var a2, ad, b4, a3, a4, a5, a6, ae, C, af, b5, a7, a8, a9, ba, bb int32
	var b6, b7, b8, b9, ca, cb, D, cc, E, bc, cd, f, k, l, ce, cf int32
	var s, bd, be, bf, ag, bg, bh, F, ah, ai, aj, ak, cg, bi, bj, al int32
	var bk, am, bl, bm, an, ao, ap, bn, ch, aq, bo, ar, bp, as, bq, br int32
	var bs, t, u, v, bt, bu, w, bv, ci, cj, bw, bx, ck, cl, cm, cn int32
	var co, cp, by, cq, bz, cr, i int32
	var bA, cs, ct, cu, at, au, cv, cw, G, H, cx, I, bB int64
	bC = m.G0
	c = bC - 32
	m.G0 = c
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bE&24 != 0 {
		goto p
	}
	g = bD
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if J == bG {
		goto a
	}
	d = c + 4
	K = 0
	bH = m.G0
	e = bH - 16
	h = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if bI != 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = aJ << 4
	if aJ != 0 {
		goto s
	}
t:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bP)
	aP = aK + h + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
h:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bR == 1 {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bT == 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(bV) < 2 {
		goto a
	}
v:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU != 0 {
		goto w
	}
	aV = bW
x:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+12)))
	if int32(1)<<(uint(p)%32)&17416 != 0 {
		goto y
	}
	aW = 0
z:
	if aW != 0 {
		goto a
	}
	if 2 <= uint32(p) {
		goto A
	}
B:
	i = 0
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(i)
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	g = 0
	goto q
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if y&257 != 1 {
		D = y
		goto c
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+33)))
	if bY&64 != 0 {
		D = y
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bZ != b0 {
		D = y
		goto c
	}
	q = c + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = b1 + 304
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if b2 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	goto h
g:
	X = base.I32_wrap_i64(int64(uint64(I) >> 32))
	Y = base.I32_wrap_i64(I)
	if Y == 0 {
		goto E
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1 < uint32(bQ) {
		goto F
	}
	aS = 0
G:
	Z = Y
	aa = X
	ab = aS
	goto f
r:
	av = -2
	aw = g * -1640531527
	if uint32(aw) <= 1 {
		goto H
	}
	n = aw & av
I:
	ax = 0
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x == ax {
		Z = K
		aa = K
		ab = ax
		goto f
	}
	bA = *(*int64)(unsafe.Add(a, uint32(h)))
	ay = base.I32_wrap_i64(bA) & 255
	L = int32(uint32(n) >> (uint(ay) % 32))
	az = 2
	N = x + L<<(uint(az)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	aA = 32 - ay
	aB = x + int32(1)<<(uint(aA)%32)<<(uint(az)%32) + L<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto J
	}
	if O&-2 != n {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if g != bJ {
		goto i
	}
	ct = *(*int64)(unsafe.Add(a, uint32(e)+8))
	I = ct
	goto g
H:
	n = av
	goto I
J:
	cs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	I = cs
	goto g
i:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bK)
	aC = -1
	cu = *(*int64)(unsafe.Add(a, uint32(e)))
	P = x
	aD = L
	Q = 1
	R = O
	aE = N
	aF = K
	at = bA
	au = cu
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != 0 {
		j = P
		S = e
		G = at
		H = au
		T = 1
		goto j
	}
	if R == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = R | 1
	cw = *(*int64)(unsafe.Add(a, uint32(h)))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = bL
	S = e + 8
	G = cw
	H = au
	T = 0
j:
	U = (aD + Q) & int32(int64(aC<<(uint(aA)%32))^int64(aC))
	V = j + U<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	if j != 0 {
		goto M
	}
	aG = 0
N:
	aH = j + aG<<2 + U<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		goto O
	}
	aI = S
P:
	*(*int64)(unsafe.Add(a, uint32(e))) = H
	cx = *(*int64)(unsafe.Add(a, uint32(aI)))
	I = cx
	goto g
L:
	cv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	j = P
	S = e
	G = at
	H = cv
	T = 1
	goto j
M:
	aG = int32(1) << (uint(32-base.I32_wrap_i64(G)&255) % 32)
	goto N
k:
	P = j
	aD = U
	Q = Q + 1
	R = W
	aE = V
	aF = T
	at = G
	au = H
	goto K
O:
	if W&-2 != n {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if g != bM {
		goto k
	}
	aI = e + 8
	goto P
s:
	aL = aK
	o = h + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if bN == g {
		goto R
	}
	aN = 16
	aO = aL - aN
	if aO != 0 {
		aL = aO
		o = o + aN
		goto Q
	}
	goto t
R:
	bO = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	goto h
E:
	aR = 0
	Z = aR
	aa = X
	ab = aR
	goto f
F:
	aS = Y
	goto G
u:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if bS != 0 {
		goto v
	}
	goto a
w:
	aV = aU
	goto x
y:
	aW = base.B2i32(uint32(p) <= 14)
	goto z
A:
	if p == 15 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(p == 13)&base.B2i32(J == bX) != 0 {
		goto a
	}
	goto B
c:
	if D&4 == 0 {
		goto S
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if cc == 0 {
		goto C
	}
	E = 1
	bc = l0 + 60
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bc == cd {
		i = E
		goto b
	}
	f = c + 4
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if ce != 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if bu != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(f))) = bB
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ck)
l:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cl == 1 {
		goto W
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cn == 0 {
		i = E
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if uint32(cp) < 2 {
		i = E
		goto b
	}
X:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by != 0 {
		goto Y
	}
	bz = cq
Z:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+12)))
	i = base.B2i32(1 < uint32(cr))
	goto b
m:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b8 != 0 {
		goto aa
	}
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	D = cb
	goto c
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if b3 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(z)+24))
	aY = -2
	aZ = g * -1640531527
	if uint32(aZ) <= 1 {
		goto ac
	}
	A = aZ & aY
ad:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	B = int32(uint32(A) >> (uint(a0) % 32))
	ac = *(*int32)(unsafe.Add(a, uint32(r+B<<2)))
	if ac == 0 {
		goto d
	}
	a1 = 32 - a0
	if r != 0 {
		goto ae
	}
	a2 = 0
af:
	ad = r + a2<<2
	if A == ac&-2 {
		goto ag
	}
ah:
	a3 = -1
	a4 = int32(int64(a3<<(uint(a1)%32)) ^ int64(a3))
	a5 = a4 & (B + 1)
	a6 = *(*int32)(unsafe.Add(a, uint32(r+a5<<2)))
	if a6 == 0 {
		goto d
	}
	ae = 2
	C = a5
	af = a6
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == af&-2 {
		goto aj
	}
ak:
	a7 = (ae + C) & a4
	a8 = *(*int32)(unsafe.Add(a, uint32(r+a7<<2)))
	if a8 != 0 {
		ae = ae + 1
		C = a7
		af = a8
		goto ai
	}
d:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto m
al:
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+5)) = uint16(bb)
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(q)+7)) = uint8(bb)
	b7 = *(*int32)(unsafe.Add(a, uint32(ad+a9<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	goto m
ac:
	A = aY
	goto ad
ae:
	a2 = int32(1) << (uint(a1) % 32)
	goto af
n:
	if 1 < uint32(ba) {
		goto al
	}
	goto d
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad+B<<3)))
	if g == b4 {
		a9 = B
		ba = ac
		goto n
	}
	goto ah
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad+C<<3)))
	if g == b5 {
		a9 = C
		ba = af
		goto n
	}
	goto ak
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b9) < 5 {
		i = 0
		goto b
	}
	goto ab
S:
	i = 1
	goto b
T:
	cf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cf == 0 {
		t = k
		u = k
		v = k
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	be = 32 - bd
	if s != 0 {
		goto am
	}
	bf = 0
an:
	ag = s + bf<<2
	bg = -2
	bh = g * -1640531527
	if uint32(bh) <= 1 {
		goto ao
	}
	F = bh & bg
ap:
	ah = int32(uint32(F) >> (uint(bd) % 32))
	ai = ag + ah<<4
	aj = s + ah<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		t = ai
		u = aj
		v = k
		goto e
	}
	if F == ak&-2 {
		goto aq
	}
ar:
	bi = -1
	bj = int32(int64(bi<<(uint(be)%32)) ^ int64(bi))
	al = bj & (ah + 1)
	bk = ag + al<<4
	am = s + al<<2
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if bl == 0 {
		t = bk
		u = am
		v = k
		goto e
	}
	bm = al
	an = bk
	ao = 2
	ap = bl
	bn = am
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ap&-2 {
		goto at
	}
au:
	aq = (bm + ao) & bj
	bo = ag + aq<<4
	ar = s + aq<<2
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bp != 0 {
		bm = aq
		an = bo
		ao = ao + 1
		ap = bp
		bn = ar
		goto as
	}
	t = bo
	u = ar
	v = k
e:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	goto l
am:
	bf = int32(1) << (uint(be) % 32)
	goto an
ao:
	F = bg
	goto ap
o:
	if 1 < uint32(bq) {
		goto av
	}
	bs = 0
aw:
	t = as
	u = br
	v = bs
	goto e
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if g == cg {
		as = ai
		bq = ak
		br = aj
		goto o
	}
	goto ar
at:
	ch = *(*int32)(unsafe.Add(a, uint32(an)))
	if g == ch {
		as = an
		bq = ap
		br = bn
		goto o
	}
	goto au
av:
	bs = as
	goto aw
U:
	w = l + 8
	bv = bu << 4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if ci == g {
		goto ay
	}
	bw = 16
	bx = bv - bw
	if bx != 0 {
		w = w + bw
		bv = bx
		goto ax
	}
	goto V
ay:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto l
W:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cm != 0 {
		goto X
	}
	i = E
	goto b
Y:
	bz = by
	goto Z
}
func Fn3162(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k, aW, aX, t, G, aY, aZ, a0, a1, a2, a3, e, H, a4, I int32
	var a5, a6, a7, a8, a9, u, ba, bb, bc, bd, be, v, bf, ak, w, bg int32
	var al, c, am, an, bh, bi, p, J, bj, d, i, bk, ao, ap, q, aq int32
	var x, ar, K, as, L, at, au, N, bl, bm, av, O, aw, P, Q, ax int32
	var ay, bn, l, R, S, T, U, az, aA, V, bo, aB, aC, aD, aE, r int32
	var bp, bq, aF, aG, aH, br, aI, aJ, W, X, aK, bs, aL, Y, Z, aa int32
	var aM, bt, aN, bu, bv, aO, aP, bw, bx, by, bz, f, bA, bB, ab, bC int32
	var ac, bD, bE, bF, bG, bH, y, bI, bJ, bK, bL, bM, z, bN, aQ, A int32
	var ad, aR, g, ae, bO, af, bP, bQ, bR, bS, bT, n, bU, bV, bW, bX int32
	var bY, aS, B, aT, h, ag, bZ, ah, b0, b1, b2, b3, b4, o, b5, b6 int32
	var b7, b8, b9, aU, C, j int32
	var aV, ca, cb, cc, ai, aj, cd, ce, D, E, cf, F int64
	s = m.G0
	k = s + -64
	m.G0 = k
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aW == -1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aY&4 != 0 {
		goto v
	}
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = aT + 280
	ag = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if ag == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+140))
	aU = *(*int32)(unsafe.Add(a, uint32(b9+ag<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = ag - 1
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 0
	C = aU
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = C
	j = base.B2i32(C != 0)
a:
	m.G0 = k - -64
	m.StepsLeft = b
	return j
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, aX, 133, k, 2)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
v:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(t)+68)))
	if aZ&6656 != 512 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if a0 == 0 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a1 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a2 == -1 {
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if H == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+140))
	v = *(*int32)(unsafe.Add(a, uint32(be+H<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = H - 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+392)))
	if bf == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ak == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
g:
	base.MemoryFill(m, v, int32(0), int32(393))
	w = v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	if w == 0 {
		goto A
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bg == 0 {
		goto b
	}
	al = 0
	c = s + -28
	am = l0 + 24
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(an)+60))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(an)+68)))
	if bi&6144 != 0 {
		goto B
	}
	p = bh
C:
	J = 0
	bj = m.G0
	d = bj - 16
	i = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+392)))
	if bk != 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = aC << 4
	if aC != 0 {
		goto E
	}
F:
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(br)
	aI = aD + i + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aI
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
i:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bt == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+60))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+68)))
	if bv&6144 != 0 {
		goto G
	}
	aO = bu
H:
	aP = 0
	m.StepsLeft = b - 1
	bw = Fn2726(m, am, l0, c, aO, 5, -1, aP)
	a = m.M
	b = m.StepsLeft
	if bw == aP {
		j = al
		goto a
	}
f:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if bx == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if by == -1 {
		goto I
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if ab == 0 {
		goto J
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+140))
	z = *(*int32)(unsafe.Add(a, uint32(bM+ab<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ab - 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+392)))
	if bN == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aQ == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
j:
	base.MemoryFill(m, z, int32(0), int32(393))
	A = z
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A
	ad = 0
	if A == ad {
		j = ad
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = aR + 280
	ae = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if ae == 0 {
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+140))
	aS = *(*int32)(unsafe.Add(a, uint32(bY+ae<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = ae - 1
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 0
	B = aS
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B
	if B == 0 {
		j = ad
		goto a
	}
	goto w
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, a3, 133, s+-48, 2)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = a4 + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(a5) < uint32(I) {
		goto L
	}
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(a7) < uint32(I) {
		goto N
	}
O:
	m.StepsLeft = b - 1
	u = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		base.MemoryFill(m, u, int32(0), int32(400))
		ba = *(*int32)(unsafe.Add(a, uint32(e)))
		bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(ba+bb<<2))) = u
		bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = bc + 1
		w = u
		goto h
	}
m:
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+73)) = uint8(bd)
	w = 0
	goto h
L:
	m.StepsLeft = b - 1
	a6 = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto m
	}
	goto M
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	a9 = Fn2953(m, e+140, I-a8)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto m
	}
	goto O
A:
	j = 0
	goto a
B:
	p = al
	goto C
c:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	goto i
d:
	W = base.I32_wrap_i64(int64(uint64(F) >> 32))
	X = base.I32_wrap_i64(F)
	if X == 0 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1 < uint32(bs) {
		goto Q
	}
	aL = 0
R:
	Y = X
	Z = W
	aa = aL
	goto c
D:
	ao = -2
	ap = p * -1640531527
	if uint32(ap) <= 1 {
		goto S
	}
	q = ap & ao
T:
	aq = 0
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if x == aq {
		Y = J
		Z = J
		aa = aq
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(i)))
	ar = base.I32_wrap_i64(aV) & 255
	K = int32(uint32(q) >> (uint(ar) % 32))
	as = 2
	L = x + K<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	at = 32 - ar
	au = x + int32(1)<<(uint(at)%32)<<(uint(as)%32) + K<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto U
	}
	if N&-2 != q {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	if p != bl {
		goto n
	}
	cb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	F = cb
	goto d
S:
	q = ao
	goto T
U:
	ca = *(*int64)(unsafe.Add(a, uint32(d)+8))
	F = ca
	goto d
n:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bm)
	av = -1
	cc = *(*int64)(unsafe.Add(a, uint32(d)))
	O = x
	aw = K
	P = 1
	Q = N
	ax = L
	ay = J
	ai = aV
	aj = cc
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != 0 {
		l = O
		R = d
		D = ai
		E = aj
		S = 1
		goto o
	}
	if Q == 1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = Q | 1
	ce = *(*int64)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = bn
	R = d + 8
	D = ce
	E = aj
	S = 0
o:
	T = (aw + P) & int32(int64(av<<(uint(at)%32))^int64(av))
	U = l + T<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	if l != 0 {
		goto X
	}
	az = 0
Y:
	aA = l + az<<2 + T<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		goto Z
	}
	aB = R
aa:
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	cf = *(*int64)(unsafe.Add(a, uint32(aB)))
	F = cf
	goto d
W:
	cd = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = O
	R = d
	D = ai
	E = cd
	S = 1
	goto o
X:
	az = int32(1) << (uint(32-base.I32_wrap_i64(D)&255) % 32)
	goto Y
p:
	O = l
	aw = T
	P = P + 1
	Q = V
	ax = U
	ay = S
	ai = D
	aj = E
	goto V
Z:
	if V&-2 != q {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if p != bo {
		goto p
	}
	aB = d + 8
	goto aa
E:
	aE = aD
	r = i + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if bp == p {
		goto ac
	}
	aG = 16
	aH = aE - aG
	if aH != 0 {
		aE = aH
		r = r + aG
		goto ab
	}
	goto F
ac:
	bq = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	goto i
P:
	aK = 0
	Y = aK
	Z = W
	aa = aK
	goto c
Q:
	aL = X
	goto R
G:
	aO = 0
	goto H
I:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, bz, 133, s+-32, 2)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
J:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = bC + 1
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bD) < uint32(ac) {
		goto ad
	}
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(bF) < uint32(ac) {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	y = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		base.MemoryFill(m, y, int32(0), int32(400))
		bI = *(*int32)(unsafe.Add(a, uint32(f)))
		bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(bI+bJ<<2))) = y
		bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = bK + 1
		A = y
		goto k
	}
q:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+73)) = uint8(bL)
	A = 0
	goto k
ad:
	m.StepsLeft = b - 1
	bE = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto q
	}
	goto ae
af:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	bH = Fn2953(m, f+140, ac-bG)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto q
	}
	goto ag
K:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = bO + 1
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bP) < uint32(af) {
		goto ah
	}
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(bR) < uint32(af) {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	n = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		*(*int64)(unsafe.Add(a, uint32(n)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(n))) = n + 12
		bU = *(*int32)(unsafe.Add(a, uint32(g)))
		bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(bU+bV<<2))) = n
		bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = bW + 1
		B = n
		goto l
	}
r:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+73)) = uint8(bX)
	B = 0
	goto l
ah:
	m.StepsLeft = b - 1
	bQ = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto r
	}
	goto ai
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	bT = Fn2953(m, aR+420, af-bS)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto r
	}
	goto ak
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(b0) < uint32(ah) {
		goto al
	}
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(b2) < uint32(ah) {
		goto an
	}
s:
	m.StepsLeft = b - 1
	o = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		*(*int64)(unsafe.Add(a, uint32(o)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(o))) = o + 12
		b5 = *(*int32)(unsafe.Add(a, uint32(h)))
		b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(b5+b6<<2))) = o
		b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = b7 + 1
		C = o
		goto e
	}
t:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+73)) = uint8(b8)
	C = 0
	goto e
al:
	m.StepsLeft = b - 1
	b1 = Fn2953(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto t
	}
	goto am
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+144))
	m.StepsLeft = b - 1
	b4 = Fn2953(m, aT+420, ah-b3)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto t
	}
	goto s
	goto s
}
func Fn3194(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, J, b, K, L, k, t, N, O, P, u, Q, R, v, S, e int32
	var l, w, T, U, V, x, W, X, y, Y, d, n, z, Z, aa, ab int32
	var ac, ad, A, ae, af, ag, o, ah, B, C, ai, D, aj, h, ak, i int32
	var E, al, am, an, ao, ap, F, p, aq, ar, as, G, H, at, q, j int32
	var au, av, r, aw, s, g, I, ax, ay int32
	f = 0
	m.StepsLeft = c - 1
	J = Fn3192(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if J == f {
		g = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K == 0 {
		goto f
	}
	B = 83
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(C)+33)))
	if int32(uint32(ai&64)>>6) != 0 {
		goto g
	}
	D = 82
h:
	aj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if int32(uint32(aj&256)>>8) != 0 {
		goto i
	}
	h = D
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = i + 5
	if E < 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(an-i) <= 4 {
		goto l
	}
	F = E
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	p = h << 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))))
	if aq&1 != 0 {
		goto n
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = as + i
	*(*int32)(unsafe.Add(a, uint32(G)+1)) = ak
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(h)
	H = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))))
	if 0 <= H {
		j = H
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(at+i)+1)))
	if 3 <= uint32(h-131) {
		goto p
	}
	j = q + 3
b:
	au = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))))
	av = *(*int32)(unsafe.Add(a, uint32(b)+184))
	r = au + (av - j)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
	aw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(aw) < uint32(r) {
		goto q
	}
r:
	s = 1
c:
	if s == 0 {
		g = f
		goto a
	}
d:
	g = 1
a:
	m.StepsLeft = c
	return g
e:
	ax = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+74)) = uint8(ay)
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	L = Fn3016(m, b)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		g = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = k + 1
	if t < 0 {
		I = b
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == N {
		goto s
	}
	u = t
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = 89
	*(*uint8)(unsafe.Add(a, uint32(Q+k))) = uint8(R)
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	S = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(S) < uint32(v) {
		goto u
	}
v:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = l + 2
	if w < 0 {
		I = e
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(T-l) <= 1 {
		goto w
	}
	x = w
x:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = 682
	*(*uint16)(unsafe.Add(a, uint32(W+l))) = uint16(X)
	y = *(*int32)(unsafe.Add(a, uint32(e)+184))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(Y) < uint32(y) {
		goto y
	}
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = n + 1
	if z < 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == ab {
		goto B
	}
	A = z
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = 226
	*(*uint8)(unsafe.Add(a, uint32(ae+n))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+184))
	o = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = o
	ah = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(o) <= uint32(ah) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = o
	goto d
s:
	m.StepsLeft = c - 1
	O = Fn11124(m, b+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		g = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = P + 1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	goto v
w:
	m.StepsLeft = c - 1
	U = Fn11124(m, e+12, 2, 128)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		g = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = V + 2
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = y
	goto z
A:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+74)) = uint8(aa)
	m.StepsLeft = c
	return 0
B:
	m.StepsLeft = c - 1
	ac = Fn11124(m, d+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		g = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = ad + 1
	goto C
g:
	D = B
	goto h
i:
	h = B
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+74)) = uint8(am)
	s = 0
	goto c
l:
	m.StepsLeft = c - 1
	ao = Fn2959(m, b+12, 5)
	a = m.M
	c = m.StepsLeft
	if ao != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
		F = ap + 5
		goto m
	}
	s = 0
	goto c
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ar + 1
	goto o
p:
	if h == 227 {
		j = q
		goto b
	}
	j = q + 2
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	goto r
}
func Fn3227(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bs, bt, bu, bv, bw, d, Q, R, bx, by, bz, n, S, o, T int32
	var bA, p, bB, bC, q, U, bD, V, bE, W, X, Y, bF, bG, Z, aa int32
	var ab, bH, bI, bJ, bK, e, ac, ad, bL, bM, bN, r, ae, s, af, bO int32
	var t, bP, bQ, u, ag, bR, ah, bS, ai, aj, ak, bT, bU, al, am, an int32
	var bV, ao, ap, bW, bX, aq, bY, bZ, b0, b1, b2, f, ar, as, b3, b4 int32
	var b5, v, at, w, au, b6, x, b7, b8, y, av, b9, aw, ca, ax, ay int32
	var az, cb, cc, aA, aB, aC, l, cd, g, aD, aE, ce, cf, cg, z, aF int32
	var A, aG, ch, B, ci, cj, C, aH, ck, aI, cl, aJ, aK, aL, cm, cn int32
	var aM, co, cp, cq, cr, cs, ct, cu, cv, cw, h, aN, aO, cx, cy, cz int32
	var D, aP, E, aQ, cA, F, cB, cC, G, aR, cD, aS, cE, aT, aU, aV int32
	var cF, cG, aW, aX, cH, cI, cJ, cK, cL, i, aY, aZ, cM, cN, cO, H int32
	var a0, I, a1, cP, J, cQ, cR, K, a2, cS, a3, cT, a4, a5, a6, cU int32
	var cV, a7, a8, cW, cX, cY, cZ, c0, j, a9, ba, c1, c2, c3, L, bb int32
	var N, bc, c4, O, c5, c6, P, bd, c7, be, c8, bf, bg, bh, c9, da int32
	var bi, bj, bk, k int32
	var bl, bm, bn, bo, bp, bq, br int64
	c = l0 + 20
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bs == 0 {
		goto w
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aa&7 == 3 {
		goto y
	}
	if ab == 0 {
		goto z
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b2 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bu+16))))
	aa = bv
	goto i
j:
	aa = Z
	goto i
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn10874(m, q, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, n, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == 0 {
		goto D
	}
	n = Q - 1
	S = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(S) <= uint32(n) {
		goto C
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bl = *(*int64)(unsafe.Add(a, uint32(bA+n<<3)))
	p = base.I32_wrap_i64(bl)
	if uint32(T) <= uint32(p) {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+80))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+p*20)+18)))
	if bC&4 == 0 {
		goto E
	}
	W = o
	X = T
F:
	Y = base.I32_wrap_i64(int64(uint64(bl) >> 32))
	if uint32(X) <= uint32(Y) {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)+80))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF+Y*20)+16)))
	Z = bG
	goto j
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if bx == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(R)+80))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by)+16)))
	Z = bz
	goto j
E:
	q = p - 1
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(U) <= uint32(q) {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD+q<<2)))))
	bE = *(*int32)(unsafe.Add(a, uint32(V)+76))
	W = V
	X = bE
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if ab == 0 {
		goto H
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bK != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b
	return 6
l:
	if am&32 == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bV != 0 {
		goto J
	}
	aq = an + 40
K:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	if bY&8 == 0 {
		goto k
	}
	m.StepsLeft = b
	return 7
H:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI+16))))
	am = bJ
	goto l
m:
	am = al
	goto l
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, u, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, r, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == 0 {
		goto N
	}
	r = ac - 1
	ae = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(ae) <= uint32(r) {
		goto M
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(s)+76))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+68))
	bm = *(*int64)(unsafe.Add(a, uint32(bO+r<<3)))
	t = base.I32_wrap_i64(bm)
	if uint32(af) <= uint32(t) {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+80))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+t*20)+18)))
	if bQ&4 == 0 {
		goto O
	}
	ai = s
	aj = af
P:
	ak = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	if uint32(aj) <= uint32(ak) {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bT+ak*20)+16)))
	al = bU
	goto m
N:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if bL == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+16)))
	al = bN
	goto m
O:
	u = t - 1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ag) <= uint32(u) {
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR+u<<2)))))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)+76))
	ai = ah
	aj = bS
	goto P
J:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(an)))
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if uint32(bW) <= uint32(ao) {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	aq = bX + ao*36
	goto K
n:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aB&6 == 2 {
		goto Q
	}
	if aC == 0 {
		goto R
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cw != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b0+16))))
	aB = b1
	goto n
o:
	aB = aA
	goto n
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn10874(m, y, av)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn10874(m, v, at)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar == 0 {
		goto V
	}
	v = ar - 1
	at = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if uint32(at) <= uint32(v) {
		goto U
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(w)+76))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bn = *(*int64)(unsafe.Add(a, uint32(b6+v<<3)))
	x = base.I32_wrap_i64(bn)
	if uint32(au) <= uint32(x) {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+80))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+x*20)+18)))
	if b8&4 == 0 {
		goto W
	}
	ax = w
	ay = au
X:
	az = base.I32_wrap_i64(int64(uint64(bn) >> 32))
	if uint32(ay) <= uint32(az) {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ax)+80))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb+az*20)+16)))
	aA = cc
	goto o
V:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if b3 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(as)+80))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+16)))
	aA = b5
	goto o
W:
	y = x - 1
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(av) <= uint32(y) {
		goto T
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9+y<<2)))))
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	ax = aw
	ay = ca
	goto X
a:
	m.StepsLeft = b
	return k
Q:
	l = 3
	if aC == 0 {
		k = l
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cd != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if aM&32 == 0 {
		k = l
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if co == 0 {
		k = l
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+84))
	if uint32(cp) < uint32(cs) {
		k = l
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn10874(m, C, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn10874(m, z, aF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD == 0 {
		goto ab
	}
	z = aD - 1
	aF = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if uint32(aF) <= uint32(z) {
		goto aa
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+76))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+68))
	bo = *(*int64)(unsafe.Add(a, uint32(ch+z<<3)))
	B = base.I32_wrap_i64(bo)
	if uint32(aG) <= uint32(B) {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)+80))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+B*20)+18)))
	if cj&4 == 0 {
		goto ac
	}
	aJ = A
	aK = aG
ad:
	aL = base.I32_wrap_i64(int64(uint64(bo) >> 32))
	if uint32(aK) <= uint32(aL) {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aJ)+80))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm+aL*20)+16)))
	aM = cn
	goto p
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if ce == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aE)+80))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+16)))
	aM = cg
	goto p
ac:
	C = B - 1
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aH) <= uint32(C) {
		goto Z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ck+C<<2)))))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	aJ = aI
	aK = cl
	goto ad
q:
	if aX&7 == 4 {
		goto ae
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if cH == 0 {
		goto af
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cL != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu+16))))
	aX = cv
	goto q
r:
	aX = aW
	goto q
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn10874(m, G, aR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn10874(m, D, aP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN == 0 {
		goto aj
	}
	D = aN - 1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if uint32(aP) <= uint32(D) {
		goto ai
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+68))
	bp = *(*int64)(unsafe.Add(a, uint32(cA+D<<3)))
	F = base.I32_wrap_i64(bp)
	if uint32(aQ) <= uint32(F) {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)+80))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+F*20)+18)))
	if cC&4 == 0 {
		goto ak
	}
	aT = E
	aU = aQ
al:
	aV = base.I32_wrap_i64(int64(uint64(bp) >> 32))
	if uint32(aU) <= uint32(aV) {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aT)+80))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF+aV*20)+16)))
	aW = cG
	goto r
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if cx == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aO)+80))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+16)))
	aW = cz
	goto r
ak:
	G = F - 1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aR) <= uint32(G) {
		goto ah
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cD+G<<2)))))
	cE = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aT = aS
	aU = cE
	goto al
ae:
	m.StepsLeft = b
	return 8
s:
	if a8&7 == 5 {
		goto am
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if cW == 0 {
		goto an
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c0 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+16))))
	a8 = cK
	goto s
t:
	a8 = a7
	goto s
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	Fn10874(m, K, a2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn10874(m, H, a0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aY == 0 {
		goto ar
	}
	H = aY - 1
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if uint32(a0) <= uint32(H) {
		goto aq
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+76))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+68))
	bq = *(*int64)(unsafe.Add(a, uint32(cP+H<<3)))
	J = base.I32_wrap_i64(bq)
	if uint32(a1) <= uint32(J) {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+80))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+J*20)+18)))
	if cR&4 == 0 {
		goto as
	}
	a4 = I
	a5 = a1
at:
	a6 = base.I32_wrap_i64(int64(uint64(bq) >> 32))
	if uint32(a5) <= uint32(a6) {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+80))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU+a6*20)+16)))
	a7 = cV
	goto t
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if cM == 0 {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)+80))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+16)))
	a7 = cO
	goto t
as:
	K = J - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(a2) <= uint32(K) {
		goto ap
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cS+K<<2)))))
	cT = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	a4 = a3
	a5 = cT
	goto at
am:
	m.StepsLeft = b
	return 9
u:
	if bj&7 == 1 {
		goto au
	}
	bk = 1
av:
	k = bk
	goto a
an:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY+16))))
	bj = cZ
	goto u
v:
	bj = bi
	goto u
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn10874(m, P, bd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn10874(m, L, bb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a9 == 0 {
		goto ay
	}
	L = a9 - 1
	bb = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if uint32(bb) <= uint32(L) {
		goto ax
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+76))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	br = *(*int64)(unsafe.Add(a, uint32(c4+L<<3)))
	O = base.I32_wrap_i64(br)
	if uint32(bc) <= uint32(O) {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+80))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+O*20)+18)))
	if c6&4 == 0 {
		goto az
	}
	bf = N
	bg = bc
aA:
	bh = base.I32_wrap_i64(int64(uint64(br) >> 32))
	if uint32(bg) <= uint32(bh) {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)+80))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c9+bh*20)+16)))
	bi = da
	goto v
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+76))
	if c1 == 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+80))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+16)))
	bi = c3
	goto v
az:
	P = O - 1
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bd) <= uint32(P) {
		goto aw
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7+P<<2)))))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)+76))
	bf = be
	bg = c8
	goto aA
au:
	bk = 2
	goto av
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, U, c, s, V, t, n, u, W, v, X, w, x, Y, Z, aa int32
	var y, ab, z, j, ac, k, ad, A, ae, af, ag, B, ah, ai, C, aj int32
	var ak, al, D, am, h, E, an, ao, e, F, ap, aq, o, ar, as, at int32
	var au, av, aw, ax, ay, i, az, p, aA, G, f, aB, d, aC, H, aD int32
	var aE, aF, aG, I, J, aH, K, aI, aJ, aK, q, L, g, N, O, r int32
	var aL, aM, aN, aO, P, aP, aQ int32
	var Q, R, S, T int64
	l = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	t = int32(uint32(s&16384) >> 14)
	n = c + 28
	if int32(uint32(s&32768)>>15) == l {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = z + 72
	ac = *(*int32)(unsafe.Add(a, uint32(z)+72))
	k = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+536))
	if ai != 0 {
		goto g
	}
	C = 0
	m.StepsLeft = b - 1
	aj = Fn6632(m, l0, j, 67, 1)
	a = m.M
	b = m.StepsLeft
	if aj == C {
		h = C
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	D = al
h:
	am = *(*int32)(unsafe.Add(a, uint32(D)+540))
	h = am
a:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	E = base.B2i32(h != 0)
i:
	if E != 0 {
		goto j
	}
	P = l
k:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	m.G0 = c + 32
	m.StepsLeft = b
	return P
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if t == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	W = *(*int32)(unsafe.Add(a, uint32(u)+72))
	v = *(*int32)(unsafe.Add(a, uint32(W+56)))
	X = *(*int32)(unsafe.Add(a, uint32(v)+520))
	if X != 0 {
		goto n
	}
	w = 0
	x = u + 72
	m.StepsLeft = b - 1
	Y = Fn6632(m, l0, x, 65, 1)
	a = m.M
	b = m.StepsLeft
	if Y == w {
		h = w
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+56)))
	y = aa
o:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+524))
	h = ab
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	E = 1
	goto i
n:
	y = v
	goto o
f:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+528))
	if ad != 0 {
		goto p
	}
	A = 0
	m.StepsLeft = b - 1
	ae = Fn6632(m, l0, j, 66, 1)
	a = m.M
	b = m.StepsLeft
	if ae == A {
		h = A
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+56)))
	B = ag
q:
	ah = *(*int32)(unsafe.Add(a, uint32(B)+532))
	h = ah
	goto a
p:
	B = k
	goto q
g:
	D = k
	goto h
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto r
	}
s:
	p = 0
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+32)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	f = int32(uint32(an)>>3) & 1
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == p {
		goto t
	}
	if base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(f)%32))&1 == 0)|base.B2i32(28 <= uint32(f)) != 0 {
		goto u
	}
	if f != 0 {
		goto v
	}
	K = 25515568
w:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	aK = Fn5881(m, l0, K, aI, H, aJ, 0)
	a = m.M
	b = m.StepsLeft
	q = aK
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	if q != 0 {
		goto c
	}
	r = 0
d:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	m.G0 = d + 32
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	P = r
	goto k
r:
	if e&-268435456 == 268435456 {
		goto y
	}
	o = e & -268238848
	if o != 537001984 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	i = aw + e&65535<<2
b:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	goto s
y:
	F = e & 268435455
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ap) <= uint32(F) {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = aq + F<<2
	goto b
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	i = ay + e&255<<2 + 17408
	goto b
z:
	if o == 536936448 {
		at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[9])))
		i = au + e&255<<2 + 16384
		goto b
	}
	if o != 536870912 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	i = as + e&65535<<2
	goto b
c:
	L = 0
	m.StepsLeft = b - 1
	g = Fn3237(m, l0, f, 1, d+20)
	a = m.M
	b = m.StepsLeft
	if g == L {
		r = L
		goto d
	}
	if f == 1 {
		goto B
	}
	N = G
C:
	Q = base.I64_extend_i32_u(N&65535 | aA<<16)
	*(*int64)(unsafe.Add(a, uint32(g+16))) = Q | -541165879296
	if base.B2i32(Q&96 == 0) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(p)
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, d+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 0
E:
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if O != 0 {
		goto F
	}
G:
	r = g
	goto d
u:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+56)))
	aG = base.B2i32(f == 1)
	if f == 1 {
		goto H
	}
	I = 904
I:
	J = *(*int32)(unsafe.Add(a, uint32(aF+I)))
	if J != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aH = Fn6768(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	q = aH
	goto x
H:
	I = 908
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	goto c
v:
	K = 25515592
	goto w
B:
	N = G | 8
	goto C
D:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(g+32))) = R
	S = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if S == R {
		goto K
	}
	T = S | -498216206336
L:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, d+24)
	a = m.M
	b = m.StepsLeft
	goto E
K:
	T = -532575944704
	goto L
F:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(O) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, g, 3, d+24)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, e, u, c, f, g, h, D, b, i, v, w, x, j, k, y int32
	var z, l, n, A, o, p, B, d, q, r, s, C, E, F int32
	t = 0
	e = l1 & 255
	u = l1 & 224
	if u == 192 {
		goto d
	}
	if e&240 == 224 {
		goto e
	}
	if e&248 != 240 {
		goto f
	}
	c = 3
	f = 65536
	g = t
	h = 7
c:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= D-b {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - 1
	return
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + (c ^ -1)
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F - 1
	return
d:
	c = 1
	f = 128
	g = t
	h = 31
	goto c
e:
	c = 2
	f = 2048
	g = 1
	h = 15
	goto c
a:
	if base.B2i32(base.B2i32(r&32736 != 864)&base.B2i32(uint32(q) <= 1114111) == 0)|base.B2i32(uint32(d) < uint32(f)) != 0 {
		goto h
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(C)
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(C)
	return
i:
	B = l << 6
	d = B | A&63
	q = B
	r = l
	s = n
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + o
	return
j:
	w = e & h
	x = w << 6
	j = x | v&63
	if u == 192 {
		goto k
	}
	k = b + 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < y {
		o = k
		p = -3
		goto b
	}
	z = j << 6
	l = z | y&63
	if g != 0 {
		goto l
	}
	n = b + 3
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if A <= -65 {
		goto i
	}
	o = n
	p = -4
	goto b
g:
	i = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	v = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if v < -64 {
		goto j
	}
	o = i
	p = -2
	goto b
k:
	d = j
	q = x
	r = w
	s = i
	goto a
l:
	d = l
	q = z
	r = j
	s = k
	goto a
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, B, C, D, ag, E, q, r, F, ah, ai, G, s, d, e, b int32
	var t, aj, H, h, I, J, ak, al, K, L, i, N, O, P, f, Q int32
	var R, am, S, an, ao, g, u, ap, T, U, v, V, w, x, W, aq int32
	var ar, as, X, j, Y, Z, aa, ab, ac, k, ad, l, ae, y, at, af int32
	var z, au, n, av, aw, o, ax, ay, p, az int32
	if uint32(l2) < 32 {
		goto d
	}
	au = m.G0
	n = au - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(uint32(l2) >> 5)
	m.StepsLeft = c - 1
	av = Fn10873(m, 8584077, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = av
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G0
	p = ay - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	m.StepsLeft = c - 1
	az = Fn10873(m, 8584077, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = az
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = m.G0
	o = aw - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	m.StepsLeft = c - 1
	ax = Fn10873(m, 8584077, o)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ax
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = -1
	B = A << (uint(l2) % 32)
	if l4 != 0 {
		goto k
	}
	C = 96
l:
	D = l0 + C
	ag = *(*int32)(unsafe.Add(a, uint32(D)+68))
	E = B & ag
	if E != 0 {
		goto m
	}
	q = -1
n:
	if uint32(l3) < uint32(q) {
		goto o
	}
	r = q
p:
	if l4|base.B2i32(r != -1) == 0 {
		goto q
	}
	d = r
	e = D
r:
	if d == -1 {
		goto s
	}
	if 17 <= uint32(d) {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aj == 1 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + t
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = b - ao + 16
	if int32(uint32(g)>>(uint(d-base.B2i32(7 < uint32(d))+5)%32)) != 0 {
		goto a
	}
	if 17 <= uint32(d) {
		goto v
	}
	u = e + d<<2
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if ap == b {
		goto w
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = -2
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(v&V))) = w | v&x
	*(*int32)(unsafe.Add(a, uint32(w&V)+4)) = v | w&x
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	W = x << (uint(d) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if aq != 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+68))
	X = as & int32(int64(W)^int64(int32(-1)))
z:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = X
	if uint32(g) < 32 {
		goto a
	}
	if 8 <= uint32(d) {
		goto A
	}
B:
	j = 26 - base.I32_clz(g|1)
	if uint32(d) <= 7 {
		goto C
	}
	aa = 16
	if uint32(aa) <= uint32(j) {
		goto D
	}
	ab = j
E:
	ac = ab + 1
	if 2097152 <= uint32(g) {
		goto F
	}
	k = ac
b:
	ad = e + k<<2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	if l == 0 {
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(y&-2))) = y&1 | b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
H:
	*(*int32)(unsafe.Add(a, uint32(ad))) = b
	at = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = int32(int64(at) | int64(int32(1)<<(uint(k)%32)))
a:
	z = t
c:
	m.StepsLeft = c
	return z
k:
	C = 24
	goto l
m:
	q = base.I32_ctz(E)
	goto n
o:
	r = A
	goto p
q:
	F = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if ah != 1 {
		z = F
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	G = ai & B
	if G != 0 {
		goto I
	}
	s = -1
J:
	if uint32(l3) < uint32(s) {
		z = F
		goto c
	}
	d = s
	e = l0 + 24
	goto r
I:
	s = base.I32_ctz(G)
	goto J
s:
	m.StepsLeft = c
	return 0
t:
	H = t + 4095
	h = H & -4096
	if h == 0 {
		goto i
	}
	I = b & -4096
	if I == h {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[24]))
	ak = base.I32_rem_u_s(h, J)
	if ak != 0 {
		goto g
	}
	al = base.I32_rem_u_s(I-h, J)
	if al != 0 {
		goto f
	}
	K = b & -1048576
	L = 12
	i = int32(uint32(H-K) >> (uint(L) % 32))
	N = int32(uint32(b)>>(uint(L)%32)) & 255
	if i != N {
		goto K
	}
L:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(an)
	goto u
K:
	O = 256
	if uint32(i) <= uint32(O) {
		goto M
	}
	P = i
N:
	f = i
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = int32(uint32(f) >> 5)
	if f == P {
		goto e
	}
	R = K + 160 + Q<<2
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = am & base.I32_rotl(int32(-2), f)
	S = f + 1
	if N != S {
		f = S
		goto O
	}
	goto L
M:
	P = O
	goto N
F:
	m.StepsLeft = c - 1
	Fn10874(m, ac, 17)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	af = 17
	m.StepsLeft = c - 1
	Fn10874(m, af, af)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T&1 != 0 {
		goto P
	}
	U = T & -2
Q:
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	goto x
P:
	U = 0
	goto Q
y:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+68))
	X = int32(int64(ar) | int64(W))
	goto z
A:
	if 1044479 < uint32(g) {
		k = 16
		goto b
	}
	goto B
C:
	Y = 7
	if uint32(Y) <= uint32(j) {
		goto R
	}
	Z = j
S:
	k = Z
	goto b
R:
	Z = Y
	goto S
D:
	ab = aa
	goto E
G:
	ae = b | 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	goto H
}
func Fn3816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, n, o, g, p, D, q, h, i, r, s, t, E, F int32
	var G, u, H, v, I, c, J, K, j, k, L, N, w, O int32
	var x, d, e, y, f, l, P, z int64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if A != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	o = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.I32_wrap_i64(x)&1 == n {
		goto d
	}
	p = 0
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(D)
	q = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	h = p
	i = q
f:
	if i == h {
		j = i
		k = 1
		goto b
	}
	r = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, t, l1)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if G == 0 {
		goto j
	}
	if u == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = base.I64_extend_i32_u(v)
	c = v
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if 63 < uint32(c) {
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(I)))
	z = 1
	if int64(uint64(P)>>(uint(l)%64))&z == 0 {
		l = l + z
		c = c + 1
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if J != c {
		r = c
		goto g
	}
	j = c
	k = 1
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if L == j {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return k
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = B
	i = C
	goto f
d:
	d = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int64(uint64(x) >> (uint(d) % 64))
	if e&2 != 0 {
		goto t
	}
	if e&4 != 0 {
		goto u
	}
	if e&8 == 0 {
		goto v
	}
	f = d + 3
a:
	g = base.I32_wrap_i64(f)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	p = g
	goto e
t:
	f = d + 1
	goto a
u:
	f = d + 2
	goto a
v:
	if d == 60 {
		g = 64
		goto w
	}
	y = d + 4
	if e&16 == 0 {
		d = y
		goto s
	}
	f = y
	goto a
j:
	if u == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = K
	k = 0
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	goto i
n:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(N)
	goto o
p:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(O)
	goto q
}
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, F, n, g, S, T, h, o, p, q, U, V, r, c, i int32
	var W, X, j, s, t, u, Y, Z, v, G, w, H, I, J, aa, f int32
	var k, ab, ac, l, x, y, z, ad, ae, A, B, K, L, af, N, O int32
	var ag, C, ah, d, D, ai, aj, e, E, ak int32
	var P int64
	Q = l2
	R = l4
	F = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+17)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l3
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25407456
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(S) <= 11 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = (0-o)&7 + o
	q = p + 12
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(U) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	if p != 0 {
		c = p
		goto g
	}
a:
	m.StepsLeft = b - 1
	V = Fn2611(m, g, 12)
	a = m.M
	b = m.StepsLeft
	r = V
h:
	if r == 0 {
		goto i
	}
	c = r
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(W) <= 11 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = (0-s)&7 + s
	u = t + 12
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(Y) < uint32(u))|base.B2i32(uint32(u) < uint32(s)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	if t != 0 {
		G = t
		goto k
	}
b:
	m.StepsLeft = b - 1
	Z = Fn2611(m, i, 12)
	a = m.M
	b = m.StepsLeft
	v = Z
l:
	if v == 0 {
		goto m
	}
	G = v
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w < H {
		goto n
	}
	I = 1
	J = H<<(uint(I)%32) | I
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = base.I64_extend_i32_u(J) * 12
	if base.I32_wrap_i64(int64(uint64(P)>>32)) != 0 {
		goto c
	}
	f = base.I32_wrap_i64(P)
	if f < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(ab) < uint32(f) {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = (0-x)&7 + x
	z = y + f
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ad) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	if y != 0 {
		B = y
		goto p
	}
d:
	m.StepsLeft = b - 1
	ae = Fn2611(m, k, f)
	a = m.M
	b = m.StepsLeft
	A = ae
q:
	if A == 0 {
		goto r
	}
	B = A
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= 0 {
		goto e
	}
	L = K * 12
	if L == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, B, af, L)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	O = N
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ag + O*12
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	m.StepsLeft = b
	return l0
m:
	aj = m.G0
	e = aj - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8398187
	E = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, E, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, ak, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = E
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = m.G0
	d = ah - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	D = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, D, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, ai, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = D
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	T = Fn2612(m, g, 12)
	a = m.M
	b = m.StepsLeft
	r = T
	goto h
j:
	m.StepsLeft = b - 1
	X = Fn2612(m, i, 12)
	a = m.M
	b = m.StepsLeft
	v = X
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	O = w
	goto s
r:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	ac = Fn2612(m, k, f)
	a = m.M
	b = m.StepsLeft
	A = ac
	goto q
}
func Fn4304(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, h, n, o, aC, aD, p, A, B, C, aE, aF, D, c, aG, E int32
	var F, aH, af, G, ag, aI, aJ, ah, ai, H, I, aj, aK, aL, J, q int32
	var aM, aN, r, K, L, N, aO, aP, O, e, s, aQ, ak, aR, al, am int32
	var P, Q, an, aS, aT, R, aU, ao, S, ap, aV, aq, T, aW, ar, d int32
	var aX, as, at, t, u, aY, aZ, v, U, V, W, a0, a1, i, a2, au int32
	var a3, X, av, aw, j, Y, w, x, a4, a5, y, Z, aa, ab, a6, a7 int32
	var k, ax, ay, l, a8, az, ac, aA, a9, z, ba, bb, f, ad, bc, bd int32
	var be, g, ae, bf int32
	aB = m.G0
	h = aB - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(aC) <= 11 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	B = (0-A)&7 + A
	C = B + 12
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(aE) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	if B != 0 {
		c = B
		goto l
	}
b:
	m.StepsLeft = b - 1
	aF = Fn2611(m, o, 12)
	a = m.M
	b = m.StepsLeft
	D = aF
m:
	if D == 0 {
		goto n
	}
	c = D
l:
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	E = *(*int32)(unsafe.Add(a, uint32(h+8)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F < E {
		goto o
	}
	af = 0
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G < ag {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = 1
	ai = ag<<(uint(ah)%32) | ah
	m.StepsLeft = b - 1
	H = Fn11164(m, aJ, ai, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < I {
		goto r
	}
	J = I
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	*(*int64)(unsafe.Add(a, uint32(H+J<<3))) = base.I64_extend_i32_u(l1) * 4294967297
t:
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aM) <= 15 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	L = (0-K)&7 + K
	N = L + 16
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aO) < uint32(N))|base.B2i32(uint32(N) < uint32(K)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = N
	if L != 0 {
		e = L
		goto v
	}
c:
	m.StepsLeft = b - 1
	aP = Fn2611(m, q, 16)
	a = m.M
	b = m.StepsLeft
	O = aP
w:
	if O == 0 {
		goto x
	}
	e = O
v:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 25409020
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ == s {
		goto y
	}
	S = s
z:
	if S&21 != 4 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ap {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S | 16
d:
	m.StepsLeft = b - 1
	Fn4274(m, l0)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX == as {
		goto C
	}
	az = as
D:
	ac = az + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	if ac != 0 {
		goto E
	}
	aA = 0
	a9 = m.G0
	z = a9 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	m.StepsLeft = b - 1
	ba = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ba
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	aD = Fn2612(m, o, 12)
	a = m.M
	b = m.StepsLeft
	D = aD
	goto m
o:
	m.StepsLeft = b - 1
	aH = Fn4037(m, aG, E)
	a = m.M
	b = m.StepsLeft
	af = aH
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(aI+G<<3))) = base.I64_extend_i32_u(l1) * 4294967297
	goto t
r:
	aj = I << 3
	if aj != 0 {
		goto F
	}
G:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = aL
	goto s
F:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, H, aK, aj)
	goto G
x:
	be = m.G0
	g = be - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	ae = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, ae, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	bf = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, bf, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ae
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	aN = Fn2612(m, q, 16)
	a = m.M
	b = m.StepsLeft
	O = aN
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < ak {
		goto H
	}
	al = 1
	am = ak<<(uint(al)%32) | al
	m.StepsLeft = b - 1
	P = Fn4037(m, n, am)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < Q {
		goto I
	}
	R = Q
J:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R + 1
	*(*int64)(unsafe.Add(a, uint32(P+R<<3))) = 4785070309113856
K:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = aU ^ 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	S = ao
	goto z
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = 4785070309113856
	goto K
I:
	an = Q << 3
	if an != 0 {
		goto L
	}
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = aT
	goto J
L:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, P, aS, an)
	goto M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = ap
	T = aV
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(aW) < 65536 {
		goto d
	}
	ar = aq - 1
	if ar != 0 {
		aq = ar
		T = T + 8
		goto N
	}
	goto B
E:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+ac<<2-4))) = e
	m.G0 = h + 16
	m.StepsLeft = b
	return
O:
	bb = m.G0
	f = bb - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8487058
	ad = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, ad, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, bc, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ad
	base.Wasm_trap_unreachable()
	for {
	}
C:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at != d+16 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(aY) <= 63 {
		goto Q
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	V = (0-U)&7 + U
	W = V - -64
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(a0) < uint32(W))|base.B2i32(uint32(W) < uint32(U)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = W
	if V != 0 {
		i = V
		goto f
	}
e:
	m.StepsLeft = b - 1
	a1 = Fn2611(m, u, 64)
	a = m.M
	b = m.StepsLeft
	i = a1
f:
	if i == 0 {
		goto R
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = a2 << 2
	if au != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	l = 1
a:
	if l == 0 {
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = a8
	goto D
g:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = j << 2
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(a4) < uint32(w) {
		goto U
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = (0-Z)&7 + Z
	ab = aa + w
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(a6) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ab
	if aa != 0 {
		k = aa
		goto i
	}
h:
	m.StepsLeft = b - 1
	a7 = Fn2611(m, x, w)
	a = m.M
	b = m.StepsLeft
	k = a7
i:
	if k == 0 {
		goto V
	}
	if Y == 0 {
		goto j
	}
	if uint32(j) < uint32(Y) {
		goto W
	}
	ax = Y
X:
	ay = ax << 2
	if ay == 0 {
		goto j
	}
	base.MemoryCopy(m, k, at, ay)
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = 1
	goto a
Y:
	X = 1
	av = 3
	aw = t << (uint(av) % 32)
	j = t<<(uint(X)%32) | base.B2i32(uint32(av) < uint32(X<<(uint(0-base.I32_clz(aw-X))%32)-aw))
	goto g
P:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		j = 1
		goto g
	}
	if uint32(t) <= 268435455 {
		goto Y
	}
	l = 0
	goto a
Q:
	m.StepsLeft = b - 1
	aZ = Fn2612(m, u, 64)
	a = m.M
	b = m.StepsLeft
	i = aZ
	goto f
R:
	l = 0
	goto a
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, i, a3, au)
	goto T
U:
	m.StepsLeft = b - 1
	a5 = Fn2612(m, x, w)
	a = m.M
	b = m.StepsLeft
	k = a5
	goto i
V:
	l = 0
	goto a
W:
	ax = j
	goto X
}
func Fn4305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, H, I, J, K, L, c, d, N, e, q, r, O, s, P, Q int32
	var f, t, u, g, R, S, T, h, U, V, v, W, X, Y, Z, w int32
	var x, aa, ab, i, ac, j, y, ad, z, ae, A, B, k, C, af, D int32
	var E, l, n, F, ag, ah, o, G, ai, aj int32
	p = 129
	if l2&p != p {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H|I != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if J&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8711(m, l0)
	a = m.M
	b = m.StepsLeft
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K|L != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto a
	}
	if d <= 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N == 0 {
		goto d
	}
	e = 0
	q = d
	r = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(O+e)))
	if s != 0 {
		goto f
	}
	f = q
g:
	t = r + 1
	if t < f {
		e = e + 4
		q = f
		r = t
		goto e
	}
d:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == u {
		goto a
	}
	if g != 25542640 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	if l1 != 0 {
		goto j
	}
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 2 <= ac {
		goto l
	}
m:
	m.StepsLeft = b
	return
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = Q
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R|S != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if T&1 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Y = Fn8667(m, l0, X+1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = Z << 2
	if w != 0 {
		goto o
	}
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab + 1
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto b
	}
	if i != 25542640 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
b:
	goto k
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = V<<2 - 4
	if v != 0 {
		goto t
	}
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W - 1
	goto q
t:
	base.MemoryCopy(m, h, h+4, v)
	goto u
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, x+4, x, w)
	goto p
r:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto s
l:
	j = 4
	y = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = ad + j
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	B = *(*int32)(unsafe.Add(a, uint32(z-4)))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if k < C {
		goto w
	}
	D = 1
	E = C<<(uint(D)%32) | D
	m.StepsLeft = b - 1
	l = Fn11164(m, l4, E, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < n {
		goto x
	}
	o = n
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = o + 1
	*(*int64)(unsafe.Add(a, uint32(l+o<<3))) = base.I64_extend_i32_u(B) | base.I64_extend_i32_u(A)<<32
z:
	G = y + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = base.I32_div_s(ai, int32(2))
	if G < aj {
		j = j + 8
		y = G
		goto v
	}
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k + 1
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(af+k<<3))) = base.I64_extend_i32_u(B) | base.I64_extend_i32_u(A)<<32
	goto z
x:
	F = n << 3
	if F != 0 {
		goto A
	}
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, l, ag, F)
	goto B
}
func Fn4315(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, w, av, x, y, z, d, aw, A, ax, s, ay, az, aA, e, B int32
	var C, D, E, aB, t, F, G, H, I, J, K, L, aC, j, aD, N int32
	var O, P, f, Q, R, S, T, U, V, W, X, Y, Z, aa, u, ab int32
	var r, ac, ad, aE, v, aF, ae, c, aG, k, aH, l, af, ag, ah, aI int32
	var ai, aJ, aK, aL, aM, n, o, aj, ak, al, aN, am, aO, aP, aQ, aR int32
	var p, q, an, ao, ap, aS, aq, aT, aU, aV, g, ar, h, as, i, at int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = w
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = av
	x = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = l0 + 24
	if y != z {
		d = y
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			A = d - 32
			ax = *(*int32)(unsafe.Add(a, uint32(A)))
			s = *(*int32)(unsafe.Add(a, uint32(ax)+4))
			if s&3 != 0 {
			} else {
				ay = int32(*(*uint8)(unsafe.Add(a, uint32(s)+37)))
				if ay != 3 {
				} else {
					az = 0
					*(*uint8)(unsafe.Add(a, uint32(s)+37)) = uint8(az)
				}
			}
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2632)))
			if aA != 0 {
				e = d + 2596
				*(*int32)(unsafe.Add(a, uint32(e))) = 25412780
				B = *(*int32)(unsafe.Add(a, uint32(e)+24))
				if B != 0 {
					m.StepsLeft = b - 1
					Fn964(m, B)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
				C = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if C != 12 {
					m.StepsLeft = b - 1
					Fn1062(m, C)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = 12
				} else {
				}
				D = *(*int32)(unsafe.Add(a, uint32(e)+32))
				E = 0
				*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
				if D == E {
					aB = 0
					*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aB)
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, D)
					a = m.M
					b = m.StepsLeft
					t = 0
					*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(t)
					F = *(*int32)(unsafe.Add(a, uint32(e)+32))
					*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
					if F == t {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, F)
						a = m.M
						b = m.StepsLeft
					}
				}
				G = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if G != 12 {
					m.StepsLeft = b - 1
					Fn1062(m, G)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				H = *(*int32)(unsafe.Add(a, uint32(d)+2576))
				if H != 8 {
					m.StepsLeft = b - 1
					Fn1062(m, H)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				I = *(*int32)(unsafe.Add(a, uint32(d)+2436))
				if I != d+2448 {
					m.StepsLeft = b - 1
					Fn1062(m, I)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				J = *(*int32)(unsafe.Add(a, uint32(d)+2168))
				if J != d+2180 {
					m.StepsLeft = b - 1
					Fn1062(m, J)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				K = *(*int32)(unsafe.Add(a, uint32(d)+2092))
				if K != d+2104 {
					m.StepsLeft = b - 1
					Fn1062(m, K)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				L = *(*int32)(unsafe.Add(a, uint32(d)+1944))
				if L != d+1956 {
					m.StepsLeft = b - 1
					Fn1062(m, L)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				aC = 0
				*(*uint8)(unsafe.Add(a, uint32(d)+2632)) = uint8(aC)
			} else {
			}
			if aw != 0 {
				j = 0
			} else {
				j = A
			}
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1904)))
			if aD != 0 {
				N = *(*int32)(unsafe.Add(a, uint32(d)+1856))
				if N != 4 {
					m.StepsLeft = b - 1
					Fn1062(m, N)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				O = *(*int32)(unsafe.Add(a, uint32(d)+1364))
				if O != j+1408 {
					m.StepsLeft = b - 1
					Fn1062(m, O)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				P = *(*int32)(unsafe.Add(a, uint32(d)+860))
				if P != j+904 {
					m.StepsLeft = b - 1
					Fn1062(m, P)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				f = d + 16
				Q = *(*int32)(unsafe.Add(a, uint32(f)+828))
				if Q != 8 {
					m.StepsLeft = b - 1
					Fn1062(m, Q)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				R = *(*int32)(unsafe.Add(a, uint32(f)+816))
				if R != 4 {
					m.StepsLeft = b - 1
					Fn1062(m, R)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				S = *(*int32)(unsafe.Add(a, uint32(f)+804))
				if S != 4 {
					m.StepsLeft = b - 1
					Fn1062(m, S)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				T = *(*int32)(unsafe.Add(a, uint32(f)+792))
				if T != 8 {
					m.StepsLeft = b - 1
					Fn1062(m, T)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				U = *(*int32)(unsafe.Add(a, uint32(f)+780))
				if U != 16 {
					m.StepsLeft = b - 1
					Fn1062(m, U)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				V = *(*int32)(unsafe.Add(a, uint32(f)+768))
				if V != 8 {
					m.StepsLeft = b - 1
					Fn1062(m, V)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn4726(m, d+112)
				a = m.M
				b = m.StepsLeft
				W = *(*int32)(unsafe.Add(a, uint32(f)+80))
				if W != 4 {
					m.StepsLeft = b - 1
					Fn1062(m, W)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				X = *(*int32)(unsafe.Add(a, uint32(f)+64))
				if X != 0 {
					m.StepsLeft = b - 1
					Fn1062(m, X)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				Y = *(*int32)(unsafe.Add(a, uint32(f)+40))
				if Y != 4 {
					m.StepsLeft = b - 1
					Fn1062(m, Y)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				Z = *(*int32)(unsafe.Add(a, uint32(f)+28))
				if Z != 4 {
					m.StepsLeft = b - 1
					Fn1062(m, Z)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
				if aa != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, aa)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				u = *(*int32)(unsafe.Add(a, uint32(f)))
				ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
				if ab != 0 {
					r = u
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						ac = *(*int32)(unsafe.Add(a, uint32(r)))
						if ac != r+12 {
							m.StepsLeft = b - 1
							Fn1062(m, ac)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						ad = r + 28
						if uint32(ad) < uint32(u+ab*28) {
							r = ad
							continue
						}
						break
						break
					}
					aE = *(*int32)(unsafe.Add(a, uint32(f)))
					v = aE
				} else {
					v = u
				}
				if v != 28 {
					m.StepsLeft = b - 1
					Fn1062(m, v)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				aF = 0
				*(*uint8)(unsafe.Add(a, uint32(j)+1904)) = uint8(aF)
			} else {
			}
			ae = *(*int32)(unsafe.Add(a, uint32(d)))
			if ae != z {
				d = ae
				continue
			}
			break
			break
		}
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		aG = m.G0
		k = aG - 16
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
		aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if aH != 0 {
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				af = 0
				*(*int32)(unsafe.Add(a, uint32(c))) = af
				ag = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = af
				ah = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = ag
				if ah != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, ah)
					a = m.M
					b = m.StepsLeft
					aI = *(*int32)(unsafe.Add(a, uint32(c)))
					ai = aI
				} else {
					ai = ag
				}
				if ai == 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
				} else {
				}
				aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
				aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+36)) = aJ + (l - aK)
				*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, l)
				a = m.M
				b = m.StepsLeft
				aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if aL != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if aM != 0 {
			n = c + 8
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				o = *(*int32)(unsafe.Add(a, uint32(n)))
				aj = 0
				*(*int32)(unsafe.Add(a, uint32(n))) = aj
				ak = *(*int32)(unsafe.Add(a, uint32(o)))
				*(*int32)(unsafe.Add(a, uint32(o))) = aj
				al = *(*int32)(unsafe.Add(a, uint32(n)))
				*(*int32)(unsafe.Add(a, uint32(n))) = ak
				if al != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, al)
					a = m.M
					b = m.StepsLeft
					aN = *(*int32)(unsafe.Add(a, uint32(n)))
					am = aN
				} else {
					am = ak
				}
				if am == 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
				} else {
				}
				aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
				aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+36)) = aO + (o - aP)
				*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, o)
				a = m.M
				b = m.StepsLeft
				aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if aQ != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if aR != 0 {
			p = c + 16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				q = *(*int32)(unsafe.Add(a, uint32(p)))
				an = 0
				*(*int32)(unsafe.Add(a, uint32(p))) = an
				ao = *(*int32)(unsafe.Add(a, uint32(q)))
				*(*int32)(unsafe.Add(a, uint32(q))) = an
				ap = *(*int32)(unsafe.Add(a, uint32(p)))
				*(*int32)(unsafe.Add(a, uint32(p))) = ao
				if ap != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, ap)
					a = m.M
					b = m.StepsLeft
					aS = *(*int32)(unsafe.Add(a, uint32(p)))
					aq = aS
				} else {
					aq = ao
				}
				if aq == 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
				} else {
				}
				aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
				aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT + (q - aU)
				*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, q)
				a = m.M
				b = m.StepsLeft
				aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
				if aV != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		m.G0 = k + 16
		g = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
		if g != 0 {
			if g != 0 {
				*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
				ar = *(*int32)(unsafe.Add(a, uint32(g)))
				*(*int32)(unsafe.Add(a, uint32(g))) = 0
				if ar != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, ar)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
		} else {
		}
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		if h != 0 {
			if h != 0 {
				*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
				as = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = 0
				if as != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, as)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
		} else {
		}
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		if i != 0 {
			if i != 0 {
				*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
				at = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(i))) = 0
				if at != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, at)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
		} else {
		}
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aa, c, D, E, f, w, ab, g, ac, j, F, G, ad, e, d int32
	var k, x, H, l, h, I, n, o, ae, J, K, L, p, q, af, N int32
	var O, r, ag, P, y, ah, Q, R, ai, s, aj, ak, z, t, S, i int32
	var al, A, T, am, U, V, W, an, u, ao, ap, v, aq, B, X, Y int32
	var Z int32
	var ar, as, at int64
	C = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	D = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == C {
		goto a
	}
	f = C
	w = E
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(w) {
		goto j
	}
	ap = m.G0
	v = ap - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	m.StepsLeft = b - 1
	aq = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aq
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != Z {
		goto k
	}
l:
	m.G0 = c + 48
	m.StepsLeft = b
	return Y
m:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = 0
	goto d
a:
	X = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, c+12, X, 0)
	a = m.M
	b = m.StepsLeft
	Y = X
	goto d
e:
	if B != t {
		f = B
		w = t
		goto i
	}
	goto a
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(ab+f*24)))
	ac = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	if ac != l1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if j&3 != 0 {
		s = j
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if F == 0 {
		s = j
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(F)+88))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == ad {
		goto n
	}
	P = G
o:
	y = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	if y == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = 12
	R = ah + y*Q
	*(*int64)(unsafe.Add(a, uint32(R-8))) = ar
	*(*int32)(unsafe.Add(a, uint32(R-Q))) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = ai
f:
	if s&3 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aj == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ak)
	m.StepsLeft = b - 1
	Fn6653(m, c+36)
	a = m.M
	b = m.StepsLeft
b:
	z = f + 1
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(t) <= uint32(z) {
		B = z
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(S+i*24)))
	A = S
	T = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if al != am {
		goto s
	}
	V = i + 1
	if t != V {
		i = V
		goto q
	}
	goto a
p:
	W = 0
	an = m.G0
	u = an - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	m.StepsLeft = b - 1
	ao = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ao
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = c + 12
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == c+24 {
		l = 2
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k == 0 {
		l = 1
		goto g
	}
	if 89478485 < uint32(k) {
		goto t
	}
	x = 1
	H = k * 24
	l = k<<(uint(x)%32) | base.B2i32(11 < uint32(x<<(uint(0-base.I32_clz(H-x))%32)-H))
g:
	m.StepsLeft = b - 1
	h = Fn1061(m, l*12)
	a = m.M
	b = m.StepsLeft
	if c+24 == d {
		goto u
	}
	if h == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	r = 1
c:
	if r == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = ag
	goto o
t:
	r = 0
	goto c
u:
	if h == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 0 {
		goto h
	}
	n = h
	o = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ae
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = as
	J = 12
	K = o + J
	if uint32(K) < uint32(d+I*12) {
		n = n + J
		o = K
		goto z
	}
	goto h
y:
	r = 0
	goto c
v:
	r = 0
	goto c
w:
	p = d
	q = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = af
	at = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(q))) = at
	N = 12
	O = p + N
	if uint32(O) < uint32(d+L*12) {
		p = O
		q = q + N
		goto A
	}
	goto x
s:
	U = T + 1
	if U != i {
		A = A + 24
		T = U
		goto r
	}
	B = i
	goto e
k:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn4434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, J, e, h, K, L, v, w, N, d, l, x int32
	var y, O, P, p, Q, q, R, S, z, T, r, U, A, B, V, i int32
	var W, f, j, n, X, s, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var t, ai, k, aj, ak, C, al, o, am int32
	var D, E, g, u int64
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(G) < uint32(H) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G0
	o = al - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	m.StepsLeft = b - 1
	am = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = am
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618091
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618683
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if D&-4294967296 != -489626271744 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(J) <= uint32(I) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if E&-4294967296 != -541165879296 {
		goto h
	}
	e = base.I32_wrap_i64(E)
	if e < 0 {
		goto c
	}
	h = base.I32_wrap_i64(D)
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(K) <= uint32(e) {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L&16 != 0 {
		d = h
		l = e
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(e) < uint32(w) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = N
	l = e - w
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&16 == 0 {
		goto l
	}
	p = x
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p&64 != 0 {
		goto n
	}
	q = Q
o:
	if p&1024 != 0 {
		goto p
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(q+l<<1))))
	z = S
q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(z)&65535 | -541165879296
	T = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	r = T - 1
	U = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	A = *(*int32)(unsafe.Add(a, uint32(U)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(B) <= uint32(r) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	i = V + r<<3
	W = m.G0
	f = W - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(g)
	n = j & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if Y == 0 {
		goto b
	}
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(Z)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if aa == 1 {
		goto r
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, af, j, ah)
	a = m.M
	b = m.StepsLeft
b:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	if uint64(u) < 18446743571198377984 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if t == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(g) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, t, t, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	C = 1
v:
	m.G0 = c + 16
	m.StepsLeft = b
	return C
k:
	d = v
	l = e
	goto d
l:
	y = 0
	m.StepsLeft = b - 1
	O = Fn5955(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if O == y {
		C = y
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	p = P
	goto m
n:
	q = d + 8
	goto o
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q+l))))
	z = R
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ac != ae {
		goto b
	}
	goto s
e:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if i == ak {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1413(m, k, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	ai = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if ai != 0 {
		goto a
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	goto a
}
func Fn4695(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, g, e, h, j, o, B, C, D, E, F, p, k, q int32
	var r, s, t, d, G, l, u, H, f, i, I, n, J, K, L, N int32
	var O, P, Q, R, S, v, T, w int32
	var U, x, y int64
	z = m.G0
	c = z - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if A != 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if e == 0 {
		goto b
	}
	h = g
	j = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if o == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8508830)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(p)
	if F == p {
		k = h
		goto f
	}
	U = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	x = U
g:
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	k = h + 8
f:
	q = j + 8
	if uint32(q) < uint32(g+e<<3) {
		h = k
		j = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = r - 16
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = (k - r) >> 3
	if uint32(d) < uint32(t) {
		goto h
	}
	w = s
i:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	if d == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = e - d
	m.StepsLeft = b - 1
	Fn4977(m, 25, 8467732, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(C)
	x = 0
	goto g
h:
	G = m.G1
	l = d << 3
	u = t - d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int64)(unsafe.Add(a, uint32(H+l)))
	if uint64(y) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(y)
	i = f & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if J == 0 {
		goto a
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if L == 1 {
		goto k
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, f, S)
	a = m.M
	b = m.StepsLeft
a:
	v = u - 1
	if v != 0 {
		l = l + 8
		u = v
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = T - 16
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if O != P {
		goto a
	}
	goto c
	goto c
}
func Fn4716(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var al, N, g, h, d, am, i, r, an, O, y, P, ao, Q, R, ap int32
	var S, z, T, aq, U, V, f, ar, c, as, k, at, s, W, au, X int32
	var Y, t, l, A, B, av, Z, C, D, u, E, aa, F, p, ab, ac int32
	var aw, n, ax, v, ad, ae, af, w, o, G, H, ag, I, J, x, K int32
	var ah, L, q, ai, aj, j, ak, e int32
	al = m.G0
	N = 16
	g = al - N
	m.G0 = g
	h = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&N == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	if d&8 != 0 {
		goto i
	}
	if d&2048 != 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f-11) < 4294967286 {
		e = h
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&64 != 0 {
		goto k
	}
	c = ar
l:
	if d&1024 != 0 {
		goto m
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 10 <= uint32((aw-48)&65535) {
		e = h
		goto a
	}
	n = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = (ax - 48) & 255
	if v != 0 {
		goto n
	}
	if f != 1 {
		q = n
		goto c
	}
	L = 0
e:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = L
	q = 1
c:
	if q == 0 {
		e = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai < 0 {
		goto o
	}
	aj = ai
p:
	e = aj
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
b:
	if j < 0 {
		goto q
	}
	ak = j
r:
	e = ak
	goto a
i:
	if d&512 == 0 {
		e = h
		goto a
	}
	if d&2048 != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&64 != 0 {
		goto t
	}
	i = am
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&1024 != 0 {
		goto v
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	S = (ap + 208) & 255
	if uint32(r) < 2 {
		j = S
		goto b
	}
	z = i + 2
	T = S
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	U = T*10 + (aq+208)&255
	V = z + 2
	if uint32(V) < uint32(i+r<<1) {
		z = V
		T = U
		goto w
	}
	j = U
	goto b
s:
	j = int32(uint32(d) >> 16)
	goto b
t:
	i = l0 + 8
	goto u
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	O = (an - 48) & 255
	if uint32(r) < 2 {
		j = O
		goto b
	}
	y = i + 1
	P = O
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Q = P*10 + (ao-48)&255
	R = y + 1
	if uint32(R) < uint32(r+i) {
		y = R
		P = Q
		goto x
	}
	j = Q
	goto b
j:
	j = int32(uint32(d) >> 16)
	goto b
k:
	c = l0 + 8
	goto l
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((as-48)&255) {
		e = h
		goto a
	}
	k = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = (at - 48) & 255
	if s != 0 {
		goto y
	}
	if f != 1 {
		p = k
		goto d
	}
	F = 0
f:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = F
	p = 1
d:
	if p == 0 {
		e = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ab < 0 {
		goto z
	}
	ac = ab
A:
	e = ac
	goto a
y:
	if 2 <= uint32(f) {
		goto B
	}
	if f == 1 {
		F = s
		goto f
	}
	p = k
	goto d
B:
	W = c + f
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = au - 48
	if 9 < uint32(X&255) {
		goto C
	}
	Y = X
	t = s
	l = c + 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = Y & 255
	B = A + t*10
	if uint32(W) <= uint32(l) {
		C = l
		D = B
		u = t
		E = A
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = av - 48
	if uint32(Z&255) <= 9 {
		Y = Z
		t = B
		l = l + 1
		goto D
	}
	C = l
	D = B
	u = t
	E = A
g:
	if C != W {
		p = k
		goto d
	}
	aa = 429496729
	if base.B2i32(u == aa)&base.B2i32(uint32(E) < 5)|base.B2i32(uint32(u) < uint32(aa)) != 0 {
		F = D
		goto f
	}
	p = k
	goto d
C:
	C = c + 1
	D = s
	u = k
	E = k
	goto g
z:
	ac = -1
	goto A
n:
	if 2 <= uint32(f) {
		goto E
	}
	if f == 1 {
		L = v
		goto e
	}
	q = n
	goto c
E:
	ad = c + f<<1
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((ae-48)&65535) {
		goto F
	}
	af = ae
	w = v
	o = c + 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = af & 15
	H = G + w*10
	if uint32(ad) <= uint32(o) {
		I = o
		J = H
		x = w
		K = G
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32((ag-48)&65535) <= 9 {
		af = ag
		w = H
		o = o + 2
		goto G
	}
	I = o
	J = H
	x = w
	K = G
h:
	if I != ad {
		q = n
		goto c
	}
	ah = 429496729
	if base.B2i32(x == ah)&base.B2i32(uint32(K) < 5)|base.B2i32(uint32(x) < uint32(ah)) != 0 {
		L = J
		goto e
	}
	q = n
	goto c
F:
	I = c + 2
	J = v
	x = n
	K = n
	goto h
o:
	aj = -1
	goto p
q:
	ak = -1
	goto r
}
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, r, n, s, o, K, d, i, L, t, e, j, N, u, v, p int32
	var O, w, x, P, y, z, q, Q, A, B, f, C, D, k, E, F int32
	var G, H, R, S, g, T, U int32
	var c, h, I int64
	var l float64
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(J)
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = c & -4294967296
	if h|4294967296 == -493921239040 {
		goto a
	}
	if h == -541165879296 {
		goto i
	}
	if 18446743528248705023 < uint64(c) {
		goto b
	}
	l = base.F64_reinterpret_i64(c)
	r = 0
	if base.B2i32(base.F64_ge(l, float64(-9.223372036854776e+18)) == r)|base.B2i32(9218868437227405311 < uint64(c&9223372036854775807))|base.B2i32(base.F64_le(l, float64(9.223372036854775e+18)) == r) != 0 {
		goto b
	}
	I = base.I64_trunc_sat_f64_s(l)
	if 4294967294 < uint64(I) {
		goto b
	}
	if base.F64_eq(l, base.F64_convert_i64_s(I)) != 0 {
		goto a
	}
b:
	if h == -541165879296 {
		goto e
	}
	if h != -485331304448 {
		goto j
	}
	E = base.I32_wrap_i64(c) | 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	g = E
c:
	switch g & 7 {
	case 0:
		goto k
	default:
	case 4:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	R = Fn6727(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = S
	goto c
e:
	F = base.I32_wrap_i64(c)
	if F < 0 {
		goto g
	}
	G = 1
	H = F<<(uint(G)%32) | G
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	g = H
	goto c
i:
	if c&2147483648 == 0 {
		goto a
	}
	goto e
j:
	if h != -489626271744 {
		goto g
	}
	n = base.I32_wrap_i64(c)
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s&8 == 0 {
		goto m
	}
	d = n
	i = s
n:
	if i&512 == 0 {
		k = d
		goto h
	}
	if i&2048 != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t&64 != 0 {
		goto p
	}
	e = L
q:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&1024 != 0 {
		goto r
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	y = (P + 208) & 255
	if uint32(j) < 2 {
		f = y
		goto d
	}
	z = y
	q = e + 2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	A = z*10 + (Q+208)&255
	B = q + 2
	if uint32(B) < uint32(e+j<<1) {
		z = A
		q = B
		goto s
	}
	f = A
d:
	if f < 0 {
		k = d
		goto h
	}
	C = f
t:
	D = 1
	k = C<<(uint(D)%32) | D
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	g = k
	goto c
m:
	m.StepsLeft = b - 1
	o = Fn6706(m, l0, n)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(o)))
		d = o
		i = K
		goto n
	}
	m.StepsLeft = b
	return 0
o:
	C = int32(uint32(i) >> 16)
	goto t
p:
	e = d + 8
	goto q
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = (N - 48) & 255
	if uint32(j) < 2 {
		f = u
		goto d
	}
	v = u
	p = e + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	w = v*10 + (O-48)&255
	x = p + 1
	if uint32(x) < uint32(e+j) {
		v = w
		p = x
		goto u
	}
	f = w
	goto d
l:
	m.StepsLeft = b
	return 0
f:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(U)
	goto a
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if T&2 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b
	return 1
}
func Fn4791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, u, v, w, x, y, z, A, B, C, j, D, E, F, G int32
	var d, H, k, I, J, e, c, l, n, K, L, N, o, O, P, Q int32
	var p, R, S, h, T, U, V, q, W, X, Y, Z, aa, r, i, ab int32
	var ac, ad, ae, af, ag, ah, f int32
	var s int64
	g = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int64)(unsafe.Add(a, uint32(t)))
	if s&-4294967296 != -498216206336 {
		f = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 25536272 {
		f = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if x == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B-4)))
	j = C
d:
	if j != 0 {
		f = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+296))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[26]))))
	if G&16 != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	J = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4832(m, l0, J)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = c + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == K {
		goto g
	}
	o = n
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(o+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	h = p
i:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if T == h {
		goto j
	}
	q = h
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(q+W))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y + 1
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aa + r
	m.StepsLeft = b - 1
	Fn4706(m, c, e)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+306)))
	if ab == r {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11171(m, i, e, 18, 25)
	a = m.M
	b = m.StepsLeft
b:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11169(m, af, e, l1<<3+16, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(ag)+308)) = ah
	f = 1
a:
	m.StepsLeft = b
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = y
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+64))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = H + k
	I = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = I + k
	goto f
n:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = S
	goto i
g:
	m.StepsLeft = b - 1
	L = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = N
	goto h
o:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(Z)
	goto l
j:
	m.StepsLeft = b - 1
	U = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = V
	goto k
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn11169(m, i, e, ae, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	goto b
	goto b
}
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, d, t, u, v, w, i, s, Y, x, Z, aa, ab, y int32
	var ac, ad, z, ae, A, af, ag, j, r, ah, ai, aj, ak, B, al, e int32
	var C, am, D, an, ao, E, ap, aq, c, ar, k, as, l, F, G, H int32
	var at, I, au, av, aw, ax, n, o, J, K, L, ay, N, az, aA, aB int32
	var aC, p, q, O, P, Q, aD, R, aE, aF, aG, f, S, g, T, h int32
	var U int32
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V == l2+4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8615690
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if r&3 != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+38)))
	if ah != 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4981(m, r, d)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+28)))
	if aj != 5 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak | 262144
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&3 != 0 {
		goto b
	}
	al = 4
	*(*uint8)(unsafe.Add(a, uint32(B)+38)) = uint8(al)
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if C == am {
		goto g
	}
	E = C
h:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ap+E<<2))) = l2
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq + 1
	m.StepsLeft = b
	return
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(j))
	r = i
	goto c
d:
	af = *(*int32)(unsafe.Add(a, uint32(A)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	j = ag
	goto a
f:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d = *(*int32)(unsafe.Add(a, uint32(X)+28))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t&-4)+24))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.B2i32(v == 0)|base.B2i32(l2 != v) != 0 {
		r = t
		goto c
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = w
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&3 == w {
		goto i
	}
j:
	j = 0
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if s != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if z != 0 {
		A = z
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ae != 0 {
		j = 8
		goto a
	}
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if Y != 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if y != 0 {
		A = y
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+252))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+112))
	j = aa + ab
	goto a
m:
	m.StepsLeft = b - 1
	c = Fn4915(m, l2)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
g:
	D = 16
	m.StepsLeft = b - 1
	an = Fn11123(m, e+D, 1, D)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = ao
	goto h
n:
	ar = m.G0
	k = ar - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 0 {
		goto e
	}
p:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != 0 {
		goto q
	}
r:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aC != 0 {
		goto s
	}
t:
	m.G0 = k + 16
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if f != 0 {
		goto u
	}
v:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if g != 0 {
		goto w
	}
x:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if h != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if H != 0 {
		goto A
	}
	I = G
B:
	if I == 0 {
		goto C
	}
D:
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au + (l - av)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, l)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aw != 0 {
		goto e
	}
	goto p
A:
	m.StepsLeft = b - 1
	Fn2133(m, H)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	I = at
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto D
q:
	n = c + 8
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if L != 0 {
		goto F
	}
	N = K
G:
	if N == 0 {
		goto H
	}
I:
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az + (o - aA)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, o)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB != 0 {
		goto E
	}
	goto r
F:
	m.StepsLeft = b - 1
	Fn2133(m, L)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	N = ay
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto I
s:
	p = c + 16
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if Q != 0 {
		goto K
	}
	R = P
L:
	if R == 0 {
		goto M
	}
N:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE + (q - aF)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, q)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aG != 0 {
		goto J
	}
	goto t
K:
	m.StepsLeft = b - 1
	Fn2133(m, Q)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	R = aD
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto N
u:
	if f != 0 {
		goto O
	}
P:
	goto v
O:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if S != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2133(m, S)
	a = m.M
	b = m.StepsLeft
	goto R
w:
	if g != 0 {
		goto S
	}
T:
	goto x
S:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if T != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn2133(m, T)
	a = m.M
	b = m.StepsLeft
	goto V
y:
	if h != 0 {
		goto W
	}
X:
	goto z
W:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if U != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2133(m, U)
	a = m.M
	b = m.StepsLeft
	goto Z
}
func Fn4923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, e, O, P, A, r, B, C, Q, i, R, f, c, p, S, s int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, t, u, ad, j, ae, af int32
	var D, ag, ah, E, F, v, w, ai, G, k, aj, g, l, q, ak, x int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, n, aw, ax, H int32
	var d, o, ay, az, I, aA, aB, aC, J, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, K, L, aL int32
	var h, z int64
	N = m.G0
	e = N - 16
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = O - P
	if 4 <= uint32(A) {
		goto i
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = ag - ah
	if uint32(E) < 8 {
		goto k
	}
	F = 0
	v = F
	w = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = -523986010112
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(int32(uint32(ai-G)>>3)) <= uint32(v) {
		goto m
	}
	k = l1 + G + w
	aj = m.G0
	g = aj - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(h) < 18446743571198377984 {
		goto c
	}
	l = base.I32_wrap_i64(h)
	q = l & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+32))
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if al == 0 {
		goto c
	}
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(am)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if an == 1 {
		goto n
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, as, l, au)
	a = m.M
	b = m.StepsLeft
c:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(k))) = z
	if uint64(z) < 18446743571198377984 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if y == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(h) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, y, y, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	H = v + 1
	if H != int32(uint32(E)>>3) {
		v = H
		w = w + 8
		goto l
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto e
	}
	o = d & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(d-8)))
	I = az & -4
s:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if aB == 0 {
		goto e
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aD == 1 {
		goto t
	}
u:
	aI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, d, aK)
	a = m.M
	b = m.StepsLeft
e:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = K
	L = l0 + 996
	if l1&1048575 == K {
		goto v
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1&-1048576|int32(uint32(l1)>>17)&4)+192))))
	if int32(uint32(aL)>>(uint(int32(uint32(l1)>>14))%32))&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3417(m, L, l1)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return
i:
	r = 0
	B = int32(uint32(A) >> 2)
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Q + l1 + r
	R = m.G0
	f = R - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == C {
		goto d
	}
	p = c & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(p)+32))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if T == 0 {
		goto d
	}
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(U)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if V == 1 {
		goto x
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, aa, c, ac)
	a = m.M
	b = m.StepsLeft
d:
	t = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if u == 0 {
		goto h
	}
	if c != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, u, u+128, f+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	D = B - 1
	if D != 0 {
		r = r + 4
		B = D
		goto w
	}
	goto j
x:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if X != Z {
		goto d
	}
	goto y
h:
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if ae != 1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if i == af {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, j+128, f+12)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ad != 0 {
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto C
n:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq+172)))
	if ap != ar {
		goto c
	}
	goto o
f:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if aw != 1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if k == ax {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1413(m, n, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if av != 0 {
		goto a
	}
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto a
r:
	I = o + 32
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aF != aH {
		goto e
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn3416(m, L, l1)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var d, L, o, p, N, O, q, r, s, P, e, t, u, v, g, w int32
	var h, j, x, y, z, k, Q, A, B, C, D, l, i, n, R, E int32
	var F, G, H, b, S, T, I, U, J, V, c int32
	var K int64
	d = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int64)(unsafe.Add(a, uint32(L+24)))
	if K&-4294967296 != -523986010112 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = base.I32_wrap_i64(K)
	p = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if p == 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if N != 0 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 5
	r = base.I32_rotl((O^base.I32_rotl(p, q))*-1640531527, q)
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == s {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = -2
	u = s ^ r
	v = u * -480352335
	if uint32(v) <= 1 {
		goto e
	}
	g = v & t
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(uint32(g) >> (uint(w) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(e+h<<2)))
	if j == 0 {
		c = d
		goto a
	}
	x = u * -1640531527
	y = 32 - w
	if e != 0 {
		goto g
	}
	z = 0
h:
	k = e + z<<2
	if g == j&-2 {
		goto i
	}
j:
	A = -1
	B = int32(int64(A<<(uint(y)%32)) ^ int64(A))
	C = B & (h + 1)
	D = *(*int32)(unsafe.Add(a, uint32(e+C<<2)))
	if D == 0 {
		c = d
		goto a
	}
	l = 2
	i = C
	n = D
k:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if g == n&-2 {
		goto l
	}
b:
	E = (l + i) & B
	F = *(*int32)(unsafe.Add(a, uint32(e+E<<2)))
	if F != 0 {
		l = l + 1
		i = E
		n = F
		goto k
	}
	c = d
a:
	m.StepsLeft = f
	return c
e:
	g = t
	goto f
g:
	z = int32(1) << (uint(y) % 32)
	goto h
c:
	if uint32(H) < 2 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(k+G<<3)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S == 0 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(T))) = I
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	c = 1
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(k+h<<3)))
	if Q == x {
		G = h
		H = j
		goto c
	}
	goto j
l:
	R = *(*int32)(unsafe.Add(a, uint32(k+i<<3)))
	if R == x {
		G = i
		H = n
		goto c
	}
	goto b
	goto b
}
func Fn4991(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, j, G, h, k, g, l, n, e, o, H, I, J, K, p, c int32
	var q, L, N, O, P, Q, r, R, s, t, S, T, u, U, i, v int32
	var w, f, x, V, W, X, Y, y, d, z, Z, aa, ab, ac, ad, A int32
	var ae, B, C, af, ag, D, E int32
	_, _, _, _, _, _, _, _, _, _, _, _ = N, O, P, Q, R, S, aa, ab, ac, ad, ae, af
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	switch F {
	case 0:
		goto g
	case 1, 3, 4:
		goto a
	case 2:
		goto h
	case 5:
		goto i
	default:
	}
j:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	goto j
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	if D == E {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if v != 12 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	if w != 0 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto e
	}
	x = 1
	V = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(x)))
	if V&2147483647 != x {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W == 0 {
		goto b
	}
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if Y < X {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	z = 1
	Z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(z)))
	if Z != z {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn5928(m, d+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn5928(m, d+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn5928(m, d+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn5928(m, d+60)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if A != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	B = Fn932(m, d+20)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto q
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(ag+40))) = B
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn1062(m, j-G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto r
	}
	i = h
s:
	if l0+48 != i {
		goto t
	}
u:
	goto a
r:
	g = h
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = g + 24
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if n != 0 {
		goto w
	}
x:
	e = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if e == 0 {
		goto f
	}
	o = 1
	H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(o)))
	if H&2147483647 != o {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I == 0 {
		goto c
	}
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if K < J {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto d
	}
	q = 1
	L = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(q)))
	if L != q {
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if r != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	s = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto A
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(T+40))) = s
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
B:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = U
	goto s
w:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto x
d:
	u = g + 28
	if uint32(u) < uint32(h+k*28) {
		g = u
		goto v
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
y:
	if uint32(r) <= 2 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto z
D:
	m.StepsLeft = b - 1
	R = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(t) {
		goto F
	}
	m.StepsLeft = b - 1
	S = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
G:
	goto C
F:
	if uint32(t) < 11 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto u
k:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto n
H:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	if uint32(A) <= 2 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto p
I:
	m.StepsLeft = b - 1
	ae = Fn5928(m, d+48)
	a = m.M
	b = m.StepsLeft
	goto J
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(C) {
		goto K
	}
	m.StepsLeft = b - 1
	af = Fn5928(m, d+8)
	a = m.M
	b = m.StepsLeft
L:
	goto H
K:
	if uint32(C) < 11 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4993(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, f, g, l, y, z, d, A, n, B, j, C, o, D, E int32
	var F, h, p, G, q, H, i, I, J, K, L, N, k, r, O, s int32
	var P, Q, R, e int32
	var t, S, u, v, T, w, U int64
	x = m.G0
	b = x - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if y == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if t == -1 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(S) <= uint64(t) {
		d = f
		goto e
	}
c:
	u = -1
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = u
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto f
	}
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.B2i32(G|q == h)|base.B2i32(q == 5) != 0 {
		e = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = c - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, i, d+8, 8539102)
	a = m.M
	c = m.StepsLeft
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(N)
	if L != 0 {
		e = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if O == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if w == -1 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(w) < uint64(U) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	e = h
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if B == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if v == -1 {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(T) <= uint64(v) {
		e = 0
		goto a
	}
d:
	j = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if C != j {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	o = g - -64
	D = *(*int32)(unsafe.Add(a, uint32(g)+64))
	m.StepsLeft = c - 1
	Fn4990(m, b+8, o, D, b+4)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	e = j
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	s = g - -64
	P = *(*int32)(unsafe.Add(a, uint32(g)+64))
	m.StepsLeft = c - 1
	Fn4990(m, b+8, s, P, b+4)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	e = 1
	goto a
}
func Fn5099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, q, r int64
	var f, b, s, k, t, u, v, w, l, n, x, y, z, h, o, p int32
	var i, A, B, C, j, D, d, E, F int32
	e = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + -48 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
	k = f + -32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if l != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	x = Fn7007(m, l0, l1, l2, k)
	a = m.M
	c = m.StepsLeft
	if x != 0 {
		goto c
	}
	d = 3
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = b - -64
	m.StepsLeft = c
	return d
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if z == 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	o = 0
	if base.B2i32(h&80 == o)|h&34 == o {
		goto g
	}
	j = h
h:
	if base.B2i32(j&384 == 0)|j&2 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto b
	}
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	if r<<32 == -523986010112 {
		goto b
	}
	d = 2
	goto a
i:
	m.StepsLeft = c - 1
	y = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, k)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		goto c
	}
	d = 3
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto i
	}
	goto e
b:
	d = 0
	goto a
g:
	g = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	if q != int64(-9223372036854775807-1) {
		goto j
	}
	if g != int64(-9223372036854775807-1) {
		d = 1
		goto a
	}
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if B == 0 {
		goto f
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	j = C
	goto h
l:
	m.StepsLeft = c - 1
	p = Fn6525(m, l0, l3, b, f+-49)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		goto m
	}
	i = 3
n:
	if p == 0 {
		d = i
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if A&1 == 0 {
		d = i
		goto a
	}
	goto k
j:
	if g != int64(-9223372036854775807-1) {
		goto l
	}
	d = 1
	goto a
m:
	i = 1
	goto n
}
func Fn5176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, P, Q, s, R, S, T, U, i, t, u, d, V, W, g int32
	var X, Y, Z, v, w, h, l, aa, e, ab, j, x, ac, ad, ae, y int32
	var af, z, ag, A, ah, B, C, D, E, ai, aj, F, G, H, n, ak int32
	var al, am, I, an, J, ao, ap, aq, ar, as, K, at, au, av, f, aw int32
	var ax, ay, L, k, az, aA, aB, aC, o, p, q int32
	var r, N int64
	O = m.G0
	b = O - 32
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	if r&-4294967296 == -498216206336 {
		goto f
	}
	if r&-17179869184 == -532575944704 {
		goto g
	}
	m.StepsLeft = c - 1
	U = Fn6871(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	i = U
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if i == 0 {
		goto i
	}
	d = b + 28
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	g = b + 16
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if v != 0 {
		goto j
	}
k:
	h = b + 4
	l = 0
	aa = m.G0
	e = aa - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(l)
	m.StepsLeft = c - 1
	ab = Fn6997(m, l0, d, g, e+8)
	a = m.M
	c = m.StepsLeft
	if ab == l {
		f = l
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if x == 0 {
		goto l
	}
	A = 1
	N = *(*int64)(unsafe.Add(a, uint32(e)+8))
	switch base.I32_wrap_i64(int64(uint64(N)>>32))&255 - 3 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	n = base.I32_wrap_i64(N)
c:
	if n&1 == 0 {
		goto o
	}
	if x == 4 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if I != 0 {
		goto q
	}
	J = 0
r:
	m.StepsLeft = c - 1
	ao = Fn7018(m, l0, J, d, g, h)
	a = m.M
	c = m.StepsLeft
	if ao == 0 {
		f = 0
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if ap != 0 {
		f = 1
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aq == 3 {
		goto s
	}
	K = 0
	m.StepsLeft = c - 1
	at = Fn5900(m, l0, d, g)
	a = m.M
	c = m.StepsLeft
	if at == K {
		f = K
		goto a
	}
t:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = c - 1
	av = Fn6704(m, l0, d, au)
	a = m.M
	c = m.StepsLeft
	f = av
a:
	m.G0 = e + 16
	if f != 0 {
		goto d
	}
	k = 0
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = k
	p = aC
	q = aB
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return o
f:
	i = base.I32_wrap_i64(r)
	goto h
g:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	m.StepsLeft = c - 1
	Fn6735(m, l0, l1, -1, b+28)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	o = 0
	p = T
	q = l0 + 12
	goto e
i:
	o = 0
	p = u
	q = t
	goto e
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax != 0 {
		goto u
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(L)
	k = L
	goto b
v:
	m.StepsLeft = c - 1
	aw = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, g, b+4)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto d
	}
	k = 0
	goto b
j:
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if w != 0 {
		goto v
	}
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if y != 0 {
		goto w
	}
	z = 0
x:
	m.StepsLeft = c - 1
	ag = Fn7018(m, l0, z, d, g, h)
	a = m.M
	c = m.StepsLeft
	f = ag
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = af
	goto x
n:
	E = 7
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	F = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(F) < 25494368 {
		goto y
	}
	G = E
z:
	if uint32(F) < 25494080 {
		goto A
	}
	H = G
B:
	n = H
	goto c
m:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ah-16)))
	if B&32 != 0 {
		goto C
	}
	C = 7
D:
	if B&64 != 0 {
		goto E
	}
	D = C
F:
	n = D
	goto c
C:
	C = 6
	goto D
E:
	D = 2
	goto F
y:
	G = 2
	goto z
A:
	H = E
	goto B
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	f = A
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	f = A
	goto a
q:
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = an
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = c - 1
	Fn1165(m, ar, as)
	a = m.M
	c = m.StepsLeft
	goto t
u:
	m.StepsLeft = c - 1
	ay = Fn1070(m, b+4, l0, d, g)
	a = m.M
	c = m.StepsLeft
	k = ay
	goto b
}
func Fn5316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, G, g, h, H, I, d, i, J, K, j, L, k, l, N int32
	var O, e, n, P, Q, o, R, p, q, S, T, f, r, U, V, s int32
	var t, W, X, u, Y, Z, v, w, x, y, z, A, aa, ab, ac, B int32
	var C, D, ad int32
	var E, ae, F, af int64
	_, _, _ = G, L, R
	c = l1 + 16
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	if E&-4294967296 != -498216206336 {
		goto a
	}
	b = base.I32_wrap_i64(E)
	G = 0
	g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if h&1 != 0 {
		goto c
	}
	d = h
d:
	i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if i&1 != 0 {
		goto e
	}
	j = i
f:
	if j == 25454032 {
		goto b
	}
	L = 0
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if l&1 != 0 {
		goto g
	}
	e = l
h:
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if n&1 != 0 {
		goto i
	}
	o = n
j:
	if o == 25454056 {
		goto b
	}
	R = 0
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if q&1 != 0 {
		goto k
	}
	f = q
l:
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if r&1 != 0 {
		goto m
	}
	s = r
n:
	if s != 25454080 {
		goto a
	}
b:
	t = 16
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W-t)))
	u = X & 8
	if u == 0 {
		goto o
	}
	x = t
p:
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if F&-4294967296 != -523986010112 {
		goto q
	}
	A = 0
r:
	aa = *(*int32)(unsafe.Add(a, uint32(x+c)))
	if z == A-aa {
		goto a
	}
	if u != 0 {
		goto s
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	if ab&1 != 0 {
		goto t
	}
	B = y
u:
	af = *(*int64)(unsafe.Add(a, uint32(B)+24))
	if af&24 == 16 {
		goto v
	}
	C = 16
w:
	D = C
x:
	ad = *(*int32)(unsafe.Add(a, uint32(D+c)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(z + ad)
a:
	return
c:
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	I = *(*int32)(unsafe.Add(a, uint32(H&-8)))
	d = I
	goto d
e:
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	K = *(*int32)(unsafe.Add(a, uint32(J&-8)))
	j = K
	goto f
g:
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	O = *(*int32)(unsafe.Add(a, uint32(N&-8)))
	e = O
	goto h
i:
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	Q = *(*int32)(unsafe.Add(a, uint32(P&-8)))
	o = Q
	goto j
k:
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	T = *(*int32)(unsafe.Add(a, uint32(S&-8)))
	f = T
	goto l
m:
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	V = *(*int32)(unsafe.Add(a, uint32(U&-8)))
	s = V
	goto n
o:
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	if Y&1 != 0 {
		goto y
	}
	v = b
z:
	ae = *(*int64)(unsafe.Add(a, uint32(v+40)))
	if ae&24 == 16 {
		goto A
	}
	w = 16
B:
	x = w
	goto p
y:
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	v = Z & -8
	goto z
A:
	w = 48
	goto B
q:
	A = base.I32_wrap_i64(F)
	goto r
s:
	D = 16
	goto x
t:
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	B = ac&-8 + 16
	goto u
v:
	C = 48
	goto w
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, d, e, i, N, v, O, j, w, x, P, k, f, Q, l, y int32
	var n, R, g, z, A, B, o, C, p, D, q, S, E, r, F, T int32
	var U, s, G, V, W, X, H, Y, h, Z, aa, ab, I, J, ac, c int32
	var t, ad int32
	var K, ae, u int64
	L = m.G0
	d = L - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+43)))
	if N&4 != 0 {
		goto d
	}
	k = i
e:
	if uint32(e) <= uint32(k) {
		goto a
	}
	f = k + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = f
	Q = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = Q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	n = l + y
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if R&y != 0 {
		l = n
		goto f
	}
	if uint32(l3) < uint32(l2) {
		goto g
	}
	g = 0
h:
	if uint32(g) < uint32(l2) {
		goto i
	}
	r = g
j:
	if uint32(r) < uint32(l3) {
		goto k
	}
l:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, _consts[2])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(e) <= uint32(i) {
		goto a
	}
	v = i + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = v
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = O
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = j + w
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	P = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if P&w != 0 {
		j = x
		goto m
	}
	k = v
	goto e
g:
	g = l2
	goto h
i:
	if uint32(e) < uint32(f) {
		goto n
	}
	z = e
o:
	A = n
	B = g
	o = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == z {
		goto a
	}
	C = o + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = C
	p = A
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	q = p + D
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	S = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if S&D != 0 {
		p = q
		goto q
	}
	E = B + 1
	if E != l2 {
		A = q
		B = E
		o = C
		goto p
	}
	r = l2
	goto j
n:
	z = f
	goto o
r:
	ac = m.G0
	c = ac - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8532761
	t = c + 32
	m.StepsLeft = a - 1
	Fn3720(m, t, 8452071, c+16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	ad = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	Fn973(m, ad, 8631474, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[2])) = t
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = l3 - r
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if uint32(U) <= uint32(T) {
		goto a
	}
	s = d + 4
	m.StepsLeft = a - 1
	Fn4698(m, s, l0)
	b = m.M
	a = m.StepsLeft
	G = 0
	m.StepsLeft = a - 1
	V = Fn4941(m, l0, s, G)
	b = m.M
	a = m.StepsLeft
	if V == G {
		goto t
	}
b:
	m.StepsLeft = a - 1
	ae = Fn4943(m, l0, d+4, 0)
	b = m.M
	a = m.StepsLeft
	u = ae
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(h)+28))
	aa = *(*int32)(unsafe.Add(b, uint32(h)+32))
	*(*int64)(unsafe.Add(b, uint32(Z+aa<<3))) = u
	ab = *(*int32)(unsafe.Add(b, uint32(h)+32))
	I = 1
	*(*int32)(unsafe.Add(b, uint32(h)+32)) = ab + I
	J = F - I
	if J != 0 {
		F = J
		goto s
	}
	goto l
t:
	K = -523986010112
	W = *(*int32)(unsafe.Add(b, uint32(l5)))
	if W == 0 {
		u = K
		goto c
	}
	m.StepsLeft = a - 1
	X = Fn4942(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	if X == 0 {
		goto r
	}
	H = 0
	m.StepsLeft = a - 1
	Y = Fn4941(m, l0, s, H)
	b = m.M
	a = m.StepsLeft
	if Y == H {
		u = K
		goto c
	}
	goto b
	goto b
}
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, n, B, aB, aC, aD, o, Z, p, x, aE, C, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, d, aa, i, ab, aP, aQ, ac, D, E int32
	var F, ad, aR, aS, aT, aU, aV, aW, aX, aY, h, aZ, q, r, ae, s int32
	var y, a0, G, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, e, af, j int32
	var ag, bb, bc, ah, H, I, J, ai, bd, be, bf, bg, bh, t, aj, u int32
	var z, bi, K, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f, ak, k int32
	var al, bt, bu, am, L, N, O, an, bv, bw, bx, by, bz, v, ao, w int32
	var A, bA, P, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, g, ap, l int32
	var aq, bL, bM, ar, Q, R, S, as, bN, bO, bP, bQ, bR, at, bS, bT int32
	var bU, bV, au, bW, bX, av int32
	var T, aw, U, bY, V, bZ, b0, ax, W, ay, X, az, Y int64
	aA = m.G0
	c = aA - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(n - -64)))
	if T&-4294967296 != -532575944704 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	o = 6
	Z = n + 64
	aw = *(*int64)(unsafe.Add(a, uint32(Z)))
	if uint64(aw) < 18446743571198377984 {
		goto e
	}
	p = base.I32_wrap_i64(aw)
	x = p & -1048576
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if aF == 0 {
		goto e
	}
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(aG)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aH == 1 {
		goto o
	}
p:
	aM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, aM, p, aO)
	a = m.M
	b = m.StepsLeft
e:
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = U
	if uint64(U) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(U)&-1048576)))
	if d == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aa != n {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(o) < uint32(i) {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ac = aQ + i
	if uint32(ac) < uint32(o) {
		goto i
	}
	D = 7
	E = ac
r:
	if uint32(o) < uint32(i) {
		goto s
	}
	F = i
t:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = F
	if uint32(D) < uint32(E) {
		goto u
	}
	ad = D
v:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ad - F
w:
	V = T
x:
	h = base.I32_wrap_i64(V)
	if h == 0 {
		goto y
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(h+32)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(bZ)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(q+76))))
	if b0<<32 != -498216206336 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	at = Fn6690(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(at) | -498216206336
	m.StepsLeft = b - 1
	bT = Fn1951(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	au = bT
C:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	av = au
D:
	m.G0 = c + 32
	m.StepsLeft = b
	return av
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	m.StepsLeft = b - 1
	bY = Fn5406(m, B, l0)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	V = bY
	goto x
m:
	B = base.I32_wrap_i64(T)
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 25454256 {
		goto E
	}
	goto n
o:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK+172)))
	if aJ != aL {
		goto e
	}
	goto p
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto w
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aR != 1 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if aS != 0 {
		goto a
	}
	if aa != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = n
	aU = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aU) < uint32(aV) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	ab = 7
	if uint32(ab) < uint32(i) {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+196))
	D = ab
	E = aP + i
	goto r
s:
	F = o
	goto t
u:
	ad = E
	goto v
G:
	m.StepsLeft = b - 1
	aT = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto F
	}
	goto H
y:
	av = 0
	goto D
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	r = 1
	ae = h + 24
	ax = *(*int64)(unsafe.Add(a, uint32(ae)))
	if uint64(ax) < 18446743571198377984 {
		goto f
	}
	s = base.I32_wrap_i64(ax)
	y = s & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a0 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if a1 == 0 {
		goto f
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if a3 == 1 {
		goto I
	}
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, a8, s, ba)
	a = m.M
	b = m.StepsLeft
f:
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = W
	if uint64(W) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W)&-1048576)))
	if e == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if af != h {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(r) < uint32(j) {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ah = bc + j
	if uint32(ah) < uint32(r) {
		goto j
	}
	H = 2
	I = ah
L:
	if uint32(r) < uint32(j) {
		goto M
	}
	J = j
N:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = J
	if uint32(H) < uint32(I) {
		goto O
	}
	ai = H
P:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ai - J
Q:
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	t = 2
	aj = h + 32
	ay = *(*int64)(unsafe.Add(a, uint32(aj)))
	if uint64(ay) < 18446743571198377984 {
		goto g
	}
	u = base.I32_wrap_i64(ay)
	z = u & -1048576
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if bi != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bj == 0 {
		goto g
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(bk)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bl == 1 {
		goto R
	}
S:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bq, u, bs)
	a = m.M
	b = m.StepsLeft
g:
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = X
	if uint64(X) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X)&-1048576)))
	if f == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if ak != h {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(t) < uint32(k) {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+196))
	am = bu + k
	if uint32(am) < uint32(t) {
		goto k
	}
	L = 3
	N = am
U:
	if uint32(t) < uint32(k) {
		goto V
	}
	O = k
W:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = O
	if uint32(L) < uint32(N) {
		goto X
	}
	an = L
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = an - O
Z:
	*(*int64)(unsafe.Add(a, uint32(c))) = V&4294967295 | -498216206336
	v = 7
	ao = q + 72
	az = *(*int64)(unsafe.Add(a, uint32(ao)))
	if uint64(az) < 18446743571198377984 {
		goto h
	}
	w = base.I32_wrap_i64(az)
	A = w & -1048576
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if bA != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bB == 0 {
		goto h
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(bC)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto h
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bD == 1 {
		goto aa
	}
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bI, w, bK)
	a = m.M
	b = m.StepsLeft
h:
	Y = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if g == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if ap != q {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(v) < uint32(l) {
		goto ac
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ar = bM + l
	if uint32(ar) < uint32(v) {
		goto l
	}
	Q = 8
	R = ar
ad:
	if uint32(v) < uint32(l) {
		goto ae
	}
	S = l
af:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = S
	if uint32(Q) < uint32(R) {
		goto ag
	}
	as = Q
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = as - S
ai:
	goto A
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto f
	}
	goto J
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto Q
j:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bd != 1 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if be != 0 {
		goto b
	}
	if af != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	bg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bg) < uint32(bh) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
K:
	ag = 2
	if uint32(ag) < uint32(j) {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+196))
	H = ag
	I = bb + j
	goto L
M:
	J = r
	goto N
O:
	ai = I
	goto P
ak:
	m.StepsLeft = b - 1
	bf = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto aj
	}
	goto al
R:
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+172)))
	if bn != bp {
		goto g
	}
	goto S
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto Z
k:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bv != 1 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bw != 0 {
		goto c
	}
	if ak != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = h
	by = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(by) < uint32(bz) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	al = 3
	if uint32(al) < uint32(k) {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+196))
	L = al
	N = bt + k
	goto U
V:
	O = t
	goto W
X:
	an = N
	goto Y
an:
	m.StepsLeft = b - 1
	bx = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto am
	}
	goto ao
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	if bF != bH {
		goto h
	}
	goto ab
ap:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ai
l:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if bN != 1 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if bO != 0 {
		goto d
	}
	if ap != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = q
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(bQ) < uint32(bR) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ac:
	aq = 8
	if uint32(aq) < uint32(l) {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+196))
	Q = aq
	R = bL + l
	goto ad
ae:
	S = v
	goto af
ag:
	as = R
	goto ah
aq:
	m.StepsLeft = b - 1
	bP = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto ap
	}
	goto ar
B:
	au = 0
	goto C
}
func Fn5504(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, u, d, v, b, w, x, y, k, z, A, B, C, e, l, D int32
	var E, F, G, H, n, o, p, I, J, K, L, N, q, O, P, Q int32
	var R, S, T, U, V, W, X, r, f, i, Y, Z, aa, j, ab, s int32
	var t, g int32
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = u + 72
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+2112))
	k = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	m.StepsLeft = c - 1
	A = Fn6838(m, l0, d, b+8, 8637704, 14)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if A == h {
		g = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(e+56)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1036)))
	if D == 0 {
		goto c
	}
d:
	r = 0
	f = r
	i = r
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch f {
	case 0, 3:
		goto b
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+i)))
	if aa != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = c - 1
	ab = Fn6632(m, l0, d, f, j)
	a = m.M
	c = m.StepsLeft
	if ab == j {
		g = j
		goto a
	}
b:
	s = 1
	t = i + 8
	if t != 776 {
		f = f + s
		i = t
		goto e
	}
	g = s
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return g
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if H&2 != 0 {
		goto f
	}
	p = e
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(p) | -498216206336
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	q = 8
	m.StepsLeft = c - 1
	O = Fn6838(m, l0, d, b+28, b+q, q)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if O == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(T+56)))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+1036)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)+840))
	if n != 0 {
		goto i
	}
	o = e
j:
	p = o
	goto g
i:
	o = n
	goto j
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	g = h
	goto a
}
func Fn5646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, A, k, f, l, B, q, af, C, D, E, n, r, F, ag int32
	var ah, G, i, ai, aj, H, ak, al, I, am, an, ao, d, J, g, ap int32
	var aq, ar, as, K, at, au, av, aw, ax, L, s, o, N, O, P, t int32
	var u, ay, Q, v, az, R, aA, aB, S, T, U, V, e, W, h, aC int32
	var aD, aE, aF, X, aG, aH, aI, aJ, aK, Y, w, p, Z, aa, ab, x int32
	var y, aL, ac, z, aM, j int32
	var ad int64
	ae = m.G0
	c = ae - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(A+40)))
	if base.B2i32(ad&2147483648 == 0) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = ad&2147483647 | -541165879296
	m.StepsLeft = b - 1
	aM = Fn1798(m, c, l0)
	a = m.M
	b = m.StepsLeft
	j = aM
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(A+32)))
	f = c + int32(uint32(35-base.I32_clz(k|1))>>2)
	if uint32(k) < 257 {
		goto h
	}
	l = k
	B = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = B - 2
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1&510)+uint32(_consts[29]))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(af)
	C = int32(uint32(l) >> 8)
	if 65791 < uint32(l) {
		l = C
		B = q
		goto i
	}
	D = C
	E = q
j:
	n = D
	r = E - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 15
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n&F)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ag)
	if uint32(F) < uint32(n) {
		n = int32(uint32(n) >> 4)
		r = r - 1
		goto k
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ah)
	G = l0 + 4
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ai == 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(az-i) <= 1 {
		goto m
	}
	S = i
n:
	T = S + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	if uint32(T) < uint32(i) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U != 0 {
		goto o
	}
	V = 2
p:
	*(*int32)(unsafe.Add(a, uint32(i<<1+V))) = 7864368
	e = f - c
	W = l0 + 4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aC == 1 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aI-h) < uint32(e) {
		goto r
	}
	Y = h
s:
	w = Y + e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if uint32(w) < uint32(h) {
		goto t
	}
	if c != 0 {
		goto u
	}
	p = 1
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		goto w
	}
	aa = 2
x:
	ab = h<<1 + aa
	if uint32(e) <= 15 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn315(m, p, e, ab, w-h)
	a = m.M
	b = m.StepsLeft
b:
	z = 1
d:
	j = z
	goto a
h:
	D = k
	E = f
	goto j
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aj) < uint32(i+2) {
		goto z
	}
	I = i
A:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = 30768
	*(*uint16)(unsafe.Add(a, uint32(I+am))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ao + 2
	d = f - c
	J = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ap == 1 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(av-g) < uint32(d) {
		goto C
	}
	L = g
D:
	s = L + d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	if uint32(s) < uint32(g) {
		goto E
	}
	if c != 0 {
		goto F
	}
	o = 1
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N != 0 {
		goto H
	}
	O = 2
I:
	P = g<<1 + O
	if uint32(d) <= 15 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn315(m, o, d, P, s-g)
	a = m.M
	b = m.StepsLeft
c:
	v = 1
e:
	j = v
	goto a
z:
	H = 0
	m.StepsLeft = b - 1
	ak = Fn1105(m, G, 2)
	a = m.M
	b = m.StepsLeft
	if ak == H {
		j = H
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = al
	goto A
E:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aq) < uint32(d+g) {
		goto K
	}
	K = g
L:
	if d != 0 {
		goto M
	}
N:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au + d
	goto c
K:
	m.StepsLeft = b - 1
	ar = Fn1105(m, J, d)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		K = as
		goto L
	}
	v = 0
	goto e
M:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, at+K, c, d)
	goto N
C:
	m.StepsLeft = b - 1
	aw = Fn1106(m, J, d)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		L = ax
		goto D
	}
	v = 0
	goto e
F:
	o = c
	goto G
H:
	O = N
	goto I
J:
	if c == f {
		goto c
	}
	t = P
	u = o
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ay)
	Q = u + 1
	if uint32(Q) < uint32(d+o) {
		t = t + 2
		u = Q
		goto O
	}
	goto c
m:
	R = 0
	m.StepsLeft = b - 1
	aA = Fn1106(m, G, 2)
	a = m.M
	b = m.StepsLeft
	if aA == R {
		j = R
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = aB
	goto n
o:
	V = U
	goto p
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aD) < uint32(e+h) {
		goto P
	}
	X = h
Q:
	if e != 0 {
		goto R
	}
S:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aH + e
	goto b
P:
	m.StepsLeft = b - 1
	aE = Fn1105(m, W, e)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		X = aF
		goto Q
	}
	z = 0
	goto d
R:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aG+X, c, e)
	goto S
r:
	m.StepsLeft = b - 1
	aJ = Fn1106(m, W, e)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Y = aK
		goto s
	}
	z = 0
	goto d
u:
	p = c
	goto v
w:
	aa = Z
	goto x
y:
	if c == f {
		goto b
	}
	x = ab
	y = p
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aL)
	ac = y + 1
	if uint32(ac) < uint32(e+p) {
		x = x + 2
		y = ac
		goto T
	}
	goto b
	goto b
}
func Fn5996(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, h, t, i, u, v, w int32
	var x, y, z, A, B, C, D, E, F, d int32
	var g, G, e, f int64
	j = m.G0
	b = j - 16
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	if g&-4294967296 == -498216206336 {
		goto c
	}
	e = g
d:
	f = e & -4294967296
	if f != -541165879296 {
		goto e
	}
	m.StepsLeft = c - 1
	p = Fn1778(m, l0, base.I32_wrap_i64(e), 0)
	a = m.M
	c = m.StepsLeft
	d = p
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+1300))
	d = F
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	d = 0
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	m.StepsLeft = c - 1
	l = Fn6869(m, l0, 3, b+8)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	e = G
	goto d
h:
	if uint64(e) <= 18446743528248705023 {
		goto i
	}
	if f <= -493921239041 {
		goto j
	}
	if f != -493921239040 {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c - 1
	v = Fn5390(m, l0, b+8, 10)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	d = v
	goto a
e:
	if f != -489626271744 {
		goto h
	}
	d = base.I32_wrap_i64(e)
	goto a
i:
	m.StepsLeft = c - 1
	q = Fn1790(m, l0, base.F64_reinterpret_i64(e), 10)
	a = m.M
	c = m.StepsLeft
	d = q
	goto a
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+2112))
	d = A
	goto a
j:
	if f == -532575944704 {
		goto f
	}
	if f != -515396075520 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if base.I32_wrap_i64(e) != 0 {
		goto l
	}
	h = 544
m:
	t = *(*int32)(unsafe.Add(a, uint32(s+h)))
	d = t
	goto a
l:
	h = 1876
	goto m
k:
	if f != -485331304448 {
		goto b
	}
	i = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 634, i, 1)
	a = m.M
	c = m.StepsLeft
	d = i
	goto a
}
func Fn6194(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, D, d, i, j, s, ah, e, k, l, ai, E, aj, ak, t, g int32
	var u, F, G, H, I, o, J, al, K, f, am, an, ao, ap, aq, ar int32
	var as, at, au, n, L, v, av, h, N, w, aw, p, x, O, P, Q int32
	var ax, ay, y, az, aA, aB, aC, R, aD, aE, S, aF, aG, aH, z, T int32
	var A, B, aI, aJ, U, V, W, X, aK, Y, aL int32
	var Z, aa, q, ab, r, ac, ad int64
	var aM, ae, c, C, af float64
	_ = al
	ag = m.G0
	D = 48
	d = ag - D
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = d + 44
	ah = m.G0
	e = ah - D
	m.G0 = e
	if uint32(j) <= uint32(i) {
		g = i
		goto c
	}
	k = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(l) <= 127 {
		goto i
	}
	if l == 160 {
		goto d
	}
	E = 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(E)%32)))+uint32(_consts[31]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l&63|aj<<(uint(E)%32))+uint32(_consts[32]))))
	if ak != 1 {
		g = k
		goto c
	}
d:
	t = k + 2
	if uint32(t) < uint32(j) {
		k = t
		goto h
	}
	g = t
c:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(u)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
	F = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	G = (j - g) >> 1
	m.StepsLeft = b - 1
	aM = Fn10900(m, e+8, g, G, e+F)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u < H {
		goto j
	}
	if uint32(G) < 8 {
		goto a
	}
	I = 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if o == 43 {
		goto k
	}
	J = 0
l:
	al = base.B2i32(o == 45)
	if o == 45 {
		goto m
	}
	K = J
n:
	f = g + K
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if base.B2i32(am != 73)|base.B2i32(uint32(j-f) < 16) != 0 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if an != 110 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ao != 102 {
		goto a
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if ap != 105 {
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if aq != 110 {
		goto a
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if ar != 105 {
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if as != 116 {
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	if at != 121 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f + 16
	if o == 45 {
		goto o
	}
	ae = math.Float64frombits(uint64(0x7ff0000000000000))
p:
	c = ae
e:
	m.G0 = e + 48
	au = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if au != j {
		goto q
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	n = d + 8
	L = d + 4
	v = 0
	av = m.G0
	h = av - 16
	m.G0 = h
	if base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == v)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807))|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == v)|base.F64_ne(c, base.F64_trunc(c))) == v {
		goto r
	}
	aA = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aA&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[33])) = 6
	*(*int64)(unsafe.Add(a, _consts[34])) = 94489280506
	aC = 101
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(aC)
	*(*int32)(unsafe.Add(a, _consts[36])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[37])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[38])) = 9
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, c, h+4)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(R+aD))) = uint8(aE)
	S = R
s:
	if L != 0 {
		goto t
	}
u:
	m.G0 = h + 16
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = aG - aH
	if aF != int32(uint32(z)>>1) {
		goto g
	}
	if 2 <= uint32(z) {
		goto v
	}
w:
	ab = base.I64_reinterpret_f64(c)
	r = ab & 9223372036854775807
	W = base.B2i32(ab < 0)
	ac = 9218868437227405312
	C = float64(0)
	if base.F64_eq(c, C) != 0 {
		goto x
	}
	af = base.F64_add(base.F64_trunc(c), C)
y:
	if base.B2i32(base.B2i32(uint64(r-1) < 4503599627370495)&W|base.B2i32(r == ac)|base.B2i32(uint64(ac) < uint64(r))|base.B2i32(uint64(r-4503599627370496) < 9214364837600034816)&W == 0)&base.F64_eq(af, c) == 0 {
		goto z
	}
	if base.F64_ge(c, float64(9.007199254740992e+15)) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(c)
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))))
	if ai != 0 {
		goto d
	}
	g = k
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(s))) = g + H<<1
	c = aM
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	c = float64(0)
	goto e
k:
	J = I
	goto l
m:
	K = I
	goto n
o:
	ae = math.Float64frombits(uint64(0xfff0000000000000))
	goto p
q:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto b
r:
	N = d + 39
	w = base.I32_trunc_sat_f64_s(c)
	if 0 <= w {
		goto B
	}
	aw = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	p = 0 - w
	x = d + 9
C:
	O = N - x
	if O <= 9 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	ay = Fn622(m, x, p)
	a = m.M
	b = m.StepsLeft
	y = ay
F:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(az)
	S = y - n
	goto s
B:
	p = w
	x = n
	goto C
D:
	P = 1
	Q = int32(uint32((32-base.I32_clz(p|P))*1233) >> 12)
	ax = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[41])))
	if O < Q-base.B2i32(uint32(p) < uint32(ax))+P {
		y = N
		goto F
	}
	goto E
t:
	*(*int32)(unsafe.Add(a, uint32(L))) = S
	goto u
g:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
v:
	T = z & -2
	A = n
	B = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if aI != aJ {
		goto g
	}
	U = 2
	V = T - U
	if V != 0 {
		T = V
		A = A + 1
		B = B + U
		goto G
	}
	goto w
x:
	af = C
	goto y
z:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = X
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	goto b
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = Y
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	goto b
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, e, A, B, ay, C, D, E, F, az, aA, aB, G, H, I, aC int32
	var d, J, aD, K, aE, L, aF, aG, aH, aI, N, l, O, P, Q, aJ int32
	var R, S, T, U, aK, aL, aM, V, W, X, aN, aO, n, o, p, c int32
	var q, g, aP, i, aQ, aR, Y, r, aS, aT, s, aU, Z, aa, aV, ab int32
	var t, ac, ad, ae, af, aW, aX, ag, aY, aZ, u, f, ah, ai, aj, a0 int32
	var v, a1, a2, ak, a3, h, a4, al, am, k, a5, w, j, x, a6, a7 int32
	var an, ao, a8, a9, ba, bb, bc, bd, y int32
	var ap, z, aq, ar, as, at, au, av, aw int64
	ax = m.G0
	e = ax - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A != 0 {
		goto h
	}
	aC = m.G0
	d = aC - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+72))
	K = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+224))
	if aE != 0 {
		goto i
	}
	L = J + 72
	m.StepsLeft = b - 1
	aF = Fn6632(m, l0, L, 28, 1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+56)))
	N = aI
k:
	l = *(*int32)(unsafe.Add(a, uint32(N)+228))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	if l == 0 {
		goto l
	}
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494368, aJ, l, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = 20
	T = l0 + S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	if R != 0 {
		goto m
	}
	V = U
	W = Q
	X = T
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aO
	o = W
	p = aN
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
o:
	q = 0
	if c == q {
		v = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aP = m.G0
	i = aP - 16
	m.G0 = i
	if g != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ac = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ac, i+8)
	a = m.M
	b = m.StepsLeft
	ad = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ad)
	ae = l3 * 1
	if ae == ac {
		goto a
	}
	base.MemoryFill(m, ad, int32(0), ae)
a:
	ag = 1
q:
	m.G0 = i + 16
	if ag == 0 {
		v = q
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY-16))))
	if aZ&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	z = *(*int64)(unsafe.Add(a, uint32(f)+48))
	ah = base.I32_wrap_i64(z)
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	if aq&-4294967296 == -515396075520 {
		goto r
	}
	ai = base.I32_wrap_i64(aq) + u
s:
	ar = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aj = base.I32_wrap_i64(ar)
	if uint32(aj) < uint32(ah) {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if a0 != 0 {
		goto u
	}
	at = *(*int64)(unsafe.Add(a, uint32(f)+40))
	if uint32(aj) < uint32(base.I32_wrap_i64(at)+ah) {
		goto v
	}
	au = at & 4294967295
w:
	av = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z & av
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au & av
b:
	v = c
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+796))
	if a2 != 0 {
		goto x
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return v
h:
	B = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	C = Fn5881(m, l0, 25494368, ay, A, 7, B)
	a = m.M
	b = m.StepsLeft
	D = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	if C != 0 {
		goto y
	}
	G = B
	H = E
	I = D
z:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	c = G
	goto o
y:
	F = 0
	m.StepsLeft = b - 1
	az = Fn1633(m, l0, 17, F, e+12, F)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = az
	H = aB
	I = aA
	goto z
i:
	N = K
	goto k
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aG
	o = 0
	p = l0 + 12
	goto c
l:
	n = P
	o = 0
	p = O
	goto c
m:
	m.StepsLeft = b - 1
	aK = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = aM
	W = aK
	X = aL
	goto n
A:
	af = 0
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	aX = Fn5308(m, aW+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aX == af {
		ag = af
		goto q
	}
	goto a
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(Y != 25489032)&base.B2i32(Y != 25489056) == 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto D
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aU != 0 {
		goto E
	}
	Z = 24
F:
	aa = r + Z
G:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(aa + l2)
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)))
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto C
D:
	aa = r
	goto G
E:
	Z = 96
	goto F
r:
	ai = u
	goto s
t:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	goto b
v:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aw
	goto b
u:
	au = ar - z
	goto w
x:
	ak = 0
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a5 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = w + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1304)))
	if a6 != 0 {
		y = w
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a7 == 4 {
		y = w
		goto g
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a9, j, h+ao)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+1304)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(k)+160))
	y = bd - an
g:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y
f:
	m.G0 = h + 16
	goto e
	goto e
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+240))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 30, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+244))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494416, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 2
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<1) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494416, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 1)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+248))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 31, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+252))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494440, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 2
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<1) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494440, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 1)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+256))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 32, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+260))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494464, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 4
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<2) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494464, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 2)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+264))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 33, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+268))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494488, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 4
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<2) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494488, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 2)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+272))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 34, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+276))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494512, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 4
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<2) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494512, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 2)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+280))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 35, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+284))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494536, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 8
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<3) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494536, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 3)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, e, A, B, ay, C, D, E, F, az, aA, aB, G, H, I, aC int32
	var d, J, aD, K, aE, L, aF, aG, aH, aI, N, l, O, P, Q, aJ int32
	var R, S, T, U, aK, aL, aM, V, W, X, aN, aO, n, o, p, c int32
	var q, g, aP, i, aQ, aR, Y, r, aS, aT, s, aU, Z, aa, aV, ab int32
	var t, ac, ad, ae, af, aW, aX, ag, aY, aZ, u, f, ah, ai, aj, a0 int32
	var v, a1, a2, ak, a3, h, a4, al, am, k, a5, w, j, x, a6, a7 int32
	var an, ao, a8, a9, ba, bb, bc, bd, y int32
	var ap, z, aq, ar, as, at, au, av, aw int64
	ax = m.G0
	e = ax - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A != 0 {
		goto h
	}
	aC = m.G0
	d = aC - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+72))
	K = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+288))
	if aE != 0 {
		goto i
	}
	L = J + 72
	m.StepsLeft = b - 1
	aF = Fn6632(m, l0, L, 36, 1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+56)))
	N = aI
k:
	l = *(*int32)(unsafe.Add(a, uint32(N)+292))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	if l == 0 {
		goto l
	}
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494560, aJ, l, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = 20
	T = l0 + S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	if R != 0 {
		goto m
	}
	V = U
	W = Q
	X = T
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aO
	o = W
	p = aN
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
o:
	q = 0
	if c == q {
		v = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aP = m.G0
	i = aP - 16
	m.G0 = i
	if g != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ac = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ac, i+8)
	a = m.M
	b = m.StepsLeft
	ad = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ad)
	ae = l3 * 1
	if ae == ac {
		goto a
	}
	base.MemoryFill(m, ad, int32(0), ae)
a:
	ag = 1
q:
	m.G0 = i + 16
	if ag == 0 {
		v = q
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY-16))))
	if aZ&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	z = *(*int64)(unsafe.Add(a, uint32(f)+48))
	ah = base.I32_wrap_i64(z)
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	if aq&-4294967296 == -515396075520 {
		goto r
	}
	ai = base.I32_wrap_i64(aq) + u
s:
	ar = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aj = base.I32_wrap_i64(ar)
	if uint32(aj) < uint32(ah) {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if a0 != 0 {
		goto u
	}
	at = *(*int64)(unsafe.Add(a, uint32(f)+40))
	if uint32(aj) < uint32(base.I32_wrap_i64(at)+ah) {
		goto v
	}
	au = at & 4294967295
w:
	av = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z & av
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au & av
b:
	v = c
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+796))
	if a2 != 0 {
		goto x
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return v
h:
	B = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	C = Fn5881(m, l0, 25494560, ay, A, 7, B)
	a = m.M
	b = m.StepsLeft
	D = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	if C != 0 {
		goto y
	}
	G = B
	H = E
	I = D
z:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	c = G
	goto o
y:
	F = 0
	m.StepsLeft = b - 1
	az = Fn1633(m, l0, 17, F, e+12, F)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = az
	H = aB
	I = aA
	goto z
i:
	N = K
	goto k
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aG
	o = 0
	p = l0 + 12
	goto c
l:
	n = P
	o = 0
	p = O
	goto c
m:
	m.StepsLeft = b - 1
	aK = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = aM
	W = aK
	X = aL
	goto n
A:
	af = 0
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	aX = Fn5308(m, aW+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aX == af {
		ag = af
		goto q
	}
	goto a
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(Y != 25489032)&base.B2i32(Y != 25489056) == 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto D
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aU != 0 {
		goto E
	}
	Z = 24
F:
	aa = r + Z
G:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(aa + l2)
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)))
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto C
D:
	aa = r
	goto G
E:
	Z = 96
	goto F
r:
	ai = u
	goto s
t:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	goto b
v:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aw
	goto b
u:
	au = ar - z
	goto w
x:
	ak = 0
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a5 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = w + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1304)))
	if a6 != 0 {
		y = w
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a7 == 4 {
		y = w
		goto g
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a9, j, h+ao)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+1304)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(k)+160))
	y = bd - an
g:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y
f:
	m.G0 = h + 16
	goto e
	goto e
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+296))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 37, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494584, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 8
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<3) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494584, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 3)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+304))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 38, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+308))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494608, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 8
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<3) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494608, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 3)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, B, C, aw, D, E, F, G, ax, ay, az, H, I, J, aA int32
	var d, K, aB, L, aC, N, aD, aE, aF, aG, O, l, P, Q, R, aH int32
	var S, T, U, V, aI, aJ, aK, W, X, Y, aL, aM, n, o, p, c int32
	var q, g, aN, i, aO, aP, Z, r, aQ, aR, s, aS, aa, ab, aT, ac int32
	var t, ad, ae, af, ag, aU, aV, ah, aW, aX, u, f, ai, v, w, aY int32
	var aj, ak, x, aZ, a0, al, a1, h, a2, am, an, k, a3, y, j, z int32
	var a4, a5, ao, ap, a6, a7, a8, a9, ba, bb, A int32
	var aq, ar, as, at, au int64
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != 0 {
		goto i
	}
	aA = m.G0
	d = aA - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+312))
	if aC != 0 {
		goto j
	}
	N = K + 72
	m.StepsLeft = b - 1
	aD = Fn6632(m, l0, N, 39, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	O = aG
l:
	l = *(*int32)(unsafe.Add(a, uint32(O)+316))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	if l == 0 {
		goto m
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	S = Fn5881(m, l0, 25494632, aH, l, 7, R)
	a = m.M
	b = m.StepsLeft
	T = 20
	U = l0 + T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	if S != 0 {
		goto n
	}
	W = V
	X = R
	Y = U
o:
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aM
	o = X
	p = aL
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
p:
	q = 0
	if c == q {
		x = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aN = m.G0
	i = aN - 16
	m.G0 = i
	if g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ad = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ad, i+8)
	a = m.M
	b = m.StepsLeft
	ae = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ae)
	af = l3 * 2
	if af == ad {
		goto a
	}
	base.MemoryFill(m, ae, int32(0), af)
a:
	ah = 1
r:
	m.G0 = i + 16
	if ah == 0 {
		x = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar&-4294967296 == -515396075520 {
		goto s
	}
	ai = base.I32_wrap_i64(ar) + u
t:
	v = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	as = *(*int64)(unsafe.Add(a, uint32(f)+48))
	w = base.I32_wrap_i64(as)
	if uint32(v) < uint32(w) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aY != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(w+aj<<1) <= uint32(v) {
		ak = aj
		goto e
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
b:
	x = c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+796))
	if a0 != 0 {
		goto w
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
i:
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	D = Fn5881(m, l0, 25494632, aw, B, 7, C)
	a = m.M
	b = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if D != 0 {
		goto x
	}
	H = C
	I = F
	J = E
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	c = H
	goto p
x:
	G = 0
	m.StepsLeft = b - 1
	ax = Fn1633(m, l0, 17, G, e+12, G)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = ax
	I = az
	J = ay
	goto y
j:
	O = L
	goto l
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aE
	o = 0
	p = l0 + 12
	goto c
m:
	n = Q
	o = 0
	p = P
	goto c
n:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aK
	X = aI
	Y = aJ
	goto o
z:
	ag = 0
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	aV = Fn5308(m, aU+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aV == ag {
		ah = ag
		goto r
	}
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(Z != 25489032)&base.B2i32(Z != 25489056) == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		goto D
	}
	aa = 24
E:
	ab = r + aa
F:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ab + l2)
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(aq&-4294967296 == -498216206336)&base.B2i32(aq&4294967295 != 0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto B
C:
	ab = r
	goto F
D:
	aa = 96
	goto E
s:
	ai = u
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as & 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ak)
	goto b
v:
	ak = int32(uint32(v-w) >> 1)
	goto e
w:
	al = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	an = *(*int32)(unsafe.Add(a, uint32(am)+248))
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = al
	if an == al {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a3 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if a4 != 0 {
		A = y
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a5 == 4 {
		A = y
		goto h
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ao)
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a7, j, h+ap)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	A = bb - ao
h:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = A
g:
	m.G0 = h + 16
	goto f
	goto f
}
func Fn6302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, e, A, B, ay, C, D, E, F, az, aA, aB, G, H, I, aC int32
	var d, J, aD, K, aE, L, aF, aG, aH, aI, N, l, O, P, Q, aJ int32
	var R, S, T, U, aK, aL, aM, V, W, X, aN, aO, n, o, p, c int32
	var q, g, aP, i, aQ, aR, Y, r, aS, aT, s, aU, Z, aa, aV, ab int32
	var t, ac, ad, ae, af, aW, aX, ag, aY, aZ, u, f, ah, ai, aj, a0 int32
	var v, a1, a2, ak, a3, h, a4, al, am, k, a5, w, j, x, a6, a7 int32
	var an, ao, a8, a9, ba, bb, bc, bd, y int32
	var ap, z, aq, ar, as, at, au, av, aw int64
	ax = m.G0
	e = ax - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A != 0 {
		goto h
	}
	aC = m.G0
	d = aC - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+72))
	K = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+232))
	if aE != 0 {
		goto i
	}
	L = J + 72
	m.StepsLeft = b - 1
	aF = Fn6632(m, l0, L, 29, 1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+56)))
	N = aI
k:
	l = *(*int32)(unsafe.Add(a, uint32(N)+236))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	if l == 0 {
		goto l
	}
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494392, aJ, l, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = 20
	T = l0 + S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	if R != 0 {
		goto m
	}
	V = U
	W = Q
	X = T
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aO
	o = W
	p = aN
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.G0 = d + 32
	c = o
o:
	q = 0
	if c == q {
		v = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c+56))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l4) | -515396075520
	aP = m.G0
	i = aP - 16
	m.G0 = i
	if g != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -515396075520
	ac = 0
	m.StepsLeft = b - 1
	Fn1206(m, c, ac, i+8)
	a = m.M
	b = m.StepsLeft
	ad = c + 48
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(ad)
	ae = l3 * 1
	if ae == ac {
		goto a
	}
	base.MemoryFill(m, ad, int32(0), ae)
a:
	ag = 1
q:
	m.G0 = i + 16
	if ag == 0 {
		v = q
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY-16))))
	if aZ&8 != 0 {
		goto b
	}
	u = 16
	f = c + u
	z = *(*int64)(unsafe.Add(a, uint32(f)+48))
	ah = base.I32_wrap_i64(z)
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	if aq&-4294967296 == -515396075520 {
		goto r
	}
	ai = base.I32_wrap_i64(aq) + u
s:
	ar = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aj = base.I32_wrap_i64(ar)
	if uint32(aj) < uint32(ah) {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if a0 != 0 {
		goto u
	}
	at = *(*int64)(unsafe.Add(a, uint32(f)+40))
	if uint32(aj) < uint32(base.I32_wrap_i64(at)+ah) {
		goto v
	}
	au = at & 4294967295
w:
	av = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z & av
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au & av
b:
	v = c
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+796))
	if a2 != 0 {
		goto x
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return v
h:
	B = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	C = Fn5881(m, l0, 25494392, ay, A, 7, B)
	a = m.M
	b = m.StepsLeft
	D = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	if C != 0 {
		goto y
	}
	G = B
	H = E
	I = D
z:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	c = G
	goto o
y:
	F = 0
	m.StepsLeft = b - 1
	az = Fn1633(m, l0, 17, F, e+12, F)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = az
	H = aB
	I = aA
	goto z
i:
	N = K
	goto k
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	n = aG
	o = 0
	p = l0 + 12
	goto c
l:
	n = P
	o = 0
	p = O
	goto c
m:
	m.StepsLeft = b - 1
	aK = Fn1633(m, l0, 17, 0, d+28, 0)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = aM
	W = aK
	X = aL
	goto n
A:
	af = 0
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	aX = Fn5308(m, aW+104, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if aX == af {
		ag = af
		goto q
	}
	goto a
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(Y != 25489032)&base.B2i32(Y != 25489056) == 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, i+8)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(s == 25454080)|base.B2i32(s == 25454032)|base.B2i32(s == 25454056) != 0 {
		goto D
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aU != 0 {
		goto E
	}
	Z = 24
F:
	aa = r + Z
G:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = base.I64_extend_i32_u(aa + l2)
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)))
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == 0)&base.B2i32(t != 25454056) != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if base.B2i32(ap&-4294967296 == -498216206336)&base.B2i32(ap&4294967295 != 0) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(c) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, g, 2, i+8)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516600
	goto C
D:
	aa = r
	goto G
E:
	Z = 96
	goto F
r:
	ai = u
	goto s
t:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	goto b
v:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aw
	goto b
u:
	au = ar - z
	goto w
x:
	ak = 0
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+248))
	*(*int32)(unsafe.Add(a, uint32(al)+248)) = ak
	if am == ak {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if 1 < a5 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = w + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1304)))
	if a6 != 0 {
		y = w
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if a7 == 4 {
		y = w
		goto g
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+1304)) = uint8(an)
	ao = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, a9, j, h+ao)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+1304)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(k)+160))
	y = bd - an
g:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y
f:
	m.G0 = h + 16
	goto e
	goto e
}
func Fn6326(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var i, X, Y, e, Z, aa, s, ab, ac, ad, ae, c, t, af, ag, u int32
	var ah, ai, aj, ak, al, am, an, ao, ap, g, v, w, x, q, aq, y int32
	var ar, z, j, A, k, l, as, at, B, C, D, f, au, av, E, aw int32
	var ax, ay, az, d, F, aA, aB, G, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, h, H, I, J, r, aL, K, aM, L, n, N, o, p, aN, aO int32
	var O, P, Q int32
	var R, S, T, U, V, W int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X-16))))
	if Y&8 != 0 {
		goto f
	}
	if i != 0 {
		goto g
	}
	f = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au-16))))
	if av&8 != 0 {
		d = f
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if U&-4294967296 == -515396075520 {
		d = f
		goto a
	}
	E = base.I32_wrap_i64(U)
	if E == 0 {
		d = f
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(V&8 == 0) == 0 {
		goto h
	}
	if V&16 == 0 {
		d = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aw != 0 {
		d = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ax != 0 {
		d = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ay != 0 {
		d = 1
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(az != 0)
a:
	F = d
i:
	if F != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA-16))))
	if aB&8 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 25489056 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aF == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(uint32(h) < 25493792)|base.B2i32(25494656 <= uint32(h)) != 0 {
		goto j
	}
	H = 25494368
	if uint32(h) < uint32(H) {
		goto k
	}
	I = H
l:
	if uint32(h) < 25494080 {
		goto m
	}
	J = I
n:
	r = base.I32_div_s(h-J, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[42])))
	K = aL
p:
	aM = base.I32_div_u_s(aH-aI, K)
	L = aM
q:
	if uint32(L) < uint32(l1) {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if W&-4294967296 != -523986010112 {
		goto r
	}
	n = 0
s:
	N = n + l1 - 1
	if uint32(N) <= uint32(n) {
		goto e
	}
	o = n
	p = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aN)
	O = 1
	P = o + O
	Q = p - O
	if uint32(P) < uint32(Q) {
		o = P
		p = Q
		goto t
	}
e:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i != 0 {
		goto u
	}
	e = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z-16))))
	if aa&8 != 0 {
		c = e
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if R&-4294967296 == -515396075520 {
		c = e
		goto b
	}
	s = base.I32_wrap_i64(R)
	if s == 0 {
		c = e
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(s+40)))
	if base.B2i32(S&8 == 0) == 0 {
		goto v
	}
	if S&16 == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ab != 0 {
		c = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ac != 0 {
		c = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ad != 0 {
		c = 1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ae != 0)
b:
	t = c
w:
	if t != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af-16))))
	if ag&8 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 25489056 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+16)))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(uint32(g) < 25493792)|base.B2i32(25494656 <= uint32(g)) != 0 {
		goto x
	}
	v = 25494368
	if uint32(g) < uint32(v) {
		goto y
	}
	w = v
z:
	if uint32(g) < 25494080 {
		goto A
	}
	x = w
B:
	q = base.I32_div_s(g-x, int32(24))
	if base.B2i32(14 < uint32(q))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(q)%32))&1 == 0) != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[42])))
	y = aq
D:
	ar = base.I32_div_u_s(am-an, y)
	z = ar
E:
	if uint32(z) < uint32(l1) {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if T&-4294967296 != -523986010112 {
		goto F
	}
	j = 0
G:
	A = j + l1 - 1
	if uint32(A) <= uint32(j) {
		goto e
	}
	k = j
	l = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(as)
	B = 1
	C = k + B
	D = l - B
	if uint32(C) < uint32(D) {
		k = C
		l = D
		goto H
	}
	goto e
u:
	z = i
	goto E
v:
	t = 1
	goto w
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = 1
	goto D
y:
	w = 25494080
	goto z
A:
	x = 25493792
	goto B
F:
	j = base.I32_wrap_i64(T)
	goto G
g:
	L = i
	goto q
h:
	F = 1
	goto i
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = 1
	goto p
k:
	I = 25494080
	goto l
m:
	J = 25493792
	goto n
r:
	n = base.I32_wrap_i64(W)
	goto s
}
func Fn6422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, c, ai, q, e, E, f, d, F, aj, i, G, r, H, I int32
	var s, J, K, t, g, u, ak, al, v, j, L, am, k, N, l, O int32
	var n, w, P, an, ao, x, ap, aq, Q, R, S, T, y, U, V, ar int32
	var as, o, z, at, au, av, W, X, h, aw, ax, A, ay, az, aA, aB int32
	var B, aC, aD, Y, Z, aE, aF, aG, aa, ab, ac, aH, C, aI, aJ, ad int32
	var aK, aL, aM, aN, D, ae, af, ag, aO int64
	p = 0
	ah = m.G0
	c = ah - 128
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 28
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	q = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 500001 <= uint32(e) {
		goto g
	}
	f = e + 2
	if 7 <= uint32(e) {
		goto h
	}
	Q = q
	R = p
i:
	S = 3
	T = Q + R<<(uint(S)%32)
	y = T
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = -523986010112
	U = y + 8
	if uint32(U) < uint32(T+f<<(uint(S)%32)) {
		y = U
		goto j
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar + f
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 16
	if e != 0 {
		goto k
	}
l:
	X = 8
	h = c + X
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aw-16))) = aN
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ax-X))) = D
	if D&-4294967296 != -498216206336 {
		goto b
	}
	A = base.I32_wrap_i64(D)
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+6)))
	if aB&2 == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ae&-4294967296 != -498216206336 {
		goto a
	}
	B = base.I32_wrap_i64(ae)
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)))
	if base.B2i32(Y != 25515568)&base.B2i32(Y != 25515592) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(B+16)))
	if af&96 != 0 {
		goto a
	}
	Z = base.I32_wrap_i64(af)
	if Z&128|base.B2i32(Z&7 == 6) != 0 {
		goto a
	}
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(B+32))))
	if ag == 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag))+8)))
	if aE&14 == 0 {
		goto b
	}
a:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(A+56)))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)+840))
	if aa != 0 {
		goto m
	}
	ab = A
n:
	*(*int64)(unsafe.Add(a, uint32(aF-8))) = base.I64_extend_i32_u(ab) | -498216206336
b:
	m.StepsLeft = b - 1
	ac = Fn5155(m, l0, h, 0, 0)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto o
	}
p:
	C = ac
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != ad {
		goto q
	}
r:
	m.G0 = c + 128
	m.StepsLeft = b
	return C
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 118, E, 1)
	a = m.M
	b = m.StepsLeft
	C = E
	goto c
h:
	d = c + 40
	F = c + 64
	if f == 1 {
		goto t
	}
u:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = 1
	if f == G {
		goto v
	}
	s = f + i
	if base.B2i32(uint32(s) < uint32(f))|base.B2i32(134217727 < uint32(s)) != 0 {
		t = 0
		goto d
	}
	J = 1
	K = 3
	t = int32(uint32(J<<(uint(0-base.I32_clz(s<<(uint(K)%32)-J))%32)) >> (uint(K) % 32))
d:
	g = t
e:
	if g == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != F {
		goto x
	}
	v = g
y:
	m.StepsLeft = b - 1
	j = Fn163(m, d, v)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto z
	}
A:
	x = base.B2i32(j != 0)
f:
	if x == 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Q = aq
	R = ap
	goto i
x:
	m.StepsLeft = b - 1
	l = Fn163(m, d, g)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto C
	}
D:
	x = base.B2i32(l != 0)
	goto f
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj == F {
		v = 16
		goto y
	}
	goto u
v:
	if i == 0 {
		t = G
		goto d
	}
	if 134217727 < uint32(i) {
		g = 0
		goto e
	}
	r = 1
	H = i << (uint(r) % 32)
	I = H << 3
	g = base.B2i32(7 < uint32(r<<(uint(0-base.I32_clz(I-r))%32)-I)) | H
	goto e
w:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u&1 != 0 {
		goto E
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+74)) = uint8(ak)
F:
	x = 0
	goto f
E:
	m.StepsLeft = b - 1
	Fn6732(m, u&-2)
	a = m.M
	b = m.StepsLeft
	goto F
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = k + L
	if !(uint32(N) < uint32(L+am<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
		goto A
	}
	aK = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(k+j))) = aK
	k = k + 8
	goto G
C:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = 0
	w = O
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = n + O
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(P) < uint32(w+an<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, w)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		goto D
	}
	aL = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(n+l))) = aL
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = n + 8
	w = ao
	goto H
B:
	C = 0
	goto c
k:
	o = V
	z = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(at) <= uint32(z) {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(av+o)))
	*(*int64)(unsafe.Add(a, uint32(au+o))) = aM
	W = z + 1
	if e != W {
		o = o + 8
		z = W
		goto I
	}
	goto l
m:
	ab = aa
	goto n
o:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int64)(unsafe.Add(a, uint32(aH-16)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aO
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn6431(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, q, ac, j, ad, k, ae, z, af, ag, ah, ai int32
	var r, aj, ak, s, al, am, an, ao, A, t, B, C, ap, aq, u, D int32
	var d, ar, E, as, g, h, v, F, l, e, G, at, n, au, H, I int32
	var av, J, K, aw, i, f, L, ax, N, w, O, P, o, ay, p, az int32
	var aA, Q, aB, R, aC, x, y, aD, aE, S, aF, aG, T int32
	var U, V, W, aH, aI, X, aJ int64
	_ = an
	Y = m.G0
	c = Y - 1056
	m.G0 = c
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z == 1 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ab != 1 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn926(m, 8550210)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac == 0 {
		goto a
	}
	j = c + 32
	ad = m.G0
	k = ad - 16
	m.G0 = k
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	z = Fn918(m, ae, 1, k+8)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	U = *(*int64)(unsafe.Add(a, uint32(k)+8))
	V = 1000000000
	W = base.I64_div_u_s(U, V)
	*(*int64)(unsafe.Add(a, uint32(j))) = W
	aH = U - W*V
	*(*uint32)(unsafe.Add(a, uint32(j)+8)) = uint32(aH)
i:
	m.G0 = k + 16
	ag = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ah = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[44])), base.Ui32(int32(1))))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ah
	r = 16
	*(*int32)(unsafe.Add(a, uint32(c+r))) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aj = base.I32_div_s(ag, int32(1000))
	X = 1000000
	aJ = base.I64_div_s(base.I64_extend_i32_s(aj)+aI*X, X)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	ak = m.G0
	s = ak - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	m.StepsLeft = b - 1
	al = Fn996(m, j, 1024, 8469032, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + r
	if 1024 <= uint32(al) {
		goto j
	}
	ao = m.G0
	A = 16
	t = ao - A
	m.G0 = t
	B = m.G1
	C = B + 44
	ap = *(*int32)(unsafe.Add(a, uint32(B+48)))
	aq = m.G0
	u = aq - A
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ap
	m.StepsLeft = b - 1
	Fn924(m)
	a = m.M
	b = m.StepsLeft
	D = c + 32 - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = D + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ar == 47 {
		D = d
		goto k
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948556)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	g = 0
	h = -1
	v = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = as + v<<3
	l = *(*int32)(unsafe.Add(a, uint32(F-8)))
	m.StepsLeft = b - 1
	e = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(h != -1)&base.B2i32(uint32(e) <= uint32(g)) != 0 {
		i = g
		f = h
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(e == 0)&base.B2i32(G != 47) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	at = Fn1011(m, d, l, e)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		i = g
		f = h
		goto c
	}
	if e != 0 {
		goto n
	}
	J = G
o:
	K = J & 255
	if K == 47 {
		goto d
	}
	if K != 0 {
		i = g
		f = h
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = l
	aw = *(*int32)(unsafe.Add(a, uint32(F-4)))
	i = e
	f = aw
c:
	L = v - 1
	if L != 0 {
		g = i
		h = f
		v = L
		goto m
	}
	m.StepsLeft = b - 1
	Fn1030(m, 25948556)
	a = m.M
	b = m.StepsLeft
	if f != -1 {
		goto p
	}
q:
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax+40))) = 44
	o = -1
r:
	m.G0 = u + 16
	if o == -1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	az = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aA = m.Wasi_snapshot_preview1.Path_unlink_file(m, o, p, az)
	a = m.M
	b = m.StepsLeft
	Q = aA & 65535
	if Q != 0 {
		goto t
	}
	R = 0
u:
	if R == 0 {
		goto b
	}
	aC = m.G1
	x = aC + 40
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	switch y - 44 {
	case 0, 19:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	default:
	}
	if y == 31 {
		goto e
	}
	if y != 2 {
		goto b
	}
e:
	m.StepsLeft = b - 1
	aD = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aE = m.Wasi_snapshot_preview1.Path_remove_directory(m, o, p, aD)
	a = m.M
	b = m.StepsLeft
	S = aE & 65535
	if S != 0 {
		goto v
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG != 54 {
		goto b
	}
	T = x
x:
	*(*int32)(unsafe.Add(a, uint32(T))) = 44
b:
	m.G0 = t + 16
a:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn964(m, aa)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(af+40))) = z
	goto i
j:
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	an = Fn985(m, 8635206, 56, 1, am)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	N = i + d - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O == 47 {
		N = w
		goto y
	}
	if O != 0 {
		goto z
	}
	P = 8582255
A:
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	o = f
	goto r
l:
	m.StepsLeft = b - 1
	Fn1030(m, 25948556)
	a = m.M
	b = m.StepsLeft
	goto q
n:
	n = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n+(l-1)))))
	if au != 47 {
		I = n
		goto C
	}
	H = n - 1
	if H != 0 {
		n = H
		goto B
	}
	I = 0
C:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	J = av
	goto o
z:
	P = w
	goto A
s:
	ay = m.G1
	T = ay + 40
	goto x
t:
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB+40))) = Q
	R = -1
	goto u
v:
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF+40))) = S
	goto w
}
func Fn6464(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, A, b, q, i, r, j, B, d, k, l, C, D, E, s, F int32
	var e, t, n, G, H, u, I, v, f, w, o, J, K, L, g, x int32
	var p, N, O, P, y int32
	var Q, z int64
	h = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if q == h {
		goto e
	}
	y = q
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return y
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617800
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if i == 0 {
		goto g
	}
	r = 1
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	B = Fn1018(m, j)
	a = m.M
	c = m.StepsLeft
	d = r
	k = j
	l = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	m.StepsLeft = c - 1
	Fn2449(m, b+72, b+24)
	a = m.M
	c = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if C == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto b
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	m.StepsLeft = c - 1
	Fn2449(m, b+52, b+8)
	a = m.M
	c = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if F != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if e == t {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(u)
	if u != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = I
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if f == w {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if o != 0 {
		goto m
	}
n:
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if L != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if g == x {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if p != 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	y = P
	goto f
g:
	d = 0
	k = i
	l = h
	goto c
h:
	d = r
	k = 1
	l = h
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = D
	goto l
j:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	goto k
m:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = c - 1
	m.T0[K].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = c - 1
	m.T0[O].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	goto p
}
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, v, k, w, x, l, n, y, z, A, B, o, p, C, D int32
	var E, F, G, H, f, I, g, q, h, r, s, i, J, j, t, d int32
	var K, L, N, O int32
	var e int64
	u = m.G0
	b = u - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	k = 48
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + k
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 32 | 4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	l = b + k
	n = b + 92
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if o != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	C = Fn7007(m, l0, l1, n, l)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto b
	}
c:
	d = 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = b + 96
	m.StepsLeft = c
	return d
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if E == 0 {
		goto f
	}
	q = 1
	if l3 == 0 {
		d = q
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	r = 40
	if h&r == r {
		goto g
	}
	s = 0
h:
	if h&2|s != 0 {
		d = q
		goto a
	}
	i = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	j = Fn5450(m, l0, J, i)
	a = m.M
	c = m.StepsLeft
	if j == i {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8515174
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	m.StepsLeft = c - 1
	Fn11038(m, l0, 102, b+16, 1)
	a = m.M
	c = m.StepsLeft
	t = j
i:
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto c
j:
	m.StepsLeft = c - 1
	D = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, n, l)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		goto c
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p != 0 {
		goto j
	}
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if H&2 == 0 {
		goto k
	}
	f = 0
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	g = Fn5450(m, l0, I, f)
	a = m.M
	c = m.StepsLeft
	if g == f {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8513912
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn11038(m, l0, 102, b, 1)
	a = m.M
	c = m.StepsLeft
	t = g
	goto i
k:
	d = 1
	goto a
g:
	s = h & 80
	goto h
}
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, z, b, A, B, C, d, D, E, g, e, F, G, i, H, I int32
	var p, J, q, h, K, L, N, r, s, O, P, Q, R, t, u, S int32
	var T, v, U, V, W, X, j, Y, k, w, l, Z, n, x, o int32
	var y, aa, ab, ac int64
	f = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(f)
	m.StepsLeft = c - 1
	D = Fn6859(m, l0, A, B, d+12, d)
	a = m.M
	c = m.StepsLeft
	if D == f {
		h = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	g = base.I32_wrap_i64(y)
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch base.I32_wrap_i64(int64(uint64(y)>>32))&255 - 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if g&24 != 0 {
		h = f
		goto a
	}
	i = int32(uint32(g) >> 8)
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p = int32(uint32(I)>>6) & 31
	if uint32(i) < uint32(p) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = J + (i-p)<<3
i:
	ab = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ab
b:
	h = 1
a:
	m.G0 = d + 16
	if h != 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac | -498216206336
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	r = b + 28
	s = b + 8
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	S = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, s, r, l4)
	a = m.M
	c = m.StepsLeft
	v = S
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	j = l0 + 1104
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if j == Y {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	l = l0 + 1128
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == Z {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	o = v
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return o
e:
	*(*int64)(unsafe.Add(a, uint32(l4))) = -523986010112
	goto b
g:
	m.StepsLeft = c - 1
	G = Fn6155(m, e, g, l4)
	a = m.M
	c = m.StepsLeft
	h = G
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int64)(unsafe.Add(a, uint32(F+g<<3)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aa
	goto b
h:
	q = e + i<<3 + 16
	goto i
j:
	o = 1
	goto d
k:
	o = 0
	goto d
c:
	m.StepsLeft = c - 1
	T = Fn6978(m, l0, l1, s, r, l4)
	a = m.M
	c = m.StepsLeft
	v = T
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = k + 3936
	w = *(*int32)(unsafe.Add(a, uint32(k)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = w
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+3940)) = j
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = n + 3816
	x = *(*int32)(unsafe.Add(a, uint32(n)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3820)) = l
	goto p
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ad, c, E, s, F, g, ae, h, G, af, d, ag, ah, H, ai int32
	var aj, ak, al, am, an, t, I, u, ao, ap, aq, v, ar, as, o, at int32
	var au, J, av, k, aw, ax, K, ay, L, N, az, aA, aB, aC, aD, aE int32
	var l, O, P, Q, aF, w, aG, x, R, aH, aI, aJ, S, aK, aL, y int32
	var T, aM, i, aN, f, U, V, z, W, A, aO, X, aP, B, aQ, aR int32
	var e, aS, Y, aT, aU, Z, j, C, aa, p, q, aV, aW, ab, aX, D int32
	var aY, aZ, a0, a1 int32
	var r, ac int64
	_ = aR
	n = 0
	ad = m.G0
	c = ad - 176
	m.G0 = c
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = r
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = r
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l2
	s = 2
	if l1 == E {
		goto g
	}
	F = n
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+170)) = uint8(F)
	g = c + 120
	ae = m.G0
	h = ae - 400
	m.G0 = h
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if G != 0 {
		goto i
	}
j:
	m.G0 = h + 400
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0 + 184
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = O + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 8
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if P != 0 {
		goto k
	}
l:
	w = 1
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+w<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aG
	x = 0
	R = c + 120
	m.StepsLeft = b - 1
	aH = Fn6541(m, c+8, l2, l3, R, l4)
	a = m.M
	b = m.StepsLeft
	if aH == x {
		y = x
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+170)))
	if aI&2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aK = Fn6539(m, l0, c+120, 470)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		y = x
		goto c
	}
d:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+170)))
	y = int32(uint32(aL&2) >> 1)
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if T != 0 {
		goto n
	}
o:
	i = c + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if aN != 1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3108(m, f+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, f+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, f)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if U != f+152 {
		goto p
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != f+12 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
e:
	z = *(*int32)(unsafe.Add(a, uint32(i)+60))
	W = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if W != 0 {
		goto t
	}
	B = z
u:
	if B != 52 {
		goto v
	}
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if aQ != 0 {
		goto x
	}
y:
	e = c + 120
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if aS&4 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if Y == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	aU = aT & 251
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(aU)
f:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	j = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Z
	if j != 0 {
		goto z
	}
A:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aY&1 != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.G0 = c + 176
	m.StepsLeft = b
	return y
g:
	F = s
	goto h
D:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(G)+296))
	m.StepsLeft = b - 1
	d = Fn6592(m, h+8, l0, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6603(m, d)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 25432296
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+388)))
	if 3 <= uint32(aC) {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	goto j
G:
	m.StepsLeft = b - 1
	ah = Fn6597(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H == 2 {
		goto I
	}
J:
	if H == 1 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if al == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = t & 3
	if 2 <= uint32(I) {
		goto M
	}
	v = t & -4
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if ar&1 != 0 {
		goto N
	}
	o = v
O:
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if at&1 != 0 {
		goto P
	}
	J = o
Q:
	av = *(*int32)(unsafe.Add(a, uint32(J+32)))
	k = av
a:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = *(*int64)(unsafe.Add(a, uint32(aw+24)))
	if ac&-4294967296 == -523986010112 {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac))+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
R:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	m.StepsLeft = b - 1
	ay = Fn6598(m, d, h+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L < 0 {
		goto S
	}
	N = L
T:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	m.StepsLeft = b - 1
	az = Fn6599(m, d)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	aB = az | aA&254
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(aB)
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if ai == 2 {
		goto R
	}
	goto J
K:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	k = ak
	goto a
L:
	am = *(*int32)(unsafe.Add(a, uint32(d)+360))
	k = am
	goto a
M:
	if I == 3 {
		goto F
	}
	u = t & -4
	ao = 0
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if ap&1 == ao {
		k = u
		goto a
	}
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	k = aq & -8
	goto a
N:
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	o = as & -8
	goto O
P:
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	J = au & -8
	goto Q
S:
	N = K
	goto T
k:
	Q = *(*int32)(unsafe.Add(a, uint32(O)+568))
	if Q == 0 {
		w = s
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P)+296))
	if aF != Q {
		w = s
		goto b
	}
	goto l
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+360))
	if S == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, l0, R)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	Fn3111(m, c+8, T, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	A = z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn3110(m, A)
	a = m.M
	b = m.StepsLeft
	X = 52
	if uint32(aO+X) < uint32(z+W*52) {
		A = A + X
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+60))
	B = aP
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	aR = Fn3110(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aa != 0 {
		goto V
	}
	D = C
W:
	if j+12 != D {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto A
V:
	p = C
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if q != 0 {
		goto aa
	}
ab:
	ab = p + 4
	if uint32(ab) < uint32(C+aa<<2) {
		p = ab
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	D = aX
	goto W
aa:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if aV&1 != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto ad
X:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto Y
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	a1 = a0 & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(a1)
	goto C
}
func Fn6548(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var au, e, Q, av, b, R, s, aw, ax, ay, az, aA, aB, t, S, u int32
	var aC, aD, aE, v, aF, aG, k, aH, aI, T, aJ, f, aK, aL, U, aM int32
	var w, V, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, x, W, y, aX int32
	var aY, aZ, z, a0, a1, l, a2, a3, X, a4, g, a5, Y, a6, A, Z int32
	var a7, a8, a9, ba, bb, bc, B, aa, C, bd, be, bf, D, bg, bh, n int32
	var bi, bj, ab, bk, h, bl, bm, E, o, bn, i, F, bo, bp, bq, ac int32
	var br, bs, bt, bu, bv, G, ad, H, bw, bx, by, I, bz, bA, p, bB int32
	var bC, ae, bD, d, af, bE, bF, bG, q, ag, ah, ai, aj, bH, bI, ak int32
	var bJ, J, bK, K, al, am, L, an, bL, bM, bN, bO, bP, bQ, N, ao int32
	var O, bR, bS, bT, P, bU, bV, r, bW, bX, ap, bY, j, bZ, b0, aq int32
	var b1, b2, b3, b4, b5 int32
	var ar, as, at int64
	_ = aL
	au = m.G0
	e = au - 400
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Q != 0 {
		goto j
	}
k:
	m.G0 = e + 400
	m.StepsLeft = c
	return
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(Q)+296))
	m.StepsLeft = c - 1
	b = Fn6592(m, e+8, l0, av)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 0 {
		goto f
	}
	s = R
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 2 {
		goto p
	}
q:
	if s == 1 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	S = t & 3
	if 2 <= uint32(S) {
		goto t
	}
	v = t & -4
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aF&1 != 0 {
		goto u
	}
	k = v
v:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if aH&1 != 0 {
		goto w
	}
	T = k
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(T+32)))
	f = aJ
a:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if aK&8 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	aL = Fn6593(m, b)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != 0 {
		s = U
		goto o
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25432296
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	if 3 <= uint32(b3) {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	goto k
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 2 {
		goto f
	}
	goto q
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	f = ay
	goto a
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+360))
	f = aA
	goto a
t:
	if S == 3 {
		goto A
	}
	u = t & -4
	aC = 0
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if aD&1 == aC {
		f = u
		goto a
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	f = aE & -8
	goto a
u:
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	k = aG & -8
	goto v
w:
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	T = aI & -8
	goto x
y:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = 1
	if uint32(w-V) <= uint32(V) {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 2 {
		goto C
	}
D:
	if Z == 1 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ba == 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	aa = B & 3
	if 2 <= uint32(aa) {
		goto G
	}
	D = B & -4
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bg&1 != 0 {
		goto H
	}
	n = D
I:
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bi&1 != 0 {
		goto J
	}
	ab = n
K:
	bk = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	h = bk
b:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int64)(unsafe.Add(a, uint32(bl+24)))
	if as&-4294967296 == -523986010112 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(as))+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
L:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	o = e + 4
	bn = m.G0
	i = bn - 16
	m.G0 = i
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(F-E) <= uint32(E) {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = a6
	goto g
B:
	if w != 2 {
		goto Q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN == 2 {
		aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+288))
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
		A = aR
		goto g
	}
Q:
	if w == 1 {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aU == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	W = x & 3
	if 2 <= uint32(W) {
		goto T
	}
	z = x & -4
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if a0&1 != 0 {
		goto U
	}
	l = z
V:
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if a2&1 != 0 {
		goto W
	}
	X = l
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(X+32)))
	g = a4
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(a5+24)))
	if ar&-4294967296 == -523986010112 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar))+60))
	if Y != 0 {
		goto P
	}
	A = 0
	goto g
R:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	g = aT
	goto c
S:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+360))
	g = aV
	goto c
T:
	if W == 3 {
		goto O
	}
	y = x & -4
	aX = 0
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if aY&1 == aX {
		g = y
		goto c
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	g = aZ & -8
	goto c
U:
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	l = a1 & -8
	goto V
W:
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	X = a3 & -8
	goto X
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a7 == 2 {
		goto L
	}
	goto D
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	h = a9
	goto b
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+360))
	h = bb
	goto b
G:
	if aa == 3 {
		goto n
	}
	C = B & -4
	bd = 0
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if be&1 == bd {
		h = C
		goto b
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	h = bf & -8
	goto b
H:
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	n = bh & -8
	goto I
J:
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	ab = bj & -8
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = K
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al < 0 {
		goto Z
	}
	am = al
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = am
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = 1
	if uint32(L-an) <= uint32(an) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if F != 2 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 2 {
		goto h
	}
	if o != 0 {
		goto ac
	}
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = bq
i:
	m.G0 = i + 16
	goto Y
ae:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	if F == ac {
		goto af
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bt == 0 {
		goto ag
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ad = G & 3
	if 2 <= uint32(ad) {
		goto ah
	}
	I = G & -4
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bz&1 != 0 {
		goto ai
	}
	p = I
aj:
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if bB&1 != 0 {
		goto ak
	}
	ae = p
al:
	bD = *(*int32)(unsafe.Add(a, uint32(ae+32)))
	d = bD
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af != 0 {
		goto am
	}
	J = 0
an:
	if o == 0 {
		K = J
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	K = J
	goto i
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(o))) = bp | -2147483648
	goto ad
af:
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	d = bs
	goto d
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d = bu
	goto d
ah:
	if ad == 3 {
		goto ae
	}
	H = G & -4
	bw = 0
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bx&1 == bw {
		d = H
		goto d
	}
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	d = by & -8
	goto d
ai:
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	p = bA & -8
	goto aj
ak:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	ae = bC & -8
	goto al
am:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ag = 33
	ah = q + ag
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = ah + ai
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q+32))))
	ak = 12
	m.StepsLeft = c - 1
	bJ = Fn6877(m, bE, bF, aj, aj+(bH-(ai+int32(uint32(bI)>>2)&ak))-ag, ah, af, i+ak)
	a = m.M
	c = m.StepsLeft
	J = bJ
	goto an
Z:
	am = 1
	goto aa
ao:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	b2 = aq&1 | b1&254
	*(*uint8)(unsafe.Add(a, uint32(l1)+50)) = uint8(b2)
	goto z
ab:
	if L == 2 {
		goto ap
	}
aq:
	if L == 1 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bO == 0 {
		goto as
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ao = N & 3
	if 2 <= uint32(ao) {
		goto at
	}
	P = N & -4
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if bU&1 != 0 {
		goto au
	}
	r = P
av:
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if bW&1 != 0 {
		goto aw
	}
	ap = r
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	j = bY
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int64)(unsafe.Add(a, uint32(bZ+24)))
	if at&-4294967296 == -523986010112 {
		goto ay
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(at))+104)))
	aq = b0
az:
	goto ao
ay:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bL == 2 {
		aq = 0
		goto az
	}
	goto aq
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	j = bN
	goto e
as:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
	j = bP
	goto e
at:
	if ao == 3 {
		goto aA
	}
	O = N & -4
	bR = 0
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if bS&1 == bR {
		j = O
		goto e
	}
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	j = bT & -8
	goto e
au:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	r = bV & -8
	goto av
aw:
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	ap = bX & -8
	goto ax
}
func Fn6595(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, j, l, k, g, n, o, p, q, r, s, t, e, h, b, i int32
	var u, v, d, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	j = Fn1061(m, 120)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		b = j
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+112))
	k = 0
	g = 120
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = *(*int32)(unsafe.Add(a, uint32(p)+968))
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3511(m, l+832)
	a = m.M
	c = m.StepsLeft
	switch k {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(v)
	d = b + 44
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	switch w {
	case 0:
		goto e
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 2
	N = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+100))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = U
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 2 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A != 1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch B {
	case 0, 7:
		goto k
	default:
	}
b:
	m.StepsLeft = c
	return b
l:
	if h != 0 {
		b = h
		goto d
	}
	m.StepsLeft = c
	return 0
f:
	goto l
a:
	h = 0
	goto f
c:
	if e != 0 {
		h = e
		goto f
	}
	if f == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6684(m, f)
	a = m.M
	c = m.StepsLeft
	goto a
g:
	m.StepsLeft = c - 1
	t = Fn1061(m, g)
	a = m.M
	c = m.StepsLeft
	e = t
	goto c
i:
	m.StepsLeft = c - 1
	s = Fn1064(m, k, g)
	a = m.M
	c = m.StepsLeft
	e = s
	goto c
h:
	m.StepsLeft = c - 1
	r = Fn1063(m, g, 1)
	a = m.M
	c = m.StepsLeft
	e = r
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	J = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	goto e
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C - D
	goto b
}
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ar, c, as, J, at, au, av, aw, K, L, ax, h, N, ay, q int32
	var az, O, aA, aB, aC, aD, P, r, aE, Q, R, S, T, aF, U, V int32
	var s, l, aG, aH, W, aI, aJ, aK, t, u, d, X, n, Y, e, Z int32
	var i, aa, aL, aM, ab, v, w, x, ac, aN, aO, aP, aQ, aR, o, ad int32
	var f, ae, j, af, aS, aT, ag, y, z, A, ah, aU, aV, aW, aX, aY int32
	var ai, p, g, aj, k, ak, aZ, a0, al, B, C, D, am, a1, a2, a3 int32
	var a4, a5, E, a6, a7 int32
	var an, ao, ap, aq, F, G, H int64
	_ = aw
	I = 0
	ar = m.G0
	c = ar - 32
	m.G0 = c
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	if J == I {
		goto k
	}
	if base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(l7)%32))&1 == 0)|base.B2i32(28 <= uint32(l7)) != 0 {
		goto l
	}
	if l7 != 0 {
		goto m
	}
	W = 25515568
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(l7<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	aK = Fn5881(m, l0, W, aI, J, aJ, 0)
	a = m.M
	b = m.StepsLeft
	t = aK
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if t != 0 {
		goto h
	}
	E = 0
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	m.G0 = c + 32
	m.StepsLeft = b
	return E
h:
	u = 0
	m.StepsLeft = b - 1
	d = Fn3237(m, l0, l7, base.B2i32(l8 != u), c+20)
	a = m.M
	b = m.StepsLeft
	if d == u {
		E = u
		goto i
	}
	if l7 == 1 {
		goto p
	}
	X = l3
q:
	an = base.I64_extend_i32_u(X&65535 | l2<<16)
	*(*int64)(unsafe.Add(a, uint32(d+16))) = an | -541165879296
	if base.B2i32(an&96 == 0) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(l1)
	o = 1
	ad = 24
	G = *(*int64)(unsafe.Add(a, uint32(c+ad)))
	*(*int64)(unsafe.Add(a, uint32(d+ad))) = G
	if uint64(G) < 18446743571198377984 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)&-1048576)))
	if f == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if ae != d {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(o) < uint32(j) {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ag = aT + j
	if uint32(ag) < uint32(o) {
		goto e
	}
	y = 2
	z = ag
t:
	if uint32(o) < uint32(j) {
		goto u
	}
	A = j
v:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = A
	if uint32(y) < uint32(z) {
		goto w
	}
	ah = y
x:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ah - A
y:
	*(*int64)(unsafe.Add(a, uint32(d+32))) = 0
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ai != 0 {
		goto A
	}
B:
	E = d
	goto i
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	au = *(*int32)(unsafe.Add(a, uint32(at)+72))
	av = *(*int32)(unsafe.Add(a, uint32(au+56)))
	aw = base.B2i32(l7 == 1)
	if l7 == 1 {
		goto C
	}
	K = 904
D:
	L = *(*int32)(unsafe.Add(a, uint32(av+K)))
	if L != 0 {
		goto E
	}
	ax = m.G0
	h = ax - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+72))
	q = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if az != 0 {
		goto F
	}
	O = N + 72
	m.StepsLeft = b - 1
	aA = Fn6632(m, l0, O, 2, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	P = aD
H:
	r = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE
	if r == 0 {
		goto I
	}
	if l7 == 1 {
		goto J
	}
	Q = 904
K:
	R = q + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		l = S
		goto d
	}
	if l7 == 1 {
		goto L
	}
	T = 25515568
M:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l7 == 1 {
		goto N
	}
	U = 4
O:
	V = 0
	m.StepsLeft = b - 1
	s = Fn5881(m, l0, T, aF, r, U, V)
	a = m.M
	b = m.StepsLeft
	if s == V {
		l = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	l = s
d:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	m.G0 = h + 16
	t = l
	goto o
C:
	K = 908
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	goto h
F:
	P = q
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aB
	l = 0
	goto d
I:
	l = 0
	goto d
J:
	Q = 908
	goto K
L:
	T = 25515592
	goto M
N:
	U = 7
	goto O
m:
	W = 25515592
	goto n
p:
	X = l3 | 8
	goto q
r:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(d+32))) = ao
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	if ap == ao {
		goto P
	}
	aq = ap | -498216206336
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	n = 1
	Y = 24
	F = *(*int64)(unsafe.Add(a, uint32(c+Y)))
	*(*int64)(unsafe.Add(a, uint32(d+Y))) = F
	if uint64(F) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if e == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if Z != d {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(n) < uint32(i) {
		goto R
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ab = aM + i
	if uint32(ab) < uint32(n) {
		goto f
	}
	v = 2
	w = ab
S:
	if uint32(n) < uint32(i) {
		goto T
	}
	x = i
U:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = x
	if uint32(v) < uint32(w) {
		goto V
	}
	ac = v
W:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ac - x
X:
	goto z
P:
	aq = -532575944704
	goto Q
Y:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto X
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aN != 1 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if aO != 0 {
		goto b
	}
	if Z != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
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
R:
	aa = 2
	if uint32(aa) < uint32(i) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+196))
	v = aa
	w = aL + i
	goto S
T:
	x = n
	goto U
V:
	ac = w
	goto W
Z:
	m.StepsLeft = b - 1
	aP = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto Y
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto y
e:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aU != 1 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if aV != 0 {
		goto a
	}
	if ae != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(f)+172))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(aX) < uint32(aY) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	af = 2
	if uint32(af) < uint32(j) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+196))
	y = af
	z = aS + j
	goto t
u:
	A = o
	goto v
w:
	ah = z
	goto x
ac:
	m.StepsLeft = b - 1
	aW = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto ab
	}
	goto ad
A:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ai) | -489626271744
	p = 3
	H = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = H
	if uint64(H) < 18446743571198377984 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H)&-1048576)))
	if g == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aj != d {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(p) < uint32(k) {
		goto ae
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	al = a0 + k
	if uint32(al) < uint32(p) {
		goto g
	}
	B = 4
	C = al
af:
	if uint32(p) < uint32(k) {
		goto ag
	}
	D = k
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = D
	if uint32(B) < uint32(C) {
		goto ai
	}
	am = B
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = am - D
ak:
	goto B
al:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ak
g:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if a1 != 1 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if a2 != 0 {
		goto c
	}
	if aj != 0 {
		goto am
	}
j:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(a4) < uint32(a5) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto c
ae:
	ak = 4
	if uint32(ak) < uint32(k) {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	B = ak
	C = aZ + k
	goto af
ag:
	D = p
	goto ah
ai:
	am = C
	goto aj
am:
	m.StepsLeft = b - 1
	a3 = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto al
	}
	goto j
	goto j
}
func Fn6774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, i, S, T, t, U, d, V, W, X, Y, u, v, p, Z int32
	var aa, ab, ac, ad, w, ae, af, ag, ah, ai, aj, ak, al, l, am, an int32
	var q, ao, ap, aq, ar, r, as, x, at, f, au, av, n, y, z, j int32
	var A, aw, ax, ay, e, az, B, aA, aB, aC, C, aD, aE, aF, aG, aH int32
	var s, D, g, E, k, aI, aJ, aK, aL, aM, aN, aO, F, G, aP, aQ int32
	var aR, aS, H, I, J int32
	var K, o, L, aT, h, N, O, P, Q int64
	_ = ax
	R = m.G0
	c = R - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch i & 7 {
	case 0:
		n = i
		goto b
	default:
	case 4:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	t = 1
	if i&t != 0 {
		goto g
	}
	K = -523986010112
h:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
	U = m.G0
	d = U - 16
	m.G0 = d
	o = *(*int64)(unsafe.Add(a, uint32(c+40)))
	L = o & -4294967296
	if L != -489626271744 {
		goto i
	}
	r = base.I32_wrap_i64(o)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if as&8 != 0 {
		f = r
		goto a
	}
	x = r
j:
	m.StepsLeft = b - 1
	at = Fn6706(m, l0, x)
	a = m.M
	b = m.StepsLeft
	f = at
a:
	m.G0 = d + 16
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	n = f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	y = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	if n == 0 {
		goto k
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	A = 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + A
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	ax = 8637760
	ay = m.G0
	e = ay - 32
	m.G0 = e
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = az
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	if B == j {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	aH = Fn5881(m, l0, 25515568, aE, B, aG, aF)
	a = m.M
	b = m.StepsLeft
	s = aH
m:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	if s != 0 {
		goto c
	}
	k = 0
d:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if k != 0 {
		goto n
	}
	G = j
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = G
	I = aS
	J = aR
p:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	m.G0 = c + 48
	m.StepsLeft = b
	return H
f:
	m.StepsLeft = b - 1
	S = Fn6772(m, l0, i&-8, 0)
	a = m.M
	b = m.StepsLeft
	n = S
	goto b
g:
	K = base.I64_extend_i32_u(int32(uint32(i)>>(uint(t)%32))) | -541165879296
	goto h
i:
	if L == -498216206336 {
		goto q
	}
	h = o
r:
	u = 0
	if 18446743528248705024 <= uint64(h) {
		goto s
	}
	v = u
t:
	switch v {
	case 0:
		goto u
	default:
	case 2:
		goto v
	case 4:
		goto w
	case 6:
		goto x
	case 8:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	f = 0
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	m.StepsLeft = b - 1
	W = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto C
	}
	aT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	h = aT
	goto r
z:
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al
	m.StepsLeft = b - 1
	l = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto D
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am&8 != 0 {
		q = l
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn6706(m, l0, l)
	a = m.M
	b = m.StepsLeft
	q = an
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	f = q
	goto a
B:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	b = m.StepsLeft
	f = u
	goto a
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+2112))
	f = ak
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+1300))
	f = ah
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	if base.I32_wrap_i64(h) != 0 {
		goto E
	}
	w = 544
F:
	ae = *(*int32)(unsafe.Add(a, uint32(ad+w)))
	f = ae
	goto a
u:
	m.StepsLeft = b - 1
	ab = Fn1794(m, l0, base.F64_reinterpret_i64(h))
	a = m.M
	b = m.StepsLeft
	f = ab
	goto a
v:
	m.StepsLeft = b - 1
	aa = Fn1780(m, l0, base.I32_wrap_i64(h))
	a = m.M
	b = m.StepsLeft
	f = aa
	goto a
A:
	p = base.I32_wrap_i64(h)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z&8 == 0 {
		x = p
		goto j
	}
	f = p
	goto a
s:
	v = base.I32_wrap_i64(int64(uint64(h)>>32)) & 15
	goto t
E:
	w = 1876
	goto F
D:
	q = 0
	goto e
k:
	H = 0
	I = z
	J = y
	goto p
c:
	D = 0
	m.StepsLeft = b - 1
	g = Fn3237(m, l0, j, 1, e+20)
	a = m.M
	b = m.StepsLeft
	if g == D {
		k = D
		goto d
	}
	N = base.I64_extend_i32_u(int32(uint32(l5)>>2)&256&65535 | l4<<16)
	*(*int64)(unsafe.Add(a, uint32(g+16))) = N | -541165879296
	if base.B2i32(N&96 == 0) == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(l3)
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 0
H:
	E = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if E != 0 {
		goto I
	}
J:
	k = g
	goto d
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	C = *(*int32)(unsafe.Add(a, uint32(aC+904)))
	if C == 0 {
		m.StepsLeft = b - 1
		aD = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		s = aD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	goto c
G:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(g+32))) = O
	P = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if P == O {
		goto K
	}
	Q = P | -498216206336
L:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Q
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, e+24)
	a = m.M
	b = m.StepsLeft
	goto H
K:
	Q = -532575944704
	goto L
I:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(E) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, g, 3, e+24)
	a = m.M
	b = m.StepsLeft
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(k) | -498216206336
	m.StepsLeft = b - 1
	aL = Fn6838(m, l0, l1, l2, c+40, l5&-1025)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aL != 0 {
		goto M
	}
	F = 0
N:
	G = F
	goto o
M:
	F = aM
	goto N
}
func Fn6810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, v, w, x, i, j, k, l, c, d, n, o, y, z, A int32
	var p, q, r, s, e, f, t, u int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 56 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 56
		j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if j == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			l = 56
			c = k
			d = l
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				B = *(*int64)(unsafe.Add(a, uint32(c)+48))
				*(*int64)(unsafe.Add(a, uint32(d)+48)) = B
				C = *(*int64)(unsafe.Add(a, uint32(c)+40))
				*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
				D = *(*int64)(unsafe.Add(a, uint32(c)+32))
				*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
				E = *(*int64)(unsafe.Add(a, uint32(c)+24))
				*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
				F = *(*int64)(unsafe.Add(a, uint32(c)+16))
				*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
				G = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
				H = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(d))) = H
				n = 56
				o = c + n
				if uint32(o) < uint32(k+j*l) {
					c = o
					d = d + n
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 56
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p == 56 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 56
		q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		if q == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			s = 56
			e = r
			f = s
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				I = *(*int64)(unsafe.Add(a, uint32(e)+48))
				*(*int64)(unsafe.Add(a, uint32(f)+48)) = I
				J = *(*int64)(unsafe.Add(a, uint32(e)+40))
				*(*int64)(unsafe.Add(a, uint32(f)+40)) = J
				K = *(*int64)(unsafe.Add(a, uint32(e)+32))
				*(*int64)(unsafe.Add(a, uint32(f)+32)) = K
				L = *(*int64)(unsafe.Add(a, uint32(e)+24))
				*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
				N = *(*int64)(unsafe.Add(a, uint32(e)+16))
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = N
				O = *(*int64)(unsafe.Add(a, uint32(e)+8))
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
				P = *(*int64)(unsafe.Add(a, uint32(e)))
				*(*int64)(unsafe.Add(a, uint32(f))) = P
				t = 56
				u = e + t
				if uint32(u) < uint32(r+q*s) {
					e = u
					f = f + t
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 56
	}
	m.StepsLeft = b
	return l0
}
func Fn6821(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, f, l, G, g, c, h, n, Q, o, d, R, H, S, T int32
	var p, q, U, V, W, X, Y, Z, aa, ab, i, r, ac, j, s, I int32
	var t, u, J, K, v, ad, w, x, ae, af, ag, ah, ai, aj, ak, al int32
	var k, y, am, z, A, an, B, C, L, N, O, ao, P, D, E int32
	var ap, aq int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = l0 + 24
	if e == F {
		g = 32
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		g = 1
		goto g
	}
	if 134217727 < uint32(f) {
		goto k
	}
	l = 1
	G = f << 4
	g = f<<(uint(l)%32) | base.B2i32(7 < uint32(l<<(uint(0-base.I32_clz(G-l))%32)-G))
g:
	c = g << 3
	m.StepsLeft = b - 1
	h = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if e != F {
		goto l
	}
	if h != 0 {
		j = h
		s = e
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 != 0 {
		goto m
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+73)) = uint8(Q)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	E = 1
	goto a
l:
	if h == 0 {
		goto n
	}
	z = h
	A = e
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		goto p
	}
	B = A
	C = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(C))) = aq
	L = 8
	N = B + L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(N) < uint32(O+ao<<3) {
		B = N
		C = C + L
		goto q
	}
	P = O
r:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	D = z
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		D = j
		goto b
	}
	t = s
	u = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(u))) = ap
	J = 8
	K = t + J
	if uint32(K) < uint32(s+I<<3) {
		t = K
		u = u + J
		goto s
	}
	D = j
	goto b
m:
	p = 0
	q = n & -2
	U = *(*int32)(unsafe.Add(a, uint32(q)+112))
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+968))
	if Y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, U+832)
	a = m.M
	b = m.StepsLeft
	switch p {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 == 0 {
		T = 1
		*(*uint8)(unsafe.Add(a, uint32(o)+74)) = uint8(T)
		m.StepsLeft = b
		return 0
	}
	d = o & -2
	if d != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return 0
w:
	R = *(*int32)(unsafe.Add(a, uint32(d)+160))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = R + H
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = S - H
	goto x
y:
	if r == 0 {
		E = p
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = r
	s = ac
	goto h
i:
	goto y
c:
	r = 0
	goto i
d:
	if i != 0 {
		r = i
		goto i
	}
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, q)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	m.StepsLeft = b - 1
	ab = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	i = ab
	goto d
v:
	m.StepsLeft = b - 1
	aa = Fn1064(m, p, c)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto d
u:
	m.StepsLeft = b - 1
	Z = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	i = Z
	goto d
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 == 0 {
		goto z
	}
	w = 0
	x = v & -2
	ae = *(*int32)(unsafe.Add(a, uint32(x)+112))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+968))
	if ai != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, ae+832)
	a = m.M
	b = m.StepsLeft
	switch w {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(ad)
	m.StepsLeft = b
	return 0
D:
	if y == 0 {
		E = w
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y
	A = am
	goto o
j:
	goto D
e:
	y = 0
	goto j
f:
	if k != 0 {
		y = k
		goto j
	}
	if x == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, x)
	a = m.M
	b = m.StepsLeft
	goto e
A:
	m.StepsLeft = b - 1
	al = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	k = al
	goto f
C:
	m.StepsLeft = b - 1
	ak = Fn1064(m, w, c)
	a = m.M
	b = m.StepsLeft
	k = ak
	goto f
B:
	m.StepsLeft = b - 1
	aj = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	k = aj
	goto f
p:
	P = A
	goto r
}
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, b, t, u, h, i, j, k, e, v, w, x, l, n, c, o int32
	var y, z, A, B, C, D, E, f, F, G, p, q, g, r, H, I int32
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if i != 0 {
		goto a
	}
	p = j
	q = h
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*uint8)(unsafe.Add(a, uint32(l5)+4)) = uint8(g)
	r = 1
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	m.G0 = b + 32
	m.StepsLeft = d
	return r
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	k = Fn6853(m, l0, b+16, b+28, l4, l5)
	a = m.M
	d = m.StepsLeft
	if k != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	r = k
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = G
	q = F
	goto d
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	if base.B2i32(base.B2i32(c == 25511560)|base.B2i32(c == 25511672)|(base.B2i32(c == 25511648)|base.B2i32(c == 25511608))|(base.B2i32(c == 25511536)|base.B2i32(c == 25511512)|(base.B2i32(c == 25511488)|base.B2i32(c == 25511584))) == o)&base.B2i32(c != 25511464) == o {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if z&48 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != 25500332 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+24)))
	f = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto a
	}
k:
	goto h
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto g
j:
	y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = y
	goto c
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if C&2 != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	f = E
	goto c
}
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var au, r, av, aw, b, O, s, ax, ay, az, aA, aB, aC, t, P, u int32
	var aD, aE, aF, v, aG, aH, j, aI, aJ, Q, aK, f, aL, aM, R, aN int32
	var g, w, S, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, x, T, y int32
	var aY, aZ, a0, z, a1, a2, k, a3, a4, U, a5, h, a6, V, a7, A int32
	var a8, l, B, W, a9, ba, X, bb, bc, bd, be, bf, C, Y, D, bg int32
	var bh, bi, E, bj, bk, n, bl, bm, Z, bn, d, aa, bo, bp, bq, o int32
	var ab, ac, ad, ae, br, bs, af, bt, ag, ah, F, ai, bu, bv, bw, bx int32
	var by, bz, G, aj, H, bA, bB, bC, I, bD, bE, p, bF, bG, ak, bH int32
	var i, bI, bJ, al, bK, am, bL, bM, bN, bO, bP, bQ, J, an, K, bR int32
	var bS, bT, L, bU, bV, q, bW, bX, ao, bY, e, ap, aq, bZ, ar, N int32
	var b0, b1, b2 int32
	var as, at int64
	_ = aM
	au = m.G0
	r = au - 400
	m.G0 = r
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+296))
	m.StepsLeft = c - 1
	b = Fn6592(m, r+8, l0, aw)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O == 0 {
		goto f
	}
	s = O
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 2 {
		goto l
	}
m:
	if s == 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	P = t & 3
	if 2 <= uint32(P) {
		goto p
	}
	v = t & -4
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aG&1 != 0 {
		goto q
	}
	j = v
r:
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if aI&1 != 0 {
		goto s
	}
	Q = j
t:
	aK = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	f = aK
a:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if aL&8 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	aM = Fn6593(m, b)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		s = R
		goto k
	}
f:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN == 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = 1
	if uint32(w-S) <= uint32(S) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 2 {
		goto f
	}
	goto m
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	f = az
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+360))
	f = aB
	goto a
p:
	if P == 3 {
		goto w
	}
	u = t & -4
	aD = 0
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if aE&1 == aD {
		f = u
		goto a
	}
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	f = aF & -8
	goto a
q:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	j = aH & -8
	goto r
s:
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	Q = aJ & -8
	goto t
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25432296
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	if 3 <= uint32(b0) {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	m.G0 = r + 400
	m.StepsLeft = c
	return
u:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(g)
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = 1
	if uint32(B-W) <= uint32(W) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	A = a7
	goto g
v:
	if w != 2 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 2 {
		aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+288))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
		aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
		A = aS
		goto g
	}
D:
	if w == 1 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aV == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = x & 3
	if 2 <= uint32(T) {
		goto G
	}
	z = x & -4
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if a1&1 != 0 {
		goto H
	}
	k = z
I:
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if a3&1 != 0 {
		goto J
	}
	U = k
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(U+32)))
	h = a5
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int64)(unsafe.Add(a, uint32(a6+24)))
	if as&-4294967296 == -523986010112 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(as))+60))
	if V != 0 {
		goto C
	}
	A = 0
	goto g
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	h = aU
	goto b
F:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+360))
	h = aW
	goto b
G:
	if T == 3 {
		goto B
	}
	y = x & -4
	aY = 0
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if aZ&1 == aY {
		h = y
		goto b
	}
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	h = a0 & -8
	goto b
H:
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	k = a2 & -8
	goto I
J:
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	U = a4 & -8
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = 1
	if uint32(F-ai) <= uint32(ai) {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if B != 2 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 != 2 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ah = ba
N:
	m.G0 = l + 16
	goto L
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	if B == X {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd == 0 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Y = C & 3
	if 2 <= uint32(Y) {
		goto R
	}
	E = C & -4
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if bj&1 != 0 {
		goto S
	}
	n = E
T:
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bl&1 != 0 {
		goto U
	}
	Z = n
V:
	bn = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	d = bn
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa != 0 {
		goto W
	}
	ag = 0
X:
	ah = ag
	goto N
P:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	d = bc
	goto c
Q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d = be
	goto c
R:
	if Y == 3 {
		goto O
	}
	D = C & -4
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bh&1 == bg {
		d = D
		goto c
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	d = bi & -8
	goto c
S:
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	n = bk & -8
	goto T
U:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	Z = bm & -8
	goto V
W:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	o = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ab = 33
	ac = o + ab
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = ac + ad
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(o+32))))
	af = 12
	m.StepsLeft = c - 1
	bt = Fn6877(m, bo, bp, ae, ae+(br-(ad+int32(uint32(bs)>>2)&af))-ab, ac, aa, l+af)
	a = m.M
	c = m.StepsLeft
	ag = bt
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(bK)
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am == 2 {
		goto Z
	}
aa:
	if am == 1 {
		goto ab
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bO == 0 {
		goto ac
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	an = J & 3
	if 2 <= uint32(an) {
		goto ad
	}
	L = J & -4
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if bU&1 != 0 {
		goto ae
	}
	q = L
af:
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if bW&1 != 0 {
		goto ag
	}
	ao = q
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	e = bY
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if aq == 0 {
		N = ap
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	N = ap - (bZ + 33)
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	goto h
M:
	if F == 2 {
		goto ai
	}
aj:
	if F == 1 {
		goto ak
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bx == 0 {
		goto al
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = G & 3
	if 2 <= uint32(aj) {
		goto am
	}
	I = G & -4
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bD&1 != 0 {
		goto an
	}
	p = I
ao:
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if bF&1 != 0 {
		goto ap
	}
	ak = p
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	i = bH
e:
	bI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int64)(unsafe.Add(a, uint32(bI+24)))
	if at&-4294967296 == -523986010112 {
		goto ar
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(at))+104)))
	al = bJ
as:
	bK = al & 1
	goto Y
ar:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu == 2 {
		al = 0
		goto as
	}
	goto aj
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	i = bw
	goto e
al:
	by = *(*int32)(unsafe.Add(a, uint32(b)+360))
	i = by
	goto e
am:
	if aj == 3 {
		goto at
	}
	H = G & -4
	bA = 0
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bB&1 == bA {
		i = H
		goto e
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	i = bC & -8
	goto e
an:
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	p = bE & -8
	goto ao
ap:
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	ak = bG & -8
	goto aq
au:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	N = ar
	goto j
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bL == 2 {
		goto au
	}
	goto aa
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	e = bN
	goto d
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
	e = bP
	goto d
ad:
	if an == 3 {
		goto y
	}
	K = J & -4
	bR = 0
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if bS&1 == bR {
		e = K
		goto d
	}
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	e = bT & -8
	goto d
ae:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	q = bV & -8
	goto af
ag:
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	ao = bX & -8
	goto ah
}
func Fn6935(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, G, f, l, H, g, c, h, n, R, o, d, S, I, T int32
	var U, p, q, V, W, X, Y, Z, aa, ab, ac, i, r, ad, j, s int32
	var J, t, u, K, L, v, ae, w, x, af, ag, ah, ai, aj, ak, al int32
	var am, k, y, an, z, A, ao, B, C, N, O, P, ap, Q, D, E int32
	var aq, ar int64
	F = 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = l0 + F
	if e == G {
		g = F
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		g = 1
		goto g
	}
	if 134217727 < uint32(f) {
		goto k
	}
	l = 1
	H = f << 4
	g = f<<(uint(l)%32) | base.B2i32(7 < uint32(l<<(uint(0-base.I32_clz(H-l))%32)-H))
g:
	c = g << 3
	m.StepsLeft = b - 1
	h = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if e != G {
		goto l
	}
	if h != 0 {
		j = h
		s = e
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 != 0 {
		goto m
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+73)) = uint8(R)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	E = 1
	goto a
l:
	if h == 0 {
		goto n
	}
	z = h
	A = e
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		goto p
	}
	B = A
	C = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(C))) = ar
	N = 8
	O = B + N
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(O) < uint32(P+ap<<3) {
		B = O
		C = C + N
		goto q
	}
	Q = P
r:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	D = z
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		D = j
		goto b
	}
	t = s
	u = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(u))) = aq
	K = 8
	L = t + K
	if uint32(L) < uint32(s+J<<3) {
		t = L
		u = u + K
		goto s
	}
	D = j
	goto b
m:
	p = 0
	q = n & -2
	V = *(*int32)(unsafe.Add(a, uint32(q)+112))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+968))
	if Z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, V+832)
	a = m.M
	b = m.StepsLeft
	switch p {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 == 0 {
		U = 1
		*(*uint8)(unsafe.Add(a, uint32(o)+74)) = uint8(U)
		m.StepsLeft = b
		return 0
	}
	d = o & -2
	if d != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return 0
w:
	S = *(*int32)(unsafe.Add(a, uint32(d)+160))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = S + I
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = T - I
	goto x
y:
	if r == 0 {
		E = p
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = r
	s = ad
	goto h
i:
	goto y
c:
	r = 0
	goto i
d:
	if i != 0 {
		r = i
		goto i
	}
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, q)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	m.StepsLeft = b - 1
	ac = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	i = ac
	goto d
v:
	m.StepsLeft = b - 1
	ab = Fn1064(m, p, c)
	a = m.M
	b = m.StepsLeft
	i = ab
	goto d
u:
	m.StepsLeft = b - 1
	aa = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto d
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 == 0 {
		goto z
	}
	w = 0
	x = v & -2
	af = *(*int32)(unsafe.Add(a, uint32(x)+112))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+968))
	if aj != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, af+832)
	a = m.M
	b = m.StepsLeft
	switch w {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(ae)
	m.StepsLeft = b
	return 0
D:
	if y == 0 {
		E = w
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y
	A = an
	goto o
j:
	goto D
e:
	y = 0
	goto j
f:
	if k != 0 {
		y = k
		goto j
	}
	if x == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, x)
	a = m.M
	b = m.StepsLeft
	goto e
A:
	m.StepsLeft = b - 1
	am = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	k = am
	goto f
C:
	m.StepsLeft = b - 1
	al = Fn1064(m, w, c)
	a = m.M
	b = m.StepsLeft
	k = al
	goto f
B:
	m.StepsLeft = b - 1
	ak = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	k = ak
	goto f
p:
	Q = A
	goto r
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, o, p, ay, az, E, aA, F, aB, aC, aD, G, H, d, aE int32
	var aF, q, aG, aH, aI, aJ, r, aK, aL, I, J, aM, aN, aO, K, L int32
	var N, aP, aQ, aR, aS, aT, O, aU, aV, s, aW, t, e, i, u, P int32
	var Q, aX, R, S, T, j, f, U, V, W, aY, aZ, X, Y, a0, v int32
	var a1, a2, Z, a3, w, a4, a5, a6, k, x, y, aa, ab, a7, ac, ad int32
	var ae, l, g, af, ag, ah, a8, a9, ai, aj, ba, z, bb, bc, ak, bd int32
	var A, al int32
	var am, an, ao, be, B, ap, aq, ar, bf, as, at, au, bg, bh, C, bi int64
	var n, av, aw, bj, bk, ax, D int64
	h = m.G0
	b = h + -64
	m.G0 = b
	if l4&8 != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	if s == 25358736 {
		goto l
	}
	if s == 25454128 {
		goto m
	}
	if s != 25454104 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x&1 != 0 {
		goto o
	}
	ax = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if base.I32_wrap_i64(ax)&1 != 0 {
		goto a
	}
	D = int64(uint64(ax)>>5)&134217727 | -541165879296
f:
	*(*int64)(unsafe.Add(a, uint32(l5))) = D
a:
	al = 1
p:
	m.G0 = b - -64
	m.StepsLeft = c
	return al
k:
	o = int32(uint32(l4) >> 8)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	E = int32(uint32(az)>>6) & 31
	if uint32(o) < uint32(E) {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	F = aA + (o-E)<<3
r:
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(aB))))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if am == 0 {
		goto s
	}
	an = am | -498216206336
t:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h + -28
	ao = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	H = h + -56
	d = h + -48
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(aE-16))) = be
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aF-8))) = B
	if B&-4294967296 != -498216206336 {
		goto d
	}
	q = base.I32_wrap_i64(B)
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+6)))
	if aJ&2 == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(H)))
	if ap&-4294967296 != -498216206336 {
		goto b
	}
	r = base.I32_wrap_i64(ap)
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(I != 25515568)&base.B2i32(I != 25515592) != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(r+16)))
	if aq&96 != 0 {
		goto b
	}
	J = base.I32_wrap_i64(aq)
	if J&128|base.B2i32(J&7 == 6) != 0 {
		goto b
	}
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(r+32))))
	if ar == 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar))+8)))
	if aM&14 == 0 {
		goto d
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(q+56)))
	K = *(*int32)(unsafe.Add(a, uint32(aO)+840))
	if K != 0 {
		goto u
	}
	L = q
v:
	*(*int64)(unsafe.Add(a, uint32(aN-8))) = base.I64_extend_i32_u(L) | -498216206336
d:
	m.StepsLeft = c - 1
	N = Fn5155(m, l0, d, 0, 3)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		goto w
	}
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	al = N
	goto p
q:
	F = p + o<<3 + 16
	goto r
s:
	an = -523986010112
	goto t
u:
	L = K
	goto v
w:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int64)(unsafe.Add(a, uint32(aP-16)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bf
	goto x
l:
	aW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	if t < 0 {
		goto y
	}
	as = base.I64_extend_i32_u(t) | -541165879296
z:
	*(*int64)(unsafe.Add(a, uint32(l5))) = as
	goto a
y:
	as = base.I64_reinterpret_f64(base.F64_convert_i32_u(t))
	goto z
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i&1 != 0 {
		goto A
	}
	C = *(*int64)(unsafe.Add(a, uint32(e+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+1004))
	if a6 == i {
		goto B
	}
	if C&8 != 0 {
		goto c
	}
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e+40))))
	n = bi | -498216206336
e:
	*(*int64)(unsafe.Add(a, uint32(l5))) = n
c:
	goto a
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = int32(uint32(i) >> 1)
	at = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if uint32(int32(uint32(base.I32_wrap_i64(at))>>5)) <= uint32(u) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		goto E
	}
F:
	R = P + u<<3
	S = R + 16
	au = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if au&-4294967296 != -506806140928 {
		w = S
		goto g
	}
	T = base.I32_wrap_i64(au)
	if uint32(T) < 15 {
		w = S
		goto g
	}
	if at&16 == 0 {
		goto D
	}
	j = T - 14
	f = *(*int32)(unsafe.Add(a, uint32(e+32)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = 48
	if V&W == W {
		goto G
	}
	X = 1023
	Y = int32(uint32(V)>>11) & X
	if Y != X {
		v = Y
		goto h
	}
	m.StepsLeft = c - 1
	a0 = Fn1125(m, U)
	a = m.M
	c = m.StepsLeft
	v = a0
h:
	if uint32(v) <= uint32(j) {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	Z = int32(uint32(a2)>>6) & 31
	if uint32(j) < uint32(Z) {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = a3 + (j-Z)<<3
g:
	bh = *(*int64)(unsafe.Add(a, uint32(w)))
	n = bh
	goto e
E:
	aX = *(*int32)(unsafe.Add(a, uint32(Q+int32(uint32(i)>>4)&268435452)))
	if int32(uint32(aX)>>(uint(u)%32))&1 != 0 {
		goto c
	}
	goto F
G:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY-12)))
	v = aZ
	goto h
H:
	bg = *(*int64)(unsafe.Add(a, uint32(f+j<<3+16)))
	n = bg
	goto e
B:
	if base.I32_wrap_i64(C)&1 != 0 {
		goto c
	}
	n = int64(uint64(C)>>5)&134217727 | -541165879296
	goto e
I:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = int32(uint32(x) >> 1)
	av = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if uint32(int32(uint32(base.I32_wrap_i64(av))>>5)) <= uint32(y) {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		goto K
	}
L:
	ac = aa + y<<3
	ad = ac + 16
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aw&-4294967296 != -506806140928 {
		A = ad
		goto i
	}
	ae = base.I32_wrap_i64(aw)
	if uint32(ae) < 15 {
		A = ad
		goto i
	}
	if av&16 == 0 {
		goto J
	}
	l = ae - 14
	g = *(*int32)(unsafe.Add(a, uint32(k+32)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = 48
	if ag&ah == ah {
		goto M
	}
	ai = 1023
	aj = int32(uint32(ag)>>11) & ai
	if aj != ai {
		z = aj
		goto j
	}
	m.StepsLeft = c - 1
	ba = Fn1125(m, af)
	a = m.M
	c = m.StepsLeft
	z = ba
j:
	if uint32(z) <= uint32(l) {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ak = int32(uint32(bc)>>6) & 31
	if uint32(l) < uint32(ak) {
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = bd + (l-ak)<<3
i:
	bk = *(*int64)(unsafe.Add(a, uint32(A)))
	D = bk
	goto f
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(x)>>4)&268435452)))
	if int32(uint32(a7)>>(uint(y)%32))&1 != 0 {
		goto a
	}
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8-12)))
	z = a9
	goto j
N:
	bj = *(*int64)(unsafe.Add(a, uint32(g+l<<3+16)))
	D = bj
	goto f
}
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, Q, s, R, t, S, u, v, T, w, U, k, V, l, W int32
	var x, y, z, A, X, Y, Z, B, C, aa, ab, ac, ad, c, g, D int32
	var E, ae, af, h, n, F, o, ag, e, p, G, H, ah, q, ai, I int32
	var aj, r, ak, J, K, al, i, am, an, ao, L, ap, aq, ar, N, O int32
	var as, at, j, au int32
	var f int64
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	R = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = base.B2i32(uint32(R) <= uint32(s))
	if t == 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u != 0 {
		goto j
	}
k:
	k = 1
d:
	if t == 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1304)))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+1304)) = uint8(x)
	y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, y, x)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(z < 2)|base.B2i32(z == 3) == 0 {
		goto n
	}
o:
	*(*uint8)(unsafe.Add(a, uint32(l)+1304)) = uint8(W)
	j = y
a:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = au - 1
	m.G0 = d + 16
	m.StepsLeft = b
	return j
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l4 != 0 {
		goto p
	}
	L = A
q:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	as = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l3, l2, l5)
	a = m.M
	b = m.StepsLeft
	j = as
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(S) < uint32(d) {
		goto e
	}
	goto i
j:
	v = 2
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(T)+568))
	if w == 0 {
		k = v
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+296))
	if U != w {
		k = v
		goto d
	}
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0+92+k<<2)))
	if uint32(V) < uint32(d) {
		goto e
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto o
b:
	j = 0
	goto a
f:
	m.StepsLeft = b - 1
	at = Fn6978(m, l0, l1, l3, l2, l5)
	a = m.M
	b = m.StepsLeft
	j = at
	goto a
p:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if B != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	aa = Fn7006(m, l0, l1, l2, d+15)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto b
	}
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if ac == 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = ao
	goto q
v:
	m.StepsLeft = b - 1
	ab = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, d+15)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto b
	}
	goto t
r:
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C != 0 {
		goto v
	}
	goto s
u:
	ad = m.G0
	c = ad - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = g & 7
	if D == 0 {
		goto w
	}
	E = 1
	if g&E != 0 {
		f = base.I64_extend_i32_u(int32(uint32(g)>>(uint(E)%32))) | -541165879296
		goto c
	}
	if D != 4 {
		f = -523986010112
		goto c
	}
	f = base.I64_extend_i32_u(g&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	if f&-4294967296 == -489626271744 {
		h = base.I32_wrap_i64(f)
		goto x
	}
	m.StepsLeft = b - 1
	af = Fn5996(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	h = af
x:
	n = 0
	if h == n {
		i = n
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F&16 == 0 {
		goto y
	}
	e = h
	p = F
z:
	G = e + 8
	H = p & 64
	if p&1024 != 0 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != 0 {
		goto B
	}
	r = aj
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r + ak<<1
	J = c + 28
	m.StepsLeft = b - 1
	Fn6418(m, J, l0, c+20)
	a = m.M
	b = m.StepsLeft
	K = J
D:
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	i = al
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	m.G0 = c + 32
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	m.StepsLeft = b - 1
	Fn11038(m, l0, 1, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
w:
	f = base.I64_extend_i32_u(g) | -489626271744
	goto c
y:
	m.StepsLeft = b - 1
	o = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		i = n
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	e = o
	p = ag
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != 0 {
		goto E
	}
	q = ah
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q + ai
	I = c + 28
	m.StepsLeft = b - 1
	Fn6424(m, I, l0, c+20)
	a = m.M
	b = m.StepsLeft
	K = I
	goto D
E:
	q = G
	goto F
B:
	r = G
	goto C
}
func Fn7090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, J, g, s, t, h, u, i, n, v, w, o, K, x, y int32
	var z, A, j, p, q, L, B, C, D, E, N, k, O, P, d, e int32
	var F, G, H, I, Q, R, S, T, U, V, r, W, l, X int32
	c = 0
	f = -1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if J == c {
		d = f
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	s = -2
	t = l2 * -1640531527
	if uint32(t) <= 1 {
		goto e
	}
	h = t & s
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	i = int32(uint32(h) >> (uint(u) % 32))
	n = *(*int32)(unsafe.Add(a, uint32(g+i<<2)))
	if n == 0 {
		d = f
		e = c
		goto a
	}
	v = 32 - u
	if g != 0 {
		goto g
	}
	w = 0
h:
	o = g + w<<2
	if h == n&-2 {
		goto i
	}
j:
	x = -1
	y = int32(int64(x<<(uint(v)%32)) ^ int64(x))
	z = y & (i + 1)
	A = *(*int32)(unsafe.Add(a, uint32(g+z<<2)))
	if A == 0 {
		d = f
		e = c
		goto a
	}
	j = z
	p = A
	q = 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == p&-2 {
		goto l
	}
c:
	B = (j + q) & y
	C = *(*int32)(unsafe.Add(a, uint32(g+B<<2)))
	if C != 0 {
		j = B
		p = C
		q = q + 1
		goto k
	}
	d = f
	e = c
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(F) <= uint32(l2) {
		r = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(G) <= uint32(l2) {
		r = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(H) <= uint32(l2) {
		r = H
		goto b
	}
	I = l2 << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(I+Q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(I+S)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+l2))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	m.StepsLeft = b
	return
b:
	W = m.G0
	l = W - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = X
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = s
	goto f
g:
	w = int32(1) << (uint(v) % 32)
	goto h
d:
	if uint32(E) < 2 {
		d = f
		e = c
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if N == 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(o+D<<3)+4))
	if k == -1 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(O) <= uint32(k) {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = k
	e = P + k*28
	goto a
i:
	K = *(*int32)(unsafe.Add(a, uint32(o+i<<3)))
	if K == l2 {
		D = i
		E = n
		goto d
	}
	goto j
l:
	L = *(*int32)(unsafe.Add(a, uint32(o+j<<3)))
	if L == l2 {
		D = j
		E = p
		goto d
	}
	goto c
	goto c
}
func Fn7144(m *base.Module, l0 int32, l1 int32) {
	var ab uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ac, d, c, i, x, ad, y, z, j, ae, A, B, C, D, l int32
	var n, o, p, q, af, r, k, ag, s, t, ah, u, E, ai, aj, ak int32
	var al, F, am, an, ao, G, ap, f, aq, H, ar, g, as, at, I, e int32
	var J, au, K, av, aw, L, ax, ay, N, az, O, aA, aB, aC, P, aD int32
	var Q, aE, R, S, aF, aG, T, aH, aI, U, aJ, aK, aL, aM, v, aN int32
	var aO, V, aP, aQ, W, X, aR, aS, Y, aT, aU, Z, aV, aW, aX, aY int32
	var w, aZ, a0, aa, a1 int32
	_, _, _, _, _ = ag, aN, aP, aZ, a1
	h = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = i & 128
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = i & 15
	if y == h {
		n = h
		o = h
		goto a
	}
	z = m.G1
	j = z + 52
	ae = *(*int32)(unsafe.Add(a, uint32(j)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae != A&1073741823 {
		s = 63
		goto b
	}
	if i&3 != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B - 1
	t = 0
e:
	if t == 0 {
		goto f
	}
	aE = m.G1
	R = 40
	*(*int32)(unsafe.Add(a, uint32(aE+R))) = t
	S = 8530192
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+R)))
	m.StepsLeft = b - 1
	T = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	if aH < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	U = aI
h:
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	aK = *(*int32)(unsafe.Add(a, _consts[47]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aL == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, S)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, S, aM, 1, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, v)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	aO = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	V = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, T, aO, 1, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = aK
	*(*int32)(unsafe.Add(a, _consts[46])) = aJ
	if base.B2i32(U == 0) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = m.G1
	W = 40
	*(*int32)(unsafe.Add(a, uint32(aQ+W))) = I
	X = 8530256
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+W)))
	m.StepsLeft = b - 1
	Y = Fn927(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, _consts[45]))
	if aT < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Z = aU
n:
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	aW = *(*int32)(unsafe.Add(a, _consts[47]))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if aX == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aY = Fn1018(m, X)
	a = m.M
	b = m.StepsLeft
	w = 25925896
	m.StepsLeft = b - 1
	aZ = Fn985(m, X, aY, 1, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, w)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	a0 = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, Y, a0, 1, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = aW
	*(*int32)(unsafe.Add(a, _consts[46])) = aV
	if base.B2i32(Z == 0) == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = s
	goto e
a:
	p = c + 4
s:
	ab++
	if ab&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	af = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(q), base.Ui32(n)))
	if q != af {
		goto s
	}
	r = 0
	if base.B2i32(y == r)|base.B2i32(x == r) == r {
		goto t
	}
u:
	k = 0
	if base.B2i32(ad == k)&base.B2i32(k <= q) != 0 {
		s = k
		goto b
	}
	ag = base.AtomicNotify(m, p, int32(0), int32(1))
	s = k
	goto b
c:
	if x != 0 {
		goto v
	}
w:
	C = A << 1 & (i << 29) >> 31 & 2147483647
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	if l == z+124 {
		n = C
		o = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = D
	n = C
	o = j
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = c + 16
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
	goto u
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ah != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	switch ao {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = Fn1044(m, at)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J == au {
		goto B
	}
	L = J
C:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ax+L<<2))) = l0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay + 1
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 1
	m.StepsLeft = b - 1
	aD = Fn11036(m, aC+20, P, P)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if Q != 0 {
		goto D
	}
E:
	m.G0 = d + 16
	m.StepsLeft = b
	return
x:
	u = 0
	E = h
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+u)))
	ak = *(*int32)(unsafe.Add(a, _consts[50]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+324))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, aj)
	a = m.M
	b = m.StepsLeft
	F = E + 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(F) < uint32(am) {
		u = u + 4
		E = F
		goto F
	}
	goto y
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = az + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aA != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
z:
	H = l0 + 24
	ar = m.G0
	g = ar - 1888
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+1864)) = H
	m.StepsLeft = b - 1
	Fn2613(m, g+1868, H)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(as+164))) = g + 1856
	*(*int64)(unsafe.Add(a, uint32(g)+1856)) = 0
	m.StepsLeft = b - 1
	Fn4353(m, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	G = l0 + 24
	ap = m.G0
	f = ap - 1888
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+1864)) = G
	m.StepsLeft = b - 1
	Fn2613(m, f+1868, G)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq+164))) = f + 1856
	*(*int64)(unsafe.Add(a, uint32(f)+1856)) = 0
	m.StepsLeft = b - 1
	Fn4353(m, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	K = 3
	m.StepsLeft = b - 1
	av = Fn11080(m, e, 1, 4, 2, K, K, 268435455)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = aw
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto E
g:
	U = 0
	goto h
j:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto k
m:
	Z = 0
	goto n
p:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn7205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Q, f, x, y, z, l, A, n, B, i, o, p, q, C, R int32
	var D, E, r, F, s, G, H, t, I, u, J, S, v, K, w, L int32
	var d, c, e, T, U, V, W, X, Y, Z, aa, ab, N, ac, ad, O int32
	var P, ae, af, j, ag, g, h int32
	_ = ag
	k = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Q == k {
		g = k
		h = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	y = 32 - x
	if f != 0 {
		goto c
	}
	z = 0
d:
	l = f + z<<2
	A = -2
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = n * -1640531527
	if uint32(B) <= 1 {
		goto e
	}
	i = B & A
f:
	o = int32(uint32(i) >> (uint(x) % 32))
	p = l + o<<3
	q = f + o<<2
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C == 0 {
		d = p
		c = q
		goto b
	}
	if i == C&-2 {
		goto g
	}
h:
	D = -1
	E = int32(int64(D<<(uint(y)%32)) ^ int64(D))
	r = E & (o + 1)
	F = l + r<<3
	s = f + r<<2
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G == 0 {
		d = F
		c = s
		goto b
	}
	H = r
	t = F
	I = s
	u = 2
	J = G
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == J&-2 {
		goto j
	}
k:
	v = (H + u) & E
	K = l + v<<3
	w = f + v<<2
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L != 0 {
		H = v
		t = K
		I = w
		u = u + 1
		J = L
		goto i
	}
	d = K
	c = w
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if e == 0 {
		g = d
		h = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(T) < 2 {
		g = d
		h = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(V)
	if U == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, d+4, 8487296)
	a = m.M
	b = m.StepsLeft
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aa)
	if Z != 0 {
		g = d
		h = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = 1
	P = ad - O
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = P
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if af != 0 {
		goto o
	}
	j = 0
p:
	if base.B2i32(uint32(j) < 5)|base.B2i32(uint32(int32(uint32(j)>>2)) < uint32(P)) == 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return
c:
	z = int32(1) << (uint(y) % 32)
	goto d
e:
	i = A
	goto f
g:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R == n {
		d = p
		c = q
		goto b
	}
	goto h
j:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S == n {
		d = t
		c = I
		goto b
	}
	goto k
l:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(W)
	g = d
	h = c
	goto a
m:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = ac + N
	goto n
o:
	j = O << (uint(32-ae) % 32)
	goto p
q:
	m.StepsLeft = b - 1
	ag = Fn7206(m, l1+16, int32(uint32(j)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var L uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, s, d, O, t, P, Q, u, R, S, v, h, T, U, V, W int32
	var X, w, Y, Z, x, aa, ab, y, ac, j, ad, k, z, ae, A, B int32
	var C, e, D, af, ag, ah, l, ai, E, aj, ak, al, am, an, ao, ap int32
	var aq, c, f, F, n, g, G, ar, as, H, o, p, q, I, at, au int32
	var av, aw, ax, ay, J, r, az, aA, i int32
	var K int64
	N = m.G0
	s = 16
	d = N - s
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(O+s)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(u == 25489032)|base.B2i32(u == 25489056) == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(t+16)))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 25489056 {
		i = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if uint32(v) <= uint32(W) {
		i = h
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 16
	Y = *(*int32)(unsafe.Add(a, uint32(X+w)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+w)))
	m.StepsLeft = b - 1
	x = Fn11203(m, l0, Z, v, 8637760, 25489032)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	if x == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 16
	ac = *(*int32)(unsafe.Add(a, uint32(ab+y)))
	j = *(*int32)(unsafe.Add(a, uint32(ac+y)))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	if ad != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
h:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = R
	goto b
c:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	i = r
	goto b
i:
	r = 0
	goto c
j:
	J = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 480, J, 1)
	a = m.M
	b = m.StepsLeft
	r = J
	goto c
f:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	z = k + 1
	if z == 0 {
		goto j
	}
	ae = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(j)+4)), base.Ui32(k), base.Ui32(z)))
	if ae != k {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = B + 16
	K = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(K) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(K)
	D = e & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if ah == 0 {
		goto a
	}
	l = e & -1048576
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l|int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ai)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aj == 1 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, ao, e, aq)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(A) | -498216206336
	c = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if c != 0 {
		goto m
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = ay
	goto c
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if al != an {
		goto a
	}
	goto l
m:
	f = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+188))
	n = B | f
	if F != n {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(f) < uint32(g) {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+196))
	H = as + g
	if uint32(H) < uint32(f) {
		goto d
	}
	o = 1
	p = H
p:
	if uint32(f) < uint32(g) {
		goto q
	}
	q = g
r:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q
	if uint32(o) < uint32(p) {
		goto s
	}
	I = o
t:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = I - q
u:
	goto n
d:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if at != 1 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if au != 0 {
		goto e
	}
	if F != 0 {
		goto v
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = n
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aw) < uint32(ax) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
e:
	goto u
o:
	G = 1
	if uint32(G) < uint32(g) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o = G
	p = ar + g
	goto p
q:
	q = f
	goto r
s:
	I = p
	goto t
w:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	av = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto w
	}
	goto g
	goto g
}
func Fn7343(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, u, v, e, i, P, w, x, y, z, j, k, A, Q int32
	var R, B, C, D, l, E, F, G, n, f, g, H, S, o, I, J int32
	var K, p, q, L, T, U, N, V, r, s, t, O int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 4 {
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u == 0 {
		goto b
	}
	v = 4
	e = v
	i = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(i))) = P
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	w = 4
	x = e + w
	if uint32(x) < uint32(u<<2+v) {
		e = x
		i = i + w
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = z
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k == 0 {
		goto c
	}
	A = 1
	Q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(k))), base.Ui32(A)))
	if Q != A {
		goto c
	}
	m.StepsLeft = a - 1
	R = Fn7364(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, R)
	b = m.M
	a = m.StepsLeft
c:
	B = j + 4
	if uint32(B) < uint32(z+y<<2) {
		j = B
		goto i
	}
b:
	C = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	m.StepsLeft = a
	return C
d:
	m.StepsLeft = a
	return O
a:
	m.StepsLeft = a - 1
	Fn1062(m, r)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	O = 1
	goto d
j:
	l = 1
	E = 0
	F = 3
	G = d << (uint(F) % 32)
	n = d<<(uint(l)%32) | base.B2i32(uint32(F) < uint32(l<<(uint(E-base.I32_clz(G-l))%32)-G))
	m.StepsLeft = a - 1
	f = Fn1061(m, n<<2)
	b = m.M
	a = m.StepsLeft
	if f == E {
		O = 0
		goto d
	}
	g = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = g + c
	S = *(*int32)(unsafe.Add(b, uint32(H)))
	*(*int32)(unsafe.Add(b, uint32(g+f))) = S
	*(*int32)(unsafe.Add(b, uint32(H))) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	J = o + I<<2
	K = g + 4
	if uint32(c+K) < uint32(J) {
		g = K
		goto k
	}
	if I == 0 {
		goto l
	}
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q == 0 {
		goto e
	}
	L = 1
	T = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(q))), base.Ui32(L)))
	if T != L {
		goto e
	}
	m.StepsLeft = a - 1
	U = Fn7364(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, U)
	b = m.M
	a = m.StepsLeft
e:
	N = p + 4
	if uint32(N) < uint32(J) {
		p = N
		goto m
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = V
	s = f
	t = n
	goto a
n:
	m.StepsLeft = a - 1
	D = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		r = c
		s = D
		t = 1
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto n
	}
	if uint32(d) < 268435456 {
		goto j
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
l:
	r = o
	s = f
	t = n
	goto a
}
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, d, v, w, x, i, y, z, A, e, B, C, D, E, F int32
	var f, G, j, k, l, n, H, I, J, K, o, p, L, q, N, r int32
	var s, O, g, P, Q, t, R, S, h, T, U, V int32
	var W, X int64
	_, _, _ = z, C, T
	u = m.G0
	b = u - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d != 0 {
		goto c
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	k = l2 + 16
	l = b + 40
	if W != -506806140923 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(k+l1<<3)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	m.StepsLeft = c - 1
	I = Fn6852(m, l0, b+12, 49, l)
	a = m.M
	c = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	o = 0
	if I == o {
		t = o
		goto e
	}
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	L = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	m.StepsLeft = c - 1
	q = Fn6851(m, l0, 25524920, l, b+4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	if q == p {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	r = 8637704
h:
	if uint32(l1) <= 1 {
		goto i
	}
	s = l2 + 24
j:
	m.StepsLeft = c - 1
	O = Fn7442(m, l0, b+28, r, s)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		g = 0
		goto b
	}
	X = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = X | -498216206336
	g = 1
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	t = g
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h != 0 {
		goto k
	}
l:
	m.G0 = b + 48
	m.StepsLeft = c
	return t
c:
	v = 8455620
	w = 8453647
	x = b + 44
	i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(y) <= uint32(i) {
		goto m
	}
n:
	z = 4
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = A + i*40
	B = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(v))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(w))
	C = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(x))
	D = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(D))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(B))
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	F = E + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(F))
	goto d
m:
	m.StepsLeft = c - 1
	Fn5250(m, d)
	a = m.M
	c = m.StepsLeft
	goto n
f:
	g = 0
	goto b
g:
	r = k
	goto h
i:
	s = 8637704
	goto j
k:
	T = 8
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	V = U - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(V))
	goto l
}
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, d, aj, z, A, B, C, D, ak, E, al, F, am, c, an, ao int32
	var ap, k, G, aq, H, ar, p, as, at, au, av, l, aw, ax, ay, n int32
	var I, az, aA, J, aB, aC, h, aD, aE, K, aF, f, aG, aH, aI, aJ int32
	var L, N, aK, O, P, q, g, aL, aM, r, aN, aO, aP, Q, R, aQ int32
	var s, aR, aS, aT, S, o, aU, T, t, U, u, V, v, W, aV, X int32
	var Y, Z, aa, e, aW, i, aX, aY, aZ, a0, a1, a2, a3, ab, a4, a5 int32
	var a6, a7, a8, w, a9, ba, j, bb, ac int32
	var ad, x, ae, af, y, ag, ah, bc int64
	_, _, _, _, _, _ = aG, aH, aI, aU, a4, a9
	ai = m.G0
	d = ai - 112
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = aj + 16
	ad = *(*int64)(unsafe.Add(a, uint32(z+l2<<3)))
	if ad&-4294967296 != -523986010112 {
		goto g
	}
h:
	x = *(*int64)(unsafe.Add(a, uint32(z)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = 0
	B = 0
	base.MemoryFill(m, d+12, B, int32(73))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = 25769803777
	ae = x & -4294967296
	if ae == -523986010112 {
		goto i
	}
	C = base.I32_wrap_i64(x)
j:
	D = 8
	if int32(uint32(C)>>(uint(l2<<2-D)%32))&14 == D {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 3
	if l2 == 8 {
		goto m
	}
n:
	F = 0
	am = m.G0
	c = am - 128
	m.G0 = c
	m.StepsLeft = b - 1
	an = Fn7478(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto o
	}
	h = F
p:
	m.G0 = c + 128
	if h == 0 {
		ac = F
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aD+l2<<3+16))) = base.I64_extend_i32_u(h)
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = aE & -1048576
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	if aF != 0 {
		j = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(K)+32))
	aG = 48
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	aI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(int32(972))))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(aJ) < uint32(L) {
		j = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+968))
	if aK != 0 {
		j = h
		goto a
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	P = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if P == -1 {
		goto r
	}
	q = P
s:
	if uint32(O) < uint32(q) {
		j = h
		goto a
	}
	g = N + 832
	aL = 5
	aM = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if aO != 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(Q)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(O) | base.I64_extend_i32_u(q)<<32
	if aP == R {
		goto t
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(a6)
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if a7 != 99 {
		goto c
	}
u:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(aL))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	a9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(w)+1260)), base.Ui32(int32(2))))
	ba = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+1276)), uint32(ba))
	m.StepsLeft = b - 1
	Fn7353(m, w)
	a = m.M
	b = m.StepsLeft
c:
	j = h
a:
	m.StepsLeft = b - 1
	bb = Fn7477(m, l0, j, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	ac = bb
q:
	m.G0 = d + 112
	m.StepsLeft = b
	return ac
g:
	A = base.I32_wrap_i64(ad)
	if A != 0 {
		j = A
		goto a
	}
	goto h
i:
	C = 572662306
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(ak)
	goto l
m:
	af = 38654705664
	if ae == -523986010112 {
		y = af
		goto d
	}
	E = base.I32_wrap_i64(int64(uint64(x)>>42)) & 15
	if E == 0 {
		y = af
		goto d
	}
	y = base.I64_extend_i32_u(E-1) & 255 * 4294967297
d:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 3
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = y
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(ao+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0 + 24
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ap
	k = 0
	if ag&-4294967296 != -523986010112 {
		goto v
	}
	G = k
w:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = G
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 28
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 | 1
	H = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524884
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(ar+24)))
	if ah&-4294967296 != -523986010112 {
		goto x
	}
	p = 0
y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+316))
	if p != au {
		goto z
	}
A:
	m.StepsLeft = b - 1
	l = Fn7574(m, l0, c+124, c+36)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto B
	}
	I = k
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524904
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if H != J {
		goto D
	}
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	h = I
	goto p
v:
	G = base.I32_wrap_i64(ag)
	goto w
x:
	p = base.I32_wrap_i64(ah)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	av = 30062
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	m.StepsLeft = b - 1
	aw = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bc
	m.StepsLeft = b - 1
	Fn2209(m, c+16, c, d+12)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	switch ax {
	case 0:
		goto F
	default:
	case 2:
		goto G
	case 4:
		goto H
	case 6:
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	I = n
	goto C
F:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = ay
	goto b
I:
	m.StepsLeft = b - 1
	Fn6732(m, l0)
	a = m.M
	b = m.StepsLeft
	n = k
	goto b
H:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	b = m.StepsLeft
	n = k
	goto b
G:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	n = k
	goto b
D:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto E
r:
	q = L
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	if s != r {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+968))
	if aS&-2 == 2 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+112))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+3668)) = uint8(S)
	o = *(*int32)(unsafe.Add(a, uint32(s)+112))
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+4020)), base.Ui32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+944))
	if T == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)+940))
	U = T << 2
	u = U - 4
	V = 28
	if u&V != V {
		goto J
	}
	aa = t
K:
	if uint32(u) < 28 {
		goto f
	}
	e = aa
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+2316)) = uint8(i)
	aX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(aX)+2316)) = uint8(i)
	aY = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+2316)) = uint8(i)
	aZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2316)) = uint8(i)
	a0 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(a0)+2316)) = uint8(i)
	a1 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+2316)) = uint8(i)
	a2 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(a2)+2316)) = uint8(i)
	a3 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(a3)+2316)) = uint8(i)
	ab = e + 32
	if ab != t+U {
		e = ab
		goto L
	}
f:
	a4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+4020)), base.Ui32(int32(1))))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if a5 == 99 {
		goto u
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
J:
	v = t
	W = 0 - (int32(uint32(u)>>2)+1)&7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+2316)) = uint8(X)
	Y = v + 4
	Z = W + X
	if Z != 0 {
		v = Y
		W = Z
		goto M
	}
	aa = Y
	goto K
}
func Fn7690(m *base.Module, l0 int32) int64 {
	c := m.M
	var b, a int32
	var e, d, f, g, h, i, j, k, l int64
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if uint32(b) <= 99 {
		goto c
	}
	if uint32(b) <= 999 {
		goto d
	}
	if uint32(b) <= 2499 {
		goto e
	}
	if b == 2500 {
		goto f
	}
	if b == 5000 {
		goto g
	}
b:
	a = 25531806
a:
	e = int64(*(*int8)(unsafe.Add(c, uint32(l0)+4)))
	d = 16
	f = int64(*(*int8)(unsafe.Add(c, uint32(l0)+3)))
	g = int64(*(*int8)(unsafe.Add(c, uint32(l0)+2)))
	h = int64(*(*int8)(unsafe.Add(c, uint32(l0)+5)))
	i = int64(*(*int8)(unsafe.Add(c, uint32(l0)+6)))
	j = int64(*(*uint32)(unsafe.Add(c, uint32(l0)+8)))
	k = int64(*(*uint32)(unsafe.Add(c, uint32(l0)+12)))
	l = int64(*(*int8)(unsafe.Add(c, uint32(l0)+16)))
	return e<<(uint(d)%64) + 65536 | (f<<9 + 512 | (base.I64_extend_i32_s((a-25531776)>>1) | (g<<4 - d))) | h<<23 | i<<28 | j<<33 | k<<37 | l<<39
g:
	a = 25531804
	goto a
f:
	a = 25531802
	goto a
h:
	a = 25531798
	goto a
i:
	a = 25531794
	goto a
j:
	a = 25531790
	goto a
k:
	a = 25531788
	goto a
l:
	a = 25531786
	goto a
m:
	a = 25531784
	goto a
n:
	a = 25531782
	goto a
o:
	a = 25531780
	goto a
p:
	a = 25531778
	goto a
c:
	switch b - 1 {
	case 0:
		a = 25531776
		goto a
	case 1:
		goto p
	default:
		goto b
	case 4:
		goto o
	case 9:
		goto n
	case 19:
		goto m
	case 24:
		goto l
	case 49:
		goto k
	}
d:
	if uint32(b) <= 249 {
		goto q
	}
	if b == 250 {
		goto i
	}
	if b != 500 {
		goto b
	}
	a = 25531796
	goto a
q:
	if b == 100 {
		goto j
	}
	if b != 200 {
		goto b
	}
	a = 25531792
	goto a
e:
	if b == 1000 {
		goto h
	}
	if b != 2000 {
		goto b
	}
	a = 25531800
	goto a
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, t, K, u, c, L, N, O, e, v, f, w, k, x int32
	var l, y, n, P, g, z, q, Q, o, r, A, B, C, R, S, D int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, E, i, ad, ae, F, af int32
	var ag, j, ah, G, ai, aj, s int32
	var H, p int64
	var h float64
	I = m.G0
	d = I - 48
	m.G0 = d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch J {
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return s
a:
	L = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[51])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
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
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = base.I32_rem_s(t, int32(100))
	if K != 0 {
		goto u
	}
	u = 15
v:
	if u&t != 0 {
		goto w
	}
	H = -541165878930
x:
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
	s = 1
	goto b
u:
	u = 3
	goto v
w:
	H = -541165878931
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = k >> 31
	if 300001 <= uint32(k^x-x) {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, aa, ab, f)
	a = m.M
	b = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ac == 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ad = Fn357(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(ad) | -541165879296
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = 1
	af = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(F)))
	if af == F {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	j = 1
c:
	if f == 0 {
		s = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 1
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(G)))
	if ai == G {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	s = j
	goto b
G:
	w = 4
	m.StepsLeft = b - 1
	Fn193(m, w, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == v {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto y
z:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	l = 0
	y = 16
	n = d + y
	h = base.F64_convert_i32_s(k)
	P = m.G0
	g = P - y
	m.G0 = g
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == l)|base.F64_ne(h, base.F64_trunc(h))) == l {
		goto H
	}
	U = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if U&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	V = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[33])) = 6
	*(*int64)(unsafe.Add(a, _consts[34])) = 94489280506
	W = 101
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(W)
	*(*int32)(unsafe.Add(a, _consts[36])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[37])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[38])) = 9
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, h, g+4)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(X+Y))) = uint8(Z)
I:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	j = l
	goto c
H:
	z = d + 47
	q = base.I32_trunc_sat_f64_s(h)
	if 0 <= q {
		goto J
	}
	Q = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Q)
	o = 0 - q
	r = d + 17
K:
	A = z - r
	if A <= 9 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	S = Fn622(m, r, o)
	a = m.M
	b = m.StepsLeft
	D = S
N:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(T)
	goto I
J:
	o = q
	r = n
	goto K
L:
	B = 1
	C = int32(uint32((32-base.I32_clz(o|B))*1233) >> 12)
	R = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[41])))
	if A < C-base.B2i32(uint32(o) < uint32(R))+B {
		D = z
		goto N
	}
	goto M
A:
	E = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, E, 1)
	a = m.M
	b = m.StepsLeft
	j = E
	goto c
B:
	j = 0
	goto c
C:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn349(m, ag)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn349(m, aj)
	a = m.M
	b = m.StepsLeft
	goto F
}
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var P, b, Q, c, R, S, n, o, p, T, q, r, s, t, U, u int32
	var v, h, V, w, x, y, z, A, i, W, B, X, C, D, Y, E int32
	var F, e, j, k, G, H, f, I, J, l, K, Z, g, L, N, aa int64
	var O int64
	P = m.G0
	b = P - 16
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = base.I32_rem_s(c, int32(100))
	if S != 0 {
		goto b
	}
	n = 15
c:
	if n&c != 0 {
		goto d
	}
	o = 25534708
e:
	p = 4
	T = *(*int32)(unsafe.Add(a, uint32(R<<2+o-p)))
	q = c - 1601
	r = 400
	s = base.I32_div_s(q, r)
	t = c - 1901
	U = base.I32_div_s(t, int32(-100))
	u = c - 1969
	v = base.I32_div_s(u, p)
	h = 31
	V = base.I32_rem_s(t, int32(100))
	F = base.I64_extend_i32_s(Q + (c*365 + T + s + U + v) + (q-s*r)>>(uint(h)%32) + int32(uint32(V)>>(uint(h)%32)) + (u-v<<2)>>(uint(h)%32) - 719051)
	e = F + l2
	j = 86400000
	k = 0
	G = e & 4294967295
	H = j * G
	f = 32
	I = G * k
	J = int64(uint64(e) >> (uint(f) % 64))
	l = I + j*J
	K = H + l<<(uint(f)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(H))) + (k*J + (base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(I)))<<(uint(f)%64) | int64(uint64(l)>>(uint(f)%64)))) + (e*k + e>>63*j)
	if base.B2i32(l2 < 0)^base.B2i32(e < F) != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if Z != g>>63 {
		goto a
	}
	L = 1000
	N = base.I64_div_s(g, L)
	if uint64(N+(g-N*L)>>63+8640000086400) < 17280000172800 {
		goto f
	}
a:
	w = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 753, w, 1)
	a = m.M
	d = m.StepsLeft
	E = w
g:
	m.G0 = b + 16
	m.StepsLeft = d
	return E
b:
	n = 3
	goto c
d:
	o = 25534656
	goto e
f:
	aa = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	x = 3
	y = base.I32_wrap_i64(aa)<<2 | x
	z = 146097
	A = base.I32_div_u_s(y, z)
	O = base.I64_extend_i32_u(y-A*z|x) * 2939745
	i = base.I32_wrap_i64(O)
	W = base.B2i32(3598247879 < uint32(i))
	*(*int32)(unsafe.Add(a, uint32(l3))) = A*100 + base.I32_wrap_i64(int64(uint64(O)>>32)) + W - 1468000
	B = 1
	X = base.I32_div_u_s(i, int32(11758980))
	C = X*2141 + 132377
	if 3598247879 < uint32(i) {
		goto h
	}
	D = B
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = int32(uint32(C)>>16) + D
	Y = base.I32_div_u_s(C&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + 1
	E = B
	goto g
h:
	D = -11
	goto i
}
func Fn8062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, x, b, y, z, j, k, h, f, A, B, l, C, i, D, E int32
	var n, F, G, H, o, p, I, q, J, r, K, L, s, N, O, t int32
	var u, P, Q, R, v, w, S, T, d, U, V, W, X, Y, g, Z int32
	e = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	j = b + 8
	k = b + 28
	h = -32
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	if 97 <= uint32(f) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	l = f << 3
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = C + 72
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(D+56)))
	n = *(*int32)(unsafe.Add(a, uint32(l+E)))
	if n == 0 {
		goto d
	}
	p = n
e:
	I = *(*int32)(unsafe.Add(a, uint32(B+f<<2+2144)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(p) | -498216206336
	q = 0
	m.StepsLeft = c - 1
	J = Fn6838(m, l0, l1, k, j, q)
	a = m.M
	c = m.StepsLeft
	if J == q {
		d = e
		goto a
	}
	r = h + 4
	if r != 0 {
		h = r
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(s)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N+56)))
	t = *(*int32)(unsafe.Add(a, uint32(O)+760))
	if t == 0 {
		goto f
	}
	w = t
g:
	S = *(*int32)(unsafe.Add(a, uint32(L)+1296))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(w) | -498216206336
	m.StepsLeft = c - 1
	T = Fn6838(m, l0, l1, k, j, 0)
	a = m.M
	c = m.StepsLeft
	d = T
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	m.G0 = b + 32
	m.StepsLeft = c
	return d
c:
	Y = m.G0
	g = Y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.StepsLeft = c - 1
	Z = Fn10873(m, 8584077, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = c - 1
	F = Fn6632(m, l0, i, f, 1)
	a = m.M
	c = m.StepsLeft
	if F == 0 {
		d = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	o = *(*int32)(unsafe.Add(a, uint32(H+l)))
	if o == 0 {
		d = e
		goto a
	}
	p = o
	goto e
f:
	u = s + 72
	m.StepsLeft = c - 1
	P = Fn6632(m, l0, u, 95, 1)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	v = *(*int32)(unsafe.Add(a, uint32(R)+760))
	if v == 0 {
		d = e
		goto a
	}
	w = v
	goto g
}
func Fn8090(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, g, q, r, d, c int64
	var s, b, t, k, h, l, u, n, v, w, o, p, x, i, y, z int32
	var A, B, C, D, j, E, F, G, H, I, J, K, L, N int32
	f = 0
	s = m.G0
	b = s - 96
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 8
	h = *(*int32)(unsafe.Add(a, uint32(t-k)))
	g = *(*int64)(unsafe.Add(a, uint32(h+24)))
	q = *(*int64)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25524824
	l = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	r = *(*int64)(unsafe.Add(a, uint32(h+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	n = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + k | n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25538884
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 72 | n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != 0 {
		o = v
	} else {
		o = 8637704
	}
	m.StepsLeft = e - 1
	p = Fn8065(m, l0, o, 8637704, b+24)
	a = m.M
	e = m.StepsLeft
	if p != 0 {
		d = -515396075520
		x = *(*int32)(unsafe.Add(a, uint32(b)+24))
		i = base.I32_wrap_i64(q)
		if x != i>>12 {
			c = d
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if y != int32(uint32(i)>>8)&15 {
				c = d
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(b)+32))
				if z != i&255 {
					c = d
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(b)+36))
					if A != base.I32_wrap_i64(int64(uint64(g)>>42))&31 {
						c = d
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+40))
						if B != base.I32_wrap_i64(int64(uint64(g)>>36))&63 {
							c = d
						} else {
							C = *(*int32)(unsafe.Add(a, uint32(b)+44))
							if C != base.I32_wrap_i64(int64(uint64(g)>>30))&63 {
								c = d
							} else {
								D = *(*int32)(unsafe.Add(a, uint32(b)+48))
								j = base.I32_wrap_i64(g)
								if D != int32(uint32(j)>>20)&1023 {
									c = d
								} else {
									E = *(*int32)(unsafe.Add(a, uint32(b)+52))
									if E != int32(uint32(j)>>10)&1023 {
										c = d
									} else {
										F = *(*int32)(unsafe.Add(a, uint32(b)+56))
										if F != j&1023 {
											c = d
										} else {
											G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
											H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
											c = base.I64_extend_i32_u(base.B2i32(G == H)) | -515396075520
										}
									}
								}
							}
						}
					}
				}
			}
		}
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(I-16))) = c
	} else {
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	m.G0 = b + 96
	m.StepsLeft = e
	return p
}
func Fn8253(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, c, ad, aX, l, D, o, aY, ae, aZ, af, P, ag, ah, e, ai int32
	var a0, f, E, p, q, Q, a1, R, a2, v, a3, S, aj, a4, a5, a6 int32
	var ak, al, am, an, T, ao, ap, a7, a8, aq, ar, a9, as, ba, w, x int32
	var F, bb, bc, at, U, d, au, j, r, y, V, G, bd, z, av, W int32
	var be, k, A, aw, H, ax, ay, az, B, X, I, aA, aB, Y, aC, s int32
	var aD, t, bf, Z, J, K, aE, L, aa, aF, aG, aH, aI, n, u, aJ int32
	var bg, aK, aL, C, bh, bi, bj, bk, aM, N, ab, O, aN, aO, g, aP int32
	var aQ, aR, bl, aS, aT, aU, bm, bn, h, aV, i, bo, ac int64
	aW = m.G0
	c = aW - 208
	m.G0 = c
	m.StepsLeft = b - 1
	Fn8277(m, c+24, l1, 0)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ad != 0 {
		goto q
	}
	base.MemoryCopy(m, c+124, c+24, int32(84))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l + 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(o) < uint32(D) {
		w = o
		x = l
		F = D
		goto e
	}
	if uint32(o) <= uint32(l) {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = aY + l<<1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if aZ != 91 {
		w = o
		x = l
		F = D
		goto e
	}
	af = o
	P = ae + 2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = af - 1
	if ag != l {
		goto t
	}
u:
	e = c + 24
	ai = 0
	a0 = m.G0
	f = a0 - 16
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = E + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) <= uint32(q) {
		goto v
	}
w:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(e))) = aR
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3345779523584
f:
	m.G0 = f + 16
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ar != 0 {
		goto x
	}
	bm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bn
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = a9
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = ba
	x = as
	F = as + 1
e:
	if uint32(w) < uint32(F) {
		ac = aQ
		goto i
	}
	if uint32(w) <= uint32(x) {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+x<<1))))
	if bc != 91 {
		ac = aQ
		goto i
	}
	at = c + 24
	U = 0
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(au+1) <= uint32(d) {
		goto z
	}
	aV = h
A:
	g = 0
	i = aV
a:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(at))) = i
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aP != 0 {
		goto B
	}
	bo = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ac = bo
i:
	base.MemoryCopy(m, l0, c+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = ac
g:
	m.G0 = c + 208
	m.StepsLeft = b
	return
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ad
	goto g
B:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aP
	goto g
x:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ar
	goto g
t:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if ah == 61 {
		w = o
		x = l
		F = D
		goto e
	}
	if ah != 93 {
		af = ag
		P = P + 2
		goto s
	}
	goto u
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	R = E + 2
	if uint32(q) < uint32(R) {
		v = p
		goto j
	}
	if uint32(q) <= uint32(p) {
		goto d
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+p<<1))))
	if a2 != 33 {
		v = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	v = R
j:
	if uint32(q) < uint32(v+1) {
		goto k
	}
	if uint32(q) <= uint32(v) {
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+v<<1))))
	switch a3 - 43 {
	case 0:
		S = f
		goto l
	default:
	case 2:
		goto D
	}
	S = f + 2
l:
	if S-f == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn8251(m, f, l1)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aj != 0 {
		aq = aj
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = a4
	am = a5
	aS = 0
	an = a6
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = T + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ao) <= uint32(ap) {
		goto F
	}
G:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(e))) = aT
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3350074490880
	goto f
v:
	if uint32(q) <= uint32(E) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+E<<1))))
	if a1 == 91 {
		goto C
	}
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(e))) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	goto f
k:
	m.StepsLeft = b - 1
	Fn8252(m, f, l1)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak != 0 {
		aq = ak
		goto m
	}
	bl = *(*int64)(unsafe.Add(a, uint32(f)))
	al = ai
	am = ai
	aS = bl
	an = 0
	goto E
D:
	S = f + 1
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	goto f
F:
	if uint32(ap) <= uint32(T) {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7+T<<1))))
	if a8 == 93 {
		goto H
	}
	goto G
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = au
	y = U
	V = U
	G = U
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(d) {
		goto J
	}
	goto b
K:
	aV = base.I64_extend_i32_u(aO) | base.I64_extend_i32_u(aN)<<32
	goto A
n:
	goto K
h:
	if uint32(n+2) <= uint32(d) {
		r = u
		y = N
		V = ab
		G = O
		goto I
	}
	aN = N
	aO = O
	goto n
L:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(j+r<<1))))
	if bd != 91 {
		aN = y
		aO = G
		goto n
	}
	if uint32(d) <= uint32(r) {
		goto M
	}
	z = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	av = 0
	W = r + 2
	if uint32(d) < uint32(W) {
		k = z
		A = av
		goto o
	}
	if uint32(d) <= uint32(z) {
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(j+z<<1))))
	if be != 33 {
		k = z
		A = av
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	k = W
	A = 1
o:
	aw = 790
	H = k + 1
	if uint32(d) < uint32(H) {
		g = aw
		i = h
		goto a
	}
	if uint32(d) <= uint32(k) {
		goto b
	}
	ax = k << 1
	ay = j + ax
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(az != 95)&base.B2i32(25 < uint32((az-97)&65535)) != 0 {
		g = aw
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	if uint32(d) < uint32(k+2) {
		s = H
		goto p
	}
	B = H
	X = ax + (j + 2)
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(B) {
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	aA = 65535
	aB = 0
	if base.B2i32(base.B2i32(uint32((I-97)&aA) < 26)|base.B2i32(uint32((I-48)&aA) < 10)|base.B2i32(I == 95) == aB)&base.B2i32(I != 45) == aB {
		goto O
	}
	s = B
p:
	aD = 794
	t = s + 1
	if uint32(d) < uint32(t) {
		g = aD
		i = h
		goto a
	}
	if uint32(d) <= uint32(s) {
		goto b
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(j+s<<1))))
	if bf != 61 {
		g = aD
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	Z = 791
	if uint32(d) <= uint32(t) {
		g = Z
		i = h
		goto a
	}
	J = s - k
	K = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = d - K
	L = 0
	aa = j + K<<1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aG = 65535
	if base.B2i32(10 <= uint32((aF-48)&aG))&base.B2i32(25 < uint32((aF&-33-65)&aG)) != 0 {
		goto R
	}
	aH = L + 1
	if aE != aH {
		L = aH
		aa = aa + 2
		goto Q
	}
	aI = aE
	n = d
S:
	if aI == 0 {
		g = Z
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	u = n + 1
	if uint32(d) < uint32(u) {
		goto T
	}
	if uint32(d) <= uint32(n) {
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(j+n<<1))))
	if aJ != 45 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	if uint32(u) < uint32(d) {
		K = u
		goto P
	}
	g = Z
	i = h
	goto a
M:
	g = 792
	i = h
	goto a
O:
	Y = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	aC = 2
	if uint32(B+aC) <= uint32(d) {
		B = Y
		X = X + aC
		goto N
	}
	s = Y
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	bg = base.B2i32(J == -1)
	aK = d - k
	if base.B2i32(bg == 0)&base.B2i32(uint32(aK) < uint32(J)) != 0 {
		goto L
	}
	if J == -1 {
		goto W
	}
	aL = J
X:
	if aL != 4 {
		goto c
	}
	if j != 0 {
		goto Y
	}
	C = 2
Z:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bh != 117 {
		goto c
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	if bi != 45 {
		goto c
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if bj != 99 {
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(C)+6)))
	if bk != 97 {
		goto c
	}
	if y == 0 {
		goto aa
	}
	aM = 0
	if (A|V)&1 == aM {
		N = y
		ab = aM
		O = G
		goto h
	}
ab:
	g = 795
	i = h
	goto a
R:
	aI = L
	n = K + L
	goto S
T:
	g = 793
	i = h
	goto a
U:
	if aJ == 93 {
		goto V
	}
	g = 793
	i = h
	goto a
c:
	if A == 0 {
		N = y
		ab = V
		O = G
		goto h
	}
	goto ab
W:
	aL = aK
	goto X
Y:
	C = ay
	goto Z
aa:
	N = n - t
	ab = A
	O = t
	goto h
}
func Fn8258(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c, ab, aR, n, w, o, ac, aS, F, ad, e, ae, aT, f, G int32
	var p, q, Q, aU, R, aV, x, aW, S, af, aX, aY, aZ, ag, ah, ai int32
	var aj, T, ak, al, a0, a1, am, an, a2, ao, a3, y, z, H, a4, a5 int32
	var ap, U, d, aq, j, r, A, V, I, a6, B, ar, W, a7, k, C int32
	var as, J, at, au, s, K, av, aw, X, t, ax, u, a8, Y, L, N int32
	var ay, D, az, aA, aB, aC, l, v, aD, a9, aE, aF, E, ba, bb, bc int32
	var bd, aG, O, Z, P, aH, aI, g, aJ int32
	var aK, aL, be, aM, aN, aO, bf, bg, h, aP, i, bh, aa int64
	aQ = m.G0
	c = aQ - 208
	m.G0 = c
	m.StepsLeft = b - 1
	Fn8274(m, c+24, l1, 0)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ab != 0 {
		goto q
	}
	base.MemoryCopy(m, c+124, c+24, int32(84))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aK = *(*int64)(unsafe.Add(a, uint32(c)+108))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(o) < uint32(w) {
		y = n
		z = o
		H = w
		goto e
	}
	if uint32(o) <= uint32(n) {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ac+n))))
	if aS != 91 {
		y = n
		z = o
		H = w
		goto e
	}
	F = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != o {
		goto t
	}
u:
	e = c + 24
	ae = 0
	aT = m.G0
	f = aT - 16
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = G + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) <= uint32(q) {
		goto v
	}
w:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(e))) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3345779523584
f:
	m.G0 = f + 16
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if an != 0 {
		goto x
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bg
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = a2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ao
	z = a3
	H = ao + 1
e:
	if uint32(z) < uint32(H) {
		aa = aK
		goto i
	}
	if uint32(z) <= uint32(y) {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+y))))
	if a5 != 91 {
		aa = aK
		goto i
	}
	ap = c + 24
	U = 0
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aq+1) <= uint32(d) {
		goto z
	}
	aP = h
A:
	g = 0
	i = aP
a:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ap))) = i
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aJ != 0 {
		goto B
	}
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aa = bh
i:
	base.MemoryCopy(m, l0, c+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = aa
g:
	m.G0 = c + 208
	m.StepsLeft = b
	return
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ab
	goto g
B:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aJ
	goto g
x:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = an
	goto g
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F+ac))))
	if ad == 61 {
		y = n
		z = o
		H = w
		goto e
	}
	if ad != 93 {
		F = F + 1
		goto s
	}
	goto u
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	R = G + 2
	if uint32(q) < uint32(R) {
		x = p
		goto j
	}
	if uint32(q) <= uint32(p) {
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+Q))))
	if aV != 33 {
		x = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	x = R
j:
	if uint32(q) < uint32(x+1) {
		goto k
	}
	if uint32(q) <= uint32(x) {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x+Q))))
	switch aW - 43 {
	case 0:
		S = f
		goto l
	default:
	case 2:
		goto D
	}
	S = f + 2
l:
	if S-f == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn8249(m, f, l1)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af != 0 {
		am = af
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = aX
	ai = aY
	aM = 0
	aj = aZ
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = T + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ak) <= uint32(al) {
		goto F
	}
G:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(e))) = aN
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3350074490880
	goto f
v:
	if uint32(q) <= uint32(G) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q+G))))
	if aU == 91 {
		goto C
	}
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(e))) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	goto f
k:
	m.StepsLeft = b - 1
	Fn8250(m, f, l1)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ag != 0 {
		am = ag
		goto m
	}
	be = *(*int64)(unsafe.Add(a, uint32(f)))
	ah = ae
	ai = ae
	aM = be
	aj = 0
	goto E
D:
	S = f + 1
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	goto f
F:
	if uint32(al) <= uint32(T) {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+T))))
	if a1 == 93 {
		goto H
	}
	goto G
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = aq
	A = U
	V = U
	I = U
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(d) {
		goto J
	}
	goto b
K:
	aP = base.I64_extend_i32_u(aI) | base.I64_extend_i32_u(aH)<<32
	goto A
n:
	goto K
h:
	if uint32(l+2) <= uint32(d) {
		r = v
		A = O
		V = Z
		I = P
		goto I
	}
	aH = O
	aI = P
	goto n
L:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	if a6 != 91 {
		aH = A
		aI = I
		goto n
	}
	if uint32(d) <= uint32(r) {
		goto M
	}
	B = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	ar = 0
	W = r + 2
	if uint32(d) < uint32(W) {
		k = B
		C = ar
		goto o
	}
	if uint32(d) <= uint32(B) {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(B+j))))
	if a7 != 33 {
		k = B
		C = ar
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	k = W
	C = 1
o:
	as = 790
	J = k + 1
	if uint32(d) < uint32(J) {
		g = as
		i = h
		goto a
	}
	if uint32(d) <= uint32(k) {
		goto b
	}
	at = k + j
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.B2i32(au != 95)&base.B2i32(25 < uint32((au-97)&255)) != 0 {
		g = as
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	if uint32(d) < uint32(k+2) {
		t = J
		goto p
	}
	s = J
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(s) {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	av = 255
	aw = 0
	if base.B2i32(base.B2i32(uint32((K-97)&av) < 26)|base.B2i32(uint32((K-48)&av) < 10)|base.B2i32(K == 95) == aw)&base.B2i32(K != 45) == aw {
		goto O
	}
	t = s
p:
	ax = 794
	u = t + 1
	if uint32(d) < uint32(u) {
		g = ax
		i = h
		goto a
	}
	if uint32(d) <= uint32(t) {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t+j))))
	if a8 != 61 {
		g = ax
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	Y = 791
	if uint32(d) <= uint32(u) {
		g = Y
		i = h
		goto a
	}
	L = t - k
	N = u
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = d - N
	D = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(D+(N+j)))))
	aA = 255
	if base.B2i32(10 <= uint32((az-48)&aA))&base.B2i32(25 < uint32((az&-33-65)&aA)) != 0 {
		goto R
	}
	aB = D + 1
	if ay != aB {
		D = aB
		goto Q
	}
	aC = ay
	l = d
S:
	if aC == 0 {
		g = Y
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	v = l + 1
	if uint32(d) < uint32(v) {
		goto T
	}
	if uint32(d) <= uint32(l) {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+j))))
	if aD != 45 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	if uint32(v) < uint32(d) {
		N = v
		goto P
	}
	g = Y
	i = h
	goto a
M:
	g = 792
	i = h
	goto a
O:
	X = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	if uint32(s+2) <= uint32(d) {
		s = X
		goto N
	}
	t = X
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	a9 = base.B2i32(L == -1)
	aE = d - k
	if base.B2i32(a9 == 0)&base.B2i32(uint32(aE) < uint32(L)) != 0 {
		goto L
	}
	if L == -1 {
		goto W
	}
	aF = L
X:
	if aF != 4 {
		goto c
	}
	if j != 0 {
		goto Y
	}
	E = 1
Z:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ba != 117 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if bb != 45 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bc != 99 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if bd != 97 {
		goto c
	}
	if A == 0 {
		goto aa
	}
	aG = 0
	if (C|V)&1 == aG {
		O = A
		Z = aG
		P = I
		goto h
	}
ab:
	g = 795
	i = h
	goto a
R:
	aC = D
	l = N + D
	goto S
T:
	g = 793
	i = h
	goto a
U:
	if aD == 93 {
		goto V
	}
	g = 793
	i = h
	goto a
c:
	if C == 0 {
		O = A
		Z = V
		P = I
		goto h
	}
	goto ab
W:
	aF = aE
	goto X
Y:
	E = at
	goto Z
aa:
	O = l - u
	Z = C
	P = u
	goto h
}
func Fn8369(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, ai, b, aj, g, ak, al, c, l, x, n, y, j, o, am, p int32
	var z, q, A, B, C, D, E, F, G, H, r, an, ao, I, J, ap int32
	var K, aq, s, ar, t, as, at int32
	var k, au, av, aw, L, ax, N, O, P, u, Q, R, h, v, S, T int64
	var U, w, e, V, f, W, X, Y, Z, aa, ab, ac, ad, ay, ae, az int64
	var aA, aB, aC, aD, aE, af, ag int64
	var aF, ah float64
	i = 0
	k = 0
	ai = m.G0
	b = ai - 128
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(aj-8)))
	au = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	aF = *(*float64)(unsafe.Add(a, uint32(g+16)))
	av = *(*int64)(unsafe.Add(a, uint32(g+32)))
	aw = *(*int64)(unsafe.Add(a, uint32(g+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	L = base.I64_trunc_sat_f64_s(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	m.StepsLeft = d - 1
	al = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	d = m.StepsLeft
	if al == i {
		t = i
		goto a
	}
	c = b + 8
	l = b + 112
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	O = 1000000000
	P = base.I64_div_s(N, O)
	u = N - P*O
	x = base.I32_wrap_i64(u)
	if u < 0 {
		goto c
	}
	n = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j = y + n
	if base.B2i32(n < 0) == base.B2i32(j < y) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	m.G0 = b + 128
	m.StepsLeft = d
	return t
f:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	aq = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	m.StepsLeft = d - 1
	s = Fn6851(m, l0, 25540560, 8637760, l)
	a = m.M
	d = m.StepsLeft
	if s == K {
		t = i
		goto a
	}
	az = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	aC = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	aD = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	aE = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	af = az | (aA<<36 | aB<<42 | aC<<30 | aD<<20 | aE<<10)
	ah = base.F64_reinterpret_i64(af)
	if base.F64_ne(ah, ah) != 0 {
		goto g
	}
	ag = af
h:
	*(*int64)(unsafe.Add(a, uint32(s+16))) = ag
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ar-16))) = base.I64_extend_i32_u(s) | -498216206336
	t = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = x + 1000000000
	goto d
e:
	Q = u>>63 + P
	R = *(*int64)(unsafe.Add(a, uint32(l)))
	h = R + Q
	o = base.B2i32(Q < 0) ^ base.B2i32(h < R)
	if 1000000000 <= j {
		goto i
	}
	if o != 0 {
		goto b
	}
	U = h
	p = j
j:
	z = 1000000
	q = base.I32_div_s(p, z)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	A = p - q*z
	B = 1000
	C = base.I32_div_s(A, B)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A - C*B
	w = 1000
	e = base.I64_extend_i32_s(q) + U*w
	V = base.I64_div_s(e, w)
	f = 63
	W = 60
	X = base.I64_rem_s((e-V*w)>>(uint(f)%64)+V, W)
	D = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(X>>(uint(f)%64))&D + base.I32_wrap_i64(X)
	Y = 60000
	Z = base.I64_div_s(e, Y)
	aa = base.I64_rem_s((e-Z*Y)>>(uint(f)%64)+Z, W)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(aa>>(uint(f)%64))&D + base.I32_wrap_i64(aa)
	ab = 3600000
	ac = base.I64_div_s(e, ab)
	ad = base.I64_rem_s((e-ac*ab)>>(uint(f)%64)+ac, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ad>>(uint(f)%64))&24 + base.I32_wrap_i64(ad)
	ay = base.I64_div_u_s(e+46387767571200000, int64(86400000))
	E = 3
	F = base.I32_wrap_i64(ay)<<2 | E
	G = 146097
	H = base.I32_div_u_s(F, G)
	ae = base.I64_extend_i32_u(F-H*G|E) * 2939745
	r = base.I32_wrap_i64(ae)
	an = base.B2i32(3598247879 < uint32(r))
	*(*int32)(unsafe.Add(a, uint32(c))) = H*100 + base.I32_wrap_i64(int64(uint64(ae)>>32)) + an - 1468000
	ao = base.I32_div_u_s(r, int32(11758980))
	I = ao*2141 + 132377
	if 3598247879 < uint32(r) {
		goto k
	}
	J = 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(I)>>16) + J
	ap = base.I32_div_u_s(I&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap + 1
	goto f
i:
	v = h + 1
	am = base.B2i32(v < h)
	if o|am != 0 {
		goto b
	}
	if v < h {
		goto m
	}
	S = v
n:
	if o != 0 {
		goto o
	}
	T = S
p:
	U = T
	p = j - 1000000000
	goto j
m:
	S = 0
	goto n
o:
	T = 1
	goto p
k:
	J = -11
	goto l
g:
	ag = 9221120237041090560
	goto h
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, g, f, A, X, h, B, Y, Z, c, C, aa, d, p, i, e int32
	var q, r, s, ab, ac, D, E, t, u, v, ad, ae, F, G, w, x int32
	var H, I, y, j, af, J, K, L, N, O, k, l, P, n, ag, Q int32
	var o, ah, R, z, S, ai, aj, T, U, V, ak int32
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < W {
		goto a
	}
	g = l1
	f = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f < 0 {
		goto m
	}
	if f == 0 {
		goto c
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	h = X
	B = f - 1
n:
	if uint32(h&65535) <= 127 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 26
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l0
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = l2 + Z + 1
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C < aa {
		w = C
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= d {
		w = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = p + 1
	e = c + d
	if base.B2i32(e <= c)|base.B2i32(e <= 0) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto d
	}
	if p < 0 {
		goto e
	}
	if i < d {
		goto q
	}
	r = d
r:
	if r < e {
		goto s
	}
	s = e
t:
	if s == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, q, ab, s)
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ac == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
f:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	x = E
g:
	if x == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l2 {
		goto u
	}
	T = I
	U = H
v:
	V = l2 + U
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = V
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(V+T))) = uint8(ak)
	goto a
m:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if A != 0 {
		h = A
		B = f
		goto n
	}
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[55])))
	if int32(uint32(Y)>>(uint(h)%32))&1 != 0 {
		g = g + 2
		f = B
		goto l
	}
	goto p
b:
	x = w
	goto g
d:
	if c <= 0 {
		goto h
	}
	m.StepsLeft = b - 1
	t = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto h
	}
	if p < 0 {
		goto i
	}
	if i < d {
		goto w
	}
	u = d
x:
	if u < c {
		goto y
	}
	v = c
z:
	if v == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, t, ad, v)
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
j:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	x = G
	goto g
q:
	r = i
	goto r
s:
	s = r
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	w = 0
	goto b
w:
	u = i
	goto x
y:
	v = u
	goto z
u:
	y = I + H
	if l2&1 != 0 {
		goto A
	}
	L = l1
	N = y
	O = l2
B:
	if l2 != 1 {
		goto C
	}
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aj
	U = ai
	goto v
A:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(j) <= 127 {
		goto E
	}
F:
	J = 0
G:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(J)
	K = 1
	L = l1 + 2
	N = y + K
	O = l2 - K
	goto B
E:
	af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[55])))
	if int32(uint32(af)>>(uint(j)%32))&1 != 0 {
		J = j
		goto G
	}
	goto F
C:
	k = L
	l = N
	P = O + 2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(n) <= 127 {
		goto I
	}
J:
	Q = 0
K:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Q)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if uint32(o) <= 127 {
		goto L
	}
k:
	R = 0
M:
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(R)
	z = 2
	S = P - z
	if z < S {
		k = k + 4
		l = l + z
		P = S
		goto H
	}
	goto D
I:
	ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[55])))
	if int32(uint32(ag)>>(uint(n)%32))&1 != 0 {
		Q = n
		goto K
	}
	goto J
L:
	ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>3)&8188)+uint32(_consts[55])))
	if int32(uint32(ah)>>(uint(o)%32))&1 != 0 {
		R = o
		goto M
	}
	goto k
	goto k
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, d, w, N, x, y, z, r, O, A, B, c, a9, e, C, ba int32
	var D, bb, E, P, F, G, Q, bc, R, S, T, U, V, W, X, f int32
	var g, Y, bd, Z, be, aa, bf, ab, bg, s, bh, bi, bj, bk, ac, ad int32
	var ae, bl, bm, bn, af, bo, ag, bp, ah, bq, ai, aj, ak, br, n, k int32
	var bs, al, am, an, o, bt, bu, t, ao, bv, bw, bx, ap, u, by, p int32
	var bz, aq, ar, as, at, H, bA, au, v, bB, bC, bD, bE, av, bF, bG int32
	var aw, ax, ay, bH, bI, bJ, az, bK, aA, bL, aB, bM, I, aC, bN, i int32
	var bO, bP, bQ, aD, aE, J, bR, bS, bT, aF, bU, bV, aG, aH, aI, bW int32
	var bX, bY, aJ, bZ, aK, b0, aL, b1, b2, l, b3, aM, b4, h, b5, b6 int32
	var b7, aN, aO, K, b8, b9, aP, aQ, ca, cb, aR, aS, aT, cc, q, aU int32
	var cd, ce, cf, aV, cg, aW, ch, aX, aY, ci, j, cj, ck, cl, aZ, a0 int32
	var L, cm, cn, co, a1, cp, cq, a2, a3, a4, cr, cs, ct, a5, cu, a6 int32
	var cv, a7, cw int32
	_, _, _, _, _, _ = bD, bH, bW, cc, cd, cr
	a8 = m.G0
	d = a8 - 80
	m.G0 = d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if base.B2i32(w == 0)|base.B2i32(w != N) != 0 {
		A = w
		B = N
		goto l
	}
	x = l1 + 1
	y = 8397679
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if r == 0 {
		A = r
		B = z
		goto l
	}
	O = 1
	if r == z {
		x = x + O
		y = y + O
		goto p
	}
	A = r
	B = z
l:
	if A-B == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if bM == 513 {
		goto r
	}
s:
	l = l0 + 44
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if b3 == 768 {
		goto t
	}
	aY = 0
	ci = m.G0
	j = ci - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aY
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch ck {
	case 0:
		L = 8637602
		goto e
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return l3
q:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	c = d + 12
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l2 != 0 {
		goto w
	}
f:
	ai = 0
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aj&17 != 0 {
		p = ai
		goto b
	}
	ak = d + 18
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = base.I32_extend16_s(aj)
	if n < 0 {
		goto x
	}
	k = n >> 5
y:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = n & 2
	if al != 0 {
		goto z
	}
	am = bs
A:
	if k < am {
		goto B
	}
	if k == 2147483647 {
		p = ai
		goto b
	}
m:
	t = 0
	ao = 1
	m.StepsLeft = b - 1
	bv = Fn8754(m, c, k+ao, -1, ao, t, t)
	a = m.M
	b = m.StepsLeft
	if bv == t {
		p = t
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bx&2 != 0 {
		goto C
	}
	ap = bw
D:
	u = ap
n:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(u+k<<1))) = uint16(by)
	p = u
b:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch bz {
	case 0:
		v = 8637602
		goto c
	case 1:
		goto E
	case 2:
		goto F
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
	m.StepsLeft = b - 1
	e = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	C = 0
	m.StepsLeft = b - 1
	ba = Fn8754(m, c, e, e, C, C, C)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ba != 0 {
		goto G
	}
	if D&4 == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = bn - 4
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bo - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = bp - 4
	if ah == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
g:
	bq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
G:
	if 0 < e {
		goto H
	}
	ae = D
I:
	bl = ae&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	bm = ad | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bm)
	goto f
H:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D&2 != 0 {
		goto K
	}
	E = bb
L:
	P = e & 7
	if P == 0 {
		goto M
	}
	F = l2
	G = E
	Q = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bc)
	R = G + 2
	S = 1
	T = F + S
	U = Q - S
	if U != 0 {
		F = T
		G = R
		Q = U
		goto N
	}
	V = T
	W = R
	X = e & -8
O:
	if 8 <= uint32(e) {
		goto P
	}
Q:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(e) {
		goto J
	}
	ae = ad
	goto I
K:
	E = d + 18
	goto L
M:
	V = l2
	W = E
	X = e
	goto O
P:
	f = V
	g = W
	Y = X + 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bd)
	Z = 2
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+Z))) = uint16(be)
	aa = 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f+Z))))
	*(*uint16)(unsafe.Add(a, uint32(g+aa))) = uint16(bf)
	ab = 6
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+ab))) = uint16(bg)
	s = 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f+aa))))
	*(*uint16)(unsafe.Add(a, uint32(g+s))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f+ab))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(bk)
	ac = Y - s
	if s < ac {
		f = f + s
		g = g + 16
		Y = ac
		goto R
	}
	goto Q
x:
	k = br
	goto y
z:
	am = 29
	goto A
B:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al != 0 {
		goto S
	}
	o = an
T:
	if n&8 != 0 {
		goto U
	}
	if n&4 == 0 {
		u = o
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(an-4)))
	if bu != 1 {
		goto m
	}
	u = o
	goto n
S:
	o = ak
	goto T
U:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(o+k<<1))))
	if bt != 0 {
		goto m
	}
	p = o
	goto b
C:
	ap = ak
	goto D
c:
	m.StepsLeft = b - 1
	bB = Fn8566(m, p, v, 1, d+8, d+76)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if 0 < bC {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if av&1 != 0 {
		goto W
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aw = base.I32_extend16_s(av)
	if aw < 0 {
		goto X
	}
	ax = aw >> 5
Y:
	ay = ax
Z:
	m.StepsLeft = b - 1
	bH = Fn8759(m, l3, 0, ay, bB, 0, bE)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bI&4 == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = bJ - 4
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bK - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = bL - 4
	if aB == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	v = l0 + 23
	goto c
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar != 0 {
		v = ar
		goto c
	}
	as = 8637602
	at = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if at != 0 {
		goto ab
	}
	H = as
ac:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bA == 64 {
		goto ad
	}
	au = H
ae:
	v = au
	goto c
ab:
	H = at
	goto ac
ad:
	au = as
	goto ae
V:
	m.StepsLeft = b - 1
	bD = Fn8750(m, l3, c, 0)
	a = m.M
	b = m.StepsLeft
	goto aa
W:
	bF = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(bF)
	ay = 0
	goto Z
X:
	ax = bG
	goto Y
r:
	I = l0 + 44
	aC = 0
	bN = m.G0
	i = bN - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aC
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	switch bP {
	case 0:
		J = 8637602
		goto h
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if b2&1 == 0 {
		goto a
	}
	goto s
h:
	m.StepsLeft = b - 1
	bR = Fn8533(m, bO, J, 8408931, l1, l2, i+8, i+12)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bS <= 0 {
		goto ai
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bX&4 == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aJ = bY - 4
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aL = b0 - 4
	if aL == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
i:
	b1 = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
aj:
	m.G0 = i + 16
	goto ah
af:
	J = l0 + 67
	goto h
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if aD != 0 {
		goto ak
	}
	aE = 8637602
al:
	J = aE
	goto h
ak:
	aE = aD
	goto al
ai:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if aF&1 != 0 {
		goto am
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aG = base.I32_extend16_s(aF)
	if aG < 0 {
		goto an
	}
	aH = aG >> 5
ao:
	aI = aH
ap:
	m.StepsLeft = b - 1
	bW = Fn8759(m, l3, 0, aI, bR, 0, bT)
	a = m.M
	b = m.StepsLeft
	goto aj
am:
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(bU)
	aI = 0
	goto ap
an:
	aH = bV
	goto ao
t:
	aM = 0
	b4 = m.G0
	h = b4 - 80
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aM
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch b6 {
	case 0:
		K = 8637602
		goto j
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	goto a
j:
	m.StepsLeft = b - 1
	b8 = Fn8533(m, b5, K, 8445645, l1, l2, h+72, h+76)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if 0 < b9 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if aP <= 0 {
		goto o
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if aQ&1 != 0 {
		goto at
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aR = base.I32_extend16_s(aQ)
	if aR < 0 {
		goto au
	}
	aS = aR >> 5
av:
	aT = aS
aw:
	m.StepsLeft = b - 1
	cc = Fn8759(m, l3, 0, aT, b8, 0, aP)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = h + 80
	goto as
aq:
	K = l0 + 67
	goto j
ar:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if aN != 0 {
		goto ax
	}
	aO = 8637602
ay:
	K = aO
	goto j
ax:
	aO = aN
	goto ay
o:
	m.StepsLeft = b - 1
	q = Fn8756(m, h+8, l2, -1)
	a = m.M
	b = m.StepsLeft
	aU = 0
	m.StepsLeft = b - 1
	cd = Fn8750(m, l3, q, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ce&4 == aU {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aV = cf - 4
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cg - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aX = ch - 4
	if aX == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto d
at:
	ca = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ca)
	aT = 0
	goto aw
au:
	aS = cb
	goto av
e:
	m.StepsLeft = b - 1
	cm = Fn8533(m, cj, L, 8445645, l1, l2, j+8, j+12)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cn <= 0 {
		goto az
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if cs&4 == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a5 = ct - 4
	cu = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cu - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a7 = cv - 4
	if a7 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
k:
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
aA:
	m.G0 = j + 16
	goto a
u:
	L = l0 + 67
	goto e
v:
	cl = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if aZ != 0 {
		goto aB
	}
	a0 = 8637602
aC:
	L = a0
	goto e
aB:
	a0 = aZ
	goto aC
az:
	co = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if a1&1 != 0 {
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a2 = base.I32_extend16_s(a1)
	if a2 < 0 {
		goto aE
	}
	a3 = a2 >> 5
aF:
	a4 = a3
aG:
	m.StepsLeft = b - 1
	cr = Fn8759(m, l3, 0, a4, cm, 0, co)
	a = m.M
	b = m.StepsLeft
	goto aA
aD:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(cp)
	a4 = 0
	goto aG
aE:
	a3 = cq
	goto aF
}
func Fn8595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, v, j, w, k, e, l, n, h, o, i, H, x int32
	var I, J, p, f, g, y, K, q, z, r, d, A, L, N, s, B int32
	var C, D, t, u, O, P int32
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c+16)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = G & 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = base.I32_rem_s(j^67108864, w)
	e = -1
	l = 0
	n = w
	h = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = v + h*12
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == i {
		goto g
	}
	if 0 <= i {
		f = e
		g = n
		goto a
	}
	if e < 0 {
		goto h
	}
	p = e
i:
	if i == -2147483647 {
		r = p
		goto b
	}
	f = p
	g = n
a:
	if l == 0 {
		goto j
	}
	q = l
k:
	z = base.I32_rem_s(q+h, g)
	if z != k {
		e = f
		l = q
		n = g
		h = z
		goto f
	}
	if 0 <= f {
		r = f
		goto b
	}
	if i != -2147483647 {
		goto l
	}
	r = k
b:
	d = v + r*12
m:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L < A {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = N - 1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D == 0 {
		goto n
	}
	t = 0
	if s == t {
		u = t
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	u = t
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 2147483648
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if P <= O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	Fn8592(m, l1, c+28)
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
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		d = o
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = e
	g = J
	goto a
h:
	p = h
	goto i
j:
	y = 1
	K = base.I32_rem_s(j, g-y)
	q = K + y
	goto k
n:
	u = s
	goto e
}
func Fn8621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, n, I, f, w, x, o, J, g, y, z, p, A, B, q int32
	var r, h, i, C, j, K, k, D, s, l, E, t, u, F, G, L int32
	var v, d, N, O, H int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	H = L
d:
	m.StepsLeft = a
	return H
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = -1
	d = *(*int32)(unsafe.Add(b, uint32(n+v<<3)+4))
	if d == 0 {
		H = 0
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if N != 218 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if O != 39 {
		goto b
	}
	m.StepsLeft = a
	return d
c:
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto e
	}
	n = e + 8
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	f = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = f + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f+I))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f+l1))))
	if o == 0 {
		goto g
	}
	if o == x {
		f = w
		goto f
	}
g:
	if o == x {
		v = 0
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(e+c<<3)))
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = g + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g+J))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g+l1))))
	if p == 0 {
		goto i
	}
	if z == p {
		g = y
		goto h
	}
i:
	A = c - 1
	if z != p {
		goto j
	}
	if 0 < c {
		v = A
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
j:
	if c < 3 {
		goto k
	}
	B = 1
	q = A
	r = B
	h = y - B
	i = w - 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i < h {
		goto m
	}
	C = h
n:
	j = int32(uint32(q+r) >> 1)
	K = *(*int32)(unsafe.Add(b, uint32(n+j<<3)))
	k = C
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = k + 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k+K))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k+l1))))
	if l == 0 {
		goto p
	}
	if s == l {
		k = D
		goto o
	}
p:
	E = D - 1
	if uint32(l) < uint32(s) {
		goto q
	}
	if s == l {
		goto r
	}
	t = q
	u = j + 1
	F = h
	G = E
s:
	if u < t {
		q = t
		r = u
		h = F
		i = G
		goto l
	}
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
m:
	C = i
	goto n
q:
	t = j
	u = r
	F = E
	G = i
	goto s
r:
	v = j
	goto a
b:
	m.StepsLeft = a
	return d + 8
}
func Fn8662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, f, c, ai, s, aj, ak, t, u, v, j, al, w, x, am, aG int32
	var k, d, y, z, A, an, aH, B, C, ao, l, ap, n, aq, D, ar int32
	var as, E, F, G, o, at, H, I, au, e, J, K, L, g, aI, N int32
	var av, aw, O, P, Q, p, ax, R, S, ay, T, az, U, V, W, q int32
	var aA, X, Y, Z, aB, aa, ab, ac, r, aC, ad, ae, aJ, af, aD, ag int32
	var h, i, aE, aF int32
	ah = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return 1
c:
	*(*int32)(unsafe.Add(b, uint32(aF)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aE
	m.StepsLeft = a
	return 1
a:
	if i != 0 {
		aE = h
		aF = i
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return 1
b:
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 0
	m.StepsLeft = a
	return 1
k:
	J = f
	L = ah
	e = J
	K = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	aI = Fn1018(m, g)
	b = m.M
	a = m.StepsLeft
	if aI != 1 {
		goto m
	}
	aJ = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	af = 117 - aJ
n:
	if af < 0 {
		h = e
		i = K
		goto a
	}
	if af == 0 {
		goto o
	}
p:
	aD = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if aD != 0 {
		J = aD
		L = e
		e = J
		K = L
		goto l
	}
	ag = e
	goto b
j:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l2 == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	aG = Fn1018(m, c)
	b = m.M
	a = m.StepsLeft
	if aG != 1 {
		goto k
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	y = f
	A = ah
	d = y
	z = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	aH = Fn1018(m, an)
	b = m.M
	a = m.StepsLeft
	if aH == 1 {
		goto s
	}
	C = k - 117
t:
	if C < 0 {
		h = d
		i = z
		goto a
	}
	if C != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
u:
	l = f
	ap = am
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ap == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if n != 0 {
		goto x
	}
	ag = l
	goto b
q:
	ai = *(*int32)(unsafe.Add(b, uint32(f)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if base.B2i32(s == 0)|base.B2i32(s != aj) != 0 {
		w = s
		x = aj
		goto e
	}
	ak = 1
	t = c + ak
	u = ai + ak
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if j == 0 {
		w = j
		x = v
		goto e
	}
	al = 1
	if j == v {
		t = t + al
		u = u + al
		goto y
	}
	w = j
	x = v
e:
	am = w - x
	if 0 <= am {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return 1
z:
	ag = d
	goto b
d:
	ao = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if ao != 0 {
		y = ao
		A = d
		d = y
		z = A
		goto r
	}
	goto z
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if B == k&255 {
		goto A
	}
	if k == 120 {
		goto d
	}
	if B == 120 {
		h = d
		i = z
		goto a
	}
	C = k - base.I32_extend8_s(B)
	goto t
A:
	m.StepsLeft = a
	return 0
w:
	m.StepsLeft = a
	return 0
x:
	aq = *(*int32)(unsafe.Add(b, uint32(n)))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if base.B2i32(D == 0)|base.B2i32(D != ar) != 0 {
		H = D
		I = ar
		goto f
	}
	as = 1
	E = c + as
	F = aq + as
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if o == 0 {
		H = o
		I = G
		goto f
	}
	at = 1
	if o == G {
		E = E + at
		F = F + at
		goto B
	}
	H = o
	I = G
f:
	au = H - I
	if au < 0 {
		aE = n
		aF = l
		goto c
	}
	l = n
	ap = au
	goto v
o:
	m.StepsLeft = a
	return 0
m:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(N == 0)|base.B2i32(N != av) != 0 {
		R = N
		S = av
		goto g
	}
	aw = 1
	O = c + aw
	P = g + aw
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if p == 0 {
		R = p
		S = Q
		goto g
	}
	ax = 1
	if p == Q {
		O = O + ax
		P = P + ax
		goto C
	}
	R = p
	S = Q
g:
	ay = R - S
	if ay == 0 {
		goto D
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	az = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if base.B2i32(T == 0)|base.B2i32(T != az) != 0 {
		X = T
		Y = az
		goto h
	}
	U = g + 1
	V = 25807595
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if q == 0 {
		X = q
		Y = W
		goto h
	}
	aA = 1
	if q == W {
		U = U + aA
		V = V + aA
		goto E
	}
	X = q
	Y = W
h:
	if X-Y == 0 {
		goto p
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aB = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if base.B2i32(Z == 0)|base.B2i32(Z != aB) != 0 {
		ad = Z
		ae = aB
		goto i
	}
	aa = c + 1
	ab = 25807595
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if r == 0 {
		ad = r
		ae = ac
		goto i
	}
	aC = 1
	if r == ac {
		aa = aa + aC
		ab = ab + aC
		goto F
	}
	ad = r
	ae = ac
i:
	if ad-ae != 0 {
		af = ay
		goto n
	}
	h = e
	i = K
	goto a
D:
	m.StepsLeft = a
	return 0
}
func Fn8664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var i uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, af, c, ag, p, d, ah, ai, aj, q, ak, j, E, al, F, G int32
	var H, f, I, am, J, an, K, L, N, r, s, ao, ap, aq, t, O int32
	var e, ar, as, u, at, k, P, au, Q, R, S, g, T, av, U, aw int32
	var V, W, X, Y, Z, l, aa, ab, h, ac, v, w, n, ax, ay, x int32
	var y, z, az, aA, aB, ad, A, B, aC, aD, aE, ae, C int32
	var D int64
	_, _, _ = aq, aB, aE
	o = 0
	af = *(*int32)(unsafe.Add(b, uint32(l2)))
	if o < af {
		C = o
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = -1
	m.StepsLeft = a - 1
	c = Fn972(m, l1, 8535540)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		C = o
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn982(m, c)
	b = m.M
	a = m.StepsLeft
	p = 0
	m.StepsLeft = a - 1
	Fn981(m, c, p, 2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn982(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn981(m, c, ag, p)
	b = m.M
	a = m.StepsLeft
	ah = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if ah < p {
		goto e
	}
	aj = m.G1
	q = *(*int32)(unsafe.Add(b, uint32(aj+52)+20))
	ak = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if q == ak&-1073741825 {
		goto f
	}
	j = c + 68
	E = 0
	al = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(j))), base.Ui32(E), base.Ui32(q)))
	if al == E {
		goto b
	}
	F = 0
	G = q | 1073741824
	H = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(j))), base.Ui32(F), base.Ui32(G)))
	if H == F {
		goto b
	}
	f = H
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f&1073741824 == 0 {
		goto h
	}
	J = f
i:
	m.StepsLeft = a - 1
	Fn1032(m, j, 0, J)
	b = m.M
	a = m.StepsLeft
j:
	an = 0
	K = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(j))), base.Ui32(an), base.Ui32(G)))
	if K != 0 {
		f = K
		goto g
	}
b:
	L = 1
k:
	N = *(*int32)(unsafe.Add(b, uint32(c)))
	if L == 0 {
		t = N
		goto c
	}
	r = c + 68
l:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	ao = 0
	ap = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(r))), base.Ui32(s), base.Ui32(ao)))
	if s != ap {
		goto l
	}
	if s&1073741824 != 0 {
		goto m
	}
n:
	t = N
c:
	O = 0
	if base.B2i32(int32(uint32(t)>>5)&1 == O)&base.B2i32(21 <= d) == O {
		goto o
	}
	m.StepsLeft = a - 1
	e = Fn1061(m, d)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if ar < 0 {
		goto q
	}
	as = m.G1
	u = *(*int32)(unsafe.Add(b, uint32(as+52)+20))
	at = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if u == at&-1073741825 {
		goto r
	}
	k = c + 68
	P = 0
	au = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(k))), base.Ui32(P), base.Ui32(u)))
	if au == P {
		goto d
	}
	Q = 0
	R = u | 1073741824
	S = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(k))), base.Ui32(Q), base.Ui32(R)))
	if S == Q {
		goto d
	}
	g = S
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g&1073741824 == 0 {
		goto t
	}
	U = g
u:
	m.StepsLeft = a - 1
	Fn1032(m, k, 0, U)
	b = m.M
	a = m.StepsLeft
v:
	aw = 0
	V = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(k))), base.Ui32(aw), base.Ui32(R)))
	if V != 0 {
		g = V
		goto s
	}
d:
	W = 1
w:
	X = W
x:
	Y = base.B2i32(X == 0)
	Z = *(*int32)(unsafe.Add(b, uint32(c)+64))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = Z - 1 | Z
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l == aa {
		goto y
	}
	ab = aa - l
	if uint32(ab) < uint32(d) {
		goto z
	}
	h = d
A:
	if h != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h + l
	ac = e + h
	v = d - h
D:
	if v != 0 {
		goto E
	}
F:
	if Y == 0 {
		goto G
	}
H:
	ae = d
I:
	if ae != d {
		goto J
	}
	m.StepsLeft = a - 1
	Fn964(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	C = 1
a:
	m.StepsLeft = a
	return C
e:
	ai = *(*int32)(unsafe.Add(b, uint32(c)))
	t = ai
	goto c
f:
	L = 0
	goto k
h:
	I = f | 1073741824
	am = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(j))), base.Ui32(f), base.Ui32(I)))
	if f != am {
		goto j
	}
	J = I
	goto i
m:
	aq = base.AtomicNotify(m, r, int32(0), int32(1))
	goto n
o:
	m.StepsLeft = a - 1
	Fn964(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn964(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return 0
q:
	X = 0
	goto x
r:
	W = 0
	goto w
t:
	T = g | 1073741824
	av = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(k))), base.Ui32(g), base.Ui32(T)))
	if g != av {
		goto v
	}
	U = T
	goto u
y:
	ac = e
	v = d
	goto D
z:
	h = ab
	goto A
B:
	base.MemoryCopy(m, e, l, h)
	goto C
E:
	w = ac
	n = v
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = Fn980(m, c)
	b = m.M
	a = m.StepsLeft
	if ax == 0 {
		goto L
	}
M:
	if Y == 0 {
		goto N
	}
O:
	ae = d - n
	goto I
P:
	ad = n - x
	if ad != 0 {
		w = w + x
		n = ad
		goto K
	}
	goto F
L:
	ay = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	x = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, w, n)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto P
	}
	goto M
N:
	y = c + 68
Q:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	az = 0
	aA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(y))), base.Ui32(z), base.Ui32(az)))
	if z != aA {
		goto Q
	}
	if z&1073741824 != 0 {
		goto R
	}
S:
	goto O
R:
	aB = base.AtomicNotify(m, y, int32(0), int32(1))
	goto S
G:
	A = c + 68
T:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	aC = 0
	aD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(A))), base.Ui32(B), base.Ui32(aC)))
	if B != aD {
		goto T
	}
	if B&1073741824 != 0 {
		goto U
	}
V:
	goto H
U:
	aE = base.AtomicNotify(m, A, int32(0), int32(1))
	goto V
J:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn964(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn8770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var I, s, t, c, q, u, i, J, d, f, v, w, j, K, L, x int32
	var n, y, z, A, k, r, B, o, N, O, C, g, h, D, E, l int32
	var P, F, p, G, H, e int32
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	t = base.I32_extend16_s(s)
	if t < 0 {
		goto e
	}
	c = t >> 5
f:
	if l1 < c {
		goto g
	}
	q = c
h:
	u = 0
	if u <= l1 {
		goto i
	}
	i = u
j:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if s&2 != 0 {
		goto k
	}
	d = J
l:
	if 0 < l2 {
		goto m
	}
	A = 0
	if base.B2i32(l2 == A)|base.B2i32(i <= A) != 0 {
		e = i
		goto a
	}
	k = q
	r = 0 - l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	o = k - B
	N = int32(*(*uint16)(unsafe.Add(b, uint32(d+o<<(uint(B)%32)))))
	if N&64512 != 56320 {
		goto o
	}
	if uint32(k) < 2 {
		g = o
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(b, uint32(d-4+k<<1))))
	if O&64512 == 55296 {
		goto p
	}
	C = o
q:
	g = C
b:
	if r < 2 {
		e = g
		goto a
	}
	if 0 < g {
		k = g
		r = r - 1
		goto n
	}
	e = g
a:
	m.StepsLeft = a
	return e
e:
	c = I
	goto f
g:
	q = l1
	goto h
i:
	i = q
	goto j
k:
	d = l0 + 6
	goto l
r:
	h = i
	D = l2 + 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(d+h<<1))))
	if base.B2i32(E == 0)&base.B2i32(c <= h) != 0 {
		e = h
		goto a
	}
	l = h + 1
	if E&64512 != 55296 {
		p = l
		goto c
	}
	if l == c {
		p = l
		goto c
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(d+l<<1))))
	if P&64512 == 56320 {
		goto t
	}
	F = l
u:
	p = F
c:
	G = 1
	H = D - G
	if G < H {
		h = p
		D = H
		goto s
	}
	e = p
	goto a
m:
	if c < 0 {
		goto r
	}
	f = i
	v = l2 + 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= f {
		e = f
		goto a
	}
	w = 1
	j = f + w
	K = int32(*(*uint16)(unsafe.Add(b, uint32(d+f<<(uint(w)%32)))))
	if K&64512 != 55296 {
		n = j
		goto d
	}
	if j == c {
		n = j
		goto d
	}
	L = int32(*(*uint16)(unsafe.Add(b, uint32(d+j<<1))))
	if L&64512 == 56320 {
		goto w
	}
	x = j
x:
	n = x
d:
	y = 1
	z = v - y
	if y < z {
		f = n
		v = z
		goto v
	}
	e = n
	goto a
w:
	x = f + 2
	goto x
o:
	g = o
	goto b
p:
	C = k - 2
	goto q
t:
	F = h + 2
	goto u
}
func Fn8895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, C, h, s, D, t, f, c, n, E, o, F, u, v, G, i int32
	var H, I, w, J, g, x, K, d, L, N, O, k, P, Q, p, R int32
	var y, S, T, U, z, V, q, A, W, B, e, l, X, j int32
	var Y int64
	r = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if D == r {
		j = l1
		goto b
	}
	t = int32(uint32(l1) >> 28)
	if base.B2i32(t == 2)|base.B2i32(l1 < -1610612736)|base.B2i32(l1&-536870912 == 1073741824) == 0 {
		goto e
	}
	f = l1
	c = s
	n = t
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(E == 0)|base.B2i32(f == -1) != 0 {
		j = f
		goto b
	}
	o = n & 14
	F = base.B2i32(n == 2)
	if n == 2 {
		goto c
	}
	switch o - 4 {
	case 0, 4:
		goto c
	default:
		j = f
	}
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return j
e:
	j = -1
	goto b
g:
	j = l
	goto b
c:
	u = 47
	m.StepsLeft = b - 1
	v = Fn1014(m, c, u)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if G == u {
		goto h
	}
	i = 0
i:
	if i != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	I = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	w = I + c
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	if base.B2i32(o == 4)|F != 0 {
		goto l
	}
	g = -1
	if o != 8 {
		l = g
		goto d
	}
	x = h + 12
	K = m.G0
	d = K - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, d, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn1007(m, d, 10, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto m
	}
n:
	m.G0 = d + 128
	k = base.I32_wrap_i64(Y)
	if k < 0 {
		e = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q != 0 {
		e = g
		goto a
	}
	p = f & 268435455
	switch int32(uint32(f)>>28) - 8 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		e = g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	l = e
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != 0 {
		f = l
		c = X
		n = int32(uint32(l) >> 28)
		goto f
	}
	goto g
h:
	i = v
	goto i
j:
	if c != i {
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
		w = i + 1
		goto k
	}
	j = -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	m.StepsLeft = b - 1
	J = Fn8891(m, l0, f, h+8, l3)
	a = m.M
	b = m.StepsLeft
	l = J
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)+104))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(x))) = L + (c + (N - O))
	goto n
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = U + p<<1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(V) <= uint32(k) {
		e = g
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(z+k<<1)+2)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A <= q {
		goto q
	}
	B = q
r:
	e = B | 1610612736
	goto a
o:
	if p == 0 {
		e = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = R + p<<2
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S <= k {
		e = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(y+k<<2)+4))
	e = T
	goto a
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = W + (q - A)
	goto r
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, ac, n, t, u, v, ad, d, j, ae, e, o, af, p, ag int32
	var q, w, r, s, x, ah, y, z, A, B, C, D, E, f, g, F int32
	var ai, G, aj, H, ak, I, al, k, am, an, ao, ap, J, K, L, aq int32
	var ar, as, N, at, O, au, P, av, aw, l, h, ax, Q, R, S, ay int32
	var az, T, aA, U, aB, V, aC, W, aD, i, aE, aF, aG, aH, X, aI int32
	var Y, aJ, Z, aa int32
	_, _, _ = ad, ay, aF
	ab = m.G0
	c = ab - 160
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto e
	}
f:
	m.G0 = c + 160
	m.StepsLeft = b
	return
e:
	n = -72
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 4194338
	t = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	u = c + 88
	v = 25861446
	m.StepsLeft = b - 1
	ad = Fn8749(m, u, v, 0, 9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	d = c + 24
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if j != 0 {
		goto h
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if l < 0 {
		goto i
	}
	h = l >> 5
j:
	if h != 0 {
		goto k
	}
	T = l
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if T&4 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aB - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	W = aC - 4
	if W == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	i = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l0
	m.StepsLeft = b - 1
	Fn8594(m, c+24, aD, c+16, c+12, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if aG&4 == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	X = aH - 4
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aI - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = aJ - 4
	if Z == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
c:
	aa = n + 4
	if aa != 0 {
		n = aa
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	e = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	o = 0
	m.StepsLeft = b - 1
	af = Fn8754(m, d, e, e, o, o, o)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if af != 0 {
		goto o
	}
	if p&4 == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = as - 4
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = au - 4
	if P == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
d:
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto a
o:
	if 0 < e {
		goto p
	}
	L = p
q:
	aq = L&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aq)
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ar = K | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ar)
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p&2 != 0 {
		goto s
	}
	q = ag
t:
	w = e & 7
	if w == 0 {
		goto u
	}
	r = j
	s = q
	x = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ah)
	y = s + 2
	z = 1
	A = r + z
	B = x - z
	if B != 0 {
		r = A
		s = y
		x = B
		goto v
	}
	C = A
	D = y
	E = e & -8
w:
	if 8 <= uint32(e) {
		goto x
	}
y:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(e) {
		goto r
	}
	L = K
	goto q
s:
	q = c + 30
	goto t
u:
	C = j
	D = q
	E = e
	goto w
x:
	f = C
	g = D
	F = E + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ai)
	G = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+G))) = uint16(aj)
	H = 4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+G))))
	*(*uint16)(unsafe.Add(a, uint32(g+H))) = uint16(ak)
	I = 6
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+I))) = uint16(al)
	k = 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(ap)
	J = F - k
	if k < J {
		f = f + k
		g = g + 16
		F = J
		goto z
	}
	goto y
i:
	h = aw
	goto j
k:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l&2 != 0 {
		goto A
	}
	Q = ax
B:
	R = 0
	if R < h {
		goto C
	}
	S = R
D:
	m.StepsLeft = b - 1
	ay = Fn8749(m, u, Q, h>>31&h, S)
	a = m.M
	b = m.StepsLeft
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	T = az
	goto l
A:
	Q = c + 30
	goto B
C:
	S = h
	goto D
m:
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	m.StepsLeft = b - 1
	aF = Fn8750(m, i, c+88, 0)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, d, k, z, T, f, A, U, V, c, t, u, B, v, w int32
	var l, C, x, W, X, n, Y, D, E, F, G, Z, H, aa, ab, o int32
	var p, q, h, ac, ad, ae, af, ag, ah, ai, I, aj, ak, al, am, an int32
	var J, ao, i, ap, r, aq, e, ar, K, as, g, L, s, at, N, O int32
	var au, P, j int32
	var Q, R float64
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < S {
		j = y
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 5111
	*(*int32)(unsafe.Add(a, _consts[60])) = 1363
	m.StepsLeft = b - 1
	f = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
j:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	m.StepsLeft = b
	return E
a:
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b - 1
	G = Fn8593(m, F, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Z {
		goto k
	}
	if G != 0 {
		j = G
		goto a
	}
	H = l1 - 1
	if l1 <= H {
		goto l
	}
	m.StepsLeft = b - 1
	aa = Fn9140(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn9140(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = 0
	p = 1
	m.StepsLeft = b - 1
	q = Fn9135(m, d, base.F64_convert_i32_s(aa+p), p, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn9135(m, d, base.F64_convert_i32_s(q+25), p, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn9135(m, d, base.F64_convert_i32_s(ab+p), o, l2)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < ad {
		j = o
		goto a
	}
	Q = base.F64_div(base.F64_convert_i32_s(ac-q), float64(29.530588853))
	if base.F64_ge(Q, float64(0)) != 0 {
		goto m
	}
	R = float64(-0.5)
n:
	if base.I32_trunc_sat_f64_s(base.F64_add(Q, R)) != 12 {
		i = h
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae <= 0 {
		goto o
	}
	I = 0
p:
	if I == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	ao = Fn9135(m, d, base.F64_convert_i32_s(h+25), 1, l2)
	a = m.M
	b = m.StepsLeft
	i = ao
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ap {
		j = o
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = m.G0
	e = aq - 32
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if K != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 5111
	*(*int32)(unsafe.Add(a, _consts[60])) = 1363
	m.StepsLeft = b - 1
	g = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
d:
	m.G0 = e + 32
	O = 0
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au <= O {
		goto v
	}
	P = O
w:
	j = P
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	F = T
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	A = 0
	U = 3
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V <= A {
		goto x
	}
y:
	n = 0
e:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y <= 0 {
		F = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D != 0 {
		goto z
	}
A:
	if f != 25542640 {
		goto B
	}
C:
	goto j
x:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	u = t * 12
	if u == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		goto F
	}
	w = v
G:
	l = w
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 0
	C = l + 12
	if uint32(C) < uint32(u+w) {
		l = C
		goto H
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(t), float32(0.5)))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < X {
		goto f
	}
	n = c
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	n = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto f
E:
	B = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	w = B
	goto G
z:
	m.StepsLeft = b - 1
	Fn8591(m, D)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto C
k:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 0
m:
	R = float64(0.5)
	goto n
o:
	m.StepsLeft = b - 1
	af = Fn9145(m, d, q, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn9135(m, d, base.F64_convert_i32_s(q+25), 1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn9145(m, d, ag, l2)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = base.B2i32(af == ah) & base.B2i32(ai <= 0)
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj <= 0 {
		goto I
	}
	J = 0
J:
	if J == 0 {
		i = h
		goto c
	}
	goto r
I:
	m.StepsLeft = b - 1
	ak = Fn9145(m, d, h, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn9135(m, d, base.F64_convert_i32_s(h+25), 1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn9145(m, d, al, l2)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = base.B2i32(ak == am) & base.B2i32(an <= 0)
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	m.StepsLeft = b - 1
	Fn8594(m, e+28, N, e+16, e+12, 0, l2)
	a = m.M
	b = m.StepsLeft
	goto d
s:
	as = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = as
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25866080
	L = 0
	m.StepsLeft = b - 1
	s = Fn8588(m, 5112, 4746, L, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at <= L {
		N = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 25866080
	if s != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto u
K:
	m.StepsLeft = b - 1
	Fn8591(m, s)
	a = m.M
	b = m.StepsLeft
	goto L
v:
	P = i
	goto w
}
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, P, Q, R, h, d, v, S, q, T, w, x, U, y, V, z int32
	var c, r, W, bn, X, bo, i, Y, Z, bp, aa, ab, ac, bq, ad, A int32
	var B, C, br, j, ae, bs, af, bt, k, ag, ah, bu, ai, aj, ak, bv int32
	var al, D, E, am, bw, an, bx, l, ao, ap, by, aq, ar, as, bz, at int32
	var F, G, au, bA, H, I, av, aw, J, bB, ax int32
	var ay, az, aA, K, aB, aC, aD, aE, aF, aG, bC, bD, L, aH, aI, e int64
	var s, aJ, aK, aL, aM, aN, aO, aP, aQ, n, aR, aS, aT, aU, bE, bF int64
	var N, aV, aW, f, t, aX, aY, aZ, a0, a1, a2, a3, a4, o, a5, a6 int64
	var a7, bG, bH, O, a8, a9, g, u, ba, bb, bc, bd, be, bf, bg, bh int64
	var p, bi, bj, bk, bI, bl int64
	_ = br
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bm {
		goto a
	}
	if uint32(l2-235) <= 4294966826 {
		goto p
	}
	h = l1
	d = l2
q:
	if d < 0 {
		goto r
	}
	if uint32(d) < 13 {
		c = h
		r = d
		goto b
	}
	x = h
	U = d
	K = base.I64_extend_i32_s(h)*12 + 17
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + 1
	if x <= y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
a:
	m.StepsLeft = b
	return 0
p:
	P = base.I32_div_s(l2, int32(235))
	Q = P * 19
	R = l1 + Q
	if base.B2i32(Q < 0) == base.B2i32(R < l1) {
		h = R
		d = l2 - P*235
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return 0
b:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = 5345
	*(*int32)(unsafe.Add(a, _consts[60])) = 1363
	bn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if W < bn {
		A = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[63]))
	if X != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 5111
	m.StepsLeft = b - 1
	i = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
w:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = aa
	B = aa
i:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	br = base.B2i32(0 < C)
	if 0 < C {
		goto a
	}
	aR = base.I64_extend_i32_s(B)
	if r != 0 {
		goto x
	}
	bl = aR
y:
	m.StepsLeft = b
	return bl + 347997
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
r:
	v = h
	S = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = v - 1
	if v <= q {
		goto z
	}
	ay = 12
	az = base.I64_rem_s(base.I64_extend_i32_s(q)*ay+17, int64(19))
	if az < 0 {
		goto B
	}
	aA = ay
C:
	if az < aA {
		goto D
	}
	T = 13
E:
	w = T + S
	if w < 0 {
		v = q
		S = w
		goto A
	}
	c = q
	r = w
	goto b
B:
	aA = -7
	goto C
D:
	T = 12
	goto E
t:
	aB = base.I64_rem_s(K, int64(19))
	aC = 12
	if aB < 0 {
		goto F
	}
	aD = aC
G:
	if aB < aD {
		goto H
	}
	V = -13
I:
	z = V + U
	if 13 <= uint32(z) {
		x = y
		U = z
		K = K + aC
		goto s
	}
	c = y
	r = z
	goto b
F:
	aD = -7
	goto G
H:
	V = -12
	goto I
c:
	B = A
	goto i
j:
	m.StepsLeft = b - 1
	ac = Fn8593(m, ab, c)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bq <= 0 {
		goto J
	}
K:
	A = 0
	goto c
u:
	bo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ab = bo
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25866080
	Y = 0
	m.StepsLeft = b - 1
	Z = Fn8588(m, 5112, 4746, Y, 3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[63])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bp <= Y {
		ab = Z
		goto j
	}
	m.StepsLeft = b - 1
	Fn9166(m, i)
	a = m.M
	b = m.StepsLeft
	goto w
J:
	if ac != 0 {
		A = ac
		goto c
	}
	aE = base.I64_extend_i32_s(c)
	aF = aE * 235
	aG = 19
	bC = base.I64_div_u_s(aF-234, aG)
	bD = base.I64_div_u_s(233-aF, aG)
	if 0 < c {
		goto L
	}
	L = bD ^ -1
M:
	aH = L*13753 + 12084
	aI = base.I64_div_s(aH, int64(25920))
	e = aI + L*29
	s = base.I64_rem_s(e, int64(7))
	if base.B2i32(6 < uint64(s))|base.B2i32(int64(1)<<(uint(s)%64)&84 == 0) == 0 {
		goto N
	}
	aJ = aH - aI*25920
	if base.B2i32(s != 1)|base.B2i32(aJ < 16405) == 0 {
		goto O
	}
	if base.B2i32(s != 0)|base.B2i32(aJ < 23270) != 0 {
		n = e
		goto d
	}
	aO = 12
	aP = base.I64_rem_s(base.I64_extend_i32_s(c-1)*aO+17, int64(19))
	if aP < 0 {
		goto P
	}
	aQ = aO
Q:
	n = e + base.I64_extend_i32_u(base.B2i32(aQ <= aP))
d:
	if uint64(n+2147483648) <= 4294967295 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto K
L:
	L = bC
	goto M
N:
	n = e + 1
	goto d
O:
	aK = 12
	aL = base.I64_rem_s(aE*aK+17, int64(19))
	if aL < 0 {
		goto S
	}
	aM = aK
T:
	if aL < aM {
		goto U
	}
	aN = e
V:
	n = aN
	goto d
S:
	aM = -7
	goto T
U:
	aN = e + 2
	goto V
P:
	aQ = -7
	goto Q
R:
	ad = base.I32_wrap_i64(n)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, c, ad, l4)
	a = m.M
	b = m.StepsLeft
	B = ad
	goto i
x:
	if 0 < C {
		J = 0
		goto k
	}
	j = c + 1
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = 5345
	*(*int32)(unsafe.Add(a, _consts[60])) = 1363
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ae < bs {
		D = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[63]))
	if af != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 5111
	m.StepsLeft = b - 1
	k = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = ai
	E = ai
l:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = 5345
	*(*int32)(unsafe.Add(a, _consts[60])) = 1363
	bw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if am < bw {
		F = am
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[63]))
	if an != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 5111
	m.StepsLeft = b - 1
	l = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
ab:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = aq
	G = aq
m:
	au = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if au < bA {
		J = au
		goto k
	}
	H = E - G
	if 380 < H {
		goto ac
	}
	I = H
ad:
	if I == 355 {
		goto ae
	}
	av = 1
af:
	if I != 353 {
		goto ag
	}
	aw = 0
ah:
	J = aw
k:
	bB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bB {
		goto a
	}
	bi = 12
	bj = base.I64_rem_s(base.I64_extend_i32_s(c)*bi+17, int64(19))
	if bj < 0 {
		goto ai
	}
	bk = bi
aj:
	if bj < bk {
		goto ak
	}
	ax = 25874704
al:
	bI = int64(*(*int16)(unsafe.Add(a, uint32(r*6+ax+J<<1))))
	bl = aR + bI
	goto y
e:
	E = D
	goto l
n:
	m.StepsLeft = b - 1
	ak = Fn8593(m, aj, j)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bv <= 0 {
		goto am
	}
an:
	D = 0
	goto e
W:
	bt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aj = bt
	goto n
X:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25866080
	ag = 0
	m.StepsLeft = b - 1
	ah = Fn8588(m, 5112, 4746, ag, 3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[63])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ah
	bu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bu <= ag {
		aj = ah
		goto n
	}
	m.StepsLeft = b - 1
	Fn9166(m, k)
	a = m.M
	b = m.StepsLeft
	goto Y
am:
	if ak != 0 {
		D = ak
		goto e
	}
	aS = base.I64_extend_i32_s(j)
	aT = aS * 235
	aU = 19
	bE = base.I64_div_u_s(aT-234, aU)
	bF = base.I64_div_u_s(233-aT, aU)
	if 0 < j {
		goto ao
	}
	N = bF ^ -1
ap:
	aV = N*13753 + 12084
	aW = base.I64_div_s(aV, int64(25920))
	f = aW + N*29
	t = base.I64_rem_s(f, int64(7))
	if base.B2i32(6 < uint64(t))|base.B2i32(int64(1)<<(uint(t)%64)&84 == 0) == 0 {
		goto aq
	}
	aX = aV - aW*25920
	if base.B2i32(t != 1)|base.B2i32(aX < 16405) == 0 {
		goto ar
	}
	if base.B2i32(t != 0)|base.B2i32(aX < 23270) != 0 {
		o = f
		goto g
	}
	a2 = 12
	a3 = base.I64_rem_s(base.I64_extend_i32_s(j-1)*a2+17, int64(19))
	if a3 < 0 {
		goto as
	}
	a4 = a2
at:
	o = f + base.I64_extend_i32_u(base.B2i32(a4 <= a3))
g:
	if uint64(o+2147483648) <= 4294967295 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto an
ao:
	N = bE
	goto ap
aq:
	o = f + 1
	goto g
ar:
	aY = 12
	aZ = base.I64_rem_s(aS*aY+17, int64(19))
	if aZ < 0 {
		goto av
	}
	a0 = aY
aw:
	if aZ < a0 {
		goto ax
	}
	a1 = f
ay:
	o = a1
	goto g
av:
	a0 = -7
	goto aw
ax:
	a1 = f + 2
	goto ay
as:
	a4 = -7
	goto at
au:
	al = base.I32_wrap_i64(o)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, j, al, l4)
	a = m.M
	b = m.StepsLeft
	E = al
	goto l
f:
	G = F
	goto m
o:
	m.StepsLeft = b - 1
	as = Fn8593(m, ar, c)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bz <= 0 {
		goto az
	}
aA:
	F = 0
	goto f
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ar = bx
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25866080
	ao = 0
	m.StepsLeft = b - 1
	ap = Fn8588(m, 5112, 4746, ao, 3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[63])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ap
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	if by <= ao {
		ar = ap
		goto o
	}
	m.StepsLeft = b - 1
	Fn9166(m, l)
	a = m.M
	b = m.StepsLeft
	goto ab
az:
	if as != 0 {
		F = as
		goto f
	}
	a5 = base.I64_extend_i32_s(c)
	a6 = a5 * 235
	a7 = 19
	bG = base.I64_div_u_s(a6-234, a7)
	bH = base.I64_div_u_s(233-a6, a7)
	if 0 < c {
		goto aB
	}
	O = bH ^ -1
aC:
	a8 = O*13753 + 12084
	a9 = base.I64_div_s(a8, int64(25920))
	g = a9 + O*29
	u = base.I64_rem_s(g, int64(7))
	if base.B2i32(6 < uint64(u))|base.B2i32(int64(1)<<(uint(u)%64)&84 == 0) == 0 {
		goto aD
	}
	ba = a8 - a9*25920
	if base.B2i32(u != 1)|base.B2i32(ba < 16405) == 0 {
		goto aE
	}
	if base.B2i32(u != 0)|base.B2i32(ba < 23270) != 0 {
		p = g
		goto h
	}
	bf = 12
	bg = base.I64_rem_s(base.I64_extend_i32_s(c-1)*bf+17, int64(19))
	if bg < 0 {
		goto aF
	}
	bh = bf
aG:
	p = g + base.I64_extend_i32_u(base.B2i32(bh <= bg))
h:
	if uint64(p+2147483648) <= 4294967295 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto aA
aB:
	O = bG
	goto aC
aD:
	p = g + 1
	goto h
aE:
	bb = 12
	bc = base.I64_rem_s(a5*bb+17, int64(19))
	if bc < 0 {
		goto aI
	}
	bd = bb
aJ:
	if bc < bd {
		goto aK
	}
	be = g
aL:
	p = be
	goto h
aI:
	bd = -7
	goto aJ
aK:
	be = g + 2
	goto aL
aF:
	bh = -7
	goto aG
aH:
	at = base.I32_wrap_i64(p)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, c, at, l4)
	a = m.M
	b = m.StepsLeft
	G = at
	goto m
ac:
	I = H - 30
	goto ad
ae:
	av = 2
	goto af
ag:
	aw = av
	goto ah
ai:
	bk = -7
	goto aj
ak:
	ax = 25874800
	goto al
}
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, p, K, q, L, N, r, O, s, t, u, v, P, w, Q, R int32
	var x, S, T, U, y, V, f, g, d, h, W, X, Y, z, A, B int32
	var e, C, i, D, E, F, G, j, H, k, l, n, o, I, c int32
	if l1 != 1 {
		goto e
	}
	p = 0
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p < K {
		c = p
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if q&1 == 0 {
		goto f
	}
	w = q
g:
	if w&2 == 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f == d+h-1 {
		goto j
	}
	z = f + 1
	if z < d {
		goto c
	}
	A = z - d
	if h <= A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(B+A<<2)))
	if e != 0 {
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	C = 0
	k = C
	l = C
	n = 0
	o = 2147483647
d:
	I = 1
	c = n - o + (base.B2i32(k != I) | base.B2i32(l != I))
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b - 1
	J = Fn9375(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return J
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+124))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	r = 0
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < O {
		c = r
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if s&20 == 4 {
		goto l
	}
	t = -12
m:
	u = t&s | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(u)
	v = 0
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < P {
		c = v
		goto a
	}
	w = u
	goto g
l:
	t = -10
	goto m
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	x = 0
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < S {
		c = x
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	U = T | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(U)
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < V {
		c = y
		goto a
	}
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+152))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Y
k:
	if e == -2147483391 {
		goto n
	}
	i = e >> 16
o:
	D = 255
	E = e & D
	F = int32(uint32(e)>>8) & D
	if f < d {
		goto b
	}
	G = f - d
	if h <= G {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(B+G<<2)))
	if j == 0 {
		goto b
	}
	if j == -2147483391 {
		goto p
	}
	H = j >> 16
q:
	k = E
	l = F
	n = i
	o = H
	goto d
n:
	i = -1
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	k = E
	l = F
	n = i
	o = 2147483647
	goto d
p:
	H = -1
	goto q
}
func Fn9507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, Q, e, v, j, f, w, k, x, h, y, z, g, A, l, n int32
	var o, B, p, C, D, i, E, F, G, R, c, q, H, I, J, r int32
	var K, L, S, s, N, T, t, O, U, P, d int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 5 {
		d = 6
		goto a
	}
	v = 2
	j = *(*int32)(unsafe.Add(b, uint32(e<<(uint(v)%32))+uint32(_consts[65])))
	f = e + 1
	w = *(*int32)(unsafe.Add(b, uint32(f<<(uint(v)%32))+uint32(_consts[65])))
	if w <= j {
		d = f
		goto a
	}
	k = w
	x = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = h + k
	z = 2
	g = base.I32_div_s(y, z)
	A = *(*int32)(unsafe.Add(b, uint32(g<<(uint(z)%32))+uint32(_consts[66])))
	m.StepsLeft = a - 1
	l = Fn1018(m, A)
	b = m.M
	a = m.StepsLeft
	if l <= 0 {
		goto g
	}
	n = A
	o = u
	B = l
	p = Q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	D = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	if C < D {
		goto i
	}
	if D < C {
		goto b
	}
	i = 1
	E = B - i
	if E != 0 {
		n = n + i
		o = o - i
		B = E
		p = p + i
		goto h
	}
	F = l
j:
	if u <= F {
		goto k
	}
i:
	G = g + 1
	if G < k {
		h = G
		goto f
	}
	d = f
a:
	if d != 24 {
		e = d
		goto d
	}
	m.StepsLeft = a
	return 0
k:
	if y < -1 {
		d = f
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l1)+10)) = uint8(e)
	R = g - j
	*(*uint16)(unsafe.Add(b, uint32(l1)+8)) = uint16(R)
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return 1
n:
	if h < g {
		k = g
		x = h
		goto e
	}
	d = f
	goto a
b:
	goto n
g:
	F = 0
	goto j
l:
	q = *(*int32)(unsafe.Add(b, uint32(c)+52))
	H = 0
	if base.B2i32(q == H)|base.B2i32(q == 25542640) == H {
		goto o
	}
p:
	I = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 < I {
		goto q
	}
r:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if U == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if P == 25542640 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1062(m, P)
	b = m.M
	a = m.StepsLeft
c:
	if c != 25542640 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 0
	goto m
o:
	m.StepsLeft = a - 1
	Fn1062(m, q)
	b = m.M
	a = m.StepsLeft
	goto p
q:
	J = 0
	r = J
	K = J
	L = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	s = *(*int32)(unsafe.Add(b, uint32(S+r)))
	N = 0
	if base.B2i32(s == N)|base.B2i32(s == 25542640) == N {
		goto v
	}
	t = L
w:
	O = K + 1
	if O < t {
		r = r + 4
		K = O
		L = t
		goto u
	}
	goto r
v:
	m.StepsLeft = a - 1
	Fn1062(m, s)
	b = m.M
	a = m.StepsLeft
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	t = T
	goto w
s:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto t
}
func Fn9605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, f, d, x, y, z, A, B, C, p, q, r, D, k, E int32
	var l, e, n, h, i, o, g, s, j, t, u, F, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = f - l1
	if d <= 191 {
		goto d
	}
	if uint32(d) <= 12287 {
		goto e
	}
	if uint32(d) <= 917503 {
		goto f
	}
	if uint32(d) < 16777216 {
		goto g
	}
	C = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	p = c + 13
	q = 255
	r = 3
h:
	D = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(q)
	k = r
i:
	E = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+11+k))) = uint8(E)
	l = k + 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l+(c+11)))) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto a
	}
	n = l + 1
	h = n + f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h <= i {
		goto k
	}
	o = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = o << 1
	if g <= h {
		o = g
		goto l
	}
	if o == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	s = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		j = s
		goto b
	}
	if e != 25542640 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = F
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = z
	goto p
e:
	A = int32(uint32(d)>>8) | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(A)
	l = 1
	goto j
f:
	B = int32(uint32(d)>>16) | 240
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(B)
	k = 1
	goto i
g:
	p = c + 12
	q = 254
	r = 2
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, u+(t-h), c+11, n)
	goto a
k:
	t = i
	u = e
	goto c
b:
	if f != 0 {
		goto q
	}
r:
	if e != 25542640 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	t = g
	u = j
	goto c
m:
	j = 25542640
	goto b
n:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
q:
	base.MemoryCopy(m, j+(g-f), e+(i-f), f)
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn9641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, c, i, w, d, f, j, g, k, l, n, o, e, p, q int32
	var x, r, y, z, A, B, s, C, D, E, h, F, t int32
	var G int64
	_, _ = B, D
	u = 0
	v = m.G0
	c = v - 112
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	i = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	Fn8478(m, c+16, l1+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9644(m, c+48, c+12, l2, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if w != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	if base.B2i32(f == j)|base.B2i32(f == 25542640) == j {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 0
	if base.B2i32(g == k)|base.B2i32(g == 25542640) == k {
		goto f
	}
g:
	if d == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	n = l & 2
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = base.I32_extend16_s(l)
	p = e >> 5
	if e < 0 {
		goto h
	}
	q = p
i:
	if q != 1 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if n != 0 {
		goto k
	}
	r = x
l:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	switch y - 48 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if n != 0 {
		goto o
	}
	G = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = G
	if 0 <= e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
a:
	if e&4 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = E - 4
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	t = F - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	D = Fn8750(m, l0, l3+640, 0)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	q = o
	goto i
n:
	if l4 == 0 {
		goto p
	}
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	B = Fn8750(m, l0, l4+640, 0)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	r = c + 54
	goto l
p:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto a
o:
	s = p << 1
	if s == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, c+54, s)
	goto a
}
func Fn9734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, E, b, e, d, n, j, o, F, p, q, G, k, l, H, r int32
	var I, J, s, t, u, K, L, v, w, h, N, O, P, x, y, z int32
	var Q, A, R, B, S, C, D, i, g int32
	var T, U int64
	f = 0
	E = m.G0
	b = E - 96
	m.G0 = b
	e = f
	d = f
	n = f
	j = f
	o = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto f
	}
	switch j {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	T = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	u = b + 16
	m.StepsLeft = c - 1
	Fn9733(m, u, b, l0, l2)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		g = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == -15 {
		i = d + 1
		goto d
	}
	if h < 0 {
		goto i
	}
	if uint32(v) < 65536 {
		goto j
	}
	D = 2
k:
	i = D + d
d:
	if 0 <= w {
		e = w
		d = i
		n = h
		j = L
		o = v
		goto e
	}
	g = i
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return g
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto l
	}
	q = p >> 5
m:
	if 0 < q {
		goto a
	}
	g = d
	goto b
l:
	q = F
	goto m
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto n
	}
	t = s >> 5
o:
	if t <= e {
		g = d
		goto b
	}
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < 0 {
		goto p
	}
	l = k >> 5
q:
	if base.B2i32(uint32(l) <= uint32(e))|base.B2i32(e != l-1) != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto r
	}
	r = H
s:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+r))))
	if I != 39 {
		goto a
	}
	g = d
	goto b
p:
	l = G
	goto q
r:
	r = l0 + 6
	goto s
n:
	t = J
	goto o
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = c - 1
	m.T0[O].(func(*base.Module, int32, int32, int32))(m, u, l1, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	y = base.I32_extend16_s(x)
	if y < 0 {
		goto t
	}
	z = y >> 5
u:
	if x&4 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = Q - 4
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	B = R - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = S - 4
	if C == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
c:
	i = z + d
	goto d
t:
	z = P
	goto u
j:
	D = 1
	goto k
}
func Fn9756(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, P, s, Q, t, u, v, R, w, x, S, y, T, z int32
	var g, h, i, A, j, U, V, W, X, B, k, C, l, Y, D, Z int32
	var E, F, G, aa, H, I, ab, J, ac, K, n, o, p, L, q, ad int32
	var ae, af, ag, N, r, O, ah, ai, aj, ak, e int32
	d = 0
	m.StepsLeft = c - 1
	b = Fn899(m, l1, 25886592, 25886748, d)
	a = m.M
	c = m.StepsLeft
	if b == d {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f != P {
		e = d
		goto a
	}
	if 0 < f {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if l != Y {
		e = d
		goto a
	}
	if 0 < l {
		goto d
	}
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if ah != ai {
		e = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+269)))
	e = base.B2i32(aj == ak)
a:
	m.StepsLeft = c
	return e
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if t != 0 {
		goto f
	}
	u = b + 8
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if w != 0 {
		goto h
	}
	x = l0 + 8
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t != 0 {
		goto j
	}
	y = b + 88
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w != 0 {
		goto l
	}
	z = l0 + 88
m:
	g = s<<1 + u
	h = y + s
	i = z + v
	A = f
	j = v<<1 + x
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if U != V {
		e = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if W != X {
		e = d
		goto a
	}
	B = 2
	k = 1
	C = A - k
	if C != 0 {
		g = g + B
		h = h + k
		i = i + k
		A = C
		j = j + B
		goto n
	}
	goto c
f:
	u = Q
	goto g
h:
	x = R
	goto i
j:
	y = S
	goto k
l:
	z = T
	goto m
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if E != 0 {
		goto o
	}
	F = b + 140
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if H != 0 {
		goto q
	}
	I = l0 + 140
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if E != 0 {
		goto s
	}
	J = b + 220
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if H != 0 {
		goto u
	}
	K = l0 + 220
v:
	n = D<<1 + F
	o = J + D
	p = K + G
	L = l
	q = G<<1 + I
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ad != ae {
		e = d
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if af != ag {
		e = d
		goto a
	}
	N = 2
	r = 1
	O = L - r
	if O != 0 {
		n = n + N
		o = o + r
		p = p + r
		L = O
		q = q + N
		goto w
	}
	goto e
o:
	F = Z
	goto p
q:
	I = aa
	goto r
s:
	J = ab
	goto t
u:
	K = ac
	goto v
}
func Fn9837(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, f, k, l, n, g, h, o, d, e int32
	var p int64
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[67]))
	if j == 0 {
		f = 1
		*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(f)
		k = 25956896
		*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(f)
		*(*int32)(unsafe.Add(a, _consts[67])) = f
		l = 17
		*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(l)
		*(*int64)(unsafe.Add(a, _consts[71])) = 377962889304
		n = 25956908
		*(*int32)(unsafe.Add(a, _consts[72])) = 25882852
		g = 0
		*(*uint16)(unsafe.Add(a, _consts[73])) = uint16(g)
		*(*int32)(unsafe.Add(a, _consts[74])) = g
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5789784
		h = c + 28
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
		m.StepsLeft = b - 1
		o = Fn1018(m, h)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(c)+20))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
		m.StepsLeft = b - 1
		Fn9512(m, n, c+8)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(f)
		d = 2
		*(*uint16)(unsafe.Add(a, _consts[76])) = uint16(d)
		e = 25837860
		*(*int32)(unsafe.Add(a, _consts[77])) = e
		*(*uint16)(unsafe.Add(a, _consts[78])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[79])) = e
		*(*uint16)(unsafe.Add(a, _consts[80])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[81])) = e
		*(*uint16)(unsafe.Add(a, _consts[82])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[83])) = e
		*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(f)
		*(*uint16)(unsafe.Add(a, _consts[85])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[86])) = e
		*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(f)
		*(*uint16)(unsafe.Add(a, _consts[88])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[89])) = e
		*(*uint16)(unsafe.Add(a, _consts[90])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[91])) = e
		*(*uint16)(unsafe.Add(a, _consts[92])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[93])) = e
		*(*uint16)(unsafe.Add(a, _consts[94])) = uint16(d)
		*(*int32)(unsafe.Add(a, _consts[95])) = e
		*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(f)
		*(*int32)(unsafe.Add(a, _consts[97])) = g
		m.StepsLeft = b - 1
		Fn9834(m, k)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[98])) = g
	} else {
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return 25956896
}
func Fn10142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, h, o, p, i, v, j, q, w, l, k, r, n, x int32
	var d, f, s, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, g, O, P, Q, R, S, T, U, e int32
	var V float64
	var W int64
	_, _, _, _ = A, D, H, K
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		e = l2
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 6 {
		d = l1
		f = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		d = l1
		f = h
		goto b
	}
	p = 0
	m.StepsLeft = b - 1
	i = Fn899(m, o, 25838104, 25896088, p)
	a = m.M
	b = m.StepsLeft
	if i == p {
		d = l1
		f = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+104))
	j = 12
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(v+j))))
	*(*uint16)(unsafe.Add(a, uint32(j+c-8))) = uint16(q)
	if q != 0 {
		j = j + 2
		goto c
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(w)
	l = i + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	k = 98
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0+k))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k+c-94))))
	if n == 0 {
		goto e
	}
	if r == n {
		k = k + 2
		goto d
	}
e:
	if r != n {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d = l
	f = x
b:
	if base.B2i32(int32(1)<<(uint(f)%32)&38 == 0)|base.B2i32(5 < uint32(f)) != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s != 0 {
		goto h
	}
	switch f - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 4:
		goto k
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = l2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	g = m.T0[N].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+124))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, g, c+4, l4)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	e = S
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+76))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, s, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
k:
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+60))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, W, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, E, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
i:
	V = *(*float64)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, V, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, h, o, p, i, v, j, q, w, l, k, r, n, x int32
	var d, f, s, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, g, O, P, Q, R, S, T, U, e int32
	var V float64
	var W int64
	_, _, _, _ = A, D, H, K
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		e = l2
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 6 {
		d = l1
		f = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		d = l1
		f = h
		goto b
	}
	p = 0
	m.StepsLeft = b - 1
	i = Fn899(m, o, 25838104, 25896088, p)
	a = m.M
	b = m.StepsLeft
	if i == p {
		d = l1
		f = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+104))
	j = 12
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(v+j))))
	*(*uint16)(unsafe.Add(a, uint32(j+c-8))) = uint16(q)
	if q != 0 {
		j = j + 2
		goto c
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(w)
	l = i + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	k = 98
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0+k))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k+c-94))))
	if n == 0 {
		goto e
	}
	if r == n {
		k = k + 2
		goto d
	}
e:
	if r != n {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d = l
	f = x
b:
	if base.B2i32(int32(1)<<(uint(f)%32)&38 == 0)|base.B2i32(5 < uint32(f)) != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s != 0 {
		goto h
	}
	switch f - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 4:
		goto k
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = l2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	g = m.T0[N].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+124))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, g, c+4, l4)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	e = S
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, s, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
k:
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+64))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, W, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, E, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
i:
	V = *(*float64)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+40))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, V, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = l2
	goto a
}
func Fn10159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, Q, t, u, R, S, v, T, w, U, x, c, y, z, A int32
	var k, V, W, B, C, e, D, X, E, F, f, l, G, H, n, o int32
	var p, g, I, q, r, Y, J, K, s, h, L, Z, i, aa, ab, N int32
	var O, j, ac int32
	_ = ac
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	if Q != 0 {
		goto i
	}
	v = 0
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < T {
		goto j
	}
	c = l0 + 40
k:
	y = 8637602
	m.StepsLeft = b - 1
	z = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto l
	}
	A = 0
m:
	k = z + A
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch V {
	case 0:
		e = y
		goto b
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
p:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
i:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(t)
	if t == 0 {
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(u)
	if u == 0 {
		goto g
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+102)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(R)
g:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(S)
	goto f
a:
	m.StepsLeft = b - 1
	ac = Fn8564(m, j, l1, 4, l2)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	if h != 0 {
		j = h
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	if L == 0 {
		goto q
	}
	i = L
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch aa {
	case 0:
		j = 8637602
		goto a
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = s
	goto c
j:
	m.StepsLeft = b - 1
	w = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < U {
		s = v
		goto d
	}
	if w != 0 {
		goto u
	}
	x = 0
v:
	c = w + x
	goto k
u:
	x = 648
	goto v
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(l == 0)|base.B2i32(l != G) != 0 {
		q = l
		r = G
		goto h
	}
	H = 1
	n = e + H
	o = f + H
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == 0 {
		q = g
		r = p
		goto h
	}
	I = 1
	if g == p {
		n = n + I
		o = o + I
		goto w
	}
	q = g
	r = p
h:
	if q-r == 0 {
		h = 8409831
		goto c
	}
	switch D - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		s = 8637602
		goto d
	}
z:
	f = c + 19
	goto e
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch D {
	case 0:
		f = y
		goto e
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto p
	}
n:
	e = k + 19
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(k)+28))
	B = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if B != 0 {
		goto B
	}
	C = 8637602
C:
	e = C
	goto b
l:
	A = 648
	goto m
B:
	C = B
	goto C
A:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if E != 0 {
		goto D
	}
	F = 8637602
E:
	f = F
	goto e
D:
	F = E
	goto E
y:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if J != 0 {
		goto F
	}
	K = 8637602
G:
	s = K
	goto d
x:
	h = c + 19
	goto c
F:
	K = J
	goto G
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Z = Fn8475(m, d+12)
	a = m.M
	b = m.StepsLeft
	i = Z
	goto r
s:
	j = i + 19
	goto a
t:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+28))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if N != 0 {
		goto H
	}
	O = 8637602
I:
	j = O
	goto a
H:
	O = N
	goto I
}
func Fn10307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var Z, j, v, b, w, k, x, aa, g, ab, e, h, y, z, A, l int32
	var d, p, B, ac, i, C, D, E, q, F, n, G, ad, H, I, o int32
	var f, J, ae, K, af, L, N, r, s, O, P, Q, R, ag, S, T int32
	var U, t, u, V, W, X, Y, ah int32
	_, _, _ = af, ag, ah
	Z = m.G0
	j = Z - 16
	m.G0 = j
	v = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = v
	w = -1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*int16)(unsafe.Add(c, uint32(l0)+4)))
	x = k >> 5
	if b < 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if k < 0 {
		goto e
	}
	e = x
f:
	if b < e {
		goto g
	}
	h = e
h:
	if h < e {
		goto i
	}
	y = e
j:
	z = 0
	if z <= h {
		goto k
	}
	A = z
l:
	l = e - h
	d = e
	p = A
m:
	B = 0
	ac = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if k&2 != 0 {
		goto n
	}
	i = ac
o:
	C = d - p
	if l < C {
		goto p
	}
	D = C
q:
	E = 0
	if E <= l {
		goto r
	}
	q = E
s:
	if q <= 0 {
		o = B
		goto a
	}
	F = 1
	n = i + p<<(uint(F)%32)
	G = q << (uint(F) % 32)
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint16)(unsafe.Add(c, uint32(n))))
	if ad == 39 {
		goto u
	}
	H = 2
	I = G - H
	if I != 0 {
		n = n + H
		G = I
		goto t
	}
	o = B
a:
	if o != 0 {
		goto v
	}
	f = -1
w:
	J = 0
	if base.B2i32(f < J)|base.B2i32(l2 <= f) == J {
		goto x
	}
	if b != l2 {
		goto y
	}
z:
	m.G0 = j + 16
	m.StepsLeft = a
	return
d:
	aa = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if k < 0 {
		goto A
	}
	g = x
B:
	l = g
	d = g
	p = g >> 31 & g
	goto m
A:
	g = aa
	goto B
e:
	e = ab
	goto f
g:
	h = b
	goto h
i:
	y = h
	goto j
k:
	A = y
	goto l
n:
	i = l0 + 6
	goto o
p:
	D = l
	goto q
r:
	q = D
	goto s
u:
	o = n
	goto a
v:
	f = (o - i) >> 1
	goto w
x:
	if f == w {
		goto C
	}
	if b != f {
		goto D
	}
E:
	S = f + 1
	b = S
	w = S
	goto c
C:
	ae = 39
	*(*uint16)(unsafe.Add(c, uint32(j)+14)) = uint16(ae)
	K = 1
	m.StepsLeft = a - 1
	af = Fn8749(m, l3, j+14, 0, K)
	c = m.M
	a = m.StepsLeft
	v = b + K
	goto b
D:
	if b < d {
		goto F
	}
	L = d
G:
	N = 0
	if N <= b {
		goto H
	}
	r = N
I:
	s = f - b
	O = d - r
	if s < O {
		goto J
	}
	P = O
K:
	Q = 0
	if Q <= s {
		goto L
	}
	R = Q
M:
	m.StepsLeft = a - 1
	ag = Fn8749(m, l3, i, r, R)
	c = m.M
	a = m.StepsLeft
	goto E
F:
	L = b
	goto G
H:
	r = L
	goto I
J:
	P = s
	goto K
L:
	R = P
	goto M
y:
	if b < d {
		goto N
	}
	T = d
O:
	U = 0
	if U <= b {
		goto P
	}
	t = U
Q:
	u = l2 - b
	V = d - t
	if u < V {
		goto R
	}
	W = V
S:
	X = 0
	if X <= u {
		goto T
	}
	Y = X
U:
	m.StepsLeft = a - 1
	ah = Fn8749(m, l3, i, t, Y)
	c = m.M
	a = m.StepsLeft
	goto z
N:
	T = b
	goto O
P:
	t = T
	goto Q
R:
	W = u
	goto S
T:
	Y = W
	goto U
}
func Fn10455(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, A, c, B, k, C, l, D, E, n, o, p, q, F, G, H int32
	var I, J, r, s, K, L, N, O, t, u, e, P, Q, R, S, T int32
	var v, f, U, V, W, X, Y, w, x, g, Z, aa, ab, ac, ad, d int32
	var y, h, i, ae, z float64
	j = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if B == j {
		d = j
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if C == k {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	y = *(*float64)(unsafe.Add(a, uint32(E)+8))
	if base.F64_gt(y, l1) != 0 {
		d = 0
		goto a
	}
	if l2 == 0 {
		goto f
	}
g:
	n = l0 + 132
	o = l0 + 128
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	F = *(*int32)(unsafe.Add(a, uint32(q)+68))
	G = *(*int32)(unsafe.Add(a, uint32(q)+72))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, p, l1, F, G, l2, c+16)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	K = *(*int32)(unsafe.Add(a, uint32(s)+68))
	L = *(*int32)(unsafe.Add(a, uint32(s)+72))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	m.StepsLeft = b - 1
	t = m.T0[O].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, r, l1, K, L, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto h
	}
	if t != 0 {
		goto i
	}
	d = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	Fn10454(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	l = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l < D {
		d = l
		goto a
	}
	goto e
f:
	if base.F64_eq(l1, y) != 0 {
		d = 0
		goto a
	}
	goto g
b:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if g != 0 {
		goto j
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ad
	d = 1
	goto a
c:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = z
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if f != 0 {
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = Y
	w = n
	goto b
i:
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	z = ae
	goto c
n:
	if base.F64_gt(i, h) != 0 {
		z = i
		goto c
	}
	d = 0
	goto a
h:
	h = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto o
	}
p:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = h
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if e != 0 {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = T
	w = o
	goto b
o:
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(h, i) == 0 {
		goto n
	}
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	goto r
l:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	goto m
j:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn10475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, n, e, o, p, x, h, d, q, r, g, y, k, i int32
	var z, s, A, t, B, C, D, E, u, F, j, l, G, H, v int32
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25872948
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	if base.B2i32(l3 == f)|base.B2i32(f < n) == f {
		goto f
	}
g:
	m.StepsLeft = b - 1
	x = Fn10473(m, l0, l1, l2, c+8, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25872948
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(d == q)|base.B2i32(q < r) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto h
	}
	if g&3 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return x
f:
	m.StepsLeft = b - 1
	e = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 25857492
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	m.StepsLeft = b - 1
	p = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	if p == o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	goto d
b:
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	if j != 0 {
		goto n
	}
	v = -1
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	u = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u < F {
		goto a
	}
	j = u
	goto b
e:
	if d == 0 {
		goto a
	}
	goto j
c:
	if r <= 0 {
		j = d
		goto b
	}
	goto e
p:
	k = 2
	i = y + 12
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k+1 < g {
		goto r
	}
	s = 0
s:
	A = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if A < s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	goto e
i:
	if g < 3 {
		j = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	s = z
	goto s
t:
	t = k + 4
	if g <= t {
		goto c
	}
	k = t
	i = i + 16
	goto q
l:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	v = 0
	goto o
}
func Fn10513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, c, E, F, G, q, H, r, f, s, e, t, h, I, J int32
	var i, K, L, d, u, j, v, N, w, O, P, x, Q, R, S, T int32
	var y, k, z, l, n, A, g, B, U, V, o, C int32
	p = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, c+8, l2, l4)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < G {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q <= 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = p
	s = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	if 0 <= i {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = L + i&2147483647
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O+f<<2)))
	x = P
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Q {
		g = -1
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if R != 115 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if S != 101 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if T != 116 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if y == 0 {
		goto a
	}
	k = d + 4
	z = 0
	l = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((l-48)&255) {
		goto a
	}
	n = z*10 + l - 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 0 {
		k = k + 1
		z = n
		l = A
		goto j
	}
	if n != 0 {
		g = n
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	g = -1
d:
	B = *(*int32)(unsafe.Add(a, _consts[100]))
	U = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if U < g {
		goto k
	}
	o = s
l:
	C = f + 1
	if C < o {
		f = C
		s = o
		goto e
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r+f<<1))))
	if !(h < t) {
		J = *(*int32)(unsafe.Add(a, uint32(e)+12))
		d = J + h - t
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = I + h
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = K + i
	goto b
h:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(u+f<<1))))
	v = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if v <= j {
		goto m
	}
	w = j
n:
	x = w | 1610612736
	goto i
m:
	N = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = N + (j - v)
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = V
	goto l
}
func Fn10646(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, x, f, y, z, A, B, g, k, C, l, n, d, h, D int32
	var E, o, F, p, G, q, H, I, r, J, s, K, t, L, c, i int32
	var u, j, v int32
	_ = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907180
	e = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if e != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		x = *(*int32)(unsafe.Add(a, uint32(w)+4))
		m.StepsLeft = b - 1
		m.T0[x].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		z = *(*int32)(unsafe.Add(a, uint32(y)+4))
		m.StepsLeft = b - 1
		m.T0[z].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn8591(m, A)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8591(m, B)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	k = 0
	if base.B2i32(g == k)|base.B2i32(g == 25542640) == k {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b - 1
	C = Fn10685(m, l0+200)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if l != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, l)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if n != 0 {
		d = n
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			if d != 25542640 {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+192)) = h
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 25837860
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if D&4 == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		o = E - 4
		F = *(*int32)(unsafe.Add(a, uint32(o)))
		p = F - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
			q = G - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 25837860
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if H&4 == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		r = I - 4
		J = *(*int32)(unsafe.Add(a, uint32(r)))
		s = J - 1
		*(*int32)(unsafe.Add(a, uint32(r))) = s
		if s != 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			t = K - 4
			if t == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, t)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if L != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if c == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+8))
			u = 0
			if base.B2i32(i == u)|base.B2i32(i == 25542640) == u {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			j = *(*int32)(unsafe.Add(a, uint32(c)+4))
			v = 0
			if base.B2i32(j == v)|base.B2i32(j == 25542640) == v {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10783(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, b, n, I, J, K, d, g, L, o, N, p, O, q, P, Q int32
	var r, R, s, S, t, T, U, u, V, v, W, w, X, x, Y, h int32
	var e, i, y, z, Z, j, A, aa, k, B, C, ab, D, l, ac, ad int32
	var E, ae, F, af, G, f int32
	H = m.G0
	b = H - 96
	m.G0 = b
	n = -1
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < I {
		f = n
		goto a
	}
	if l2 == 0 {
		goto j
	}
	if 0 <= l3 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = n
a:
	m.G0 = b + 96
	m.StepsLeft = c
	return f
g:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25872676
	m.StepsLeft = c - 1
	Fn9226(m, l0, l1, b+32, b+16)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if h < x {
		goto m
	}
	e = h >> 5
n:
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i {
		goto b
	}
	y = 1
	z = 0
	if base.B2i32(l2 == z)&base.B2i32(l3 != z)|h&y != 0 {
		l = y
		goto h
	}
	if base.B2i32(l3 < e)|base.B2i32(e <= 0) != 0 {
		k = i
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h&2 != 0 {
		goto o
	}
	j = Z
p:
	if j == l2 {
		k = i
		goto i
	}
	A = e << 1
	if A != 0 {
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = aa
i:
	B = 0
	if base.B2i32(e < B)|base.B2i32(B < k) != 0 {
		goto b
	}
	if uint32(e) < uint32(l3) {
		goto s
	}
	if l3 == e {
		goto t
	}
	D = 15
u:
	l = D
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if ac&4 == 0 {
		f = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = ad - 4
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		f = e
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	G = af - 4
	if G == 25542640 {
		f = e
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	f = e
	goto a
k:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	d = b + 32
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if g&16 == 0 {
		goto v
	}
c:
	goto g
j:
	if l3 != 0 {
		goto l
	}
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	goto g
v:
	if l2 == 0 {
		goto w
	}
	if l3 < 0 {
		goto x
	}
	if g&4 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = U - 4
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = W - 4
	if w == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	goto c
w:
	if g&4 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = L - 4
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = O - 4
	if q == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
e:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(P)
	goto c
x:
	if g&4 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Q - 4
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = S - 4
	if t == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
f:
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
m:
	e = Y
	goto n
o:
	j = b + 38
	goto p
q:
	base.MemoryCopy(m, l2, j, A)
	goto r
s:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+e<<1))) = uint16(C)
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab == -124 {
		l = C
		goto h
	}
	goto b
t:
	D = -124
	goto u
}
func Fn10789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, o, C, D, p, E, F, h, q, G, r, i, H, g, d int32
	var j, s, I, k, t, J, l, u, v, K, w, n, L, x, f, N int32
	var y, O, z, P, A, e int32
	B = m.G0
	b = B - 80
	m.G0 = b
	o = -1
	C = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < C {
		e = o
		goto a
	}
	if l3 == 0 {
		goto f
	}
	if 0 <= l4 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	e = o
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if x&4 == 0 {
		e = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = N - 4
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	z = O - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		e = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = P - 4
	if A == 25542640 {
		e = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
g:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	r = 0
	m.StepsLeft = c - 1
	i = Fn8750(m, b+16, l0+l1*192+l2<<6+1080, r)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if g < r {
		goto i
	}
	d = g >> 5
j:
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < j {
		goto b
	}
	s = 1
	if g&s != 0 {
		n = s
		goto d
	}
	if base.B2i32(l4 < d)|base.B2i32(d <= 0) != 0 {
		l = j
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if g&2 != 0 {
		goto k
	}
	k = I
l:
	if k == l3 {
		l = j
		goto e
	}
	t = d << 1
	if t != 0 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	l = J
e:
	u = 0
	if base.B2i32(d < u)|base.B2i32(u < l) != 0 {
		goto b
	}
	if uint32(d) < uint32(l4) {
		goto o
	}
	if l4 == d {
		goto p
	}
	w = 15
q:
	n = w
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	x = L
	f = d
	goto c
f:
	if l4 != 0 {
		goto h
	}
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	p = 0
	m.StepsLeft = c - 1
	E = Fn8750(m, b+16, l0+l1*192+l2<<6+1080, p)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if h < p {
		goto r
	}
	q = h >> 5
s:
	x = h
	f = q
	goto c
r:
	q = F
	goto s
i:
	d = H
	goto j
k:
	k = i + 6
	goto l
m:
	base.MemoryCopy(m, l3, k, t)
	goto n
o:
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))) = uint16(v)
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	if K == -124 {
		n = v
		goto d
	}
	goto b
p:
	w = -124
	goto q
}
func Fn10825(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, r, s, Y, x, t, h, Z, y, z, A, i, j, k, aa int32
	var B, l, ab, C, D, E, ac, ad, n, F, G, H, o, d, c, I int32
	var ae, f, af, u, J, K, L, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, N, as, g, at, v, O, P, Q, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, R, aG, S, p, aH, T, w, U, q int32
	var V, W, aI, aJ int32
	_, _, _, _ = an, ar, aB, aF
	X = m.G0
	e = X - 160
	m.G0 = e
	r = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0+r))))
	if Y != 0 {
		r = s
		goto g
	}
	x = s - 2
	t = x >> 1
	if t <= 0 {
		goto d
	}
	if x&2 != 0 {
		goto h
	}
	z = l0
	A = e + 16
i:
	if s == 4 {
		goto d
	}
	i = z
	j = A
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(k) <= 127 {
		goto k
	}
l:
	B = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(B)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(l) <= 127 {
		goto n
	}
o:
	C = 0
p:
	D = j + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(C)
	if e+t+15 != D {
		i = i + 4
		j = j + 2
		goto j
	}
d:
	E = e + 16
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(E+t))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ad != 0 {
		goto q
	}
r:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	d = e + 12
	m.StepsLeft = b - 1
	c = Fn8848(m, o, o, 25910048, 2, d)
	a = m.M
	b = m.StepsLeft
	I = 25910060
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	if d == o {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < af {
		goto a
	}
	if c == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(u&-268435456 != 536870912)&base.B2i32(u&-536870912 != 1073741824) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
a:
	m.G0 = f + 16
	N = 25910068
	as = m.G0
	g = as - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	if d == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < at {
		goto b
	}
	if c == 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(v&-268435456 != 536870912)&base.B2i32(v&-536870912 != 1073741824) == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
b:
	m.G0 = g + 16
	R = 0
	m.StepsLeft = b - 1
	aG = Fn8857(m, c, e+16, R, d)
	a = m.M
	b = m.StepsLeft
	if c == R {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto w
	}
x:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = 0
	if base.B2i32(w == U)|base.B2i32(w == 25542640) == U {
		goto y
	}
z:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = 0
	if base.B2i32(q == 25542640)|base.B2i32(q == V)|base.B2i32(q == c+20) == V {
		goto A
	}
B:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	aI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(aI != 19700503) != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aJ != 19641227 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 160
	m.StepsLeft = b
	return aG
h:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(h) <= 127 {
		goto C
	}
D:
	y = 0
E:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(y)
	z = l0 + 2
	A = e + 16 | 1
	goto i
C:
	Z = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[55])))
	if int32(uint32(Z)>>(uint(h)%32))&1 != 0 {
		y = h
		goto E
	}
	goto D
k:
	aa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[55])))
	if int32(uint32(aa)>>(uint(k)%32))&1 != 0 {
		B = k
		goto m
	}
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[55])))
	if int32(uint32(ab)>>(uint(l)%32))&1 != 0 {
		C = l
		goto p
	}
	goto o
q:
	n = E | 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if F == 47 {
		goto G
	}
	H = F
H:
	if H != 0 {
		n = n + 1
		goto F
	}
	goto r
G:
	G = 58
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(G)
	H = G
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
t:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = f + 8
	m.StepsLeft = b - 1
	L = Fn8891(m, J+20, u, f+4, K)
	a = m.M
	b = m.StepsLeft
	if L == -1 {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	ar = Fn8846(m, J, L, ao, -1, ap, aq, 0, c, d)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if ag == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ah = Fn8856(m, c, K, f+12, d)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ai {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	an = Fn8846(m, ah, aj, ak, -1, al, am, 0, c, d)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
v:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = g + 8
	m.StepsLeft = b - 1
	Q = Fn8891(m, O+20, v, g+4, P)
	a = m.M
	b = m.StepsLeft
	if Q == -1 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	aF = Fn8846(m, O, Q, aC, -1, aD, aE, 0, c, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if au == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	av = Fn8856(m, c, P, g+12, d)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aw {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	aB = Fn8846(m, av, ax, ay, -1, az, aA, 0, c, d)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	p = S
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aH - 1
	T = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if T != 0 {
		p = T
		goto K
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn11106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, h, i, l, D, E, F, e, q, G, r, H, I, J, K, L int32
	var N, c, n, O, s, P, t, u, Q, R, v, w, S, T, g, d int32
	var U, j, o, V, W, X, Y, x, Z, aa, y, z, ab, ac, ad, ae int32
	var f, A, k int32
	var B, af, p int64
	C = m.G0
	h = C - 16
	m.G0 = h
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(B)
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if D&48 != 0 {
		j = i
		o = l
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 25437567 {
		j = i
		o = l
		goto f
	}
	e = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if G&48 != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if H != 25437567 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+672))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == L {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if N != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	n = c & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != 0 {
		g = c
		goto b
	}
	s = n - -64
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(P)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if Q != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if R == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	S = 0
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(T)>>(uint(w)%32))&v == S {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
b:
	d = g
c:
	if d != 0 {
		goto l
	}
m:
	if d == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	j = d
	o = U
f:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 25457472 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	x = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if j != aa {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = -523986010112
	k = 1
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return k
n:
	A = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, A, 1)
	a = m.M
	b = m.StepsLeft
	k = A
	goto e
d:
	y = 0
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 18446743528248705024 <= uint64(p) {
		goto p
	}
	z = y
q:
	switch z {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = e
	goto c
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
l:
	if d != e {
		e = d
		goto g
	}
	goto m
o:
	af = *(*int64)(unsafe.Add(a, uint32(j+32)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = int64(uint64(af)>>(uint(l3)%64))&1 | -515396075520
	k = 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	m.StepsLeft = b - 1
	Fn11038(m, l0, 584, h, 2)
	a = m.M
	b = m.StepsLeft
	k = y
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = ae
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	z = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto q
}
func Fn11112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, g, h, y, ae, z, af, i, n, A, B, C, ag, ah, ai, D int32
	var aj, ak, al, d, o, j, E, p, am, an, ao, ap, aq, ar, as, at int32
	var au, av, F, q, G, e, aw, ax, c, ay, f, H, r, I, k, J int32
	var K, L, N, s, O, P, Q, az, R, S, T, U, V, t, u, v int32
	var W, aA, X, Y, Z, w, x, aa, aB, aC, ab, ac, aD, aE, l, aF int32
	_, _, _ = ai, al, aF
	ad = m.G0
	g = ad - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	switch C {
	case 0, 4:
		goto f
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ag)+48)), base.Ui32(ah<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25394716
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto a
	}
	o = l0 + 12
	j = d & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E == 0 {
		goto i
	}
	e = E
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aw != 1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if o == ax {
		goto k
	}
	c = e + 128
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = -2
	r = *(*int32)(unsafe.Add(a, uint32(g+12)))
	I = r * -480352335
	if uint32(I) <= 1 {
		goto l
	}
	k = I & H
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	K = int32(uint32(k) >> (uint(J) % 32))
	L = K << 2
	N = f + L
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	if s == 0 {
		goto a
	}
	O = 32 - J
	if f != 0 {
		goto n
	}
	P = 0
o:
	Q = f + P<<2
	if k == s&-2 {
		goto p
	}
q:
	R = -1
	S = int32(int64(R<<(uint(O)%32)) ^ int64(R))
	T = S & (K + 1)
	U = f + T<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto a
	}
	t = 2
	u = V
	v = T
	W = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == u&-2 {
		goto s
	}
t:
	X = (t + v) & S
	Y = f + X<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		t = t + 1
		u = Z
		v = X
		W = Y
		goto r
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return l0
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+1740))
	if ae == l0 {
		goto u
	}
	i = h
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = -2
	B = 1
	*(*int32)(unsafe.Add(a, uint32(n&A)+4)) = n&B | i
	*(*int32)(unsafe.Add(a, uint32(i&A)+8)) = n | i&B
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
u:
	if h&1 != 0 {
		goto w
	}
	z = h & -2
x:
	*(*int32)(unsafe.Add(a, uint32(y)+1740)) = z
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = af
	goto v
w:
	z = 0
	goto x
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aj)+48)), base.Ui32(int32(12)<<(uint(32-ak)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if am == 0 {
		goto a
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(an)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		q = d
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ao == 1 {
		goto y
	}
z:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, at, d, av)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if F == 0 {
		goto a
	}
	q = F
b:
	G = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if G == 0 {
		goto a
	}
	e = G
	goto j
y:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if aq != as {
		q = d
		goto b
	}
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
	goto a
l:
	k = H
	goto m
n:
	P = int32(1) << (uint(O) % 32)
	goto o
c:
	if uint32(w) < 2 {
		goto a
	}
	if w&1 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = 1
	ac = aC - ab
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 0 {
		goto C
	}
	l = 0
D:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(ac)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	az = *(*int32)(unsafe.Add(a, uint32(L+Q)))
	if az == r {
		w = s
		x = N
		goto c
	}
	goto q
s:
	aA = *(*int32)(unsafe.Add(a, uint32(Q+v<<2)))
	if aA == r {
		w = u
		x = W
		goto c
	}
	goto t
A:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB + aa
	goto B
C:
	l = ab << (uint(32-aD) % 32)
	goto D
}
func Fn11120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, f, l, G, H, g, c, h, n, R, o, d, S, I, T int32
	var U, p, q, V, W, X, Y, Z, aa, ab, ac, i, r, ad, j, s int32
	var J, t, u, ae, K, L, v, af, w, x, ag, ah, ai, aj, ak, al int32
	var am, an, k, y, ao, z, A, ap, B, C, aq, N, O, P, ar, Q int32
	var D, E int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = l0 + 16
	if e == F {
		g = l1
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		g = 1
		goto g
	}
	if 268435455 < uint32(f) {
		goto k
	}
	l = 1
	G = 3
	H = f << (uint(G) % 32)
	g = f<<(uint(l)%32) | base.B2i32(uint32(G) < uint32(l<<(uint(0-base.I32_clz(H-l))%32)-H))
g:
	c = g << 2
	m.StepsLeft = b - 1
	h = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if e != F {
		goto l
	}
	if h != 0 {
		j = h
		s = e
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 != 0 {
		goto m
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+73)) = uint8(R)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	E = 1
	goto a
l:
	if h == 0 {
		goto n
	}
	z = h
	A = e
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == 0 {
		goto p
	}
	B = A
	C = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	N = 4
	O = B + N
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(O) < uint32(P+ar<<2) {
		B = O
		C = C + N
		goto q
	}
	Q = P
r:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	D = z
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		D = j
		goto b
	}
	t = s
	u = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	K = 4
	L = t + K
	if uint32(L) < uint32(s+J<<2) {
		t = L
		u = u + K
		goto s
	}
	D = j
	goto b
m:
	p = 0
	q = n & -2
	V = *(*int32)(unsafe.Add(a, uint32(q)+112))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+968))
	if Z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, V+832)
	a = m.M
	b = m.StepsLeft
	switch p {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 == 0 {
		U = 1
		*(*uint8)(unsafe.Add(a, uint32(o)+74)) = uint8(U)
		m.StepsLeft = b
		return 0
	}
	d = o & -2
	if d != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return 0
w:
	S = *(*int32)(unsafe.Add(a, uint32(d)+160))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = S + I
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = T - I
	goto x
y:
	if r == 0 {
		E = p
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = r
	s = ad
	goto h
i:
	goto y
c:
	r = 0
	goto i
d:
	if i != 0 {
		r = i
		goto i
	}
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, q)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	m.StepsLeft = b - 1
	ac = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	i = ac
	goto d
v:
	m.StepsLeft = b - 1
	ab = Fn1064(m, p, c)
	a = m.M
	b = m.StepsLeft
	i = ab
	goto d
u:
	m.StepsLeft = b - 1
	aa = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto d
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 == 0 {
		goto z
	}
	w = 0
	x = v & -2
	ag = *(*int32)(unsafe.Add(a, uint32(x)+112))
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+968))
	if ak != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, ag+832)
	a = m.M
	b = m.StepsLeft
	switch w {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(af)
	m.StepsLeft = b
	return 0
D:
	if y == 0 {
		E = w
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y
	A = ao
	goto o
j:
	goto D
e:
	y = 0
	goto j
f:
	if k != 0 {
		y = k
		goto j
	}
	if x == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, x)
	a = m.M
	b = m.StepsLeft
	goto e
A:
	m.StepsLeft = b - 1
	an = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	k = an
	goto f
C:
	m.StepsLeft = b - 1
	am = Fn1064(m, w, c)
	a = m.M
	b = m.StepsLeft
	k = am
	goto f
B:
	m.StepsLeft = b - 1
	al = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	k = al
	goto f
p:
	Q = A
	goto r
}
