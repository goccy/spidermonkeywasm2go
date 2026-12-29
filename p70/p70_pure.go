//go:build !arm64 && !amd64

package p70

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p69"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn368(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bj, q, ag, bk, c, r, bl, w, bm, bn, x, bo, bp, ah, bq int32
	var h, br, bs, ai, aj, bt, s, N, bu, ak, bv, O, bw, al, bx, P int32
	var am, y, an, Q, ao, ap, aq, z, ar, A, B, R, by, as, bz, at int32
	var bA, au, bB, S, av, C, aw, bC, ax, ay, az, aA, bD, bE, bF, aB int32
	var bG, bH, bI, aC, T, U, bJ, bK, bL, bM, t, aD, V, bN, bO, aE int32
	var bP, bQ, bR, bS, W, X, i, aF, D, aG, E, u, o, bT, aH, bU int32
	var aI, bV, aJ, aK, aL, aM, bW, bX, bY, bZ, j, l, b0, aN, b1, p int32
	var b2, aO, b3, aP, b4, aQ, b5, aR, F, aS, aT, b6, b7, b8, b9, Y int32
	var G, ca, cb, cc, cd, ce, d, cf, aU, cg, ch, Z, ci, cj, aV, aa int32
	var aW, aX, ab, ck, aY, n, H, aZ, I, k, cl, a0, cm, a1, cn, a2 int32
	var a3, a4, co, cp, cq, cr, a5, ac, cs, a6, ct, cu, ad, cv, cw, cx int32
	var a7, J, cy, v, a8, a9, cz, cA, ae, af, ba, bb, bc, cB, cC, bd int32
	var cD, cE, cF, cG, cH, cI, K, L, cJ, cK, cL, cM, e, f, be, cN int32
	var bf, bg int32
	var cO, cP, bh, cQ, cR, cS, bi, cT int64
	_ = cy
	g = 0
	bj = m.G0
	q = bj - 16
	m.G0 = q
	ag = q + 8
	bk = m.G0
	c = bk - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r == g {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if bm == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn&1 == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn197(m, 25338806, 81, 22761364)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	m.G0 = c + 48
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + 16
	if be < 0 {
		goto l
	}
	bf = be
m:
	if cN&1 != 0 {
		goto n
	}
	bg = -1
o:
	m.StepsLeft = b
	return bg
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(j)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = cL & 1
	f = cM
	goto a
b:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e = 1
	f = cK
	goto a
d:
	i = l0 - -64
	aF = W
	D = g
	aG = X
	E = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if o == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = u & 63
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = int32(uint32(u) >> 6)
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU+aI<<1))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT+(aH+bV)))))
	if aJ != 0 {
		j = aJ
		goto s
	}
	aK = aH
	aL = aI
t:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bW = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX+aL<<1))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bW+(aK+bY)))))
	j = bZ
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(l) < uint32(b0) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+72)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+74)))
	aE = bN*bO + aD
	bP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(bP) <= uint32(aE) {
		W = h
		X = V
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+aE))))
	if 2 <= uint32((bR+3)&255) {
		W = h
		X = V
		goto d
	}
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bS)
	e = 1
	f = h
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(U)+24))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK+T<<1))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+(aC+bL)))))
	t = U
	aD = bM
	V = T
	goto e
v:
	m.StepsLeft = b - 1
	Fn193(m, 4, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bI)
	e = g
	f = h
	goto a
y:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+76)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bH)
	goto b
i:
	P = r - base.B2i32(r != 0)
	if 536870912 <= uint32(P) {
		goto w
	}
	if r != 1 {
		goto z
	}
	ay = g
	az = 4
	aA = g
A:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bD != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ay
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = bE & 1
	f = bF
	goto a
D:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(br) <= uint32(h) {
		goto E
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + aj
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(bt+h))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if N == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ak = s & 63
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	O = int32(uint32(s) >> 6)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv+O<<1))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bu+(ak+bw)))))
	if al == 0 {
		aC = ak
		T = O
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	t = bx
	aD = al
	V = O
	goto e
h:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == 0 {
		goto D
	}
	W = g
	X = g
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(bo) <= uint32(x) {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + ah
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+x))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bs != 0 {
		goto x
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ai
	e = ai
	f = 0
	goto a
F:
	aC = s & 63
	T = int32(uint32(s) >> 6)
	goto f
z:
	am = P << 2
	m.StepsLeft = b - 1
	y = Fn1061(m, am)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto v
	}
	an = 1073741823
	Q = r + an
	ao = 3
	ap = Q & ao
	aq = Q & an
	if uint32(ao) <= uint32(aq-1) {
		goto G
	}
	av = g
H:
	C = av << 2
	aw = ap
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C+(w+4))))
	*(*int32)(unsafe.Add(a, uint32(C+y))) = bC
	ax = aw - 1
	if ax != 0 {
		C = C + 4
		aw = ax
		goto I
	}
J:
	ay = P
	az = y
	aA = aq
	goto A
G:
	z = g
	ar = g
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + y
	B = z + w
	R = 4
	by = *(*int32)(unsafe.Add(a, uint32(B+R)))
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	as = 8
	bz = *(*int32)(unsafe.Add(a, uint32(B+as)))
	*(*int32)(unsafe.Add(a, uint32(A+R))) = bz
	at = 12
	bA = *(*int32)(unsafe.Add(a, uint32(B+at)))
	*(*int32)(unsafe.Add(a, uint32(A+as))) = bA
	au = 16
	bB = *(*int32)(unsafe.Add(a, uint32(B+au)))
	*(*int32)(unsafe.Add(a, uint32(A+at))) = bB
	S = ar + R
	if Q&1073741820 != S {
		z = z + au
		ar = S
		goto K
	}
	if ap == 0 {
		goto J
	}
	av = S
	goto H
B:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto C
L:
	e = 0
	f = l
	goto a
r:
	aK = u & 63
	aL = int32(uint32(u) >> 6)
	goto t
g:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	aU = cf*(j&255) + G
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(cg) <= uint32(aU) {
		K = D
		L = E
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(ch+aU))))
	switch Z - 253 {
	case 0, 1:
		goto p
	case 2:
		K = D
		L = E
		goto c
	default:
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ci
	cO = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cP
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cj
	aV = Z - 120
	if uint32(aV&255) < 133 {
		goto M
	}
	aa = Z
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aW) < uint32(aX) {
		goto O
	}
	af = aa
	ba = D
	bb = j
	bc = E
P:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+75)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	bd = cB + cC*(af&255)
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(cD) <= uint32(bd) {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+bd))))
	if cF != 254 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bb)
	cT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = cT
	cG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = base.I32_wrap_i64(bi) & 1
	f = cI
	goto a
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = 1
	f = ce
	goto a
u:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + aN
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b1+l))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	if o == 0 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = p & 63
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = int32(uint32(p) >> 6)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+aQ<<1))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b3+(aP+b5)))))
	if aR != 0 {
		Y = aO
		G = aR
		goto S
	}
	F = aO
	aS = aQ
	aT = aP
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+aS<<1))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+(aT+b8)))))
	Y = F
	G = b9
S:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+76)))
	if ca != G {
		d = Y
		goto g
	}
	if G != j&255 {
		goto U
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32, int32, int32))(m, c+8, l0, u)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc == 1 {
		goto Q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = cd
	goto g
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = b2
	aS = int32(uint32(p) >> 6)
	aT = p & 63
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(j)
	e = 1
	f = l
	goto a
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cJ&1 != 0 {
		aF = l
		D = K
		aG = p
		E = L
		goto q
	}
	goto L
M:
	aa = aV
	goto N
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aY = aa
	n = aW
	H = j
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 1
	I = n + aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = I
	k = int32(*(*uint8)(unsafe.Add(a, uint32(n+ck))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if ab == 0 {
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a0 = k & 63
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	a1 = int32(uint32(k) >> 6)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm+a1<<1))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cl+(a0+cn)))))
	if a2 != 0 {
		a5 = a2
		goto X
	}
	a3 = a0
	a4 = a1
Y:
	co = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp+a4<<1))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(co+(a3+cq)))))
	a5 = cr
X:
	ac = aY & 255
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	a6 = a5 + ac*cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ct) <= uint32(a6) {
		K = n
		L = k
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(cu+a6))))
	switch ad - 253 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		K = n
		L = k
		goto c
	default:
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+73)))
	J = ad - 120
	cy = base.B2i32(uint32(J&255) < 133)
	if uint32(J&255) < 133 {
		goto ab
	}
	v = ad
ac:
	if uint32(J&255) < 133 {
		goto ad
	}
	if uint32(a7) < uint32(ac) {
		ae = H
		goto ae
	}
	a9 = v
af:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cz
	cR = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cS
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cA
	ae = a9
ae:
	if I != aX {
		aY = v
		n = I
		H = ae
		goto V
	}
	af = v
	ba = I - 1
	bb = ae
	bc = k
	goto P
W:
	a3 = k & 63
	a4 = int32(uint32(k) >> 6)
	goto Y
ad:
	if uint32(a7) < uint32(ac) {
		goto ag
	}
	a8 = v
ah:
	a9 = a8
	goto af
Z:
	e = 1
	f = n
	goto a
aa:
	bh = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(H)
	cQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = cQ
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = base.I32_wrap_i64(bh) & 1
	f = cx
	goto a
ab:
	v = J
	goto ac
ag:
	a8 = H
	goto ah
l:
	bf = -1
	goto m
n:
	bg = bf
	goto o
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, b9, d, i, ca, cb, cc, ar, cd, ce, cf, r, cg, ch, ci, cj int32
	var ck, cl, as, at, au, av, aw, ax, cm, cn, co, cp, y, cq, c, I int32
	var cr, J, f, cs, ct, s, ay, cu, cv, cw, cx, cy, cz, cA, cB, az int32
	var K, cC, cD, aA, cE, aB, L, cF, cG, aC, cH, cI, g, aD, N, cJ int32
	var aE, z, aF, cK, cL, aG, cM, cN, O, cO, cP, aH, cQ, cR, cS, cT int32
	var cU, aI, aJ, cV, aK, P, aL, aM, Q, aN, cW, cX, cY, cZ, R, aO int32
	var c0, c1, aP, aQ, S, c2, aR, c3, c4, c5, aS, c6, c7, c8, c9, da int32
	var db, T, l, dc, U, aT, aU, aV, aW, aX, aY, V, dd, de, aZ, a0 int32
	var W, X, A, n, df, a1, a2, dg, a3, a4, dh, a5, a6, a7, Y, B int32
	var C, a8, di, dj, dk, dl, dm, a9, ba, dn, t, bb, do, bc, Z, bd int32
	var o, aa, be, bf, bg, bh, bi, bj, ab, dp, dq, bk, bl, ac, ad, D int32
	var p, dr, bm, bn, ds, bo, bp, dt, bq, br, bs, ae, E, F, bt, du int32
	var dv, dw, dx, dy, bu, af, bv, dz, dA, bw, bx, dB, by, ag, dC, bz int32
	var dD, bA, dE, dF, dG, dH, ah, dI, ai, bB, aj, dJ, ak, bC, dK, bD int32
	var al, dL, bE, bF, dM, dN, bG, bH, bI, dO, e, dP, bJ, dQ, dR, G int32
	var dS, bK, dT, dU, am, dV, dW, bL, dX, bM, bN, dY, dZ, bO, d0, d1 int32
	var d2, d3, d4, d5, d6, h, d7, d8, an, d9, ea, bP, ao, eb, ec, ed int32
	var ee, bQ, bR, ef, ap, bS, u, bT, bU, bV, bW, bX, v, bY, bZ, b0 int64
	var eg, w, b1, b2, b3, b4, b5, x, b6, b7, b8, j, eh, q, aq, ei int64
	var ej, ek int64
	var k float64
	_, _, _ = ce, ch, eb
	H = 0
	b9 = m.G0
	d = b9 - 32
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	if i != 0 {
		goto k
	}
l:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ee != -506806140923 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	at = 12
	au = l0 + at
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl
	av = d + at
	aw = l2 + 16
	ax = *(*int32)(unsafe.Add(a, uint32(aw+l1<<3)))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax != cm {
		goto n
	}
o:
	if l1 != 0 {
		goto p
	}
	y = 8637704
q:
	cq = m.G0
	c = cq - 96
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + 12
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cr
	if I != 0 {
		f = I
		goto h
	}
	m.StepsLeft = b - 1
	J = Fn1631(m, l0, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = J
	if J != 0 {
		f = J
		goto h
	}
	h = 0
c:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	m.G0 = c + 96
	if h == 0 {
		an = H
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -498216206336
	an = 1
i:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	bP = an
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ao != 0 {
		goto s
	}
t:
	m.G0 = d + 32
	m.StepsLeft = b
	return bP
k:
	ca = 8467427
	cb = 8453647
	cc = d + 16
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cd) <= uint32(ar) {
		goto u
	}
v:
	ce = 4
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+4))))
	r = cf + ar*40
	cg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(ca))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+4)), uint32(cb))
	ch = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(cc))
	ci = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+32)), uint32(ci))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+24)), uint32(cg))
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	ck = cj + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(ck))
	goto l
u:
	m.StepsLeft = b - 1
	Fn5250(m, i)
	a = m.M
	b = m.StepsLeft
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8467427
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, d, 1)
	a = m.M
	b = m.StepsLeft
	bP = H
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	m.StepsLeft = b - 1
	cn = Fn6852(m, l0, d+28, 43, av)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if cn == 0 {
		an = H
		goto i
	}
	goto o
p:
	y = aw
	goto q
h:
	bQ = *(*int64)(unsafe.Add(a, uint32(y)))
	if bQ&-17179869184 == -532575944704 {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	s = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+56)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+348))
	if s != cw {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ay)+1112))
	if cx != 0 {
		goto x
	}
	ap = bQ
y:
	if ap&-4294967296 != -498216206336 {
		goto a
	}
	g = base.I32_wrap_i64(ap)
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if cJ != 25358736 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = aE - 16
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aF != cK {
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cL&128 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(aG)+968))
	if cM != 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	O = *(*int32)(unsafe.Add(a, uint32(cN+56)))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+872))
	if aD != cO {
		goto z
	}
	aK = z
	P = aF
	aL = aE
A:
	if P == 0 {
		goto B
	}
	aM = P
	Q = aL
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int64)(unsafe.Add(a, uint32(Q)))
	if bS&-4294967296 != -498216206336 {
		goto b
	}
	aN = base.I32_wrap_i64(bS)
	cW = *(*int32)(unsafe.Add(a, uint32(aN)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY != 25358736 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	R = cZ - 16
	aO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if base.B2i32(aO != c0)|base.B2i32(uint32(aO) < 2) != 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if c1&128 != 0 {
		goto b
	}
	aP = aM - 1
	if aP != 0 {
		aM = aP
		Q = Q + 8
		goto C
	}
B:
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	bd = 0
	o = c + 24
	aa = (bd - base.I32_clz(base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(Z), float64(2.6666666666666665)))-1)) & 31
	if uint32(aa) <= 23 {
		goto D
	}
	ab = 8
E:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(dq&-1048576)))
	bl = 32 - ab
	ac = int32(4) << (uint(bl) % 32)
	ad = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(bl)%32)), float64(2.6666666666666665)))
	D = (int32(int64(ac)+int64(ad*24)) + 23) & -8
	if base.B2i32(bk == 0)|base.B2i32(1024 < uint32(D)) != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = bm + D
	if uint32(dr) < uint32(bn) {
		goto F
	}
	bq = bm
	br = bn
G:
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	ae = bq
H:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int64)(unsafe.Add(a, uint32(E)+288))
	b1 = 26
	b2 = *(*int64)(unsafe.Add(a, uint32(E)+280))
	b3 = 23
	b4 = b2<<(uint(b3)%64) ^ b2
	b5 = 17
	x = int64(uint64(w)>>(uint(b1)%64)) ^ int64(uint64(b4)>>(uint(b5)%64)) ^ w ^ b4
	*(*int64)(unsafe.Add(a, uint32(E)+280)) = x
	b6 = w ^ w<<(uint(b3)%64)
	b7 = int64(uint64(b6)>>(uint(b5)%64)) ^ int64(uint64(x)>>(uint(b1)%64)) ^ b6 ^ x
	*(*int64)(unsafe.Add(a, uint32(E)+288)) = b7
	F = ae + ad*24
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = x + b7
	*(*int64)(unsafe.Add(a, uint32(F))) = x + w
	bt = F + 16
	if ac != 0 {
		goto I
	}
J:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(du+16))) = base.I64_extend_i32_u(bt)
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(dv+24))) = base.I64_extend_i32_u(ae)
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	b8 = -541165879296
	*(*int64)(unsafe.Add(a, uint32(dw+40))) = base.I64_extend_i32_u(ad) | b8
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(dx+56))) = base.I64_extend_i32_u(ab) | b8
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(dy+80))) = base.I64_extend_i32_u(F)
	bu = 1
K:
	if bu == 0 {
		h = bd
		goto c
	}
	if Z == 0 {
		goto j
	}
	af = 0
	bv = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+af)))
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	j = *(*int64)(unsafe.Add(a, uint32(bw)))
	eh = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eh
	if j&-4294967296 == -489626271744 {
		goto M
	}
	if 18446743528248705023 < uint64(j) {
		q = j
		goto e
	}
	k = base.F64_reinterpret_i64(j)
	ag = 0
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == ag)|base.B2i32(9218868437227405311 < uint64(j&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == ag)|base.F64_ne(k, base.F64_trunc(k))) == ag {
		goto N
	}
	if base.F64_eq(k, k) != 0 {
		q = j
		goto e
	}
	q = 9221120237041090560
e:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	m.StepsLeft = b - 1
	dC = Fn1607(m, f, l0, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		goto O
	}
	h = 0
	goto c
w:
	h = f
	goto c
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	h = d6
	goto c
a:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 44
	aq = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25362028
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	al = 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + al
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 72
	ei = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ei
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bE = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + bE
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(c)+92)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ej | -498216206336
	bF = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	bG = dN + 1048
	bH = 16
	bI = 24
	dO = m.G0
	e = dO - 32
	m.G0 = e
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + bE
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dP
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dQ = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+al)))
	G = *(*int32)(unsafe.Add(a, uint32(dR)+844))
	dS = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	Fn6985(m, e+bI, G, l0, dS)
	a = m.M
	b = m.StepsLeft
	bK = e + bH
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if dT != 0 {
		goto P
	}
	bN = 0
	m.StepsLeft = b - 1
	dY = Fn6640(m, l0, bJ+72, bG, bK)
	a = m.M
	b = m.StepsLeft
	if dY == bN {
		bO = bN
		goto Q
	}
R:
	m.StepsLeft = b - 1
	dZ = Fn5157(m, l0, bK, c+bH, c+bI, c+al, 0)
	a = m.M
	b = m.StepsLeft
	bO = dZ
Q:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	m.G0 = e + 32
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if bO == 0 {
		h = bD
		goto c
	}
	goto d
x:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+1636))
	m.StepsLeft = b - 1
	Fn6985(m, c+24, s, l0, cA)
	a = m.M
	b = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cB == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if az&24 != 0 {
		goto a
	}
	K = int32(uint32(az) >> 8)
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	aA = int32(uint32(cD)>>6) & 31
	if uint32(K) < uint32(aA) {
		goto S
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aB = cE + (K-aA)<<3
T:
	bR = *(*int64)(unsafe.Add(a, uint32(aB)))
	if bR&-4294967296 != -498216206336 {
		goto a
	}
	L = base.I32_wrap_i64(bR)
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aC = *(*int32)(unsafe.Add(a, uint32(cG)))
	if base.B2i32(aC != 25515568)&base.B2i32(aC != 25515592) != 0 {
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if cH&96 != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L+24)))
	if cI != 812 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(y)))
	ap = ef
	goto y
S:
	aB = s + K<<3 + 16
	goto T
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c2 != 25377296 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aR)+1096))
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+56)))
	aS = *(*int32)(unsafe.Add(a, uint32(c5)+348))
	if aS == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c6 != aS {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if c7&15 != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	T = 0
	l = c + 24
	dc = *(*int32)(unsafe.Add(a, uint32(g+48)))
	U = (T - base.I32_clz(base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(dc), float64(2.6666666666666665)))-1)) & 31
	if uint32(U) <= 23 {
		goto W
	}
	V = 8
X:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int32)(unsafe.Add(a, uint32(de&-1048576)))
	a0 = 32 - V
	W = int32(4) << (uint(a0) % 32)
	X = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(a0)%32)), float64(2.6666666666666665)))
	A = (int32(int64(W)+int64(X*24)) + 23) & -8
	if base.B2i32(aZ == 0)|base.B2i32(1024 < uint32(A)) != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = a1 + A
	if uint32(df) < uint32(a2) {
		goto Y
	}
	a5 = a1
	a6 = a2
Z:
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	Y = a5
aa:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = *(*int64)(unsafe.Add(a, uint32(B)+288))
	bT = 26
	bU = *(*int64)(unsafe.Add(a, uint32(B)+280))
	bV = 23
	bW = bU<<(uint(bV)%64) ^ bU
	bX = 17
	v = int64(uint64(u)>>(uint(bT)%64)) ^ int64(uint64(bW)>>(uint(bX)%64)) ^ u ^ bW
	*(*int64)(unsafe.Add(a, uint32(B)+280)) = v
	bY = u ^ u<<(uint(bV)%64)
	bZ = int64(uint64(bY)>>(uint(bX)%64)) ^ int64(uint64(v)>>(uint(bT)%64)) ^ bY ^ v
	*(*int64)(unsafe.Add(a, uint32(B)+288)) = bZ
	C = Y + X*24
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = v + bZ
	*(*int64)(unsafe.Add(a, uint32(C))) = v + u
	a8 = C + 16
	if W != 0 {
		goto ab
	}
ac:
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(di+16))) = base.I64_extend_i32_u(a8)
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(dj+24))) = base.I64_extend_i32_u(Y)
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	b0 = -541165879296
	*(*int64)(unsafe.Add(a, uint32(dk+40))) = base.I64_extend_i32_u(X) | b0
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(dl+56))) = base.I64_extend_i32_u(V) | b0
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(dm+80))) = base.I64_extend_i32_u(C)
	a9 = 1
ad:
	if a9 == 0 {
		h = T
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if ba == 0 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g+24)))
	t = dn
	bb = ba
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = *(*int64)(unsafe.Add(a, uint32(t)))
	if eg != -506806140922 {
		goto af
	}
ag:
	bc = bb - 1
	if bc != 0 {
		t = t + 24
		bb = bc
		goto ae
	}
	goto d
z:
	cP = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if cP == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if aH == 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if cQ != aH {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[2])))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.StepsLeft = b - 1
	Fn6986(m, c+24, g, cT|4)
	a = m.M
	b = m.StepsLeft
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cU != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = aI - 16
	cV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	P = cV
	aL = aI
	goto A
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[2])))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	m.StepsLeft = b - 1
	Fn6986(m, c+24, g, da|4)
	a = m.M
	b = m.StepsLeft
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if db != 0 {
		goto a
	}
	goto V
W:
	aT = 32
	aU = 1
	aV = -1
	aW = aT - base.I32_clz(int32(int64(aV<<(uint(U)%32))^int64(aV)))
	if uint32(aW) <= uint32(aU) {
		goto ah
	}
	aX = aW
ai:
	if U != 0 {
		goto aj
	}
	aY = 31
ak:
	V = aY
	goto X
ah:
	aX = aU
	goto ai
aj:
	aY = aT - aX
	goto ak
g:
	m.StepsLeft = b - 1
	a7 = Fn3406(m, dd+996, A, base.B2i32(aZ != 0))
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		Y = a7
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	goto ad
Y:
	m.StepsLeft = b - 1
	dg = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if dg != 99 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = a3 + A
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(dh) < uint32(a4) {
		goto g
	}
	a5 = a3
	a6 = a4
	goto Z
ab:
	base.MemoryFill(m, a8, int32(0), W)
	goto ac
af:
	m.StepsLeft = b - 1
	do = Fn1607(m, f, l0, t, t+8)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		h = T
		goto c
	}
	goto ag
D:
	be = 32
	bf = 1
	bg = -1
	bh = be - base.I32_clz(int32(int64(bg<<(uint(aa)%32))^int64(bg)))
	if uint32(bh) <= uint32(bf) {
		goto al
	}
	bi = bh
am:
	if aa != 0 {
		goto an
	}
	bj = 31
ao:
	ab = bj
	goto E
al:
	bi = bf
	goto am
an:
	bj = be - bi
	goto ao
f:
	m.StepsLeft = b - 1
	bs = Fn3406(m, dp+996, D, base.B2i32(bk != 0))
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		ae = bs
		goto H
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bu = 0
	goto K
F:
	m.StepsLeft = b - 1
	ds = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if ds != 99 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = bo + D
	dt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(dt) < uint32(bp) {
		goto f
	}
	bq = bo
	br = bp
	goto G
I:
	base.MemoryFill(m, bt, int32(0), ac)
	goto J
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	dD = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dD == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if 4294967293 < uint32(bA-33) {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f+48)))
	dF = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if base.F64_lt(base.F64_convert_i32_u(dE), base.F64_mul(base.F64_convert_i32_u(dF), float64(0.25))) == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dG = Fn1629(m, c+24, l0, bA+1)
	a = m.M
	b = m.StepsLeft
	if dG != 0 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= dH {
		goto ap
	}
aq:
	goto d
M:
	bx = base.I32_wrap_i64(j)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dB&8 != 0 {
		q = j
		goto e
	}
	m.StepsLeft = b - 1
	by = Fn6706(m, l0, bx)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		q = base.I64_extend_i32_u(by) | -489626271744
		goto e
	}
	h = 0
	goto c
N:
	q = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(k)) | -541165879296
	goto e
O:
	bz = bv - 1
	if bz == 0 {
		goto j
	}
	af = af + 8
	bv = bz
	goto L
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ah = l0 + 1104
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ah == dI {
		goto ar
	}
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aj = l0 + 1128
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aj == dJ {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ai + 3936
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+3940)) = ah
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ak + 3816
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bC
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+3820)) = aj
	goto au
P:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	am = int32(uint32(dU) >> 8)
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	bL = int32(uint32(dW)>>6) & 31
	if uint32(am) < uint32(bL) {
		goto av
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bM = dX + (am-bL)<<3
aw:
	ek = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ek
	goto R
av:
	bM = G + am<<3 + 16
	goto aw
s:
	eb = 8
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	ed = ec - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ao)+8)), uint32(ed))
	goto t
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, e, c, by, E, bz, bA, n, P, Q, R, au, av, aw, ax, ay int32
	var S, y, T, az, z, F, G, aA, U, V, W, H, o, i, bB, aB int32
	var aC, X, p, q, aD, bC, aE, I, aF, bD, Y, aG, bE, aH, aI, aJ int32
	var bF, Z, aK, bG, aL, aM, bH, bI, bJ, bK, bL, bM, bN, r, A, aN int32
	var bO, aO, bP, aP, aQ, bQ, aa, aR, ab, bR, aS, bS, ac, ad, aT, ae int32
	var aU, aV, d, s, aW, bT, aX, af, t, u, aY, bU, aZ, J, a0, bV int32
	var ag, a1, bW, a2, a3, a4, bX, ah, a5, bY, a6, a7, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, a8, a9, ai, b7, ba, v, b8, aj, b9, ak, j, al int32
	var bb, ca, k, f, bc, cb, cc, am, cd, ce, cf, cg, ch, ci, cj, ck int32
	var B, bd, be, cl, K, bf, cm, cn, g, bg, co, cp, an, cq, cr, cs int32
	var ct, cu, cv, cw, cx, C, cy, h, bh, cz, cA, ao, cB, cC, cD, cE int32
	var cF, cG, cH, cI, D, cJ, cK, ap, bi, cL, cM, cN, cO, bj, l, bk int32
	var aq, w, x, bl, cP, bm, L, bn, cQ, ar, bo, cR, bp, bq, br, cS int32
	var as, bs, cT, bt, bu, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, bv, c9, N, da, bw, db, O, dc, bx int32
	var dd, de int64
	at = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	by = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(by) < uint32(E+bz) {
		goto o
	}
	aj = E
p:
	if aj != 0 {
		goto q
	}
r:
	bx = 1
s:
	m.G0 = c - -64
	m.StepsLeft = b
	return bx
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bw = 0
	db = m.G0
	O = db - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	m.StepsLeft = b - 1
	dc = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = dc
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c9 = m.G0
	N = c9 - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	m.StepsLeft = b - 1
	da = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = da
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = 0
	goto s
o:
	bA = m.G0
	n = bA - 16
	m.G0 = n
	P = 1
	if E != P {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if S == 28 {
		ad = P
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if y == 0 {
		goto x
	}
	if 38347922 < uint32(y) {
		v = 0
		goto c
	}
	T = 1
	az = y * 56
	z = S
	F = y
	G = y<<(uint(T)%32) | base.B2i32(27 < uint32(T<<(uint(0-base.I32_clz(az-T))%32)-az))
j:
	aA = 0
	m.StepsLeft = b - 1
	U = Fn1061(m, G*28)
	a = m.M
	b = m.StepsLeft
	if U == aA {
		v = aA
		goto c
	}
	if F == 0 {
		ac = z
		goto k
	}
	V = z
	W = F
	H = at
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = H + U
	i = z + H
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	aB = 4
	aC = o + aB
	X = *(*int32)(unsafe.Add(a, uint32(i+aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = X
	if X == 0 {
		r = V
		A = W
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(X&-1048576)))
	if p == 0 {
		r = V
		A = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aC
	q = p + 128
	aD = n + 12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if bC != 1 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+256))
	aF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aF != 0 {
		goto z
	}
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if aJ != 0 {
		goto B
	}
C:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if bH != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(bK) < uint32(bL) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 20)
	a = m.M
	b = m.StepsLeft
d:
	bM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = bN
	A = bM
l:
	aN = 8
	bO = *(*int32)(unsafe.Add(a, uint32(i+aN)))
	*(*int32)(unsafe.Add(a, uint32(o+aN))) = bO
	aO = 12
	bP = *(*int32)(unsafe.Add(a, uint32(i+aO)))
	*(*int32)(unsafe.Add(a, uint32(o+aO))) = bP
	aP = 16
	dd = *(*int64)(unsafe.Add(a, uint32(i+aP)))
	*(*int64)(unsafe.Add(a, uint32(o+aP))) = dd
	aQ = 24
	bQ = *(*int32)(unsafe.Add(a, uint32(i+aQ)))
	*(*int32)(unsafe.Add(a, uint32(o+aQ))) = bQ
	aa = 28
	aR = r + A*aa
	if uint32(i+aa) < uint32(aR) {
		V = r
		W = A
		H = H + aa
		goto y
	}
	if A == 0 {
		goto F
	}
	ab = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bR = Fn1732(m, ab)
	a = m.M
	b = m.StepsLeft
	aS = 28
	if uint32(bR+aS) < uint32(aR) {
		ab = ab + aS
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l4)))
	ac = bS
k:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l4))) = U
H:
	v = 1
c:
	m.G0 = n + 16
	if v == 0 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aj = b8
	goto p
i:
	aT = 0
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad*28)
	a = m.M
	b = m.StepsLeft
	if ae == aT {
		v = aT
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aU == 0 {
		goto m
	}
	aV = 28
	d = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ae + d
	aW = d + 28
	bT = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	aX = s + 4
	af = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = af
	if af == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aX
	u = t + 128
	aY = n + 8
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if bU != 1 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	J = *(*int32)(unsafe.Add(a, uint32(t)+256))
	a0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if a0 != 0 {
		goto J
	}
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if a4 != 0 {
		goto L
	}
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if bZ != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(b2) < uint32(b3) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, t, 20)
	a = m.M
	b = m.StepsLeft
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b5
	de = *(*int64)(unsafe.Add(a, uint32(d+44)))
	*(*int64)(unsafe.Add(a, uint32(s+16))) = de
	b6 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	*(*int32)(unsafe.Add(a, uint32(s+24))) = b6
	if uint32(d+56) < uint32(aU*aV+aV) {
		d = aW
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if a8 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = a9
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b7 = Fn1732(m, ai)
	a = m.M
	b = m.StepsLeft
	ba = 28
	if uint32(b7+ba) < uint32(a9+a8*28) {
		ai = ai + ba
		goto P
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae
	goto H
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	R = Q + E
	if base.B2i32(uint32(R) < uint32(Q))|base.B2i32(38347922 < uint32(R)) != 0 {
		v = 0
		goto c
	}
	au = 0
	av = (au - base.I32_clz(R*28-1)) & 31
	if uint32(av) < 5 {
		v = au
		goto c
	}
	aw = 28
	ax = base.I32_div_u_s(int32(1)<<(uint(av)%32), aw)
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ay != aw {
		z = ay
		F = Q
		G = ax
		goto j
	}
	ad = ax
	goto i
x:
	z = S
	F = 0
	G = P
	goto j
Q:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Y = bD
	aG = aF << 2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(aE-bE) <= 1048575 {
		goto d
	}
	aH = 4
	aI = aG - aH
	if aI != 0 {
		Y = Y + aH
		aG = aI
		goto R
	}
	goto A
B:
	bF = *(*int32)(unsafe.Add(a, uint32(I)+80))
	Z = bF
	aK = aJ << 2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aE-bG) <= 1048575 {
		goto d
	}
	aL = 4
	aM = aK - aL
	if aM != 0 {
		Z = Z + aL
		aK = aM
		goto S
	}
	goto C
D:
	m.StepsLeft = b - 1
	bI = Fn1535(m, q, p+156)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto Q
	}
	goto E
F:
	ac = r
	goto k
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ag = bV
	a1 = a0 << 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(aZ-bW) <= 1048575 {
		goto a
	}
	a2 = 4
	a3 = a1 - a2
	if a3 != 0 {
		ag = ag + a2
		a1 = a3
		goto U
	}
	goto K
L:
	bX = *(*int32)(unsafe.Add(a, uint32(J)+80))
	ah = bX
	a5 = a4 << 2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(aZ-bY) <= 1048575 {
		goto a
	}
	a6 = 4
	a7 = a5 - a6
	if a7 != 0 {
		ah = ah + a6
		a5 = a7
		goto V
	}
	goto M
N:
	m.StepsLeft = b - 1
	b0 = Fn1535(m, u, t+156)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto T
	}
	goto O
q:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ak = l0 + 12
	j = l0 + 24
	al = at
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bb
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ca
	k = b9 + al
	f = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if f != 0 {
		goto X
	}
	be = bb
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e + -28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cl
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K != -1 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = e + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e + -16
	g = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if g != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = e + -52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + -40
	h = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if h != 0 {
		goto ad
	}
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ap = cK + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ap
	if ap == 0 {
		goto t
	}
	bi = 24
	cL = *(*int32)(unsafe.Add(a, uint32(k+bi)))
	cM = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	cO = *(*int32)(unsafe.Add(a, uint32(l4)))
	bj = 28
	l = cO + ap*bj
	*(*int32)(unsafe.Add(a, uint32(l-bj))) = be
	bk = l - bi
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq
	if aq == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(aq&-1048576)))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bk
	x = w + 128
	bl = e + -4
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if cP != 1 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	L = *(*int32)(unsafe.Add(a, uint32(w)+256))
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bn != 0 {
		goto af
	}
ag:
	br = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if br != 0 {
		goto ah
	}
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if cU != 0 {
		goto aj
	}
n:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(cX) < uint32(cY) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, w, 20)
	a = m.M
	b = m.StepsLeft
b:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l-20))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l-4))) = cL
	*(*int32)(unsafe.Add(a, uint32(l-8))) = cM
	*(*uint8)(unsafe.Add(a, uint32(l-12))) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(l-16))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	bv = al + 28
	if aj*28 != bv {
		al = bv
		goto W
	}
	goto r
X:
	if f&-268435456 == 268435456 {
		goto ak
	}
	am = f & -268238848
	if am != 537001984 {
		goto al
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[4])))
	B = ci + f&65535<<2
e:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bd
	be = bd
	goto Y
ak:
	bc = f & 268435455
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cb) <= uint32(bc) {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = cc + bc<<2
	goto e
am:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[4])))
	B = ck + f&255<<2 + 17408
	goto e
al:
	if am == 536936448 {
		cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[4])))
		B = cg + f&255<<2 + 16384
		goto e
	}
	if am != 536870912 {
		goto am
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	B = ce + f&65535<<2
	goto e
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bf) <= uint32(K) {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+K<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cn
	goto aa
ab:
	if g&-268435456 == 268435456 {
		goto an
	}
	an = g & -268238848
	if an != 537001984 {
		goto ao
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[4])))
	C = cv + g&65535<<2
f:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cy
	goto ac
an:
	bg = g & 268435455
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(co) <= uint32(bg) {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = cp + bg<<2
	goto f
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[4])))
	C = cx + g&255<<2 + 17408
	goto f
ao:
	if an == 536936448 {
		cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[4])))
		C = ct + g&255<<2 + 16384
		goto f
	}
	if an != 536870912 {
		goto ap
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	C = cr + g&65535<<2
	goto f
ad:
	if h&-268435456 == 268435456 {
		goto aq
	}
	ao = h & -268238848
	if ao != 537001984 {
		goto ar
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[4])))
	D = cG + h&65535<<2
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cJ
	goto ae
aq:
	bh = h & 268435455
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cz) <= uint32(bh) {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = cA + bh<<2
	goto g
as:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[4])))
	D = cI + h&255<<2 + 17408
	goto g
ar:
	if ao == 536936448 {
		cD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[4])))
		D = cE + h&255<<2 + 16384
		goto g
	}
	if ao != 536870912 {
		goto as
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	D = cC + h&65535<<2
	goto g
at:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ar = cQ
	bo = bn << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(bm-cR) <= 1048575 {
		goto b
	}
	bp = 4
	bq = bo - bp
	if bq != 0 {
		ar = ar + bp
		bo = bq
		goto au
	}
	goto ag
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(L)+80))
	as = cS
	bs = br << 2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bm-cT) <= 1048575 {
		goto b
	}
	bt = 4
	bu = bs - bt
	if bu != 0 {
		as = as + bt
		bs = bu
		goto av
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	cV = Fn1535(m, x, w+156)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		goto at
	}
	goto n
	goto n
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, c, aO, aP, bS, bT, P, t, aQ, bU, h, aR, Q, bV, g, bW int32
	var aS, bX, R, aT, S, bY, k, l, bZ, i, D, b0, aU, aV, T, b1 int32
	var aW, aX, b2, aY, aZ, U, b3, a0, a1, V, E, a2, W, a3, X, b4 int32
	var n, b5, b6, Y, a4, Z, b7, o, p, b8, j, F, b9, a5, a6, aa int32
	var ca, a7, a8, cb, a9, ba, ab, cc, bb, bc, ac, G, bd, be, bf, cd int32
	var u, bg, ce, bh, cf, cg, ch, ci, bi, bj, cj, ck, cl, ad, ae, cm int32
	var bk, bl, bm, af, ag, v, cn, bn, bo, co, ah, bp, cp, w, H, cq int32
	var ai, cr, cs, ct, cu, cv, cw, cx, cy, cz, bq, cA, br, cB, cC, cD int32
	var bs, bt, d, aj, cE, ak, x, bu, al, q, bv, cF, cG, bw, am, an int32
	var ao, bx, cH, cI, cJ, cK, cL, ap, y, cM, by, bz, cN, aq, bA, cO int32
	var z, I, cP, ar, cQ, cR, cS, cT, cU, cV, cW, cX, cY, bB, cZ, bC int32
	var c0, c1, c2, as, at, bD, e, au, c3, av, A, bE, aw, r, bF, c4 int32
	var c5, bG, ax, ay, az, bH, c6, c7, c8, c9, da, db, dc, aA, aB, bI int32
	var f, bJ, dd, aC, B, bK, aD, s, bL, de, df, bM, aE, aF, aG, bN int32
	var dg, dh, di, dj, dk, dl, aH, dm, dn, J, do, dp, K, dq, dr, ds int32
	var dt, aI, aJ, aK int32
	var aL, bO, L, C, du, N, aM, O, bP, aN, bQ, dv int64
	bR = m.G0
	c = bR - 96
	m.G0 = c
	if l1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aO = l2 + 16
	aL = *(*int64)(unsafe.Add(a, uint32(aO)))
	bO = aL & -4294967296
	if bO == -498216206336 {
		goto B
	}
	if aL&-17179869184 == -532575944704 {
		goto C
	}
	m.StepsLeft = b - 1
	bT = Fn6871(m, l0, aO)
	a = m.M
	b = m.StepsLeft
	P = bT
D:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = P
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aQ
	if P == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 48
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bU
	if l1 == 1 {
		goto A
	}
	h = c + 68
	aR = l2 + 24
	L = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	C = L & -4294967296
	if C <= -489626271745 {
		goto F
	}
	if C == -485331304448 {
		goto G
	}
	if C != -489626271744 {
		goto g
	}
	Y = base.I32_wrap_i64(L)
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a4&8 == 0 {
		goto H
	}
	o = a4
	p = Y
I:
	if o&512 == 0 {
		u = p
		goto e
	}
	if o&2048 != 0 {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if o&64 != 0 {
		goto K
	}
	j = b8
L:
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if o&1024 != 0 {
		goto M
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	a9 = (cb + 208) & 255
	if uint32(F) < 2 {
		G = a9
		goto h
	}
	ba = a9
	ab = j + 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	bb = ba*10 + (cc+208)&255
	bc = ab + 2
	if uint32(bc) < uint32(j+F<<1) {
		ba = bb
		ab = bc
		goto N
	}
	ac = bb
O:
	if ac < 0 {
		u = p
		goto e
	}
	G = ac
h:
	bd = 1
	u = G<<(uint(bd)%32) | bd
e:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
r:
	bg = c + 80
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8 | 4
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	bh = c + 24
	cf = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	bi = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if bi != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	cj = Fn7007(m, l0, bg, h, bh)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto s
	}
	J = 0
i:
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	K = J
j:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aI = K
	aJ = dt
	aK = ds
t:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	m.G0 = c + 96
	m.StepsLeft = b
	return aI
B:
	P = base.I32_wrap_i64(aL)
	goto D
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if bO == -532575944704 {
		goto R
	}
	aP = 8529440
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 72
	aI = 0
	aJ = bS
	aK = l0 + 12
	goto t
R:
	aP = 8480040
	goto S
E:
	aI = 0
	aJ = aQ
	aK = t
	goto t
G:
	u = base.I32_wrap_i64(L) | 4
	goto e
g:
	m.StepsLeft = b - 1
	cd = Fn6727(m, l0, aR, h)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		goto r
	}
	K = 0
	goto j
T:
	be = base.I32_wrap_i64(L)
	if be < 0 {
		goto g
	}
	bf = 1
	u = be<<(uint(bf)%32) | bf
	goto e
F:
	if C == -541165879296 {
		goto T
	}
	if C != -498216206336 {
		goto g
	}
	Q = 0
	bV = m.G0
	g = bV - 16
	m.G0 = g
	du = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bW
	aS = g + 8
	m.StepsLeft = b - 1
	bX = Fn6869(m, l0, 3, aS)
	a = m.M
	b = m.StepsLeft
	if bX == Q {
		n = Q
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aM = N & -4294967296
	if aM != -541165879296 {
		goto U
	}
	a3 = base.I32_wrap_i64(N)
	if a3 < 0 {
		goto u
	}
	X = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3<<(uint(X)%32) | X
	n = X
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	m.G0 = g + 16
	if n != 0 {
		goto r
	}
	K = 0
	goto j
u:
	m.StepsLeft = b - 1
	b4 = Fn6727(m, l0, aS, h)
	a = m.M
	b = m.StepsLeft
	n = b4
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_wrap_i64(N) | 4
	n = 1
	goto a
U:
	if aM == -485331304448 {
		goto V
	}
	if aM != -489626271744 {
		goto u
	}
	R = base.I32_wrap_i64(N)
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if aT&8 == 0 {
		goto W
	}
	k = aT
	l = R
X:
	if k&512 == 0 {
		W = l
		goto v
	}
	if k&2048 != 0 {
		goto Y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k&64 != 0 {
		goto Z
	}
	i = bZ
aa:
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if k&1024 != 0 {
		goto ab
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aY = (b2 + 208) & 255
	if uint32(D) < 2 {
		E = aY
		goto k
	}
	aZ = aY
	U = i + 2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	a0 = aZ*10 + (b3+208)&255
	a1 = U + 2
	if uint32(a1) < uint32(i+D<<1) {
		aZ = a0
		U = a1
		goto ac
	}
	V = a0
ad:
	if V < 0 {
		W = l
		goto v
	}
	E = V
k:
	a2 = 1
	W = E<<(uint(a2)%32) | a2
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	n = 1
	goto a
W:
	m.StepsLeft = b - 1
	S = Fn6706(m, l0, R)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		n = Q
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	k = bY
	l = S
	goto X
Y:
	E = int32(uint32(k) >> 16)
	goto k
Z:
	i = l + 8
	goto aa
ab:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aU = (b0 - 48) & 255
	if uint32(D) < 2 {
		E = aU
		goto k
	}
	aV = aU
	T = i + 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aW = aV*10 + (b1-48)&255
	aX = T + 1
	if uint32(aX) < uint32(i+D) {
		aV = aW
		T = aX
		goto ae
	}
	V = aW
	goto ad
H:
	m.StepsLeft = b - 1
	Z = Fn6706(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
		o = b7
		p = Z
		goto I
	}
	K = 0
	goto j
J:
	G = int32(uint32(o) >> 16)
	goto h
K:
	j = p + 8
	goto L
M:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a5 = (b9 - 48) & 255
	if uint32(F) < 2 {
		G = a5
		goto h
	}
	a6 = a5
	aa = j + 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a7 = a6*10 + (ca-48)&255
	a8 = aa + 1
	if uint32(a8) < uint32(j+F) {
		a6 = a7
		aa = a8
		goto af
	}
	ac = a7
	goto O
s:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if cl == 0 {
		goto ag
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ae
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cm
	bk = int32(uint32(ad) >> 3)
	bl = bk&1 | ad&2
	bm = ad & 384
	if bm != 0 {
		goto ah
	}
	af = bk&4 | bl | 256
ai:
	if bm == 0 {
		goto aj
	}
	ap = 0
	m.StepsLeft = b - 1
	y = Fn1181(m, l0, 3, ap, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = y
	if y == ap {
		aH = ae
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	by = cM - 16
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if 4 <= uint32(bz) {
		goto ak
	}
	bC = by
al:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 3
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int64)(unsafe.Add(a, uint32(c1))) = base.I64_extend_i32_u(af) | -541165879296
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if c2 == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+92))
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if at != 0 {
		goto am
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = -523986010112
x:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if dc == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aB != 0 {
		goto an
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int64)(unsafe.Add(a, uint32(dl)+16)) = -523986010112
b:
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+92)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dv | -498216206336
	aH = 1
w:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	J = aH
	goto i
ao:
	m.StepsLeft = b - 1
	ck = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bg, h, bh)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto s
	}
	J = 0
	goto i
P:
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if bj != 0 {
		goto ao
	}
	goto Q
ag:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	J = 1
	goto i
ah:
	af = bl | 512
	goto ai
aj:
	ag = 0
	m.StepsLeft = b - 1
	v = Fn1181(m, l0, 2, ag, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = v
	if v == ag {
		aH = ae
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bn = cn - 16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if 3 <= uint32(bo) {
		goto ap
	}
	br = bn
aq:
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 2
	cB = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	*(*int64)(unsafe.Add(a, uint32(cC))) = base.I64_extend_i32_u(af) | -541165879296
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if cD == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = aN
	if uint64(aN) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aN)&-1048576)))
	if d == 0 {
		goto b
	}
	aj = 1
	cE = *(*int32)(unsafe.Add(a, uint32(bt-16)))
	ak = int32(uint32(cE) >> 21)
	x = ak + aj
	bu = *(*int32)(unsafe.Add(a, uint32(d)+188))
	al = bs | aj
	if bu != al {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(x) < uint32(q) {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bw = cG + q
	if uint32(bw) < uint32(x) {
		goto l
	}
	am = ak + 2
	an = bw
as:
	if uint32(x) < uint32(q) {
		goto at
	}
	ao = q
au:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ao
	if uint32(am) < uint32(an) {
		goto av
	}
	bx = am
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bx - ao
ax:
	goto b
ap:
	co = m.G1
	ah = 16
	bp = bo - 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bP = *(*int64)(unsafe.Add(a, uint32(cp+ah)))
	if uint64(bP) < 18446743571198377984 {
		goto c
	}
	w = base.I32_wrap_i64(bP)
	H = w & -1048576
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if cq != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+32))
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if cr == 0 {
		goto c
	}
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cs)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if ct == 1 {
		goto az
	}
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, cx, w, cz)
	a = m.M
	b = m.StepsLeft
c:
	bq = bp - 1
	if bq != 0 {
		ah = ah + 8
		bp = bq
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	br = cA - 16
	goto aq
az:
	cu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+68))
	cw = *(*int32)(unsafe.Add(a, uint32(co+172)))
	if cv != cw {
		goto c
	}
	goto aA
l:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if cH != 1 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if cI != 0 {
		goto m
	}
	if bu != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = al
	cK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(cK) < uint32(cL) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
m:
	goto ax
ar:
	bv = ak + 2
	if uint32(bv) < uint32(q) {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+196))
	am = bv
	an = cF + q
	goto as
at:
	ao = x
	goto au
av:
	bx = an
	goto aw
aD:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cJ = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		goto aD
	}
	goto aC
ak:
	cN = m.G1
	aq = 24
	bA = bz - 3
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int64)(unsafe.Add(a, uint32(cO+aq)))
	if uint64(bQ) < 18446743571198377984 {
		goto d
	}
	z = base.I32_wrap_i64(bQ)
	I = z & -1048576
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if cP != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)+32))
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	if cQ == 0 {
		goto d
	}
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(cR)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if cS == 1 {
		goto aF
	}
aG:
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, cW, z, cY)
	a = m.M
	b = m.StepsLeft
d:
	bB = bA - 1
	if bB != 0 {
		aq = aq + 8
		bA = bB
		goto aE
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bC = cZ - 16
	goto al
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+68))
	cV = *(*int32)(unsafe.Add(a, uint32(cN+172)))
	if cU != cV {
		goto d
	}
	goto aG
am:
	bD = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = base.I64_extend_i32_u(at) | -498216206336
	e = *(*int32)(unsafe.Add(a, uint32(at&-1048576)))
	if e == 0 {
		goto x
	}
	au = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(bD-16)))
	av = int32(uint32(c3) >> 21)
	A = av + au
	bE = *(*int32)(unsafe.Add(a, uint32(e)+188))
	aw = as | au
	if bE != aw {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(A) < uint32(r) {
		goto aH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bG = c5 + r
	if uint32(bG) < uint32(A) {
		goto n
	}
	ax = av + 2
	ay = bG
aI:
	if uint32(A) < uint32(r) {
		goto aJ
	}
	az = r
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = az
	if uint32(ax) < uint32(ay) {
		goto aL
	}
	bH = ax
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bH - az
aN:
	goto x
n:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if c6 != 1 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw&-1048576)))
	if c7 != 0 {
		goto o
	}
	if bE != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = aw
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	da = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(c9) < uint32(da) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
o:
	goto aN
aH:
	bF = av + 2
	if uint32(bF) < uint32(r) {
		goto n
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ax = bF
	ay = c4 + r
	goto aI
aJ:
	az = A
	goto aK
aL:
	bH = ay
	goto aM
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	c8 = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto aQ
	}
	goto aP
an:
	bI = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int64)(unsafe.Add(a, uint32(bI)+16)) = base.I64_extend_i32_u(aB) | -498216206336
	f = *(*int32)(unsafe.Add(a, uint32(aB&-1048576)))
	if f == 0 {
		goto b
	}
	bJ = 1
	dd = *(*int32)(unsafe.Add(a, uint32(bI-16)))
	aC = int32(uint32(dd) >> 21)
	B = aC + 2
	bK = *(*int32)(unsafe.Add(a, uint32(f)+188))
	aD = aA | bJ
	if bK != aD {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(B) < uint32(s) {
		goto aR
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bM = df + s
	if uint32(bM) < uint32(B) {
		goto p
	}
	aE = aC + 3
	aF = bM
aS:
	if uint32(B) < uint32(s) {
		goto aT
	}
	aG = s
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aG
	if uint32(aE) < uint32(aF) {
		goto aV
	}
	bN = aE
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bN - aG
aX:
	goto b
p:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dg != 1 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aD&-1048576)))
	if dh != 0 {
		goto q
	}
	if bK != 0 {
		goto aY
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aD
	dj = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dj) < uint32(dk) {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
q:
	goto aX
aR:
	bL = aC + 3
	if uint32(bL) < uint32(s) {
		goto p
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aE = bL
	aF = de + s
	goto aS
aT:
	aG = B
	goto aU
aV:
	bN = aF
	goto aW
aZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	di = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		goto aZ
	}
	goto y
	goto y
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, H, I, t, e, au, f, av, aw, ax, Z, aa, ab, ay, az int32
	var ac, u, J, v, K, L, N, w, O, P, x, g, aA, h, aB, aC int32
	var aD, ad, ae, af, aE, aF, Q, y, R, z, A, S, B, i, aG, j int32
	var aH, aI, aJ, ag, ah, ai, aj, aK, aL, T, ak, al, k, U, am, l int32
	var n, V, o, d, c, C, an, D, W, X, E, p, aM, q, aN, aO int32
	var aP, ao, ap, aq, aQ, aR, r, Y, ar, F, as int32
	var aS, aT, at, aU, aV, aW, aX, aY int64
	switch l3 {
	case 0, 1:
		goto a
	case 2:
		goto f
	default:
	}
	if l3 <= 128 {
		goto g
	}
	k = int32(uint32(l3) >> 1)
	U = l3 - k
	am = k << 3
	l = l0 + am
	if l3 <= l5 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2199(m, l0, l, l2, k, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2199(m, l, l1, l2, U, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2228(m, l0, l, l1, l2, k, U, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = l1 - 8
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(uint32(s) < uint32(H))|base.B2i32(uint32(s-H) <= 1) != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(uint32(s) < uint32(I))|base.B2i32(uint32(s-I) <= 1) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t != 0 {
		goto i
	}
	e = 1
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		goto k
	}
	f = 1
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au == av {
		goto m
	}
	aa = f
	ab = e
n:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if az <= ay {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	aT = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	*(*int64)(unsafe.Add(a, uint32(G))) = aS
	goto a
i:
	e = H + t
	goto j
k:
	f = t + I
	goto l
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aw == ax {
		goto a
	}
	Z = 1
	aa = f + Z
	ab = e + Z
	goto n
g:
	if l0 == l1 {
		goto a
	}
	ac = l0 + 8
	if ac == l1 {
		goto a
	}
	J = ac
	K = l0
	N = 0
	u = J
	v = K
	L = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(w) < uint32(O))|base.B2i32(uint32(w-O) <= 1) != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(uint32(w) < uint32(P))|base.B2i32(uint32(w-P) <= 1) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x != 0 {
		goto p
	}
	g = 1
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x != 0 {
		goto r
	}
	h = 1
s:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aA == aB {
		goto t
	}
	ae = h
	af = g
u:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if aF <= aE {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(u)))
	Q = base.I32_wrap_i64(at)
	y = L
	R = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = l0 + y
	aU = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = aU
	if y == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint32(A) < uint32(Q))|base.B2i32(uint32(A-Q) <= 1) != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(z-8)))
	if base.B2i32(uint32(A) < uint32(S))|base.B2i32(uint32(A-S) <= 1) != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B != 0 {
		goto x
	}
	i = 1
y:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if B != 0 {
		goto z
	}
	j = 1
A:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aG == aH {
		goto B
	}
	ah = j
	ai = i
C:
	aj = 8
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if aK < aL {
		y = y - aj
		R = R - aj
		goto v
	}
	T = R
d:
	*(*int64)(unsafe.Add(a, uint32(T))) = at
c:
	ak = 8
	al = u + ak
	if l1 != al {
		J = al
		K = u
		N = L + ak
		u = J
		v = K
		L = N
		goto o
	}
	goto a
p:
	g = O + x
	goto q
r:
	h = x + P
	goto s
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aC == aD {
		goto c
	}
	ad = 1
	ae = h + ad
	af = g + ad
	goto u
D:
	T = z
	goto d
w:
	T = l0
	goto d
x:
	i = B + Q
	goto y
z:
	j = B + S
	goto A
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aI == aJ {
		goto D
	}
	ag = 1
	ah = j + ag
	ai = i + ag
	goto C
E:
	if r == V {
		goto a
	}
	F = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int64)(unsafe.Add(a, uint32(r+F)))
	*(*int64)(unsafe.Add(a, uint32(ar+F))) = aY
	as = F + 8
	if r+as != V {
		F = as
		goto F
	}
	goto a
h:
	m.StepsLeft = b - 1
	Fn2227(m, l0, l, l2, k, l4)
	a = m.M
	b = m.StepsLeft
	n = l4 + am
	m.StepsLeft = b - 1
	Fn2227(m, l, l1, l2, U, n)
	a = m.M
	b = m.StepsLeft
	V = l4 + l3<<3
	o = l0
	d = n
	c = l4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == V {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(D) < uint32(W))|base.B2i32(uint32(D-W) <= 1) != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(D) < uint32(X))|base.B2i32(uint32(D-X) <= 1) != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E != 0 {
		goto I
	}
	p = 1
J:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != 0 {
		goto K
	}
	q = 1
L:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aM == aN {
		goto M
	}
	ap = q
	aq = p
N:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if aR <= aQ {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aW
	r = d + 8
	Y = c
O:
	ar = o + 8
	if n != Y {
		o = ar
		d = r
		c = Y
		goto G
	}
	goto E
H:
	if n == c {
		goto a
	}
	C = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int64)(unsafe.Add(a, uint32(C+c)))
	*(*int64)(unsafe.Add(a, uint32(o+C))) = aV
	an = C + 8
	if c+an != n {
		C = an
		goto P
	}
	goto a
e:
	aX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aX
	r = d
	Y = c + 8
	goto O
I:
	p = E + W
	goto J
K:
	q = E + X
	goto L
M:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aO == aP {
		goto e
	}
	ao = 1
	ap = q + ao
	aq = p + ao
	goto N
}
func Fn2201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, H, I, t, e, au, f, av, aw, ax, Z, aa, ab, ay, az int32
	var ac, u, J, v, K, L, N, w, O, P, x, g, aA, h, aB, aC int32
	var aD, ad, ae, af, aE, aF, Q, y, R, z, A, S, B, i, aG, j int32
	var aH, aI, aJ, ag, ah, ai, aj, aK, aL, T, ak, al, k, U, am, l int32
	var n, V, o, d, c, C, an, D, W, X, E, p, aM, q, aN, aO int32
	var aP, ao, ap, aq, aQ, aR, r, Y, ar, F, as int32
	var aS, aT, at, aU, aV, aW, aX, aY int64
	switch l3 {
	case 0, 1:
		goto a
	case 2:
		goto f
	default:
	}
	if l3 <= 128 {
		goto g
	}
	k = int32(uint32(l3) >> 1)
	U = l3 - k
	am = k << 3
	l = l0 + am
	if l3 <= l5 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2201(m, l0, l, l2, k, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2201(m, l, l1, l2, U, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2226(m, l0, l, l1, l2, k, U, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = l1 - 8
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(uint32(s) < uint32(H))|base.B2i32(uint32(s-H) <= 1) != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(uint32(s) < uint32(I))|base.B2i32(uint32(s-I) <= 1) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t != 0 {
		goto i
	}
	e = 1
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		goto k
	}
	f = 1
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au == av {
		goto m
	}
	aa = f
	ab = e
n:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if az <= ay {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	aT = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	*(*int64)(unsafe.Add(a, uint32(G))) = aS
	goto a
i:
	e = H + t
	goto j
k:
	f = t + I
	goto l
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aw == ax {
		goto a
	}
	Z = 1
	aa = f + Z
	ab = e + Z
	goto n
g:
	if l0 == l1 {
		goto a
	}
	ac = l0 + 8
	if ac == l1 {
		goto a
	}
	J = ac
	K = l0
	N = 0
	u = J
	v = K
	L = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(w) < uint32(O))|base.B2i32(uint32(w-O) <= 1) != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(uint32(w) < uint32(P))|base.B2i32(uint32(w-P) <= 1) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x != 0 {
		goto p
	}
	g = 1
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x != 0 {
		goto r
	}
	h = 1
s:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aA == aB {
		goto t
	}
	ae = h
	af = g
u:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if aF <= aE {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(u)))
	Q = base.I32_wrap_i64(at)
	y = L
	R = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = l0 + y
	aU = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = aU
	if y == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint32(A) < uint32(Q))|base.B2i32(uint32(A-Q) <= 1) != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(z-8)))
	if base.B2i32(uint32(A) < uint32(S))|base.B2i32(uint32(A-S) <= 1) != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B != 0 {
		goto x
	}
	i = 1
y:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if B != 0 {
		goto z
	}
	j = 1
A:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aG == aH {
		goto B
	}
	ah = j
	ai = i
C:
	aj = 8
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if aK < aL {
		y = y - aj
		R = R - aj
		goto v
	}
	T = R
d:
	*(*int64)(unsafe.Add(a, uint32(T))) = at
c:
	ak = 8
	al = u + ak
	if l1 != al {
		J = al
		K = u
		N = L + ak
		u = J
		v = K
		L = N
		goto o
	}
	goto a
p:
	g = O + x
	goto q
r:
	h = x + P
	goto s
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aC == aD {
		goto c
	}
	ad = 1
	ae = h + ad
	af = g + ad
	goto u
D:
	T = z
	goto d
w:
	T = l0
	goto d
x:
	i = B + Q
	goto y
z:
	j = B + S
	goto A
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aI == aJ {
		goto D
	}
	ag = 1
	ah = j + ag
	ai = i + ag
	goto C
E:
	if r == V {
		goto a
	}
	F = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int64)(unsafe.Add(a, uint32(r+F)))
	*(*int64)(unsafe.Add(a, uint32(ar+F))) = aY
	as = F + 8
	if r+as != V {
		F = as
		goto F
	}
	goto a
h:
	m.StepsLeft = b - 1
	Fn2225(m, l0, l, l2, k, l4)
	a = m.M
	b = m.StepsLeft
	n = l4 + am
	m.StepsLeft = b - 1
	Fn2225(m, l, l1, l2, U, n)
	a = m.M
	b = m.StepsLeft
	V = l4 + l3<<3
	o = l0
	d = n
	c = l4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == V {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(D) < uint32(W))|base.B2i32(uint32(D-W) <= 1) != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(D) < uint32(X))|base.B2i32(uint32(D-X) <= 1) != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E != 0 {
		goto I
	}
	p = 1
J:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != 0 {
		goto K
	}
	q = 1
L:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aM == aN {
		goto M
	}
	ap = q
	aq = p
N:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if aR <= aQ {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aW
	r = d + 8
	Y = c
O:
	ar = o + 8
	if n != Y {
		o = ar
		d = r
		c = Y
		goto G
	}
	goto E
H:
	if n == c {
		goto a
	}
	C = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int64)(unsafe.Add(a, uint32(C+c)))
	*(*int64)(unsafe.Add(a, uint32(o+C))) = aV
	an = C + 8
	if c+an != n {
		C = an
		goto P
	}
	goto a
e:
	aX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aX
	r = d
	Y = c + 8
	goto O
I:
	p = E + W
	goto J
K:
	q = E + X
	goto L
M:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aO == aP {
		goto e
	}
	ao = 1
	ap = q + ao
	aq = p + ao
	goto N
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, E, F, G, t, h, ar, i, as, at, au, T, U, V, av, aw int32
	var W, d, H, e, u, I, J, X, v, j, ax, k, ay, az, aA, Y int32
	var Z, aa, aB, aC, K, L, w, N, O, ab, P, x, l, aD, n, aE int32
	var aF, aG, ac, ad, ae, aH, aI, af, ag, y, ah, ai, z, aj, f, ak int32
	var c, g, o, A, al, B, Q, R, C, p, aJ, q, aK, aL, aM, am int32
	var an, ao, aN, aO, S, r, ap, D, aq int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	switch l3 {
	case 0:
		goto a
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	if l3 <= 8 {
		goto h
	}
	z = int32(uint32(l3) >> 1)
	aj = z << 3
	f = l0 + aj
	m.StepsLeft = b - 1
	Fn2201(m, l0, f, l2, z, l4, z)
	a = m.M
	b = m.StepsLeft
	ak = l3 - z
	m.StepsLeft = b - 1
	Fn2201(m, f, l1, l2, ak, l4+aj, ak)
	a = m.M
	b = m.StepsLeft
	c = l0
	g = f
	o = l4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == g {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(uint32(B) < uint32(Q))|base.B2i32(uint32(B-Q) <= 1) != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(B) < uint32(R))|base.B2i32(uint32(B-R) <= 1) != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C != 0 {
		goto k
	}
	p = 1
l:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != 0 {
		goto m
	}
	q = 1
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aJ == aK {
		goto o
	}
	an = q
	ao = p
p:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if aO <= aN {
		goto d
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aZ
	S = c
	r = g + 8
q:
	ap = o + 8
	if S != f {
		c = S
		g = r
		o = ap
		goto i
	}
	if l1 == r {
		goto a
	}
	D = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(D+r)))
	*(*int64)(unsafe.Add(a, uint32(D+ap))) = a2
	aq = D + 8
	if r+aq != l1 {
		D = aq
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a1
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = l1 - 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if base.B2i32(uint32(s) < uint32(F))|base.B2i32(uint32(s-F) <= 1) != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(uint32(s) < uint32(G))|base.B2i32(uint32(s-G) <= 1) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t != 0 {
		goto s
	}
	h = 1
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto u
	}
	i = 1
v:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ar == as {
		goto w
	}
	U = i
	V = h
x:
	av = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if !(aw <= av) {
		aP = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l4))) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aQ
		m.StepsLeft = b
		return
	}
y:
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aS
	m.StepsLeft = b
	return
s:
	h = t + F
	goto t
u:
	i = G + t
	goto v
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if at == au {
		goto y
	}
	T = 1
	U = i + T
	V = h + T
	goto x
h:
	if l0 == l1 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aT
	W = l0 + 8
	if W == l1 {
		goto a
	}
	d = l4
	H = 0
	e = W
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(uint32(u) < uint32(I))|base.B2i32(uint32(u-I) <= 1) != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(u) < uint32(J))|base.B2i32(uint32(u-J) <= 1) != 0 {
		goto b
	}
	X = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 0 {
		goto A
	}
	j = 1
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v != 0 {
		goto C
	}
	k = 1
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ax == ay {
		goto E
	}
	Z = k
	aa = j
F:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if aC <= aB {
		goto e
	}
	aU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	if l4 == d {
		y = l4
		goto c
	}
	K = d
	L = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(uint32(w) < uint32(N))|base.B2i32(uint32(w-N) <= 1) != 0 {
		goto b
	}
	O = l4 + L
	ab = O - 8
	P = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(uint32(w) < uint32(P))|base.B2i32(uint32(w-P) <= 1) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x != 0 {
		goto H
	}
	l = 1
I:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x != 0 {
		goto J
	}
	n = 1
K:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aD == aE {
		goto L
	}
	ad = n
	ae = l
M:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if aI <= aH {
		y = O
		goto c
	}
	af = 8
	aV = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(O))) = aV
	ag = L - af
	if ag != 0 {
		K = K - af
		L = ag
		goto G
	}
	y = l4
c:
	aW = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(y))) = aW
N:
	ah = 8
	ai = e + ah
	if ai != l1 {
		d = X
		H = H + ah
		e = ai
		goto z
	}
	goto a
e:
	aX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(X))) = aX
	goto N
A:
	j = v + I
	goto B
C:
	k = J + v
	goto D
E:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if az == aA {
		goto e
	}
	Y = 1
	Z = k + Y
	aa = j + Y
	goto F
H:
	l = x + N
	goto I
J:
	n = P + x
	goto K
L:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if aF != aG {
		ac = 1
		ad = n + ac
		ae = l + ac
		goto M
	}
	y = K
	goto c
j:
	if c == f {
		goto a
	}
	A = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int64)(unsafe.Add(a, uint32(c+A)))
	*(*int64)(unsafe.Add(a, uint32(A+o))) = aY
	al = A + 8
	if c+al != f {
		A = al
		goto O
	}
	goto a
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	S = c + 8
	r = g
	goto q
k:
	p = Q + C
	goto l
m:
	q = R + C
	goto n
o:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aL == aM {
		goto d
	}
	am = 1
	an = q + am
	ao = p + am
	goto p
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, E, F, G, t, h, ar, i, as, at, au, T, U, V, av, aw int32
	var W, d, H, e, u, I, J, X, v, j, ax, k, ay, az, aA, Y int32
	var Z, aa, aB, aC, K, L, w, N, O, ab, P, x, l, aD, n, aE int32
	var aF, aG, ac, ad, ae, aH, aI, af, ag, y, ah, ai, z, aj, f, ak int32
	var c, g, o, A, al, B, Q, R, C, p, aJ, q, aK, aL, aM, am int32
	var an, ao, aN, aO, S, r, ap, D, aq int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	switch l3 {
	case 0:
		goto a
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	if l3 <= 8 {
		goto h
	}
	z = int32(uint32(l3) >> 1)
	aj = z << 3
	f = l0 + aj
	m.StepsLeft = b - 1
	Fn2199(m, l0, f, l2, z, l4, z)
	a = m.M
	b = m.StepsLeft
	ak = l3 - z
	m.StepsLeft = b - 1
	Fn2199(m, f, l1, l2, ak, l4+aj, ak)
	a = m.M
	b = m.StepsLeft
	c = l0
	g = f
	o = l4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == g {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(uint32(B) < uint32(Q))|base.B2i32(uint32(B-Q) <= 1) != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(B) < uint32(R))|base.B2i32(uint32(B-R) <= 1) != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C != 0 {
		goto k
	}
	p = 1
l:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != 0 {
		goto m
	}
	q = 1
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aJ == aK {
		goto o
	}
	an = q
	ao = p
p:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if aO <= aN {
		goto d
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aZ
	S = c
	r = g + 8
q:
	ap = o + 8
	if S != f {
		c = S
		g = r
		o = ap
		goto i
	}
	if l1 == r {
		goto a
	}
	D = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(D+r)))
	*(*int64)(unsafe.Add(a, uint32(D+ap))) = a2
	aq = D + 8
	if r+aq != l1 {
		D = aq
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a1
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = l1 - 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if base.B2i32(uint32(s) < uint32(F))|base.B2i32(uint32(s-F) <= 1) != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(uint32(s) < uint32(G))|base.B2i32(uint32(s-G) <= 1) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t != 0 {
		goto s
	}
	h = 1
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto u
	}
	i = 1
v:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ar == as {
		goto w
	}
	U = i
	V = h
x:
	av = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if !(aw <= av) {
		aP = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l4))) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aQ
		m.StepsLeft = b
		return
	}
y:
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aS
	m.StepsLeft = b
	return
s:
	h = t + F
	goto t
u:
	i = G + t
	goto v
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if at == au {
		goto y
	}
	T = 1
	U = i + T
	V = h + T
	goto x
h:
	if l0 == l1 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aT
	W = l0 + 8
	if W == l1 {
		goto a
	}
	d = l4
	H = 0
	e = W
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(uint32(u) < uint32(I))|base.B2i32(uint32(u-I) <= 1) != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(u) < uint32(J))|base.B2i32(uint32(u-J) <= 1) != 0 {
		goto b
	}
	X = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 0 {
		goto A
	}
	j = 1
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v != 0 {
		goto C
	}
	k = 1
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ax == ay {
		goto E
	}
	Z = k
	aa = j
F:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if aC <= aB {
		goto e
	}
	aU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	if l4 == d {
		y = l4
		goto c
	}
	K = d
	L = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(uint32(w) < uint32(N))|base.B2i32(uint32(w-N) <= 1) != 0 {
		goto b
	}
	O = l4 + L
	ab = O - 8
	P = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(uint32(w) < uint32(P))|base.B2i32(uint32(w-P) <= 1) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x != 0 {
		goto H
	}
	l = 1
I:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x != 0 {
		goto J
	}
	n = 1
K:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aD == aE {
		goto L
	}
	ad = n
	ae = l
M:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if aI <= aH {
		y = O
		goto c
	}
	af = 8
	aV = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(O))) = aV
	ag = L - af
	if ag != 0 {
		K = K - af
		L = ag
		goto G
	}
	y = l4
c:
	aW = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(y))) = aW
N:
	ah = 8
	ai = e + ah
	if ai != l1 {
		d = X
		H = H + ah
		e = ai
		goto z
	}
	goto a
e:
	aX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(X))) = aX
	goto N
A:
	j = v + I
	goto B
C:
	k = J + v
	goto D
E:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if az == aA {
		goto e
	}
	Y = 1
	Z = k + Y
	aa = j + Y
	goto F
H:
	l = x + N
	goto I
J:
	n = P + x
	goto K
L:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if aF != aG {
		ac = 1
		ad = n + ac
		ae = l + ac
		goto M
	}
	y = K
	goto c
j:
	if c == f {
		goto a
	}
	A = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int64)(unsafe.Add(a, uint32(c+A)))
	*(*int64)(unsafe.Add(a, uint32(A+o))) = aY
	al = A + 8
	if c+al != f {
		A = al
		goto O
	}
	goto a
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	S = c + 8
	r = g
	goto q
k:
	p = Q + C
	goto l
m:
	q = R + C
	goto n
o:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aL == aM {
		goto d
	}
	am = 1
	an = q + am
	ao = p + am
	goto p
}
func Fn2680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cJ, eu, d, P, a7, ev, ew, ak, cK, a8, ex, ey, a9, ba, cL, ez int32
	var k, cM, cN, eA, cO, cP, cQ, eB, eC, bb, eD, al, cR, eE, cS, eF int32
	var am, eG, eH, an, bc, bd, be, eI, eJ, bf, eK, eL, v, eM, eN, eO int32
	var eP, eQ, cT, cU, eR, eS, eT, cV, eU, eV, cW, eW, eX, cX, eY, G int32
	var eZ, bg, e0, bh, e1, e2, ao, e3, e4, ap, bi, bj, bk, e5, e6, bl int32
	var e7, e8, n, e9, fa, fb, bm, cY, fc, fd, cZ, fe, ff, fg, fh, c0 int32
	var fi, c1, fj, fk, H, fl, fm, fn, bn, c2, I, fo, bo, fp, bp, fq int32
	var fr, aq, fs, ft, ar, bq, br, bs, fu, fv, bt, fw, fx, o, fy, fz int32
	var fA, bu, c3, c4, J, fB, bv, fC, bw, fD, fE, as, fF, fG, at, bx int32
	var by, bz, fH, fI, bA, fJ, fK, p, fL, fM, fN, bB, c5, bC, fO, c6 int32
	var fP, bD, fQ, fR, c7, c8, fS, c9, fT, da, bE, bF, Q, bG, db, dc int32
	var bH, dd, fU, de, fV, au, df, bI, dg, fW, fX, dh, di, dj, fY, dk int32
	var fZ, f0, f1, dl, dm, R, dn, bJ, f2, do, f3, f4, dp, f5, dq, dr int32
	var e, w, x, g, S, f6, T, f7, U, f8, av, f9, aw, ds, ax, bK int32
	var dt, du, ay, bL, ga, bM, az, bN, bO, dv, dw, y, z, h, V, gb int32
	var W, gc, X, gd, aA, ge, aB, dx, aC, bP, dy, dz, aD, bQ, gf, bR int32
	var aE, bS, bT, dA, gg, dB, bU, dC, dD, bV, dE, gh, dF, gi, aF, dG int32
	var bW, dH, gj, gk, dI, dJ, dK, gl, dL, gm, gn, gp, dM, dN, Y, dO int32
	var bX, gq, dP, gr, gs, dQ, gt, dR, dS, f, A, B, i, Z, gu, aa int32
	var gv, ab, gw, aG, gx, aH, dT, aI, bY, dU, dV, aJ, bZ, gy, b0, aK int32
	var b1, b2, dW, dX, C, D, j, ac, gz, ad, gA, ae, gB, aL, gC, aM int32
	var dY, aN, b3, dZ, d0, aO, b4, gD, b5, aP, b6, b7, d1, gE, d2, gF int32
	var d3, gG, K, gH, b8, gI, b9, gJ, gK, aQ, gL, gM, aR, ca, cb, cc int32
	var gN, gO, cd, gP, gQ, q, gR, gS, gT, ce, d4, aS, af, gU, gV, cf int32
	var gW, gX, aT, gY, gZ, aU, cg, ch, ci, g0, g1, cj, g2, g3, r, g4 int32
	var g5, g6, ck, d5, g7, g8, cl, g9, d6, s, ha, hb, cm, hc, d7, cn int32
	var aV, hd, he, aW, co, cp, cq, hf, hg, cr, hh, hi, l, hj, hk, hl int32
	var aX, hm, hn, ho, hp, E, hq, ag, d8, hr, hs, ht, aY, cs, ct, d9 int32
	var ea, eb, ah, ec, ed, ee, ef, eg, ai, hu, hv, hw, hx, aZ, hy, hz int32
	var a0, cu, cv, cw, hA, hB, cx, hC, hD, t, hE, hF, hG, L, N, hH int32
	var aj, eh, hI, hJ, hK, a1, cy, a2, hL, hM, ei, cz, ej, ek, el, hN int32
	var hO, a3, hP, hQ, a4, cA, cB, cC, hR, hS, cD, hT, hU, u, hV, hW int32
	var hX, O, hY, em, hZ, h0, h1, h2, h3, h4, en, h5, h6, h7, a5, h8 int32
	var h9, a6, cE, cF, cG, ia, ib, cH, ic, id, F, ie, ig, ih, eo, ep int32
	var ii, ij, eq, er, c, cI, ik int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, es, iy, et int64
	var iz, iA, iB int64
	_, _, _, _ = ga, gf, gy, gD
	cJ = 0
	eu = m.G0
	d = eu - 80
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if a7 == cJ {
		goto V
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a7)+104))
	*(*int32)(unsafe.Add(a, uint32(a7)+104)) = ew + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if a8 == 0 {
		a9 = cK
		ba = ak
		goto m
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a8)+104))
	ey = *(*int32)(unsafe.Add(a, uint32(a8)+108))
	if uint32(ey) <= uint32(ex) {
		cL = ak
		goto W
	}
	a9 = cK
	ba = ak
m:
	if uint32(a9) < uint32(d) {
		goto X
	}
	cL = ba
W:
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+72)) = uint8(ez)
	c = 0
a:
	cI = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if cI != 0 {
		goto Y
	}
Z:
	m.G0 = d + 80
	m.StepsLeft = b
	return c
X:
	k = l0 + 948
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cM != 0 {
		goto aa
	}
	cQ = 0
	m.StepsLeft = b - 1
	eB = Fn3324(m, k, d+77, 1)
	a = m.M
	b = m.StepsLeft
	if eB == cQ {
		c = cQ
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	bb = eC
ab:
	switch bb&255 - 2 {
	case 0:
		goto ac
	default:
		H = bb
	case 11:
		goto ad
	case 27:
		goto ae
	case 28:
		goto af
	case 30:
		goto ag
	case 33:
		goto ah
	case 34:
		goto ai
	case 35:
		goto aj
	case 36:
		goto ak
	case 37:
		goto al
	case 38:
		goto am
	case 40:
		goto an
	case 41:
		goto ao
	case 42:
		goto ap
	case 44:
		goto aq
	case 45:
		goto ar
	case 46:
		goto as
	case 47:
		goto at
	case 48:
		goto au
	case 49:
		goto av
	case 50:
		goto aw
	case 51:
		goto ax
	case 56:
		goto ay
	case 69:
		goto az
	}
aA:
	if H&255 != 58 {
		goto aB
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	bn = fn
aC:
	c2 = 0
	if base.B2i32(bn&6 == c2)|base.B2i32(bn&16384 == c2) != 0 {
		bC = 58
		goto f
	}
	I = 0
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fo + bo
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fp - bo) & 3
	m.StepsLeft = b - 1
	bp = Fn2649(m, l0, I, l1, bo, I, I)
	a = m.M
	b = m.StepsLeft
	if bp == I {
		bu = I
		goto g
	}
	m.StepsLeft = b - 1
	fq = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if fq == 0 {
		bu = I
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	io = *(*int64)(unsafe.Add(a, uint32(l0+fr<<5+628)))
	ip = int64(*(*uint32)(unsafe.Add(a, uint32(bp)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fs = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if uint32(fs) <= 19 {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	br = (0-bq)&7 + bq
	bs = br + 20
	fu = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if base.B2i32(uint32(fu) < uint32(bs))|base.B2i32(uint32(bs) < uint32(bq)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bs
	if br != 0 {
		o = br
		goto o
	}
n:
	m.StepsLeft = b - 1
	fv = Fn2611(m, aq, 20)
	a = m.M
	b = m.StepsLeft
	bt = fv
aE:
	if bt != 0 {
		o = bt
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(fw)+73)) = uint8(fx)
	c3 = 0
aF:
	c = c3
	goto a
V:
	ev = *(*int32)(unsafe.Add(a, uint32(P)+92))
	a9 = ev
	ba = P
	goto m
aa:
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cM - cN
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cO = (eA + cN) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cO
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cO<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(cP)
	bb = cP
	goto ab
as:
	er = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 219, er, 1)
	a = m.M
	b = m.StepsLeft
	c = er
	goto a
ar:
	eq = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 185, eq, 1)
	a = m.M
	b = m.StepsLeft
	c = eq
	goto a
av:
	m.StepsLeft = b - 1
	ij = Fn2676(m, l0)
	a = m.M
	b = m.StepsLeft
	c = ij
	goto a
aw:
	m.StepsLeft = b - 1
	ii = Fn2675(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ii
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8445168
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8440814
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+48, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
au:
	en = l0 + 628
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iA = int64(*(*uint32)(unsafe.Add(a, uint32(en+h5<<5))))
	m.StepsLeft = b - 1
	h6 = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if h6 != 0 {
		goto aG
	}
	eo = 0
aH:
	ep = eo
aI:
	c = ep
	goto a
aq:
	m.StepsLeft = b - 1
	h4 = Fn2671(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h4
	goto a
at:
	m.StepsLeft = b - 1
	h3 = Fn2670(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h3
	goto a
an:
	m.StepsLeft = b - 1
	h2 = Fn2669(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h2
	goto a
ao:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	em = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(em)+4)))
	if hZ&4 != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8469615
	m.StepsLeft = b - 1
	Fn11114(m, l0, 170, d+32, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
ak:
	N = 0
	hH = m.G0
	aj = hH - 16
	m.G0 = aj
	eh = l0 + 628
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	et = *(*int64)(unsafe.Add(a, uint32(eh+hI<<5)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = N
	m.StepsLeft = b - 1
	hJ = Fn2692(m, l0, l1, aj+12)
	a = m.M
	b = m.StepsLeft
	if hJ == N {
		O = N
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(hK)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cy != 0 {
		goto aL
	}
	if a1 != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(et), 295, 0)
	a = m.M
	b = m.StepsLeft
	O = N
b:
	m.G0 = aj + 16
	c = O
	goto a
al:
	E = 0
	hq = m.G0
	ag = hq - 16
	m.G0 = ag
	d8 = l0 + 628
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	es = *(*int64)(unsafe.Add(a, uint32(d8+hr<<5)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	m.StepsLeft = b - 1
	hs = Fn2692(m, l0, l1, ag+12)
	a = m.M
	b = m.StepsLeft
	if hs == E {
		L = E
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ht)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cs == 0 {
		goto aO
	}
	if aY == 0 {
		goto d
	}
	ah = aY
	ec = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if int32(1)<<(uint(ed)%32)&212480 != 0 {
		goto aP
	}
	ee = 0
aQ:
	if ee == 0 {
		goto aR
	}
	eg = ah
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if ai == 0 {
		goto q
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if hu != 0 {
		goto aT
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if hv != cs {
		eg = ai
		goto aS
	}
aU:
	m.StepsLeft = b - 1
	hw = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		L = E
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iy = *(*int64)(unsafe.Add(a, uint32(d8+hx<<5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if uint32(hy) <= 19 {
		goto aV
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cv = (0-cu)&7 + cu
	cw = cv + 20
	hA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(hA) < uint32(cw))|base.B2i32(uint32(cw) < uint32(cu)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cw
	if cv != 0 {
		t = cv
		goto s
	}
r:
	m.StepsLeft = b - 1
	hB = Fn2611(m, aZ, 20)
	a = m.M
	b = m.StepsLeft
	cx = hB
aW:
	if cx != 0 {
		t = cx
		goto s
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(hC)+73)) = uint8(hD)
	L = 0
c:
	m.G0 = ag + 16
	c = L
	goto a
ag:
	m.StepsLeft = b - 1
	hp = Fn2665(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = hp
	goto a
aj:
	m.StepsLeft = b - 1
	ho = Fn2664(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ho
	goto a
ah:
	cl = 0
	g9 = m.G0
	d6 = 16
	s = g9 - d6
	m.G0 = s
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(l0+ha<<5+628))))
	hb = 13
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(hb)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm + d6
	hc = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hc
	m.StepsLeft = b - 1
	d7 = Fn2684(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if d7 == cl {
		aX = cl
		goto h
	}
	m.StepsLeft = b - 1
	cn = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		aX = cl
		goto h
	}
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(cn)+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hd = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	if uint32(hd) <= 23 {
		goto aX
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cp = (0-co)&7 + co
	cq = cp + 24
	hf = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if base.B2i32(uint32(hf) < uint32(cq))|base.B2i32(uint32(cq) < uint32(co)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cq
	if cp != 0 {
		l = cp
		goto u
	}
t:
	m.StepsLeft = b - 1
	hg = Fn2611(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cr = hg
aY:
	if cr != 0 {
		l = cr
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(hh)+73)) = uint8(hi)
	aX = 0
h:
	hm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn
	m.G0 = s + 16
	c = aX
	goto a
ai:
	m.StepsLeft = b - 1
	g8 = Fn2662(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g8
	goto a
af:
	m.StepsLeft = b - 1
	g7 = Fn2661(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g7
	goto a
ap:
	aS = 1
	af = 0
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gU + aS
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gV - aS) & 3
	m.StepsLeft = b - 1
	cf = Fn2649(m, l0, af, l1, aS, af, aS)
	a = m.M
	b = m.StepsLeft
	if cf == af {
		ck = af
		goto i
	}
	m.StepsLeft = b - 1
	gW = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		ck = af
		goto i
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iu = *(*int64)(unsafe.Add(a, uint32(l0+gX<<5+628)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(cf)+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gY = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if uint32(gY) <= 19 {
		goto aZ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ch = (0-cg)&7 + cg
	ci = ch + 20
	g0 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if base.B2i32(uint32(g0) < uint32(ci))|base.B2i32(uint32(ci) < uint32(cg)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ci
	if ch != 0 {
		r = ch
		goto w
	}
v:
	m.StepsLeft = b - 1
	g1 = Fn2611(m, aT, 20)
	a = m.M
	b = m.StepsLeft
	cj = g1
a0:
	if cj != 0 {
		r = cj
		goto w
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g2)+73)) = uint8(g3)
	d5 = 0
a1:
	c = d5
	goto a
f:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fO != 0 {
		goto a2
	}
	bD = 0
	m.StepsLeft = b - 1
	fQ = Fn3324(m, k, d+76, bD)
	a = m.M
	b = m.StepsLeft
	if fQ == bD {
		c = bD
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c7 = 1
	c8 = fR + c7
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c8
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c9 = (fS - c7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c9
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	da = fT
	bE = c9
	bF = base.B2i32(c8 == 0)
a3:
	switch da&255 - 57 {
	case 0:
		goto a4
	default:
	case 6:
		goto a5
	}
e:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	d3 = gF
a6:
	if d3&255 == 5 {
		goto a7
	}
	K = 0
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gH + b8
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gI - b8) & 3
	m.StepsLeft = b - 1
	b9 = Fn2649(m, l0, K, l1, b8, K, K)
	a = m.M
	b = m.StepsLeft
	if b9 == K {
		ce = K
		goto j
	}
	m.StepsLeft = b - 1
	gJ = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		ce = K
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	is = *(*int64)(unsafe.Add(a, uint32(l0+gK<<5+628)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(b9)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gL = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	if uint32(gL) <= 19 {
		goto a8
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cb = (0-ca)&7 + ca
	cc = cb + 20
	gN = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if base.B2i32(uint32(gN) < uint32(cc))|base.B2i32(uint32(cc) < uint32(ca)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cc
	if cb != 0 {
		q = cb
		goto y
	}
x:
	m.StepsLeft = b - 1
	gO = Fn2611(m, aQ, 20)
	a = m.M
	b = m.StepsLeft
	cd = gO
a9:
	if cd != 0 {
		q = cd
		goto y
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(gP)+73)) = uint8(gQ)
	d4 = 0
ba:
	c = d4
	goto a
aB:
	if uint32((H-56)&255) < 16 {
		bC = H
		goto f
	}
	c4 = H & 255
	if base.B2i32(uint32(c4-73) < 6)|base.B2i32(c4 == 17) != 0 {
		bC = H
		goto f
	}
	J = 0
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fB + bv
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fC - bv) & 3
	m.StepsLeft = b - 1
	bw = Fn2649(m, l0, J, l1, bv, J, J)
	a = m.M
	b = m.StepsLeft
	if bw == J {
		bB = J
		goto k
	}
	m.StepsLeft = b - 1
	fD = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		bB = J
		goto k
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iq = *(*int64)(unsafe.Add(a, uint32(l0+fE<<5+628)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(bw)+4)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fF = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if uint32(fF) <= 19 {
		goto bb
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	by = (0-bx)&7 + bx
	bz = by + 20
	fH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if base.B2i32(uint32(fH) < uint32(bz))|base.B2i32(uint32(bz) < uint32(bx)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bz
	if by != 0 {
		p = by
		goto A
	}
z:
	m.StepsLeft = b - 1
	fI = Fn2611(m, as, 20)
	a = m.M
	b = m.StepsLeft
	bA = fI
bc:
	if bA != 0 {
		p = bA
		goto A
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(fJ)+73)) = uint8(fK)
	c5 = 0
bd:
	c = c5
	goto a
ay:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if cZ&16390 != 2 {
		bn = cZ
		goto aC
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	m.StepsLeft = b - 1
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+26)))
	if fh == 0 {
		goto be
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = fj | 16384
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	H = fk
	goto aA
az:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if eP != 0 {
		goto bf
	}
	cU = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	cV = 32772
	m.StepsLeft = b - 1
	eU = Fn3324(m, k, d+78, base.B2i32(eT&cV == cV))
	a = m.M
	b = m.StepsLeft
	if eU == cU {
		c = cU
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eV + cW
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (eW - cW) & 3
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	cX = eX
bg:
	if cX&255 == 5 {
		goto bh
	}
	G = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eZ + bg
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (e0 - bg) & 3
	m.StepsLeft = b - 1
	bh = Fn2649(m, l0, G, l1, bg, G, G)
	a = m.M
	b = m.StepsLeft
	if bh == G {
		bm = G
		goto l
	}
	m.StepsLeft = b - 1
	e1 = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		bm = G
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	im = *(*int64)(unsafe.Add(a, uint32(l0+e2<<5+628)))
	in = int64(*(*uint32)(unsafe.Add(a, uint32(bh)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if uint32(e3) <= 19 {
		goto bi
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap == 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bj = (0-bi)&7 + bi
	bk = bj + 20
	e5 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if base.B2i32(uint32(e5) < uint32(bk))|base.B2i32(uint32(bk) < uint32(bi)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bk
	if bj != 0 {
		n = bj
		goto C
	}
B:
	m.StepsLeft = b - 1
	e6 = Fn2611(m, ao, 20)
	a = m.M
	b = m.StepsLeft
	bl = e6
bj:
	if bl != 0 {
		n = bl
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e7)+73)) = uint8(e8)
	cY = 0
bk:
	c = cY
	goto a
ac:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	il = *(*int64)(unsafe.Add(a, uint32(l0+eF<<5+628)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eG = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if uint32(eG) <= 15 {
		goto bl
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an == 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bd = (0-bc)&7 + bc
	be = bd + 16
	eI = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if base.B2i32(uint32(eI) < uint32(be))|base.B2i32(uint32(be) < uint32(bc)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = be
	if bd != 0 {
		v = bd
		goto E
	}
D:
	m.StepsLeft = b - 1
	eJ = Fn2611(m, am, 16)
	a = m.M
	b = m.StepsLeft
	bf = eJ
bm:
	if bf != 0 {
		v = bf
		goto E
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(eK)+73)) = uint8(eL)
	c = 0
	goto a
am:
	al = 0
	m.StepsLeft = b - 1
	cR = Fn2653(m, l0, l1, 1057, al, al)
	a = m.M
	b = m.StepsLeft
	if cR == al {
		c = al
		goto a
	}
	m.StepsLeft = b - 1
	eE = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if eE != 0 {
		goto bn
	}
	cS = 0
bo:
	c = cS
	goto a
ad:
	m.StepsLeft = b - 1
	eD = Fn2652(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = eD
	goto a
bn:
	cS = cR
	goto bo
E:
	eM = 1001
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = il
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	eO = eN & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(eO)
	c = v
	goto a
bl:
	m.StepsLeft = b - 1
	eH = Fn2612(m, am, 16)
	a = m.M
	b = m.StepsLeft
	bf = eH
	goto bm
bf:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(eQ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+78)) = uint8(cT)
	cX = cT
	goto bg
bh:
	m.StepsLeft = b - 1
	eY = Fn2656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = eY
	goto a
l:
	cY = bm
	goto bk
C:
	e9 = 1002
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(e9)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	fb = fa & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(fb)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = im&-4294967296 | in
	bm = n
	goto l
bi:
	m.StepsLeft = b - 1
	e4 = Fn2612(m, ao, 20)
	a = m.M
	b = m.StepsLeft
	bl = e4
	goto bj
be:
	c0 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, c0, 1)
	a = m.M
	b = m.StepsLeft
	c = c0
	goto a
g:
	c3 = bu
	goto aF
o:
	fy = 1002
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(fy)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	fA = fz & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = io&-4294967296 | ip
	bu = o
	goto g
aD:
	m.StepsLeft = b - 1
	ft = Fn2612(m, aq, 20)
	a = m.M
	b = m.StepsLeft
	bt = ft
	goto aE
k:
	c5 = bB
	goto bd
A:
	fL = 1002
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	fN = fM & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(fN)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = iq&-4294967296 | ir
	bB = p
	goto k
bb:
	m.StepsLeft = b - 1
	fG = Fn2612(m, as, 20)
	a = m.M
	b = m.StepsLeft
	bA = fG
	goto bc
a2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(c6+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(fP)
	da = bC
	bE = c6
	bF = cJ
	goto a3
a4:
	bU = l0 + 624
	dC = bU + bE<<5
	if bF != 0 {
		goto F
	}
	dD = d + 78
	bV = l0 + 88
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	dF = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bV)+528))
	aF = gh - gi
	dG = aF + 1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if uint32(dG) < uint32(bW) {
		goto bp
	}
	dJ = dF
	dK = dF
bq:
	*(*uint8)(unsafe.Add(a, uint32(dD)+1)) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(dJ)
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if gl == 0 {
		goto br
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if gm == 0 {
		goto F
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bU+(gn+1)&3<<5))))
	d2 = gp
bs:
	if d2&255 != 29 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8440808
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+16, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
a5:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	switch Q - 11 {
	case 0:
		goto bt
	default:
	case 2:
		goto G
	}
	if base.B2i32(uint32((Q-56)&255) < 16)|base.B2i32(uint32(Q-73) < 6) != 0 {
		goto G
	}
	if Q != 17 {
		d3 = Q
		goto a6
	}
G:
	bG = l0 + 624
	db = bG + bE<<5
	if bF != 0 {
		goto H
	}
	dc = d + 78
	bH = l0 + 88
	dd = *(*int32)(unsafe.Add(a, uint32(db)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	de = 0
	fV = *(*int32)(unsafe.Add(a, uint32(bH)+528))
	au = fU - fV
	df = au + 1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if uint32(df) < uint32(bI) {
		goto bu
	}
	di = de
	dj = de
bv:
	*(*uint8)(unsafe.Add(a, uint32(dc)+1)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(di)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if fY == 0 {
		goto bw
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if fZ == 0 {
		goto H
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+(f0+1)&3<<5))))
	dB = f1
bx:
	if dB&255 == 1 {
		goto e
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8440836
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
H:
	dl = 0
	dm = d + 78
	R = k - 948
	dn = *(*int32)(unsafe.Add(a, uint32(R)+756))
	if dn != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	f4 = Fn3324(m, k, dm, dl)
	a = m.M
	b = m.StepsLeft
	dp = f4
bz:
	if dp == 0 {
		c = dl
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f5 + dq
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dr - dq) & 3
	e = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(db)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+532))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) < uint32(g) {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn10874(m, x, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn10874(m, au, bI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	if uint32(bI) <= uint32(au) {
		goto bB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(dg+au<<2)))
	if uint32(fW) <= uint32(dd) {
		goto bC
	}
	dh = 0
bD:
	di = dh
	dj = 1
	goto bv
bC:
	fX = *(*int32)(unsafe.Add(a, uint32(dg+df<<2)))
	dh = base.B2i32(uint32(dd) < uint32(fX))
	goto bD
bw:
	dk = 0
	m.StepsLeft = b - 1
	Fn11114(m, k, 134, dk, 1)
	a = m.M
	b = m.StepsLeft
	c = dk
	goto a
by:
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(R)+756)) = dn - bJ
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+752))
	do = (f2 + bJ) & 3
	*(*int32)(unsafe.Add(a, uint32(R)+752)) = do
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(R+do<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(f3)
	dp = bJ
	goto bz
I:
	dw = bG + dr<<5
	y = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+532))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) < uint32(h) {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn10874(m, z, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.StepsLeft = b - 1
	Fn10874(m, ay, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	m.StepsLeft = b - 1
	Fn10874(m, av, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn10874(m, U, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10874(m, T, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(S+x<<2)))
	if uint32(f6) <= uint32(w) {
		goto bJ
	}
	aw = 0
bK:
	ds = g - 2
	if uint32(ds) <= uint32(aw) {
		goto bL
	}
	ax = aw
	bK = ds
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 1
	du = int32(uint32(bK-ax)>>(uint(dt)%32)) + ax
	ay = du + dt
	if uint32(g) <= uint32(ay) {
		goto bF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S+ay<<2)))
	ga = base.B2i32(uint32(w) < uint32(bL))
	if uint32(w) < uint32(bL) {
		goto bN
	}
	bM = bK
bO:
	if uint32(w) < uint32(bL) {
		goto bP
	}
	az = ay
bQ:
	if uint32(az) < uint32(bM) {
		ax = az
		bK = bM
		goto bM
	}
	bN = az
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bN
	bO = bN
J:
	dv = bO
	goto I
bJ:
	T = x + 1
	if uint32(g) <= uint32(T) {
		goto bI
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(S+T<<2)))
	if uint32(w) < uint32(f7) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = T
	U = x + 2
	if uint32(g) <= uint32(U) {
		goto bH
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(S+U<<2)))
	if uint32(w) < uint32(f8) {
		bO = T
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = U
	av = x + 3
	if uint32(g) <= uint32(av) {
		goto bG
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(S+av<<2)))
	if uint32(w) < uint32(f9) {
		bO = U
		goto J
	}
	aw = av
	goto bK
bS:
	dv = x
	goto I
bL:
	bN = aw
	goto bR
bN:
	bM = du
	goto bO
bP:
	az = ax
	goto bQ
K:
	if dv != dA {
		goto e
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	dB = gg
	goto bx
bT:
	m.StepsLeft = b - 1
	Fn10874(m, aD, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn10874(m, aA, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn10874(m, X, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn10874(m, W, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(V+z<<2)))
	if uint32(gb) <= uint32(y) {
		goto bX
	}
	aB = 0
bY:
	dx = h - 2
	if uint32(dx) <= uint32(aB) {
		goto bZ
	}
	aC = aB
	bP = dx
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 1
	dz = int32(uint32(bP-aC)>>(uint(dy)%32)) + aC
	aD = dz + dy
	if uint32(h) <= uint32(aD) {
		goto bT
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V+aD<<2)))
	gf = base.B2i32(uint32(y) < uint32(bQ))
	if uint32(y) < uint32(bQ) {
		goto b1
	}
	bR = bP
b2:
	if uint32(y) < uint32(bQ) {
		goto b3
	}
	aE = aD
b4:
	if uint32(aE) < uint32(bR) {
		aC = aE
		bP = bR
		goto b0
	}
	bS = aE
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bS
	bT = bS
L:
	dA = bT
	goto K
bX:
	W = z + 1
	if uint32(h) <= uint32(W) {
		goto bW
	}
	gc = *(*int32)(unsafe.Add(a, uint32(V+W<<2)))
	if uint32(y) < uint32(gc) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = W
	X = z + 2
	if uint32(h) <= uint32(X) {
		goto bV
	}
	gd = *(*int32)(unsafe.Add(a, uint32(V+X<<2)))
	if uint32(y) < uint32(gd) {
		bT = W
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = X
	aA = z + 3
	if uint32(h) <= uint32(aA) {
		goto bU
	}
	ge = *(*int32)(unsafe.Add(a, uint32(V+aA<<2)))
	if uint32(y) < uint32(ge) {
		bT = X
		goto L
	}
	aB = aA
	goto bY
b6:
	dA = z
	goto K
bZ:
	bS = aB
	goto b5
b1:
	bR = dz
	goto b2
b3:
	aE = aC
	goto b4
F:
	dM = 0
	dN = d + 78
	Y = k - 948
	dO = *(*int32)(unsafe.Add(a, uint32(Y)+756))
	if dO != 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	gs = Fn3324(m, k, dN, dM)
	a = m.M
	b = m.StepsLeft
	dQ = gs
b8:
	if dQ == 0 {
		c = dM
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gt + dR
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dS - dR) & 3
	f = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+532))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(B) < uint32(i) {
		goto b9
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	Fn10874(m, aF, bW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if uint32(bW) <= uint32(aF) {
		goto ca
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(dH+aF<<2)))
	if uint32(gj) <= uint32(dE) {
		goto cb
	}
	dI = 0
cc:
	dJ = dI
	dK = 1
	goto bq
cb:
	gk = *(*int32)(unsafe.Add(a, uint32(dH+dG<<2)))
	dI = base.B2i32(uint32(dE) < uint32(gk))
	goto cc
br:
	dL = 0
	m.StepsLeft = b - 1
	Fn11114(m, k, 134, dL, 1)
	a = m.M
	b = m.StepsLeft
	c = dL
	goto a
b7:
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+756)) = dO - bX
	gq = *(*int32)(unsafe.Add(a, uint32(Y)+752))
	dP = (gq + bX) & 3
	*(*int32)(unsafe.Add(a, uint32(Y)+752)) = dP
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(Y+dP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(gr)
	dQ = bX
	goto b8
M:
	dX = bU + dS<<5
	C = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+532))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(D) < uint32(j) {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	m.StepsLeft = b - 1
	Fn10874(m, aJ, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.StepsLeft = b - 1
	Fn10874(m, aG, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m.StepsLeft = b - 1
	Fn10874(m, ab, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	Fn10874(m, aa, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(Z+B<<2)))
	if uint32(gu) <= uint32(A) {
		goto ci
	}
	aH = 0
cj:
	dT = i - 2
	if uint32(dT) <= uint32(aH) {
		goto ck
	}
	aI = aH
	bY = dT
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 1
	dV = int32(uint32(bY-aI)>>(uint(dU)%32)) + aI
	aJ = dV + dU
	if uint32(i) <= uint32(aJ) {
		goto ce
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z+aJ<<2)))
	gy = base.B2i32(uint32(A) < uint32(bZ))
	if uint32(A) < uint32(bZ) {
		goto cm
	}
	b0 = bY
cn:
	if uint32(A) < uint32(bZ) {
		goto co
	}
	aK = aJ
cp:
	if uint32(aK) < uint32(b0) {
		aI = aK
		bY = b0
		goto cl
	}
	b1 = aK
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = b1
	b2 = b1
N:
	dW = b2
	goto M
ci:
	aa = B + 1
	if uint32(i) <= uint32(aa) {
		goto ch
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2)))
	if uint32(A) < uint32(gv) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = aa
	ab = B + 2
	if uint32(i) <= uint32(ab) {
		goto cg
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Z+ab<<2)))
	if uint32(A) < uint32(gw) {
		b2 = aa
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ab
	aG = B + 3
	if uint32(i) <= uint32(aG) {
		goto cf
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Z+aG<<2)))
	if uint32(A) < uint32(gx) {
		b2 = ab
		goto N
	}
	aH = aG
	goto cj
cr:
	dW = B
	goto M
ck:
	b1 = aH
	goto cq
cm:
	b0 = dV
	goto cn
co:
	aK = aI
	goto cp
O:
	if dW != d1 {
		goto e
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	d2 = gE
	goto bs
cs:
	m.StepsLeft = b - 1
	Fn10874(m, aO, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, aL, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	Fn10874(m, ae, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, ad, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(ac+D<<2)))
	if uint32(gz) <= uint32(C) {
		goto cw
	}
	aM = 0
cx:
	dY = j - 2
	if uint32(dY) <= uint32(aM) {
		goto cy
	}
	aN = aM
	b3 = dY
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 1
	d0 = int32(uint32(b3-aN)>>(uint(dZ)%32)) + aN
	aO = d0 + dZ
	if uint32(j) <= uint32(aO) {
		goto cs
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac+aO<<2)))
	gD = base.B2i32(uint32(C) < uint32(b4))
	if uint32(C) < uint32(b4) {
		goto cA
	}
	b5 = b3
cB:
	if uint32(C) < uint32(b4) {
		goto cC
	}
	aP = aO
cD:
	if uint32(aP) < uint32(b5) {
		aN = aP
		b3 = b5
		goto cz
	}
	b6 = aP
cE:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = b6
	b7 = b6
P:
	d1 = b7
	goto O
cw:
	ad = D + 1
	if uint32(j) <= uint32(ad) {
		goto cv
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ac+ad<<2)))
	if uint32(C) < uint32(gA) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ad
	ae = D + 2
	if uint32(j) <= uint32(ae) {
		goto cu
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ac+ae<<2)))
	if uint32(C) < uint32(gB) {
		b7 = ad
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ae
	aL = D + 3
	if uint32(j) <= uint32(aL) {
		goto ct
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ac+aL<<2)))
	if uint32(C) < uint32(gC) {
		b7 = ae
		goto P
	}
	aM = aL
	goto cx
cF:
	d1 = D
	goto O
cy:
	b6 = aM
	goto cE
cA:
	b5 = d0
	goto cB
cC:
	aP = aN
	goto cD
a7:
	m.StepsLeft = b - 1
	gG = Fn2656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = gG
	goto a
j:
	d4 = ce
	goto ba
y:
	gR = 1002
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(gR)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	gT = gS & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(gT)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = is&-4294967296 | it
	ce = q
	goto j
a8:
	m.StepsLeft = b - 1
	gM = Fn2612(m, aQ, 20)
	a = m.M
	b = m.StepsLeft
	cd = gM
	goto a9
i:
	d5 = ck
	goto a1
w:
	g4 = 1002
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(g4)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	g6 = g5 & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(g6)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = iu&-4294967296 | iv
	ck = r
	goto i
aZ:
	m.StepsLeft = b - 1
	gZ = Fn2612(m, aT, 20)
	a = m.M
	b = m.StepsLeft
	cj = gZ
	goto a0
u:
	hj = 1052
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(hj)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	hl = hk & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(hl)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ix<<32 | iw
	aX = l
	goto h
aX:
	m.StepsLeft = b - 1
	he = Fn2612(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cr = he
	goto aY
d:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(es), 156, 0)
	a = m.M
	b = m.StepsLeft
	L = E
	goto c
q:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	L = E
	goto c
aO:
	if aY == 0 {
		goto d
	}
	ct = aY
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+8)))
	if int32(1)<<(uint(d9)%32)&212480 != 0 {
		goto cH
	}
	ea = 0
cI:
	if ea != 0 {
		goto aU
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if eb != 0 {
		ct = eb
		goto cG
	}
	goto d
cH:
	ea = base.B2i32(uint32(d9) <= 17)
	goto cI
aP:
	ee = base.B2i32(uint32(ed) <= 17)
	goto aQ
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ef != 0 {
		ah = ef
		goto p
	}
	if ec != 0 {
		goto q
	}
	goto d
aT:
	ah = ai
	ec = 1
	goto p
s:
	hE = 1056
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(hE)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	hG = hF & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(hG)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = iy&-4294967296 | es&4294967295
	L = t
	goto c
aV:
	m.StepsLeft = b - 1
	hz = Fn2612(m, aZ, 20)
	a = m.M
	b = m.StepsLeft
	cx = hz
	goto aW
Q:
	m.StepsLeft = b - 1
	hN = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hN == 0 {
		O = N
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iz = *(*int64)(unsafe.Add(a, uint32(eh+hO<<5)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hP = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	if uint32(hP) <= 19 {
		goto cJ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4 == 0 {
		goto R
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cB = (0-cA)&7 + cA
	cC = cB + 20
	hR = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if base.B2i32(uint32(hR) < uint32(cC))|base.B2i32(uint32(cC) < uint32(cA)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cC
	if cB != 0 {
		u = cB
		goto S
	}
R:
	m.StepsLeft = b - 1
	hS = Fn2611(m, a3, 20)
	a = m.M
	b = m.StepsLeft
	cD = hS
cK:
	if cD != 0 {
		u = cD
		goto S
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(hT)+73)) = uint8(hU)
	O = 0
	goto b
aL:
	if a1 != 0 {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	O = N
	goto b
cL:
	a2 = a1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if hL == 0 {
		goto cO
	}
cP:
	ei = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if ei != 0 {
		a2 = ei
		goto cN
	}
	goto cM
cO:
	hM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if hM == cy {
		goto Q
	}
	goto cP
aM:
	cz = a1
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+8)))
	if int32(1)<<(uint(ej)%32)&212488 != 0 {
		goto cR
	}
	ek = 0
cS:
	if ek != 0 {
		goto Q
	}
	el = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if el != 0 {
		cz = el
		goto cQ
	}
	goto aN
cR:
	ek = base.B2i32(uint32(ej) <= 17)
	goto cS
S:
	hV = 1055
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hV)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	hX = hW & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(hX)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = iz&-4294967296 | et&4294967295
	O = u
	goto b
cJ:
	m.StepsLeft = b - 1
	hQ = Fn2612(m, a3, 20)
	a = m.M
	b = m.StepsLeft
	cD = hQ
	goto cK
cT:
	m.StepsLeft = b - 1
	h1 = Fn2668(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h1
	goto a
aJ:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(em)+88)))
	if h0&128 != 0 {
		goto cT
	}
	goto aK
aG:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iB = *(*int64)(unsafe.Add(a, uint32(en+h7<<5)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	if uint32(h8) <= 15 {
		goto cU
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		goto T
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cF = (0-cE)&7 + cE
	cG = cF + 16
	ia = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if base.B2i32(uint32(ia) < uint32(cG))|base.B2i32(uint32(cG) < uint32(cE)) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cG
	if cF != 0 {
		F = cF
		goto U
	}
T:
	m.StepsLeft = b - 1
	ib = Fn2611(m, a5, 16)
	a = m.M
	b = m.StepsLeft
	cH = ib
cV:
	if cH != 0 {
		F = cH
		goto U
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	id = 1
	*(*uint8)(unsafe.Add(a, uint32(ic)+73)) = uint8(id)
	ep = 0
	goto aI
U:
	ie = 1072
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ie)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	ih = ig & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(ih)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = iB&-4294967296 | iA
	eo = F
	goto aH
cU:
	m.StepsLeft = b - 1
	h9 = Fn2612(m, a5, 16)
	a = m.M
	b = m.StepsLeft
	cH = h9
	goto cV
Y:
	ik = *(*int32)(unsafe.Add(a, uint32(cI)+104))
	*(*int32)(unsafe.Add(a, uint32(cI)+104)) = ik - 1
	goto Z
}
func Fn2710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, bt, d, p, t, u, an, ao, ap, bu, aq, ar, as, bv, bw, l int32
	var v, at, L, bx, au, av, aw, by, ax, bz, ay, w, az, bA, x, bB int32
	var bC, y, N, O, P, bD, bE, Q, bF, bG, bH, aA, R, S, aB, aC int32
	var bI, z, bJ, aD, aE, aF, q, aG, bK, aH, bL, T, A, bM, bN, B int32
	var U, V, W, bO, bP, X, bQ, bR, Y, bS, Z, bT, h, aI, j, aJ int32
	var bU, bV, aK, aL, bW, aM, aN, aO, bX, aP, bY, aQ, aR, bZ, aS, aT int32
	var aU, b0, b1, n, aV, aW, aX, aY, b2, aZ, b3, b4, a0, a1, c, aa int32
	var a2, a3, a4, b5, a5, i, b6, o, a6, a7, a8, C, D, b7, b8, E int32
	var ab, a9, ba, b9, ca, cb, ac, cc, r, bb, bc, cd, ce, bd, be, s int32
	var ad, cf, bf, cg, ch, ci, cj, ck, k, cl, bg, cm, F, cn, co, G int32
	var ae, af, ag, cp, cq, ah, cr, cs, f, H, ct, cu, cv, cw, cx, bh int32
	var I, cy, cz, J, ai, aj, ak, cA, cB, al, cC, cD, g, cE, cF, cG int32
	var cH, cI, bi, bj, cJ, bk, bl, bm, cK, cL, bn, bo, bp, cM, K, cN int32
	var bq, e int32
	var cO, cP, br, cQ, bs, cR int64
	am = 0
	bt = m.G0
	d = bt - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = am
	p = l0 + 624
	t = l0 + 628
	u = l0 + 948
	an = am
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ao != 0 {
		goto w
	}
	as = 0
	m.StepsLeft = b - 1
	bv = Fn3324(m, u, d+46, as)
	a = m.M
	b = m.StepsLeft
	if bv == as {
		e = an
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	l = bw
x:
	v = l & 255
	if v == 14 {
		e = 1
		goto b
	}
	at = 28
	L = 255
	if base.B2i32(uint32((l-at)&L) < uint32(at))|base.B2i32(uint32((l-73)&L) < 6)|(base.B2i32(v == 17)|base.B2i32(uint32((l-56)&L) < 16)) != 0 {
		goto j
	}
	switch v - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto j
	default:
	}
	if 2 < uint32((l-25)&255) {
		goto y
	}
j:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	au = bx << 5
	av = p + au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32((aw-17)&255) <= 1 {
		goto z
	}
	ax = (aw - 25) & 255
	if uint32(ax) <= 81 {
		goto A
	}
	ay = 0
B:
	w = ay
C:
	cO = *(*int64)(unsafe.Add(a, uint32(au+t)))
	if w == 536870925 {
		goto D
	}
E:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bB) <= 23 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	O = (0-N)&7 + N
	P = O + 24
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bD) < uint32(P))|base.B2i32(uint32(P) < uint32(N)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	if O != 0 {
		Z = O
		goto l
	}
k:
	m.StepsLeft = b - 1
	bE = Fn2611(m, x, 24)
	a = m.M
	b = m.StepsLeft
	Q = bE
G:
	if Q != 0 {
		Z = Q
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+73)) = uint8(bG)
	e = 0
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
f:
	bq = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 301, bq, 1)
	a = m.M
	b = m.StepsLeft
	e = bq
	goto b
H:
	e = 0
	goto b
I:
	cM = m.G0
	K = cM - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(K))) = S
	m.StepsLeft = b - 1
	cN = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cN
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bp = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 257, bp, 1)
	a = m.M
	b = m.StepsLeft
	e = bp
	goto b
K:
	if bo == 14 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 275, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = i
	goto b
w:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ao - ap
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = (bu + ap) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p+aq<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+46)) = uint8(ar)
	l = ar
	goto x
m:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = br
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bV = bU & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bV)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aK != 0 {
		goto M
	}
	aN = d + 47
	aO = 0
	m.StepsLeft = b - 1
	bX = Fn3324(m, u, aN, aO)
	a = m.M
	b = m.StepsLeft
	if bX == aO {
		goto H
	}
	aP = aN
N:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bY == 56 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b2 + aZ
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (b3 - aZ) & 3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	if b4 == 20 {
		goto P
	}
	if j <= 537002839 {
		goto Q
	}
	switch j - 537003151 {
	case 0:
		goto R
	case 1, 2, 3, 4, 5, 6, 7:
		goto d
	case 8:
		goto S
	default:
	}
	if j == 537002840 {
		goto T
	}
	if j != 537003535 {
		goto d
	}
	c = 25398120
a:
	if c == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a2 = 28
	if uint32(a2) <= uint32((aa-a2)&255) {
		goto U
	}
V:
	a4 = (aa - 25) & 255
	if uint32(a4) <= 81 {
		goto W
	}
	a5 = 0
X:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a5
	m.StepsLeft = b - 1
	Fn11114(m, l0, 143, d+16, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
l:
	bT = 1030
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bT)
	h = Z
	aI = w
	br = cO
	j = w
	goto m
y:
	if v != 20 {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = bH << 5
	R = *(*int32)(unsafe.Add(a, uint32(l0+640+aA)))
	if R&-268435456 != 268435456 {
		goto g
	}
	S = R & 268435455
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+276))
	if uint32(aC) <= uint32(S) {
		goto I
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+272))
	z = *(*int32)(unsafe.Add(a, uint32(bI+S<<2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bJ&1 == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aD == 0 {
		goto g
	}
	aE = 12
	aF = z + aD<<1 + aE
	q = z + aE
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = q + 2
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	aH = bK & 64512
	if aH != 55296 {
		goto Z
	}
	if aF == aG {
		goto f
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if bL&64512 != 56320 {
		goto f
	}
	T = q + 4
aa:
	if uint32(T) < uint32(aF) {
		q = T
		goto Y
	}
g:
	cP = *(*int64)(unsafe.Add(a, uint32(aA+t)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(bM) <= 23 {
		goto ab
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	V = (0-U)&7 + U
	W = V + 24
	bO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(bO) < uint32(W))|base.B2i32(uint32(W) < uint32(U)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	if V != 0 {
		Y = V
		goto o
	}
n:
	m.StepsLeft = b - 1
	bP = Fn2611(m, A, 24)
	a = m.M
	b = m.StepsLeft
	X = bP
ac:
	if X != 0 {
		Y = X
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+73)) = uint8(bR)
	e = 0
	goto b
z:
	by = *(*int32)(unsafe.Add(a, uint32(av)+16))
	w = by
	goto C
A:
	bz = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[6])))
	ay = bz
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(az)+168))
	*(*int32)(unsafe.Add(a, uint32(az)+168)) = bA + 1
	goto E
F:
	m.StepsLeft = b - 1
	bC = Fn2612(m, x, 24)
	a = m.M
	b = m.StepsLeft
	Q = bC
	goto G
Z:
	if aH != 56320 {
		T = aG
		goto aa
	}
	goto f
o:
	bS = 1036
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bS)
	h = Y
	aI = R
	br = cP
	j = 0
	goto m
ab:
	m.StepsLeft = b - 1
	bN = Fn2612(m, A, 24)
	a = m.M
	b = m.StepsLeft
	X = bN
	goto ac
M:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK - aL
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aM = (bW + aL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aM
	aP = p + aM<<5
	goto N
c:
	i = 0
	b6 = m.G0
	o = b6 - 32
	m.G0 = o
	a6 = l0 + 624
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a8 = a7 << 5
	C = a6 + a8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((D-17)&255) <= 1 {
		goto ad
	}
	m.StepsLeft = b - 1
	ce = Fn3364(m, D&255)
	a = m.M
	b = m.StepsLeft
	bd = D
	be = a8
	s = ce
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+be+628)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+5)))
	if cg&1 == 0 {
		goto af
	}
ag:
	if s == 536871040 {
		goto ah
	}
	if s != 536870925 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 8432773
	m.StepsLeft = b - 1
	ci = Fn2688(m, l0, ad, 171, o)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto h
	}
	k = 536870925
i:
	m.G0 = o + 32
	if k == 0 {
		e = i
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cQ = *(*int64)(unsafe.Add(a, uint32(t+cl<<5)))
	if k == 536870925 {
		goto ai
	}
aj:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(cn) <= 23 {
		goto ak
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+4))
	af = (0-ae)&7 + ae
	ag = af + 24
	cp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(cp) < uint32(ag))|base.B2i32(uint32(ag) < uint32(ae)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ag
	if af != 0 {
		f = af
		goto r
	}
q:
	m.StepsLeft = b - 1
	cq = Fn2611(m, F, 24)
	a = m.M
	b = m.StepsLeft
	ah = cq
al:
	if ah != 0 {
		f = ah
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+73)) = uint8(cs)
	e = i
	goto b
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aQ != 0 {
		goto am
	}
	aU = 0
	m.StepsLeft = b - 1
	b0 = Fn3324(m, u, d+47, aU)
	a = m.M
	b = m.StepsLeft
	if b0 == aU {
		goto an
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	n = b1
ao:
	aV = 28
	aW = 255
	if base.B2i32(uint32((n-aV)&aW) < uint32(aV))|base.B2i32(uint32((n-73)&aW) < 6) != 0 {
		goto c
	}
	aX = 255
	aY = n & aX
	if base.B2i32(aY == 17)|base.B2i32(uint32((n-56)&aX) < 16) != 0 {
		goto c
	}
	switch aY - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto c
	default:
	}
	if uint32((n-25)&255) < 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, 0, 1)
	a = m.M
	b = m.StepsLeft
an:
	e = 0
	goto b
am:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aQ - aR
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aS = (bZ + aR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p+aS<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aT)
	n = aT
	goto ao
P:
	a0 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 144, a0, 1)
	a = m.M
	b = m.StepsLeft
	e = a0
	goto b
ap:
	c = 25398056
	goto a
s:
	c = a1
	goto a
d:
	a1 = 0
	goto s
aq:
	if j == 537002652 {
		goto ap
	}
	goto d
ar:
	c = 25398160
	goto a
as:
	c = 25398152
	goto a
at:
	c = 25398144
	goto a
au:
	c = 25398136
	goto a
av:
	c = 25398128
	goto a
aw:
	c = 25398112
	goto a
ax:
	c = 25398104
	goto a
ay:
	c = 25398096
	goto a
az:
	c = 25398088
	goto a
aA:
	c = 25398080
	goto a
aB:
	c = 25398072
	goto a
aC:
	c = 25398064
	goto a
aD:
	c = 25398048
	goto a
aE:
	c = 25398040
	goto a
aF:
	c = 25398032
	goto a
aG:
	c = 25398024
	goto a
aH:
	c = 25398016
	goto a
aI:
	c = 25398008
	goto a
aJ:
	c = 25398000
	goto a
aK:
	c = 25397992
	goto a
aL:
	c = 25397984
	goto a
aM:
	c = 25397976
	goto a
aN:
	c = 25397968
	goto a
aO:
	c = 25397960
	goto a
aP:
	c = 25397952
	goto a
aQ:
	c = 25397944
	goto a
aR:
	c = 25397936
	goto a
aS:
	c = 25397928
	goto a
aT:
	c = 25397920
	goto a
aU:
	c = 25397912
	goto a
aV:
	c = 25397904
	goto a
aW:
	c = 25397896
	goto a
aX:
	c = 25397888
	goto a
aY:
	c = 25397880
	goto a
aZ:
	c = 25397872
	goto a
a0:
	c = 25397864
	goto a
a1:
	c = 25397856
	goto a
S:
	c = 25397848
	goto a
R:
	c = 25397840
	goto a
a2:
	c = 25397832
	goto a
a3:
	c = 25397824
	goto a
a4:
	c = 25397816
	goto a
a5:
	c = 25397808
	goto a
T:
	c = 25397800
	goto a
a6:
	c = 25397792
	goto a
a7:
	c = 25397784
	goto a
a8:
	c = 25397776
	goto a
a9:
	c = 25397768
	goto a
ba:
	c = 25397760
	goto a
bb:
	c = 25397752
	goto a
bc:
	c = 25397744
	goto a
bd:
	c = 25397736
	goto a
be:
	c = 25397728
	goto a
bf:
	c = 25397720
	goto a
Q:
	switch j - 536870934 {
	case 0:
		goto aC
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto d
	case 4:
		goto aB
	case 7:
		goto bd
	case 18:
		goto bc
	case 20:
		goto bb
	case 23:
		goto aM
	case 34:
		goto ba
	case 38:
		goto a9
	case 53:
		goto a8
	case 57:
		goto a7
	case 58:
		goto aA
	case 61:
		goto a6
	case 89:
		goto a5
	case 98:
		goto aJ
	case 111:
		goto aN
	case 112:
		goto aL
	case 114:
		a1 = 25397712
		goto s
	case 118:
		goto a4
	case 128:
		goto a3
	case 136:
		goto az
	case 142:
		goto ay
	case 185:
		goto aI
	case 186:
		goto aO
	case 197:
		goto a1
	case 199:
		goto aH
	case 230:
		goto ax
	case 252:
		goto aw
	case 288:
		goto a0
	case 303:
		goto be
	case 332:
		goto aG
	case 344:
		goto aF
	case 346:
		goto aE
	case 350:
		goto aD
	case 374:
		goto aZ
	case 387:
		goto av
	case 401:
		goto at
	case 408:
		goto au
	case 415:
		goto aK
	case 417:
		goto aY
	case 418:
		goto as
	case 422:
		goto aX
	case 423:
		goto aW
	case 447:
		goto bf
	case 448:
		goto aV
	case 451:
		goto aU
	case 470:
		goto aT
	case 475:
		goto aS
	case 477:
		goto aR
	case 489:
		goto aQ
	case 491:
		goto aP
	case 502:
		goto ar
	case 508:
		goto a2
	default:
		goto aq
	}
U:
	a3 = aa - 93
	if base.B2i32(13 < uint32(a3))|base.B2i32(int32(1)<<(uint(a3)%32)&12295 == 0) != 0 {
		goto c
	}
	goto V
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[7])))
	a5 = b5
	goto X
bg:
	m.StepsLeft = b - 1
	Fn10874(m, ab, ba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if E&-268435456 == 268435456 {
		goto bh
	}
	ac = E & -268238848
	if ac != 537001984 {
		goto bi
	}
	r = 2
e:
	if r != b8-b7 {
		goto bj
	}
	bb = D
bk:
	bc = a7 << 5
	cd = *(*int32)(unsafe.Add(a, uint32(a6+bc)+16))
	bd = bb
	be = bc
	s = cd
	goto ae
bh:
	ab = E & 268435455
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+276))
	if uint32(ba) <= uint32(ab) {
		goto bg
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a9)+272))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+ab<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	r = cb
	goto e
bl:
	r = 3
	goto e
bi:
	if ac == 536936448 {
		r = 1
		goto e
	}
	if ac != 536870912 {
		goto bl
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E&65535*12)+uint32(_consts[8])))
	r = cc
	goto e
bj:
	bb = 126
	goto bk
h:
	k = 0
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8482065
	m.StepsLeft = b - 1
	ck = Fn2688(m, l0, ad, 171, o+16)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		k = 536871040
		goto i
	}
	goto h
p:
	m.StepsLeft = b - 1
	cj = Fn2679(m, l0, s, ad, i, bd&255)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto h
	}
	k = s
	goto i
af:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+33)))
	if ch&64 == 0 {
		goto p
	}
	goto ag
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(bg)+168))
	*(*int32)(unsafe.Add(a, uint32(bg)+168)) = cm + 1
	goto aj
r:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	ct = 1030
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cQ
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cv = cu & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bs = *(*int64)(unsafe.Add(a, uint32(t+cw<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bs
	m.StepsLeft = b - 1
	cx = Fn2682(m, l0, k, 9, d+8, H)
	a = m.M
	b = m.StepsLeft
	if cx == H {
		e = i
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(cy) <= 23 {
		goto bm
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aj = (0-ai)&7 + ai
	ak = aj + 24
	cA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(cA) < uint32(ak))|base.B2i32(uint32(ak) < uint32(ai)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ak
	if aj != 0 {
		g = aj
		goto u
	}
t:
	m.StepsLeft = b - 1
	cB = Fn2611(m, I, 24)
	a = m.M
	b = m.StepsLeft
	al = cB
bn:
	if al != 0 {
		g = al
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(cC)+73)) = uint8(cD)
	e = i
	goto b
ak:
	m.StepsLeft = b - 1
	co = Fn2612(m, F, 24)
	a = m.M
	b = m.StepsLeft
	ah = co
	goto al
u:
	cE = 1081
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cG = cF & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = base.I64_extend_i32_u(bh)<<32 | cR
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bh
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(cH))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 12
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = cI + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bi != 0 {
		goto bo
	}
	bm = 0
	m.StepsLeft = b - 1
	cK = Fn3324(m, u, d+47, bm)
	a = m.M
	b = m.StepsLeft
	if cK == bm {
		e = i
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	bn = cL
bp:
	bo = bn & 255
	if bo == 3 {
		an = i
		goto v
	}
	goto K
bm:
	m.StepsLeft = b - 1
	cz = Fn2612(m, I, 24)
	a = m.M
	b = m.StepsLeft
	al = cz
	goto bn
bo:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bi - bj
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bk = (cJ + bj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p+bk<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bl)
	bn = bl
	goto bp
L:
	e = 1
	goto b
}
func Fn2793(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, eX, d, E, aU, eY, eZ, ai, bX, aV, e0, e1, aW, aX, bY, e2 int32
	var n, bZ, b0, e3, b1, b2, e4, e5, aY, e6, aj, b3, e7, b4, e8, e9 int32
	var b5, b6, fa, fb, fc, b7, fd, fe, b8, ff, fg, b9, fh, F, fi, aZ int32
	var fj, ca, fk, cb, a0, fl, fm, cc, fn, fo, fp, fq, cd, fr, ce, fs int32
	var ft, z, fu, fv, fw, a1, cf, G, fx, a2, fy, cg, fz, ch, a3, H int32
	var fA, a4, fB, ci, fC, cj, a5, ck, fD, cl, fE, a6, fF, fG, cm, cn int32
	var fH, co, fI, a7, cp, a8, I, a9, cq, cr, ba, cs, fJ, ct, fK, ak int32
	var cu, bb, cv, fL, fM, cw, cx, cy, fN, cz, fO, fP, fQ, cA, cB, J int32
	var cC, bc, fR, cD, fS, fT, cE, fU, cF, cG, f, p, q, i, K, fV int32
	var L, fW, N, fX, al, fY, am, cH, an, bd, cI, cJ, ao, be, fZ, bf int32
	var ap, bg, bh, cK, cL, r, s, j, O, f0, P, f1, Q, f2, aq, f3 int32
	var ar, cM, as, bi, cN, cO, at, bj, f4, bk, au, bl, bm, cP, f5, cQ int32
	var bn, cR, cS, bo, cT, f6, cU, f7, av, cV, bp, cW, f8, f9, cX, cY int32
	var cZ, ga, c0, gb, gc, gd, c1, c2, R, c3, bq, ge, c4, gf, gg, c5 int32
	var gh, c6, c7, g, t, u, k, S, gi, T, gj, U, gk, aw, gl, ax int32
	var c8, ay, br, c9, da, az, bs, gm, bt, aA, bu, bv, db, dc, v, w int32
	var l, V, gn, W, gp, X, gq, aB, gr, aC, dd, aD, bw, de, df, aE int32
	var bx, gs, by, aF, bz, bA, dg, gt, dh, gu, di, gv, Y, gw, bB, gx int32
	var dj, gy, dk, bC, gz, bD, gA, Z, dl, gB, dm, gC, A, gD, dn, h int32
	var gE, bE, gF, gG, do, dp, dq, gH, dr, ds, gI, gJ, dt, gK, du, dv int32
	var gL, dw, dx, gM, dy, gN, gO, dz, gP, B, gQ, gR, gS, bF, dA, gT int32
	var gU, o, dB, dC, dD, gV, dE, dF, gW, gX, dG, C, dH, dI, dJ, gY int32
	var dK, dL, gZ, g0, dM, aa, g1, dN, g2, g3, g4, g5, bG, g6, ab, g7 int32
	var g8, g9, ha, aG, dO, bH, dP, dQ, dR, dS, ac, dT, dU, dV, dW, ad int32
	var hb, hc, hd, dX, dY, aH, bI, he, ae, hf, hg, hh, hi, aI, dZ, aJ int32
	var hj, hk, d0, d1, bJ, d2, d3, d4, d5, hl, d6, aK, hm, d7, hn, ho int32
	var hp, aL, aM, bK, d8, d9, ea, hq, hr, aN, eb, bL, bM, ec, hs, ht int32
	var hu, ed, hv, hw, hx, hy, hz, bN, ee, ef, eg, hA, eh, hB, hC, hD int32
	var ei, ej, ek, aO, hE, hF, el, em, aP, hG, e, hH, en, hI, hJ, bO int32
	var hK, eo, ep, eq, hL, er, es, hM, hN, et, x, hO, eu, ev, hP, ew int32
	var ex, hQ, hR, ey, hS, bP, hT, hU, hV, hW, hX, ez, hY, y, hZ, aQ int32
	var aR, bQ, eA, eB, eC, h0, h1, aS, eD, bR, bS, eE, h2, h3, h4, eF int32
	var h5, h6, h7, h8, h9, bT, eG, eH, eI, ia, eJ, ib, ic, id, eK, eL int32
	var eM, aT, ie, ig, eN, eO, D, ih, ii, ij, af, ik, il, eP, eQ, im int32
	var in, eR, io, ip, eS, iq, bU, ir, ag, eT, is, eU, ah, eV, eW, c int32
	var bV, it int32
	_, _, _, _ = fZ, f4, gm, gs
	bW = 0
	eX = m.G0
	d = eX - 96
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aU == bW {
		goto H
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aU)+104))
	*(*int32)(unsafe.Add(a, uint32(aU)+104)) = eZ + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aV == 0 {
		aW = bX
		aX = ai
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)+104))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+108))
	if uint32(e1) <= uint32(e0) {
		bY = ai
		goto I
	}
	aW = bX
	aX = ai
l:
	if uint32(aW) < uint32(d) {
		goto J
	}
	bY = aX
I:
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+72)) = uint8(e2)
	c = 0
a:
	bV = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if bV != 0 {
		goto K
	}
L:
	m.G0 = d + 96
	m.StepsLeft = b
	return c
J:
	n = l0 + 936
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bZ != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	e4 = Fn3341(m, n, d+83, 1)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		goto N
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	aY = e5
O:
	switch aY - 2 {
	case 0:
		c = 7
		goto a
	default:
		z = aY
	case 11:
		goto P
	case 27:
		goto Q
	case 28:
		goto R
	case 30:
		goto S
	case 33:
		goto T
	case 34:
		goto U
	case 35:
		goto V
	case 36:
		goto W
	case 37:
		goto X
	case 38:
		goto Y
	case 40:
		goto Z
	case 41:
		goto aa
	case 42:
		goto ab
	case 44:
		goto ac
	case 45:
		goto ad
	case 46:
		goto ae
	case 47:
		goto af
	case 48:
		goto ag
	case 49:
		goto ah
	case 50:
		goto ai
	case 51:
		goto aj
	case 56:
		goto ak
	case 69:
		goto al
	}
am:
	if z != 58 {
		goto an
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	a1 = fw
ao:
	cf = 0
	if base.B2i32(a1&6 == cf)|base.B2i32(a1&16384 == cf) != 0 {
		ck = 58
		goto m
	}
	G = 0
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fx + a2
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fy - a2) & 3
	m.StepsLeft = b - 1
	cg = Fn2780(m, l0, G, l1, a2, G)
	a = m.M
	b = m.StepsLeft
	if cg == G {
		a3 = G
		goto n
	}
	m.StepsLeft = b - 1
	fz = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		a3 = G
		goto n
	}
	if cg == 32 {
		goto ap
	}
	ch = 1
aq:
	a3 = ch
n:
	c = a3
	goto a
H:
	eY = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aW = eY
	aX = E
	goto l
M:
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bZ - b0
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b1 = (e3 + b0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b1<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(b2)
	aY = b2
	goto O
N:
	c = 0
	goto a
ae:
	eW = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 219, eW, 1)
	a = m.M
	b = m.StepsLeft
	c = eW
	goto a
ad:
	eV = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 185, eV, 1)
	a = m.M
	b = m.StepsLeft
	c = eV
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	c = 0
	goto a
ai:
	ij = m.G0
	af = ij - 16
	m.G0 = af
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ik != 0 {
		goto ar
	}
	eQ = 0
	m.StepsLeft = b - 1
	im = Fn3341(m, l0+936, af+15, eQ)
	a = m.M
	b = m.StepsLeft
	if im == eQ {
		ah = 0
		goto e
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = in + eR
	io = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (io - eR) & 3
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(af)+15)))
	eS = ip
as:
	switch eS&255 - 8 {
	case 0, 7:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	ah = 0
e:
	m.G0 = af + 16
	c = ah
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8445168
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8440814
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+48, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
ag:
	m.StepsLeft = b - 1
	ii = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	c = ii
	goto a
ac:
	m.StepsLeft = b - 1
	ih = Fn2801(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ih
	goto a
af:
	hZ = m.G0
	aQ = hZ - 16
	m.G0 = aQ
	aR = l0 + 624
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eA = aR + bQ<<5
	eB = l0 + 936
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eC != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	h6 = Fn3341(m, eB, aQ+15, 1)
	a = m.M
	b = m.StepsLeft
	if h6 == 0 {
		goto av
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	h8 = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bT = h9
	eG = h8
	eH = h7 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eH
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bT - 1) & 3
	eI = l0 + 88
	m.StepsLeft = b - 1
	ia = Fn3273(m, eI, eG)
	a = m.M
	b = m.StepsLeft
	eJ = aR + bT<<5
	ib = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	m.StepsLeft = b - 1
	ic = Fn3273(m, eI, ib)
	a = m.M
	b = m.StepsLeft
	if ia != ic {
		goto o
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	eK = id
ax:
	switch eK & 255 {
	case 0, 2, 14:
		goto ay
	case 1:
		goto o
	default:
	}
	aT = 0
	m.StepsLeft = b - 1
	ie = Fn2780(m, l0, aT, l1, 1, aT)
	a = m.M
	b = m.StepsLeft
	if ie == aT {
		D = aT
		goto c
	}
	m.StepsLeft = b - 1
	ig = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if ig != 0 {
		goto az
	}
	eN = 0
aA:
	D = eN
c:
	m.G0 = aQ + 16
	c = D
	goto a
Z:
	hG = m.G0
	e = hG - 16
	m.G0 = e
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	en = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(en)+5)))
	if hI&1 == 0 {
		goto aB
	}
aC:
	bO = 0
	m.StepsLeft = b - 1
	hK = Fn2693(m, l0, 286, bO)
	a = m.M
	b = m.StepsLeft
	if hK == bO {
		y = bO
		goto b
	}
aD:
	eo = l0 + 936
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ep != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	hM = Fn3341(m, eo, e+14, 2)
	a = m.M
	b = m.StepsLeft
	if hM == 0 {
		goto aF
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	et = hN
aG:
	if et == 15 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 271, 0)
	a = m.M
	b = m.StepsLeft
aF:
	y = 0
b:
	m.G0 = e + 16
	c = y
	goto a
aa:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+4)))
	if hn&4 != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8469615
	m.StepsLeft = b - 1
	Fn11114(m, l0, 170, d+32, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
W:
	bI = 0
	he = m.G0
	ae = he - 16
	m.G0 = ae
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hg = *(*int32)(unsafe.Add(a, uint32(l0+hf<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bI
	m.StepsLeft = b - 1
	hh = Fn2809(m, l0, l1, ae+12)
	a = m.M
	b = m.StepsLeft
	if hh == bI {
		aK = bI
		goto i
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(hi)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if dZ != 0 {
		goto aK
	}
	if aI != 0 {
		goto aL
	}
aM:
	d5 = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, hg, 295, d5)
	a = m.M
	b = m.StepsLeft
	aK = d5
i:
	m.G0 = ae + 16
	c = aK
	goto a
X:
	bG = 0
	g6 = m.G0
	ab = g6 - 16
	m.G0 = ab
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+g7<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bG
	m.StepsLeft = b - 1
	g9 = Fn2809(m, l0, l1, ab+12)
	a = m.M
	b = m.StepsLeft
	if g9 == bG {
		aH = bG
		goto j
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(ha)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if dO == 0 {
		goto aN
	}
	if aG == 0 {
		goto f
	}
	dS = 0
	ac = aG
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if int32(1)<<(uint(dT)%32)&212480 != 0 {
		goto aO
	}
	dU = 0
aP:
	if dU == 0 {
		goto aQ
	}
	dW = ac
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if ad == 0 {
		goto q
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if hb != 0 {
		goto aS
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if hc != dO {
		dW = ad
		goto aR
	}
aT:
	m.StepsLeft = b - 1
	hd = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = hd
j:
	m.G0 = ab + 16
	c = aH
	goto a
S:
	m.StepsLeft = b - 1
	g5 = Fn2795(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g5
	goto a
V:
	m.StepsLeft = b - 1
	g4 = Fn2794(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g4
	goto a
T:
	gS = 13
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(gS)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dA = 16
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bF + dA
	gT = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = gT
	gU = m.G0
	o = gU - dA
	m.G0 = o
	dB = l0 + 936
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dC != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	gW = Fn3341(m, dB, o+14, 2)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		goto aV
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	dG = gX
aW:
	if dG&255 == 15 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
aV:
	aa = 0
g:
	m.G0 = o + 16
	if aa != 0 {
		goto aY
	}
	dN = 0
aZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3
	c = dN
	goto a
U:
	A = 0
	gD = m.G0
	dn = 16
	h = gD - dn
	m.G0 = h
	gE = 12
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(gE)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + dn
	gF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gF
	m.StepsLeft = b - 1
	gG = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gG == A {
		B = A
		goto d
	}
	do = l0 + 936
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dp != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	gI = Fn3341(m, do, h+14, 2)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		B = A
		goto d
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	dt = gJ
a1:
	if dt != 35 {
		goto a2
	}
	m.StepsLeft = b - 1
	gK = Fn2792(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		B = A
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if du != 0 {
		goto a3
	}
	dx = h + 15
	m.StepsLeft = b - 1
	gM = Fn3341(m, do, dx, 1)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		B = A
		goto d
	}
	dy = dx
a4:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if gN != 2 {
		goto a5
	}
a6:
	B = 1
d:
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR
	m.G0 = h + 16
	c = B
	goto a
R:
	m.StepsLeft = b - 1
	gC = Fn2790(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = gC
	goto a
ab:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gz + bD
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gA - bD) & 3
	Z = 0
	m.StepsLeft = b - 1
	dl = Fn2780(m, l0, Z, l1, bD, Z)
	a = m.M
	b = m.StepsLeft
	if dl == Z {
		c = Z
		goto a
	}
	m.StepsLeft = b - 1
	gB = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		c = Z
		goto a
	}
	if dl == 32 {
		goto a7
	}
	dm = 1
a8:
	c = dm
	goto a
m:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fD != 0 {
		goto a9
	}
	a6 = 0
	m.StepsLeft = b - 1
	fF = Fn3341(m, n, d+82, a6)
	a = m.M
	b = m.StepsLeft
	if fF == a6 {
		c = a6
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cm = 1
	cn = fG + cm
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cn
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	co = (fH - cm) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = co
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	a7 = co
	cp = fI
	a8 = base.B2i32(cn == 0)
ba:
	switch cp - 57 {
	case 0:
		goto bb
	default:
	case 6:
		goto bc
	}
h:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+82)))
	di = gu
bd:
	if di == 5 {
		goto be
	}
	Y = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gw + bB
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gx - bB) & 3
	m.StepsLeft = b - 1
	dj = Fn2780(m, l0, Y, l1, bB, Y)
	a = m.M
	b = m.StepsLeft
	if dj == Y {
		bC = Y
		goto r
	}
	m.StepsLeft = b - 1
	gy = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if gy == 0 {
		bC = Y
		goto r
	}
	if dj == 32 {
		goto bf
	}
	dk = 1
bg:
	bC = dk
r:
	c = bC
	goto a
an:
	if base.B2i32(z == 17)|base.B2i32(uint32(z-73) < 6)|base.B2i32(uint32((z-56)&255) < 16) != 0 {
		ck = z
		goto m
	}
	H = 0
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fA + a4
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fB - a4) & 3
	m.StepsLeft = b - 1
	ci = Fn2780(m, l0, H, l1, a4, H)
	a = m.M
	b = m.StepsLeft
	if ci == H {
		a5 = H
		goto s
	}
	m.StepsLeft = b - 1
	fC = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		a5 = H
		goto s
	}
	if ci == 32 {
		goto bh
	}
	cj = 1
bi:
	a5 = cj
s:
	c = a5
	goto a
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if cc&16390 != 2 {
		a1 = cc
		goto ao
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	m.StepsLeft = b - 1
	fp = m.T0[fo].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+26)))
	if fq == 0 {
		goto bj
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = fs | 16384
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	z = ft
	goto am
al:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if e8 != 0 {
		goto bk
	}
	b6 = 0
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	b7 = 32772
	m.StepsLeft = b - 1
	fd = Fn3341(m, n, d+84, base.B2i32(fc&b7 == b7))
	a = m.M
	b = m.StepsLeft
	if fd == b6 {
		c = b6
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fe + b8
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ff - b8) & 3
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	b9 = fg
bl:
	if b9&255 == 5 {
		goto bm
	}
	F = 0
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fi + aZ
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fj - aZ) & 3
	m.StepsLeft = b - 1
	ca = Fn2780(m, l0, F, l1, aZ, F)
	a = m.M
	b = m.StepsLeft
	if ca == F {
		a0 = F
		goto t
	}
	m.StepsLeft = b - 1
	fk = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if fk == 0 {
		a0 = F
		goto t
	}
	if ca == 32 {
		goto bn
	}
	cb = 1
bo:
	a0 = cb
t:
	c = a0
	goto a
Y:
	aj = 0
	m.StepsLeft = b - 1
	b3 = Fn2783(m, l0, l1, 1057, aj, aj)
	a = m.M
	b = m.StepsLeft
	if b3 == aj {
		c = aj
		goto a
	}
	m.StepsLeft = b - 1
	e7 = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		goto bp
	}
	b4 = 0
bq:
	c = b4
	goto a
P:
	m.StepsLeft = b - 1
	e6 = Fn2782(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = e6
	goto a
bp:
	b4 = b3
	goto bq
bk:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(e9+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(b5)
	b9 = b5
	goto bl
bm:
	m.StepsLeft = b - 1
	fh = Fn2785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = fh
	goto a
bn:
	cb = 3
	goto bo
bj:
	cd = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, cd, 1)
	a = m.M
	b = m.StepsLeft
	c = cd
	goto a
ap:
	ch = 3
	goto aq
bh:
	cj = 3
	goto bi
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(cl+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+82)) = uint8(fE)
	a7 = cl
	cp = ck
	a8 = bW
	goto ba
bb:
	bn = l0 + 624
	cR = bn + a7<<5
	if a8 != 0 {
		goto u
	}
	cS = d + 84
	bo = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	cU = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)+528))
	av = f6 - f7
	cV = av + 1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(cV) < uint32(bp) {
		goto br
	}
	cY = cU
	cZ = cU
bs:
	*(*uint8)(unsafe.Add(a, uint32(cS)+1)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cY)
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if ga == 0 {
		goto bt
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if gb == 0 {
		goto u
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bn+(gc+1)&3<<5))))
	dh = gd
bu:
	if dh&255 != 29 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8440808
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+16, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
bc:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+82)))
	switch I - 11 {
	case 0:
		goto bv
	default:
	case 2:
		goto v
	}
	if base.B2i32(uint32((I-56)&255) < 16)|base.B2i32(uint32(I-73) < 6) != 0 {
		goto v
	}
	if I != 17 {
		di = I
		goto bd
	}
v:
	a9 = l0 + 624
	cq = a9 + a7<<5
	if a8 != 0 {
		goto w
	}
	cr = d + 84
	ba = l0 + 88
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ct = 0
	fK = *(*int32)(unsafe.Add(a, uint32(ba)+528))
	ak = fJ - fK
	cu = ak + 1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uint32(cu) < uint32(bb) {
		goto bw
	}
	cx = ct
	cy = ct
bx:
	*(*uint8)(unsafe.Add(a, uint32(cr)+1)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cx)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if fN == 0 {
		goto by
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if fO == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a9+(fP+1)&3<<5))))
	cQ = fQ
bz:
	if cQ&255 == 1 {
		goto h
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8440836
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
w:
	cA = 0
	cB = d + 84
	J = n - 936
	cC = *(*int32)(unsafe.Add(a, uint32(J)+756))
	if cC != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	fT = Fn3341(m, n, cB, cA)
	a = m.M
	b = m.StepsLeft
	cE = fT
bB:
	if cE == 0 {
		c = cA
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fU + cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cG - cF) & 3
	f = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+532))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(q) < uint32(i) {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn10874(m, q, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.StepsLeft = b - 1
	Fn10874(m, ak, bb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	if uint32(bb) <= uint32(ak) {
		goto bD
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(cv+ak<<2)))
	if uint32(fL) <= uint32(cs) {
		goto bE
	}
	cw = 0
bF:
	cx = cw
	cy = 1
	goto bx
bE:
	fM = *(*int32)(unsafe.Add(a, uint32(cv+cu<<2)))
	cw = base.B2i32(uint32(cs) < uint32(fM))
	goto bF
by:
	cz = 0
	m.StepsLeft = b - 1
	Fn11114(m, n, 134, cz, 1)
	a = m.M
	b = m.StepsLeft
	c = cz
	goto a
bA:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(J)+756)) = cC - bc
	fR = *(*int32)(unsafe.Add(a, uint32(J)+752))
	cD = (fR + bc) & 3
	*(*int32)(unsafe.Add(a, uint32(J)+752)) = cD
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(J+cD<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(fS)
	cE = bc
	goto bB
x:
	cL = a9 + cG<<5
	r = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+532))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(s) < uint32(j) {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn10874(m, s, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn10874(m, ao, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10874(m, al, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn10874(m, N, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	Fn10874(m, L, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(K+q<<2)))
	if uint32(fV) <= uint32(p) {
		goto bL
	}
	am = 0
bM:
	cH = i - 2
	if uint32(cH) <= uint32(am) {
		goto bN
	}
	an = am
	bd = cH
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 1
	cJ = int32(uint32(bd-an)>>(uint(cI)%32)) + an
	ao = cJ + cI
	if uint32(i) <= uint32(ao) {
		goto bH
	}
	be = *(*int32)(unsafe.Add(a, uint32(K+ao<<2)))
	fZ = base.B2i32(uint32(p) < uint32(be))
	if uint32(p) < uint32(be) {
		goto bP
	}
	bf = bd
bQ:
	if uint32(p) < uint32(be) {
		goto bR
	}
	ap = ao
bS:
	if uint32(ap) < uint32(bf) {
		an = ap
		bd = bf
		goto bO
	}
	bg = ap
bT:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = bg
	bh = bg
y:
	cK = bh
	goto x
bL:
	L = q + 1
	if uint32(i) <= uint32(L) {
		goto bK
	}
	fW = *(*int32)(unsafe.Add(a, uint32(K+L<<2)))
	if uint32(p) < uint32(fW) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = L
	N = q + 2
	if uint32(i) <= uint32(N) {
		goto bJ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(K+N<<2)))
	if uint32(p) < uint32(fX) {
		bh = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = N
	al = q + 3
	if uint32(i) <= uint32(al) {
		goto bI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K+al<<2)))
	if uint32(p) < uint32(fY) {
		bh = N
		goto y
	}
	am = al
	goto bM
bU:
	cK = q
	goto x
bN:
	bg = am
	goto bT
bP:
	bf = cJ
	goto bQ
bR:
	ap = an
	goto bS
z:
	if cK != cP {
		goto h
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cQ = f5
	goto bz
bV:
	m.StepsLeft = b - 1
	Fn10874(m, at, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn10874(m, aq, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, Q, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	Fn10874(m, P, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(O+s<<2)))
	if uint32(f0) <= uint32(r) {
		goto bZ
	}
	ar = 0
b0:
	cM = j - 2
	if uint32(cM) <= uint32(ar) {
		goto b1
	}
	as = ar
	bi = cM
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 1
	cO = int32(uint32(bi-as)>>(uint(cN)%32)) + as
	at = cO + cN
	if uint32(j) <= uint32(at) {
		goto bV
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O+at<<2)))
	f4 = base.B2i32(uint32(r) < uint32(bj))
	if uint32(r) < uint32(bj) {
		goto b3
	}
	bk = bi
b4:
	if uint32(r) < uint32(bj) {
		goto b5
	}
	au = at
b6:
	if uint32(au) < uint32(bk) {
		as = au
		bi = bk
		goto b2
	}
	bl = au
b7:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = bl
	bm = bl
A:
	cP = bm
	goto z
bZ:
	P = s + 1
	if uint32(j) <= uint32(P) {
		goto bY
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(O+P<<2)))
	if uint32(r) < uint32(f1) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = P
	Q = s + 2
	if uint32(j) <= uint32(Q) {
		goto bX
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(O+Q<<2)))
	if uint32(r) < uint32(f2) {
		bm = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = Q
	aq = s + 3
	if uint32(j) <= uint32(aq) {
		goto bW
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(O+aq<<2)))
	if uint32(r) < uint32(f3) {
		bm = Q
		goto A
	}
	ar = aq
	goto b0
b8:
	cP = s
	goto z
b1:
	bl = ar
	goto b7
b3:
	bk = cO
	goto b4
b5:
	au = as
	goto b6
u:
	c1 = 0
	c2 = d + 84
	R = n - 936
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+756))
	if c3 != 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	gg = Fn3341(m, n, c2, c1)
	a = m.M
	b = m.StepsLeft
	c5 = gg
ca:
	if c5 == 0 {
		c = c1
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gh + c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (c7 - c6) & 3
	g = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	u = *(*int32)(unsafe.Add(a, uint32(g)+532))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(u) < uint32(k) {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	Fn10874(m, av, bp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if uint32(bp) <= uint32(av) {
		goto cc
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(cW+av<<2)))
	if uint32(f8) <= uint32(cT) {
		goto cd
	}
	cX = 0
ce:
	cY = cX
	cZ = 1
	goto bs
cd:
	f9 = *(*int32)(unsafe.Add(a, uint32(cW+cV<<2)))
	cX = base.B2i32(uint32(cT) < uint32(f9))
	goto ce
bt:
	c0 = 0
	m.StepsLeft = b - 1
	Fn11114(m, n, 134, c0, 1)
	a = m.M
	b = m.StepsLeft
	c = c0
	goto a
b9:
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(R)+756)) = c3 - bq
	ge = *(*int32)(unsafe.Add(a, uint32(R)+752))
	c4 = (ge + bq) & 3
	*(*int32)(unsafe.Add(a, uint32(R)+752)) = c4
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(R+c4<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(gf)
	c5 = bq
	goto ca
B:
	dc = bn + c7<<5
	v = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+532))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) < uint32(l) {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn10874(m, w, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m.StepsLeft = b - 1
	Fn10874(m, az, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	Fn10874(m, aw, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.StepsLeft = b - 1
	Fn10874(m, U, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.StepsLeft = b - 1
	Fn10874(m, T, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(S+u<<2)))
	if uint32(gi) <= uint32(t) {
		goto ck
	}
	ax = 0
cl:
	c8 = k - 2
	if uint32(c8) <= uint32(ax) {
		goto cm
	}
	ay = ax
	br = c8
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = 1
	da = int32(uint32(br-ay)>>(uint(c9)%32)) + ay
	az = da + c9
	if uint32(k) <= uint32(az) {
		goto cg
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S+az<<2)))
	gm = base.B2i32(uint32(t) < uint32(bs))
	if uint32(t) < uint32(bs) {
		goto co
	}
	bt = br
cp:
	if uint32(t) < uint32(bs) {
		goto cq
	}
	aA = az
cr:
	if uint32(aA) < uint32(bt) {
		ay = aA
		br = bt
		goto cn
	}
	bu = aA
cs:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = bu
	bv = bu
C:
	db = bv
	goto B
ck:
	T = u + 1
	if uint32(k) <= uint32(T) {
		goto cj
	}
	gj = *(*int32)(unsafe.Add(a, uint32(S+T<<2)))
	if uint32(t) < uint32(gj) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = T
	U = u + 2
	if uint32(k) <= uint32(U) {
		goto ci
	}
	gk = *(*int32)(unsafe.Add(a, uint32(S+U<<2)))
	if uint32(t) < uint32(gk) {
		bv = T
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = U
	aw = u + 3
	if uint32(k) <= uint32(aw) {
		goto ch
	}
	gl = *(*int32)(unsafe.Add(a, uint32(S+aw<<2)))
	if uint32(t) < uint32(gl) {
		bv = U
		goto C
	}
	ax = aw
	goto cl
ct:
	db = u
	goto B
cm:
	bu = ax
	goto cs
co:
	bt = da
	goto cp
cq:
	aA = ay
	goto cr
D:
	if db != dg {
		goto h
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	dh = gt
	goto bu
cu:
	m.StepsLeft = b - 1
	Fn10874(m, aE, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, aB, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn10874(m, X, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	Fn10874(m, W, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	if uint32(gn) <= uint32(v) {
		goto cy
	}
	aC = 0
cz:
	dd = l - 2
	if uint32(dd) <= uint32(aC) {
		goto cA
	}
	aD = aC
	bw = dd
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 1
	df = int32(uint32(bw-aD)>>(uint(de)%32)) + aD
	aE = df + de
	if uint32(l) <= uint32(aE) {
		goto cu
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V+aE<<2)))
	gs = base.B2i32(uint32(v) < uint32(bx))
	if uint32(v) < uint32(bx) {
		goto cC
	}
	by = bw
cD:
	if uint32(v) < uint32(bx) {
		goto cE
	}
	aF = aE
cF:
	if uint32(aF) < uint32(by) {
		aD = aF
		bw = by
		goto cB
	}
	bz = aF
cG:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = bz
	bA = bz
E:
	dg = bA
	goto D
cy:
	W = w + 1
	if uint32(l) <= uint32(W) {
		goto cx
	}
	gp = *(*int32)(unsafe.Add(a, uint32(V+W<<2)))
	if uint32(v) < uint32(gp) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = W
	X = w + 2
	if uint32(l) <= uint32(X) {
		goto cw
	}
	gq = *(*int32)(unsafe.Add(a, uint32(V+X<<2)))
	if uint32(v) < uint32(gq) {
		bA = W
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = X
	aB = w + 3
	if uint32(l) <= uint32(aB) {
		goto cv
	}
	gr = *(*int32)(unsafe.Add(a, uint32(V+aB<<2)))
	if uint32(v) < uint32(gr) {
		bA = X
		goto E
	}
	aC = aB
	goto cz
cH:
	dg = w
	goto D
cA:
	bz = aC
	goto cG
cC:
	by = df
	goto cD
cE:
	aF = aD
	goto cF
be:
	m.StepsLeft = b - 1
	gv = Fn2785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = gv
	goto a
bf:
	dk = 3
	goto bg
a7:
	dm = 3
	goto a8
a0:
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dp - dq
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dr = (gH + dq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dr
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dr<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(ds)
	dt = ds
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 309, 0)
	a = m.M
	b = m.StepsLeft
	B = A
	goto d
a3:
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = du - dv
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dw = (gL + dv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dw
	dy = l0 + dw<<5 + 624
	goto a4
a5:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gO + dz
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gP - dz) & 3
	goto a6
aX:
	C = 0
	m.StepsLeft = b - 1
	dH = Fn2780(m, l0, C, l1, 1, C)
	a = m.M
	b = m.StepsLeft
	if dH == C {
		aa = C
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dI != 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	gZ = Fn3341(m, dB, o+15, 2)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		aa = C
		goto g
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	dM = g0
cJ:
	if dM != 16 {
		goto cK
	}
	aa = dH
	goto g
aU:
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dC - dD
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dE = (gV + dD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dE<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(o)+14)) = uint8(dF)
	dG = dF
	goto aW
cI:
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dI - dJ
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dK = (gY + dJ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dK<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(dL)
	dM = dL
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	aa = C
	goto g
aY:
	m.StepsLeft = b - 1
	g1 = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dN = base.B2i32(g1 != 0)
	goto aZ
f:
	dY = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, g8, 156, dY)
	a = m.M
	b = m.StepsLeft
	aH = dY
	goto j
q:
	dX = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, dX)
	a = m.M
	b = m.StepsLeft
	aH = dX
	goto j
aN:
	if aG == 0 {
		goto f
	}
	bH = aG
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+8)))
	if int32(1)<<(uint(dP)%32)&212480 != 0 {
		goto cM
	}
	dQ = 0
cN:
	if dQ != 0 {
		goto aT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dR != 0 {
		bH = dR
		goto cL
	}
	goto f
cM:
	dQ = base.B2i32(uint32(dP) <= 17)
	goto cN
aO:
	dU = base.B2i32(uint32(dT) <= 17)
	goto aP
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if dV != 0 {
		ac = dV
		goto p
	}
	if dS != 0 {
		goto q
	}
	goto f
aS:
	dS = 1
	ac = ad
	goto p
F:
	m.StepsLeft = b - 1
	hl = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if hl != 0 {
		goto cO
	}
	d6 = 0
cP:
	aK = d6
	goto i
aK:
	if aI != 0 {
		goto cQ
	}
cR:
	d1 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, d1)
	a = m.M
	b = m.StepsLeft
	aK = d1
	goto i
cQ:
	aJ = aI
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if hj == 0 {
		goto cT
	}
cU:
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if d0 != 0 {
		aJ = d0
		goto cS
	}
	goto cR
cT:
	hk = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if hk == dZ {
		goto F
	}
	goto cU
aL:
	bJ = aI
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if int32(1)<<(uint(d2)%32)&212488 != 0 {
		goto cW
	}
	d3 = 0
cX:
	if d3 != 0 {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if d4 != 0 {
		bJ = d4
		goto cV
	}
	goto aM
cW:
	d3 = base.B2i32(uint32(d2) <= 17)
	goto cX
cO:
	d6 = 5
	goto cP
cY:
	hp = m.G0
	aL = hp - 16
	m.G0 = aL
	aM = l0 + 624
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d8 = aM + bK<<5
	d9 = l0 + 936
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ea != 0 {
		goto cZ
	}
	m.StepsLeft = b - 1
	hw = Fn3341(m, d9, aL+15, 1)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto c0
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hy = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bN = hz
	ee = hy
	ef = hx + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bN - 1) & 3
	eg = l0 + 88
	m.StepsLeft = b - 1
	hA = Fn3273(m, eg, ee)
	a = m.M
	b = m.StepsLeft
	eh = aM + bN<<5
	hB = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	m.StepsLeft = b - 1
	hC = Fn3273(m, eg, hB)
	a = m.M
	b = m.StepsLeft
	if hA != hC {
		goto G
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	ei = hD
c2:
	ej = ei & 255
	if int32(1)<<(uint(ej)%32)&16391 != 0 {
		goto c3
	}
	ek = 0
c4:
	if ek != 0 {
		goto G
	}
	aO = 0
	m.StepsLeft = b - 1
	hE = Fn2780(m, l0, aO, l1, 1, aO)
	a = m.M
	b = m.StepsLeft
	if hE == aO {
		aP = aO
		goto k
	}
G:
	m.StepsLeft = b - 1
	hF = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if hF != 0 {
		goto c5
	}
	el = 0
c6:
	aP = el
k:
	m.G0 = aL + 16
	c = aP
	goto a
aI:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+88)))
	if ho&128 != 0 {
		goto cY
	}
	goto aJ
c0:
	aP = 0
	goto k
c7:
	em = 0
	m.StepsLeft = b - 1
	Fn2644(m, d9, 134, em)
	a = m.M
	b = m.StepsLeft
	aP = em
	goto k
c8:
	m.StepsLeft = b - 1
	Fn10874(m, aN, bL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aN = hq - hr
	eb = aN + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bL) <= uint32(eb) {
		goto c7
	}
	if uint32(bL) <= uint32(aN) {
		goto c8
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hs = *(*int32)(unsafe.Add(a, uint32(ec+aN<<2)))
	if uint32(bM) < uint32(hs) {
		goto c9
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ec+eb<<2)))
	if !(uint32(ht) <= uint32(bM)) {
		hu = int32(*(*uint8)(unsafe.Add(a, uint32(aM+(bK+1)&3<<5))))
		ei = hu
		goto c2
	}
c9:
	ed = (bK + 1) & 3
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aM+ed<<5))))
	*(*uint8)(unsafe.Add(a, uint32(aL)+15)) = uint8(hv)
	bN = ed
	ee = bM
	ef = ea
	goto c1
c3:
	ek = base.B2i32(uint32(ej) <= 14)
	goto c4
c5:
	el = 4
	goto c6
aB:
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(en)+33)))
	if hJ&64 == 0 {
		goto aD
	}
	goto aC
aH:
	x = 0
	m.StepsLeft = b - 1
	hO = Fn2780(m, l0, x, l1, 1, x)
	a = m.M
	b = m.StepsLeft
	if hO == x {
		y = x
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eu != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	hQ = Fn3341(m, eo, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if hQ == 0 {
		y = x
		goto b
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	ey = hR
db:
	if ey != 16 {
		goto dc
	}
	hS = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(hS)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + 16
	hT = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hT
	m.StepsLeft = b - 1
	hU = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hW
	if hU == 0 {
		y = x
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(hX)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = hY | 4096
	y = 1
	goto b
aE:
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ep - eq
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	er = (hL + eq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = er
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l0+er<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(es)
	et = es
	goto aG
da:
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eu - ev
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ew = (hP + ev) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ew<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ex)
	ey = ex
	goto db
dc:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 266, 0)
	a = m.M
	b = m.StepsLeft
	y = x
	goto b
av:
	D = 0
	goto c
dd:
	eO = 0
	m.StepsLeft = b - 1
	Fn2644(m, eB, 134, eO)
	a = m.M
	b = m.StepsLeft
	D = eO
	goto c
de:
	m.StepsLeft = b - 1
	Fn10874(m, aS, bR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eM = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 242, eM)
	a = m.M
	b = m.StepsLeft
	D = eM
	goto c
ay:
	eL = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 246, eL)
	a = m.M
	b = m.StepsLeft
	D = eL
	goto c
au:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aS = h0 - h1
	eD = aS + 1
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bR) <= uint32(eD) {
		goto dd
	}
	if uint32(bR) <= uint32(aS) {
		goto de
	}
	bS = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h2 = *(*int32)(unsafe.Add(a, uint32(eE+aS<<2)))
	if uint32(bS) < uint32(h2) {
		goto df
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(eE+eD<<2)))
	if !(uint32(h3) <= uint32(bS)) {
		h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+(bQ+1)&3<<5))))
		eK = h4
		goto ax
	}
df:
	eF = (bQ + 1) & 3
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+eF<<5))))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+15)) = uint8(h5)
	bT = eF
	eG = bS
	eH = eC
	goto aw
az:
	eN = 6
	goto aA
ar:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(il+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(eP)
	eS = eP
	goto as
at:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iq + bU
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ir - bU) & 3
	ag = 0
	m.StepsLeft = b - 1
	eT = Fn2780(m, l0, ag, l1, bU, ag)
	a = m.M
	b = m.StepsLeft
	if eT == ag {
		ah = ag
		goto e
	}
	m.StepsLeft = b - 1
	is = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if is == 0 {
		ah = ag
		goto e
	}
	if eT == 32 {
		goto dg
	}
	eU = 1
dh:
	ah = eU
	goto e
dg:
	eU = 3
	goto dh
K:
	it = *(*int32)(unsafe.Add(a, uint32(bV)+104))
	*(*int32)(unsafe.Add(a, uint32(bV)+104)) = it - 1
	goto L
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bk, c, q, y, bl, bm, s, R, z, bn, bo, A, B, S, bp int32
	var C, t, T, bq, U, D, br, bs, V, W, bt, bu, X, Y, Z, h int32
	var u, f, e, aa, bv, ab, ac, E, bw, bx, F, ad, ae, by, af, ag int32
	var G, bz, bA, l, ah, ai, aj, H, bB, ak, al, bC, am, bD, an, ao int32
	var ap, bE, bF, bG, bH, bI, aq, ar, as, bJ, at, bK, au, av, aw, v int32
	var ax, bL, bM, ay, bN, bO, bP, bQ, bR, bS, i, bT, j, bU, az, aA int32
	var bV, aB, aC, bW, bX, aD, aE, bY, bZ, b0, n, b1, b2, b3, b4, aF int32
	var aG, aH, aI, I, b5, b6, aJ, aK, aL, b7, aM, aN, J, b8, b9, o int32
	var aO, aP, aQ, K, ca, aR, aS, cb, aT, cc, aU, w, aV, cd, ce, cf int32
	var cg, aW, ch, ci, L, N, aX, aY, cj, ck, cl, cm, aZ, a0, a1, cn int32
	var a2, co, a3, a4, a5, x, a6, cp, cq, a7, cr, cs, ct, cu, cv, cw int32
	var a8, a9, ba, g, cx, k, cy, bb, bc, cz, bd, be, cA, cB, bf, bg int32
	var cC, cD, cE, p, r, cF, cG, O, cH, bh, d, P, cI int32
	var bi, bj int64
	Q = l3
	bk = m.G0
	c = bk - 80
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(Q)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if y == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+104))
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = bm + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(s)+92))
	z = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if z == 0 {
		A = R
		B = s
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+104))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if uint32(bo) <= uint32(bn) {
		S = s
		goto k
	}
	A = R
	B = s
h:
	if uint32(A) < uint32(c) {
		goto l
	}
	S = B
k:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+72)) = uint8(bp)
	d = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if P != 0 {
		goto m
	}
n:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	C = Fn2825(m, l0, l1, l2, Q, 1, l4)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto o
	}
	t = l0 + 936
	T = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if T != 0 {
		goto p
	}
	D = 0
	m.StepsLeft = b - 1
	br = Fn3341(m, t, c+63, D)
	a = m.M
	b = m.StepsLeft
	if br == D {
		d = D
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	V = 1
	W = bs + V
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = W
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bt - V) & 3
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	X = bu
	Y = W
q:
	if X&255 != 10 {
		goto r
	}
	Z = l0 + 628
	h = l0 + 624
	u = c + 73
	f = Y
	e = C
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto s
	}
	E = 0
	m.StepsLeft = b - 1
	bw = Fn3341(m, t, c+63, E)
	a = m.M
	b = m.StepsLeft
	if bw == E {
		d = E
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	F = bx
t:
	switch F & 255 {
	case 0:
		goto i
	default:
	case 8:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 15:
		goto x
	}
	if F&254 != 22 {
		goto i
	}
	ba = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 316, ba, 1)
	a = m.M
	b = m.StepsLeft
	d = ba
	goto a
j:
	bl = *(*int32)(unsafe.Add(a, uint32(q)+92))
	A = bl
	B = q
	goto h
o:
	d = 0
	goto a
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(bq+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(U)
	X = U
	Y = T
	goto q
r:
	d = C
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8395006
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, c, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
z:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cG + O
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cH - O) & 3
	if uint32(e-25) < 2 {
		goto A
	}
	bh = O
B:
	d = bh
	goto a
s:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f - aa
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = (bv + aa) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h+ab<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ac)
	F = ac
	goto t
i:
	goto z
c:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cF
	e = r
	goto b
w:
	g = 0
	cx = m.G0
	k = cx - 16
	m.G0 = k
	m.StepsLeft = b - 1
	cy = Fn2780(m, l0, g, l1, 1, g)
	a = m.M
	b = m.StepsLeft
	if cy == g {
		p = g
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bb != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	cA = Fn3341(m, l0+936, k+15, 2)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		p = g
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	bf = cB
D:
	if bf&255 != 12 {
		goto E
	}
	if e == 35 {
		goto F
	}
G:
	p = 23
d:
	m.G0 = k + 16
	if p == 0 {
		d = g
		goto a
	}
	r = p
	goto c
x:
	m.StepsLeft = b - 1
	a9 = Fn2828(m, l0, 15, e, l1, l4)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		r = a9
		goto c
	}
	d = 0
	goto a
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aK != 0 {
		goto H
	}
	J = 0
	m.StepsLeft = b - 1
	b8 = Fn3341(m, t, c+63, J)
	a = m.M
	b = m.StepsLeft
	if b8 == J {
		d = J
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	o = b9
I:
	aO = 28
	aP = 255
	if base.B2i32(uint32((o-aO)&aP) < uint32(aO))|base.B2i32(uint32((o-73)&aP) < 6) != 0 {
		goto f
	}
	aQ = 255
	K = o & aQ
	if base.B2i32(K == 17)|base.B2i32(uint32((o-56)&aQ) < 16) != 0 {
		goto f
	}
	switch K - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if 2 < uint32((o-25)&255) {
		goto J
	}
f:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aR = h + ca<<5
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if uint32((aS-17)&255) <= 1 {
		goto K
	}
	aT = (aS - 25) & 255
	if uint32(aT) <= 81 {
		goto L
	}
	aU = 0
M:
	w = aU
N:
	if e == 35 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = w
	if base.B2i32(e != 16)|base.B2i32(w != 536871163) != 0 {
		r = 21
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+168))
	*(*int32)(unsafe.Add(a, uint32(aW)+168)) = ch - 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aX = 32772
	if N&aX != aX {
		goto P
	}
Q:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(L)+33)))
	ck = cj & 65023
	*(*uint16)(unsafe.Add(a, uint32(L)+33)) = uint16(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cl
	e = 27
	goto b
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ad != 0 {
		goto R
	}
	G = 0
	m.StepsLeft = b - 1
	bz = Fn3341(m, t, c+63, G)
	a = m.M
	b = m.StepsLeft
	if bz == G {
		d = G
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	l = bA
S:
	ah = 28
	ai = 255
	if base.B2i32(uint32((l-ah)&ai) < uint32(ah))|base.B2i32(uint32((l-73)&ai) < 6) != 0 {
		goto g
	}
	aj = 255
	H = l & aj
	if base.B2i32(H == 17)|base.B2i32(uint32((l-56)&aj) < 16) != 0 {
		goto g
	}
	switch H - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto g
	default:
	}
	if 2 < uint32((l-25)&255) {
		goto T
	}
g:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ak = h + bB<<5
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32((al-17)&255) <= 1 {
		goto U
	}
	am = (al - 25) & 255
	if uint32(am) <= 81 {
		goto V
	}
	an = 0
W:
	ao = an
X:
	if e == 35 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = ao
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = bH
	e = 22
	goto b
R:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad - ae
	by = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = (by + ae) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+af<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ag)
	l = ag
	goto S
T:
	switch H - 11 {
	case 0:
		goto aa
	default:
	case 4:
		goto ab
	case 7:
		goto ac
	}
	aJ = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, aJ, 1)
	a = m.M
	b = m.StepsLeft
	d = aJ
	goto a
U:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ao = bC
	goto X
V:
	bD = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[6])))
	an = bD
	goto W
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+33)))
	if bF&2 == 0 {
		goto y
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+164)) = uint8(bG)
	goto Z
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+20)))
	aF = 1
	aG = 0
	if base.B2i32(aF<<(uint(e)%32)&88080384 == aG)|base.B2i32(26 < uint32(e)) != 0 {
		goto ad
	}
	aH = aG
ae:
	if base.B2i32(b4 != aF)|aH == 0 {
		goto af
	}
	I = 0
	m.StepsLeft = b - 1
	b5 = Fn2827(m, l0, l1, c - -64, I)
	a = m.M
	b = m.StepsLeft
	if b5 == I {
		d = I
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = b6
	e = 14
	goto b
aa:
	i = 0
	bT = m.G0
	j = bT - 16
	m.G0 = j
	m.StepsLeft = b - 1
	bU = Fn2780(m, l0, i, l1, 1, i)
	a = m.M
	b = m.StepsLeft
	if bU == i {
		n = i
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if az != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bW = Fn3341(m, l0+936, j+15, 2)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		n = i
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	aD = bX
ah:
	if aD&255 != 12 {
		goto ai
	}
	if e == 35 {
		goto aj
	}
ak:
	n = 24
e:
	m.G0 = j + 16
	if n != 0 {
		r = n
		goto c
	}
	d = 0
	goto a
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = bI << 5
	ar = h + aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if uint32((as-17)&255) <= 1 {
		goto al
	}
	at = (as - 25) & 255
	if uint32(at) <= 81 {
		goto am
	}
	au = 0
an:
	av = au
ao:
	if e == 35 {
		goto ap
	}
	bi = *(*int64)(unsafe.Add(a, uint32(aq+Z)))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(v)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bi
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+160))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bi
	m.StepsLeft = b - 1
	bR = Fn3150(m, bL, bM, av, ax, bN, bP, c+16)
	a = m.M
	b = m.StepsLeft
	if bR == v {
		d = v
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = bS
	e = 26
	goto b
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	av = bJ
	goto ao
am:
	bK = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[6])))
	au = bK
	goto an
ap:
	aw = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 177, aw, 1)
	a = m.M
	b = m.StepsLeft
	d = aw
	goto a
ag:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - aA
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aB = (bV + aA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aB<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aC)
	aD = aC
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	n = i
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, j)
	a = m.M
	b = m.StepsLeft
	n = i
	goto e
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+33)))
	if bZ&2 == 0 {
		goto aq
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+164)) = uint8(b0)
	goto ak
ad:
	aH = (e - 21) & -7
	goto ae
af:
	aI = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 279, aI, 1)
	a = m.M
	b = m.StepsLeft
	d = aI
	goto a
H:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK - aL
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aM = (b7 + aL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h+aM<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(aN)
	o = aN
	goto I
J:
	if K == 18 {
		goto ar
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, a8, 1)
	a = m.M
	b = m.StepsLeft
	d = a8
	goto a
K:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	w = cb
	goto N
L:
	cc = *(*int32)(unsafe.Add(a, uint32(aT<<2)+uint32(_consts[6])))
	aU = cc
	goto M
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8395006
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, c+32, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+33)))
	if ce&2 == 0 {
		goto as
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+164)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = w
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cg
	e = 21
	goto b
P:
	aY = 0
	if base.B2i32(N&6 == aY)|base.B2i32(N&16384 == aY) != 0 {
		r = 27
		goto c
	}
	goto Q
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aZ = cm << 5
	a0 = h + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((a1-17)&255) <= 1 {
		goto at
	}
	a2 = (a1 - 25) & 255
	if uint32(a2) <= 81 {
		goto au
	}
	a3 = 0
av:
	a4 = a3
aw:
	if e == 35 {
		goto ax
	}
	bj = *(*int64)(unsafe.Add(a, uint32(aZ+Z)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(x)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bj
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(a7)+160))
	cs = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bj
	m.StepsLeft = b - 1
	cv = Fn3150(m, cp, cq, a4, a6, cr, ct, c+48)
	a = m.M
	b = m.StepsLeft
	if cv == x {
		d = x
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cw
	e = 25
	goto b
at:
	cn = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a4 = cn
	goto aw
au:
	co = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[6])))
	a3 = co
	goto av
ax:
	a5 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 177, a5, 1)
	a = m.M
	b = m.StepsLeft
	d = a5
	goto a
C:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bb - bc
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = (cz + bc) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bd<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(be)
	bf = be
	goto D
E:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	p = g
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, k)
	a = m.M
	b = m.StepsLeft
	p = g
	goto d
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+33)))
	if cD&2 == 0 {
		goto ay
	}
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+164)) = uint8(cE)
	goto G
A:
	bh = 26
	goto B
m:
	cI = *(*int32)(unsafe.Add(a, uint32(P)+104))
	*(*int32)(unsafe.Add(a, uint32(P)+104)) = cI - 1
	goto n
}
func Fn2866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cJ, eu, d, P, a7, ev, ew, ak, cK, a8, ex, ey, a9, ba, cL, ez int32
	var k, cM, cN, eA, cO, cP, cQ, eB, eC, bb, eD, al, cR, eE, cS, eF int32
	var am, eG, eH, an, bc, bd, be, eI, eJ, bf, eK, eL, v, eM, eN, eO int32
	var eP, eQ, cT, cU, eR, eS, eT, cV, eU, eV, cW, eW, eX, cX, eY, G int32
	var eZ, bg, e0, bh, e1, e2, ao, e3, e4, ap, bi, bj, bk, e5, e6, bl int32
	var e7, e8, n, e9, fa, fb, bm, cY, fc, fd, cZ, fe, ff, fg, fh, c0 int32
	var fi, c1, fj, fk, H, fl, fm, fn, bn, c2, I, fo, bo, fp, bp, fq int32
	var fr, aq, fs, ft, ar, bq, br, bs, fu, fv, bt, fw, fx, o, fy, fz int32
	var fA, bu, c3, c4, J, fB, bv, fC, bw, fD, fE, as, fF, fG, at, bx int32
	var by, bz, fH, fI, bA, fJ, fK, p, fL, fM, fN, bB, c5, bC, fO, c6 int32
	var fP, bD, fQ, fR, c7, c8, fS, c9, fT, da, bE, bF, Q, bG, db, dc int32
	var bH, dd, fU, de, fV, au, df, bI, dg, fW, fX, dh, di, dj, fY, dk int32
	var fZ, f0, f1, dl, dm, R, dn, bJ, f2, do, f3, f4, dp, f5, dq, dr int32
	var e, w, x, g, S, f6, T, f7, U, f8, av, f9, aw, ds, ax, bK int32
	var dt, du, ay, bL, ga, bM, az, bN, bO, dv, dw, y, z, h, V, gb int32
	var W, gc, X, gd, aA, ge, aB, dx, aC, bP, dy, dz, aD, bQ, gf, bR int32
	var aE, bS, bT, dA, gg, dB, bU, dC, dD, bV, dE, gh, dF, gi, aF, dG int32
	var bW, dH, gj, gk, dI, dJ, dK, gl, dL, gm, gn, gp, dM, dN, Y, dO int32
	var bX, gq, dP, gr, gs, dQ, gt, dR, dS, f, A, B, i, Z, gu, aa int32
	var gv, ab, gw, aG, gx, aH, dT, aI, bY, dU, dV, aJ, bZ, gy, b0, aK int32
	var b1, b2, dW, dX, C, D, j, ac, gz, ad, gA, ae, gB, aL, gC, aM int32
	var dY, aN, b3, dZ, d0, aO, b4, gD, b5, aP, b6, b7, d1, gE, d2, gF int32
	var d3, gG, K, gH, b8, gI, b9, gJ, gK, aQ, gL, gM, aR, ca, cb, cc int32
	var gN, gO, cd, gP, gQ, q, gR, gS, gT, ce, d4, aS, af, gU, gV, cf int32
	var gW, gX, aT, gY, gZ, aU, cg, ch, ci, g0, g1, cj, g2, g3, r, g4 int32
	var g5, g6, ck, d5, g7, g8, cl, g9, d6, s, ha, hb, cm, hc, d7, cn int32
	var aV, hd, he, aW, co, cp, cq, hf, hg, cr, hh, hi, l, hj, hk, hl int32
	var aX, hm, hn, ho, hp, E, hq, ag, d8, hr, hs, ht, aY, cs, ct, d9 int32
	var ea, eb, ah, ec, ed, ee, ef, eg, ai, hu, hv, hw, hx, aZ, hy, hz int32
	var a0, cu, cv, cw, hA, hB, cx, hC, hD, t, hE, hF, hG, L, N, hH int32
	var aj, eh, hI, hJ, hK, a1, cy, a2, hL, hM, ei, cz, ej, ek, el, hN int32
	var hO, a3, hP, hQ, a4, cA, cB, cC, hR, hS, cD, hT, hU, u, hV, hW int32
	var hX, O, hY, em, hZ, h0, h1, h2, h3, h4, en, h5, h6, h7, a5, h8 int32
	var h9, a6, cE, cF, cG, ia, ib, cH, ic, id, F, ie, ig, ih, eo, ep int32
	var ii, ij, eq, er, c, cI, ik int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, es, iy, et int64
	var iz, iA, iB int64
	_, _, _, _ = ga, gf, gy, gD
	cJ = 0
	eu = m.G0
	d = eu - 80
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if a7 == cJ {
		goto V
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a7)+104))
	*(*int32)(unsafe.Add(a, uint32(a7)+104)) = ew + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if a8 == 0 {
		a9 = cK
		ba = ak
		goto m
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a8)+104))
	ey = *(*int32)(unsafe.Add(a, uint32(a8)+108))
	if uint32(ey) <= uint32(ex) {
		cL = ak
		goto W
	}
	a9 = cK
	ba = ak
m:
	if uint32(a9) < uint32(d) {
		goto X
	}
	cL = ba
W:
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+72)) = uint8(ez)
	c = 0
a:
	cI = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if cI != 0 {
		goto Y
	}
Z:
	m.G0 = d + 80
	m.StepsLeft = b
	return c
X:
	k = l0 + 948
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cM != 0 {
		goto aa
	}
	cQ = 0
	m.StepsLeft = b - 1
	eB = Fn3351(m, k, d+77, 1)
	a = m.M
	b = m.StepsLeft
	if eB == cQ {
		c = cQ
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	bb = eC
ab:
	switch bb&255 - 2 {
	case 0:
		goto ac
	default:
		H = bb
	case 11:
		goto ad
	case 27:
		goto ae
	case 28:
		goto af
	case 30:
		goto ag
	case 33:
		goto ah
	case 34:
		goto ai
	case 35:
		goto aj
	case 36:
		goto ak
	case 37:
		goto al
	case 38:
		goto am
	case 40:
		goto an
	case 41:
		goto ao
	case 42:
		goto ap
	case 44:
		goto aq
	case 45:
		goto ar
	case 46:
		goto as
	case 47:
		goto at
	case 48:
		goto au
	case 49:
		goto av
	case 50:
		goto aw
	case 51:
		goto ax
	case 56:
		goto ay
	case 69:
		goto az
	}
aA:
	if H&255 != 58 {
		goto aB
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	bn = fn
aC:
	c2 = 0
	if base.B2i32(bn&6 == c2)|base.B2i32(bn&16384 == c2) != 0 {
		bC = 58
		goto f
	}
	I = 0
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fo + bo
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fp - bo) & 3
	m.StepsLeft = b - 1
	bp = Fn2838(m, l0, I, l1, bo, I, I)
	a = m.M
	b = m.StepsLeft
	if bp == I {
		bu = I
		goto g
	}
	m.StepsLeft = b - 1
	fq = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if fq == 0 {
		bu = I
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	io = *(*int64)(unsafe.Add(a, uint32(l0+fr<<5+628)))
	ip = int64(*(*uint32)(unsafe.Add(a, uint32(bp)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fs = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if uint32(fs) <= 19 {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	br = (0-bq)&7 + bq
	bs = br + 20
	fu = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if base.B2i32(uint32(fu) < uint32(bs))|base.B2i32(uint32(bs) < uint32(bq)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bs
	if br != 0 {
		o = br
		goto o
	}
n:
	m.StepsLeft = b - 1
	fv = Fn2611(m, aq, 20)
	a = m.M
	b = m.StepsLeft
	bt = fv
aE:
	if bt != 0 {
		o = bt
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(fw)+73)) = uint8(fx)
	c3 = 0
aF:
	c = c3
	goto a
V:
	ev = *(*int32)(unsafe.Add(a, uint32(P)+92))
	a9 = ev
	ba = P
	goto m
aa:
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cM - cN
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cO = (eA + cN) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cO
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cO<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(cP)
	bb = cP
	goto ab
as:
	er = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 219, er, 1)
	a = m.M
	b = m.StepsLeft
	c = er
	goto a
ar:
	eq = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 185, eq, 1)
	a = m.M
	b = m.StepsLeft
	c = eq
	goto a
av:
	m.StepsLeft = b - 1
	ij = Fn2864(m, l0)
	a = m.M
	b = m.StepsLeft
	c = ij
	goto a
aw:
	m.StepsLeft = b - 1
	ii = Fn2863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ii
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8445168
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8440814
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+48, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
au:
	en = l0 + 628
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iA = int64(*(*uint32)(unsafe.Add(a, uint32(en+h5<<5))))
	m.StepsLeft = b - 1
	h6 = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if h6 != 0 {
		goto aG
	}
	eo = 0
aH:
	ep = eo
aI:
	c = ep
	goto a
aq:
	m.StepsLeft = b - 1
	h4 = Fn2859(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h4
	goto a
at:
	m.StepsLeft = b - 1
	h3 = Fn2858(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h3
	goto a
an:
	m.StepsLeft = b - 1
	h2 = Fn2857(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h2
	goto a
ao:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	em = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(em)+4)))
	if hZ&4 != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8469615
	m.StepsLeft = b - 1
	Fn11114(m, l0, 170, d+32, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
ak:
	N = 0
	hH = m.G0
	aj = hH - 16
	m.G0 = aj
	eh = l0 + 628
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	et = *(*int64)(unsafe.Add(a, uint32(eh+hI<<5)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = N
	m.StepsLeft = b - 1
	hJ = Fn2871(m, l0, l1, aj+12)
	a = m.M
	b = m.StepsLeft
	if hJ == N {
		O = N
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(hK)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cy != 0 {
		goto aL
	}
	if a1 != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(et), 295, 0)
	a = m.M
	b = m.StepsLeft
	O = N
b:
	m.G0 = aj + 16
	c = O
	goto a
al:
	E = 0
	hq = m.G0
	ag = hq - 16
	m.G0 = ag
	d8 = l0 + 628
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	es = *(*int64)(unsafe.Add(a, uint32(d8+hr<<5)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	m.StepsLeft = b - 1
	hs = Fn2871(m, l0, l1, ag+12)
	a = m.M
	b = m.StepsLeft
	if hs == E {
		L = E
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ht)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cs == 0 {
		goto aO
	}
	if aY == 0 {
		goto d
	}
	ah = aY
	ec = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if int32(1)<<(uint(ed)%32)&212480 != 0 {
		goto aP
	}
	ee = 0
aQ:
	if ee == 0 {
		goto aR
	}
	eg = ah
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if ai == 0 {
		goto q
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if hu != 0 {
		goto aT
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if hv != cs {
		eg = ai
		goto aS
	}
aU:
	m.StepsLeft = b - 1
	hw = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		L = E
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iy = *(*int64)(unsafe.Add(a, uint32(d8+hx<<5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if uint32(hy) <= 19 {
		goto aV
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cv = (0-cu)&7 + cu
	cw = cv + 20
	hA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(hA) < uint32(cw))|base.B2i32(uint32(cw) < uint32(cu)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cw
	if cv != 0 {
		t = cv
		goto s
	}
r:
	m.StepsLeft = b - 1
	hB = Fn2611(m, aZ, 20)
	a = m.M
	b = m.StepsLeft
	cx = hB
aW:
	if cx != 0 {
		t = cx
		goto s
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(hC)+73)) = uint8(hD)
	L = 0
c:
	m.G0 = ag + 16
	c = L
	goto a
ag:
	m.StepsLeft = b - 1
	hp = Fn2853(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = hp
	goto a
aj:
	m.StepsLeft = b - 1
	ho = Fn2852(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ho
	goto a
ah:
	cl = 0
	g9 = m.G0
	d6 = 16
	s = g9 - d6
	m.G0 = s
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(l0+ha<<5+628))))
	hb = 13
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(hb)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm + d6
	hc = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hc
	m.StepsLeft = b - 1
	d7 = Fn2869(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if d7 == cl {
		aX = cl
		goto h
	}
	m.StepsLeft = b - 1
	cn = Fn2866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		aX = cl
		goto h
	}
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(cn)+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hd = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	if uint32(hd) <= 23 {
		goto aX
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cp = (0-co)&7 + co
	cq = cp + 24
	hf = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if base.B2i32(uint32(hf) < uint32(cq))|base.B2i32(uint32(cq) < uint32(co)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cq
	if cp != 0 {
		l = cp
		goto u
	}
t:
	m.StepsLeft = b - 1
	hg = Fn2611(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cr = hg
aY:
	if cr != 0 {
		l = cr
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(hh)+73)) = uint8(hi)
	aX = 0
h:
	hm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn
	m.G0 = s + 16
	c = aX
	goto a
ai:
	m.StepsLeft = b - 1
	g8 = Fn2850(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g8
	goto a
af:
	m.StepsLeft = b - 1
	g7 = Fn2849(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g7
	goto a
ap:
	aS = 1
	af = 0
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gU + aS
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gV - aS) & 3
	m.StepsLeft = b - 1
	cf = Fn2838(m, l0, af, l1, aS, af, aS)
	a = m.M
	b = m.StepsLeft
	if cf == af {
		ck = af
		goto i
	}
	m.StepsLeft = b - 1
	gW = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		ck = af
		goto i
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iu = *(*int64)(unsafe.Add(a, uint32(l0+gX<<5+628)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(cf)+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gY = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if uint32(gY) <= 19 {
		goto aZ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ch = (0-cg)&7 + cg
	ci = ch + 20
	g0 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if base.B2i32(uint32(g0) < uint32(ci))|base.B2i32(uint32(ci) < uint32(cg)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ci
	if ch != 0 {
		r = ch
		goto w
	}
v:
	m.StepsLeft = b - 1
	g1 = Fn2611(m, aT, 20)
	a = m.M
	b = m.StepsLeft
	cj = g1
a0:
	if cj != 0 {
		r = cj
		goto w
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g2)+73)) = uint8(g3)
	d5 = 0
a1:
	c = d5
	goto a
f:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fO != 0 {
		goto a2
	}
	bD = 0
	m.StepsLeft = b - 1
	fQ = Fn3351(m, k, d+76, bD)
	a = m.M
	b = m.StepsLeft
	if fQ == bD {
		c = bD
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c7 = 1
	c8 = fR + c7
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c8
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c9 = (fS - c7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c9
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	da = fT
	bE = c9
	bF = base.B2i32(c8 == 0)
a3:
	switch da&255 - 57 {
	case 0:
		goto a4
	default:
	case 6:
		goto a5
	}
e:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	d3 = gF
a6:
	if d3&255 == 5 {
		goto a7
	}
	K = 0
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gH + b8
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gI - b8) & 3
	m.StepsLeft = b - 1
	b9 = Fn2838(m, l0, K, l1, b8, K, K)
	a = m.M
	b = m.StepsLeft
	if b9 == K {
		ce = K
		goto j
	}
	m.StepsLeft = b - 1
	gJ = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		ce = K
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	is = *(*int64)(unsafe.Add(a, uint32(l0+gK<<5+628)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(b9)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gL = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	if uint32(gL) <= 19 {
		goto a8
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cb = (0-ca)&7 + ca
	cc = cb + 20
	gN = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if base.B2i32(uint32(gN) < uint32(cc))|base.B2i32(uint32(cc) < uint32(ca)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cc
	if cb != 0 {
		q = cb
		goto y
	}
x:
	m.StepsLeft = b - 1
	gO = Fn2611(m, aQ, 20)
	a = m.M
	b = m.StepsLeft
	cd = gO
a9:
	if cd != 0 {
		q = cd
		goto y
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(gP)+73)) = uint8(gQ)
	d4 = 0
ba:
	c = d4
	goto a
aB:
	if uint32((H-56)&255) < 16 {
		bC = H
		goto f
	}
	c4 = H & 255
	if base.B2i32(uint32(c4-73) < 6)|base.B2i32(c4 == 17) != 0 {
		bC = H
		goto f
	}
	J = 0
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fB + bv
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fC - bv) & 3
	m.StepsLeft = b - 1
	bw = Fn2838(m, l0, J, l1, bv, J, J)
	a = m.M
	b = m.StepsLeft
	if bw == J {
		bB = J
		goto k
	}
	m.StepsLeft = b - 1
	fD = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		bB = J
		goto k
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iq = *(*int64)(unsafe.Add(a, uint32(l0+fE<<5+628)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(bw)+4)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fF = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if uint32(fF) <= 19 {
		goto bb
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	by = (0-bx)&7 + bx
	bz = by + 20
	fH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if base.B2i32(uint32(fH) < uint32(bz))|base.B2i32(uint32(bz) < uint32(bx)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bz
	if by != 0 {
		p = by
		goto A
	}
z:
	m.StepsLeft = b - 1
	fI = Fn2611(m, as, 20)
	a = m.M
	b = m.StepsLeft
	bA = fI
bc:
	if bA != 0 {
		p = bA
		goto A
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(fJ)+73)) = uint8(fK)
	c5 = 0
bd:
	c = c5
	goto a
ay:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if cZ&16390 != 2 {
		bn = cZ
		goto aC
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	m.StepsLeft = b - 1
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+26)))
	if fh == 0 {
		goto be
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = fj | 16384
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	H = fk
	goto aA
az:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if eP != 0 {
		goto bf
	}
	cU = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	cV = 32772
	m.StepsLeft = b - 1
	eU = Fn3351(m, k, d+78, base.B2i32(eT&cV == cV))
	a = m.M
	b = m.StepsLeft
	if eU == cU {
		c = cU
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eV + cW
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (eW - cW) & 3
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	cX = eX
bg:
	if cX&255 == 5 {
		goto bh
	}
	G = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eZ + bg
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (e0 - bg) & 3
	m.StepsLeft = b - 1
	bh = Fn2838(m, l0, G, l1, bg, G, G)
	a = m.M
	b = m.StepsLeft
	if bh == G {
		bm = G
		goto l
	}
	m.StepsLeft = b - 1
	e1 = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		bm = G
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	im = *(*int64)(unsafe.Add(a, uint32(l0+e2<<5+628)))
	in = int64(*(*uint32)(unsafe.Add(a, uint32(bh)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if uint32(e3) <= 19 {
		goto bi
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap == 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bj = (0-bi)&7 + bi
	bk = bj + 20
	e5 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if base.B2i32(uint32(e5) < uint32(bk))|base.B2i32(uint32(bk) < uint32(bi)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bk
	if bj != 0 {
		n = bj
		goto C
	}
B:
	m.StepsLeft = b - 1
	e6 = Fn2611(m, ao, 20)
	a = m.M
	b = m.StepsLeft
	bl = e6
bj:
	if bl != 0 {
		n = bl
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e7)+73)) = uint8(e8)
	cY = 0
bk:
	c = cY
	goto a
ac:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	il = *(*int64)(unsafe.Add(a, uint32(l0+eF<<5+628)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eG = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if uint32(eG) <= 15 {
		goto bl
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an == 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bd = (0-bc)&7 + bc
	be = bd + 16
	eI = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if base.B2i32(uint32(eI) < uint32(be))|base.B2i32(uint32(be) < uint32(bc)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = be
	if bd != 0 {
		v = bd
		goto E
	}
D:
	m.StepsLeft = b - 1
	eJ = Fn2611(m, am, 16)
	a = m.M
	b = m.StepsLeft
	bf = eJ
bm:
	if bf != 0 {
		v = bf
		goto E
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(eK)+73)) = uint8(eL)
	c = 0
	goto a
am:
	al = 0
	m.StepsLeft = b - 1
	cR = Fn2842(m, l0, l1, 1057, al, al)
	a = m.M
	b = m.StepsLeft
	if cR == al {
		c = al
		goto a
	}
	m.StepsLeft = b - 1
	eE = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if eE != 0 {
		goto bn
	}
	cS = 0
bo:
	c = cS
	goto a
ad:
	m.StepsLeft = b - 1
	eD = Fn2841(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = eD
	goto a
bn:
	cS = cR
	goto bo
E:
	eM = 1001
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = il
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	eO = eN & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(eO)
	c = v
	goto a
bl:
	m.StepsLeft = b - 1
	eH = Fn2612(m, am, 16)
	a = m.M
	b = m.StepsLeft
	bf = eH
	goto bm
bf:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(eQ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+78)) = uint8(cT)
	cX = cT
	goto bg
bh:
	m.StepsLeft = b - 1
	eY = Fn2845(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = eY
	goto a
l:
	cY = bm
	goto bk
C:
	e9 = 1002
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(e9)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	fb = fa & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(fb)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = im&-4294967296 | in
	bm = n
	goto l
bi:
	m.StepsLeft = b - 1
	e4 = Fn2612(m, ao, 20)
	a = m.M
	b = m.StepsLeft
	bl = e4
	goto bj
be:
	c0 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, c0, 1)
	a = m.M
	b = m.StepsLeft
	c = c0
	goto a
g:
	c3 = bu
	goto aF
o:
	fy = 1002
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(fy)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	fA = fz & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = io&-4294967296 | ip
	bu = o
	goto g
aD:
	m.StepsLeft = b - 1
	ft = Fn2612(m, aq, 20)
	a = m.M
	b = m.StepsLeft
	bt = ft
	goto aE
k:
	c5 = bB
	goto bd
A:
	fL = 1002
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	fN = fM & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(fN)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = iq&-4294967296 | ir
	bB = p
	goto k
bb:
	m.StepsLeft = b - 1
	fG = Fn2612(m, as, 20)
	a = m.M
	b = m.StepsLeft
	bA = fG
	goto bc
a2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(c6+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(fP)
	da = bC
	bE = c6
	bF = cJ
	goto a3
a4:
	bU = l0 + 624
	dC = bU + bE<<5
	if bF != 0 {
		goto F
	}
	dD = d + 78
	bV = l0 + 88
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	dF = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bV)+528))
	aF = gh - gi
	dG = aF + 1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if uint32(dG) < uint32(bW) {
		goto bp
	}
	dJ = dF
	dK = dF
bq:
	*(*uint8)(unsafe.Add(a, uint32(dD)+1)) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(dJ)
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if gl == 0 {
		goto br
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if gm == 0 {
		goto F
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bU+(gn+1)&3<<5))))
	d2 = gp
bs:
	if d2&255 != 29 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8440808
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+16, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
a5:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	switch Q - 11 {
	case 0:
		goto bt
	default:
	case 2:
		goto G
	}
	if base.B2i32(uint32((Q-56)&255) < 16)|base.B2i32(uint32(Q-73) < 6) != 0 {
		goto G
	}
	if Q != 17 {
		d3 = Q
		goto a6
	}
G:
	bG = l0 + 624
	db = bG + bE<<5
	if bF != 0 {
		goto H
	}
	dc = d + 78
	bH = l0 + 88
	dd = *(*int32)(unsafe.Add(a, uint32(db)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	de = 0
	fV = *(*int32)(unsafe.Add(a, uint32(bH)+528))
	au = fU - fV
	df = au + 1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if uint32(df) < uint32(bI) {
		goto bu
	}
	di = de
	dj = de
bv:
	*(*uint8)(unsafe.Add(a, uint32(dc)+1)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(di)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if fY == 0 {
		goto bw
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if fZ == 0 {
		goto H
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+(f0+1)&3<<5))))
	dB = f1
bx:
	if dB&255 == 1 {
		goto e
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8440836
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
H:
	dl = 0
	dm = d + 78
	R = k - 948
	dn = *(*int32)(unsafe.Add(a, uint32(R)+756))
	if dn != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	f4 = Fn3351(m, k, dm, dl)
	a = m.M
	b = m.StepsLeft
	dp = f4
bz:
	if dp == 0 {
		c = dl
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f5 + dq
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dr - dq) & 3
	e = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(db)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+532))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) < uint32(g) {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn10874(m, x, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn10874(m, au, bI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	if uint32(bI) <= uint32(au) {
		goto bB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(dg+au<<2)))
	if uint32(fW) <= uint32(dd) {
		goto bC
	}
	dh = 0
bD:
	di = dh
	dj = 1
	goto bv
bC:
	fX = *(*int32)(unsafe.Add(a, uint32(dg+df<<2)))
	dh = base.B2i32(uint32(dd) < uint32(fX))
	goto bD
bw:
	dk = 0
	m.StepsLeft = b - 1
	Fn11114(m, k, 134, dk, 1)
	a = m.M
	b = m.StepsLeft
	c = dk
	goto a
by:
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(R)+756)) = dn - bJ
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+752))
	do = (f2 + bJ) & 3
	*(*int32)(unsafe.Add(a, uint32(R)+752)) = do
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(R+do<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(f3)
	dp = bJ
	goto bz
I:
	dw = bG + dr<<5
	y = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+532))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) < uint32(h) {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn10874(m, z, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.StepsLeft = b - 1
	Fn10874(m, ay, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	m.StepsLeft = b - 1
	Fn10874(m, av, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn10874(m, U, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10874(m, T, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(S+x<<2)))
	if uint32(f6) <= uint32(w) {
		goto bJ
	}
	aw = 0
bK:
	ds = g - 2
	if uint32(ds) <= uint32(aw) {
		goto bL
	}
	ax = aw
	bK = ds
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 1
	du = int32(uint32(bK-ax)>>(uint(dt)%32)) + ax
	ay = du + dt
	if uint32(g) <= uint32(ay) {
		goto bF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S+ay<<2)))
	ga = base.B2i32(uint32(w) < uint32(bL))
	if uint32(w) < uint32(bL) {
		goto bN
	}
	bM = bK
bO:
	if uint32(w) < uint32(bL) {
		goto bP
	}
	az = ay
bQ:
	if uint32(az) < uint32(bM) {
		ax = az
		bK = bM
		goto bM
	}
	bN = az
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bN
	bO = bN
J:
	dv = bO
	goto I
bJ:
	T = x + 1
	if uint32(g) <= uint32(T) {
		goto bI
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(S+T<<2)))
	if uint32(w) < uint32(f7) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = T
	U = x + 2
	if uint32(g) <= uint32(U) {
		goto bH
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(S+U<<2)))
	if uint32(w) < uint32(f8) {
		bO = T
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = U
	av = x + 3
	if uint32(g) <= uint32(av) {
		goto bG
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(S+av<<2)))
	if uint32(w) < uint32(f9) {
		bO = U
		goto J
	}
	aw = av
	goto bK
bS:
	dv = x
	goto I
bL:
	bN = aw
	goto bR
bN:
	bM = du
	goto bO
bP:
	az = ax
	goto bQ
K:
	if dv != dA {
		goto e
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	dB = gg
	goto bx
bT:
	m.StepsLeft = b - 1
	Fn10874(m, aD, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn10874(m, aA, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn10874(m, X, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn10874(m, W, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(V+z<<2)))
	if uint32(gb) <= uint32(y) {
		goto bX
	}
	aB = 0
bY:
	dx = h - 2
	if uint32(dx) <= uint32(aB) {
		goto bZ
	}
	aC = aB
	bP = dx
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 1
	dz = int32(uint32(bP-aC)>>(uint(dy)%32)) + aC
	aD = dz + dy
	if uint32(h) <= uint32(aD) {
		goto bT
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V+aD<<2)))
	gf = base.B2i32(uint32(y) < uint32(bQ))
	if uint32(y) < uint32(bQ) {
		goto b1
	}
	bR = bP
b2:
	if uint32(y) < uint32(bQ) {
		goto b3
	}
	aE = aD
b4:
	if uint32(aE) < uint32(bR) {
		aC = aE
		bP = bR
		goto b0
	}
	bS = aE
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bS
	bT = bS
L:
	dA = bT
	goto K
bX:
	W = z + 1
	if uint32(h) <= uint32(W) {
		goto bW
	}
	gc = *(*int32)(unsafe.Add(a, uint32(V+W<<2)))
	if uint32(y) < uint32(gc) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = W
	X = z + 2
	if uint32(h) <= uint32(X) {
		goto bV
	}
	gd = *(*int32)(unsafe.Add(a, uint32(V+X<<2)))
	if uint32(y) < uint32(gd) {
		bT = W
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = X
	aA = z + 3
	if uint32(h) <= uint32(aA) {
		goto bU
	}
	ge = *(*int32)(unsafe.Add(a, uint32(V+aA<<2)))
	if uint32(y) < uint32(ge) {
		bT = X
		goto L
	}
	aB = aA
	goto bY
b6:
	dA = z
	goto K
bZ:
	bS = aB
	goto b5
b1:
	bR = dz
	goto b2
b3:
	aE = aC
	goto b4
F:
	dM = 0
	dN = d + 78
	Y = k - 948
	dO = *(*int32)(unsafe.Add(a, uint32(Y)+756))
	if dO != 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	gs = Fn3351(m, k, dN, dM)
	a = m.M
	b = m.StepsLeft
	dQ = gs
b8:
	if dQ == 0 {
		c = dM
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gt + dR
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dS - dR) & 3
	f = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+532))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(B) < uint32(i) {
		goto b9
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	Fn10874(m, aF, bW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if uint32(bW) <= uint32(aF) {
		goto ca
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(dH+aF<<2)))
	if uint32(gj) <= uint32(dE) {
		goto cb
	}
	dI = 0
cc:
	dJ = dI
	dK = 1
	goto bq
cb:
	gk = *(*int32)(unsafe.Add(a, uint32(dH+dG<<2)))
	dI = base.B2i32(uint32(dE) < uint32(gk))
	goto cc
br:
	dL = 0
	m.StepsLeft = b - 1
	Fn11114(m, k, 134, dL, 1)
	a = m.M
	b = m.StepsLeft
	c = dL
	goto a
b7:
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+756)) = dO - bX
	gq = *(*int32)(unsafe.Add(a, uint32(Y)+752))
	dP = (gq + bX) & 3
	*(*int32)(unsafe.Add(a, uint32(Y)+752)) = dP
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(Y+dP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(gr)
	dQ = bX
	goto b8
M:
	dX = bU + dS<<5
	C = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+532))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(D) < uint32(j) {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	m.StepsLeft = b - 1
	Fn10874(m, aJ, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.StepsLeft = b - 1
	Fn10874(m, aG, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m.StepsLeft = b - 1
	Fn10874(m, ab, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	Fn10874(m, aa, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(Z+B<<2)))
	if uint32(gu) <= uint32(A) {
		goto ci
	}
	aH = 0
cj:
	dT = i - 2
	if uint32(dT) <= uint32(aH) {
		goto ck
	}
	aI = aH
	bY = dT
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 1
	dV = int32(uint32(bY-aI)>>(uint(dU)%32)) + aI
	aJ = dV + dU
	if uint32(i) <= uint32(aJ) {
		goto ce
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z+aJ<<2)))
	gy = base.B2i32(uint32(A) < uint32(bZ))
	if uint32(A) < uint32(bZ) {
		goto cm
	}
	b0 = bY
cn:
	if uint32(A) < uint32(bZ) {
		goto co
	}
	aK = aJ
cp:
	if uint32(aK) < uint32(b0) {
		aI = aK
		bY = b0
		goto cl
	}
	b1 = aK
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = b1
	b2 = b1
N:
	dW = b2
	goto M
ci:
	aa = B + 1
	if uint32(i) <= uint32(aa) {
		goto ch
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2)))
	if uint32(A) < uint32(gv) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = aa
	ab = B + 2
	if uint32(i) <= uint32(ab) {
		goto cg
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Z+ab<<2)))
	if uint32(A) < uint32(gw) {
		b2 = aa
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ab
	aG = B + 3
	if uint32(i) <= uint32(aG) {
		goto cf
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Z+aG<<2)))
	if uint32(A) < uint32(gx) {
		b2 = ab
		goto N
	}
	aH = aG
	goto cj
cr:
	dW = B
	goto M
ck:
	b1 = aH
	goto cq
cm:
	b0 = dV
	goto cn
co:
	aK = aI
	goto cp
O:
	if dW != d1 {
		goto e
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	d2 = gE
	goto bs
cs:
	m.StepsLeft = b - 1
	Fn10874(m, aO, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, aL, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	Fn10874(m, ae, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, ad, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(ac+D<<2)))
	if uint32(gz) <= uint32(C) {
		goto cw
	}
	aM = 0
cx:
	dY = j - 2
	if uint32(dY) <= uint32(aM) {
		goto cy
	}
	aN = aM
	b3 = dY
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 1
	d0 = int32(uint32(b3-aN)>>(uint(dZ)%32)) + aN
	aO = d0 + dZ
	if uint32(j) <= uint32(aO) {
		goto cs
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac+aO<<2)))
	gD = base.B2i32(uint32(C) < uint32(b4))
	if uint32(C) < uint32(b4) {
		goto cA
	}
	b5 = b3
cB:
	if uint32(C) < uint32(b4) {
		goto cC
	}
	aP = aO
cD:
	if uint32(aP) < uint32(b5) {
		aN = aP
		b3 = b5
		goto cz
	}
	b6 = aP
cE:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = b6
	b7 = b6
P:
	d1 = b7
	goto O
cw:
	ad = D + 1
	if uint32(j) <= uint32(ad) {
		goto cv
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ac+ad<<2)))
	if uint32(C) < uint32(gA) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ad
	ae = D + 2
	if uint32(j) <= uint32(ae) {
		goto cu
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ac+ae<<2)))
	if uint32(C) < uint32(gB) {
		b7 = ad
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ae
	aL = D + 3
	if uint32(j) <= uint32(aL) {
		goto ct
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ac+aL<<2)))
	if uint32(C) < uint32(gC) {
		b7 = ae
		goto P
	}
	aM = aL
	goto cx
cF:
	d1 = D
	goto O
cy:
	b6 = aM
	goto cE
cA:
	b5 = d0
	goto cB
cC:
	aP = aN
	goto cD
a7:
	m.StepsLeft = b - 1
	gG = Fn2845(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = gG
	goto a
j:
	d4 = ce
	goto ba
y:
	gR = 1002
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(gR)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	gT = gS & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(gT)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = is&-4294967296 | it
	ce = q
	goto j
a8:
	m.StepsLeft = b - 1
	gM = Fn2612(m, aQ, 20)
	a = m.M
	b = m.StepsLeft
	cd = gM
	goto a9
i:
	d5 = ck
	goto a1
w:
	g4 = 1002
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(g4)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	g6 = g5 & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(g6)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = iu&-4294967296 | iv
	ck = r
	goto i
aZ:
	m.StepsLeft = b - 1
	gZ = Fn2612(m, aT, 20)
	a = m.M
	b = m.StepsLeft
	cj = gZ
	goto a0
u:
	hj = 1052
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(hj)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	hl = hk & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(hl)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ix<<32 | iw
	aX = l
	goto h
aX:
	m.StepsLeft = b - 1
	he = Fn2612(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cr = he
	goto aY
d:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(es), 156, 0)
	a = m.M
	b = m.StepsLeft
	L = E
	goto c
q:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	L = E
	goto c
aO:
	if aY == 0 {
		goto d
	}
	ct = aY
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+8)))
	if int32(1)<<(uint(d9)%32)&212480 != 0 {
		goto cH
	}
	ea = 0
cI:
	if ea != 0 {
		goto aU
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if eb != 0 {
		ct = eb
		goto cG
	}
	goto d
cH:
	ea = base.B2i32(uint32(d9) <= 17)
	goto cI
aP:
	ee = base.B2i32(uint32(ed) <= 17)
	goto aQ
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ef != 0 {
		ah = ef
		goto p
	}
	if ec != 0 {
		goto q
	}
	goto d
aT:
	ah = ai
	ec = 1
	goto p
s:
	hE = 1056
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(hE)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	hG = hF & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(hG)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = iy&-4294967296 | es&4294967295
	L = t
	goto c
aV:
	m.StepsLeft = b - 1
	hz = Fn2612(m, aZ, 20)
	a = m.M
	b = m.StepsLeft
	cx = hz
	goto aW
Q:
	m.StepsLeft = b - 1
	hN = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hN == 0 {
		O = N
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iz = *(*int64)(unsafe.Add(a, uint32(eh+hO<<5)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hP = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	if uint32(hP) <= 19 {
		goto cJ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4 == 0 {
		goto R
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cB = (0-cA)&7 + cA
	cC = cB + 20
	hR = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if base.B2i32(uint32(hR) < uint32(cC))|base.B2i32(uint32(cC) < uint32(cA)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cC
	if cB != 0 {
		u = cB
		goto S
	}
R:
	m.StepsLeft = b - 1
	hS = Fn2611(m, a3, 20)
	a = m.M
	b = m.StepsLeft
	cD = hS
cK:
	if cD != 0 {
		u = cD
		goto S
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(hT)+73)) = uint8(hU)
	O = 0
	goto b
aL:
	if a1 != 0 {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	O = N
	goto b
cL:
	a2 = a1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if hL == 0 {
		goto cO
	}
cP:
	ei = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if ei != 0 {
		a2 = ei
		goto cN
	}
	goto cM
cO:
	hM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if hM == cy {
		goto Q
	}
	goto cP
aM:
	cz = a1
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+8)))
	if int32(1)<<(uint(ej)%32)&212488 != 0 {
		goto cR
	}
	ek = 0
cS:
	if ek != 0 {
		goto Q
	}
	el = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if el != 0 {
		cz = el
		goto cQ
	}
	goto aN
cR:
	ek = base.B2i32(uint32(ej) <= 17)
	goto cS
S:
	hV = 1055
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hV)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	hX = hW & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(hX)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = iz&-4294967296 | et&4294967295
	O = u
	goto b
cJ:
	m.StepsLeft = b - 1
	hQ = Fn2612(m, a3, 20)
	a = m.M
	b = m.StepsLeft
	cD = hQ
	goto cK
cT:
	m.StepsLeft = b - 1
	h1 = Fn2856(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = h1
	goto a
aJ:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(em)+88)))
	if h0&128 != 0 {
		goto cT
	}
	goto aK
aG:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iB = *(*int64)(unsafe.Add(a, uint32(en+h7<<5)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	if uint32(h8) <= 15 {
		goto cU
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		goto T
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cF = (0-cE)&7 + cE
	cG = cF + 16
	ia = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if base.B2i32(uint32(ia) < uint32(cG))|base.B2i32(uint32(cG) < uint32(cE)) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cG
	if cF != 0 {
		F = cF
		goto U
	}
T:
	m.StepsLeft = b - 1
	ib = Fn2611(m, a5, 16)
	a = m.M
	b = m.StepsLeft
	cH = ib
cV:
	if cH != 0 {
		F = cH
		goto U
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	id = 1
	*(*uint8)(unsafe.Add(a, uint32(ic)+73)) = uint8(id)
	ep = 0
	goto aI
U:
	ie = 1072
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ie)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	ih = ig & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(ih)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = iB&-4294967296 | iA
	eo = F
	goto aH
cU:
	m.StepsLeft = b - 1
	h9 = Fn2612(m, a5, 16)
	a = m.M
	b = m.StepsLeft
	cH = h9
	goto cV
Y:
	ik = *(*int32)(unsafe.Add(a, uint32(cI)+104))
	*(*int32)(unsafe.Add(a, uint32(cI)+104)) = ik - 1
	goto Z
}
func Fn2919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, eX, d, E, aU, eY, eZ, ai, bX, aV, e0, e1, aW, aX, bY, e2 int32
	var n, bZ, b0, e3, b1, b2, e4, e5, aY, e6, aj, b3, e7, b4, e8, e9 int32
	var b5, b6, fa, fb, fc, b7, fd, fe, b8, ff, fg, b9, fh, F, fi, aZ int32
	var fj, ca, fk, cb, a0, fl, fm, cc, fn, fo, fp, fq, cd, fr, ce, fs int32
	var ft, z, fu, fv, fw, a1, cf, G, fx, a2, fy, cg, fz, ch, a3, H int32
	var fA, a4, fB, ci, fC, cj, a5, ck, fD, cl, fE, a6, fF, fG, cm, cn int32
	var fH, co, fI, a7, cp, a8, I, a9, cq, cr, ba, cs, fJ, ct, fK, ak int32
	var cu, bb, cv, fL, fM, cw, cx, cy, fN, cz, fO, fP, fQ, cA, cB, J int32
	var cC, bc, fR, cD, fS, fT, cE, fU, cF, cG, f, p, q, i, K, fV int32
	var L, fW, N, fX, al, fY, am, cH, an, bd, cI, cJ, ao, be, fZ, bf int32
	var ap, bg, bh, cK, cL, r, s, j, O, f0, P, f1, Q, f2, aq, f3 int32
	var ar, cM, as, bi, cN, cO, at, bj, f4, bk, au, bl, bm, cP, f5, cQ int32
	var bn, cR, cS, bo, cT, f6, cU, f7, av, cV, bp, cW, f8, f9, cX, cY int32
	var cZ, ga, c0, gb, gc, gd, c1, c2, R, c3, bq, ge, c4, gf, gg, c5 int32
	var gh, c6, c7, g, t, u, k, S, gi, T, gj, U, gk, aw, gl, ax int32
	var c8, ay, br, c9, da, az, bs, gm, bt, aA, bu, bv, db, dc, v, w int32
	var l, V, gn, W, gp, X, gq, aB, gr, aC, dd, aD, bw, de, df, aE int32
	var bx, gs, by, aF, bz, bA, dg, gt, dh, gu, di, gv, Y, gw, bB, gx int32
	var dj, gy, dk, bC, gz, bD, gA, Z, dl, gB, dm, gC, A, gD, dn, h int32
	var gE, bE, gF, gG, do, dp, dq, gH, dr, ds, gI, gJ, dt, gK, du, dv int32
	var gL, dw, dx, gM, dy, gN, gO, dz, gP, B, gQ, gR, gS, bF, dA, gT int32
	var gU, o, dB, dC, dD, gV, dE, dF, gW, gX, dG, C, dH, dI, dJ, gY int32
	var dK, dL, gZ, g0, dM, aa, g1, dN, g2, g3, g4, g5, bG, g6, ab, g7 int32
	var g8, g9, ha, aG, dO, bH, dP, dQ, dR, dS, ac, dT, dU, dV, dW, ad int32
	var hb, hc, hd, dX, dY, aH, bI, he, ae, hf, hg, hh, hi, aI, dZ, aJ int32
	var hj, hk, d0, d1, bJ, d2, d3, d4, d5, hl, d6, aK, hm, d7, hn, ho int32
	var hp, aL, aM, bK, d8, d9, ea, hq, hr, aN, eb, bL, bM, ec, hs, ht int32
	var hu, ed, hv, hw, hx, hy, hz, bN, ee, ef, eg, hA, eh, hB, hC, hD int32
	var ei, ej, ek, aO, hE, hF, el, em, aP, hG, e, hH, en, hI, hJ, bO int32
	var hK, eo, ep, eq, hL, er, es, hM, hN, et, x, hO, eu, ev, hP, ew int32
	var ex, hQ, hR, ey, hS, bP, hT, hU, hV, hW, hX, ez, hY, y, hZ, aQ int32
	var aR, bQ, eA, eB, eC, h0, h1, aS, eD, bR, bS, eE, h2, h3, h4, eF int32
	var h5, h6, h7, h8, h9, bT, eG, eH, eI, ia, eJ, ib, ic, id, eK, eL int32
	var eM, aT, ie, ig, eN, eO, D, ih, ii, ij, af, ik, il, eP, eQ, im int32
	var in, eR, io, ip, eS, iq, bU, ir, ag, eT, is, eU, ah, eV, eW, c int32
	var bV, it int32
	_, _, _, _ = fZ, f4, gm, gs
	bW = 0
	eX = m.G0
	d = eX - 96
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aU == bW {
		goto H
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aU)+104))
	*(*int32)(unsafe.Add(a, uint32(aU)+104)) = eZ + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aV == 0 {
		aW = bX
		aX = ai
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)+104))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+108))
	if uint32(e1) <= uint32(e0) {
		bY = ai
		goto I
	}
	aW = bX
	aX = ai
l:
	if uint32(aW) < uint32(d) {
		goto J
	}
	bY = aX
I:
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+72)) = uint8(e2)
	c = 0
a:
	bV = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if bV != 0 {
		goto K
	}
L:
	m.G0 = d + 96
	m.StepsLeft = b
	return c
J:
	n = l0 + 936
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bZ != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	e4 = Fn3359(m, n, d+83, 1)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		goto N
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	aY = e5
O:
	switch aY - 2 {
	case 0:
		c = 7
		goto a
	default:
		z = aY
	case 11:
		goto P
	case 27:
		goto Q
	case 28:
		goto R
	case 30:
		goto S
	case 33:
		goto T
	case 34:
		goto U
	case 35:
		goto V
	case 36:
		goto W
	case 37:
		goto X
	case 38:
		goto Y
	case 40:
		goto Z
	case 41:
		goto aa
	case 42:
		goto ab
	case 44:
		goto ac
	case 45:
		goto ad
	case 46:
		goto ae
	case 47:
		goto af
	case 48:
		goto ag
	case 49:
		goto ah
	case 50:
		goto ai
	case 51:
		goto aj
	case 56:
		goto ak
	case 69:
		goto al
	}
am:
	if z != 58 {
		goto an
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	a1 = fw
ao:
	cf = 0
	if base.B2i32(a1&6 == cf)|base.B2i32(a1&16384 == cf) != 0 {
		ck = 58
		goto m
	}
	G = 0
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fx + a2
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fy - a2) & 3
	m.StepsLeft = b - 1
	cg = Fn2906(m, l0, G, l1, a2, G)
	a = m.M
	b = m.StepsLeft
	if cg == G {
		a3 = G
		goto n
	}
	m.StepsLeft = b - 1
	fz = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		a3 = G
		goto n
	}
	if cg == 32 {
		goto ap
	}
	ch = 1
aq:
	a3 = ch
n:
	c = a3
	goto a
H:
	eY = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aW = eY
	aX = E
	goto l
M:
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bZ - b0
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b1 = (e3 + b0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b1<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(b2)
	aY = b2
	goto O
N:
	c = 0
	goto a
ae:
	eW = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 219, eW, 1)
	a = m.M
	b = m.StepsLeft
	c = eW
	goto a
ad:
	eV = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 185, eV, 1)
	a = m.M
	b = m.StepsLeft
	c = eV
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	c = 0
	goto a
ai:
	ij = m.G0
	af = ij - 16
	m.G0 = af
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ik != 0 {
		goto ar
	}
	eQ = 0
	m.StepsLeft = b - 1
	im = Fn3359(m, l0+936, af+15, eQ)
	a = m.M
	b = m.StepsLeft
	if im == eQ {
		ah = 0
		goto e
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = in + eR
	io = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (io - eR) & 3
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(af)+15)))
	eS = ip
as:
	switch eS&255 - 8 {
	case 0, 7:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	ah = 0
e:
	m.G0 = af + 16
	c = ah
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8445168
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8440814
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+48, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
ag:
	m.StepsLeft = b - 1
	ii = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	c = ii
	goto a
ac:
	m.StepsLeft = b - 1
	ih = Fn2927(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ih
	goto a
af:
	hZ = m.G0
	aQ = hZ - 16
	m.G0 = aQ
	aR = l0 + 624
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eA = aR + bQ<<5
	eB = l0 + 936
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eC != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	h6 = Fn3359(m, eB, aQ+15, 1)
	a = m.M
	b = m.StepsLeft
	if h6 == 0 {
		goto av
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	h8 = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bT = h9
	eG = h8
	eH = h7 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eH
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bT - 1) & 3
	eI = l0 + 88
	m.StepsLeft = b - 1
	ia = Fn3273(m, eI, eG)
	a = m.M
	b = m.StepsLeft
	eJ = aR + bT<<5
	ib = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	m.StepsLeft = b - 1
	ic = Fn3273(m, eI, ib)
	a = m.M
	b = m.StepsLeft
	if ia != ic {
		goto o
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	eK = id
ax:
	switch eK & 255 {
	case 0, 2, 14:
		goto ay
	case 1:
		goto o
	default:
	}
	aT = 0
	m.StepsLeft = b - 1
	ie = Fn2906(m, l0, aT, l1, 1, aT)
	a = m.M
	b = m.StepsLeft
	if ie == aT {
		D = aT
		goto c
	}
	m.StepsLeft = b - 1
	ig = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if ig != 0 {
		goto az
	}
	eN = 0
aA:
	D = eN
c:
	m.G0 = aQ + 16
	c = D
	goto a
Z:
	hG = m.G0
	e = hG - 16
	m.G0 = e
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	en = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(en)+5)))
	if hI&1 == 0 {
		goto aB
	}
aC:
	bO = 0
	m.StepsLeft = b - 1
	hK = Fn2693(m, l0, 286, bO)
	a = m.M
	b = m.StepsLeft
	if hK == bO {
		y = bO
		goto b
	}
aD:
	eo = l0 + 936
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ep != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	hM = Fn3359(m, eo, e+14, 2)
	a = m.M
	b = m.StepsLeft
	if hM == 0 {
		goto aF
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	et = hN
aG:
	if et == 15 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 271, 0)
	a = m.M
	b = m.StepsLeft
aF:
	y = 0
b:
	m.G0 = e + 16
	c = y
	goto a
aa:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+4)))
	if hn&4 != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8469615
	m.StepsLeft = b - 1
	Fn11114(m, l0, 170, d+32, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
W:
	bI = 0
	he = m.G0
	ae = he - 16
	m.G0 = ae
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hg = *(*int32)(unsafe.Add(a, uint32(l0+hf<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bI
	m.StepsLeft = b - 1
	hh = Fn2933(m, l0, l1, ae+12)
	a = m.M
	b = m.StepsLeft
	if hh == bI {
		aK = bI
		goto i
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(hi)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if dZ != 0 {
		goto aK
	}
	if aI != 0 {
		goto aL
	}
aM:
	d5 = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, hg, 295, d5)
	a = m.M
	b = m.StepsLeft
	aK = d5
i:
	m.G0 = ae + 16
	c = aK
	goto a
X:
	bG = 0
	g6 = m.G0
	ab = g6 - 16
	m.G0 = ab
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+g7<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bG
	m.StepsLeft = b - 1
	g9 = Fn2933(m, l0, l1, ab+12)
	a = m.M
	b = m.StepsLeft
	if g9 == bG {
		aH = bG
		goto j
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(ha)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if dO == 0 {
		goto aN
	}
	if aG == 0 {
		goto f
	}
	dS = 0
	ac = aG
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if int32(1)<<(uint(dT)%32)&212480 != 0 {
		goto aO
	}
	dU = 0
aP:
	if dU == 0 {
		goto aQ
	}
	dW = ac
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if ad == 0 {
		goto q
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if hb != 0 {
		goto aS
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if hc != dO {
		dW = ad
		goto aR
	}
aT:
	m.StepsLeft = b - 1
	hd = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = hd
j:
	m.G0 = ab + 16
	c = aH
	goto a
S:
	m.StepsLeft = b - 1
	g5 = Fn2921(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g5
	goto a
V:
	m.StepsLeft = b - 1
	g4 = Fn2920(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = g4
	goto a
T:
	gS = 13
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(gS)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dA = 16
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bF + dA
	gT = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = gT
	gU = m.G0
	o = gU - dA
	m.G0 = o
	dB = l0 + 936
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dC != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	gW = Fn3359(m, dB, o+14, 2)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		goto aV
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	dG = gX
aW:
	if dG&255 == 15 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
aV:
	aa = 0
g:
	m.G0 = o + 16
	if aa != 0 {
		goto aY
	}
	dN = 0
aZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3
	c = dN
	goto a
U:
	A = 0
	gD = m.G0
	dn = 16
	h = gD - dn
	m.G0 = h
	gE = 12
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(gE)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + dn
	gF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gF
	m.StepsLeft = b - 1
	gG = Fn2919(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gG == A {
		B = A
		goto d
	}
	do = l0 + 936
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dp != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	gI = Fn3359(m, do, h+14, 2)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		B = A
		goto d
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	dt = gJ
a1:
	if dt != 35 {
		goto a2
	}
	m.StepsLeft = b - 1
	gK = Fn2918(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		B = A
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if du != 0 {
		goto a3
	}
	dx = h + 15
	m.StepsLeft = b - 1
	gM = Fn3359(m, do, dx, 1)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		B = A
		goto d
	}
	dy = dx
a4:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if gN != 2 {
		goto a5
	}
a6:
	B = 1
d:
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR
	m.G0 = h + 16
	c = B
	goto a
R:
	m.StepsLeft = b - 1
	gC = Fn2916(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = gC
	goto a
ab:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gz + bD
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gA - bD) & 3
	Z = 0
	m.StepsLeft = b - 1
	dl = Fn2906(m, l0, Z, l1, bD, Z)
	a = m.M
	b = m.StepsLeft
	if dl == Z {
		c = Z
		goto a
	}
	m.StepsLeft = b - 1
	gB = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		c = Z
		goto a
	}
	if dl == 32 {
		goto a7
	}
	dm = 1
a8:
	c = dm
	goto a
m:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fD != 0 {
		goto a9
	}
	a6 = 0
	m.StepsLeft = b - 1
	fF = Fn3359(m, n, d+82, a6)
	a = m.M
	b = m.StepsLeft
	if fF == a6 {
		c = a6
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cm = 1
	cn = fG + cm
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cn
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	co = (fH - cm) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = co
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	a7 = co
	cp = fI
	a8 = base.B2i32(cn == 0)
ba:
	switch cp - 57 {
	case 0:
		goto bb
	default:
	case 6:
		goto bc
	}
h:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+82)))
	di = gu
bd:
	if di == 5 {
		goto be
	}
	Y = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gw + bB
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gx - bB) & 3
	m.StepsLeft = b - 1
	dj = Fn2906(m, l0, Y, l1, bB, Y)
	a = m.M
	b = m.StepsLeft
	if dj == Y {
		bC = Y
		goto r
	}
	m.StepsLeft = b - 1
	gy = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if gy == 0 {
		bC = Y
		goto r
	}
	if dj == 32 {
		goto bf
	}
	dk = 1
bg:
	bC = dk
r:
	c = bC
	goto a
an:
	if base.B2i32(z == 17)|base.B2i32(uint32(z-73) < 6)|base.B2i32(uint32((z-56)&255) < 16) != 0 {
		ck = z
		goto m
	}
	H = 0
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fA + a4
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fB - a4) & 3
	m.StepsLeft = b - 1
	ci = Fn2906(m, l0, H, l1, a4, H)
	a = m.M
	b = m.StepsLeft
	if ci == H {
		a5 = H
		goto s
	}
	m.StepsLeft = b - 1
	fC = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		a5 = H
		goto s
	}
	if ci == 32 {
		goto bh
	}
	cj = 1
bi:
	a5 = cj
s:
	c = a5
	goto a
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if cc&16390 != 2 {
		a1 = cc
		goto ao
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	m.StepsLeft = b - 1
	fp = m.T0[fo].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+26)))
	if fq == 0 {
		goto bj
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = fs | 16384
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	z = ft
	goto am
al:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if e8 != 0 {
		goto bk
	}
	b6 = 0
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	b7 = 32772
	m.StepsLeft = b - 1
	fd = Fn3359(m, n, d+84, base.B2i32(fc&b7 == b7))
	a = m.M
	b = m.StepsLeft
	if fd == b6 {
		c = b6
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fe + b8
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ff - b8) & 3
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	b9 = fg
bl:
	if b9&255 == 5 {
		goto bm
	}
	F = 0
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fi + aZ
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fj - aZ) & 3
	m.StepsLeft = b - 1
	ca = Fn2906(m, l0, F, l1, aZ, F)
	a = m.M
	b = m.StepsLeft
	if ca == F {
		a0 = F
		goto t
	}
	m.StepsLeft = b - 1
	fk = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if fk == 0 {
		a0 = F
		goto t
	}
	if ca == 32 {
		goto bn
	}
	cb = 1
bo:
	a0 = cb
t:
	c = a0
	goto a
Y:
	aj = 0
	m.StepsLeft = b - 1
	b3 = Fn2909(m, l0, l1, 1057, aj, aj)
	a = m.M
	b = m.StepsLeft
	if b3 == aj {
		c = aj
		goto a
	}
	m.StepsLeft = b - 1
	e7 = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		goto bp
	}
	b4 = 0
bq:
	c = b4
	goto a
P:
	m.StepsLeft = b - 1
	e6 = Fn2908(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = e6
	goto a
bp:
	b4 = b3
	goto bq
bk:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(e9+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(b5)
	b9 = b5
	goto bl
bm:
	m.StepsLeft = b - 1
	fh = Fn2911(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = fh
	goto a
bn:
	cb = 3
	goto bo
bj:
	cd = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, cd, 1)
	a = m.M
	b = m.StepsLeft
	c = cd
	goto a
ap:
	ch = 3
	goto aq
bh:
	cj = 3
	goto bi
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(cl+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+82)) = uint8(fE)
	a7 = cl
	cp = ck
	a8 = bW
	goto ba
bb:
	bn = l0 + 624
	cR = bn + a7<<5
	if a8 != 0 {
		goto u
	}
	cS = d + 84
	bo = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	cU = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)+528))
	av = f6 - f7
	cV = av + 1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(cV) < uint32(bp) {
		goto br
	}
	cY = cU
	cZ = cU
bs:
	*(*uint8)(unsafe.Add(a, uint32(cS)+1)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cY)
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if ga == 0 {
		goto bt
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if gb == 0 {
		goto u
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bn+(gc+1)&3<<5))))
	dh = gd
bu:
	if dh&255 != 29 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8440808
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d+16, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
bc:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+82)))
	switch I - 11 {
	case 0:
		goto bv
	default:
	case 2:
		goto v
	}
	if base.B2i32(uint32((I-56)&255) < 16)|base.B2i32(uint32(I-73) < 6) != 0 {
		goto v
	}
	if I != 17 {
		di = I
		goto bd
	}
v:
	a9 = l0 + 624
	cq = a9 + a7<<5
	if a8 != 0 {
		goto w
	}
	cr = d + 84
	ba = l0 + 88
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ct = 0
	fK = *(*int32)(unsafe.Add(a, uint32(ba)+528))
	ak = fJ - fK
	cu = ak + 1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uint32(cu) < uint32(bb) {
		goto bw
	}
	cx = ct
	cy = ct
bx:
	*(*uint8)(unsafe.Add(a, uint32(cr)+1)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cx)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if fN == 0 {
		goto by
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if fO == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a9+(fP+1)&3<<5))))
	cQ = fQ
bz:
	if cQ&255 == 1 {
		goto h
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8440836
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, d, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
w:
	cA = 0
	cB = d + 84
	J = n - 936
	cC = *(*int32)(unsafe.Add(a, uint32(J)+756))
	if cC != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	fT = Fn3359(m, n, cB, cA)
	a = m.M
	b = m.StepsLeft
	cE = fT
bB:
	if cE == 0 {
		c = cA
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fU + cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cG - cF) & 3
	f = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+532))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(q) < uint32(i) {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn10874(m, q, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.StepsLeft = b - 1
	Fn10874(m, ak, bb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	if uint32(bb) <= uint32(ak) {
		goto bD
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(cv+ak<<2)))
	if uint32(fL) <= uint32(cs) {
		goto bE
	}
	cw = 0
bF:
	cx = cw
	cy = 1
	goto bx
bE:
	fM = *(*int32)(unsafe.Add(a, uint32(cv+cu<<2)))
	cw = base.B2i32(uint32(cs) < uint32(fM))
	goto bF
by:
	cz = 0
	m.StepsLeft = b - 1
	Fn11114(m, n, 134, cz, 1)
	a = m.M
	b = m.StepsLeft
	c = cz
	goto a
bA:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(J)+756)) = cC - bc
	fR = *(*int32)(unsafe.Add(a, uint32(J)+752))
	cD = (fR + bc) & 3
	*(*int32)(unsafe.Add(a, uint32(J)+752)) = cD
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(J+cD<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(fS)
	cE = bc
	goto bB
x:
	cL = a9 + cG<<5
	r = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+532))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(s) < uint32(j) {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn10874(m, s, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn10874(m, ao, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10874(m, al, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn10874(m, N, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	Fn10874(m, L, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(K+q<<2)))
	if uint32(fV) <= uint32(p) {
		goto bL
	}
	am = 0
bM:
	cH = i - 2
	if uint32(cH) <= uint32(am) {
		goto bN
	}
	an = am
	bd = cH
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 1
	cJ = int32(uint32(bd-an)>>(uint(cI)%32)) + an
	ao = cJ + cI
	if uint32(i) <= uint32(ao) {
		goto bH
	}
	be = *(*int32)(unsafe.Add(a, uint32(K+ao<<2)))
	fZ = base.B2i32(uint32(p) < uint32(be))
	if uint32(p) < uint32(be) {
		goto bP
	}
	bf = bd
bQ:
	if uint32(p) < uint32(be) {
		goto bR
	}
	ap = ao
bS:
	if uint32(ap) < uint32(bf) {
		an = ap
		bd = bf
		goto bO
	}
	bg = ap
bT:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = bg
	bh = bg
y:
	cK = bh
	goto x
bL:
	L = q + 1
	if uint32(i) <= uint32(L) {
		goto bK
	}
	fW = *(*int32)(unsafe.Add(a, uint32(K+L<<2)))
	if uint32(p) < uint32(fW) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = L
	N = q + 2
	if uint32(i) <= uint32(N) {
		goto bJ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(K+N<<2)))
	if uint32(p) < uint32(fX) {
		bh = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = N
	al = q + 3
	if uint32(i) <= uint32(al) {
		goto bI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K+al<<2)))
	if uint32(p) < uint32(fY) {
		bh = N
		goto y
	}
	am = al
	goto bM
bU:
	cK = q
	goto x
bN:
	bg = am
	goto bT
bP:
	bf = cJ
	goto bQ
bR:
	ap = an
	goto bS
z:
	if cK != cP {
		goto h
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cQ = f5
	goto bz
bV:
	m.StepsLeft = b - 1
	Fn10874(m, at, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn10874(m, aq, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, Q, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	Fn10874(m, P, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(O+s<<2)))
	if uint32(f0) <= uint32(r) {
		goto bZ
	}
	ar = 0
b0:
	cM = j - 2
	if uint32(cM) <= uint32(ar) {
		goto b1
	}
	as = ar
	bi = cM
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 1
	cO = int32(uint32(bi-as)>>(uint(cN)%32)) + as
	at = cO + cN
	if uint32(j) <= uint32(at) {
		goto bV
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O+at<<2)))
	f4 = base.B2i32(uint32(r) < uint32(bj))
	if uint32(r) < uint32(bj) {
		goto b3
	}
	bk = bi
b4:
	if uint32(r) < uint32(bj) {
		goto b5
	}
	au = at
b6:
	if uint32(au) < uint32(bk) {
		as = au
		bi = bk
		goto b2
	}
	bl = au
b7:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = bl
	bm = bl
A:
	cP = bm
	goto z
bZ:
	P = s + 1
	if uint32(j) <= uint32(P) {
		goto bY
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(O+P<<2)))
	if uint32(r) < uint32(f1) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = P
	Q = s + 2
	if uint32(j) <= uint32(Q) {
		goto bX
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(O+Q<<2)))
	if uint32(r) < uint32(f2) {
		bm = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = Q
	aq = s + 3
	if uint32(j) <= uint32(aq) {
		goto bW
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(O+aq<<2)))
	if uint32(r) < uint32(f3) {
		bm = Q
		goto A
	}
	ar = aq
	goto b0
b8:
	cP = s
	goto z
b1:
	bl = ar
	goto b7
b3:
	bk = cO
	goto b4
b5:
	au = as
	goto b6
u:
	c1 = 0
	c2 = d + 84
	R = n - 936
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+756))
	if c3 != 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	gg = Fn3359(m, n, c2, c1)
	a = m.M
	b = m.StepsLeft
	c5 = gg
ca:
	if c5 == 0 {
		c = c1
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gh + c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (c7 - c6) & 3
	g = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	u = *(*int32)(unsafe.Add(a, uint32(g)+532))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(u) < uint32(k) {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	Fn10874(m, av, bp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if uint32(bp) <= uint32(av) {
		goto cc
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(cW+av<<2)))
	if uint32(f8) <= uint32(cT) {
		goto cd
	}
	cX = 0
ce:
	cY = cX
	cZ = 1
	goto bs
cd:
	f9 = *(*int32)(unsafe.Add(a, uint32(cW+cV<<2)))
	cX = base.B2i32(uint32(cT) < uint32(f9))
	goto ce
bt:
	c0 = 0
	m.StepsLeft = b - 1
	Fn11114(m, n, 134, c0, 1)
	a = m.M
	b = m.StepsLeft
	c = c0
	goto a
b9:
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(R)+756)) = c3 - bq
	ge = *(*int32)(unsafe.Add(a, uint32(R)+752))
	c4 = (ge + bq) & 3
	*(*int32)(unsafe.Add(a, uint32(R)+752)) = c4
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(R+c4<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(gf)
	c5 = bq
	goto ca
B:
	dc = bn + c7<<5
	v = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+532))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) < uint32(l) {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn10874(m, w, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m.StepsLeft = b - 1
	Fn10874(m, az, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	Fn10874(m, aw, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.StepsLeft = b - 1
	Fn10874(m, U, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.StepsLeft = b - 1
	Fn10874(m, T, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(S+u<<2)))
	if uint32(gi) <= uint32(t) {
		goto ck
	}
	ax = 0
cl:
	c8 = k - 2
	if uint32(c8) <= uint32(ax) {
		goto cm
	}
	ay = ax
	br = c8
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = 1
	da = int32(uint32(br-ay)>>(uint(c9)%32)) + ay
	az = da + c9
	if uint32(k) <= uint32(az) {
		goto cg
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S+az<<2)))
	gm = base.B2i32(uint32(t) < uint32(bs))
	if uint32(t) < uint32(bs) {
		goto co
	}
	bt = br
cp:
	if uint32(t) < uint32(bs) {
		goto cq
	}
	aA = az
cr:
	if uint32(aA) < uint32(bt) {
		ay = aA
		br = bt
		goto cn
	}
	bu = aA
cs:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = bu
	bv = bu
C:
	db = bv
	goto B
ck:
	T = u + 1
	if uint32(k) <= uint32(T) {
		goto cj
	}
	gj = *(*int32)(unsafe.Add(a, uint32(S+T<<2)))
	if uint32(t) < uint32(gj) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = T
	U = u + 2
	if uint32(k) <= uint32(U) {
		goto ci
	}
	gk = *(*int32)(unsafe.Add(a, uint32(S+U<<2)))
	if uint32(t) < uint32(gk) {
		bv = T
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = U
	aw = u + 3
	if uint32(k) <= uint32(aw) {
		goto ch
	}
	gl = *(*int32)(unsafe.Add(a, uint32(S+aw<<2)))
	if uint32(t) < uint32(gl) {
		bv = U
		goto C
	}
	ax = aw
	goto cl
ct:
	db = u
	goto B
cm:
	bu = ax
	goto cs
co:
	bt = da
	goto cp
cq:
	aA = ay
	goto cr
D:
	if db != dg {
		goto h
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	dh = gt
	goto bu
cu:
	m.StepsLeft = b - 1
	Fn10874(m, aE, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, aB, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn10874(m, X, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	Fn10874(m, W, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	if uint32(gn) <= uint32(v) {
		goto cy
	}
	aC = 0
cz:
	dd = l - 2
	if uint32(dd) <= uint32(aC) {
		goto cA
	}
	aD = aC
	bw = dd
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 1
	df = int32(uint32(bw-aD)>>(uint(de)%32)) + aD
	aE = df + de
	if uint32(l) <= uint32(aE) {
		goto cu
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V+aE<<2)))
	gs = base.B2i32(uint32(v) < uint32(bx))
	if uint32(v) < uint32(bx) {
		goto cC
	}
	by = bw
cD:
	if uint32(v) < uint32(bx) {
		goto cE
	}
	aF = aE
cF:
	if uint32(aF) < uint32(by) {
		aD = aF
		bw = by
		goto cB
	}
	bz = aF
cG:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = bz
	bA = bz
E:
	dg = bA
	goto D
cy:
	W = w + 1
	if uint32(l) <= uint32(W) {
		goto cx
	}
	gp = *(*int32)(unsafe.Add(a, uint32(V+W<<2)))
	if uint32(v) < uint32(gp) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = W
	X = w + 2
	if uint32(l) <= uint32(X) {
		goto cw
	}
	gq = *(*int32)(unsafe.Add(a, uint32(V+X<<2)))
	if uint32(v) < uint32(gq) {
		bA = W
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = X
	aB = w + 3
	if uint32(l) <= uint32(aB) {
		goto cv
	}
	gr = *(*int32)(unsafe.Add(a, uint32(V+aB<<2)))
	if uint32(v) < uint32(gr) {
		bA = X
		goto E
	}
	aC = aB
	goto cz
cH:
	dg = w
	goto D
cA:
	bz = aC
	goto cG
cC:
	by = df
	goto cD
cE:
	aF = aD
	goto cF
be:
	m.StepsLeft = b - 1
	gv = Fn2911(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = gv
	goto a
bf:
	dk = 3
	goto bg
a7:
	dm = 3
	goto a8
a0:
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dp - dq
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dr = (gH + dq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dr
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dr<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(ds)
	dt = ds
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 309, 0)
	a = m.M
	b = m.StepsLeft
	B = A
	goto d
a3:
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = du - dv
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dw = (gL + dv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dw
	dy = l0 + dw<<5 + 624
	goto a4
a5:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gO + dz
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gP - dz) & 3
	goto a6
aX:
	C = 0
	m.StepsLeft = b - 1
	dH = Fn2906(m, l0, C, l1, 1, C)
	a = m.M
	b = m.StepsLeft
	if dH == C {
		aa = C
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dI != 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	gZ = Fn3359(m, dB, o+15, 2)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		aa = C
		goto g
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	dM = g0
cJ:
	if dM != 16 {
		goto cK
	}
	aa = dH
	goto g
aU:
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dC - dD
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dE = (gV + dD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dE<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(o)+14)) = uint8(dF)
	dG = dF
	goto aW
cI:
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dI - dJ
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dK = (gY + dJ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dK<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(dL)
	dM = dL
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	aa = C
	goto g
aY:
	m.StepsLeft = b - 1
	g1 = Fn2919(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dN = base.B2i32(g1 != 0)
	goto aZ
f:
	dY = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, g8, 156, dY)
	a = m.M
	b = m.StepsLeft
	aH = dY
	goto j
q:
	dX = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, dX)
	a = m.M
	b = m.StepsLeft
	aH = dX
	goto j
aN:
	if aG == 0 {
		goto f
	}
	bH = aG
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+8)))
	if int32(1)<<(uint(dP)%32)&212480 != 0 {
		goto cM
	}
	dQ = 0
cN:
	if dQ != 0 {
		goto aT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dR != 0 {
		bH = dR
		goto cL
	}
	goto f
cM:
	dQ = base.B2i32(uint32(dP) <= 17)
	goto cN
aO:
	dU = base.B2i32(uint32(dT) <= 17)
	goto aP
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if dV != 0 {
		ac = dV
		goto p
	}
	if dS != 0 {
		goto q
	}
	goto f
aS:
	dS = 1
	ac = ad
	goto p
F:
	m.StepsLeft = b - 1
	hl = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if hl != 0 {
		goto cO
	}
	d6 = 0
cP:
	aK = d6
	goto i
aK:
	if aI != 0 {
		goto cQ
	}
cR:
	d1 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, d1)
	a = m.M
	b = m.StepsLeft
	aK = d1
	goto i
cQ:
	aJ = aI
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if hj == 0 {
		goto cT
	}
cU:
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if d0 != 0 {
		aJ = d0
		goto cS
	}
	goto cR
cT:
	hk = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if hk == dZ {
		goto F
	}
	goto cU
aL:
	bJ = aI
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if int32(1)<<(uint(d2)%32)&212488 != 0 {
		goto cW
	}
	d3 = 0
cX:
	if d3 != 0 {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if d4 != 0 {
		bJ = d4
		goto cV
	}
	goto aM
cW:
	d3 = base.B2i32(uint32(d2) <= 17)
	goto cX
cO:
	d6 = 5
	goto cP
cY:
	hp = m.G0
	aL = hp - 16
	m.G0 = aL
	aM = l0 + 624
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d8 = aM + bK<<5
	d9 = l0 + 936
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ea != 0 {
		goto cZ
	}
	m.StepsLeft = b - 1
	hw = Fn3359(m, d9, aL+15, 1)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto c0
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hy = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bN = hz
	ee = hy
	ef = hx + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bN - 1) & 3
	eg = l0 + 88
	m.StepsLeft = b - 1
	hA = Fn3273(m, eg, ee)
	a = m.M
	b = m.StepsLeft
	eh = aM + bN<<5
	hB = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	m.StepsLeft = b - 1
	hC = Fn3273(m, eg, hB)
	a = m.M
	b = m.StepsLeft
	if hA != hC {
		goto G
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	ei = hD
c2:
	ej = ei & 255
	if int32(1)<<(uint(ej)%32)&16391 != 0 {
		goto c3
	}
	ek = 0
c4:
	if ek != 0 {
		goto G
	}
	aO = 0
	m.StepsLeft = b - 1
	hE = Fn2906(m, l0, aO, l1, 1, aO)
	a = m.M
	b = m.StepsLeft
	if hE == aO {
		aP = aO
		goto k
	}
G:
	m.StepsLeft = b - 1
	hF = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if hF != 0 {
		goto c5
	}
	el = 0
c6:
	aP = el
k:
	m.G0 = aL + 16
	c = aP
	goto a
aI:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+88)))
	if ho&128 != 0 {
		goto cY
	}
	goto aJ
c0:
	aP = 0
	goto k
c7:
	em = 0
	m.StepsLeft = b - 1
	Fn2644(m, d9, 134, em)
	a = m.M
	b = m.StepsLeft
	aP = em
	goto k
c8:
	m.StepsLeft = b - 1
	Fn10874(m, aN, bL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aN = hq - hr
	eb = aN + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bL) <= uint32(eb) {
		goto c7
	}
	if uint32(bL) <= uint32(aN) {
		goto c8
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hs = *(*int32)(unsafe.Add(a, uint32(ec+aN<<2)))
	if uint32(bM) < uint32(hs) {
		goto c9
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ec+eb<<2)))
	if !(uint32(ht) <= uint32(bM)) {
		hu = int32(*(*uint8)(unsafe.Add(a, uint32(aM+(bK+1)&3<<5))))
		ei = hu
		goto c2
	}
c9:
	ed = (bK + 1) & 3
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aM+ed<<5))))
	*(*uint8)(unsafe.Add(a, uint32(aL)+15)) = uint8(hv)
	bN = ed
	ee = bM
	ef = ea
	goto c1
c3:
	ek = base.B2i32(uint32(ej) <= 14)
	goto c4
c5:
	el = 4
	goto c6
aB:
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(en)+33)))
	if hJ&64 == 0 {
		goto aD
	}
	goto aC
aH:
	x = 0
	m.StepsLeft = b - 1
	hO = Fn2906(m, l0, x, l1, 1, x)
	a = m.M
	b = m.StepsLeft
	if hO == x {
		y = x
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eu != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	hQ = Fn3359(m, eo, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if hQ == 0 {
		y = x
		goto b
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	ey = hR
db:
	if ey != 16 {
		goto dc
	}
	hS = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(hS)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + 16
	hT = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hT
	m.StepsLeft = b - 1
	hU = Fn2919(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hW
	if hU == 0 {
		y = x
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(hX)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = hY | 4096
	y = 1
	goto b
aE:
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ep - eq
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	er = (hL + eq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = er
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l0+er<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(es)
	et = es
	goto aG
da:
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eu - ev
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ew = (hP + ev) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ew<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ex)
	ey = ex
	goto db
dc:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 266, 0)
	a = m.M
	b = m.StepsLeft
	y = x
	goto b
av:
	D = 0
	goto c
dd:
	eO = 0
	m.StepsLeft = b - 1
	Fn2644(m, eB, 134, eO)
	a = m.M
	b = m.StepsLeft
	D = eO
	goto c
de:
	m.StepsLeft = b - 1
	Fn10874(m, aS, bR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eM = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 242, eM)
	a = m.M
	b = m.StepsLeft
	D = eM
	goto c
ay:
	eL = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 246, eL)
	a = m.M
	b = m.StepsLeft
	D = eL
	goto c
au:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aS = h0 - h1
	eD = aS + 1
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bR) <= uint32(eD) {
		goto dd
	}
	if uint32(bR) <= uint32(aS) {
		goto de
	}
	bS = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h2 = *(*int32)(unsafe.Add(a, uint32(eE+aS<<2)))
	if uint32(bS) < uint32(h2) {
		goto df
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(eE+eD<<2)))
	if !(uint32(h3) <= uint32(bS)) {
		h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+(bQ+1)&3<<5))))
		eK = h4
		goto ax
	}
df:
	eF = (bQ + 1) & 3
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+eF<<5))))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+15)) = uint8(h5)
	bT = eF
	eG = bS
	eH = eC
	goto aw
az:
	eN = 6
	goto aA
ar:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(il+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(eP)
	eS = eP
	goto as
at:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iq + bU
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ir - bU) & 3
	ag = 0
	m.StepsLeft = b - 1
	eT = Fn2906(m, l0, ag, l1, bU, ag)
	a = m.M
	b = m.StepsLeft
	if eT == ag {
		ah = ag
		goto e
	}
	m.StepsLeft = b - 1
	is = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if is == 0 {
		ah = ag
		goto e
	}
	if eT == 32 {
		goto dg
	}
	eU = 1
dh:
	ah = eU
	goto e
dg:
	eU = 3
	goto dh
K:
	it = *(*int32)(unsafe.Add(a, uint32(bV)+104))
	*(*int32)(unsafe.Add(a, uint32(bV)+104)) = it - 1
	goto L
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bk, c, q, y, bl, bm, s, R, z, bn, bo, A, B, S, bp int32
	var C, t, T, bq, U, D, br, bs, V, W, bt, bu, X, Y, Z, h int32
	var u, f, e, aa, bv, ab, ac, E, bw, bx, F, ad, ae, by, af, ag int32
	var G, bz, bA, l, ah, ai, aj, H, bB, ak, al, bC, am, bD, an, ao int32
	var ap, bE, bF, bG, bH, bI, aq, ar, as, bJ, at, bK, au, av, aw, v int32
	var ax, bL, bM, ay, bN, bO, bP, bQ, bR, bS, i, bT, j, bU, az, aA int32
	var bV, aB, aC, bW, bX, aD, aE, bY, bZ, b0, n, b1, b2, b3, b4, aF int32
	var aG, aH, aI, I, b5, b6, aJ, aK, aL, b7, aM, aN, J, b8, b9, o int32
	var aO, aP, aQ, K, ca, aR, aS, cb, aT, cc, aU, w, aV, cd, ce, cf int32
	var cg, aW, ch, ci, L, N, aX, aY, cj, ck, cl, cm, aZ, a0, a1, cn int32
	var a2, co, a3, a4, a5, x, a6, cp, cq, a7, cr, cs, ct, cu, cv, cw int32
	var a8, a9, ba, g, cx, k, cy, bb, bc, cz, bd, be, cA, cB, bf, bg int32
	var cC, cD, cE, p, r, cF, cG, O, cH, bh, d, P, cI int32
	var bi, bj int64
	Q = l3
	bk = m.G0
	c = bk - 80
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(Q)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if y == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+104))
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = bm + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(s)+92))
	z = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if z == 0 {
		A = R
		B = s
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+104))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if uint32(bo) <= uint32(bn) {
		S = s
		goto k
	}
	A = R
	B = s
h:
	if uint32(A) < uint32(c) {
		goto l
	}
	S = B
k:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+72)) = uint8(bp)
	d = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if P != 0 {
		goto m
	}
n:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	C = Fn2944(m, l0, l1, l2, Q, 1, l4)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto o
	}
	t = l0 + 936
	T = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if T != 0 {
		goto p
	}
	D = 0
	m.StepsLeft = b - 1
	br = Fn3359(m, t, c+63, D)
	a = m.M
	b = m.StepsLeft
	if br == D {
		d = D
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	V = 1
	W = bs + V
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = W
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bt - V) & 3
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	X = bu
	Y = W
q:
	if X&255 != 10 {
		goto r
	}
	Z = l0 + 628
	h = l0 + 624
	u = c + 73
	f = Y
	e = C
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto s
	}
	E = 0
	m.StepsLeft = b - 1
	bw = Fn3359(m, t, c+63, E)
	a = m.M
	b = m.StepsLeft
	if bw == E {
		d = E
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	F = bx
t:
	switch F & 255 {
	case 0:
		goto i
	default:
	case 8:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 15:
		goto x
	}
	if F&254 != 22 {
		goto i
	}
	ba = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 316, ba, 1)
	a = m.M
	b = m.StepsLeft
	d = ba
	goto a
j:
	bl = *(*int32)(unsafe.Add(a, uint32(q)+92))
	A = bl
	B = q
	goto h
o:
	d = 0
	goto a
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(bq+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(U)
	X = U
	Y = T
	goto q
r:
	d = C
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8395006
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, c, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
z:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cG + O
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cH - O) & 3
	if uint32(e-25) < 2 {
		goto A
	}
	bh = O
B:
	d = bh
	goto a
s:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f - aa
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = (bv + aa) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h+ab<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ac)
	F = ac
	goto t
i:
	goto z
c:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cF
	e = r
	goto b
w:
	g = 0
	cx = m.G0
	k = cx - 16
	m.G0 = k
	m.StepsLeft = b - 1
	cy = Fn2906(m, l0, g, l1, 1, g)
	a = m.M
	b = m.StepsLeft
	if cy == g {
		p = g
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bb != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	cA = Fn3359(m, l0+936, k+15, 2)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		p = g
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	bf = cB
D:
	if bf&255 != 12 {
		goto E
	}
	if e == 35 {
		goto F
	}
G:
	p = 23
d:
	m.G0 = k + 16
	if p == 0 {
		d = g
		goto a
	}
	r = p
	goto c
x:
	m.StepsLeft = b - 1
	a9 = Fn2947(m, l0, 15, e, l1, l4)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		r = a9
		goto c
	}
	d = 0
	goto a
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aK != 0 {
		goto H
	}
	J = 0
	m.StepsLeft = b - 1
	b8 = Fn3359(m, t, c+63, J)
	a = m.M
	b = m.StepsLeft
	if b8 == J {
		d = J
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	o = b9
I:
	aO = 28
	aP = 255
	if base.B2i32(uint32((o-aO)&aP) < uint32(aO))|base.B2i32(uint32((o-73)&aP) < 6) != 0 {
		goto f
	}
	aQ = 255
	K = o & aQ
	if base.B2i32(K == 17)|base.B2i32(uint32((o-56)&aQ) < 16) != 0 {
		goto f
	}
	switch K - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if 2 < uint32((o-25)&255) {
		goto J
	}
f:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aR = h + ca<<5
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if uint32((aS-17)&255) <= 1 {
		goto K
	}
	aT = (aS - 25) & 255
	if uint32(aT) <= 81 {
		goto L
	}
	aU = 0
M:
	w = aU
N:
	if e == 35 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = w
	if base.B2i32(e != 16)|base.B2i32(w != 536871163) != 0 {
		r = 21
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+168))
	*(*int32)(unsafe.Add(a, uint32(aW)+168)) = ch - 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aX = 32772
	if N&aX != aX {
		goto P
	}
Q:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(L)+33)))
	ck = cj & 65023
	*(*uint16)(unsafe.Add(a, uint32(L)+33)) = uint16(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cl
	e = 27
	goto b
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ad != 0 {
		goto R
	}
	G = 0
	m.StepsLeft = b - 1
	bz = Fn3359(m, t, c+63, G)
	a = m.M
	b = m.StepsLeft
	if bz == G {
		d = G
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	l = bA
S:
	ah = 28
	ai = 255
	if base.B2i32(uint32((l-ah)&ai) < uint32(ah))|base.B2i32(uint32((l-73)&ai) < 6) != 0 {
		goto g
	}
	aj = 255
	H = l & aj
	if base.B2i32(H == 17)|base.B2i32(uint32((l-56)&aj) < 16) != 0 {
		goto g
	}
	switch H - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto g
	default:
	}
	if 2 < uint32((l-25)&255) {
		goto T
	}
g:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ak = h + bB<<5
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32((al-17)&255) <= 1 {
		goto U
	}
	am = (al - 25) & 255
	if uint32(am) <= 81 {
		goto V
	}
	an = 0
W:
	ao = an
X:
	if e == 35 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = ao
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = bH
	e = 22
	goto b
R:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad - ae
	by = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = (by + ae) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+af<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ag)
	l = ag
	goto S
T:
	switch H - 11 {
	case 0:
		goto aa
	default:
	case 4:
		goto ab
	case 7:
		goto ac
	}
	aJ = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, aJ, 1)
	a = m.M
	b = m.StepsLeft
	d = aJ
	goto a
U:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ao = bC
	goto X
V:
	bD = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[6])))
	an = bD
	goto W
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+33)))
	if bF&2 == 0 {
		goto y
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+164)) = uint8(bG)
	goto Z
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+20)))
	aF = 1
	aG = 0
	if base.B2i32(aF<<(uint(e)%32)&88080384 == aG)|base.B2i32(26 < uint32(e)) != 0 {
		goto ad
	}
	aH = aG
ae:
	if base.B2i32(b4 != aF)|aH == 0 {
		goto af
	}
	I = 0
	m.StepsLeft = b - 1
	b5 = Fn2946(m, l0, l1, c - -64, I)
	a = m.M
	b = m.StepsLeft
	if b5 == I {
		d = I
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = b6
	e = 14
	goto b
aa:
	i = 0
	bT = m.G0
	j = bT - 16
	m.G0 = j
	m.StepsLeft = b - 1
	bU = Fn2906(m, l0, i, l1, 1, i)
	a = m.M
	b = m.StepsLeft
	if bU == i {
		n = i
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if az != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bW = Fn3359(m, l0+936, j+15, 2)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		n = i
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	aD = bX
ah:
	if aD&255 != 12 {
		goto ai
	}
	if e == 35 {
		goto aj
	}
ak:
	n = 24
e:
	m.G0 = j + 16
	if n != 0 {
		r = n
		goto c
	}
	d = 0
	goto a
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = bI << 5
	ar = h + aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if uint32((as-17)&255) <= 1 {
		goto al
	}
	at = (as - 25) & 255
	if uint32(at) <= 81 {
		goto am
	}
	au = 0
an:
	av = au
ao:
	if e == 35 {
		goto ap
	}
	bi = *(*int64)(unsafe.Add(a, uint32(aq+Z)))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(v)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bi
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+160))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bi
	m.StepsLeft = b - 1
	bR = Fn3150(m, bL, bM, av, ax, bN, bP, c+16)
	a = m.M
	b = m.StepsLeft
	if bR == v {
		d = v
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = bS
	e = 26
	goto b
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	av = bJ
	goto ao
am:
	bK = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[6])))
	au = bK
	goto an
ap:
	aw = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 177, aw, 1)
	a = m.M
	b = m.StepsLeft
	d = aw
	goto a
ag:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - aA
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aB = (bV + aA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aB<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aC)
	aD = aC
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	n = i
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, j)
	a = m.M
	b = m.StepsLeft
	n = i
	goto e
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+33)))
	if bZ&2 == 0 {
		goto aq
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+164)) = uint8(b0)
	goto ak
ad:
	aH = (e - 21) & -7
	goto ae
af:
	aI = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 279, aI, 1)
	a = m.M
	b = m.StepsLeft
	d = aI
	goto a
H:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK - aL
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aM = (b7 + aL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h+aM<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(aN)
	o = aN
	goto I
J:
	if K == 18 {
		goto ar
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, a8, 1)
	a = m.M
	b = m.StepsLeft
	d = a8
	goto a
K:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	w = cb
	goto N
L:
	cc = *(*int32)(unsafe.Add(a, uint32(aT<<2)+uint32(_consts[6])))
	aU = cc
	goto M
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8395006
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, c+32, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+33)))
	if ce&2 == 0 {
		goto as
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+164)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = w
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cg
	e = 21
	goto b
P:
	aY = 0
	if base.B2i32(N&6 == aY)|base.B2i32(N&16384 == aY) != 0 {
		r = 27
		goto c
	}
	goto Q
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aZ = cm << 5
	a0 = h + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((a1-17)&255) <= 1 {
		goto at
	}
	a2 = (a1 - 25) & 255
	if uint32(a2) <= 81 {
		goto au
	}
	a3 = 0
av:
	a4 = a3
aw:
	if e == 35 {
		goto ax
	}
	bj = *(*int64)(unsafe.Add(a, uint32(aZ+Z)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(x)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bj
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(a7)+160))
	cs = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bj
	m.StepsLeft = b - 1
	cv = Fn3150(m, cp, cq, a4, a6, cr, ct, c+48)
	a = m.M
	b = m.StepsLeft
	if cv == x {
		d = x
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = cw
	e = 25
	goto b
at:
	cn = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a4 = cn
	goto aw
au:
	co = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[6])))
	a3 = co
	goto av
ax:
	a5 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 177, a5, 1)
	a = m.M
	b = m.StepsLeft
	d = a5
	goto a
C:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bb - bc
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = (cz + bc) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bd<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(be)
	bf = be
	goto D
E:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	p = g
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, k)
	a = m.M
	b = m.StepsLeft
	p = g
	goto d
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+33)))
	if cD&2 == 0 {
		goto ay
	}
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+164)) = uint8(cE)
	goto G
A:
	bh = 26
	goto B
m:
	cI = *(*int32)(unsafe.Add(a, uint32(P)+104))
	*(*int32)(unsafe.Add(a, uint32(P)+104)) = cI - 1
	goto n
}
func Fn3042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, b9, c, a4, ca, cb, a5, cc, a6, y, C, cd, ce, cf, g, e int32
	var cg, a7, ch, ci, h, ap, a8, cj, ck, cl, a9, cm, ba, cn, co, cp int32
	var aq, cq, cr, ar, cs, as, ct, s, at, bb, cu, cv, cw, bc, cx, cy int32
	var cz, au, cA, i, av, bd, be, cB, cC, cD, bf, cE, bg, cF, cG, cH int32
	var aw, cI, L, N, cJ, j, cK, cL, cM, cN, ax, cO, cP, cQ, t, ay int32
	var bh, cR, cS, cT, cU, cV, bi, cW, cX, cY, az, aA, cZ, F, D, A int32
	var n, O, bj, c0, c1, c2, c3, c4, c5, bk, c6, c7, c8, aB, c9, da int32
	var db, dc, bl, dd, de, aC, df, bm, dg, J, bn, dh, di, aD, dj, dk int32
	var P, dl, Q, dm, dn, aE, do, dp, bo, R, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, bp, S, dz, dA, dB, dC, dD, dE, dF, bq, dG, br, dH int32
	var u, aF, bs, dI, dJ, dK, bt, dL, dM, dN, aG, dO, dP, dQ, o, T int32
	var bu, dR, dS, dT, dU, bv, dV, dW, dX, aH, dY, dZ, d0, aI, d1, aJ int32
	var d2, v, aK, bw, d3, d4, d5, bx, d6, d7, d8, aL, d9, ea, eb, G int32
	var ec, ed, U, d, p, V, by, ee, ef, eg, eh, ei, ej, bz, ek, el int32
	var em, aM, en, eo, ep, eq, bA, er, es, aN, et, bB, eu, K, bC, ev int32
	var ew, aO, ex, ey, W, ez, X, bD, eA, eB, q, eC, B, eD, eE, bE int32
	var Y, eF, eG, eH, eI, eJ, eK, Z, bF, eL, aa, bG, bH, eM, ab, bI int32
	var bJ, aP, ac, bK, bL, ad, bM, aQ, ae, bN, bO, eN, af, bP, bQ, aR int32
	var ag, bR, bS, E, aS, bT, eO, bU, ah, eP, eQ, eR, eS, eT, bV, eU int32
	var eV, bW, eW, bX, ai, eX, eY, eZ, e0, e1, e2, aT, aj, e3, k, e4 int32
	var e5, e6, e7, aU, e8, e9, fa, w, aV, bY, fb, fc, fd, fe, ff, bZ int32
	var fg, fh, fi, aW, aX, fj, H, b0, fk, fl, aY, b1, z, fm, fn, r int32
	var ak, b2, fo, fp, fq, fr, fs, ft, b3, fu, fv, fw, aZ, fx, fy, al int32
	var fz, l, fA, fB, fC, fD, a0, fE, fF, fG, x, a1, b4, fH, fI, fJ int32
	var fK, fL, b5, fM, fN, fO, a2, a3, fP, I, fQ, b6, fR, am, b7, f int32
	var fS, fT, fU, b8, an, fV, fW, fX, fY, fZ int32
	var f0, f1, f2 int64
	ao = 0
	b9 = m.G0
	c = b9 - 80
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ao)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ao)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cb
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = cc - 12
	if a5 == a6 {
		goto E
	}
	y = c + 28
	C = a5
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if cd == 1148 {
		goto G
	}
	g = 0
	e = C
H:
	if ca&4194304 == 0 {
		goto I
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	ch = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ch == ci-12 {
		goto J
	}
	if a7 == 1030 {
		goto u
	}
K:
	if g != 0 {
		goto L
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bu = T + 3
	if bu < 0 {
		G = o
		goto c
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(dS-T) <= 2 {
		goto M
	}
	bv = bu
N:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bv
	dV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dW = 189
	*(*uint8)(unsafe.Add(a, uint32(dV+T))) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(o)+184))
	aH = dX + 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = aH
	dY = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(dY) < uint32(aH) {
		goto O
	}
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*uint16)(unsafe.Add(a, uint32(dZ+T)+1)) = uint16(dR)
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if d0 == 1023 {
		goto Q
	}
	aJ = 0
	m.StepsLeft = b - 1
	d2 = Fn3045(m, l0, e, aJ)
	a = m.M
	b = m.StepsLeft
	if d2 == aJ {
		f = aJ
		goto a
	}
R:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bw = aK + 1
	if bw < 0 {
		G = v
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aK == d3 {
		goto S
	}
	bx = bw
T:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bx
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d7 = 226
	*(*uint8)(unsafe.Add(a, uint32(d6+aK))) = uint8(d7)
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+184))
	aL = d8 - 1
	*(*int32)(unsafe.Add(a, uint32(v)+184)) = aL
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(d9) < uint32(aL) {
		goto U
	}
V:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	eb = ea + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(eb)
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if b7 != a6 {
		C = b7
		goto F
	}
	f = 1
a:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if fS == 0 {
		goto l
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if fT == 0 {
		goto l
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if fU == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b8 != 0 {
		goto W
	}
X:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
l:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
m:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
E:
	f = 1
	goto a
b:
	f = 0
	goto a
G:
	ce = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	g = ce
	e = cf
	goto H
u:
	if g != 0 {
		goto Y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = c + 12
	fm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+88)))
	if fn&8 == 0 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b2 = ak + 3
	if b2 < 0 {
		goto Z
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(z)+12)))
	fr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(fr-ak) <= 2 {
		goto aa
	}
	b3 = b2
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = b3
	fu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fv = 189
	*(*uint8)(unsafe.Add(a, uint32(fu+ak))) = uint8(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(r)+184))
	aZ = fw + 1
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = aZ
	fx = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if uint32(fx) < uint32(aZ) {
		goto ac
	}
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*uint16)(unsafe.Add(a, uint32(fy+ak)+1)) = uint16(fq)
	al = 0
	fz = m.G0
	l = fz - 32
	m.G0 = l
	fA = *(*int32)(unsafe.Add(a, uint32(z)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+420))
	fC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	Fn3104(m, l, fB, b1, fC)
	a = m.M
	b = m.StepsLeft
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if fD != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ec = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(ec)+74)) = uint8(ed)
	goto b
I:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cg != 1030 {
		goto K
	}
	goto u
J:
	if a7 != 1030 {
		goto af
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bd = av + 1
	if bd < 0 {
		G = i
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if av == cB {
		goto ag
	}
	bf = bd
ah:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bf
	cE = *(*int32)(unsafe.Add(a, uint32(i)+300))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = cE + bg
	cF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cG = 224
	*(*uint8)(unsafe.Add(a, uint32(cF+av))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(i)+184))
	aw = cH + bg
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = aw
	cI = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(cI) < uint32(aw) {
		goto ai
	}
aj:
	L = c + 12
	N = 0
	cJ = m.G0
	j = cJ - 32
	m.G0 = j
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+420))
	cM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	m.StepsLeft = b - 1
	Fn3104(m, j, cL, be, cM)
	a = m.M
	b = m.StepsLeft
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cN != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a8 = ap + 1
	if a8 < 0 {
		G = h
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ap == cj {
		goto al
	}
	a9 = a8
am:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a9
	cm = *(*int32)(unsafe.Add(a, uint32(h)+300))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = cm + ba
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = 224
	*(*uint8)(unsafe.Add(a, uint32(cn+ap))) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, uint32(h)+184))
	aq = cp + ba
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = aq
	cq = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(cq) < uint32(aq) {
		goto an
	}
ao:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cr == 1023 {
		goto ap
	}
	as = 0
	m.StepsLeft = b - 1
	ct = Fn3045(m, l0, e, as)
	a = m.M
	b = m.StepsLeft
	if ct == as {
		f = as
		goto a
	}
aq:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bb = at + 1
	if bb < 0 {
		G = s
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if at == cu {
		goto ar
	}
	bc = bb
as:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bc
	cx = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cy = 226
	*(*uint8)(unsafe.Add(a, uint32(cx+at))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(s)+184))
	au = cz - 1
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = au
	cA = *(*int32)(unsafe.Add(a, uint32(s)+180))
	if uint32(au) <= uint32(cA) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = au
	goto d
al:
	m.StepsLeft = b - 1
	ck = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = cl + 1
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = aq
	goto ao
ap:
	ar = 0
	m.StepsLeft = b - 1
	cs = Fn3044(m, l0, e, ar, ar)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		goto aq
	}
	f = ar
	goto a
ar:
	m.StepsLeft = b - 1
	cv = Fn11124(m, s+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bc = cw + 1
	goto as
ag:
	m.StepsLeft = b - 1
	cC = Fn11124(m, i+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = cD + 1
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = aw
	goto aj
at:
	if F != 0 {
		goto d
	}
	goto b
ak:
	f0 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = f0
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = be
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	m.StepsLeft = b - 1
	cP = Fn3142(m, j)
	a = m.M
	b = m.StepsLeft
	if cP == ax {
		F = N
		goto e
	}
	m.StepsLeft = b - 1
	cQ = Fn3143(m, j)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		F = N
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bh = ay + 1
	if bh < 0 {
		goto au
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ay == cT {
		goto av
	}
	bi = bh
aw:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bi
	cW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cX = 226
	*(*uint8)(unsafe.Add(a, uint32(cW+ay))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(t)+184))
	az = 1
	aA = cY - az
	*(*int32)(unsafe.Add(a, uint32(t)+184)) = aA
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+180))
	if uint32(aA) <= uint32(cZ) {
		F = az
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+180)) = aA
	F = az
e:
	m.G0 = j + 32
	goto at
au:
	cR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR)+74)) = uint8(cS)
	F = N
	goto e
av:
	m.StepsLeft = b - 1
	cU = Fn2959(m, t+12, 1)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		F = N
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bi = cV + 1
	goto aw
L:
	D = 0
	A = c + 12
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bj = O + 3
	if bj < D {
		goto ax
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(c3-O) <= 2 {
		goto ay
	}
	bk = bj
az:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bk
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c7 = 189
	*(*uint8)(unsafe.Add(a, uint32(c6+O))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+184))
	aB = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = aB
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(c9) < uint32(aB) {
		goto aA
	}
aB:
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*uint16)(unsafe.Add(a, uint32(da+O)+1)) = uint16(c2)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(A)+64)))
	if db == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if aC == 0 {
		f = D
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if df&2 != 0 {
		goto aD
	}
	P = 0
	m.StepsLeft = b - 1
	dl = Fn3021(m, l0, g, P, P)
	a = m.M
	b = m.StepsLeft
	if dl == P {
		Q = P
		goto o
	}
w:
	Q = 1
o:
	if Q == 0 {
		f = D
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if dm == 0 {
		goto m
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+44)))
	if dn != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0)+74)) = uint8(c1)
	aC = 0
	goto n
ay:
	m.StepsLeft = b - 1
	c4 = Fn2959(m, n+12, 3)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		c5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
		bk = c5 + 3
		goto az
	}
	aC = 0
	goto n
aA:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = aB
	goto aB
aC:
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+64)) = uint8(dc)
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+60)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(bl)
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dd
	m.StepsLeft = b - 1
	de = Fn3091(m, c+28)
	a = m.M
	b = m.StepsLeft
	aC = de
	goto n
aD:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if dg == 1047 {
		goto aF
	}
	m.StepsLeft = b - 1
	dk = Fn3026(m, l0, g, 1, bm)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		goto w
	}
	Q = 0
	goto o
aF:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(J)+68)))
	if bn&2048 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = bm
	dh = bn | 2048
	*(*uint16)(unsafe.Add(a, uint32(J)+68)) = uint16(dh)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(J)+89)))
	if di&1 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3197(m, J)
	a = m.M
	b = m.StepsLeft
x:
	aD = 0
	m.StepsLeft = b - 1
	dj = Fn3021(m, l0, g, aD, aD)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto w
	}
	Q = aD
	goto o
p:
	if aE == 0 {
		f = D
		goto a
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dF == 1023 {
		goto aG
	}
	br = 0
	m.StepsLeft = b - 1
	dH = Fn3045(m, l0, e, br)
	a = m.M
	b = m.StepsLeft
	if dH == br {
		f = D
		goto a
	}
aH:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bs = aF + 1
	if bs < 0 {
		G = u
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aF == dI {
		goto aI
	}
	bt = bs
aJ:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bt
	dL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dM = 226
	*(*uint8)(unsafe.Add(a, uint32(dL+aF))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(u)+184))
	aG = dN - 1
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = aG
	dO = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(dO) < uint32(aG) {
		goto aK
	}
aL:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dQ = dP + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(dQ)
	goto d
aM:
	if aE == 0 {
		goto p
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if dw == 0 {
		goto p
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if dx == 0 {
		goto y
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if dy == 0 {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bp != 0 {
		goto aN
	}
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
y:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(dE)
	goto p
aE:
	m.StepsLeft = b - 1
	aE = Fn3128(m, c+32)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto z
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(y)+44)))
	if do == 0 {
		goto z
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+40)))
	if dp != 0 {
		goto aP
	}
aQ:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+44)) = uint8(dv)
z:
	goto aM
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if bo != 0 {
		goto aR
	}
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(y)+24))
	du = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	goto aQ
aR:
	R = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(R)+140))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(dq+dr<<2))) = bo
	ds = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(R)+144)) = ds + 1
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = 0
	goto aS
aN:
	S = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dz = *(*int32)(unsafe.Add(a, uint32(S)+140))
	dA = *(*int32)(unsafe.Add(a, uint32(S)+144))
	*(*int32)(unsafe.Add(a, uint32(dz+dA<<2))) = bp
	dB = *(*int32)(unsafe.Add(a, uint32(S)+144))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = dB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto aO
aG:
	bq = 0
	m.StepsLeft = b - 1
	dG = Fn3044(m, l0, e, bq, bq)
	a = m.M
	b = m.StepsLeft
	if dG != 0 {
		goto aH
	}
	f = D
	goto a
aI:
	m.StepsLeft = b - 1
	dJ = Fn11124(m, u+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		f = D
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bt = dK + 1
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = aG
	goto aL
M:
	m.StepsLeft = b - 1
	dT = Fn11124(m, o+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if dT == 0 {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bv = dU + 3
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = aH
	goto P
Q:
	aI = 0
	m.StepsLeft = b - 1
	d1 = Fn3044(m, l0, e, aI, aI)
	a = m.M
	b = m.StepsLeft
	if d1 != 0 {
		goto R
	}
	f = aI
	goto a
S:
	m.StepsLeft = b - 1
	d4 = Fn11124(m, v+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bx = d5 + 1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = aL
	goto V
Y:
	U = 0
	d = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(p)+20))
	by = V + 3
	if by < U {
		goto aT
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	eh = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(eh-V) <= 2 {
		goto aU
	}
	bz = by
aV:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bz
	ek = *(*int32)(unsafe.Add(a, uint32(p)+16))
	el = 189
	*(*uint8)(unsafe.Add(a, uint32(ek+V))) = uint8(el)
	em = *(*int32)(unsafe.Add(a, uint32(p)+184))
	aM = em + 1
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = aM
	en = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(en) < uint32(aM) {
		goto aW
	}
aX:
	eo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*uint16)(unsafe.Add(a, uint32(eo+V)+1)) = uint16(eg)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if ep == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if aN == 0 {
		f = U
		goto a
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if et&2 != 0 {
		goto aZ
	}
	W = 0
	m.StepsLeft = b - 1
	ez = Fn3021(m, l0, g, W, W)
	a = m.M
	b = m.StepsLeft
	if ez == W {
		X = W
		goto r
	}
A:
	X = 1
r:
	if X == 0 {
		f = U
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if eA != 0 {
		goto a0
	}
	goto m
aT:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(ee)+74)) = uint8(ef)
	aN = 0
	goto q
aU:
	m.StepsLeft = b - 1
	ei = Fn2959(m, p+12, 3)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(p)+20))
		bz = ej + 3
		goto aV
	}
	aN = 0
	goto q
aW:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = aM
	goto aX
aY:
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(eq)
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bA)
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = er
	m.StepsLeft = b - 1
	es = Fn3091(m, c+28)
	a = m.M
	b = m.StepsLeft
	aN = es
	goto q
aZ:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if eu == 1047 {
		goto a1
	}
	m.StepsLeft = b - 1
	ey = Fn3026(m, l0, g, 1, bB)
	a = m.M
	b = m.StepsLeft
	if ey != 0 {
		goto A
	}
	X = 0
	goto r
a1:
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(K)+68)))
	if bC&2048 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = bB
	ev = bC | 2048
	*(*uint16)(unsafe.Add(a, uint32(K)+68)) = uint16(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(K)+89)))
	if ew&1 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3197(m, K)
	a = m.M
	b = m.StepsLeft
B:
	aO = 0
	m.StepsLeft = b - 1
	ex = Fn3021(m, l0, g, aO, aO)
	a = m.M
	b = m.StepsLeft
	if ex != 0 {
		goto A
	}
	X = aO
	goto r
a2:
	if aY != 0 {
		goto d
	}
	f = U
	goto a
a0:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if eB == 0 {
		goto m
	}
	q = c + 32
	eC = m.G0
	B = eC - 16
	m.G0 = B
	eD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if eD != 0 {
		goto C
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+36)))
	if eE == 0 {
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if bE != 0 {
		goto a3
	}
a4:
	eI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(eK)
C:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Z == -1 {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = -1
	m.StepsLeft = b - 1
	eL = Fn2991(m, bF, B+8)
	a = m.M
	b = m.StepsLeft
	if eL == 0 {
		goto a5
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bG = aa - Z
	bH = 0
	if base.B2i32(bG < aa)^base.B2i32(bH < Z) == bH {
		goto a6
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aT = 0
	if E == aT {
		aY = aT
		goto t
	}
	aj = 0
	e3 = m.G0
	k = e3 - 32
	m.G0 = k
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+420))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3104(m, k, e5, bD, e6)
	a = m.M
	b = m.StepsLeft
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if e7 != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(e2)
	goto s
a8:
	aS = 0
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if base.B2i32(E == aS)|base.B2i32(bT == aS) == aS {
		goto a9
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	bW = 0
	if E&base.B2i32(eV != bW) == bW {
		goto s
	}
	if bT == 0 {
		goto i
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if eW == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bX != 0 {
		goto ba
	}
bb:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	goto i
a3:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(Y)+140))
	eG = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(eF+eG<<2))) = bE
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = eH + 1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 0
	goto a4
j:
	m.G0 = B + 16
	goto a8
D:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ad == -1 {
		goto bc
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = -1
	m.StepsLeft = b - 1
	aQ = Fn2991(m, bM, B+12)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		E = aQ
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bN = ae - ad
	bO = 0
	if base.B2i32(bN < ae)^base.B2i32(bO < ad) == bO {
		goto bd
	}
be:
	goto h
a5:
	E = 0
	goto j
a6:
	eM = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	ab = Z
	bI = bG
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = ab + (eM + 1)
	aP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	if aP == 0 {
		goto D
	}
	ac = ab + aP
	if base.B2i32(aP < 0) != base.B2i32(ac < ab) {
		goto h
	}
	bK = aa - ac
	bL = 0
	if base.B2i32(bK < aa)^base.B2i32(bL < ac) == bL {
		ab = ac
		bI = bK
		goto bf
	}
	goto h
bc:
	E = 1
	goto j
bd:
	eN = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	af = ad
	bP = bN
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = af + (eN + 1)
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP
	if aR == 0 {
		E = aQ
		goto j
	}
	ag = af + aR
	if base.B2i32(aR < 0) != base.B2i32(ag < af) {
		goto h
	}
	bR = ae - ag
	bS = 0
	if base.B2i32(bR < ae)^base.B2i32(bS < ag) == bS {
		af = ag
		bP = bR
		goto bg
	}
	goto be
a9:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if eO != 0 {
		goto bh
	}
bi:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bV)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if E&base.B2i32(eU != bV) != 0 {
		goto i
	}
	goto s
bh:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bU != 0 {
		goto bj
	}
bk:
	eS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	goto bi
bj:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eP = *(*int32)(unsafe.Add(a, uint32(ah)+140))
	eQ = *(*int32)(unsafe.Add(a, uint32(ah)+144))
	*(*int32)(unsafe.Add(a, uint32(eP+eQ<<2))) = bU
	eR = *(*int32)(unsafe.Add(a, uint32(ah)+144))
	*(*int32)(unsafe.Add(a, uint32(ah)+144)) = eR + 1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto bk
ba:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eX = *(*int32)(unsafe.Add(a, uint32(ai)+140))
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+144))
	*(*int32)(unsafe.Add(a, uint32(eX+eY<<2))) = bX
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+144))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto bb
t:
	goto a2
bl:
	if H == 0 {
		aY = aT
		goto t
	}
	b0 = 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	fl = fk + b0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(fl)
	aY = b0
	goto t
a7:
	f1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = f1
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bD
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e8
	m.StepsLeft = b - 1
	e9 = Fn3142(m, k)
	a = m.M
	b = m.StepsLeft
	if e9 == aU {
		H = aj
		goto f
	}
	m.StepsLeft = b - 1
	fa = Fn3143(m, k)
	a = m.M
	b = m.StepsLeft
	if fa == 0 {
		H = aj
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bY = aV + 1
	if bY < 0 {
		goto bm
	}
	fd = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aV == fd {
		goto bn
	}
	bZ = bY
bo:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bZ
	fg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fh = 226
	*(*uint8)(unsafe.Add(a, uint32(fg+aV))) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(w)+184))
	aW = 1
	aX = fi - aW
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = aX
	fj = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(aX) <= uint32(fj) {
		H = aW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = aX
	H = aW
f:
	m.G0 = k + 32
	goto bl
bm:
	fb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(fb)+74)) = uint8(fc)
	H = aj
	goto f
bn:
	m.StepsLeft = b - 1
	fe = Fn2959(m, w+12, 1)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		H = aj
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bZ = ff + 1
	goto bo
k:
	if am == 0 {
		goto b
	}
	goto d
v:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+12)))
	b6 = 1
	fR = fQ + b6
	*(*uint16)(unsafe.Add(a, uint32(z)+12)) = uint16(fR)
	am = b6
	goto k
Z:
	fo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(fo)+74)) = uint8(fp)
	am = 0
	goto k
aa:
	m.StepsLeft = b - 1
	fs = Fn11124(m, r+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		am = 0
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b3 = ft + 3
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = aZ
	goto ad
bp:
	if I != 0 {
		goto v
	}
	am = 0
	goto k
ae:
	f2 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = f2
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(l))) = fE
	m.StepsLeft = b - 1
	fF = Fn3142(m, l)
	a = m.M
	b = m.StepsLeft
	if fF == a0 {
		I = al
		goto g
	}
	m.StepsLeft = b - 1
	fG = Fn3143(m, l)
	a = m.M
	b = m.StepsLeft
	if fG == 0 {
		I = al
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(z)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b4 = a1 + 1
	if b4 < 0 {
		goto bq
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a1 == fJ {
		goto br
	}
	b5 = b4
bs:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = b5
	fM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fN = 226
	*(*uint8)(unsafe.Add(a, uint32(fM+a1))) = uint8(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(x)+184))
	a2 = 1
	a3 = fO - a2
	*(*int32)(unsafe.Add(a, uint32(x)+184)) = a3
	fP = *(*int32)(unsafe.Add(a, uint32(x)+180))
	if uint32(a3) <= uint32(fP) {
		I = a2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x)+180)) = a3
	I = a2
g:
	m.G0 = l + 32
	goto bp
bq:
	fH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(fH)+74)) = uint8(fI)
	I = al
	goto g
br:
	m.StepsLeft = b - 1
	fK = Fn2959(m, x+12, 1)
	a = m.M
	b = m.StepsLeft
	if fK == 0 {
		I = al
		goto g
	}
	fL = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b5 = fL + 1
	goto bs
W:
	an = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fV = *(*int32)(unsafe.Add(a, uint32(an)+140))
	fW = *(*int32)(unsafe.Add(a, uint32(an)+144))
	*(*int32)(unsafe.Add(a, uint32(fV+fW<<2))) = b8
	fX = *(*int32)(unsafe.Add(a, uint32(an)+144))
	*(*int32)(unsafe.Add(a, uint32(an)+144)) = fX + 1
	goto X
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bJ, c, au, av, aw, ax, ay, az, aA, aB, aC, aD, o, aE, aF int32
	var aG, B, aH, aI, aJ, C, aK, bK, aL, aM, D, E, F, G, j, H int32
	var p, I, aN, aO, bL, J, K, q, aP, aQ, bM, bN, aR, aS, aT, aU int32
	var aV, k, e, bO, f, aW, aX, r, aY, L, N, aZ, a0, a1, a2, O int32
	var bP, P, s, Q, bQ, bR, bS, a3, a4, a5, a6, R, a7, a8, a9, ba int32
	var bb, bc, S, bd, T, bT, bU, bV, bW, bX, l, be, bf, U, bg, bh int32
	var bY, bi, bj, bk, bl, bZ, bm, g, V, bn, W, bo, X, bp, bq, br int32
	var b0, b1, b2, b3, b4, bs, bt, bu, bv, Y, Z, bw, bx, by, aa, ab int32
	var ac, ad, ae, b5, bz, bA, bB, b6, b7, b8, b9, bC, bD, ca, cb, t int32
	var cc, cd, ce, u, v, cf, cg, w, af, ag, ah, ch, ci, ai, cj, h int32
	var aj, ak, ck, bE, bF, cl, cm, cn, x, y, co, cp, z, al, am, an int32
	var cq, cr, ao, cs, i, ap, aq, ct, bG, cu, d int32
	var bH, bI, cv, ar, cw, cx, as, cy, A, cz, cA, n int64
	at = 0
	bJ = m.G0
	c = bJ - 48
	m.G0 = c
	switch l3 {
	case 0:
		d = 536871024
		goto a
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
	o = l3 << 1
	aE = l2 + o
	aF = o & 2147483644
	if aF != 0 {
		B = aF
		aH = o
		aI = aE
		goto f
	}
	D = at
	E = o
	F = aE
	G = 0
t:
	if uint32(E) <= uint32(G) {
		k = D
		e = F
		goto g
	}
	j = G
	H = D
	p = E
	I = F
u:
	aN = 1
	aO = j + aN
	if (p-j)&aN != 0 {
		goto v
	}
	J = j
	K = H
w:
	if aO == p {
		k = K
		e = I
		goto g
	}
	q = l2 + J
	aP = K
	aQ = p - J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aR = 5
	aS = -1640531527
	aT = (bM ^ base.I32_rotl((bN^base.I32_rotl(aP, aR))*aS, aR)) * aS
	aU = 2
	aV = aQ - aU
	if aV != 0 {
		q = q + aU
		aP = aT
		aQ = aV
		goto x
	}
	k = aT
	e = I
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25397004
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	if bO == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = -2
	aX = k * -1640531527
	if uint32(aX) <= 1 {
		goto y
	}
	r = aX & aW
z:
	bH = *(*int64)(unsafe.Add(a, _consts[11]))
	aY = base.I32_wrap_i64(bH) & 255
	L = int32(uint32(r) >> (uint(aY) % 32))
	N = *(*int32)(unsafe.Add(a, uint32(f+L<<2)))
	if N == 0 {
		goto c
	}
	aZ = 32 - aY
	a0 = int32(1) << (uint(aZ) % 32)
	if N&-2 != r {
		goto d
	}
	if f != 0 {
		goto A
	}
	a1 = 0
B:
	a2 = f + a1<<2 + L<<3
	O = *(*int32)(unsafe.Add(a, uint32(a2)))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bP != k {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto C
	}
	s = l2
	Q = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(s) {
		goto d
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR+Q))))
	if bQ != bS&65535 {
		goto d
	}
	a3 = Q + 1
	if P != a3 {
		s = s + 2
		Q = a3
		goto D
	}
	a4 = l2 + P<<1
E:
	if uint32(e) <= uint32(a4) {
		bi = N
		bj = a2
		goto h
	}
d:
	a5 = -1
	a6 = int32(int64(a5<<(uint(aZ)%32)) ^ int64(a5))
	R = a6 & (L + 1)
	a7 = f + R<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto c
	}
	a9 = 2
	ba = f
	bb = R
	bc = a7
	S = a9
	bd = a8
	T = f + a0<<(uint(a9)%32) + R<<3
	bI = bH
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == bd&-2 {
		goto G
	}
	l = ba
	ar = bI
H:
	if l != 0 {
		goto I
	}
	be = 0
J:
	bf = 2
	U = (bb + S) & a6
	bg = l + U<<(uint(bf)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 0 {
		ba = l
		bb = U
		bc = bg
		S = S + 1
		bd = bh
		T = l + be<<(uint(bf)%32) + U<<3
		bI = ar
		goto F
	}
c:
	bl = -2
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = bZ * -1640531527
	if uint32(bm) <= 1 {
		goto K
	}
	g = bm & bl
L:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto M
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	W = int32(uint32(g) >> (uint(bn) % 32))
	bo = 2
	X = V + W<<(uint(bo)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	bp = 32 - bn
	bq = V + int32(1)<<(uint(bp)%32)<<(uint(bo)%32) + W<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	if br == 0 {
		goto N
	}
	if g == br&-2 {
		goto O
	}
	bs = bp
P:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bt)
	bu = -1
	cx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bv = W
	Y = 1
	Z = X
	bw = bt
	as = cx
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = c + 8
	if bw != 0 {
		aa = bx
		A = as
		ab = 1
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(Z)))
	if by == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = by | 1
	aa = c + 40
	A = as
	ab = 0
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = (bv + Y) & int32(int64(bu<<(uint(bs)%32))^int64(bu))
	ae = ac + ad<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ac != 0 {
		goto S
	}
	bz = 0
T:
	bA = ac + bz<<2 + ad<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bB != 0 {
		goto U
	}
	bC = aa
V:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	cz = *(*int64)(unsafe.Add(a, uint32(bC)))
	n = cz
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	bD = base.I32_wrap_i64(n)
	if bD == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(n)>>32)))))
	if uint32(ca) < 2 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	d = cb
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
f:
	aJ = 0
	C = aJ
	aK = aJ
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2+C)))
	aL = (bK ^ base.I32_rotl(aK, int32(5))) * -1640531527
	aM = C + 4
	if uint32(aM) < uint32(B) {
		C = aM
		aK = aL
		goto W
	}
	D = aL
	E = aH
	F = aI
	G = (B-1)&-4 + 4
	goto t
b:
	aG = l3 << 1
	B = 4
	aH = aG
	aI = l2 + aG
	goto f
s:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if 1 < uint32((aA-49)&65535) {
		goto b
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	if 9 < uint32((aB-48)&65535) {
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if 9 < uint32((aC-48)&65535) {
		goto b
	}
	aD = aB*10 + aA*100 + aC
	if 5583 < uint32(aD&65535) {
		goto b
	}
	d = aD&65535 + 537062192
	goto a
r:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if 127 < uint32(aw) {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[12]))))
	if ax == 255 {
		goto b
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	if 127 < uint32(ay) {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[12]))))
	if az == 255 {
		goto b
	}
	d = ax<<6 + az | 537001984
	goto a
q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if !(256 <= uint32(au)) {
		d = au | 536936448
		goto a
	}
	av = 2
	j = 0
	H = at
	p = av
	I = l2 + av
	goto u
v:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l2+j))))
	J = aO
	K = (bL ^ base.I32_rotl(H, int32(5))) * -1640531527
	goto w
y:
	r = aW
	goto z
h:
	if uint32(bi) < 2 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk != 0 {
		d = bk
		goto a
	}
	goto c
A:
	a1 = a0
	goto B
C:
	a4 = l2
	goto E
X:
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	bi = bY
	bj = T
	goto h
G:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	m.StepsLeft = b - 1
	bW = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c+24, bT)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto X
	}
	cv = *(*int64)(unsafe.Add(a, _consts[11]))
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	l = bX
	ar = cv
	goto H
I:
	be = int32(1) << (uint(32-base.I32_wrap_i64(ar)&255) % 32)
	goto J
K:
	g = bl
	goto L
e:
	t = l2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(t) {
		goto Z
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(cc) < 256 {
		t = t + 2
		goto Y
	}
	if 1073741823 <= uint32(l3) {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = l3<<1 + 12
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if uint32(cf) < uint32(u) {
		goto ab
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = (0-af)&7 + af
	ah = ag + u
	ch = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if base.B2i32(uint32(ch) < uint32(ah))|base.B2i32(uint32(ah) < uint32(af)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ah
	if ag != 0 {
		h = ag
		goto l
	}
k:
	m.StepsLeft = b - 1
	ci = Fn2611(m, v, u)
	a = m.M
	b = m.StepsLeft
	ai = ci
ac:
	if ai != 0 {
		h = ai
		goto l
	}
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(cj)
	d = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
N:
	cw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	n = cw
	goto j
ad:
	cA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	n = cA
	goto j
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c+24, b0)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto ad
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bs = 32 - b4
	goto P
R:
	cy = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aa = bx
	A = cy
	ab = 1
	goto i
S:
	bz = int32(1) << (uint(32-b5) % 32)
	goto T
m:
	bv = ad
	Y = Y + 1
	Z = ae
	bw = ab
	as = A
	goto Q
U:
	if bB&-2 != g {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	b9 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c+24, b6)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto m
	}
	bC = c + 40
	goto V
Z:
	if 1073741823 <= uint32(l3) {
		goto ae
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = l3 + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(co) < uint32(x) {
		goto af
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = (0-al)&7 + al
	an = am + x
	cq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(cq) < uint32(an))|base.B2i32(uint32(an) < uint32(al)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = an
	if am != 0 {
		i = am
		goto o
	}
n:
	m.StepsLeft = b - 1
	cr = Fn2611(m, y, x)
	a = m.M
	b = m.StepsLeft
	ao = cr
ag:
	if ao != 0 {
		i = ao
		goto o
	}
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(cs)
	d = 0
	goto a
aa:
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(cd)
	d = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if uint32(l2) < uint32(e) {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	cl = Fn3172(m, l0, l1, c+8, h)
	a = m.M
	b = m.StepsLeft
	d = cl
	goto a
ab:
	m.StepsLeft = b - 1
	cg = Fn2612(m, v, u)
	a = m.M
	b = m.StepsLeft
	ai = cg
	goto ac
ah:
	aj = l2
	ak = h + 12
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(ck)
	bE = 2
	bF = aj + bE
	if uint32(bF) < uint32(e) {
		aj = bF
		ak = ak + bE
		goto aj
	}
	goto ai
ae:
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(cm)
	d = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if uint32(l2) < uint32(e) {
		goto ak
	}
p:
	m.StepsLeft = b - 1
	cu = Fn3172(m, l0, l1, c+8, i)
	a = m.M
	b = m.StepsLeft
	d = cu
	goto a
af:
	m.StepsLeft = b - 1
	cp = Fn2612(m, y, x)
	a = m.M
	b = m.StepsLeft
	ao = cp
	goto ag
ak:
	ap = l2
	aq = i + 12
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ct)
	bG = ap + 2
	if uint32(bG) < uint32(e) {
		ap = bG
		aq = aq + 1
		goto al
	}
	goto p
	goto p
}
func Fn3394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, cP, i, cQ, l, j, A, Z, aN, aO, z, aP, k, cR, cS, cT int32
	var aa, cU, cV, F, ab, aQ, ac, aR, cW, cX, cY, aS, aT, ad, G, aU int32
	var aV, cZ, c0, c1, aW, c2, aX, aY, c3, c4, aZ, a0, a1, ae, a2, B int32
	var c5, af, E, H, a3, c6, c7, I, c8, c9, a4, a5, da, r, ag, J int32
	var a6, db, a7, a8, K, dc, a9, ba, bb, bc, ah, ai, aj, ak, al, dd int32
	var am, L, de, an, ao, df, dg, dh, c, t, di, dj, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, u, v, ap, bm, aq, dk, dl, dm, dn, N, do int32
	var bn, dp, dq, dr, O, ds, dt, bo, bp, du, dv, bq, dw, dx, br, dy int32
	var dz, dA, dB, ar, dC, dD, bs, dE, dF, bt, bu, dG, dH, bv, dI, dJ int32
	var bw, dK, dL, dM, dN, as, dO, dP, bx, dQ, C, dR, by, dS, dT, bz int32
	var at, bA, bB, dU, bC, dV, bD, bE, bF, bG, bH, bI, bJ, bK, bL, w int32
	var s, bM, dW, bN, bO, dX, bP, bQ, dY, g, bR, bS, au, bT, bU, bV int32
	var bW, bX, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, P, bY, ee, ef, eg, o, d, h, bZ, b0, av, b1, b2, b3, b4 int32
	var b5, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var Q, b6, ew, ex, b7, b8, aw, ey, ax, ez, ay, eA, b9, eB, eC, eD int32
	var ca, eE, eF, eG, eH, cb, f, p, cc, eI, cd, az, eJ, eK, aA, eL int32
	var eM, eN, ce, cf, eO, aB, eP, eQ, eR, cg, R, eS, ch, aC, ci, aD int32
	var cj, aE, ck, eT, cl, cm, cn, co, q, eU, x, eV, eW, eX, eY, eZ int32
	var e0, e1, cp, e2, e3, e4, e5, e6, aF, e7, e8, cq, e9, fa, cr, e int32
	var fb, cs, ct, cu, aG, fc, cv, cw, cx, cy, fd, fe, S, ff, fg, cz int32
	var cA, fh, fi, cB, fj, fk, cC, aH, fl, fm, fn, fo, fp, cD, fq, aI int32
	var fr, fs, cE, cF, cG, ft, fu, fv, cH, fw, fx, fy, aJ, fz, fA, T int32
	var aK, cI, aL, cJ, fB, fC, fD, cK, cL, aM, U, cM, cN, fE, fF, cO int32
	var fG, fH, y, fI, V, fJ, fK, W, fL int32
	var X, Y, fM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cW, de, dC, dE, dO, dQ, eC, eD, eE, eF, eG, eH, eS, e2, e7, fn
	_, _ = fp, fB
	n = l1
	cP = m.G0
	i = cP - 16
	m.G0 = i
	if uint32(n) <= 44 {
		goto p
	}
	dr = m.G0
	O = dr - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	m.StepsLeft = b - 1
	ds = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = ds
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fK = m.G0
	W = fK - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(W))) = 134217727
	m.StepsLeft = b - 1
	fL = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = fL
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fI = m.G0
	V = fI - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	m.StepsLeft = b - 1
	fJ = Fn10873(m, 8584077, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = fJ
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
h:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bE != 0 {
		w = bE
		s = 0
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if bF != 0 {
		w = bF
		s = 32
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if bG != 0 {
		w = bG
		s = 64
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if bH != 0 {
		w = bH
		s = 96
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if bI != 0 {
		w = bI
		s = 128
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if bJ != 0 {
		w = bJ
		s = 160
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if bK != 0 {
		w = bK
		s = 192
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if bL == 0 {
		goto q
	}
	w = bL
	s = 224
b:
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bD - bM
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bN = dW - bM
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bN
	bO = c + 16192 + int32(uint32(s)>>3)
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = base.I32_ctz(w)
	*(*int32)(unsafe.Add(a, uint32(bO))) = dX & base.I32_rotl(int32(-2), bP)
	if bN == 0 {
		goto u
	}
v:
	eC = 20
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+20))))
	ca = 4096
	eE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+20)), base.Ui32(ca)))
	eF = 3492
	eG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3492))))
	eH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+3492)), base.Ui32(ca)))
	cb = 12
	f = c + bP<<(uint(cb)%32) + s<<(uint(cb)%32)
	p = f + 16384
	if l2 == 0 {
		goto d
	}
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+20))))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if cd == -1 {
		goto w
	}
	az = cd
x:
	if uint32(cc) < uint32(az) {
		goto d
	}
	eJ = 6
	eK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eK+172)))
	eL = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+968))
	if eM != 0 {
		goto d
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	ce = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(ce)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(cc) | base.I64_extend_i32_u(az)<<32
	if eN == cf {
		goto y
	}
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+2316)) = uint8(e4)
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if e5 != 99 {
		goto d
	}
z:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(eJ))
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	e7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aF)+1260)), base.Ui32(int32(2))))
	e8 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aF)+1276)), uint32(e8))
	m.StepsLeft = b - 1
	Fn7353(m, aF)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = uint8(n)
	cq = p & -1048576
	e9 = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+16)))
	if fa == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = 25952916
	aI = n
B:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[24]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = uint16(fr)
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[26]))))
	cE = 4096 - fs
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = uint16(cE)
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(cE+p))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	if cG == cF {
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = p
	fv = *(*int32)(unsafe.Add(a, uint32(z)))
	cH = fv
D:
	fw = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	*(*int32)(unsafe.Add(a, uint32(l0+n<<2)+184)) = p
	fx = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	if int32(1)<<(uint(fy)%32)&28 != 0 {
		goto E
	}
F:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	cM = U + p
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
	if uint32(U) < uint32(cN) {
		goto G
	}
	if U == 0 {
		goto H
	}
	cO = cN + p
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = uint16(fG)
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+2)))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = uint16(fH)
	y = cM
	goto a
i:
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dR == 1 {
		goto I
	}
J:
	bz = int32(uint32(C) >> 5)
	if 256 <= uint32(C) {
		goto r
	}
	at = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	bA = bz << 2
	bB = bA + (c + 16224)
	dU = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dU & base.I32_rotl(int32(-2), C)
	bC = c + bA
	dV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13]))) = int32(int64(dV) | int64(at<<(uint(C)%32)))
	bD = at
	goto h
K:
	C = -1
	goto i
L:
	dF = m.G1
	bt = 40
	*(*int32)(unsafe.Add(a, uint32(dF+bt))) = ao
	bu = 8530192
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG+bt)))
	m.StepsLeft = b - 1
	bv = Fn927(m, dH)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, _consts[29]))
	if dI < 0 {
		goto M
	}
	m.StepsLeft = b - 1
	dJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bw = dJ
N:
	dK = *(*int32)(unsafe.Add(a, _consts[30]))
	dL = *(*int32)(unsafe.Add(a, _consts[31]))
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if dM == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	dN = Fn1018(m, bu)
	a = m.M
	b = m.StepsLeft
	as = 25925896
	m.StepsLeft = b - 1
	dO = Fn985(m, bu, dN, 1, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, as)
	a = m.M
	b = m.StepsLeft
O:
	m.StepsLeft = b - 1
	dP = Fn1018(m, bv)
	a = m.M
	b = m.StepsLeft
	bx = 25925896
	m.StepsLeft = b - 1
	dQ = Fn985(m, bv, dP, 1, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = dL
	*(*int32)(unsafe.Add(a, _consts[30])) = dK
	if base.B2i32(bw == 0) == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dt = m.G1
	bo = 40
	*(*int32)(unsafe.Add(a, uint32(dt+bo))) = a1
	bp = 8530256
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du+bo)))
	m.StepsLeft = b - 1
	bq = Fn927(m, dv)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, _consts[29]))
	if dw < 0 {
		goto S
	}
	m.StepsLeft = b - 1
	dx = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	br = dx
T:
	dy = *(*int32)(unsafe.Add(a, _consts[30]))
	dz = *(*int32)(unsafe.Add(a, _consts[31]))
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if dA == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	dB = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	ar = 25925896
	m.StepsLeft = b - 1
	dC = Fn985(m, bp, dB, 1, ar)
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
U:
	m.StepsLeft = b - 1
	dD = Fn1018(m, bq)
	a = m.M
	b = m.StepsLeft
	bs = 25925896
	m.StepsLeft = b - 1
	dE = Fn985(m, bq, dD, 1, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = dz
	*(*int32)(unsafe.Add(a, _consts[30])) = dy
	if base.B2i32(br == 0) == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(cQ)))
	j = l + 832
	A = l + 5304
	Z = l0 + n<<2
	aN = Z + 544
	aO = Z + 4
	z = Z + 364
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if k == 0 {
		goto e
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if cR == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+n<<2)+184)) = k
	cS = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	if int32(1)<<(uint(cT)%32)&28 != 0 {
		goto Y
	}
Z:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aU = G + k
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if uint32(G) < uint32(aV) {
		goto aa
	}
	if G == 0 {
		y = 0
		goto a
	}
	bn = aV + k
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+2)))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(dq)
	y = aU
	goto a
e:
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	if c1 == 2 {
		goto ab
	}
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+960))
	if a0 == 0 {
		goto ad
	}
	c = a0
	t = aZ
ae:
	if l2 == 0 {
		goto j
	}
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3492))))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+3504))
	if uint32(di) < uint32(dj) {
		goto j
	}
	y = 0
	goto a
Y:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa&65535 != 0 {
		goto af
	}
ag:
	goto Z
af:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[26]))))
	F = aa
	ab = aa
ah:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = F & 65535
	ac = aQ + k
	aR = ac&-1048576 | int32(uint32(ac)>>6)&16380 - 192
	cW = 0
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	cY = int32(int64(cX) | int64(int32(1)<<(uint(int32(uint32(F)>>3))%32)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aR))), uint32(cY))
	if int32(uint32(ab)>>16) == aQ {
		goto ai
	}
	aT = ab
	ad = F + cV
aj:
	if ad&65535 != 0 {
		F = ad
		ab = aT
		goto ah
	}
	goto ag
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	aT = aS
	ad = aS
	goto aj
aa:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))))
	c0 = G + cZ
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c0)
	y = aU
	goto a
ak:
	if uint32(n) < 45 {
		goto al
	}
	dn = m.G0
	N = dn - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	m.StepsLeft = b - 1
	do = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = do
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	aW = Fn1044(m, A)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto am
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	m.StepsLeft = b - 1
	aY = Fn1046(m, A)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto an
	}
	c4 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aO))), uint32(c4))
	if aX != 0 {
		goto ak
	}
	goto ac
am:
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2+40))) = aW
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
an:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3+40))) = aY
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	m.StepsLeft = b - 1
	a1 = Fn1044(m, A)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto R
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(ae)
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(a2)
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+948))
	if c5 == ae {
		goto ao
	}
	E = *(*int32)(unsafe.Add(a, uint32(B)+944))
	H = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+944)) = H
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if a3 != 0 {
		goto ap
	}
aq:
	if H != 0 {
		goto ar
	}
as:
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+948))
	*(*int32)(unsafe.Add(a, uint32(B)+948)) = c7 - 1
	I = E
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c8)+960)) = I
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(c9)
	a4 = I
	a5 = 0
au:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if da != 0 {
		goto av
	}
aw:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if df == 1 {
		goto ax
	}
ay:
	if a5 != 0 {
		goto az
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a4
	t = dh
	goto ae
ao:
	m.StepsLeft = b - 1
	af = Fn3399(m, j, i)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		a4 = ae
		a5 = a2
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = B
	I = af
	goto at
ap:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = H
	goto aq
ar:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = c6
	goto as
av:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = 0
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = J & 128
	db = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = J & 15
	if a7 == ag {
		ai = ag
		aj = ag
		goto f
	}
	a8 = m.G1
	K = a8 + 52
	dc = *(*int32)(unsafe.Add(a, uint32(K)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dc != a9&1073741823 {
		an = 63
		goto g
	}
	if J&3 != 1 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ba == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ba - 1
	ao = 0
aA:
	if ao != 0 {
		goto L
	}
	goto aw
g:
	ao = an
	goto aA
f:
	ak = r + 4
aB:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	dd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ak))), base.Ui32(al), base.Ui32(ai)))
	if al != dd {
		goto aB
	}
	am = 0
	if base.B2i32(a7 == am)|base.B2i32(a6 == am) == am {
		goto aC
	}
aD:
	L = 0
	if base.B2i32(db == L)&base.B2i32(L <= al) != 0 {
		an = L
		goto g
	}
	de = base.AtomicNotify(m, ak, int32(0), int32(1))
	an = L
	goto g
k:
	if a6 != 0 {
		goto aE
	}
aF:
	bb = a9 << 1 & (J << 29) >> 31 & 2147483647
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ah
	if ah == a8+124 {
		ai = bb
		aj = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = bc
	ai = bb
	aj = K
	goto f
aE:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = r + 16
	goto aF
aC:
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = 0
	goto aD
ax:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3397(m, dg)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	y = 0
	goto a
j:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bd != 0 {
		bD = bd
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if be != 0 {
		u = be
		v = 0
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if bf != 0 {
		u = bf
		v = 32
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if bg != 0 {
		u = bg
		v = 64
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if bh != 0 {
		u = bh
		v = 96
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if bi != 0 {
		u = bi
		v = 128
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if bj != 0 {
		u = bj
		v = 160
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if bk != 0 {
		u = bk
		v = 192
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if bl == 0 {
		goto K
	}
	u = bl
	v = 224
c:
	C = v | base.I32_ctz(u)
	goto i
al:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap != 0 {
		goto aG
	}
aH:
	goto X
aG:
	bm = l0 + n<<2 + 364
	aq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if aq == 0 {
		goto aI
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = dk
aJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(bm))) = ap
	goto aJ
S:
	br = 0
	goto T
V:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto W
M:
	bw = 0
	goto N
P:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Q
I:
	by = *(*int32)(unsafe.Add(a, _consts[42]))
	dS = base.I32_rem_u_s(c+C<<12+16384, by)
	if dS != 0 {
		goto t
	}
	dT = base.I32_rem_u_s(int32(4096), by)
	if dT != 0 {
		goto s
	}
	goto J
u:
	m.StepsLeft = b - 1
	bQ = Fn1044(m, A)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		goto aK
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+992))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+968))
	au = *(*int32)(unsafe.Add(a, uint32(g)+964))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+976))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+972))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+988))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+984))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+980))
	if bR|(bS|au|(bT|bU)|(bV|(bW|bX))) != 0 {
		goto aL
	}
aM:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eg == 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	b9 = Fn1046(m, A)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto aP
	}
	goto v
aK:
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(dY+40))) = bQ
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = dZ | au
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+968))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = d0 | d1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+972))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = d2 | d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+976))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = d4 | d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+980))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = d6 | d7
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+984))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = d8 | d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+988))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = ea | eb
	ec = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+992))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = ec | ed
	P = g + 964
	X = 0
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(P))) = X
	bY = base.I32_popcnt(bR) + (base.I32_popcnt(bV) + (base.I32_popcnt(bW) + (base.I32_popcnt(bX) + (base.I32_popcnt(bT) + (base.I32_popcnt(bU) + (base.I32_popcnt(bS) + base.I32_popcnt(au)))))))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bY + ee
	ef = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ef + bY
	goto aM
aN:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = *(*int32)(unsafe.Add(a, uint32(o)+960))
	if d != 0 {
		goto aQ
	}
aR:
	goto aO
aQ:
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+992))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+968))
	av = *(*int32)(unsafe.Add(a, uint32(h)+964))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+976))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+972))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+988))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+984))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+980))
	if bZ|(b0|av|(b1|b2)|(b3|(b4|b5))) != 0 {
		goto aS
	}
aT:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(o)+960)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b8 != 252 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(j)+2936))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	if ax != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(j)+2936)) = d
	ez = *(*int32)(unsafe.Add(a, uint32(j)+2940))
	*(*int32)(unsafe.Add(a, uint32(j)+2940)) = ez + 1
l:
	goto aR
aS:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = eh | av
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+968))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = ei | ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	el = *(*int32)(unsafe.Add(a, uint32(h)+972))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = ek | el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	en = *(*int32)(unsafe.Add(a, uint32(h)+976))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = em | en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	ep = *(*int32)(unsafe.Add(a, uint32(h)+980))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))) = eo | ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+984))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))) = eq | er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	et = *(*int32)(unsafe.Add(a, uint32(h)+988))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = es | et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+992))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = eu | ev
	Q = h + 964
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(Q))) = Y
	b6 = base.I32_popcnt(bZ) + (base.I32_popcnt(b3) + (base.I32_popcnt(b4) + (base.I32_popcnt(b5) + (base.I32_popcnt(b1) + (base.I32_popcnt(b2) + (base.I32_popcnt(b0) + base.I32_popcnt(av)))))))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b6 + ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ex + b6
	goto aT
aX:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+944))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	if ay != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(o)+944)) = d
	eA = *(*int32)(unsafe.Add(a, uint32(o)+948))
	*(*int32)(unsafe.Add(a, uint32(o)+948)) = eA + 1
	goto l
aU:
	if b8 != 0 {
		goto aX
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+952))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	if aw != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(o)+952)) = d
	ey = *(*int32)(unsafe.Add(a, uint32(o)+956))
	*(*int32)(unsafe.Add(a, uint32(o)+956)) = ey + 1
	goto l
a0:
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = d
	goto a1
aV:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = d
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = d
	goto aZ
aP:
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(eB+40))) = b9
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	az = eI
	goto x
y:
	eO = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(eO)+68))
	if aB != aA {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+968))
	if eQ&-2 == 2 {
		goto m
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(eR)+3668)) = uint8(cg)
	R = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	eS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(R)+4020)), base.Ui32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(R)+944))
	if ch == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+940))
	ci = ch << 2
	aD = ci - 4
	cj = 28
	if aD&cj != cj {
		goto a2
	}
	co = aC
a3:
	if uint32(aD) < 28 {
		goto n
	}
	q = co
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(eU)+2316)) = uint8(x)
	eV = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*uint8)(unsafe.Add(a, uint32(eV)+2316)) = uint8(x)
	eW = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*uint8)(unsafe.Add(a, uint32(eW)+2316)) = uint8(x)
	eX = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*uint8)(unsafe.Add(a, uint32(eX)+2316)) = uint8(x)
	eY = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*uint8)(unsafe.Add(a, uint32(eY)+2316)) = uint8(x)
	eZ = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*uint8)(unsafe.Add(a, uint32(eZ)+2316)) = uint8(x)
	e0 = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*uint8)(unsafe.Add(a, uint32(e0)+2316)) = uint8(x)
	e1 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*uint8)(unsafe.Add(a, uint32(e1)+2316)) = uint8(x)
	cp = q + 32
	if cp != aC+ci {
		q = cp
		goto a4
	}
n:
	e2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+4020)), base.Ui32(int32(1))))
	e3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if e3 == 99 {
		goto z
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	aE = aC
	ck = 0 - (int32(uint32(aD)>>2)+1)&7
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aE)))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+2316)) = uint8(cl)
	cm = aE + 4
	cn = ck + cl
	if cn != 0 {
		aE = cm
		ck = cn
		goto a5
	}
	co = cm
	goto a3
A:
	cr = *(*int32)(unsafe.Add(a, uint32(l)+3720))
	if cr == 0 {
		goto a6
	}
	aH = cr
a7:
	fl = *(*int32)(unsafe.Add(a, uint32(l)+3716))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+aH<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l)+3720)) = aH - 1
	cD = fm
a8:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = cD
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	aI = fq
	goto B
a9:
	fn = 3748
	fo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3748))))
	fp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+3748)), base.Ui32(int32(16))))
	cD = fo
	goto a8
a6:
	e = l + 3716
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+24))))
	if fb != 0 {
		goto ba
	}
bb:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+3720))
	if cC == 0 {
		goto a9
	}
	aH = cC
	goto a7
bc:
	fk = m.G1
	*(*int32)(unsafe.Add(a, uint32(fk+40))) = cB
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	fj = m.G1
	*(*int32)(unsafe.Add(a, uint32(fj+40))) = ct
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cs = l + 5304
	m.StepsLeft = b - 1
	ct = Fn1044(m, cs)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		goto bd
	}
	cu = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(cu))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aG == cu {
		goto be
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(fe) < uint32(S+aG) {
		goto bf
	}
	cz = aG
bg:
	cA = S << 2
	if cA != 0 {
		goto bh
	}
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fi + S
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
o:
	m.StepsLeft = b - 1
	cB = Fn1046(m, cs)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto bc
	}
	goto bb
be:
	fM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fc
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = 4
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cx == cw {
		goto bk
	}
	cy = cx
bl:
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cv == 4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cv
	goto o
bk:
	cy = cw
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	goto o
bf:
	m.StepsLeft = b - 1
	ff = Fn1587(m, e, S)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto bj
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = fg
	goto bg
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, fh+cz<<2, fd, cA)
	goto bi
C:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = p
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	cH = p
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if aJ&65535 != 0 {
		goto bn
	}
bo:
	goto F
bn:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[26]))))
	T = aJ
	aK = aJ
bp:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = T & 65535
	aL = cI + p
	cJ = aL&-1048576 | int32(uint32(aL)>>6)&16380 - 192
	fB = 0
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)))))
	fD = int32(int64(fC) | int64(int32(1)<<(uint(int32(uint32(T)>>3))%32)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cJ))), uint32(fD))
	if int32(uint32(aK)>>16) == cI {
		goto bq
	}
	cL = aK
	aM = T + fA
br:
	if aM&65535 != 0 {
		T = aM
		aK = cL
		goto bp
	}
	goto bo
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	cL = cK
	aM = cK
	goto br
G:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))))
	fF = U + fE
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = uint16(fF)
	y = cM
	goto a
H:
	y = 0
	goto a
}
func Fn3436(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	var t uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dT, c, dU, p, a5, dV, dW, a6, dX, ai, a7, dY, dZ, aj, d0 int32
	var O, d1, a8, d2, d3, a9, ba, bb, ak, f, d4, d5, h, bc, al, P int32
	var bd, d6, be, bf, Q, d7, bg, bh, bi, bj, am, an, ao, bk, ap, d8 int32
	var aq, R, d9, ar, as, bl, l, ea, bm, i, bn, bo, bp, eb, bq, ec int32
	var ed, br, bs, bt, bu, bv, at, au, av, ee, ef, eg, aw, ax, eh, ei int32
	var bw, bx, by, bz, bA, ej, bB, bC, ek, bD, bE, el, em, bF, en, eo int32
	var bG, ep, eq, er, es, ay, et, eu, bH, ev, ew, bI, bJ, ex, ey, bK int32
	var ez, eA, bL, eB, eC, eD, eE, az, eF, eG, bM, eH, bN, n, eI, bO int32
	var j, bP, bQ, bR, eJ, bS, eK, eL, bT, bU, bV, bW, bX, aA, aB, aC int32
	var eM, eN, eO, aD, aE, eP, eQ, bY, bZ, b0, b1, b2, eR, b3, b4, aF int32
	var eS, eT, u, b5, v, b6, b7, b8, D, b9, ca, cb, eU, q, eV, eW int32
	var eX, k, cc, cd, ce, eY, cf, eZ, e0, cg, ch, ci, cj, ck, aG, aH int32
	var aI, e1, e2, e3, aJ, aK, e4, e5, cl, cm, cn, co, cp, e6, d, e7 int32
	var e8, cq, aL, e9, fa, E, aM, cr, cs, w, ct, cu, fb, fc, cv, cw int32
	var aN, S, cx, fd, fe, cy, aO, aP, ff, cz, fg, fh, fi, aQ, cA, cB int32
	var cC, cD, cE, cF, fj, cG, cH, cI, cJ, fk, fl, fm, aR, cK, cL, cM int32
	var cN, cO, cP, fn, cQ, cR, cS, x, g, aS, r, F, cT, cU, cV, cW int32
	var cX, G, cY, cZ, c0, aT, aU, fo, fp, fq, aV, y, T, U, V, c1 int32
	var W, fr, c2, X, Y, c3, c4, aW, c5, c6, c7, H, c8, c9, da, I int32
	var db, dc, dd, de, z, aX, s, J, df, dg, dh, di, dj, K, dk, dl int32
	var dm, aY, aZ, fs, ft, fu, a0, A, Z, aa, ab, dn, ac, fv, do, ad int32
	var ae, dp, dq, a1, dr, ds, dt, L, du, dv, dw, N, dx, dy, dz, dA int32
	var dB, dC, dD, fw, fx, dE, dF, dG, e, dH, a2, a3, fy, o, fz, fA int32
	var fB, fC, fD, fE, fF, fG, dI, fH, fI, fJ, dJ, fK, af, dK, fL, fM int32
	var fN int32
	var fO, dL, dM, dN, dO, fP, fQ, fR, B, dP, dQ, ag, dR, dS, ah int64
	var a4 float64
	_, _, _, _, _, _, _, _ = d3, d9, et, ev, eF, eH, fw, fM
	C = 0
	dT = m.G0
	c = dT - 400
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+360)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(C)
	dU = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 25397120
	m.StepsLeft = b - 1
	p = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = p
	if p == C {
		goto v
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(p)+63)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 34359738432
	a7 = 8573332
	if base.B2i32(uint32(p - -64) <= uint32(a7))|base.B2i32(uint32(a7) < uint32(p)) == ai {
		goto w
	}
	dL = 4207325689103676738
x:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(p))) = dL
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = c + 296
	d0 = m.G0
	O = d0 - 16
	m.G0 = O
	d1 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	a8 = Fn918(m, d1, 1, O+8)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	dM = *(*int64)(unsafe.Add(a, uint32(O)+8))
	dN = 1000000000
	dO = base.I64_div_u_s(dM, dN)
	*(*int64)(unsafe.Add(a, uint32(aj))) = dO
	fP = dM - dO*dN
	*(*uint32)(unsafe.Add(a, uint32(aj)+8)) = uint32(fP)
z:
	m.G0 = O + 16
	fQ = int64(*(*int32)(unsafe.Add(a, uint32(c)+304)))
	fR = *(*int64)(unsafe.Add(a, uint32(c)+296))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = B
	d3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a9 != 0 {
		goto A
	}
	dC = C
B:
	if l2 != 0 {
		goto C
	}
	dD = 8572109
D:
	fw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 42
	fx = *(*int32)(unsafe.Add(a, uint32(c)+304))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+300))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+296))
	dG = c + 348
	m.StepsLeft = b - 1
	Fn5445(m, dG, 8403416, c+288)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = dZ
	m.StepsLeft = b - 1
	Fn5445(m, dG, 8467525, c+272)
	a = m.M
	b = m.StepsLeft
	dP = 9223372036854775807
	dQ = fR*1000000000 + fQ
	ag = dQ - l1
	if uint64(dP) <= uint64(ag) {
		goto E
	}
	dR = ag
F:
	if 0 < ag {
		goto G
	}
	dS = ag
H:
	if uint64(l1) < uint64(dQ) {
		goto I
	}
	ah = dS
J:
	if ah == 9223372036854775807 {
		a4 = math.Float64frombits(uint64(0x7ff0000000000000))
		goto r
	}
	if ah == int64(-9223372036854775807-1) {
		a4 = math.Float64frombits(uint64(0xfff0000000000000))
		goto r
	}
	a4 = base.F64_div(base.F64_convert_i64_s(ah), float64(1e+09))
r:
	*(*float64)(unsafe.Add(a, uint32(c)+256)) = a4
	e = c + 348
	m.StepsLeft = b - 1
	Fn5445(m, e, 8498568, c+256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = dD
	m.StepsLeft = b - 1
	Fn5445(m, e, 8451525, c+240)
	a = m.M
	b = m.StepsLeft
	dH = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dH
	m.StepsLeft = b - 1
	Fn5445(m, e, 8451520, c+224)
	a = m.M
	b = m.StepsLeft
	a2 = 10
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = int32(uint32(fx+(dE+dF)) >> (uint(a2) % 32))
	a3 = 8403410
	m.StepsLeft = b - 1
	Fn5445(m, e, a3, c+208)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = int32(uint32(dF) >> (uint(a2) % 32))
	m.StepsLeft = b - 1
	Fn5445(m, e, a3, c+192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = int32(uint32(dE) >> (uint(a2) % 32))
	m.StepsLeft = b - 1
	Fn5445(m, e, a3, c+176)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dC
	m.StepsLeft = b - 1
	Fn5445(m, e, 8403428, c+160)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dH
	m.StepsLeft = b - 1
	Fn5445(m, e, 8451468, c+144)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(c)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fy
	o = 8403422
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c+128)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fz
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c+112)
	a = m.M
	b = m.StepsLeft
	fA = *(*int32)(unsafe.Add(a, uint32(c)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fA
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c+96)
	a = m.M
	b = m.StepsLeft
	fB = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fB
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c+80)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(c)+324))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fC
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c - -64)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fD
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c+48)
	a = m.M
	b = m.StepsLeft
	fE = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fE
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c+32)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fF
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c+16)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c))) = fG
	m.StepsLeft = b - 1
	Fn5445(m, e, o, c)
	a = m.M
	b = m.StepsLeft
	dI = 1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+348))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.StepsLeft = b - 1
	m.T0[fI].(func(*base.Module, int32, int32, int32))(m, e, 8637599, dI)
	a = m.M
	b = m.StepsLeft
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	if fJ == dI {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+364))
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = dK
	if af == dK {
		goto e
	}
	m.StepsLeft = b - 1
	fL = Fn1018(m, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fM = Fn985(m, af, 1, fL, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 25455760
	fN = *(*int32)(unsafe.Add(a, uint32(c)+364))
	m.StepsLeft = b - 1
	Fn1062(m, fN)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 400
	m.StepsLeft = b
	return
v:
	a5 = c + 348
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if dV == 0 {
		goto L
	}
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if a6 == 0 {
		goto e
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+360)))
	if dX&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, a6)
	a = m.M
	b = m.StepsLeft
	goto e
L:
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(a5)+4)) = uint8(dW)
	goto M
w:
	fO = *(*int64)(unsafe.Add(a, _consts[45]))
	dL = fO
	goto x
y:
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d2+40))) = a8
	goto z
A:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bb = a9 << 2
	ak = ba
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1288)))
	if d4 != 2 {
		goto O
	}
P:
	h = *(*int32)(unsafe.Add(a, uint32(f)+1004))
	m.StepsLeft = b - 1
	bc = Fn1044(m, h+6328)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn3413(m, f+996)
	a = m.M
	b = m.StepsLeft
	al = 0
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	bd = P & 128
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	be = P & 15
	if be == al {
		an = al
		ao = al
		goto i
	}
	bf = m.G1
	Q = bf + 52
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	if d7 != bg&1073741823 {
		ar = 63
		goto j
	}
	if P&3 != 1 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if bh == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = bh - 1
	as = 0
R:
	if as != 0 {
		goto S
	}
T:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+1012))
	if bl == 0 {
		goto k
	}
	l = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+316))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = ea + bm
	i = c + 296
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bo + 1044480
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bp + 4096
	eb = 192
	bq = l + eb
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+192))))
	if ec&bm == bn {
		goto V
	}
	bv = bn
W:
	at = bv
	au = bo + 1043952
	av = bp + 4624
X:
	t++
	if t&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(at<<14+l)+512)))
	if ee == 1 {
		goto Y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eg + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	aw = at + 1
	if aw == 64 {
		goto f
	}
	ax = int32(uint32(aw) >> 5)
	eh = 0
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq+ax<<2)))))
	bw = ei & (int32(-1) << (uint(aw) % 32))
	if bw == eh {
		goto aa
	}
	by = bw
	bz = ax
ab:
	bA = 528
	at = base.I32_ctz(by) | bz<<5
	au = au - bA
	av = av + bA
	goto X
ac:
	dC = int32(uint32(bb-4)>>2) + 1
	goto B
k:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+1016))
	if bN == 0 {
		goto l
	}
	n = bN
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+320))
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = eI + bO
	j = c + 296
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ + 1044480
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bR + 4096
	eJ = 192
	bS = n + eJ
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+192))))
	if eK&bO == bP {
		goto ae
	}
	bX = bP
af:
	aA = bX
	aB = bQ + 1043952
	aC = bR + 4624
ag:
	t++
	if t&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aA<<14+n)+512)))
	if eM == 1 {
		goto ah
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = eO + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	aD = aA + 1
	if aD == 64 {
		goto g
	}
	aE = int32(uint32(aD) >> 5)
	eP = 0
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS+aE<<2)))))
	bY = eQ & (int32(-1) << (uint(aD) % 32))
	if bY == eP {
		goto aj
	}
	b0 = bY
	b1 = aE
ak:
	b2 = 528
	aA = base.I32_ctz(b0) | b1<<5
	aB = aB - b2
	aC = aC + b2
	goto ag
S:
	ew = m.G1
	bI = 40
	*(*int32)(unsafe.Add(a, uint32(ew+bI))) = as
	bJ = 8530192
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex+bI)))
	m.StepsLeft = b - 1
	bK = Fn927(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[29]))
	if ez < 0 {
		goto al
	}
	m.StepsLeft = b - 1
	eA = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bL = eA
am:
	eB = *(*int32)(unsafe.Add(a, _consts[30]))
	eC = *(*int32)(unsafe.Add(a, _consts[31]))
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if eD == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	eE = Fn1018(m, bJ)
	a = m.M
	b = m.StepsLeft
	az = 25925896
	m.StepsLeft = b - 1
	eF = Fn985(m, bJ, eE, 1, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, az)
	a = m.M
	b = m.StepsLeft
an:
	m.StepsLeft = b - 1
	eG = Fn1018(m, bK)
	a = m.M
	b = m.StepsLeft
	bM = 25925896
	m.StepsLeft = b - 1
	eH = Fn985(m, bK, eG, 1, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = eC
	*(*int32)(unsafe.Add(a, _consts[30])) = eB
	if base.B2i32(bL == 0) == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ek = m.G1
	bD = 40
	*(*int32)(unsafe.Add(a, uint32(ek+bD))) = bc
	bE = 8530256
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el+bD)))
	m.StepsLeft = b - 1
	bF = Fn927(m, em)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, _consts[29]))
	if en < 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	eo = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bG = eo
ar:
	ep = *(*int32)(unsafe.Add(a, _consts[30]))
	eq = *(*int32)(unsafe.Add(a, _consts[31]))
	er = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if er == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	es = Fn1018(m, bE)
	a = m.M
	b = m.StepsLeft
	ay = 25925896
	m.StepsLeft = b - 1
	et = Fn985(m, bE, es, 1, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ay)
	a = m.M
	b = m.StepsLeft
as:
	m.StepsLeft = b - 1
	eu = Fn1018(m, bF)
	a = m.M
	b = m.StepsLeft
	bH = 25925896
	m.StepsLeft = b - 1
	ev = Fn985(m, bF, eu, 1, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = eq
	*(*int32)(unsafe.Add(a, _consts[30])) = ep
	if base.B2i32(bG == 0) == 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
O:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1289)))
	if d5 != 2 {
		goto T
	}
	goto P
j:
	as = ar
	goto R
i:
	bk = h + 6332
av:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	d8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bk))), base.Ui32(ap), base.Ui32(an)))
	if ap != d8 {
		goto av
	}
	aq = 0
	if base.B2i32(be == aq)|base.B2i32(bd == aq) == aq {
		goto aw
	}
ax:
	R = 0
	if base.B2i32(d6 == R)&base.B2i32(R <= ap) != 0 {
		ar = R
		goto j
	}
	d9 = base.AtomicNotify(m, bk, int32(0), int32(1))
	ar = R
	goto j
s:
	if bd != 0 {
		goto ay
	}
az:
	bi = bg << 1 & (P << 29) >> 31 & 2147483647
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(bj))) = am
	if am == bf+124 {
		an = bi
		ao = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(am-4))) = bj
	an = bi
	ao = Q
	goto i
ay:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = h + 6344
	goto az
aw:
	*(*int32)(unsafe.Add(a, uint32(ao)+80)) = 0
	goto ax
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bB&1 != 0 {
		goto k
	}
	bC = bB & -2
	if bC != 0 {
		l = bC
		goto U
	}
	goto k
f:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l)+272)))
	if ej != 0 {
		goto aB
	}
aC:
	goto aA
V:
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)))))
	br = ed & -2
	if br != 0 {
		goto aD
	}
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+196))))
	if bs == 0 {
		goto f
	}
	bt = bs
	bu = 32
aE:
	bv = bu | base.I32_ctz(bt)
	goto W
aD:
	bt = br
	bu = 0
	goto aE
Y:
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ef + 1
	goto Z
aa:
	if ax == 1 {
		goto f
	}
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+196))))
	if bx == 0 {
		goto f
	}
	by = bx
	bz = 1
	goto ab
aB:
	m.StepsLeft = b - 1
	Fn3438(m, l+200, i)
	a = m.M
	b = m.StepsLeft
	goto aC
aq:
	bG = 0
	goto ar
at:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto au
al:
	bL = 0
	goto am
ao:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ap
l:
	aF = f + 1180
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = aF
	eS = *(*int32)(unsafe.Add(a, uint32(f)+1256))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+1252))
	u = eS | eT
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = 1
	if u != 0 {
		goto aF
	}
	b5 = -1
aG:
	if u&1 != 0 {
		goto aH
	}
	v = b5
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = v
	if 17 < uint32(v) {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aF+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = b6
	if b6 == 0 {
		goto aJ
	}
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+392))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+157)))
	if eV == 1 {
		goto aK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = eX + 1
aL:
	k = c + 296
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cd + 1044480
	ce = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ce + 4096
	eY = 192
	cf = q + eY
	eZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+192))))
	if eZ&1 == cc {
		goto aM
	}
	ck = cc
aN:
	aG = ck
	aH = cd + 1043952
	aI = ce + 4624
aO:
	t++
	if t&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG<<14+q)+512)))
	if e1 == 1 {
		goto aP
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aJ = aG + 1
	if aJ == 64 {
		goto h
	}
	aK = int32(uint32(aJ) >> 5)
	e4 = 0
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf+aK<<2)))))
	cl = e5 & (int32(-1) << (uint(aJ) % 32))
	if cl == e4 {
		goto aR
	}
	cn = cl
	co = aK
aS:
	cp = 528
	aG = base.I32_ctz(cn) | co<<5
	aH = aH - cp
	aI = aI + cp
	goto aO
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if b3&1 != 0 {
		goto l
	}
	b4 = b3 & -2
	if b4 != 0 {
		n = b4
		goto ad
	}
	goto l
g:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+272)))
	if eR != 0 {
		goto aU
	}
aV:
	goto aT
ae:
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS)))))
	bT = eL & -2
	if bT != 0 {
		goto aW
	}
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+196))))
	if bU == 0 {
		goto g
	}
	bV = bU
	bW = 32
aX:
	bX = bW | base.I32_ctz(bV)
	goto af
aW:
	bV = bT
	bW = 0
	goto aX
ah:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eN + 1
	goto ai
aj:
	if aE == 1 {
		goto g
	}
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+196))))
	if bZ == 0 {
		goto g
	}
	b0 = bZ
	b1 = 1
	goto ak
aU:
	m.StepsLeft = b - 1
	Fn3438(m, n+200, j)
	a = m.M
	b = m.StepsLeft
	goto aV
aF:
	b5 = base.I32_ctz(u)
	goto aG
aH:
	v = 0
	goto aI
c:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+1264))
	if cz != 0 {
		goto aY
	}
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+1268))
	if cJ != 0 {
		goto a0
	}
a1:
	x = f + 1020
	g = c + 296
	aS = 0
	r = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if r&1 == aS {
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if cU != 0 {
		aT = aS
		aU = cU
		goto m
	}
	cV = aS
a3:
	cW = int32(-2) << (uint(cV) % 32) & r
	if cW == 0 {
		goto a
	}
	cX = base.I32_ctz(cW)
	if 16 < uint32(cX) {
		goto a
	}
	G = cX
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(x+G<<2)))
	if cY != 0 {
		aT = G
		aU = cY
		goto m
	}
	if G == 16 {
		goto a
	}
	cZ = int32(-2) << (uint(G) % 32) & r
	if cZ == 0 {
		goto a
	}
	c0 = base.I32_ctz(cZ)
	if uint32(c0) <= 16 {
		G = c0
		goto a4
	}
a:
	z = f + 1092
	aX = 0
	s = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if s&1 == aX {
		goto a5
	}
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if dg != 0 {
		aY = aX
		aZ = dg
		goto n
	}
	dh = aX
a6:
	di = int32(-2) << (uint(dh) % 32) & s
	if di == 0 {
		goto b
	}
	dj = base.I32_ctz(di)
	if 16 < uint32(dj) {
		goto b
	}
	K = dj
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(z+K<<2)))
	if dk != 0 {
		aY = K
		aZ = dk
		goto n
	}
	if K == 16 {
		goto b
	}
	dl = int32(-2) << (uint(K) % 32) & s
	if dl == 0 {
		goto b
	}
	dm = base.I32_ctz(dl)
	if uint32(dm) <= 16 {
		K = dm
		goto a7
	}
b:
	dB = ak + 4
	if dB != ba+bb {
		ak = dB
		goto N
	}
	goto ac
aJ:
	if v == 17 {
		goto c
	}
	b7 = int32(-2) << (uint(v) % 32) & u
	if b7 == 0 {
		goto c
	}
	b8 = base.I32_ctz(b7)
	if 17 < uint32(b8) {
		goto c
	}
	D = b8
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aF+D<<2)))
	if b9 != 0 {
		eU = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+396)) = uint8(eU)
		*(*int32)(unsafe.Add(a, uint32(c)+392)) = b9
		*(*int32)(unsafe.Add(a, uint32(c)+384)) = D
		goto t
	}
	if D == 17 {
		goto c
	}
	ca = int32(-2) << (uint(D) % 32) & u
	if ca == 0 {
		goto c
	}
	cb = base.I32_ctz(ca)
	if uint32(cb) <= 17 {
		D = cb
		goto a8
	}
	goto c
aK:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+324))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = eW + 1
	goto aL
a9:
	d = c + 380
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if e7 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+272)))
	if e6 != 0 {
		goto bb
	}
bc:
	goto a9
aM:
	e0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)))))
	cg = e0 & -2
	if cg != 0 {
		goto bd
	}
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+196))))
	if ch == 0 {
		goto h
	}
	ci = ch
	cj = 32
be:
	ck = cj | base.I32_ctz(ci)
	goto aN
bd:
	ci = cg
	cj = 0
	goto be
aP:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e2 + 1
	goto aQ
aR:
	if aK == 1 {
		goto h
	}
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+196))))
	if cm == 0 {
		goto h
	}
	cn = cm
	co = 1
	goto aS
bb:
	m.StepsLeft = b - 1
	Fn3438(m, q+200, k)
	a = m.M
	b = m.StepsLeft
	goto bc
bf:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+396)))
	if ff != 0 {
		goto t
	}
	goto c
d:
	goto bf
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	goto d
u:
	aP = -1
	goto o
ba:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	if cq&1 != 0 {
		goto bg
	}
	aL = cq & -2
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	if aL != 0 {
		goto d
	}
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = fa + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	if E == 18 {
		goto d
	}
	if uint32(E) < 32 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(E)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	aL = 0
	goto bh
bi:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = -1
	cs = aM & (cr << (uint(E) % 32))
	if cs != 0 {
		goto bj
	}
	w = cr
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	if 17 < uint32(w) {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+w<<2)))
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu
	if cu != 0 {
		goto d
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fc)
	cv = 18
	if w == 17 {
		aP = cv
		goto o
	}
	cw = int32(-2) << (uint(w) % 32) & aM
	if cw == 0 {
		goto u
	}
	aN = base.I32_ctz(cw)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	if 17 < uint32(aN) {
		goto d
	}
	S = aN
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ct+S<<2)))
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cx
	if cx != 0 {
		goto d
	}
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fe)
	if S == 17 {
		aP = cv
		goto o
	}
	cy = int32(-2) << (uint(S) % 32) & aM
	if cy == 0 {
		goto u
	}
	aO = base.I32_ctz(cy)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aO
	if uint32(aO) <= 17 {
		S = aO
		goto bl
	}
	goto d
bj:
	w = base.I32_ctz(cs)
	goto bk
aY:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+304))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+336))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+296))
	aQ = cz
	cA = fg
	cB = fh
	cC = fi
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = cA + 24
	cE = 1
	cF = cB + cE
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	cG = fj + cC
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cH&cE != 0 {
		goto bn
	}
	cI = cH & -2
	if cI != 0 {
		aQ = cI
		cA = cD
		cB = cF
		cC = cG
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cF
	goto aZ
a0:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+304))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+340))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+296))
	aR = cJ
	cK = fk
	cL = fl
	cM = fm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cK + 24
	cO = 1
	cP = cL + cO
	fn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cQ = fn + cM
	cR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cR&cO != 0 {
		goto bp
	}
	cS = cR & -2
	if cS != 0 {
		aR = cS
		cK = cN
		cL = cP
		cM = cQ
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = cP
	goto a1
bq:
	de = 1
	m.StepsLeft = b - 1
	Fn10874(m, de, de)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aV = aT
	y = aU
	T = fo
	U = fp
	V = fq
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 1
	W = V + c1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = W
	fr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c2 = y - fr + 16
	X = T + c2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	Y = U - c2
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c3&c1 == 0 {
		goto br
	}
bs:
	aW = aV + 1
	if aW == 17 {
		goto a
	}
	if 32 <= uint32(aW) {
		goto bq
	}
	c5 = -1
	c6 = c5 << (uint(aW) % 32) & r
	c7 = base.I32_ctz(c6)
	if c6 != 0 {
		goto bt
	}
	H = c5
bu:
	if 16 < uint32(H) {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x+H<<2)))
	if c8 != 0 {
		aV = c7
		y = c8
		T = X
		U = Y
		V = W
		goto p
	}
	if H == 16 {
		goto a
	}
	c9 = int32(-2) << (uint(H) % 32) & r
	if c9 == 0 {
		goto a
	}
	da = base.I32_ctz(c9)
	if 16 < uint32(da) {
		goto a
	}
	I = da
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(x+I<<2)))
	if db != 0 {
		aV = I
		y = db
		T = X
		U = Y
		V = W
		goto p
	}
	if I == 16 {
		goto a
	}
	dc = int32(-2) << (uint(I) % 32) & r
	if dc == 0 {
		goto a
	}
	dd = base.I32_ctz(dc)
	if uint32(dd) <= 16 {
		I = dd
		goto bv
	}
	goto a
a2:
	if r == 0 {
		goto a
	}
	F = base.I32_ctz(r)
	if 16 < uint32(F) {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x+F<<2)))
	if cT != 0 {
		aT = F
		aU = cT
		goto m
	}
	if F == 16 {
		goto a
	}
	cV = F
	goto a3
br:
	c4 = c3 & -2
	if c4 != 0 {
		y = c4
		T = X
		U = Y
		V = W
		goto p
	}
	goto bs
bt:
	H = c7
	goto bu
bw:
	dA = 1
	m.StepsLeft = b - 1
	Fn10874(m, dA, dA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	fu = *(*int32)(unsafe.Add(a, uint32(g)+36))
	a0 = aY
	A = aZ
	Z = fs
	aa = ft
	ab = fu
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 1
	ac = ab + dn
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ac
	fv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	do = A - fv + 16
	ad = Z + do
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad
	ae = aa - do
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if dp&dn == 0 {
		goto bx
	}
by:
	a1 = a0 + 1
	if a1 == 17 {
		goto b
	}
	if 32 <= uint32(a1) {
		goto bw
	}
	dr = -1
	ds = dr << (uint(a1) % 32) & s
	dt = base.I32_ctz(ds)
	if ds != 0 {
		goto bz
	}
	L = dr
bA:
	if 16 < uint32(L) {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(z+L<<2)))
	if du != 0 {
		a0 = dt
		A = du
		Z = ad
		aa = ae
		ab = ac
		goto q
	}
	if L == 16 {
		goto b
	}
	dv = int32(-2) << (uint(L) % 32) & s
	if dv == 0 {
		goto b
	}
	dw = base.I32_ctz(dv)
	if 16 < uint32(dw) {
		goto b
	}
	N = dw
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(z+N<<2)))
	if dx != 0 {
		a0 = N
		A = dx
		Z = ad
		aa = ae
		ab = ac
		goto q
	}
	if N == 16 {
		goto b
	}
	dy = int32(-2) << (uint(N) % 32) & s
	if dy == 0 {
		goto b
	}
	dz = base.I32_ctz(dy)
	if uint32(dz) <= 16 {
		N = dz
		goto bB
	}
	goto b
a5:
	if s == 0 {
		goto b
	}
	J = base.I32_ctz(s)
	if 16 < uint32(J) {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(z+J<<2)))
	if df != 0 {
		aY = J
		aZ = df
		goto n
	}
	if J == 16 {
		goto b
	}
	dh = J
	goto a6
bx:
	dq = dp & -2
	if dq != 0 {
		A = dq
		Z = ad
		aa = ae
		ab = ac
		goto q
	}
	goto by
bz:
	L = dt
	goto bA
C:
	dD = 8572131
	goto D
E:
	dR = dP
	goto F
G:
	dS = int64(-9223372036854775807 - 1)
	goto H
I:
	ah = dR
	goto J
K:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if dJ == 0 {
		goto e
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+360)))
	if fK&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn4262(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var cK, j, cL, aX, an, cM, u, N, O, cN, cO, cP, aY, aZ, a0, a1 int32
	var D, cQ, cR, a2, a3, P, Q, cS, a4, R, cT, cU, S, ao, ap, aq int32
	var cV, cW, ar, k, a5, as, z, l, cX, a6, at, cY, cZ, c0, a7, au int32
	var T, a8, U, a9, V, W, X, v, c1, c2, ba, bb, av, aw, bc, ax int32
	var bd, c3, c4, be, Y, bf, Z, bg, ay, az, c5, c6, c7, c8, bh, aA int32
	var c9, w, aa, ab, da, db, dc, bi, bj, bk, bl, E, dd, de, bm, bn int32
	var ac, ad, df, bo, dg, bp, bq, br, bs, e, dh, ae, di, dj, dk, dl int32
	var F, af, dm, dn, bt, do, bu, bv, bw, bx, dp, by, ag, bz, ah, bA int32
	var aB, aC, dq, dr, aD, ds, dt, du, bB, bC, bD, b, g, bE, ai, aE int32
	var n, aF, bF, bG, bH, bI, bJ, bK, bL, aG, bM, aH, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, G, p, aI, bV, x, H, bW, bX, bY, aJ, bZ, q int32
	var aK, b0, aL, b1, b2, b3, b4, b5, aM, dv, a, h, i, I, aN, b6 int32
	var b7, b8, J, aj, b9, aO, aP, ca, cb, cc, cd, ce, cf, aQ, cg, aR int32
	var ch, ci, cj, ck, y, r, K, s, ak, A, cl, o, cm, al, cn, co int32
	var f, B, cp, cq, cr, cs, aS, ct, cu, cv, cw, aT, cx, am, cy, aU int32
	var cz, cA, cB, cC, cD, aV, C, dw, cE, dx, dy, cF, dz, dA, cG, cH int32
	var cI, cJ, L, dB, t, aW, dC int32
	cK = m.G0
	j = cK - 16
	m.G0 = j
	cL = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+64)))
	if cL != 1 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if 65535 < uint32(aX) {
		goto z
	}
	an = -1
A:
	cM = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	u = an + cM
	N = u - 1
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = N
	O = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if N < O {
		goto B
	}
	cS = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cS)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = O + 1
g:
	a4 = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(c, uint32(a4)))
	cT = *(*int32)(unsafe.Add(c, uint32(R)+32))
	if uint32(cT) <= 15 {
		goto C
	}
	S = *(*int32)(unsafe.Add(c, uint32(R)+4))
	if S == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(c, uint32(S)+4))
	ap = (0-ao)&7 + ao
	aq = ap + 16
	cV = *(*int32)(unsafe.Add(c, uint32(S)+8))
	if base.B2i32(uint32(cV) < uint32(aq))|base.B2i32(uint32(aq) < uint32(ao)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(c, uint32(S)+4)) = aq
	if ap != 0 {
		k = ap
		goto D
	}
o:
	m.StepsLeft = d - 1
	cW = Fn2611(m, R, 16)
	c = m.M
	d = m.StepsLeft
	ar = cW
E:
	if ar == 0 {
		goto F
	}
	k = ar
D:
	*(*int32)(unsafe.Add(c, uint32(k)+12)) = a4
	*(*int32)(unsafe.Add(c, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(k))) = 0
	a5 = 1
	*(*uint8)(unsafe.Add(c, uint32(l0)+41)) = uint8(a5)
	as = a5
G:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if z < l {
		goto H
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	bB = l + 1
I:
	bC = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(bC)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = bB
	bD = 2097152
	if as&1 == bC {
		a = bD
		goto p
	}
	b = bD
J:
	if base.B2i32(uint32(b-69891) < 36)|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69749)|base.B2i32(uint32(b-69763) < 45))|(base.B2i32(uint32(b-69745) < 2)|base.B2i32(uint32(b-69635) < 53)|(base.B2i32(uint32(b-69600) < 23)|base.B2i32(uint32(b-69552) < 21)))|(base.B2i32(uint32(b-69488) < 18)|base.B2i32(uint32(b-69424) < 22)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69376) < 29))|base.B2i32(uint32(b-69314) < 6)) != 0 {
		goto a
	}
	g = b & -2
	bE = 28
	if base.B2i32(g == 69296)|base.B2i32(uint32(b-69248) < 42)|(base.B2i32(uint32(b-68975) < 23)|base.B2i32(uint32(b-68938) < uint32(bE)))|(base.B2i32(uint32(b-68864) < 36)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < 18)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < 22)|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < uint32(bE)))) != 0 {
		goto a
	}
	ai = b & -8
	aE = 29
	if base.B2i32(ai == 68288)|base.B2i32(uint32(b-68224) < uint32(aE))|(base.B2i32(uint32(b-68192) < uint32(aE))|base.B2i32(uint32(b-68121) < uint32(aE)))|base.B2i32(uint32(b-68117) < 3) != 0 {
		goto a
	}
	n = b & -4
	aF = 26
	bF = 22
	bG = 19
	bH = 23
	bI = 2
	bJ = 6
	bK = 52
	bL = 7
	aG = 15
	bM = 11
	aH = 36
	bN = 30
	if base.B2i32(n == 68112)|base.B2i32(b == 68096)|(base.B2i32(g == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(aF))|base.B2i32(uint32(b-67872) < uint32(aF))|(base.B2i32(g == 67828)|base.B2i32(uint32(b-67840) < uint32(bF))))|(base.B2i32(uint32(b-67808) < uint32(bG))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(bH))|base.B2i32(uint32(b-67647) < uint32(bH)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(bI))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44))))|(base.B2i32(uint32(b-67584) < uint32(bJ))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(bJ)))|(base.B2i32(ai == 67424)|base.B2i32(uint32(b-67392) < uint32(bF))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(bK))))|(base.B2i32(uint32(b-67003) < uint32(bI))|base.B2i32(uint32(b-66995) < uint32(bL))|(base.B2i32(uint32(b-66979) < uint32(aG))|base.B2i32(uint32(b-66967) < uint32(bM)))|(base.B2i32(g == 66964)|base.B2i32(uint32(b-66956) < uint32(bL))|(base.B2i32(uint32(b-66940) < uint32(aG))|base.B2i32(uint32(b-66928) < uint32(bM))))))|(base.B2i32(uint32(b-66864) < uint32(bK))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(aH))|base.B2i32(uint32(b-66736) < uint32(aH)))|(base.B2i32(uint32(b-66560) < 158)|base.B2i32(uint32(b-66513) < 5)|(base.B2i32(ai == 66504)|base.B2i32(uint32(b-66464) < uint32(aH))))|(base.B2i32(uint32(b-66432) < uint32(bN))|base.B2i32(uint32(b-66384) < 38)|(base.B2i32(b&-32 == 66304)|base.B2i32(uint32(b-66349) < uint32(bN)))|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < 29)|(base.B2i32(uint32(b-65856) < 53)|base.B2i32(uint32(b-65664) < 123))))|(base.B2i32(uint32(b-65616) < 14)|base.B2i32(uint32(b-65599) < uint32(aG))|(base.B2i32(g == 65596)|base.B2i32(uint32(b-65576) < uint32(bG)))|(base.B2i32(uint32(b-65536) < 12)|base.B2i32(uint32(b-65549) < uint32(aF))))) != 0 {
		goto a
	}
	switch b - 69956 {
	case 0, 3:
		goto c
	default:
	}
	if base.B2i32(uint32(b-70081) < 4)|base.B2i32(uint32(b-70019) < 48)|(base.B2i32(b == 70006)|base.B2i32(uint32(b-69968) < 35)) != 0 {
		goto a
	}
	switch b - 70106 {
	case 0, 2:
		goto c
	default:
	}
	bO = 7
	bP = 2
	if base.B2i32(g == 70450)|base.B2i32(uint32(b-70453) < 5)|(base.B2i32(uint32(b-70442) < uint32(bO))|base.B2i32(uint32(b-70419) < 22))|(base.B2i32(uint32(b-70415) < uint32(bP))|base.B2i32(uint32(b-70405) < 8)|(base.B2i32(uint32(b-70320) < 47)|base.B2i32(uint32(b-70303) < 10)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < 4)|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < uint32(bO)))|(base.B2i32(uint32(b-70207) < uint32(bP))|base.B2i32(uint32(b-70144) < 18)|base.B2i32(uint32(b-70163) < 25))) != 0 {
		goto a
	}
	bQ = b - 70461
	if base.B2i32(bQ == 0)|base.B2i32(bQ == 19) != 0 {
		goto c
	}
	if base.B2i32(uint32(b-70493) < 5)|base.B2i32(uint32(b-70528) < 10) != 0 {
		goto a
	}
	switch b - 70539 {
	case 0, 3:
		goto c
	default:
	}
	if uint32(b-70544) < 38 {
		goto a
	}
	bR = b - 70583
	bS = 0
	bT = 8
	bU = 48
	if base.B2i32(base.B2i32(28 < uint32(bR))|base.B2i32(int32(1)<<(uint(bR)%32)&335544321 == bS) == bS)|base.B2i32(uint32(b-71960) < 24)|(base.B2i32(uint32(b-71957) < 2)|base.B2i32(uint32(b-71948) < uint32(bT)))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71935) < uint32(bT))|(base.B2i32(uint32(b-71840) < 64)|base.B2i32(uint32(b-71680) < 44)))|(base.B2i32(uint32(b-71488) < 7)|base.B2i32(uint32(b-71424) < 27)|(base.B2i32(b == 71352)|base.B2i32(uint32(b-71296) < 43))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71168) < uint32(bU))|(base.B2i32(n == 71128)|base.B2i32(uint32(b-71040) < 47))))|(base.B2i32(b == 70855)|base.B2i32(g == 70852)|(base.B2i32(uint32(b-70784) < uint32(bU))|base.B2i32(uint32(b-70751) < 3))|(base.B2i32(uint32(b-70656) < 53)|base.B2i32(uint32(b-70727) < 4))) != 0 {
		goto a
	}
	switch b - 71999 {
	case 0, 2:
		goto c
	default:
	}
	if base.B2i32(ai == 72096)|base.B2i32(uint32(b-72106) < 39) != 0 {
		goto a
	}
	switch b - 72161 {
	case 0, 2:
		goto c
	case 1:
		goto q
	default:
	}
	if b != 72192 {
		goto q
	}
a:
	aM = 1
r:
	if aM != 0 {
		C = b
		goto e
	}
s:
	dv = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if dv == 0 {
		goto j
	}
h:
	cJ = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+41)) = uint8(cJ)
	L = cJ
i:
	m.G0 = j + 16
	m.StepsLeft = d
	return L
z:
	an = -2
	goto A
B:
	cN = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if uint32(j) < uint32(cN) {
		goto K
	}
	a1 = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	D = int32(*(*uint16)(unsafe.Add(c, uint32(a1+N<<1))))
	if O <= u {
		P = D
		Q = u
		goto k
	}
	cQ = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+41)))
	cR = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+40)))
	a2 = 0
	if base.B2i32((cQ|base.B2i32(cR&144 != a2))&1 == a2)|base.B2i32(D&64512 != 55296) != 0 {
		P = D
		Q = u
		goto k
	}
	a3 = int32(*(*uint16)(unsafe.Add(c, uint32(a1+u<<1))))
	if a3&64512 != 56320 {
		P = D
		Q = u
		goto k
	}
	P = D<<10 + a3 - 56613888
	Q = u + 1
k:
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = Q
	goto g
K:
	cO = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cO != 0 {
		goto g
	}
	cP = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cP)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = O
	aY = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = aY
	aZ = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = aZ
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(aZ)
	if aX == aY {
		goto L
	}
	a0 = an
M:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = N + a0
	goto g
L:
	a0 = -1
	goto M
F:
	dB = m.G0
	t = dB - 1056
	m.G0 = t
	*(*int32)(unsafe.Add(c, uint32(t)+16)) = 8402548
	aW = t + 32
	m.StepsLeft = d - 1
	Fn3720(m, aW, 8452071, t+16)
	c = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(t)+8)) = 1669
	*(*int32)(unsafe.Add(c, uint32(t)+4)) = 8466099
	*(*int32)(unsafe.Add(c, uint32(t))) = aW
	dC = *(*int32)(unsafe.Add(c, _consts[52]))
	m.StepsLeft = d - 1
	Fn973(m, dC, 8631474, t)
	c = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(c, _consts[3])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = d - 1
	cU = Fn2612(m, R, 16)
	c = m.M
	d = m.StepsLeft
	ar = cU
	goto E
t:
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = cE
	dx = 1
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(dx)
	dy = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(dy)
	cF = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	dz = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	dA = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = dA
	cG = -1
	if 65535 < uint32(cF) {
		goto N
	}
	cH = cG
O:
	if cF == 2097152 {
		goto P
	}
	cI = cH
Q:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = dz + cI
	goto h
j:
	cE = 22
	goto t
R:
	dw = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if dw != 0 {
		goto h
	}
	goto j
l:
	goto R
e:
	m.StepsLeft = d - 1
	Fn4255(m, k, C)
	c = m.M
	d = m.StepsLeft
	as = 0
	goto G
p:
	if base.B2i32(uint32(a-70475) < 3)|base.B2i32(uint32(a-70471) < 2)|(base.B2i32(uint32(a-70459) < 10)|base.B2i32(uint32(a-70453) < 5)) != 0 {
		goto b
	}
	h = a & -2
	if base.B2i32(h == 70450)|base.B2i32(uint32(a-70442) < 7)|(base.B2i32(uint32(a-70419) < 22)|base.B2i32(uint32(a-70415) < 2))|base.B2i32(uint32(a-70405) < 8) != 0 {
		goto b
	}
	i = a & -4
	I = 10
	aN = 4
	b6 = 18
	b7 = 23
	b8 = 22
	if base.B2i32(i == 70400)|base.B2i32(uint32(a-70384) < uint32(I))|(base.B2i32(uint32(a-70320) < 59)|base.B2i32(uint32(a-70303) < uint32(I)))|(base.B2i32(uint32(a-70287) < 15)|base.B2i32(uint32(a-70282) < uint32(aN))|(base.B2i32(a == 70280)|base.B2i32(uint32(a-70272) < 7)))|(base.B2i32(uint32(a-70206) < uint32(aN))|base.B2i32(uint32(a-70163) < 37)|(base.B2i32(a == 70108)|base.B2i32(uint32(a-70144) < uint32(b6)))|(base.B2i32(uint32(a-70094) < 13)|base.B2i32(uint32(a-70089) < uint32(aN))|(base.B2i32(a == 70006)|base.B2i32(uint32(a-70016) < 69))))|(base.B2i32(i == 69956)|base.B2i32(uint32(a-69968) < 36)|(base.B2i32(uint32(a-69942) < uint32(I))|base.B2i32(uint32(a-69888) < 53))|(base.B2i32(uint32(a-69872) < uint32(I))|base.B2i32(uint32(a-69840) < 25)|(base.B2i32(a == 69826)|base.B2i32(uint32(a-69759) < 60)))|(base.B2i32(uint32(a-69734) < 16)|base.B2i32(uint32(a-69632) < 71)|(base.B2i32(uint32(a-69600) < uint32(b7))|base.B2i32(uint32(a-69552) < 21))|(base.B2i32(uint32(a-69488) < uint32(b8))|base.B2i32(uint32(a-69424) < 33)|(base.B2i32(a == 69415)|base.B2i32(uint32(a-69370) < 35)))))|(base.B2i32(h == 69296)|base.B2i32(uint32(a-69314) < 6)|(base.B2i32(uint32(a-69291) < 2)|base.B2i32(uint32(a-69248) < 42))|(base.B2i32(uint32(a-68975) < uint32(b7))|base.B2i32(uint32(a-68969) < 5)|(base.B2i32(uint32(a-68928) < 38)|base.B2i32(uint32(a-68912) < uint32(I))))|(base.B2i32(uint32(a-68864) < 40)|base.B2i32(uint32(a&-65-68736) < 51)|(base.B2i32(uint32(a-68608) < 73)|base.B2i32(uint32(a-68480) < uint32(b6)))|(base.B2i32(uint32(a-68448) < 19)|base.B2i32(uint32(a-68416) < uint32(b8))|(base.B2i32(uint32(a-68352) < 54)|base.B2i32(uint32(a-68297) < 30))))) != 0 {
		goto b
	}
	J = a & -8
	aj = 29
	b9 = 3
	aO = 2
	aP = 26
	ca = 22
	cb = 19
	cc = 23
	cd = 6
	ce = 52
	cf = 7
	aQ = 15
	cg = 11
	aR = 36
	ch = 30
	if base.B2i32(J == 68288)|base.B2i32(uint32(a-68224) < uint32(aj))|(base.B2i32(a == 68159)|base.B2i32(uint32(a-68192) < uint32(aj)))|(base.B2i32(uint32(a-68152) < uint32(b9))|base.B2i32(uint32(a-68121) < uint32(aj))|(base.B2i32(uint32(a-68117) < uint32(b9))|base.B2i32(uint32(a-68108) < 8)))|(base.B2i32(i == 68096)|base.B2i32(uint32(a-68101) < uint32(aO))|(base.B2i32(h == 68030)|base.B2i32(uint32(a-67968) < 56))|(base.B2i32(uint32(a-67904) < uint32(aP))|base.B2i32(uint32(a-67872) < uint32(aP))|(base.B2i32(h == 67828)|base.B2i32(uint32(a-67840) < uint32(ca)))))|(base.B2i32(uint32(a-67808) < uint32(cb))|base.B2i32(uint32(a-67712) < 31)|(base.B2i32(uint32(a-67680) < uint32(cc))|base.B2i32(uint32(a-67647) < uint32(cc)))|(base.B2i32(a == 67644)|base.B2i32(uint32(a-67639) < uint32(aO))|(base.B2i32(a == 67592)|base.B2i32(uint32(a-67594) < 44)))|(base.B2i32(uint32(a-67584) < uint32(cd))|base.B2i32(uint32(a-67506) < 9)|(base.B2i32(uint32(a-67463) < 42)|base.B2i32(uint32(a-67456) < uint32(cd)))|(base.B2i32(J == 67424)|base.B2i32(uint32(a-67392) < uint32(ca))|(base.B2i32(uint32(a-67072) < 311)|base.B2i32(uint32(a-67008) < uint32(ce))))))|(base.B2i32(uint32(a-67003) < uint32(aO))|base.B2i32(uint32(a-66995) < uint32(cf))|(base.B2i32(uint32(a-66979) < uint32(aQ))|base.B2i32(uint32(a-66967) < uint32(cg)))|(base.B2i32(h == 66964)|base.B2i32(uint32(a-66956) < uint32(cf))|(base.B2i32(uint32(a-66940) < uint32(aQ))|base.B2i32(uint32(a-66928) < uint32(cg))))|(base.B2i32(uint32(a-66864) < uint32(ce))|base.B2i32(uint32(a-66816) < 40)|(base.B2i32(uint32(a-66776) < uint32(aR))|base.B2i32(uint32(a-66736) < uint32(aR)))|(base.B2i32(uint32(a-66720) < 10)|base.B2i32(uint32(a-66560) < 158)|(base.B2i32(J == 66504)|base.B2i32(uint32(a-66513) < 5))))|(base.B2i32(uint32(a-66464) < uint32(aR))|base.B2i32(uint32(a-66432) < uint32(ch))|(base.B2i32(uint32(a-66384) < 43)|base.B2i32(uint32(a-66349) < uint32(ch)))|(base.B2i32(a&-32 == 66304)|base.B2i32(a == 66272)|(base.B2i32(uint32(a-66208) < 49)|base.B2i32(uint32(a-66176) < uint32(aj))))|(base.B2i32(a == 66045)|base.B2i32(uint32(a-65856) < 53)|(base.B2i32(uint32(a-65664) < 123)|base.B2i32(uint32(a-65616) < 14))|(base.B2i32(h == 65596)|base.B2i32(uint32(a-65599) < uint32(aQ))|(base.B2i32(uint32(a-65576) < uint32(cb))|base.B2i32(uint32(a-65536) < 12))))))|base.B2i32(uint32(a-65549) < uint32(aP)) != 0 {
		goto b
	}
	switch a - 70480 {
	case 0, 7:
		goto d
	default:
	}
	if uint32(a-70528) < 10 {
		goto b
	}
	ci = a - 70493
	if base.B2i32(uint32(ci) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(ci))%64)))&1) != 0 {
		goto d
	}
	if base.B2i32(uint32(a-70544) < 38)|base.B2i32(uint32(a-70583) < 10) != 0 {
		goto b
	}
	switch a - 70594 {
	case 0, 3:
		goto d
	default:
	}
	cj = 50
	ck = 55
	y = 8
	r = 25
	K = 31
	s = 7
	ak = 5
	A = 4
	cl = 65
	o = 2
	cm = 3
	al = 6
	cn = 23
	co = 46
	f = 10
	B = 9
	cp = 17
	cq = 57
	cr = 75
	cs = 45
	aS = 30
	ct = 22
	cu = 44
	cv = 74
	if base.B2i32(uint32(a-121403) < uint32(cj))|base.B2i32(uint32(a-121344) < uint32(ck))|(base.B2i32(uint32(a-120782) < uint32(cj))|base.B2i32(uint32(a-120772) < uint32(y)))|(base.B2i32(uint32(a-120746) < uint32(r))|base.B2i32(uint32(a-120714) < uint32(K))|(base.B2i32(uint32(a-120688) < uint32(r))|base.B2i32(uint32(a-120656) < uint32(K))))|(base.B2i32(uint32(a-120630) < uint32(r))|base.B2i32(uint32(a-120598) < uint32(K))|(base.B2i32(uint32(a-120572) < uint32(r))|base.B2i32(uint32(a-120540) < uint32(K)))|(base.B2i32(uint32(a-120514) < uint32(r))|base.B2i32(uint32(a-120488) < uint32(r))|(base.B2i32(uint32(a-120146) < 340)|base.B2i32(uint32(a-120138) < uint32(s)))))|(base.B2i32(a == 120134)|base.B2i32(uint32(a-120128) < uint32(ak))|(base.B2i32(uint32(a-120123) < uint32(A))|base.B2i32(uint32(a-120094) < 28))|(base.B2i32(uint32(a-120086) < uint32(s))|base.B2i32(uint32(a-120077) < uint32(y))|(base.B2i32(uint32(a-120071) < uint32(A))|base.B2i32(uint32(a-120005) < uint32(cl))))|(base.B2i32(a == 119995)|base.B2i32(uint32(a-119997) < uint32(s))|(base.B2i32(uint32(a-119982) < 12)|base.B2i32(uint32(a-119977) < uint32(A)))|(base.B2i32(a == 119970)|base.B2i32(uint32(a-119973) < uint32(o))|(base.B2i32(h == 119966)|base.B2i32(uint32(a-119894) < 71)))))|(base.B2i32(uint32(a-119808) < 85)|base.B2i32(uint32(a-119362) < uint32(cm))|(base.B2i32(uint32(a-119210) < uint32(A))|base.B2i32(uint32(a-119173) < uint32(s)))|(base.B2i32(uint32(a-119163) < uint32(y))|base.B2i32(uint32(a-119149) < uint32(al))|(base.B2i32(uint32(a-119141) < uint32(ak))|base.B2i32(uint32(a-118576) < uint32(cn))))|(base.B2i32(uint32(a-118528) < uint32(co))|base.B2i32(uint32(a-118000) < uint32(f))|(base.B2i32(uint32(a-113821) < uint32(o))|base.B2i32(uint32(a-113808) < uint32(f)))|(base.B2i32(uint32(a-113792) < uint32(B))|base.B2i32(uint32(a-113776) < 13)|(base.B2i32(uint32(a-113664) < 107)|base.B2i32(uint32(a-110960) < 396))))|(base.B2i32(i == 110948)|base.B2i32(a == 110933)|(base.B2i32(a == 110898)|base.B2i32(uint32(a-110928) < uint32(cm)))|(base.B2i32(uint32(a-110592) < 291)|base.B2i32(uint32(a-110589) < uint32(o))|(base.B2i32(i == 110576)|base.B2i32(uint32(a-110581) < uint32(s))))|(base.B2i32(uint32(a-101760) < 115)|base.B2i32(uint32(a-101631) < 32)|(base.B2i32(uint32(a-94208) < 7382)|base.B2i32(uint32(a-94192) < uint32(s)))|(base.B2i32(h == 94176)|base.B2i32(uint32(a-94179) < uint32(o))|(base.B2i32(uint32(a-94095) < uint32(cp))|base.B2i32(uint32(a-94031) < uint32(cq)))))))|(base.B2i32(uint32(a-93952) < uint32(cr))|base.B2i32(uint32(a-93883) < uint32(r))|(base.B2i32(a&-64 == 93760)|base.B2i32(uint32(a-93856) < uint32(r)))|(base.B2i32(uint32(a-93552) < uint32(f))|base.B2i32(uint32(a-93504) < uint32(cs))|(base.B2i32(uint32(a-93053) < 19)|base.B2i32(uint32(a-93027) < 21)))|(base.B2i32(i == 92992)|base.B2i32(uint32(a-93008) < uint32(f))|(base.B2i32(uint32(a-92928) < uint32(ck))|base.B2i32(uint32(a-92912) < uint32(ak)))|(base.B2i32(uint32(a-92880) < uint32(aS))|base.B2i32(uint32(a-92864) < uint32(f))|(base.B2i32(uint32(a-92784) < 79)|base.B2i32(uint32(a-92768) < uint32(f)))))|(base.B2i32(uint32(a-92736) < uint32(K))|base.B2i32(uint32(a-92160) < 569)|(base.B2i32(uint32(a-90368) < 58)|base.B2i32(uint32(a-82944) < 583))|(base.B2i32(uint32(a-78944) < 3995)|base.B2i32(uint32(a-78912) < uint32(ct))|(base.B2i32(uint32(a-77824) < 1072)|base.B2i32(uint32(a-77712) < 97)))|(base.B2i32(uint32(a-74880) < 196)|base.B2i32(uint32(a-74752) < 111)|(base.B2i32(a == 73648)|base.B2i32(uint32(a-73728) < 922))|(base.B2i32(uint32(a-73552) < 11)|base.B2i32(uint32(a-73534) < uint32(ak))|(base.B2i32(uint32(a-73490) < 41)|base.B2i32(uint32(a-73472) < uint32(cp))))))|(base.B2i32(uint32(a-73440) < uint32(cn))|base.B2i32(uint32(a-73184) < uint32(f))|(base.B2i32(uint32(a-73136) < uint32(cu))|base.B2i32(uint32(a-73120) < uint32(f)))|(base.B2i32(h == 73104)|base.B2i32(uint32(a-73107) < uint32(al))|(base.B2i32(uint32(a-73066) < 37)|base.B2i32(uint32(a-73063) < uint32(o))))|(base.B2i32(uint32(a-73056) < uint32(al))|base.B2i32(uint32(a-73040) < uint32(f))|(base.B2i32(h == 73020)|base.B2i32(uint32(a-73023) < uint32(B)))|(base.B2i32(a == 73018)|base.B2i32(uint32(a-72971) < uint32(cu))|(base.B2i32(h == 72968)|base.B2i32(uint32(a-72960) < uint32(s)))))|(base.B2i32(uint32(a-72873) < 14)|base.B2i32(uint32(a-72850) < uint32(ct))|(base.B2i32(uint32(a-72818) < uint32(aS))|base.B2i32(uint32(a-72784) < uint32(f)))|(base.B2i32(uint32(a-72760) < uint32(B))|base.B2i32(uint32(a-72714) < uint32(cs))|(base.B2i32(uint32(a-72704) < uint32(B))|base.B2i32(uint32(a-72688) < uint32(f))))|(base.B2i32(J == 72544)|base.B2i32(uint32(a-72640) < 33)|(base.B2i32(a == 72349)|base.B2i32(uint32(a-72368) < 73))|(base.B2i32(a == 72263)|base.B2i32(uint32(a-72272) < uint32(cv))|(base.B2i32(uint32(a-72192) < 63)|base.B2i32(uint32(a-72163) < uint32(o))))))))|(base.B2i32(uint32(a-72154) < uint32(y))|base.B2i32(uint32(a-72106) < uint32(co))|(base.B2i32(J == 72096)|base.B2i32(uint32(a-72016) < uint32(f)))|(base.B2i32(uint32(a-71995) < uint32(B))|base.B2i32(uint32(a-71991) < uint32(o))|(base.B2i32(uint32(a-71960) < uint32(aS))|base.B2i32(uint32(a-71957) < uint32(o))))|(base.B2i32(a == 71945)|base.B2i32(uint32(a-71948) < uint32(y))|(base.B2i32(uint32(a-71935) < uint32(y))|base.B2i32(uint32(a-71840) < uint32(cv)))|(base.B2i32(uint32(a-71680) < 59)|base.B2i32(uint32(a-71488) < uint32(s))|(base.B2i32(uint32(a-71472) < uint32(f))|base.B2i32(uint32(a-71453) < 15))))|(base.B2i32(uint32(a-71424) < 27)|base.B2i32(uint32(a-71376) < 20)|(base.B2i32(uint32(a-71360) < uint32(f))|base.B2i32(uint32(a-71296) < uint32(cq)))|(base.B2i32(a == 71236)|base.B2i32(uint32(a-71248) < uint32(f))|(base.B2i32(uint32(a-71168) < uint32(cl))|base.B2i32(uint32(a-71128) < uint32(al))))|(base.B2i32(uint32(a-71096) < uint32(B))|base.B2i32(uint32(a-71040) < 54)|(base.B2i32(a == 70855)|base.B2i32(uint32(a-70864) < uint32(f)))|(base.B2i32(uint32(a-70784) < 70)|base.B2i32(uint32(a-70750) < uint32(A))|(base.B2i32(uint32(a-70736) < uint32(f))|base.B2i32(uint32(a-70656) < uint32(cr))))))|(base.B2i32(uint32(a-70625) < uint32(o))|base.B2i32(uint32(a-70599) < uint32(A))|base.B2i32(uint32(a-70604) < uint32(y)))) != 0 {
		goto b
	}
	cw = a - 121461
	if base.B2i32(cw == 0)|base.B2i32(cw == 15) != 0 {
		goto d
	}
	aT = 2
	cx = 10
	am = 7
	cy = 15
	aU = 31
	cz = 5
	if base.B2i32(uint32(a-126497) < uint32(aT))|base.B2i32(uint32(a-126469) < 27)|(base.B2i32(i == 126464)|base.B2i32(uint32(a-125264) < uint32(cx)))|(base.B2i32(uint32(a-125184) < 76)|base.B2i32(uint32(a-125136) < uint32(am))|(base.B2i32(uint32(a-124928) < 197)|base.B2i32(uint32(a-124912) < uint32(cy))))|(base.B2i32(i == 124904)|base.B2i32(uint32(a-124909) < uint32(aT))|(base.B2i32(h == 124670)|base.B2i32(uint32(a-124896) < uint32(am)))|(base.B2i32(uint32(a-124640) < 22)|base.B2i32(uint32(a-124608) < uint32(aU))|(base.B2i32(uint32(a-124368) < 43)|base.B2i32(uint32(a-124112) < 42))))|(base.B2i32(uint32(a-123584) < 58)|base.B2i32(uint32(a-123536) < uint32(aU))|(base.B2i32(a == 123214)|base.B2i32(uint32(a-123200) < uint32(cx)))|(base.B2i32(uint32(a-123184) < 14)|base.B2i32(uint32(a-123136) < 45)|(base.B2i32(a == 123023)|base.B2i32(uint32(a-122928) < 62)))|(base.B2i32(uint32(a-122918) < uint32(cz))|base.B2i32(uint32(a-122915) < uint32(aT))|(base.B2i32(uint32(a-122907) < uint32(am))|base.B2i32(uint32(a-122888) < 17))|(base.B2i32(uint32(a-122880) < uint32(am))|base.B2i32(uint32(a-122661) < 6)|(base.B2i32(uint32(a-122624) < uint32(aU))|base.B2i32(uint32(a-121499) < uint32(cz))))))|base.B2i32(uint32(a-121505) < uint32(cy)) != 0 {
		goto b
	}
	switch a - 126500 {
	case 0, 3:
		goto d
	default:
	}
	if base.B2i32(i == 126516)|base.B2i32(uint32(a-126505) < 10) != 0 {
		goto b
	}
	cA = a - 126521
	if base.B2i32(uint32(cA) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(cA))%64)))&1) != 0 {
		goto d
	}
	cB = 10
	cC = 17
	cD = 4
	if base.B2i32(uint32(a-201552) < 8490)|base.B2i32(uint32(a-196608) < 4939)|(base.B2i32(uint32(a-194560) < 542)|base.B2i32(uint32(a-191472) < 622))|(base.B2i32(uint32(a-183984) < 7473)|base.B2i32(uint32(a-178208) < 5774)|(base.B2i32(uint32(a-173824) < 4382)|base.B2i32(uint32(a-131072) < 42720)))|(base.B2i32(uint32(a-130032) < uint32(cB))|base.B2i32(uint32(a-126635) < uint32(cC))|(base.B2i32(uint32(a-126629) < 5)|base.B2i32(uint32(a-126625) < 3))|(base.B2i32(uint32(a-126603) < uint32(cC))|base.B2i32(uint32(a-126592) < uint32(cB))|(base.B2i32(a == 126590)|base.B2i32(uint32(a-126585) < uint32(cD)))))|(base.B2i32(i == 126580)|base.B2i32(uint32(a-126572) < 7)|(base.B2i32(a == 126564)|base.B2i32(uint32(a-126567) < uint32(cD)))) != 0 {
		goto b
	}
	if uint32(a-126561) < 2 {
		goto d
	}
	aV = base.B2i32(uint32(a-917760) < 240)
u:
	if aV == 0 {
		goto l
	}
	C = a
	goto e
S:
	if 65536 <= uint32(e) {
		b = e
		goto J
	}
	if uint32(e) <= 127 {
		goto T
	}
	aD = 6
	ds = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(e)>>(uint(aD)%32)))+uint32(_consts[53]))))
	dt = int32(*(*uint8)(unsafe.Add(c, uint32(e&63|ds<<(uint(aD)%32))+uint32(_consts[54]))))
	du = int32(*(*uint8)(unsafe.Add(c, uint32(dt*aD)+uint32(_consts[55]))))
	if du&2 != 0 {
		C = e
		goto e
	}
	goto s
H:
	cX = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	a6 = base.B2i32(uint32(cX) <= uint32(j))
	if a6 == 0 {
		goto U
	}
	cZ = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+41)))
	c0 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+40)))
	a7 = 0
	au = 1
	T = z + au
	a8 = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	U = int32(*(*uint16)(unsafe.Add(c, uint32(a8+z<<(uint(au)%32)))))
	if base.B2i32((cZ|base.B2i32(c0&144 != a7))&au == a7)|base.B2i32(l <= T)|base.B2i32(U&64512 != 55296) != 0 {
		V = U
		W = T
		goto v
	}
	a9 = int32(*(*uint16)(unsafe.Add(c, uint32(a8+T<<1))))
	if a9&64512 != 56320 {
		V = U
		W = T
		goto v
	}
	V = U<<10 + a9 - 56613888
	W = z + 2
v:
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = V
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = W
	X = V
	v = W
V:
	*(*int32)(unsafe.Add(c, uint32(j)+12)) = X
	if X != 92 {
		e = X
		goto w
	}
	if v < l {
		goto W
	}
X:
	dg = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if dg == 0 {
		goto j
	}
	goto h
w:
	if as&1 != 0 {
		goto S
	}
	if e != 62 {
		goto Y
	}
	dl = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+41)) = uint8(dl)
	F = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	af = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if F < af {
		goto Z
	}
	dq = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(dq)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = af + 1
	L = k
	goto i
aa:
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	bp = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = bp
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(bp)
	bq = -1
	if 65535 < uint32(at) {
		goto ab
	}
	br = bq
ac:
	if at == 2097152 {
		goto ad
	}
	bs = br
ae:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = bs + z
	bB = l
	goto I
U:
	at = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	cY = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cY == 0 {
		goto aa
	}
	X = at
	v = z
	goto V
W:
	c1 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+41)))
	c2 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+40)))
	ba = 0
	bb = c1 | base.B2i32(c2&144 != ba) ^ -1
	av = 1
	aw = v + av
	bc = base.B2i32(l <= aw)
	ax = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	bd = int32(*(*uint16)(unsafe.Add(c, uint32(ax+v<<(uint(av)%32)))))
	if base.B2i32((bb|bc|base.B2i32(bd&64512 != 55296))&av == ba)|base.B2i32(bd != 117) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = aw
	if bc == 0 {
		goto af
	}
	c5 = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(c5)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = l + 1
m:
	m.StepsLeft = d - 1
	c6 = Fn4270(m, l0, j+12)
	c = m.M
	d = m.StepsLeft
	if c6 == 0 {
		goto ag
	}
	c8 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+64)))
	if c8 != 1 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if 65535 < uint32(bh) {
		goto ah
	}
	aA = -1
ai:
	c9 = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	w = aA + c9
	aa = w - 1
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = aa
	ab = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if aa < ab {
		goto aj
	}
	df = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(df)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ab + 1
f:
	bo = *(*int32)(unsafe.Add(c, uint32(j)+12))
	if bo != 92 {
		e = bo
		goto w
	}
	goto X
af:
	if a6 == 0 {
		goto ak
	}
	Y = v + 2
	bf = 1
	Z = int32(*(*uint16)(unsafe.Add(c, uint32(ax+aw<<(uint(bf)%32)))))
	if (bb|base.B2i32(l <= Y))&bf|base.B2i32(Z&64512 != 55296) != 0 {
		ay = Z
		az = Y
		goto x
	}
	bg = int32(*(*uint16)(unsafe.Add(c, uint32(ax+Y<<1))))
	if bg&64512 != 56320 {
		ay = Z
		az = Y
		goto x
	}
	ay = Z<<10 + bg - 56613888
	az = v + 3
x:
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = ay
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = az
	goto m
ak:
	c3 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if c3 != 0 {
		goto m
	}
	c4 = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(c4)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = l
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = v
	be = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = be
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(be)
	goto m
ag:
	c7 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if c7 != 0 {
		goto h
	}
	cE = 10
	goto t
ah:
	aA = -2
	goto ai
aj:
	da = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if uint32(j) < uint32(da) {
		goto al
	}
	bl = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	E = int32(*(*uint16)(unsafe.Add(c, uint32(bl+aa<<1))))
	if ab <= w {
		ac = E
		ad = w
		goto n
	}
	dd = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+41)))
	de = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+40)))
	bm = 0
	if base.B2i32((dd|base.B2i32(de&144 != bm))&1 == bm)|base.B2i32(E&64512 != 55296) != 0 {
		ac = E
		ad = w
		goto n
	}
	bn = int32(*(*uint16)(unsafe.Add(c, uint32(bl+w<<1))))
	if bn&64512 != 56320 {
		ac = E
		ad = w
		goto n
	}
	ac = E<<10 + bn - 56613888
	ad = w + 1
n:
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = ac
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ad
	goto f
al:
	db = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if db != 0 {
		goto f
	}
	dc = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(dc)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ab
	bi = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = bi
	bj = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = bj
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(bj)
	if bh == bi {
		goto am
	}
	bk = aA
an:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = aa + bk
	goto f
am:
	bk = -1
	goto an
ab:
	br = -2
	goto ac
ad:
	bs = bq
	goto ae
Y:
	if 65536 <= uint32(e) {
		a = e
		goto p
	}
	if uint32(e) <= 127 {
		goto ao
	}
	ae = 6
	di = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(e)>>(uint(ae)%32)))+uint32(_consts[53]))))
	dj = int32(*(*uint8)(unsafe.Add(c, uint32(e&63|di<<(uint(ae)%32))+uint32(_consts[54]))))
	dk = int32(*(*uint8)(unsafe.Add(c, uint32(dj*ae)+uint32(_consts[55]))))
	if dk&ae != 0 {
		C = e
		goto e
	}
	goto l
ao:
	dh = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[56]))))
	if dh == 0 {
		goto l
	}
	C = e
	goto e
Z:
	dm = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if uint32(j) < uint32(dm) {
		goto ap
	}
	dp = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+40)))
	by = 1
	ag = F + by
	bz = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	ah = int32(*(*uint16)(unsafe.Add(c, uint32(bz+F<<(uint(by)%32)))))
	if base.B2i32(dp&144 == 0)|base.B2i32(af <= ag)|base.B2i32(ah&64512 != 55296) != 0 {
		aB = ah
		aC = ag
		goto y
	}
	bA = int32(*(*uint16)(unsafe.Add(c, uint32(bz+ag<<1))))
	if bA&64512 != 56320 {
		aB = ah
		aC = ag
		goto y
	}
	aB = ah<<10 + bA - 56613888
	aC = F + 2
y:
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = aB
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = aC
	L = k
	goto i
ap:
	dn = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if dn != 0 {
		L = k
		goto i
	}
	bt = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = bt
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(bt)
	do = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(do)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = af
	bu = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	bv = -1
	if 65535 < uint32(bu) {
		goto aq
	}
	bw = bv
ar:
	if bu == 2097152 {
		goto as
	}
	bx = bw
at:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = bx + F
	L = k
	goto i
aq:
	bw = -2
	goto ar
as:
	bx = bv
	goto at
T:
	dr = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[57]))))
	if dr == 0 {
		goto s
	}
	C = e
	goto e
c:
	aM = 1
	goto r
q:
	G = 2
	p = 7
	aI = 5
	bV = 3
	x = 31
	H = 30
	bW = 28
	bX = 44
	bY = 45
	aJ = 6
	bZ = 8
	q = 25
	aK = 4
	b0 = 9
	aL = 13
	b1 = 32
	b2 = 19
	if base.B2i32(b == 72250)|base.B2i32(uint32(b-72203) < 40)|(base.B2i32(b == 72272)|base.B2i32(uint32(b-126497) < uint32(G)))|(base.B2i32(n == 126464)|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(b == 125259)|base.B2i32(uint32(b-125184) < 68)))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < 15)|(base.B2i32(n == 124904)|base.B2i32(uint32(b-124909) < uint32(G)))|(base.B2i32(g == 124670)|base.B2i32(uint32(b-124896) < uint32(p))|(base.B2i32(uint32(b-124656) < uint32(aI))|base.B2i32(uint32(b-124647) < uint32(p)))))|(base.B2i32(g == 124644)|base.B2i32(uint32(b-124640) < uint32(bV))|(base.B2i32(b == 124400)|base.B2i32(uint32(b-124608) < uint32(x)))|(base.B2i32(uint32(b-124368) < uint32(H))|base.B2i32(uint32(b-124112) < uint32(bW))|(base.B2i32(uint32(b-123584) < uint32(bX))|base.B2i32(uint32(b-123536) < uint32(H))))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123191) < uint32(p))|(base.B2i32(uint32(b-123136) < uint32(bY))|base.B2i32(uint32(b-122928) < 62))|(base.B2i32(uint32(b-122661) < uint32(aJ))|base.B2i32(uint32(b-122624) < uint32(x))|(base.B2i32(uint32(b-120772) < uint32(bZ))|base.B2i32(uint32(b-120746) < uint32(q))))))|(base.B2i32(uint32(b-120714) < uint32(x))|base.B2i32(uint32(b-120688) < uint32(q))|(base.B2i32(uint32(b-120656) < uint32(x))|base.B2i32(uint32(b-120630) < uint32(q)))|(base.B2i32(uint32(b-120598) < uint32(x))|base.B2i32(uint32(b-120572) < uint32(q))|(base.B2i32(uint32(b-120540) < uint32(x))|base.B2i32(uint32(b-120514) < uint32(q))))|(base.B2i32(uint32(b-120488) < uint32(q))|base.B2i32(uint32(b-120146) < 340)|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120138) < uint32(p)))|(base.B2i32(uint32(b-120128) < uint32(aI))|base.B2i32(uint32(b-120123) < uint32(aK))|(base.B2i32(uint32(b-120094) < uint32(bW))|base.B2i32(uint32(b-120086) < uint32(p)))))|(base.B2i32(uint32(b-120077) < uint32(bZ))|base.B2i32(uint32(b-120071) < uint32(aK))|(base.B2i32(uint32(b-120005) < 65)|base.B2i32(uint32(b-119997) < uint32(p)))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119982) < 12)|(base.B2i32(uint32(b-119977) < uint32(aK))|base.B2i32(uint32(b-119973) < uint32(G))))|(base.B2i32(b == 119970)|base.B2i32(g == 119966)|(base.B2i32(uint32(b-119894) < 71)|base.B2i32(uint32(b-119808) < 85))|(base.B2i32(uint32(b-113808) < 10)|base.B2i32(uint32(b-113792) < uint32(b0))|(base.B2i32(uint32(b-113776) < uint32(aL))|base.B2i32(uint32(b-113664) < 107))))))|(base.B2i32(n == 110948)|base.B2i32(uint32(b-110960) < 396)|(base.B2i32(b == 110933)|base.B2i32(uint32(b-110928) < uint32(bV)))|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110592) < 291)|(base.B2i32(uint32(b-110589) < uint32(G))|base.B2i32(uint32(b-110581) < uint32(p))))|(base.B2i32(n == 110576)|base.B2i32(uint32(b-101760) < 115)|(base.B2i32(uint32(b-101631) < uint32(b1))|base.B2i32(uint32(b-94208) < 7382))|(base.B2i32(b == 94179)|base.B2i32(uint32(b-94194) < uint32(aI))|(base.B2i32(g == 94176)|base.B2i32(uint32(b-94099) < uint32(aL)))))|(base.B2i32(b == 94032)|base.B2i32(uint32(b-93952) < 75)|(base.B2i32(uint32(b-93883) < uint32(q))|base.B2i32(uint32(b-93856) < uint32(q)))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93504) < uint32(bY))|(base.B2i32(uint32(b-93053) < uint32(b2))|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(n == 92992)|base.B2i32(uint32(b-92928) < 48)|(base.B2i32(uint32(b-92880) < uint32(H))|base.B2i32(uint32(b-92784) < 79))|(base.B2i32(uint32(b-92736) < uint32(x))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < uint32(H))|base.B2i32(uint32(b-82944) < 583)))))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78913) < uint32(aJ))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922)))|(base.B2i32(uint32(b-73490) < 34)|base.B2i32(uint32(b-73476) < uint32(aL))|(base.B2i32(b == 73474)|base.B2i32(uint32(b-73440) < uint32(b2)))|(base.B2i32(b == 73112)|base.B2i32(uint32(b-73136) < uint32(bX))|(base.B2i32(uint32(b-73066) < uint32(b1))|base.B2i32(uint32(b-73063) < uint32(G)))))|(base.B2i32(b == 73030)|base.B2i32(uint32(b-73056) < uint32(aJ))|(base.B2i32(g == 72968)|base.B2i32(uint32(b-72971) < 38))|(base.B2i32(uint32(b-72960) < uint32(p))|base.B2i32(uint32(b-72818) < uint32(H))|(base.B2i32(b == 72768)|base.B2i32(uint32(b-72714) < 37)))|(base.B2i32(uint32(b-72704) < uint32(b0))|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|base.B2i32(uint32(b-72284) < 46))))) != 0 {
		goto a
	}
	switch b - 126500 {
	case 0, 3:
		goto c
	default:
	}
	if base.B2i32(n == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto a
	}
	b3 = b - 126521
	if base.B2i32(uint32(b3) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(b3))%64)))&1) != 0 {
		goto c
	}
	b4 = 17
	b5 = 4
	if base.B2i32(uint32(b-196608) < 4939)|base.B2i32(uint32(b-194560) < 542)|(base.B2i32(uint32(b-191472) < 622)|base.B2i32(uint32(b-183984) < 7473))|(base.B2i32(uint32(b-178208) < 5774)|base.B2i32(uint32(b-173824) < 4382)|(base.B2i32(uint32(b-131072) < 42720)|base.B2i32(uint32(b-126635) < uint32(b4))))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3)|(base.B2i32(uint32(b-126603) < uint32(b4))|base.B2i32(uint32(b-126592) < 10))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(b5))|(base.B2i32(n == 126580)|base.B2i32(uint32(b-126572) < 7))))|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(b5))) != 0 {
		goto a
	}
	if uint32(b-126561) < 2 {
		goto c
	}
	aM = base.B2i32(uint32(b-201552) < 8490)
	goto r
b:
	aV = 1
	goto u
d:
	aV = 1
	goto u
N:
	cH = -2
	goto O
P:
	cI = cG
	goto Q
}
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var f, g, h, T, i, j, U, k, l, V, n, o, W, p, q, X int32
	var r, s, Y, t, u, Z, v, w, aa, x, y, ab, z, A, ac, B int32
	var C, ad, D, E, ae, F, G, af, H, I, ag, J, K, L, N, O int32
	var P, Q, d, a, b, R, e, S int32
	f = 83
	if l0 <= 1414 {
		goto h
	}
	switch l0 - 7830 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 187, 189, 191, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 282, 283, 287, 290, 291, 292, 293, 295, 296, 297, 298, 299, 303, 306, 307, 308, 309, 311, 312, 313, 314, 315, 318, 319, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 335, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 351, 354, 355, 356, 357:
		goto b
	case 186:
		goto n
	case 188:
		goto o
	case 190:
		goto p
	case 192:
		goto q
	case 234, 242:
		goto r
	case 235, 243:
		goto s
	case 236, 244:
		goto t
	case 237, 245:
		goto u
	case 238, 246:
		goto v
	case 239, 247:
		goto w
	case 240, 248:
		goto x
	case 241, 249:
		goto y
	case 250, 258:
		goto z
	case 251, 259:
		goto A
	case 252, 260:
		goto B
	case 253, 261:
		goto C
	case 254, 262:
		goto D
	case 255, 263:
		goto E
	case 256, 264:
		goto F
	case 257, 265:
		goto G
	case 266, 274:
		goto H
	case 267, 275:
		goto I
	case 268, 276:
		goto J
	case 269, 277:
		goto K
	case 270, 278:
		goto L
	case 271, 279:
		goto M
	case 272, 280:
		goto N
	case 273, 281:
		goto O
	case 284:
		goto P
	case 285, 294:
		goto Q
	case 286:
		goto R
	case 288:
		goto S
	case 289:
		goto T
	case 300:
		goto U
	case 301, 310:
		goto V
	case 302:
		goto W
	case 304:
		goto X
	case 305:
		goto Y
	case 316:
		goto Z
	case 317:
		goto aa
	case 320:
		goto ab
	case 321:
		goto ac
	case 332:
		goto ad
	case 333:
		goto ae
	case 334:
		goto af
	case 336:
		goto ag
	case 337:
		goto ah
	case 348:
		goto ai
	case 349, 358:
		goto aj
	case 350:
		goto ak
	case 352:
		goto al
	case 353:
		goto am
	default:
	}
	switch l0 - 64256 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	case 5, 6:
		goto as
	case 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	case 19:
		goto at
	case 20:
		goto au
	case 21:
		goto av
	case 22:
		goto aw
	case 23:
		goto ax
	default:
	}
	if l0 != 1415 {
		goto b
	}
	a = 1362
	b = 1333
a:
	R = *(*int32)(unsafe.Add(c, uint32(l2)))
	e = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = R + e
	*(*uint16)(unsafe.Add(c, uint32(l1+R<<(uint(e)%32)))) = uint16(b)
	S = *(*int32)(unsafe.Add(c, uint32(l2)))
	*(*int32)(unsafe.Add(c, uint32(l2))) = S + e
	*(*uint16)(unsafe.Add(c, uint32(l1+S<<(uint(e)%32)))) = uint16(a)
b:
	return
c:
	a = 769
	b = 776
	goto a
e:
	a = 921
	b = 834
	goto a
f:
	a = 768
	b = 776
	goto a
g:
	a = 834
	b = 776
	goto a
d:
	a = d
	b = 1348
	goto a
ax:
	d = 1341
	goto d
aw:
	a = 1350
	b = 1358
	goto a
av:
	d = 1339
	goto d
au:
	d = 1333
	goto d
at:
	d = 1350
	goto d
as:
	a = 84
	b = f
	goto a
ar:
	O = *(*int32)(unsafe.Add(c, uint32(l2)))
	P = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = O + P
	Q = 70
	*(*uint16)(unsafe.Add(c, uint32(l1+O<<(uint(P)%32)))) = uint16(Q)
	a = 76
	b = Q
	goto a
aq:
	K = *(*int32)(unsafe.Add(c, uint32(l2)))
	L = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = K + L
	N = 70
	*(*uint16)(unsafe.Add(c, uint32(l1+K<<(uint(L)%32)))) = uint16(N)
	a = 73
	b = N
	goto a
ap:
	a = 76
	b = 70
	goto a
ao:
	a = 73
	b = 70
	goto a
an:
	J = 70
	a = J
	b = J
	goto a
am:
	H = *(*int32)(unsafe.Add(c, uint32(l2)))
	I = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = H + I
	ag = 937
	*(*uint16)(unsafe.Add(c, uint32(l1+H<<(uint(I)%32)))) = uint16(ag)
	goto e
al:
	a = 834
	b = 937
	goto a
ak:
	a = 921
	b = 911
	goto a
aj:
	a = 921
	b = 937
	goto a
ai:
	a = 921
	b = 8186
	goto a
ah:
	F = *(*int32)(unsafe.Add(c, uint32(l2)))
	G = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = F + G
	af = 933
	*(*uint16)(unsafe.Add(c, uint32(l1+F<<(uint(G)%32)))) = uint16(af)
	goto g
ag:
	a = 834
	b = 933
	goto a
af:
	a = 787
	b = 929
	goto a
ae:
	D = *(*int32)(unsafe.Add(c, uint32(l2)))
	E = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = D + E
	ae = 933
	*(*uint16)(unsafe.Add(c, uint32(l1+D<<(uint(E)%32)))) = uint16(ae)
	goto c
ad:
	B = *(*int32)(unsafe.Add(c, uint32(l2)))
	C = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = B + C
	ad = 933
	*(*uint16)(unsafe.Add(c, uint32(l1+B<<(uint(C)%32)))) = uint16(ad)
	goto f
ac:
	z = *(*int32)(unsafe.Add(c, uint32(l2)))
	A = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = z + A
	ac = 921
	*(*uint16)(unsafe.Add(c, uint32(l1+z<<(uint(A)%32)))) = uint16(ac)
	goto g
ab:
	a = 834
	b = 921
	goto a
aa:
	x = *(*int32)(unsafe.Add(c, uint32(l2)))
	y = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = x + y
	ab = 921
	*(*uint16)(unsafe.Add(c, uint32(l1+x<<(uint(y)%32)))) = uint16(ab)
	goto c
Z:
	v = *(*int32)(unsafe.Add(c, uint32(l2)))
	w = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = v + w
	aa = 921
	*(*uint16)(unsafe.Add(c, uint32(l1+v<<(uint(w)%32)))) = uint16(aa)
	goto f
Y:
	t = *(*int32)(unsafe.Add(c, uint32(l2)))
	u = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = t + u
	Z = 919
	*(*uint16)(unsafe.Add(c, uint32(l1+t<<(uint(u)%32)))) = uint16(Z)
	goto e
X:
	a = 834
	b = 919
	goto a
W:
	a = 921
	b = 905
	goto a
V:
	a = 921
	b = 919
	goto a
U:
	a = 921
	b = 8138
	goto a
T:
	r = *(*int32)(unsafe.Add(c, uint32(l2)))
	s = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = r + s
	Y = 913
	*(*uint16)(unsafe.Add(c, uint32(l1+r<<(uint(s)%32)))) = uint16(Y)
	goto e
S:
	a = 834
	b = 913
	goto a
R:
	a = 921
	b = 902
	goto a
Q:
	a = 921
	b = 913
	goto a
P:
	a = 921
	b = 8122
	goto a
O:
	a = 921
	b = 8047
	goto a
N:
	a = 921
	b = 8046
	goto a
M:
	a = 921
	b = 8045
	goto a
L:
	a = 921
	b = 8044
	goto a
K:
	a = 921
	b = 8043
	goto a
J:
	a = 921
	b = 8042
	goto a
I:
	a = 921
	b = 8041
	goto a
H:
	a = 921
	b = 8040
	goto a
G:
	a = 921
	b = 7983
	goto a
F:
	a = 921
	b = 7982
	goto a
E:
	a = 921
	b = 7981
	goto a
D:
	a = 921
	b = 7980
	goto a
C:
	a = 921
	b = 7979
	goto a
B:
	a = 921
	b = 7978
	goto a
A:
	a = 921
	b = 7977
	goto a
z:
	a = 921
	b = 7976
	goto a
y:
	a = 921
	b = 7951
	goto a
x:
	a = 921
	b = 7950
	goto a
w:
	a = 921
	b = 7949
	goto a
v:
	a = 921
	b = 7948
	goto a
u:
	a = 921
	b = 7947
	goto a
t:
	a = 921
	b = 7946
	goto a
s:
	a = 921
	b = 7945
	goto a
r:
	a = 921
	b = 7944
	goto a
q:
	p = *(*int32)(unsafe.Add(c, uint32(l2)))
	q = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = p + q
	X = 933
	*(*uint16)(unsafe.Add(c, uint32(l1+p<<(uint(q)%32)))) = uint16(X)
	a = 834
	b = 787
	goto a
p:
	n = *(*int32)(unsafe.Add(c, uint32(l2)))
	o = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = n + o
	W = 933
	*(*uint16)(unsafe.Add(c, uint32(l1+n<<(uint(o)%32)))) = uint16(W)
	a = 769
	b = 787
	goto a
o:
	k = *(*int32)(unsafe.Add(c, uint32(l2)))
	l = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = k + l
	V = 933
	*(*uint16)(unsafe.Add(c, uint32(l1+k<<(uint(l)%32)))) = uint16(V)
	a = 768
	b = 787
	goto a
n:
	a = 787
	b = 933
	goto a
m:
	a = 702
	b = 65
	goto a
l:
	a = 778
	b = 89
	goto a
k:
	a = 778
	b = 87
	goto a
j:
	a = 776
	b = 84
	goto a
i:
	a = 817
	b = 72
	goto a
ay:
	i = *(*int32)(unsafe.Add(c, uint32(l2)))
	j = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = i + j
	U = 921
	*(*uint16)(unsafe.Add(c, uint32(l1+i<<(uint(j)%32)))) = uint16(U)
	goto c
az:
	a = 780
	b = 74
	goto a
h:
	if l0 <= 495 {
		goto aA
	}
	if l0 == 496 {
		goto az
	}
	if l0 == 912 {
		goto ay
	}
	if l0 != 944 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(l2)))
	h = 1
	*(*int32)(unsafe.Add(c, uint32(l2))) = g + h
	T = 933
	*(*uint16)(unsafe.Add(c, uint32(l1+g<<(uint(h)%32)))) = uint16(T)
	goto c
aA:
	if l0 == 223 {
		a = 83
		b = f
		goto a
	}
	if l0 != 329 {
		goto b
	}
	a = 78
	b = 700
	goto a
}
func Fn5228(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, y, z, R, e, S, aO, T, U, o, V, aP, W, aQ, h, i int32
	var p, aR, aS, b, aT, X, aU, A, Y, B, aV, aW, aX, C, aY, aZ int32
	var q, a0, a1, Z, a2, a3, a4, r, a5, aa, D, a6, a7, E, ab, F int32
	var a8, a9, ba, G, bb, bc, s, bd, be, ac, bf, H, ad, bg, ae, bh int32
	var bi, bj, I, af, J, bk, bl, bm, K, bn, bo, t, bp, bq, ag, br int32
	var u, bs, bt, ah, bu, ai, bv, aj, L, bw, bx, d, N, by, j, ak int32
	var al, bz, bA, am, an, bB, k, bC, bD, bE, ao, ap, bF, bG, bH, aq int32
	var bI, bJ, bK, ar, bL, bM, O, as, bN, bO, bP, at, bQ, bR, bS, bT int32
	var bU, l, bV, bW, bX, bY, bZ, au, b0, b1, av, b2, aw, b3, v, b4 int32
	var b5, b6, b7, b8, b9, ax, ay, az, ca, cb, cc, cd, aA, aB, aC, ce int32
	var g, P, Q, aD, cf, cg, ch, ci, f, cj, aE, ck, cl, aF, aG, aH int32
	var cm, n, cn, co, aI int32
	var aJ, aK, aL, cp, cq, cr, aM, w, aN, cs int64
	x = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = l1
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = R
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	T = 8
	*(*int64)(unsafe.Add(a, uint32(x-T))) = 4294967296
	U = 12
	o = x - U
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 48
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	V = x - 16
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	aP = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(aP)+36)) = o
	W = *(*int32)(unsafe.Add(a, uint32(e)+112))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)+60))
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = V
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = y + T
	p = z + 24
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aS = m.G0
	b = aS - 352
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aT + R
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if aU == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	r = a4
d:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if a5&32 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aa&3 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if D == 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+68)))
	if a6 != 1 {
		goto b
	}
	a7 = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+68)) = uint8(a7)
b:
	E = *(*int32)(unsafe.Add(a, uint32(h)+60))
	ab = E & 3
	if 2 <= uint32(ab) {
		goto n
	}
	G = E & -4
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bb&1 != 0 {
		goto o
	}
	s = G
p:
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if bd&1 != 0 {
		goto q
	}
	ac = s
r:
	bf = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	H = bf
i:
	ad = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ad != 0 {
		goto s
	}
	ae = 0
t:
	bh = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8524852, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4323(m, e, h, l2)
	a = m.M
	c = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bi&3 == 2 {
		goto j
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if bj&1 != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+60))
	af = I & 3
	if 2 <= uint32(af) {
		goto u
	}
	K = I & -4
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if bn&1 != 0 {
		goto v
	}
	t = K
w:
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if bp&1 != 0 {
		goto x
	}
	ag = t
y:
	br = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	u = br
k:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e + 16
	bs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = u
	bt = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if ah != 0 {
		goto z
	}
	ai = 0
A:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	L = 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2+L))))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+68))
	d = b + L
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d | 4
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	aJ = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aJ
	by = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(by)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	ak = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	bA = 12
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ai + bt
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -64512
	am = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = am
	an = bw & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(base.B2i32(aj|an == j))
	bB = m.G0
	k = bB - L
	m.G0 = k
	bC = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bC + N
	bD = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bD + N
	bE = *(*int32)(unsafe.Add(a, uint32(d)+312))
	aL = *(*int64)(unsafe.Add(a, uint32(bE)))
	if aL&-4294967296 != -498216206336 {
		goto B
	}
	ao = b + 32
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ap == bF {
		goto C
	}
	aq = ap
D:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+bI))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = bK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	O = ar
E:
	as = base.I32_wrap_i64(aL)
	bN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bN == O {
		goto F
	}
	at = O
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(at+bQ))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bS + 1
H:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bU + 1
	l = 0
	m.StepsLeft = c - 1
	Fn4706(m, d, l)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(d)+296))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+1)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+316))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(l)
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+288))
	au = bY | 4
	m.StepsLeft = c - 1
	b0 = Fn6860(m, bZ, as, au, k+8)
	a = m.M
	c = m.StepsLeft
	if b0 == l {
		v = l
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if bW == base.B2i32(b1 == 0) {
		v = l
		goto e
	}
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	av = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+316))
	m.StepsLeft = c - 1
	Fn4732(m, d, av, b2, au)
	a = m.M
	c = m.StepsLeft
	aw = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = c - 1
	Fn11169(m, d, aw, b3, 4, aw, 20)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11172(m, d, base.B2i32(cp<<32 != 0), 1, 63)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 8500067
	v = av
e:
	m.G0 = k + 16
	if v != 1 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	b6 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+350)) = uint16(b6)
	m.StepsLeft = c - 1
	b7 = Fn4344(m, e, d, b5, b4, bv, l2, 1, b+350)
	a = m.M
	c = m.StepsLeft
	if b7 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8502400
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	ax = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if am != ax {
		goto J
	}
K:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if al != ay {
		goto L
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak != az {
		goto N
	}
O:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+336))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
j:
	aA = ae + bh
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	switch aC {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
f:
	m.StepsLeft = c - 1
	cl = Fn4326(m, e, i, p, b+16)
	a = m.M
	c = m.StepsLeft
	if cl == 0 {
		goto R
	}
	aF = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aC == (aG^-1)&aF {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(aR+72))) = base.I64_extend_i32_u(aG)&1 | -515396075520
	n = aF
c:
	m.G0 = b + 352
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(co)+60)) = aQ
	aN = -523986010112
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aN
	if n != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(h)+60))
	Y = A & 3
	if 2 <= uint32(Y) {
		goto U
	}
	C = A & -4
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if aY&1 != 0 {
		goto V
	}
	q = C
W:
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if a0&1 != 0 {
		goto X
	}
	Z = q
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	r = a2
	goto d
U:
	if Y == 3 {
		goto g
	}
	B = A & -4
	aV = 0
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if aW&1 == aV {
		r = B
		goto d
	}
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	r = aX & -8
	goto d
V:
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	q = aZ & -8
	goto W
X:
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	Z = a1 & -8
	goto Y
n:
	if ab == 3 {
		goto g
	}
	F = E & -4
	a8 = 0
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if a9&1 == a8 {
		H = F
		goto i
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	H = ba & -8
	goto i
o:
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	s = bc & -8
	goto p
q:
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	ac = be & -8
	goto r
s:
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = bg + 33
	goto t
u:
	if af == 3 {
		goto g
	}
	J = I & -4
	bk = 0
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if bl&1 == bk {
		u = J
		goto k
	}
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	u = bm & -8
	goto k
v:
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	t = bo & -8
	goto w
x:
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	ag = bq & -8
	goto y
z:
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = bu + 33
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 8531279
	v = j
	goto e
Z:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = bM
	goto E
C:
	m.StepsLeft = c - 1
	bG = Fn11088(m, ao, 1, 64)
	a = m.M
	c = m.StepsLeft
	if bG == 0 {
		goto Z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = bH
	goto D
aa:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bT)
	goto H
F:
	m.StepsLeft = c - 1
	bO = Fn11088(m, ao, 1, 64)
	a = m.M
	c = m.StepsLeft
	if bO == 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = bP
	goto G
l:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	b9 = b8 + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(b9)
	goto I
J:
	m.StepsLeft = c - 1
	Fn1062(m, ax)
	a = m.M
	c = m.StepsLeft
	goto K
L:
	m.StepsLeft = c - 1
	Fn1062(m, ay)
	a = m.M
	c = m.StepsLeft
	goto M
N:
	m.StepsLeft = c - 1
	Fn1062(m, az)
	a = m.M
	c = m.StepsLeft
	goto O
ab:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604583
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(cj)+356))
	if aE == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	ck = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	c = m.StepsLeft
	if ck != 0 {
		goto f
	}
	n = 0
	goto c
Q:
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	if cq<<32 == -498216206336 {
		goto f
	}
	ce = m.G0
	g = ce - 32
	m.G0 = g
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(p)+4)))
	aM = -489626271744
	w = *(*int64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(cr<<32 != aM)|base.B2i32(w&-4294967296 != aM) == 0 {
		goto ac
	}
	if 18446743528248705024 <= uint64(w) {
		goto ad
	}
	aD = 0
ae:
	switch aD {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto af
	case 6:
		goto ag
	case 8:
		goto ah
	case 10:
		goto ai
	case 12:
		goto aj
	case 13:
		goto ak
	case 14:
		goto al
	case 15:
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
an:
	n = 0
	goto c
h:
	m.G0 = g + 32
	goto an
ac:
	m.StepsLeft = c - 1
	P = Fn5169(m, e, p)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Q = Fn5169(m, e, i)
	a = m.M
	c = m.StepsLeft
	if Q != 0 {
		goto ao
	}
ap:
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	m.StepsLeft = c - 1
	Fn1071(m, e, 97, g)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	goto ap
a:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	m.StepsLeft = c - 1
	Fn1069(m, e, 96, g+16)
	a = m.M
	c = m.StepsLeft
	goto h
ah:
	f = 8477382
	goto a
ai:
	f = 8534366
	goto a
aj:
	cf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	f = ci
	goto a
ak:
	f = 8411591
	goto a
am:
	f = 8479425
	goto a
al:
	f = 8493787
	goto a
af:
	f = 8480040
	goto a
ag:
	f = 8529440
	goto a
ad:
	aD = base.I32_wrap_i64(int64(uint64(w)>>32)) & 15
	goto ae
R:
	n = 0
	goto c
S:
	if 10 <= uint32(aB) {
		goto ab
	}
	aH = 0
	cm = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[59])))
	m.StepsLeft = c - 1
	Fn11038(m, e, cm, aH, 1)
	a = m.M
	c = m.StepsLeft
	n = aH
	goto c
T:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cs = *(*int64)(unsafe.Add(a, uint32(aI)+72))
	*(*int64)(unsafe.Add(a, uint32(aI)+72)) = -523986010112
	m.StepsLeft = c
	return cs
}
func Fn5326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var db, i, dc, bh, dd, q, c, j, bi, de, df, dg, bj, D, dh, di int32
	var k, dj, bk, dk, dl, R, dm, S, bl, T, dn, U, bm, do, V, dp int32
	var W, bn, X, dq, Y, bo, dr, ds, dt, bp, E, bq, du, dv, l, dw int32
	var br, dx, dy, Z, dz, aa, bs, ab, dA, ac, bt, dB, ad, dC, ae, bu int32
	var af, dD, ag, bv, dE, dF, dG, dH, bw, F, bx, by, bz, bA, dI, f int32
	var r, s, ah, ai, bB, t, dJ, aj, ak, bC, al, u, bD, bE, bF, dK int32
	var dL, bG, bH, dM, dN, bI, bJ, bK, v, am, G, an, n, ao, ap, aq int32
	var w, bL, bM, ar, as, bN, dO, at, bO, bP, au, bQ, bR, bS, av, aw int32
	var dP, bT, dQ, dR, bU, dS, dT, x, H, I, ax, J, y, bV, bW, dU int32
	var dV, dW, dX, bX, bY, bZ, ay, b0, b1, dY, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, az, aA, ca, dZ, aB, cb, cc, cd, ce, aC, cf, aD, d0, cg int32
	var ch, ci, cj, ck, cl, g, h, d1, cm, d2, cn, d3, co, d4, cp, d5 int32
	var cq, d6, cr, d7, cs, d8, ct, cu, z, d9, A, ea, eb, B, ec, ed int32
	var ee, ef, eg, aE, eh, ei, cv, ej, cw, cx, cy, C, K, ek, aF, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, aG, ew, cz, ex, ey, ez int32
	var eA, eB, eC, eD, eE, d, eF, eG, eH, aH, eI, L, eJ, eK, eL, aI int32
	var eM, aJ, cA, aK, eN, aL, cB, eO, N, eP, eQ, eR, eS, aM, eT, aN int32
	var cC, aO, eU, aP, cD, cE, cF, cG, O, eV, aQ, aR, aS, cH, aT, cI int32
	var eW, eX, cJ, eY, o, eZ, cK, e0, e1, aU, e2, aV, cL, aW, e3, aX int32
	var cM, e4, aY, e5, aZ, cN, a0, e6, a1, cO, e7, e8, e9, p, fa, cP int32
	var fb, fc, a2, fd, a3, cQ, a4, fe, a5, cR, ff, a6, fg, a7, cS, a8 int32
	var fh, a9, cT, fi, fj, cU, cV, cW, fk, fl, fm, cX, fn, fo, fp, fq int32
	var fr, fs, ft, e, fu, fv, fw, ba, fx, P, fy, fz, fA, bb, fB, bc int32
	var cY, bd, fC, be, cZ, fD, Q, fE, fF, fG, fH, fI, bf, c0, fJ, bg int32
	var c1, c2, c3, fK, fL, c4, c5, fM, fN, c6, fO, fP, c7, fQ, fR int32
	var fS, fT, fU, c8, c9, da, fV int64
	_, _, _, _, _ = dl, dy, dJ, e1, fc
	db = m.G0
	i = db - 16
	m.G0 = i
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	fS = *(*int64)(unsafe.Add(a, uint32(dc+48)))
	bh = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + bh
	*(*uint32)(unsafe.Add(a, uint32(i)+12)) = uint32(fS)
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dd
	q = m.G0
	c = q + -64
	m.G0 = c
	j = i + bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	fT = int64(*(*uint32)(unsafe.Add(a, uint32(bi+60))))
	if fT<<32 != -523986010112 {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(bi+48)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if df&254 == 6 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + -20
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25516972
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4
	D = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dg
	m.StepsLeft = b - 1
	dh = Fn6973(m, l0, j, q+-12)
	a = m.M
	b = m.StepsLeft
	if dh == bj {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q + -44
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25516972
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dt
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == bp {
		goto e
	}
	bq = 3
	m.StepsLeft = b - 1
	du = Fn11080(m, q+-36, E, 4, 2, bq, bq, 268435455)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bw = 2
	F = dG + dH<<(uint(bw)%32)
	bx = F + E<<(uint(bw)%32)
	by = F + 4
	if uint32(by) < uint32(bx) {
		goto p
	}
	bz = by
q:
	bA = (bz+(F^-1))&-4 + 4
	if bA != 0 {
		goto r
	}
s:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dI + E
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(f) < 2 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ah = s
	ai = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = ai + 1
	t = ai + 3
	dJ = base.B2i32(uint32(t) < uint32(f))
	if uint32(t) < uint32(f) {
		goto u
	}
	aj = f
v:
	if bB != aj {
		goto w
	}
x:
	if uint32(t) < uint32(f) {
		ah = ah + 12
		ai = t
		goto t
	}
	if 4 <= uint32(f) {
		goto y
	}
	cd = s
z:
	if cd != r {
		goto e
	}
	ce = f & 7
	if ce == 0 {
		goto A
	}
	aC = r
	cf = ce
	aD = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	cg = 4
	ch = aD + cg
	ci = aC + cg
	cj = cf - 1
	if cj != 0 {
		aC = ci
		cf = cj
		aD = ch
		goto B
	}
	ck = ci
	cl = ch
C:
	if uint32((f-1)&1073741823) < 7 {
		goto e
	}
	g = ck
	h = cl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	cm = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(g+cm)))
	*(*int32)(unsafe.Add(a, uint32(h+cm))) = d2
	cn = 8
	d3 = *(*int32)(unsafe.Add(a, uint32(g+cn)))
	*(*int32)(unsafe.Add(a, uint32(h+cn))) = d3
	co = 12
	d4 = *(*int32)(unsafe.Add(a, uint32(g+co)))
	*(*int32)(unsafe.Add(a, uint32(h+co))) = d4
	cp = 16
	d5 = *(*int32)(unsafe.Add(a, uint32(g+cp)))
	*(*int32)(unsafe.Add(a, uint32(h+cp))) = d5
	cq = 20
	d6 = *(*int32)(unsafe.Add(a, uint32(g+cq)))
	*(*int32)(unsafe.Add(a, uint32(h+cq))) = d6
	cr = 24
	d7 = *(*int32)(unsafe.Add(a, uint32(g+cr)))
	*(*int32)(unsafe.Add(a, uint32(h+cr))) = d7
	cs = 28
	d8 = *(*int32)(unsafe.Add(a, uint32(g+cs)))
	*(*int32)(unsafe.Add(a, uint32(h+cs))) = d8
	ct = 32
	cu = g + ct
	if cu != r+f<<2 {
		g = cu
		h = h + ct
		goto D
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	d9 = m.G0
	A = d9 - 16
	m.G0 = A
	fU = int64(*(*uint32)(unsafe.Add(a, uint32(z+60))))
	if fU<<32 == -523986010112 {
		goto E
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if B == 0 {
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(z&-1048576)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+412))
	m.StepsLeft = b - 1
	Fn6986(m, A+8, B, ee)
	a = m.M
	b = m.StepsLeft
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if ef == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aE = int32(uint32(eg) >> 8)
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	cv = int32(uint32(ei)>>6) & 31
	if uint32(aE) < uint32(cv) {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cw = ej + (aE-cv)<<3
H:
	c8 = *(*int64)(unsafe.Add(a, uint32(cw)))
	if c8&-4294967296 != -498216206336 {
		goto b
	}
	cx = base.I32_wrap_i64(c8)
	if cx == 0 {
		goto b
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(cx+48)))
	if c9&-4294967296 != -541165879296 {
		goto b
	}
	if c9&4294967295 != 2147483647 {
		goto I
	}
b:
	cy = z + 16
	da = *(*int64)(unsafe.Add(a, uint32(cy)))
	if uint64(da) < 18446743571198377984 {
		goto c
	}
	C = base.I32_wrap_i64(da)
	K = C & -1048576
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	if ek != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K)+32))
	el = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)+8))))
	if el == 0 {
		goto c
	}
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(em)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto c
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if en == 1 {
		goto J
	}
K:
	es = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(et<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, es, C, eu)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(cy))) = -523986010112
I:
	m.G0 = A + 16
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = 48
	ew = *(*int32)(unsafe.Add(a, uint32(ev+aG)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ex = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[60]))) = ex - 1
	*(*int32)(unsafe.Add(a, uint32(ew)+148)) = -2
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+aG)))
	eA = 6
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+aG)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+152))
	if eD == 0 {
		goto f
	}
	eE = m.G0
	d = eE - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+48)))
	aH = *(*int32)(unsafe.Add(a, uint32(eH)+152))
	if aH != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583076
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c - -64
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	m.G0 = i + 16
	m.StepsLeft = b
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25516972
	fO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if c7 == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	di = m.G0
	k = di - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(k))) = l0 + 52
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dj
	bk = k + 8
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= dk {
		goto M
	}
N:
	m.StepsLeft = b - 1
	do = Fn6975(m, l0, j, bk)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto O
	}
P:
	dr = *(*int32)(unsafe.Add(a, uint32(k)))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	m.G0 = k + 16
	goto g
M:
	m.StepsLeft = b - 1
	dl = Fn6741(m, l0, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	R = l0 + 1104
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if R == dm {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	T = l0 + 1128
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if T == dn {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto N
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = S + 3936
	bl = *(*int32)(unsafe.Add(a, uint32(S)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+3940)) = R
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = U + 3816
	bm = *(*int32)(unsafe.Add(a, uint32(U)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bm
	*(*int32)(unsafe.Add(a, uint32(bm))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+3820)) = T
	goto T
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	V = l0 + 1104
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if V == dp {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	X = l0 + 1128
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if X == dq {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto P
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = W + 3936
	bn = *(*int32)(unsafe.Add(a, uint32(W)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bn
	*(*int32)(unsafe.Add(a, uint32(bn))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+3940)) = V
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Y + 3816
	bo = *(*int32)(unsafe.Add(a, uint32(Y)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+3820)) = X
	goto X
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25516972
	fM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c6 == 4 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto g
o:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dv = m.G0
	l = dv - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l))) = l0 + 52
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dw
	br = l + 8
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= dx {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	dB = Fn6975(m, l0, j, br)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto aa
	}
ab:
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = l + 16
	goto j
Y:
	m.StepsLeft = b - 1
	dy = Fn6741(m, l0, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	Z = l0 + 1104
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if Z == dz {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ab = l0 + 1128
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ab == dA {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto Z
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aa + 3936
	bs = *(*int32)(unsafe.Add(a, uint32(aa)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bs
	*(*int32)(unsafe.Add(a, uint32(bs))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+3940)) = Z
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ac + 3816
	bt = *(*int32)(unsafe.Add(a, uint32(ac)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+3820)) = ab
	goto af
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ad = l0 + 1104
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ad == dC {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	af = l0 + 1128
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if af == dD {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto ab
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ae + 3936
	bu = *(*int32)(unsafe.Add(a, uint32(ae)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+3940)) = ad
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ag + 3816
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+3820)) = af
	goto aj
p:
	bz = bx
	goto q
r:
	base.MemoryFill(m, F, int32(0), bA)
	goto s
u:
	aj = t
	goto v
w:
	ak = ah
	bC = bB
	al = -1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = ak
	bD = al
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = 48
	dK = *(*int32)(unsafe.Add(a, uint32(bE+bF)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+148))
	bG = u + 4
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	dM = *(*int32)(unsafe.Add(a, uint32(bH+bF)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+148))
	if uint32(dN) < uint32(dL) {
		goto am
	}
an:
	bJ = 1
	bK = bC + bJ
	if bK != aj {
		ak = ak + 4
		bC = bK
		al = al - bJ
		goto ak
	}
	goto x
am:
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = bE
	bI = bD + 1
	if bI != 0 {
		u = u - 4
		bD = bI
		goto al
	}
	goto an
y:
	am = r
	an = s
	ao = 3
	v = am
	G = an
	n = ao
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = n << 1
	aq = f << 2
	w = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = n + w
	if uint32(f) <= uint32(bL) {
		goto aq
	}
	bP = f - bL
	if uint32(n) < uint32(bP) {
		goto ar
	}
	au = bP
as:
	bQ = 2
	bR = w << (uint(bQ) % 32)
	bS = v + bR
	av = bR + G
	aw = av + n<<(uint(bQ)%32)
	dP = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	bT = 48
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+bT)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+148))
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	dS = *(*int32)(unsafe.Add(a, uint32(bU+bT)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+148))
	if uint32(dR) <= uint32(dT) {
		goto at
	}
	x = bS
	H = n
	I = aw
	ax = bU
	J = au
	y = av
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	bW = 48
	dU = *(*int32)(unsafe.Add(a, uint32(bV+bW)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+148))
	dW = *(*int32)(unsafe.Add(a, uint32(ax+bW)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+148))
	if uint32(dV) <= uint32(dX) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	bY = J - 1
	if bY == 0 {
		goto aw
	}
	bZ = H
	ay = I + 4
	b0 = bY
	b1 = y
ax:
	dY = *(*int32)(unsafe.Add(a, uint32(ay)))
	x = x + 4
	H = bZ
	I = ay
	ax = dY
	J = b0
	y = b1
	goto au
ay:
	cd = v
	goto z
az:
	if uint32(ap) < uint32(f) {
		am = G
		an = v
		ao = ap
		v = am
		G = an
		n = ao
		goto ao
	}
	goto ay
k:
	goto az
aq:
	bM = w << 2
	ar = G + bM
	as = bM + v
	bN = aq
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	at = 4
	bO = bN - at
	if bO != 0 {
		ar = ar + at
		as = as + at
		bN = bO
		goto aA
	}
	goto k
ar:
	au = n
	goto as
l:
	b9 = 2
	az = b5
	aA = b7
	ca = b6<<(uint(b9)%32) + b8<<(uint(b9)%32)
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dZ
	aB = 4
	cb = ca - aB
	if cb != 0 {
		az = az + aB
		aA = aA + aB
		ca = cb
		goto aB
	}
	cc = ap + w
	if uint32(cc) < uint32(f) {
		aq = aq - n<<3
		w = cc
		goto ap
	}
	goto k
at:
	b5 = bS
	b6 = n
	b7 = av
	b8 = au
	goto l
m:
	b5 = x + 4
	b6 = b2
	b7 = b3
	b8 = b4
	goto l
aw:
	b2 = H
	b3 = y
	b4 = 0
	goto m
aC:
	b2 = 0
	b3 = I
	b4 = J
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	bX = H - 1
	if bX == 0 {
		goto aC
	}
	bZ = bX
	ay = I
	b0 = J
	b1 = y + 4
	goto ax
A:
	ck = r
	cl = s
	goto C
E:
	ea = *(*int32)(unsafe.Add(a, uint32(z+48)))
	eb = int32(*(*int8)(unsafe.Add(a, uint32(ea))))
	if eb < 3 {
		goto b
	}
	goto F
G:
	cw = B + aE<<3 + 16
	goto H
J:
	eo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+68))
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq+172)))
	if ep != er {
		goto c
	}
	goto K
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cE = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + -60
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cG != 0 {
		goto aD
	}
	c4 = cF
	c5 = cE
aE:
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4
	goto j
aF:
	if N != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aM = l0 + 1104
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aM == eT {
		goto aG
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aO = l0 + 1128
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aO == eU {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	L = 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+16))))
	if eJ&L != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	eO = Fn1951(m, l0, d+12, d+24)
	a = m.M
	b = m.StepsLeft
	N = eO
h:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	m.G0 = d + 32
	goto aF
aK:
	m.StepsLeft = b - 1
	eK = Fn6404(m, l0, 682, 0)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		N = L
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if eL < 2 {
		N = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aI = l0 + 1104
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aI == eM {
		goto aL
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aK = l0 + 1128
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aK == eN {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	N = L
	goto h
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aJ + 3936
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cA
	*(*int32)(unsafe.Add(a, uint32(cA))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+3940)) = aI
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aL + 3816
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cB
	*(*int32)(unsafe.Add(a, uint32(cB))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+3820)) = aK
	goto aO
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aN + 3936
	cC = *(*int32)(unsafe.Add(a, uint32(aN)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cC
	*(*int32)(unsafe.Add(a, uint32(cC))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+3940)) = aM
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aP + 3816
	cD = *(*int32)(unsafe.Add(a, uint32(aP)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cD
	*(*int32)(unsafe.Add(a, uint32(cD))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+3820)) = aO
	goto aJ
aD:
	O = q + -52
	eV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = l0 + 1128
	aR = l0 + 1104
	aS = eV
	cH = cG << 2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	fV = int64(*(*uint32)(unsafe.Add(a, uint32(aT+60))))
	if fV<<32 != -523986010112 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aT+48)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if eW&254 == 6 {
		goto a
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	m.StepsLeft = b - 1
	cJ = Fn1735(m, l0, O)
	a = m.M
	b = m.StepsLeft
	if eX&1 != 0 {
		goto aQ
	}
	if cJ == 0 {
		goto aR
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = 48
	cW = cU + cV
	fk = *(*int32)(unsafe.Add(a, uint32(cW)))
	fl = *(*int32)(unsafe.Add(a, uint32(cU)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl&-1048576)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[60]))) = fn - 1
	*(*int32)(unsafe.Add(a, uint32(fk)+148)) = -2
	fo = *(*int32)(unsafe.Add(a, uint32(cW)))
	fp = 6
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+cV)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+152))
	if fs == 0 {
		goto a
	}
	ft = m.G0
	e = ft - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(O)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(fw)+152))
	if ba != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583076
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = fL
	c5 = fK
	goto aE
a:
	c2 = 4
	c3 = cH - c2
	if c3 != 0 {
		aS = aS + c2
		cH = c3
		goto aP
	}
	goto aT
aQ:
	if cJ != 0 {
		goto a
	}
	eY = m.G0
	o = eY - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(o))) = l0 + 52
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eZ
	cK = o + 8
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= e0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	e4 = Fn6975(m, l0, O, cK)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		goto aW
	}
aX:
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	m.G0 = o + 16
	goto a
aU:
	m.StepsLeft = b - 1
	e1 = Fn6741(m, l0, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aU = l0 + 1104
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aU == e2 {
		goto aY
	}
aZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aW = l0 + 1128
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aW == e3 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aV
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aV + 3936
	cL = *(*int32)(unsafe.Add(a, uint32(aV)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cL
	*(*int32)(unsafe.Add(a, uint32(cL))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+3940)) = aU
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aX + 3816
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cM
	*(*int32)(unsafe.Add(a, uint32(cM))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+3820)) = aW
	goto a1
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aY = l0 + 1104
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aY == e5 {
		goto a2
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a0 = l0 + 1128
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if a0 == e6 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aX
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aZ + 3936
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cN
	*(*int32)(unsafe.Add(a, uint32(cN))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+3940)) = aY
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a1 + 3816
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cO
	*(*int32)(unsafe.Add(a, uint32(cO))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+3820)) = a0
	goto a5
aR:
	e9 = m.G0
	p = e9 - 16
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(p))) = l0 + 52
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fa
	cP = p + 8
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= fb {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	ff = Fn6975(m, l0, O, cP)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto a8
	}
a9:
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	fj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	m.G0 = p + 16
	goto a
a6:
	m.StepsLeft = b - 1
	fc = Fn6741(m, l0, cP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a2 = l0 + 1104
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a2 == fd {
		goto ba
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a4 = l0 + 1128
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if a4 == fe {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto a7
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a3 + 3936
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+3940)) = a2
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a5 + 3816
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cR
	*(*int32)(unsafe.Add(a, uint32(cR))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+3820)) = a4
	goto bd
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a6 = l0 + 1104
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a6 == fg {
		goto be
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a8 = l0 + 1128
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if a8 == fh {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto a9
be:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a7 + 3936
	cS = *(*int32)(unsafe.Add(a, uint32(a7)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cS
	*(*int32)(unsafe.Add(a, uint32(cS))) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+3940)) = a6
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a9 + 3816
	cT = *(*int32)(unsafe.Add(a, uint32(a9)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cT
	*(*int32)(unsafe.Add(a, uint32(cT))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+3820)) = a8
	goto bh
bi:
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aR == fI {
		goto bj
	}
bk:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aQ == fJ {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	P = 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ba+16))))
	if fy&P != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	fD = Fn1951(m, l0, e+12, e+24)
	a = m.M
	b = m.StepsLeft
	Q = fD
i:
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	m.G0 = e + 32
	goto bi
bn:
	m.StepsLeft = b - 1
	fz = Fn6404(m, l0, 682, 0)
	a = m.M
	b = m.StepsLeft
	if fz != 0 {
		Q = P
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if fA < 2 {
		Q = P
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bb = l0 + 1104
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bb == fB {
		goto bo
	}
bp:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bd = l0 + 1128
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bd == fC {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Q = P
	goto i
bo:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bc + 3936
	cY = *(*int32)(unsafe.Add(a, uint32(bc)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cY
	*(*int32)(unsafe.Add(a, uint32(cY))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+3940)) = bb
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = be + 3816
	cZ = *(*int32)(unsafe.Add(a, uint32(be)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+3820)) = bd
	goto br
bj:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bf + 3936
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = c0
	*(*int32)(unsafe.Add(a, uint32(c0))) = aR
	*(*int32)(unsafe.Add(a, uint32(bf)+3940)) = aR
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bg + 3816
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = c1
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bg)+3820)) = aQ
	goto bm
}
func Fn5883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bF, b, bG, bH, bI, bJ, ai, C, aj, bK, bL, ak, al, bM, bN, am int32
	var bO, bP, r, d, an, bQ, s, bR, bS, e, h, bT, bU, ao, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, ap, b3, aq, ar, as, b4, b5, at, b6, au int32
	var av, D, E, b7, f, b8, aw, F, ax, ay, az, G, b9, ca, aA, cb int32
	var cc, aB, cd, ce, cf, cg, aC, H, ch, ci, cj, aD, ck, cl, aE, aF int32
	var g, cm, cn, co, cp, cq, aG, cr, i, t, I, aH, aI, aJ, u, aK int32
	var aL, J, K, L, cs, ct, cu, cv, cw, aM, aN, aO, N, O, aP, P int32
	var aQ, aR, cx, Q, j, R, aS, v, aT, aU, S, T, U, cy, cz, cA int32
	var cB, cC, cD, aV, V, aW, cE, k, cF, aX, aY, cG, W, aZ, a0, a1 int32
	var cH, a2, a3, a4, a5, a6, w, a7, a8, a9, X, ba, bb, bc, Y, bd int32
	var Z, aa, be, cI, bf, bg, bh, bi, x, cJ, bj, bk, bl, bm, bn, y int32
	var bo, bp, bq, ab, br, bs, bt, ac, bu, ad, ae, bv, cK, bw, l, n int32
	var cL, bx, cM, af, cN, cO, by, bz, bA, cP, cQ, bB, bC, bD, cR, cS int32
	var cT, cU, z int32
	var cV, cW, cX, o, cY, cZ, c0, ag, ah, c1, c2, A, p, c3, q, B int64
	var bE int64
	_, _ = ch, cp
	bF = m.G0
	b = bF - 112
	m.G0 = b
	if uint32(l3) < 2 {
		r = l3
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+8)))
	if bH&1 != 0 {
		r = l3
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 12
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	m.StepsLeft = c - 1
	bJ = Fn1423(m, l3, b+48)
	a = m.M
	c = m.StepsLeft
	if bJ == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aj&1 == 0 {
		goto o
	}
	am = ai
p:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	r = am
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	an = d + 2240
	m.StepsLeft = c - 1
	Fn5889(m, b+72, an, b+48)
	a = m.M
	c = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cV = *(*int64)(unsafe.Add(a, uint32(bQ)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(bS) < 2 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
		goto d
	}
	h = e & -1048576
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bT == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e-8)))
	ao = bU & -4
r:
	bV = *(*int32)(unsafe.Add(a, uint32(ao)))
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)+8))))
	if bW != 0 {
		goto s
	}
	ap = h - -64
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>6)&16380-256)))))
	aq = int32(uint32(e) >> 3)
	if int32(uint32(b3)>>(uint(aq)%32))&1 != 0 {
		goto d
	}
	ar = 1
	as = aq&131071 + ar
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(as)>>3)&32764-256)))))
	if int32(uint32(b5)>>(uint(as)%32))&ar == b4 {
		goto d
	}
	at = 7
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	au = *(*int32)(unsafe.Add(a, uint32(b6<<2)+uint32(_consts[5])))
	if uint32(at) <= uint32(au) {
		goto t
	}
	av = au
u:
	D = e | av
	E = 0
	b7 = m.G0
	f = b7 - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(E)
	b8 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b8+172)))
	if aw != 0 {
		goto v
	}
	az = E
w:
	G = D & -1048576
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b9 == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D&-8-8)))
	aA = ca & -4
y:
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if cc != 1 {
		goto z
	}
	aC = az
A:
	if aC == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H == 0 {
		goto i
	}
	ch = 8
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	cj = ci - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+8)), uint32(cj))
i:
	m.G0 = f + 16
d:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	z = ck
f:
	m.G0 = b + 112
	m.StepsLeft = c
	return z
j:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	z = 0
	goto f
n:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	al = 31
	m.StepsLeft = c - 1
	bM = Fn5878(m, l0, b+80, aj|1, bL, int32(uint32(ak)>>6)&(ak<<27>>(uint(al)%32))&al)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = bN
	goto p
h:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	m.StepsLeft = c - 1
	aE = Fn5879(m, l0, l1, l2, b+44)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	if aE == 0 {
		goto B
	}
	m.StepsLeft = c - 1
	g = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(cn))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 32
	cp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l4))), base.Ui32(int32(1))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	cW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int64)(unsafe.Add(a, uint32(cr)+4048))
	if cW != cX {
		goto D
	}
E:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(i) < 2 {
		goto c
	}
	t = d + 2256
	o = *(*int64)(unsafe.Add(a, uint32(d)+2256))
	I = *(*int32)(unsafe.Add(a, uint32(d)+2264))
	if I != 0 {
		goto F
	}
	x = i
	bE = o
G:
	m.StepsLeft = c - 1
	cJ = Fn3768(m, t, int32(1)<<(uint(32-base.I32_wrap_i64(bE)&255)%32))
	a = m.M
	c = m.StepsLeft
	if cJ == 2 {
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2256)))
	bk = 32 - bj
	bl = *(*int32)(unsafe.Add(a, uint32(d)+2264))
	bm = int32(uint32(x) >> (uint(bj) % 32))
	bn = 2
	y = bl + bm<<(uint(bn)%32)
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bo) < uint32(bn) {
		goto H
	}
	bq = -1
	ab = 1
	br = y
	bs = bm
	bt = bo
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bt | ac
	bu = *(*int32)(unsafe.Add(a, uint32(d)+2264))
	ad = int32(int64(bq<<(uint(bk)%32))^int64(bq)) & (ab + bs)
	ae = bu + ad<<2
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ac) < uint32(bv) {
		ab = ab + ac
		br = ae
		bs = ad
		bt = bv
		goto I
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bw = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu + int32(1)<<(uint(32-cK)%32)<<(uint(bw)%32) + ad<<(uint(bw)%32)
	l = ae
	n = x
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	cL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bx
	cM = *(*int32)(unsafe.Add(a, uint32(d)+2268))
	*(*int32)(unsafe.Add(a, uint32(d)+2268)) = cM + 1
	af = bx
k:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = cN
	bz = af
	bA = cO
J:
	*(*int32)(unsafe.Add(a, uint32(bA))) = by
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bB = cP
	bC = cQ
	bD = bz
K:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	cR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	z = bD
	goto f
q:
	ao = h + 32
	goto r
s:
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(bX)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, bZ, e, b1)
	a = m.M
	c = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	z = b2
	goto f
t:
	av = at
	goto u
v:
	F = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	if F != 0 {
		goto L
	}
M:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ay)
	az = ay
	goto w
L:
	ax = 0
	m.StepsLeft = c - 1
	Fn1154(m, F, 8495374, ax, f+8, 31, ax)
	a = m.M
	c = m.StepsLeft
	goto M
N:
	aD = 0
	m.StepsLeft = c - 1
	Fn10874(m, aD, aD)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aA = G + 32
	goto y
z:
	aB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)+3444))
	if cd == 0 {
		goto N
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aB)+3440))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.StepsLeft = c - 1
	Fn3524(m, cf, D)
	a = m.M
	c = m.StepsLeft
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aC = cg
	goto A
B:
	bB = l0
	bC = aF
	bD = 0
	goto K
C:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 8
	by = cm
	bz = 0
	bA = l0 + 20
	goto J
D:
	m.StepsLeft = c - 1
	Fn5889(m, b+72, an, b+48)
	a = m.M
	c = m.StepsLeft
	goto E
c:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	af = 0
	goto k
F:
	aH = base.I32_wrap_i64(o) & 255
	aI = int32(uint32(i) >> (uint(aH) % 32))
	aJ = 2
	u = I + aI<<(uint(aJ)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	aK = 32 - aH
	aL = u + int32(1)<<(uint(aK)%32)<<(uint(aJ)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J == 0 {
		goto O
	}
	if J&-2 != i {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if l1 != cs {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if l2 != ct {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if cu != aG {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if l5 != cv {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cw != l4 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	q = cZ
	B = o
l:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	if base.I32_wrap_i64(q) != 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(bi) <= 1 {
		goto c
	}
	x = bi
	bE = B
	goto G
O:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	q = cY
	B = o
	goto l
a:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aM)
	aN = -1
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aO = u
	N = 1
	O = J
	aP = aM
	P = I
	aQ = aI
	ag = c0
	ah = o
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = b + 96
	if aP != 0 {
		Q = aR
		j = P
		A = ag
		p = ah
		R = 1
		goto m
	}
	if O == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = O | 1
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+2256))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+2264))
	Q = b + 104
	j = cx
	A = ag
	p = c2
	R = 0
m:
	aS = (N + aQ) & int32(int64(aN<<(uint(aK)%32))^int64(aN))
	v = j + aS<<2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if j != 0 {
		goto S
	}
	aT = 0
T:
	aU = v + aT<<2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if S != 0 {
		goto U
	}
	aV = Q
V:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	c3 = *(*int64)(unsafe.Add(a, uint32(aV)))
	q = c3
	B = p
	goto l
R:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Q = aR
	j = P
	A = c1
	p = ah
	R = 1
	goto m
S:
	aT = int32(1) << (uint(32-base.I32_wrap_i64(p)&255) % 32)
	goto T
b:
	aO = v
	N = N + 1
	O = S
	aP = R
	P = j
	aQ = aS
	ag = A
	ah = p
	goto Q
U:
	if S&-2 != i {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if l1 != cy {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if l2 != cz {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cA != cB {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if l5 != cC {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cD != l4 {
		goto b
	}
	aV = b + 104
	goto V
P:
	V = base.I32_wrap_i64(int64(uint64(q) >> 32))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 2 <= uint32(aW) {
		goto W
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(k) <= 1 {
		goto c
	}
	if aW == 1 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+2272))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+2268))
	W = 32 - base.I32_wrap_i64(B)&255
	if uint32(aY+cG) < uint32(int32(uint32(int32(3)<<(uint(W)%32))>>2)) {
		l = V
		n = k
		goto e
	}
	aZ = 2
	a0 = int32(1) << (uint(W) % 32)
	if uint32(aY) < uint32(int32(uint32(a0)>>(uint(aZ)%32))) {
		goto Y
	}
	a1 = a0
Z:
	m.StepsLeft = c - 1
	cH = Fn3768(m, t, a1)
	a = m.M
	c = m.StepsLeft
	if cH == 2 {
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2256)))
	a3 = 32 - a2
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+2264))
	a5 = int32(uint32(k) >> (uint(a2) % 32))
	a6 = 2
	w = a4 + a5<<(uint(a6)%32)
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a7) < uint32(a6) {
		goto aa
	}
	a9 = -1
	X = 1
	ba = w
	bb = a5
	bc = a7
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc | Y
	bd = *(*int32)(unsafe.Add(a, uint32(d)+2264))
	Z = int32(int64(a9<<(uint(a3)%32))^int64(a9)) & (X + bb)
	aa = bd + Z<<2
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(Y) < uint32(be) {
		X = X + Y
		ba = aa
		bb = Z
		bc = be
		goto ab
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bf = 2
	bg = aa
	bh = bd + int32(1)<<(uint(32-cI)%32)<<(uint(bf)%32) + Z<<(uint(bf)%32)
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	l = bg
	n = k
	goto e
W:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = cE
	goto k
X:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+2272))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(d)+2272)) = cF - aX
	l = V
	n = k | aX
	goto e
Y:
	a1 = aZ << (uint(W) % 32)
	goto Z
aa:
	if a4 != 0 {
		goto ad
	}
	a8 = 0
ae:
	bg = w
	bh = w + a8<<2
	goto ac
ad:
	a8 = int32(1) << (uint(a3) % 32)
	goto ae
H:
	if bl != 0 {
		goto af
	}
	bp = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y + bp<<2
	l = y
	n = x
	goto e
af:
	bp = int32(1) << (uint(bk) % 32)
	goto ag
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, c4, c, c5, c6, c7, a7, k, c8, a8, c9, a9, ah, da, v, ba int32
	var w, bb, bc, bd, be, bf, bg, bh, bi, bj, ai, bk, x, db, bl, bm int32
	var bn, bo, bp, bq, br, bs, aj, bt, dc, ak, dd, S, de, df, bu, bv int32
	var al, C, dg, f, D, dh, am, bw, di, bx, by, dj, an, dk, E, bz int32
	var ao, bA, bB, dl, dm, bC, dn, do, dp, dq, n, dr, ap, bD, bE, ds int32
	var bF, dt, aq, bG, bH, du, dv, bI, bJ, dw, T, ar, bK, dx, as, dy int32
	var e, o, dz, bL, dA, dB, dC, bM, bN, bO, dD, dE, U, dF, V, bP int32
	var at, dG, F, dH, W, dI, dJ, X, au, av, aw, dK, dL, ax, G, Y int32
	var Z, ay, dM, dN, dO, aa, bQ, ab, bR, dP, bS, bT, bU, dQ, dR, bV int32
	var dS, dT, l, bW, dU, dV, dW, dX, dY, az, bX, dZ, d0, d1, aA, d2 int32
	var d3, aB, bY, bZ, d4, d5, d6, d7, b0, d, ac, d8, g, H, d9, aC int32
	var b1, ea, b2, b3, eb, aD, ec, I, b4, aE, b5, b6, ed, ee, b7, ef int32
	var eg, eh, ei, p, ej, aF, b8, b9, ek, ca, el, aG, cb, cc, em, en int32
	var cd, ce, eo, ad, aH, cf, ep, aI, eq, y, er, h, J, es, aJ, cg int32
	var et, ch, ci, eu, aK, ev, K, cj, aL, ck, cl, ew, ex, cm, ey, ez int32
	var eA, eB, q, eC, aM, cn, co, eD, cp, eE, aN, cq, cr, eF, eG, cs int32
	var ct, eH, ae, aO, cu, eI, aP, eJ, z, eK, L, cv, cw, aQ, eL, eM int32
	var cx, i, N, eN, aR, cy, eO, cz, cA, eP, aS, eQ, O, cB, aT, cC int32
	var cD, eR, eS, cE, eT, eU, eV, eW, r, eX, aU, cF, cG, eY, cH, eZ int32
	var aV, cI, cJ, e0, e1, cK, cL, e2, af, aW, cM, e3, aX, e4, A, e5 int32
	var j, P, e6, aY, cN, e7, cO, cP, e8, aZ, e9, Q, cQ, a0, cR, cS int32
	var fa, fb, cT, fc, fd, fe, ff, s, fg, a1, cU, cV, fh, cW, fi, a2 int32
	var cX, cY, fj, fk, cZ, c0, fl, ag, a3, c1, fm, a4, fn, B, fo, R int32
	var c2, a5, fp, fq, c3, t, fr, fs, u int32
	_, _ = dT, d2
	a6 = 0
	c4 = m.G0
	c = c4 - 16
	m.G0 = c
	if l3 == a6 {
		goto F
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c7&16 != 0 {
		k = l1
		goto w
	}
	m.StepsLeft = b - 1
	a7 = Fn5955(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		k = a7
		goto w
	}
	u = a6
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
F:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[61])))
	u = c6
	goto c
w:
	if l2 != 0 {
		goto G
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l3 == c8 {
		u = k
		goto c
	}
G:
	a8 = k + 8
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a9&64 != 0 {
		goto H
	}
	ah = c9
I:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	if a9&1024 == 0 {
		goto J
	}
	x = l2 + ah
	switch l3 - 1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	if 24 < uint32(l3) {
		goto x
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 24
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + b0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1312)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if d8&b0 == 0 {
		goto N
	}
	if uint32(l3) <= 8 {
		goto O
	}
	if uint32(l4) < uint32(ac) {
		goto P
	}
	m.StepsLeft = b - 1
	fn = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	B = fn
p:
	if B == 0 {
		goto Q
	}
	fo = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(fo))
	R = B
R:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l3
	if l3 == 0 {
		t = R
		goto b
	}
	c2 = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fq&64 != 0 {
		goto S
	}
	c3 = fp
T:
	base.MemoryCopy(m, R+c2, c3+l2, l3)
	t = R
b:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	u = t
	goto c
H:
	ah = a8
	goto I
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 24
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak&32 != 0 {
		goto U
	}
	al = l2
V:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1312)))
	if uint32(l4) < uint32(dg) {
		goto W
	}
	m.StepsLeft = b - 1
	dy = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	e = dy
q:
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	bL = dz & 1024
	dA = bL | 48
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(dA))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	dB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if dC&64 != 0 {
		goto X
	}
	bM = dB
Y:
	if bL != 0 {
		goto Z
	}
	bN = al << 1
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bM + bN
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if bO&8 == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	dE = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dE != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if U == 0 {
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)+240))
	if e == dF {
		goto d
	}
	V = e & -4096
	bP = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if bP == 25952916 {
		goto ad
	}
	bY = bP
ae:
	bZ = bY + int32(uint32(e)>>6)&60
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = int32(int64(d4) | int64(int32(1)<<(uint(int32(uint32(e)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(U)+240)) = e
d:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	u = e
	goto c
af:
	if uint32(l3) < 13 {
		goto a
	}
	goto x
J:
	ba = 1
	w = ah + l2<<(uint(ba)%32)
	switch l3 - ba {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		goto af
	}
r:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bk == 0 {
		goto a
	}
	u = bk
	goto c
ai:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 1 < uint32((bg-49)&65535) {
		goto a
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if 9 < uint32((bh-48)&65535) {
		goto a
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if 9 < uint32((bi-48)&65535) {
		goto a
	}
	bj = bh*10 + bg*100 + bi
	if 5583 < uint32(bj&65535) {
		goto a
	}
	ai = v + bj&65535<<2 - 3904
	goto r
ah:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 127 < uint32(bc) {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[12]))))
	if bd == 255 {
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if 127 < uint32(be) {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[12]))))
	if bf == 255 {
		goto a
	}
	ai = v + bd<<8 + bf<<2
	goto r
ag:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 255 < uint32(bb) {
		goto a
	}
	ai = v + bb<<2 + 16384
	goto r
s:
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bt == 0 {
		goto a
	}
	u = bt
	goto c
M:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 1 < uint32((bp-49)&255) {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if 9 < uint32((bq-48)&255) {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if 9 < uint32((br-48)&255) {
		goto a
	}
	bs = bp*100 + bq*10 + br - 5328
	if 255 < uint32(bs) {
		goto a
	}
	aj = v + bs<<2 + 17408
	goto s
L:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if bl < 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[12]))))
	if bm == 255 {
		goto a
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	if bn < 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[12]))))
	if bo == 255 {
		goto a
	}
	aj = v + bm<<8 + bo<<2
	goto s
K:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = v + db<<2 + 16384
	goto s
U:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	de = *(*int32)(unsafe.Add(a, uint32(S)+8))
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	if ak&64 != 0 {
		goto aj
	}
	bu = dd
ak:
	if df&64 != 0 {
		goto al
	}
	bv = de
am:
	al = (bu-bv)>>(uint(int32(uint32(ak^-1)>>10)&1)%32) + l2
	goto V
aj:
	bu = a8
	goto ak
al:
	bv = S + 8
	goto am
W:
	f = C + 1448
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	bw = am + 24
	if uint32(bw) <= uint32(dh) {
		goto an
	}
	an = 2
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bz = Fn3680(m, E)
	a = m.M
	b = m.StepsLeft
	if bz == 99 {
		goto ao
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dn != 0 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, do+832, bz)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, _consts[62]))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dk+dp))))
	if dq != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = ap + 8
	bE = ap + 24
	if uint32(bE) <= uint32(dr) {
		goto ap
	}
	m.StepsLeft = b - 1
	dt = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if dt != 99 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	bG = aq + 8
	bH = aq + 24
	du = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(du) < uint32(bH) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	*(*int32)(unsafe.Add(a, uint32(aq))) = an | f
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = dv + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI
	if bI != 200 {
		T = bG
		goto f
	}
	bJ = bG
aq:
	ar = n
	bK = bJ
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(ar)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(ar)+156)) = f
	as = bK
y:
	e = as
	goto q
an:
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	*(*int32)(unsafe.Add(a, uint32(am))) = f | 2
	di = *(*int32)(unsafe.Add(a, uint32(C)+1464))
	bx = di + 1
	*(*int32)(unsafe.Add(a, uint32(C)+1464)) = bx
	by = am + 8
	if bx != 200 {
		e = by
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(C)+1456)) = dj
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = f
	e = by
	goto q
f:
	as = T
	goto y
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = ao + 8
	bB = ao + 24
	dl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(dl) < uint32(bB) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	*(*int32)(unsafe.Add(a, uint32(ao))) = an | f
	dm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bC = dm + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bC
	if bC != 200 {
		T = bA
		goto f
	}
	ar = E
	bK = bA
	goto ar
as:
	as = 0
	goto y
e:
	m.StepsLeft = b - 1
	dw = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	T = dw
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	*(*int32)(unsafe.Add(a, uint32(ap))) = an | f
	ds = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = ds + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bF
	if bF == 200 {
		bJ = bD
		goto aq
	}
	T = bD
	goto f
X:
	bM = o + 8
	goto Y
Z:
	bN = al
	goto aa
ab:
	dD = bO | 16384
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(dD))
	goto ac
ad:
	at = U + 232
	dG = *(*int32)(unsafe.Add(a, uint32(V&-1048576)+32))
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	if dH == 0 {
		goto at
	}
	W = *(*int32)(unsafe.Add(a, uint32(at)))
	dI = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if uint32(dI) <= 71 {
		goto au
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(X)+4))
	av = (0-au)&7 + au
	aw = av + 72
	dK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if base.B2i32(uint32(dK) < uint32(aw))|base.B2i32(uint32(aw) < uint32(au)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aw
	if av != 0 {
		G = av
		goto av
	}
z:
	m.StepsLeft = b - 1
	dL = Fn2611(m, W, 72)
	a = m.M
	b = m.StepsLeft
	ax = dL
aw:
	if ax == 0 {
		goto ax
	}
	G = ax
av:
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	base.MemoryFill(m, G+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = G
	Y = *(*int32)(unsafe.Add(a, uint32(at)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		goto ay
	}
az:
	dN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dN == 0 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = dO
A:
	bQ = 0
	if aa != 0 {
		goto aA
	}
	bU = bQ
aB:
	dQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if uint32(bU) < uint32(dQ) {
		goto g
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[64]))))
	if dR == 0 {
		goto aC
	}
aD:
	l = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+144))
	dU = *(*int32)(unsafe.Add(a, uint32(bW)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+968))
	if dV == 3 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l)+204))
	if dW != 99 {
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l)+208)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	az = dY - 1
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(bX) <= uint32(az) {
		goto aE
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(l)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(l))) = d0 - -1048576
	d1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	aA = *(*int32)(unsafe.Add(a, uint32(d1)+68))
	d2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aA)+1260)), base.Ui32(int32(1))))
	d3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aA)+1276)), uint32(d3))
	m.StepsLeft = b - 1
	Fn7353(m, aA)
	a = m.M
	b = m.StepsLeft
g:
	aB = G
aF:
	if aB == 0 {
		goto d
	}
	bY = aB
	goto ae
at:
	aB = 0
	goto aF
aE:
	m.StepsLeft = b - 1
	Fn10874(m, az, bX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	dJ = Fn2612(m, W, 72)
	a = m.M
	b = m.StepsLeft
	ax = dJ
	goto aw
ay:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ay != Z {
		aa = ay
		goto A
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if dM != Z+16 {
		aa = ay
		goto A
	}
	goto az
aA:
	ab = aa
	bR = bQ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bS = dP + (bR - ab) - 16
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bT != 0 {
		ab = bT
		bR = bS
		goto aG
	}
	bU = bS
	goto aB
aC:
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[64]))) = uint8(bV)
	dS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	dT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dS)+2284)), base.Ui32(bV)))
	goto aD
N:
	if uint32(l3) <= 4 {
		goto aH
	}
	if uint32(l4) < uint32(ac) {
		goto aI
	}
	m.StepsLeft = b - 1
	eJ = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	z = eJ
t:
	if z == 0 {
		goto aJ
	}
	eK = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(eK))
	L = z
aK:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l3
	cv = l3 << 1
	if cv == 0 {
		t = L
		goto b
	}
	cw = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eM&64 != 0 {
		goto aL
	}
	cx = eL
aM:
	base.MemoryCopy(m, L+cw, l2<<1+cx, cv)
	t = L
	goto b
aH:
	if uint32(l4) < uint32(ac) {
		goto aN
	}
	m.StepsLeft = b - 1
	eq = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	y = eq
u:
	if y == 0 {
		goto aO
	}
	er = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(er))
	L = y
	goto aK
aN:
	g = d + 1448
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = aC + 24
	if uint32(b1) <= uint32(d9) {
		goto aP
	}
	aD = 2
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	b4 = Fn3680(m, I)
	a = m.M
	b = m.StepsLeft
	if b4 == 99 {
		goto aQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ef != 0 {
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eg+832, b4)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, _consts[62]))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ec+eh))))
	if ei != 1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	b8 = aF + 8
	b9 = aF + 24
	if uint32(b9) <= uint32(ej) {
		goto aR
	}
	m.StepsLeft = b - 1
	el = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if el != 99 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	cb = aG + 8
	cc = aG + 24
	em = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(em) < uint32(cc) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD | g
	en = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cd = en + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cd
	if cd != 200 {
		ad = cb
		goto i
	}
	ce = cb
aS:
	aH = p
	cf = ce
aT:
	ep = *(*int32)(unsafe.Add(a, uint32(aH)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(aH)+156)) = g
	aI = cf
B:
	y = aI
	goto u
aP:
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g | 2
	ea = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	b2 = ea + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1464)) = b2
	b3 = aC + 8
	if b2 != 200 {
		y = b3
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(H)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+1456)) = eb
	*(*int32)(unsafe.Add(a, uint32(H)+156)) = g
	y = b3
	goto u
i:
	aI = ad
	goto B
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	b5 = aE + 8
	b6 = aE + 24
	ed = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(ed) < uint32(b6) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | g
	ee = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = ee + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b7
	if b7 != 200 {
		ad = b5
		goto i
	}
	aH = I
	cf = b5
	goto aT
aU:
	aI = 0
	goto B
h:
	m.StepsLeft = b - 1
	eo = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	ad = eo
	goto i
aR:
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD | g
	ek = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ca = ek + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ca
	if ca == 200 {
		ce = b8
		goto aS
	}
	ad = b8
	goto i
aO:
	t = 0
	goto b
aI:
	h = d + 1448
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	es = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cg = aJ + 40
	if uint32(cg) <= uint32(es) {
		goto aV
	}
	aK = 2
	ev = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cj = Fn3680(m, K)
	a = m.M
	b = m.StepsLeft
	if cj == 99 {
		goto aW
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ey != 0 {
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, ez+832, cj)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, _consts[62]))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ev+eA))))
	if eB != 1 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	cn = aM + 8
	co = aM + 40
	if uint32(co) <= uint32(eC) {
		goto aX
	}
	m.StepsLeft = b - 1
	eE = Fn3680(m, q)
	a = m.M
	b = m.StepsLeft
	if eE != 99 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	cq = aN + 8
	cr = aN + 40
	eF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(eF) < uint32(cr) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	*(*int32)(unsafe.Add(a, uint32(aN))) = aK | h
	eG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cs = eG + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cs
	if cs != 200 {
		ae = cq
		goto k
	}
	ct = cq
aY:
	aO = q
	cu = ct
aZ:
	eI = *(*int32)(unsafe.Add(a, uint32(aO)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(aO)+156)) = h
	aP = cu
C:
	z = aP
	goto t
aV:
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h | 2
	et = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	ch = et + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1464)) = ch
	ci = aJ + 8
	if ch != 200 {
		z = ci
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(J)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+1456)) = eu
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = h
	z = ci
	goto t
k:
	aP = ae
	goto C
aW:
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	ck = aL + 8
	cl = aL + 40
	ew = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(ew) < uint32(cl) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | h
	ex = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cm = ex + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cm
	if cm != 200 {
		ae = ck
		goto k
	}
	aO = K
	cu = ck
	goto aZ
a0:
	aP = 0
	goto C
j:
	m.StepsLeft = b - 1
	eH = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	ae = eH
	goto k
aX:
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	*(*int32)(unsafe.Add(a, uint32(aM))) = aK | h
	eD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = eD + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cp
	if cp == 200 {
		ct = cn
		goto aY
	}
	ae = cn
	goto k
aJ:
	t = 0
	goto b
aL:
	cx = aQ + cw
	goto aM
O:
	if uint32(l4) < uint32(ac) {
		goto a1
	}
	m.StepsLeft = b - 1
	e4 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	A = e4
v:
	if A == 0 {
		goto a2
	}
	e5 = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(e5))
	R = A
	goto R
a1:
	i = d + 1448
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	cy = aR + 24
	if uint32(cy) <= uint32(eN) {
		goto a3
	}
	aS = 2
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cB = Fn3680(m, O)
	a = m.M
	b = m.StepsLeft
	if cB == 99 {
		goto a4
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if eT != 0 {
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eU+832, cB)
	a = m.M
	b = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, _consts[62]))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+eV))))
	if eW != 1 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	cF = aU + 8
	cG = aU + 24
	if uint32(cG) <= uint32(eX) {
		goto a5
	}
	m.StepsLeft = b - 1
	eZ = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if eZ != 99 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	cI = aV + 8
	cJ = aV + 24
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(e0) < uint32(cJ) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS | i
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cK
	if cK != 200 {
		af = cI
		goto m
	}
	cL = cI
a6:
	aW = r
	cM = cL
a7:
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(aW)+156)) = i
	aX = cM
D:
	A = aX
	goto v
a3:
	*(*int32)(unsafe.Add(a, uint32(N))) = cy
	*(*int32)(unsafe.Add(a, uint32(aR))) = i | 2
	eO = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	cz = eO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1464)) = cz
	cA = aR + 8
	if cz != 200 {
		A = cA
		goto v
	}
	eP = *(*int32)(unsafe.Add(a, uint32(N)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+1456)) = eP
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = i
	A = cA
	goto v
m:
	aX = af
	goto D
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	cC = aT + 8
	cD = aT + 24
	eR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(eR) < uint32(cD) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cD
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS | i
	eS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cE = eS + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cE
	if cE != 200 {
		af = cC
		goto m
	}
	aW = O
	cM = cC
	goto a7
a8:
	aX = 0
	goto D
l:
	m.StepsLeft = b - 1
	e2 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	af = e2
	goto m
a5:
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	*(*int32)(unsafe.Add(a, uint32(aU))) = aS | i
	eY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cH = eY + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cH
	if cH == 200 {
		cL = cF
		goto a6
	}
	af = cF
	goto m
a2:
	t = 0
	goto b
P:
	j = d + 1448
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	cN = aY + 40
	if uint32(cN) <= uint32(e6) {
		goto a9
	}
	aZ = 2
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cQ = Fn3680(m, Q)
	a = m.M
	b = m.StepsLeft
	if cQ == 99 {
		goto ba
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if fc != 0 {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, fd+832, cQ)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, _consts[62]))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(e9+fe))))
	if ff != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	cU = a1 + 8
	cV = a1 + 40
	if uint32(cV) <= uint32(fg) {
		goto bb
	}
	m.StepsLeft = b - 1
	fi = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if fi != 99 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	cX = a2 + 8
	cY = a2 + 40
	fj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(fj) < uint32(cY) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ | j
	fk = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cZ = fk + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cZ
	if cZ != 200 {
		ag = cX
		goto o
	}
	c0 = cX
bc:
	a3 = s
	c1 = c0
bd:
	fm = *(*int32)(unsafe.Add(a, uint32(a3)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(a3)+156)) = j
	a4 = c1
E:
	B = a4
	goto p
a9:
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	*(*int32)(unsafe.Add(a, uint32(aY))) = j | 2
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	cO = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1464)) = cO
	cP = aY + 8
	if cO != 200 {
		B = cP
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(P)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+1456)) = e8
	*(*int32)(unsafe.Add(a, uint32(P)+156)) = j
	B = cP
	goto p
o:
	a4 = ag
	goto E
ba:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	cR = a0 + 8
	cS = a0 + 40
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(fa) < uint32(cS) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cS
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ | j
	fb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cT = fb + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cT
	if cT != 200 {
		ag = cR
		goto o
	}
	a3 = Q
	c1 = cR
	goto bd
be:
	a4 = 0
	goto E
n:
	m.StepsLeft = b - 1
	fl = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	ag = fl
	goto o
bb:
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	*(*int32)(unsafe.Add(a, uint32(a1))) = aZ | j
	fh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cW = fh + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cW
	if cW == 200 {
		c0 = cU
		goto bc
	}
	ag = cU
	goto o
Q:
	t = 0
	goto b
S:
	c3 = a5 + c2
	goto T
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dT, c, dU, h, dV, bH, dW, d, bI, dX, bJ, bK, dY, dZ, d0, d1 int32
	var d2, d3, d4, H, d5, i, d6, d7, d8, n, d9, bL, ea, as, bM, bN int32
	var bO, eb, bP, V, at, W, X, bQ, au, ec, ed, av, ee, bR, bS, bT int32
	var bU, bV, aw, bW, ax, bX, bY, ay, bZ, Y, az, aA, ef, eg, aB, eh int32
	var b0, b1, aC, b2, aD, b3, r, s, ei, b4, I, J, A, ej, ek, el int32
	var em, en, eo, ep, eq, er, aE, aF, b5, es, et, eu, b6, ev, b7, aG int32
	var aH, b8, ew, aI, b9, Z, K, ca, cb, cc, ex, ey, cd, ce, ez, aJ int32
	var eA, eB, cf, eC, aa, cg, ch, eD, ci, cj, ck, eE, cl, eF, eG, eH int32
	var eI, e, L, cm, cn, eJ, eK, N, aK, co, aL, eL, B, aM, cp, cq int32
	var eM, aN, eN, cr, eO, aO, eP, cs, ct, eQ, O, eR, eS, eT, eU, ab int32
	var eV, eW, eX, eY, eZ, e0, cu, e1, e2, e3, ac, e4, j, e5, e6, e7 int32
	var o, e8, cv, e9, aP, cw, cx, cy, fa, cz, ad, aQ, ae, af, cA, aR int32
	var fb, fc, aS, fd, cB, cC, cD, cE, cF, aT, cG, aU, cH, cI, aV, cJ int32
	var ag, aW, aX, fe, ff, aY, fg, cK, cL, aZ, cM, a0, cN, t, u, fh int32
	var cO, P, cP, a1, fi, a2, fj, a3, a4, fk, fl, v, a5, fm, fn, cQ int32
	var fo, fp, fq, fr, C, fs, ah, ft, k, fu, fv, fw, p, fx, cR, fy int32
	var a6, cS, cT, cU, fz, cV, ai, a7, aj, ak, cW, a8, fA, fB, a9, fC int32
	var cX, cY, cZ, c0, c1, ba, c2, bb, c3, c4, bc, c5, al, bd, be, fD int32
	var fE, bf, fF, c6, c7, bg, c8, bh, c9, w, x, fG, da, Q, db, bi int32
	var fH, bj, fI, bk, bl, fJ, fK, am, fL, dc, dd, fM, fN, fO, de, df int32
	var fP, fQ, fR, fS, fT, fU, dg, fV, fW, fX, fY, D, fZ, an, f0, l int32
	var f1, f2, f3, q, f4, dh, f5, bm, di, dj, dk, f6, dl, ao, bn, ap int32
	var aq, dm, bo, f7, f8, bp, f9, dn, do, dp, dq, dr, bq, ds, br, dt int32
	var du, bs, dv, ar, bt, bu, ga, gb, bv, gc, dw, dx, bw, dy, bx, dz int32
	var y, z, gd, dA, R, dB, by, ge, bz, gf, bA, bB, gg, gh, gi, gj int32
	var gk, gl, gm, f, S, dC, dD, gn, gp, T, bC, dE, bD, gq, E, bE int32
	var dF, dG, gr, bF, gs, dH, gt, bG, gu, dI, dJ, gv, U, gw, gx, g int32
	var gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, dK, dL, dM, dN, dO, dP, F, gH, gI, gJ, gK int64
	var gL, gM, dQ, gN, gO, gP, gQ, gR, dR, gS, gT, gU, gV, gW, dS, G int64
	dT = m.G0
	c = dT - 176
	m.G0 = c
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dU
	h = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bH = c + 132
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(dW+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = h
	bI = c + 120
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bI
	dX = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bH
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	bK = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	dY = *(*int32)(unsafe.Add(a, uint32(bK+52)))
	if bJ != dY {
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if d1 != 25511584 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+32)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+43)))
	if d4&4 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 144
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bI
	d5 = m.G0
	i = d5 - 16
	m.G0 = i
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d8)+656))
	if n == H {
		I = H
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+140))
	if d9 == 0 {
		I = H
		goto h
	}
	bL = i + 8
	m.StepsLeft = b - 1
	ea = Fn1424(m, d, bL)
	a = m.M
	b = m.StepsLeft
	if ea == 0 {
		I = H
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+136))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	if as != 0 {
		goto K
	}
	bN = 0
L:
	bO = -2
	eb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bP = eb * -1640531527
	if uint32(bP) <= 1 {
		goto M
	}
	V = bP & bO
N:
	at = int32(uint32(V) >> (uint(bM) % 32))
	W = as + bN<<2 + at*24
	X = as + at<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if bQ == 0 {
		r = X
		s = W
		goto b
	}
	if bQ&-2 != V {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if au == d {
		r = X
		s = W
		goto b
	}
	if au == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ec = Fn1424(m, au, i)
	a = m.M
	b = m.StepsLeft
	if ec == 0 {
		goto i
	}
	gC = *(*int64)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	ed = Fn1423(m, d, bL)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto O
	}
	gD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if gC == gD {
		r = X
		s = W
		goto b
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(n)+136))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	bR = 32 - ee
	if av != 0 {
		goto P
	}
	bS = 0
Q:
	bT = 2
	bU = -1
	bV = int32(int64(bU<<(uint(bR)%32)) ^ int64(bU))
	aw = bV & (at + 1)
	bW = av + bS<<(uint(bT)%32) + aw*24
	ax = av + aw<<(uint(bT)%32)
	bX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bX == 0 {
		r = ax
		s = bW
		goto b
	}
	bY = aw
	ay = ax
	bZ = bX
	Y = bW
	az = 2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ&-2 != V {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aA == d {
		r = ay
		s = Y
		goto b
	}
	if aA == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ef = Fn1424(m, aA, i)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto j
	}
	gE = *(*int64)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	eg = Fn1423(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto S
	}
	gF = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if gE == gF {
		r = ay
		s = Y
		goto b
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+136))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	if aB != 0 {
		goto T
	}
	b0 = 0
U:
	b1 = 2
	aC = (bY + az) & bV
	b2 = aB + b0<<(uint(b1)%32) + aC*24
	aD = aB + aC<<(uint(b1)%32)
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b3 != 0 {
		bY = aC
		ay = aD
		bZ = b3
		Y = b2
		az = az + 1
		goto R
	}
	r = aD
	s = b2
b:
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1 < uint32(ei) {
		goto V
	}
	b4 = 0
W:
	I = b4
h:
	m.G0 = i + 16
	if I != 0 {
		goto X
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if eu != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8402929
	m.StepsLeft = b - 1
	Fn11038(m, l1, 498, c, 1)
	a = m.M
	b = m.StepsLeft
	ab = 0
k:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	g = ab
a:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+120))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	m.G0 = c + 176
	m.StepsLeft = b
	return g
Y:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8585836
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eX = *(*int32)(unsafe.Add(a, uint32(bK+436)))
	if bJ != eX {
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if e0 != 25511584 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d+24)))
	gI = *(*int64)(unsafe.Add(a, uint32(cu+16)))
	if gI&7 == 1 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(cu+32)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+42)))
	if e2&2 != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1 + 52
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = e3
	ac = 0
	e4 = m.G0
	j = e4 - 16
	m.G0 = j
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e7)+656))
	if o == ac {
		P = ac
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if e8 == 0 {
		P = ac
		goto l
	}
	cv = j + 8
	m.StepsLeft = b - 1
	e9 = Fn1424(m, d, cv)
	a = m.M
	b = m.StepsLeft
	if e9 == 0 {
		P = ac
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+136))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	if aP != 0 {
		goto Z
	}
	cx = 0
aa:
	cy = -2
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cz = fa * -1640531527
	if uint32(cz) <= 1 {
		goto ab
	}
	ad = cz & cy
ac:
	aQ = int32(uint32(ad) >> (uint(cw) % 32))
	ae = aP + cx<<2 + aQ*24
	af = aP + aQ<<2
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if cA == 0 {
		t = af
		u = ae
		goto c
	}
	if cA&-2 != ad {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aR == d {
		t = af
		u = ae
		goto c
	}
	if aR == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	fb = Fn1424(m, aR, j)
	a = m.M
	b = m.StepsLeft
	if fb == 0 {
		goto m
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	fc = Fn1423(m, d, cv)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		goto ad
	}
	gK = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if gJ == gK {
		t = af
		u = ae
		goto c
	}
m:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+136))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	cB = 32 - fd
	if aS != 0 {
		goto ae
	}
	cC = 0
af:
	cD = 2
	cE = -1
	cF = int32(int64(cE<<(uint(cB)%32)) ^ int64(cE))
	aT = cF & (aQ + 1)
	cG = aS + cC<<(uint(cD)%32) + aT*24
	aU = aS + aT<<(uint(cD)%32)
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cH == 0 {
		t = aU
		u = cG
		goto c
	}
	cI = aT
	aV = aU
	cJ = cH
	ag = cG
	aW = 2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ&-2 != ad {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aX == d {
		t = aV
		u = ag
		goto c
	}
	if aX == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	fe = Fn1424(m, aX, j)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto n
	}
	gL = *(*int64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ff = Fn1423(m, d, j+8)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto ah
	}
	gM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if gL == gM {
		t = aV
		u = ag
		goto c
	}
n:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+136))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	if aY != 0 {
		goto ai
	}
	cK = 0
aj:
	cL = 2
	aZ = (cI + aW) & cF
	cM = aY + cK<<(uint(cL)%32) + aZ*24
	a0 = aY + aZ<<(uint(cL)%32)
	cN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cN != 0 {
		cI = aZ
		aV = a0
		cJ = cN
		ag = cM
		aW = aW + 1
		goto ag
	}
	t = a0
	u = cM
c:
	fh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1 < uint32(fh) {
		goto ak
	}
	cO = 0
al:
	P = cO
l:
	m.G0 = j + 16
	if P != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8402929
	m.StepsLeft = b - 1
	Fn11038(m, l1, 498, c+112, 1)
	a = m.M
	b = m.StepsLeft
	a4 = 0
B:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+160))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	g = a4
	goto a
A:
	b6 = c + 152
	ev = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = ev + 16
	dK = *(*int64)(unsafe.Add(a, uint32(b7)))
	if dK&4294967264 == 0 {
		goto an
	}
	aG = b7
	aH = 16
	b8 = 0
	dL = dK
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aI = ew + aH
	dM = *(*int64)(unsafe.Add(a, uint32(aI)))
	if dM&-4294967296 != -506806140928 {
		aa = aI
		goto o
	}
	b9 = base.I32_wrap_i64(dM)
	if uint32(b9) < 15 {
		aa = aI
		goto o
	}
	if dL&16 == 0 {
		goto ap
	}
	Z = b9 - 14
	K = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cc = 48
	if cb&cc == cc {
		goto aq
	}
	cd = 1023
	ce = int32(uint32(cb)>>11) & cd
	if ce != cd {
		aJ = ce
		goto C
	}
	m.StepsLeft = b - 1
	ez = Fn1125(m, ca)
	a = m.M
	b = m.StepsLeft
	aJ = ez
C:
	if uint32(aJ) <= uint32(Z) {
		goto ar
	}
	eA = *(*int32)(unsafe.Add(a, uint32(K)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	cf = int32(uint32(eB)>>6) & 31
	if uint32(Z) < uint32(cf) {
		goto as
	}
	eC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aa = eC + (Z-cf)<<3
o:
	dN = *(*int64)(unsafe.Add(a, uint32(aa)))
	dO = dN & -4294967296
	cg = base.B2i32(dO == -506806140928)
	if cg&base.B2i32(base.I32_wrap_i64(dN) != 9) != 0 {
		goto at
	}
	if dO != -506806140928 {
		goto au
	}
av:
	cj = cg
aw:
	if cj != 0 {
		goto ax
	}
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+152)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gH | -498216206336
	ab = 1
	goto k
S:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bN = int32(1) << (uint(32-bM) % 32)
	goto L
M:
	V = bO
	goto N
P:
	bS = int32(1) << (uint(bR) % 32)
	goto Q
T:
	b0 = int32(1) << (uint(32-eh) % 32)
	goto U
V:
	b4 = s + 8
	goto W
X:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	A = J & -4
	switch J & 3 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	ep = *(*int32)(unsafe.Add(a, uint32(A)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = J
	er = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aE = c + 168
	aF = er
D:
	m.StepsLeft = b - 1
	b5 = Fn5256(m, l1, aE, aF, c+156)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(c)+160))
	et = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
	if b5 != 0 {
		goto A
	}
	ab = 0
	goto k
az:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	em = *(*int32)(unsafe.Add(a, uint32(A)+60))
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = en
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = em & -4
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = J
	eo = *(*int32)(unsafe.Add(a, uint32(A)+56))
	aE = c + 168
	aF = int32(uint32(eo) >> 7)
	goto D
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(A)+44))
	gG = *(*int64)(unsafe.Add(a, uint32(ej-16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+168)) = uint32(gG)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = J
	el = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = c + 168
	aF = el
	goto D
an:
	cj = 0
	goto aw
at:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(ex-12)))
	aJ = ey
	goto C
as:
	aa = K + Z<<3 + 16
	goto o
au:
	ch = b8 + 1
	eD = *(*int32)(unsafe.Add(a, uint32(b6)))
	ci = eD + 16
	dP = *(*int64)(unsafe.Add(a, uint32(ci)))
	if uint32(ch) < uint32(int32(uint32(base.I32_wrap_i64(dP))>>5)) {
		aG = ci
		aH = aH + 8
		b8 = ch
		dL = dP
		goto ao
	}
	goto av
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	eE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	cl = *(*int32)(unsafe.Add(a, uint32(eE)+52))
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eF
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cl
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+436)))
	if eH == cl {
		goto aA
	}
	eI = m.G0
	e = eI - 32
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(c+168)))
	cm = L & 7
	if cm == 0 {
		goto aB
	}
	cn = 1
	if L&cn != 0 {
		F = base.I64_extend_i32_u(int32(uint32(L)>>(uint(cn)%32))) | -541165879296
		goto p
	}
	if cm != 4 {
		F = -523986010112
		goto p
	}
	F = base.I64_extend_i32_u(L&-8) | -485331304448
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + 52
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eJ
	if F&-4294967296 == -489626271744 {
		N = base.I32_wrap_i64(F)
		goto aC
	}
	m.StepsLeft = b - 1
	eK = Fn5996(m, l1, e+8)
	a = m.M
	b = m.StepsLeft
	N = eK
aC:
	aK = 0
	if N == aK {
		O = aK
		goto E
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if co&16 == 0 {
		goto aD
	}
	B = N
	aM = co
aE:
	cp = B + 8
	cq = aM & 64
	if aM&1024 != 0 {
		goto aF
	}
	eO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cq != 0 {
		goto aG
	}
	aO = eO
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aO
	eP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO + eP<<1
	cs = e + 28
	m.StepsLeft = b - 1
	Fn6418(m, cs, l1, e+20)
	a = m.M
	b = m.StepsLeft
	ct = cs
aI:
	eQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	O = eQ
E:
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	m.G0 = e + 32
	if O == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c+32, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
F:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+160))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	ab = 0
	goto k
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8443122
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c+16, 3)
	a = m.M
	b = m.StepsLeft
	goto F
aB:
	F = base.I64_extend_i32_u(L) | -489626271744
	goto p
aD:
	m.StepsLeft = b - 1
	aL = Fn5955(m, N, l1)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		O = aK
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aL)))
	B = aL
	aM = eL
	goto aE
aF:
	eM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cq != 0 {
		goto aJ
	}
	aN = eM
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aN
	eN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aN + eN
	cr = e + 28
	m.StepsLeft = b - 1
	Fn6424(m, cr, l1, e+20)
	a = m.M
	b = m.StepsLeft
	ct = cr
	goto aI
aJ:
	aN = cp
	goto aK
aG:
	aO = cp
	goto aH
f:
	v = 0
	a5 = c + 128
	m.StepsLeft = b - 1
	fm = Fn6502(m, l1, c+140, a5, l4, 1, l5, c+144)
	a = m.M
	b = m.StepsLeft
	if fm == v {
		g = v
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+144))
	switch fn {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
		goto Y
	}
q:
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(a3))) = dQ
	*(*int64)(unsafe.Add(a, uint32(l5))) = dQ
	a4 = 1
	goto B
aO:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a3 = fj - 8
	goto q
ah:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cx = int32(1) << (uint(32-cw) % 32)
	goto aa
ab:
	ad = cy
	goto ac
ae:
	cC = int32(1) << (uint(cB) % 32)
	goto af
ai:
	cK = int32(1) << (uint(32-fg) % 32)
	goto aj
ak:
	cO = u + 8
	goto al
am:
	cP = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	fi = Fn5150(m, l1, a1, c+168)
	a = m.M
	b = m.StepsLeft
	if fi == cP {
		a4 = cP
		goto B
	}
	a2 = a1 & -4
	switch a1 & 3 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	a3 = a2 + 48
	goto q
aP:
	a3 = a2 - -64
	goto q
aN:
	gi = *(*int32)(unsafe.Add(a, uint32(l4)))
	gj = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+436)))
	if gi == gl {
		goto aQ
	}
	gm = m.G0
	f = gm - 32
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	dC = S & 7
	if dC == 0 {
		goto aR
	}
	dD = 1
	if S&dD != 0 {
		G = base.I64_extend_i32_u(int32(uint32(S)>>(uint(dD)%32))) | -541165879296
		goto r
	}
	if dC != 4 {
		G = -523986010112
		goto r
	}
	G = base.I64_extend_i32_u(S&-8) | -485331304448
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = l1 + 52
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gn
	if G&-4294967296 == -489626271744 {
		T = base.I32_wrap_i64(G)
		goto aS
	}
	m.StepsLeft = b - 1
	gp = Fn5996(m, l1, f+8)
	a = m.M
	b = m.StepsLeft
	T = gp
aS:
	bC = 0
	if T == bC {
		U = bC
		goto G
	}
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if dE&16 == 0 {
		goto aT
	}
	E = T
	bE = dE
aU:
	dF = E + 8
	dG = bE & 64
	if bE&1024 != 0 {
		goto aV
	}
	gt = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dG != 0 {
		goto aW
	}
	bG = gt
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bG
	gu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bG + gu<<1
	dI = f + 28
	m.StepsLeft = b - 1
	Fn6418(m, dI, l1, f+20)
	a = m.M
	b = m.StepsLeft
	dJ = dI
aY:
	gv = *(*int32)(unsafe.Add(a, uint32(dJ)))
	U = gv
G:
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	gx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	m.G0 = f + 32
	if U == 0 {
		g = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = U
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c+96, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	g = v
	goto a
aM:
	am = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = am
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fL
	dc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = base.I64_extend_i32_u(dc) | -498216206336
	dd = c + 168
	fM = *(*int32)(unsafe.Add(a, uint32(dc)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	de = *(*int32)(unsafe.Add(a, uint32(fO)+20))
	if de != 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	fP = Fn6978(m, l1, a5, dd, l4, l5)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	if fP != 0 {
		goto H
	}
	g = v
	goto a
aL:
	cQ = 1
	fo = *(*int32)(unsafe.Add(a, uint32(l4)))
	fp = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[1])))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+436)))
	if fo != fr {
		g = cQ
		goto a
	}
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+4)))
	if gN<<32 != -523986010112 {
		g = cQ
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = -523986010112
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fs
	ah = 0
	ft = m.G0
	k = ft - 16
	m.G0 = k
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	p = *(*int32)(unsafe.Add(a, uint32(fw)+656))
	if p == ah {
		Q = ah
		goto s
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)+140))
	if fx == 0 {
		Q = ah
		goto s
	}
	cR = k + 8
	m.StepsLeft = b - 1
	fy = Fn1424(m, C, cR)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		Q = ah
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+136))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+128)))
	if a6 != 0 {
		goto a1
	}
	cT = 0
a2:
	cU = -2
	fz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cV = fz * -1640531527
	if uint32(cV) <= 1 {
		goto a3
	}
	ai = cV & cU
a4:
	a7 = int32(uint32(ai) >> (uint(cS) % 32))
	aj = a6 + cT<<2 + a7*24
	ak = a6 + a7<<2
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cW == 0 {
		w = ak
		x = aj
		goto d
	}
	if cW&-2 != ai {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a8 == C {
		w = ak
		x = aj
		goto d
	}
	if a8 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	fA = Fn1424(m, a8, k)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		goto t
	}
	gO = *(*int64)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	fB = Fn1423(m, C, cR)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto a5
	}
	gP = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if gO == gP {
		w = ak
		x = aj
		goto d
	}
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+136))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+128)))
	cX = 32 - fC
	if a9 != 0 {
		goto a6
	}
	cY = 0
a7:
	cZ = 2
	c0 = -1
	c1 = int32(int64(c0<<(uint(cX)%32)) ^ int64(c0))
	ba = c1 & (a7 + 1)
	c2 = a9 + cY<<(uint(cZ)%32) + ba*24
	bb = a9 + ba<<(uint(cZ)%32)
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c3 == 0 {
		w = bb
		x = c2
		goto d
	}
	c4 = ba
	bc = bb
	c5 = c3
	al = c2
	bd = 2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5&-2 != ai {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	if be == C {
		w = bc
		x = al
		goto d
	}
	if be == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	fD = Fn1424(m, be, k)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		goto u
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	fE = Fn1423(m, C, k+8)
	a = m.M
	b = m.StepsLeft
	if fE == 0 {
		goto a9
	}
	gR = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if gQ == gR {
		w = bc
		x = al
		goto d
	}
u:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+136))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+128)))
	if bf != 0 {
		goto ba
	}
	c6 = 0
bb:
	c7 = 2
	bg = (c4 + bd) & c1
	c8 = bf + c6<<(uint(c7)%32) + bg*24
	bh = bf + bg<<(uint(c7)%32)
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c9 != 0 {
		c4 = bg
		bc = bh
		c5 = c9
		al = c8
		bd = bd + 1
		goto a8
	}
	w = bh
	x = c8
d:
	fG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1 < uint32(fG) {
		goto bc
	}
	da = 0
bd:
	Q = da
s:
	m.G0 = k + 16
	if Q != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8402929
	m.StepsLeft = b - 1
	Fn11038(m, l1, 498, c+48, 1)
	a = m.M
	b = m.StepsLeft
	bl = 0
I:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	g = bl
	goto a
v:
	dR = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(bk))) = dR
	*(*int64)(unsafe.Add(a, uint32(l5))) = dR
	bl = 1
	goto I
bf:
	fI = *(*int32)(unsafe.Add(a, uint32(bj)+44))
	bk = fI - 8
	goto v
a9:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	cT = int32(1) << (uint(32-cS) % 32)
	goto a2
a3:
	ai = cU
	goto a4
a6:
	cY = int32(1) << (uint(cX) % 32)
	goto a7
ba:
	c6 = int32(1) << (uint(32-fF) % 32)
	goto bb
bc:
	da = x + 8
	goto bd
be:
	db = 0
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	fH = Fn5150(m, l1, bi, c+168)
	a = m.M
	b = m.StepsLeft
	if fH == db {
		bl = db
		goto I
	}
	bj = bi & -4
	switch bi & 3 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	bk = bj + 48
	goto v
bg:
	bk = bj - -64
	goto v
H:
	dg = 1
	fV = *(*int32)(unsafe.Add(a, uint32(l4)))
	fW = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+436)))
	if fV != fY {
		g = dg
		goto a
	}
	gS = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+4)))
	if gS<<32 != -523986010112 {
		g = dg
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = -523986010112
	fZ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fZ
	an = 0
	f0 = m.G0
	l = f0 - 16
	m.G0 = l
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(f3)+656))
	if q == an {
		R = an
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if f4 == 0 {
		R = an
		goto w
	}
	dh = l + 8
	m.StepsLeft = b - 1
	f5 = Fn1424(m, D, dh)
	a = m.M
	b = m.StepsLeft
	if f5 == 0 {
		R = an
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+136))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(q)+128)))
	if bm != 0 {
		goto bh
	}
	dj = 0
bi:
	dk = -2
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dl = f6 * -1640531527
	if uint32(dl) <= 1 {
		goto bj
	}
	ao = dl & dk
bk:
	bn = int32(uint32(ao) >> (uint(di) % 32))
	ap = bm + dj<<2 + bn*24
	aq = bm + bn<<2
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dm == 0 {
		y = aq
		z = ap
		goto e
	}
	if dm&-2 != ao {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bo == D {
		y = aq
		z = ap
		goto e
	}
	if bo == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	f7 = Fn1424(m, bo, l)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		goto x
	}
	gT = *(*int64)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	f8 = Fn1423(m, D, dh)
	a = m.M
	b = m.StepsLeft
	if f8 == 0 {
		goto bl
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if gT == gU {
		y = aq
		z = ap
		goto e
	}
x:
	bp = *(*int32)(unsafe.Add(a, uint32(q)+136))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+128)))
	dn = 32 - f9
	if bp != 0 {
		goto bm
	}
	do = 0
bn:
	dp = 2
	dq = -1
	dr = int32(int64(dq<<(uint(dn)%32)) ^ int64(dq))
	bq = dr & (bn + 1)
	ds = bp + do<<(uint(dp)%32) + bq*24
	br = bp + bq<<(uint(dp)%32)
	dt = *(*int32)(unsafe.Add(a, uint32(br)))
	if dt == 0 {
		y = br
		z = ds
		goto e
	}
	du = bq
	bs = br
	dv = dt
	ar = ds
	bt = 2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dv&-2 != ao {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bu == D {
		y = bs
		z = ar
		goto e
	}
	if bu == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ga = Fn1424(m, bu, l)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		goto y
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	gb = Fn1423(m, D, l+8)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		goto bp
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if gV == gW {
		y = bs
		z = ar
		goto e
	}
y:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+136))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+128)))
	if bv != 0 {
		goto bq
	}
	dw = 0
br:
	dx = 2
	bw = (du + bt) & dr
	dy = bv + dw<<(uint(dx)%32) + bw*24
	bx = bv + bw<<(uint(dx)%32)
	dz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dz != 0 {
		du = bw
		bs = bx
		dv = dz
		ar = dy
		bt = bt + 1
		goto bo
	}
	y = bx
	z = dy
e:
	gd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < uint32(gd) {
		goto bs
	}
	dA = 0
bt:
	R = dA
w:
	m.G0 = l + 16
	if R != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8402929
	m.StepsLeft = b - 1
	Fn11038(m, l1, 498, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	bB = 0
J:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	g = bB
	goto a
bv:
	m.StepsLeft = b - 1
	fS = m.T0[df].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, a5, dd, l4, l5)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(c)+160))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	if fS == 0 {
		g = v
		goto a
	}
	goto H
aZ:
	df = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if df != 0 {
		goto bv
	}
	goto a0
z:
	dS = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(bA))) = dS
	*(*int64)(unsafe.Add(a, uint32(l5))) = dS
	bB = 1
	goto J
bw:
	gf = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bA = gf - 8
	goto z
bp:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dj = int32(1) << (uint(32-di) % 32)
	goto bi
bj:
	ao = dk
	goto bk
bm:
	do = int32(1) << (uint(dn) % 32)
	goto bn
bq:
	dw = int32(1) << (uint(32-gc) % 32)
	goto br
bs:
	dA = z + 8
	goto bt
bu:
	dB = 0
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	ge = Fn5150(m, l1, by, c+168)
	a = m.M
	b = m.StepsLeft
	if ge == dB {
		bB = dB
		goto J
	}
	bz = by & -4
	switch by & 3 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	bA = bz + 48
	goto z
bx:
	bA = bz - -64
	goto z
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8443122
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c+80, 3)
	a = m.M
	b = m.StepsLeft
	g = v
	goto a
aR:
	G = base.I64_extend_i32_u(S) | -489626271744
	goto r
aT:
	m.StepsLeft = b - 1
	bD = Fn5955(m, T, l1)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		U = bC
		goto G
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bD)))
	E = bD
	bE = gq
	goto aU
aV:
	gr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dG != 0 {
		goto by
	}
	bF = gr
bz:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bF
	gs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bF + gs
	dH = f + 28
	m.StepsLeft = b - 1
	Fn6424(m, dH, l1, f+20)
	a = m.M
	b = m.StepsLeft
	dJ = dH
	goto aY
by:
	bF = dF
	goto bz
aW:
	bG = dF
	goto aX
}
func Fn6841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aR, b, w, aS, e, aa, ab, aT, s, aU, aV, aW, aX, aY, f, g int32
	var d, aZ, a0, a1, ac, a2, ad, a3, a4, ae, a5, x, y, a6, a7, a8 int32
	var a9, ba, z, bb, bc, bd, be, af, bf, ag, n, o, ah, ai, bg, bh int32
	var bi, bj, A, bk, bl, bm, aj, bn, ak, bo, bp, al, bq, B, C, br int32
	var bs, bt, bu, bv, D, bw, bx, by, bz, am, bA, an, t, p, E, F int32
	var bB, bC, bD, bE, u, bF, bG, bH, bI, bJ, bK, bL, ao, bM, bN, bO int32
	var ap, bP, aq, bQ, bR, ar, bS, G, H, bT, bU, bV, bW, bX, I, bY int32
	var bZ, b0, b1, as, b2, at, q, r, au, av, b3, b4, b5, b6, J, b7 int32
	var aw, b8, b9, ca, cb, cc, cd, ce, cf, h, cg, ch, ci, cj, ax, K int32
	var ay, az, ck, aA, aB, aC, cl, cm, aD, cn, co, cp, cq, cr, L, v int32
	var cs, ct, aE, N, cu, cv, i, cw, cx, cy, cz, cA, cB, cC, cD, O int32
	var P, Q int32
	var aF, aG, j, R, S, T, k, U, V, W, cE, l, X, Y, Z, aH int64
	var aI, cF, aJ, aK, cG, cH, cI, cJ int64
	var aL, aM, aN, aO, aP, aQ float64
	aR = m.G0
	b = aR - 176
	m.G0 = b
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aF&-4294967296 != -498216206336 {
		goto r
	}
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	aa = base.I32_wrap_i64(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	if aa == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 120 | 4
	aG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 48
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(s)
	f = b + 172
	g = b + 116
	d = b + 96
	m.StepsLeft = c - 1
	aZ = Fn6842(m, l0, f, g, d, b+87)
	a = m.M
	c = m.StepsLeft
	if aZ == s {
		i = s
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if a0 == 1 {
		goto t
	}
u:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(A)
	m.StepsLeft = c - 1
	bk = Fn6842(m, l0, f, g, d, b+86)
	a = m.M
	c = m.StepsLeft
	if bk == A {
		i = A
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	if bl == 1 {
		goto v
	}
w:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+1976))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(u)
	m.StepsLeft = c - 1
	bF = Fn6842(m, l0, f, g, d, b+85)
	a = m.M
	c = m.StepsLeft
	if bF == u {
		i = u
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if bG == 1 {
		goto x
	}
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+2072))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(ao)
	m.StepsLeft = c - 1
	bM = Fn6842(m, l0, f, g, d, b+84)
	a = m.M
	c = m.StepsLeft
	if bM == ao {
		i = u
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if bN == 1 {
		goto z
	}
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+656))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(J)
	m.StepsLeft = c - 1
	b7 = Fn6842(m, l0, f, g, d, b+83)
	a = m.M
	c = m.StepsLeft
	if b7 == J {
		i = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if b9 != 1 {
		goto i
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aI = aH & -4294967296
	if aI == -523986010112 {
		goto i
	}
	if aI != -498216206336 {
		goto B
	}
	m.StepsLeft = c - 1
	ca = Fn6843(m, l0, base.I32_wrap_i64(aH), 8457766)
	a = m.M
	c = m.StepsLeft
	if ca&1 != 0 {
		N = 0
		goto j
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(cF)
i:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+1636))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(ce)
	m.StepsLeft = c - 1
	cf = Fn6842(m, l0, f, g, d, b+67)
	a = m.M
	c = m.StepsLeft
	if cf != 0 {
		goto C
	}
	aE = aw
D:
	N = aE
j:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	i = N
a:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	O = cD
	P = i
	Q = cC
k:
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	m.G0 = b + 176
	m.StepsLeft = c
	return P
r:
	m.StepsLeft = c - 1
	w = Fn6416(m, l0, 1, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto E
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 164
	O = aS
	P = 0
	Q = l0 + 12
	goto k
E:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	m.StepsLeft = c - 1
	Fn11038(m, l0, 57, b+32, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	goto F
s:
	O = ab
	P = 0
	Q = e
	goto k
t:
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	R = j & -4294967296
	if R != -541165879296 {
		goto G
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	ad = a2 & -13
	if base.I32_wrap_i64(j) != 0 {
		o = ad
		goto b
	}
	n = ad
e:
	ah = n
	ai = 4
H:
	bg = ai | ah
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bg)
	goto u
b:
	ah = o
	ai = 12
	goto H
I:
	if j&-17179869184 == -532575944704 {
		goto J
	}
	if uint64(j) <= 18446743528248705023 {
		goto K
	}
	if R == -485331304448 {
		goto L
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	T = S & -4294967296
	if T != -493921239040 {
		goto M
	}
N:
	be = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S))+4))
	af = base.B2i32(be != 0)
O:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	ag = bf & -13
	if af != 0 {
		o = ag
		goto b
	}
	n = ag
	goto e
G:
	if R != -515396075520 {
		goto I
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	ac = a1 & -13
	if base.I32_wrap_i64(j) != 0 {
		o = ac
		goto b
	}
	n = ac
	goto e
J:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	n = a3 & -13
	goto e
K:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	ae = a4 & -13
	aL = base.F64_reinterpret_i64(j)
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 0 {
		o = ae
		goto b
	}
	n = ae
	goto e
L:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	o = a5 & -13
	goto b
P:
	x = base.I32_wrap_i64(S)
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if a6&48 != 0 {
		z = y
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 != 25437567 {
		z = y
		goto l
	}
	m.StepsLeft = c - 1
	a9 = Fn5119(m, x)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	z = ba
l:
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	af = base.B2i32(bd&64 == 0)
	goto O
M:
	if T == -489626271744 {
		goto N
	}
	if T == -498216206336 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k = *(*int64)(unsafe.Add(a, uint32(b)+96))
	U = k & -4294967296
	if U != -541165879296 {
		goto Q
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	ak = bn & -4
	if base.I32_wrap_i64(k) != 0 {
		p = ak
		goto c
	}
	t = ak
g:
	E = t
	F = 1
m:
	bB = E | F
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bB)
	goto w
c:
	E = p
	F = 3
	goto m
R:
	if k&-17179869184 == -532575944704 {
		goto S
	}
	if uint64(k) <= 18446743528248705023 {
		goto T
	}
	if U == -485331304448 {
		goto U
	}
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	W = V & -4294967296
	if W != -493921239040 {
		goto V
	}
W:
	bz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V))+4))
	am = base.B2i32(bz != 0)
X:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	an = bA & -4
	if am != 0 {
		p = an
		goto c
	}
	t = an
	goto g
Q:
	if U != -515396075520 {
		goto R
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	aj = bm & -4
	if base.I32_wrap_i64(k) != 0 {
		p = aj
		goto c
	}
	t = aj
	goto g
S:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	t = bo & -4
	goto g
T:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	al = bp & -4
	aN = base.F64_reinterpret_i64(k)
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 0 {
		p = al
		goto c
	}
	E = al
	F = 1
	goto m
U:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	p = bq & -4
	goto c
Y:
	B = base.I32_wrap_i64(V)
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if br&48 != 0 {
		D = C
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 25437567 {
		D = C
		goto n
	}
	m.StepsLeft = c - 1
	bu = Fn5119(m, B)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	D = bv
n:
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	am = base.B2i32(by&64 == 0)
	goto X
V:
	if W == -489626271744 {
		goto W
	}
	if W == -498216206336 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	bI = bH | 64
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bI)
	goto y
z:
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	X = l & -4294967296
	if X != -541165879296 {
		goto Z
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	aq = bP & -49
	if base.I32_wrap_i64(l) != 0 {
		r = aq
		goto d
	}
	q = aq
f:
	au = q
	av = 16
aa:
	b3 = av | au
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(b3)
	goto A
d:
	au = r
	av = 48
	goto aa
ab:
	if l&-17179869184 == -532575944704 {
		goto ac
	}
	if uint64(l) <= 18446743528248705023 {
		goto ad
	}
	if X == -485331304448 {
		goto ae
	}
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	Z = Y & -4294967296
	if Z != -493921239040 {
		goto af
	}
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y))+4))
	as = base.B2i32(b1 != 0)
ah:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	at = b2 & -49
	if as != 0 {
		r = at
		goto d
	}
	q = at
	goto f
Z:
	if X != -515396075520 {
		goto ab
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	ap = bO & -49
	if base.I32_wrap_i64(l) != 0 {
		r = ap
		goto d
	}
	q = ap
	goto f
ac:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	q = bQ & -49
	goto f
ad:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	ar = bR & -49
	aP = base.F64_reinterpret_i64(l)
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 0 {
		r = ar
		goto d
	}
	q = ar
	goto f
ae:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	r = bS & -49
	goto d
ai:
	G = base.I32_wrap_i64(Y)
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if bT&48 != 0 {
		I = H
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if bV != 25437567 {
		I = H
		goto o
	}
	m.StepsLeft = c - 1
	bW = Fn5119(m, G)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	I = bX
o:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+4)))
	as = base.B2i32(b0&64 == 0)
	goto ah
af:
	if Z == -489626271744 {
		goto ag
	}
	if Z == -498216206336 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8457766
	m.StepsLeft = c - 1
	Fn11038(m, l0, 67, b, 1)
	a = m.M
	c = m.StepsLeft
	N = 0
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if ch == 1 {
		goto aj
	}
	K = h
	ay = h
ak:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if az|K&1 != 0 {
		aA = K
		aB = ay
		aC = az
		goto p
	}
q:
	L = b + 136
	cH = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cJ
	v = 1
h:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aE = v
	goto D
al:
	if aC&1 != 0 {
		goto am
	}
an:
	if aA&1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	cr = cq | 256
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(cr)
	goto q
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8457317
	m.StepsLeft = c - 1
	Fn11038(m, l0, 67, b+16, 1)
	a = m.M
	c = m.StepsLeft
	v = h
	goto h
p:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if cl == 0 {
		goto ap
	}
aq:
	aD = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 61, aD, 1)
	a = m.M
	c = m.StepsLeft
	v = aD
	goto h
ar:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	aA = 1
	aB = h
	aC = ck
	goto p
aj:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aK = aJ & -4294967296
	if aK == -523986010112 {
		goto ar
	}
	if aK != -498216206336 {
		goto ao
	}
	m.StepsLeft = c - 1
	ci = Fn6843(m, l0, base.I32_wrap_i64(aJ), 8457317)
	a = m.M
	c = m.StepsLeft
	if ci&1 != 0 {
		v = h
		goto h
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ax = base.I32_wrap_i64(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	K = cj
	ay = ax
	goto ak
ap:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if cm&1 == 0 {
		goto al
	}
	goto aq
am:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cn
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	cp = co | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(cp)
	goto an
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bH, b, I, bI, bJ, bK, aq, ar, bL, as, at, bM, au, j, g, z int32
	var av, bN, bO, aw, bP, ax, ay, bQ, az, J, bR, aA, p, aB, bS, bT int32
	var K, aC, aD, bU, bV, r, s, bW, d, A, bX, k, e, bY, aE, bZ int32
	var aF, i, b0, b1, aG, aH, h, aI, q, b2, b3, aJ, b4, b5, b6, b7 int32
	var o, aK, B, b8, b9, aL, ca, cb, cc, cd, ce, cf, cg, ch, ci, t int32
	var aM, aN, aO, L, cj, aP, ck, u, cl, N, cm, v, aQ, aR, aS, O int32
	var aT, cn, co, aU, aV, cp, P, aW, C, aX, aY, Q, R, aZ, a0, cq int32
	var a1, a2, a3, a4, a5, S, a6, T, U, a7, a8, a9, ba, cr, bb, bc int32
	var bd, V, be, w, x, W, bf, cs, ct, X, bg, cu, cv, cw, Y, Z int32
	var bh, cx, aa, cy, ab, bi, ac, cz, ad, bj, bk, cA, cB, cC, cD, cE int32
	var cF, cG, cH, ae, cI, f, cJ, cK, cL, cM, cN, cO, cP, cQ, bl, cR int32
	var bm, bn, bo, bp, bq, br, l, n, D, af, cS, bs, cT, cU, ag, ah int32
	var E, cV, cW, cX, bt, cY, F, G, cZ, c0, c1, c2, c3, bu, ai, c4 int32
	var c5, H, c6, c7, bv, c8, c9, da, db, dc, bw, dd, de, df, bx, aj int32
	var ak, by, dg, dh, di, dj, dk, bz, al, dl, bA, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, y, dw, dx, dy, bB, dz, dA, dB, dC, dD, am int32
	var dE, dF, bC int32
	var an, bD, dG, ao, bE, bF, dH, bG, ap int64
	bH = m.G0
	b = bH - 48
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aq = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if aq == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	bL = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	bC = bL
J:
	m.G0 = b + 48
	m.StepsLeft = c
	return bC
K:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	as = 12
	at = l0 + as
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	au = b + as
	j = I
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g&1 != 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if base.B2i32(uint32(az) < 25493792)|base.B2i32(25494656 <= uint32(az)) != 0 {
		d = g
		A = ay
		goto m
	}
	if g&6 != 0 {
		r = g
		s = j
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if J == 0 {
		r = g
		s = j
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA&64 != 0 {
		goto N
	}
	p = bR
O:
	aB = aA & 1024
	if aB != 0 {
		goto P
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	K = bT
Q:
	if uint32((K-48)&65535) < 10 {
		goto n
	}
	aC = K & 65535
	switch aC - 73 {
	case 0, 5:
		goto n
	case 1, 2, 3, 4:
		r = g
		s = j
		goto e
	default:
	}
	if aC != 45 {
		r = g
		s = j
		goto e
	}
n:
	if aB != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + J<<1
	m.StepsLeft = c - 1
	Fn6193(m, b+16, b+32)
	a = m.M
	c = m.StepsLeft
S:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bU != 0 {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = bV
	s = aD
e:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	d = r
	A = bW
m:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = bX & 15
	if k == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bY&64 == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aE == 0 {
		goto U
	}
	i = aE
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != b0 {
		goto W
	}
	aG = i
X:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 0 {
		Y = aH
		goto p
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bt = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if bt == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if cY == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if F != 0 {
		goto Y
	}
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	H = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+792))
	*(*int32)(unsafe.Add(a, uint32(H)+792)) = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c7
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bv)
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+16))
	m.StepsLeft = c - 1
	bw = m.T0[dc].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, au, l2, b+32)
	a = m.M
	c = m.StepsLeft
	if bw == bv {
		goto i
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if dd != 0 {
		goto aa
	}
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(de)
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ai
	if ai != 0 {
		goto ab
	}
	bA = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bA
	if al != 0 {
		goto ad
	}
ae:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dn)+1152)) = do
	if bw != 0 {
		goto f
	}
	am = 0
r:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	bC = am
	goto J
s:
	am = 1
	goto r
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto s
t:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	if ds != 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	y = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if y == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bB = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	if bB == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dz == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dA
	m.StepsLeft = c - 1
	dB = Fn6853(m, l0, b+24, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	am = dB
	goto r
q:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(dr)
	goto t
w:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dq
	goto s
f:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if dp == 0 {
		goto t
	}
	goto w
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(ah)
	goto w
x:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cS&8 != 0 {
		goto ag
	}
	cU = *(*int32)(unsafe.Add(a, uint32(D+af<<2)+44))
	ag = cU
	ah = 1
	goto j
a:
	D = l
	af = n
	goto x
y:
	l = br
	n = 1
	goto a
z:
	l = bq
	n = 2
	goto a
A:
	l = bp
	n = 3
	goto a
B:
	l = bo
	n = 4
	goto a
C:
	l = bn
	n = 5
	goto a
D:
	l = bm
	n = 6
	goto a
ah:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cR = 512
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(cR)
	goto f
o:
	bk = 0
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cA == d {
		l = e
		n = bk
		goto a
	}
	if k == 1 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cB == d {
		br = e
		goto y
	}
	if uint32(k) < 3 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cC == d {
		bq = e
		goto z
	}
	if k == 3 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cD == d {
		bp = e
		goto A
	}
	if uint32(k) < 5 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cE == d {
		bo = e
		goto B
	}
	if k == 5 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cF == d {
		bn = e
		goto C
	}
	if uint32(k) < 7 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cG == d {
		bm = e
		goto D
	}
	if k == 7 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cH == d {
		bl = e
		goto ai
	}
b:
	ae = e
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cI&16 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cJ == d {
		l = f
		n = bk
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cK == d {
		br = f
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cL == d {
		bq = f
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cM == d {
		bp = f
		goto A
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cN == d {
		bo = f
		goto B
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cO == d {
		bn = f
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cP == d {
		bm = f
		goto D
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cQ != d {
		ae = f
		goto aj
	}
	bl = f
ai:
	l = bl
	n = 7
	goto a
F:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= cx {
		goto ak
	}
al:
	goto o
p:
	Z = Y & -8
	if Z == 0 {
		goto d
	}
	bh = Y & 7
	if base.B2i32(Z == e)&base.B2i32(uint32(k) <= uint32(bh)) != 0 {
		goto d
	}
	D = Z
	af = bh
	goto x
am:
	N = b + 16
	cm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if cm == 0 {
		goto an
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aR = 32 - aQ
	if v != 0 {
		goto ao
	}
	aS = 0
ap:
	O = v + aS<<2
	aT = d & 7
	if aT != 0 {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = 192
	if co&aU == aU {
		goto ar
	}
	aV = 20
as:
	cp = *(*int32)(unsafe.Add(a, uint32(d+aV)))
	P = cp
G:
	aW = P * -1640531527
	if uint32(aW) <= 1 {
		goto at
	}
	C = aW & -2
au:
	aX = int32(uint32(C) >> (uint(aQ) % 32))
	aY = aX << 2
	Q = O + aY
	R = aY + v
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aZ == 0 {
		w = Q
		x = R
		goto g
	}
	if C == aZ&-2 {
		goto av
	}
aw:
	a1 = -1
	a2 = int32(int64(a1<<(uint(aR)%32)) ^ int64(a1))
	a3 = a2 & (aX + 1)
	a4 = a3 << 2
	a5 = O + a4
	S = a4 + v
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a6 == 0 {
		w = a5
		x = S
		goto g
	}
	T = 2
	U = a5
	a7 = a6
	a8 = S
	a9 = a3
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C == a7&-2 {
		goto ay
	}
az:
	bb = (T + a9) & a2
	bc = bb << 2
	bd = O + bc
	V = bc + v
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if be != 0 {
		T = T + 1
		U = bd
		a7 = be
		a8 = V
		a9 = bb
		goto ax
	}
	w = bd
	x = V
g:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N))) = w
aA:
	dH = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dH
	bG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	W = 0
	bf = base.I32_wrap_i64(bG)
	if bf == W {
		X = W
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bG)>>32)))))
	if uint32(cs) < 2 {
		X = W
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)))
	X = ct
H:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if uint32(cv) < 2 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	Y = cw
	goto p
I:
	aI = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if aI != 0 {
		u = aI
		goto h
	}
	q = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 != 0 {
		o = q
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if bE&-4294967296 == -515396075520 {
		o = q
		goto c
	}
	aJ = base.I32_wrap_i64(bE)
	if aJ == 0 {
		o = q
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(aJ+40)))
	if base.B2i32(bF&8 == 0) == 0 {
		goto aB
	}
	if bF&16 == 0 {
		o = q
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if b4 != 0 {
		o = q
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if b5 != 0 {
		o = q
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if b6 != 0 {
		o = 1
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	o = base.B2i32(b7 != 0)
c:
	aK = o
aC:
	if aK != 0 {
		goto E
	}
	B = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8-16))))
	if b9&8 == B {
		u = B
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc != 25489056 {
		u = B
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if cd == 0 {
		u = B
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ce)+8))))
	cg = *(*int32)(unsafe.Add(a, uint32(h+32)))
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	t = *(*int32)(unsafe.Add(a, uint32(ci)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) != 0 {
		goto aD
	}
	aM = 25494368
	if uint32(t) < uint32(aM) {
		goto aE
	}
	aN = aM
aF:
	if uint32(t) < 25494080 {
		goto aG
	}
	aO = aN
aH:
	L = base.I32_div_s(t-aO, int32(24))
	if base.B2i32(14 < uint32(L))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(L)%32))&1 == 0) != 0 {
		goto aI
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[67])))
	aP = cj
aJ:
	ck = base.I32_div_u_s(cf-cg, aP)
	u = ck
h:
	if uint64(base.I64_extend_i32_u(u)) <= uint64(ao) {
		goto E
	}
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(ao)
	cl = 4
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(cl)
	goto f
T:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	h = aD
	ao = dG
	goto I
M:
	z = int32(uint32(g) >> 1)
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(av-12)))
	if uint32(bN) <= uint32(z) {
		goto aK
	}
	an = *(*int64)(unsafe.Add(a, uint32(av+z<<3)))
	bO = base.B2i32(an&-4294967296 == -506806140928)
	if bO&base.B2i32(base.I32_wrap_i64(an) != 1) != 0 {
		goto ah
	}
	if an&-4294967296 != -506806140928 {
		ag = z
		ah = 3
		goto j
	}
aK:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(bP)))
	if base.B2i32(uint32(ax) < 25493792)|base.B2i32(25494656 <= uint32(ax)) != 0 {
		d = g
		A = aw
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	bD = base.I64_extend_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	h = j
	ao = bD
	goto I
N:
	p = g + 8
	goto O
P:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = bS
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + J
	m.StepsLeft = c - 1
	Fn6195(m, b+16, b+40)
	a = m.M
	c = m.StepsLeft
	goto S
U:
	m.StepsLeft = c - 1
	bZ = Fn5470(m, e, l0)
	a = m.M
	c = m.StepsLeft
	if bZ == 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aF == 0 {
		goto F
	}
	i = aF
	goto V
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b1 != d {
		goto am
	}
	aG = i + 8
	goto X
aB:
	aK = 1
	goto aC
aI:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	aP = 1
	goto aJ
aE:
	aN = 25494080
	goto aF
aG:
	aO = 25493792
	goto aH
an:
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	goto aA
ao:
	aS = int32(1) << (uint(aR) % 32)
	goto ap
aq:
	if aT != 4 {
		P = d * -1640531527
		goto G
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	P = cn
	goto G
ar:
	aV = 28
	goto as
at:
	C = -2
	goto au
av:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	cq = *(*int32)(unsafe.Add(a, uint32(a0&-8+a0&7<<2)+4))
	if cq == d {
		w = Q
		x = R
		goto g
	}
	goto aw
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	cr = *(*int32)(unsafe.Add(a, uint32(ba&-8+ba&7<<2)+4))
	if cr == d {
		w = U
		x = a8
		goto g
	}
	goto az
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aa = l0 + 1104
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aa == cy {
		goto aL
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ac = l0 + 1128
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ac == cz {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto al
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ab + 3936
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+3940)) = aa
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ad + 3816
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+3820)) = ac
	goto aO
ag:
	bs = 1
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(D+af<<(uint(bs)%32))+36)))
	ag = cT
	ah = bs
	goto j
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj&1 == 0 {
		goto k
	}
	ak = int32(uint32(aj) >> 1)
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(by-12)))
	if uint32(dg) <= uint32(ak) {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(by+ak<<3)))
	dh = base.B2i32(ap&-4294967296 == -506806140928)
	if dh&base.B2i32(base.I32_wrap_i64(ap) != 1) != 0 {
		goto K
	}
	if ap&-4294967296 == -506806140928 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ak
	di = 3
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(di)
	goto i
aP:
	df = 256
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = F
	goto f
Y:
	G = F
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if E == c0 {
		goto aR
	}
aS:
	bu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bu != 0 {
		G = bu
		goto aQ
	}
	goto Z
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c2 == c3 {
		goto aP
	}
	goto aS
k:
	m.StepsLeft = c - 1
	Fn6985(m, b+40, bx, l0, aj)
	a = m.M
	c = m.StepsLeft
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if dj != 0 {
		goto aT
	}
	bz = 0
aU:
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(bz)
	goto i
aT:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l4))) = dk
	bz = 1
	goto aU
ab:
	dl = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bA = dl
	goto ac
ad:
	dm = *(*int32)(unsafe.Add(a, uint32(al)+792))
	*(*int32)(unsafe.Add(a, uint32(al)+792)) = dm - 1
	goto ae
u:
	goto af
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	j = y
	goto L
}
func Fn6879(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aC, b, d, L, aD, aE, aF, l, j, aG, aH, r, s, N, O int32
	var aI, t, P, aJ, Q, R, S, aK, aL, T, U, V, aM, u, aN, W int32
	var aO, X, v, aP, aQ, aR, w, Y, aS, x, aT, aU, aV, y, n, aW int32
	var aX, Z, aY, aZ, a0, z, a1, o, A, aa, ab, a2, a3, a4, a5, f int32
	var a6, e, a7, ac, ad, a8, a9, ba, ae, bb, bc, bd, af, ag, be, ah int32
	var bf, bg, ai, bh, bi, bj, bk, bl, bm, bn, aj, bo, bp, ak, bq, br int32
	var bs, bt, bu, B, bv, bw, p, bx, al, by, am, bz, C, g, bA, bB int32
	var bC, an, bD, bE, ao, ap, bF, bG, aq, D, bH, ar, bI, as, bJ, at int32
	var E, bK, bL, bM, bN, F, bO, G, au, bP, H, bQ, bR, bS, bT, I int32
	var bU, bV, bW, J, bX, q, bY, av, bZ, aw, ax, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, h int32
	var i, cf, ay, az, aA, aB, K int64
	k = 0
	aC = m.G0
	b = aC - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = d & -1048576
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if aD != 0 {
		goto k
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aW&16 == 0 {
		f = n
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = aX - 16
	cf = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if cf != 1 {
		goto l
	}
	o = n
m:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(A == 25516576)|base.B2i32(A == 25516600) != 0 {
		f = o
		goto c
	}
	aa = A - 16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab&1 != 0 {
		f = o
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o&-1048576)+32))
	m.StepsLeft = c - 1
	a3 = Fn3419(m, a2+996, aa-int32(uint32(ab)>>18)&16376)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3 + a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	f = a5
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(e == 25457472)|base.B2i32(e == 25511584)|(base.B2i32(e == 25358736)|base.B2i32(e == 25377512))|(base.B2i32(e == 25515568)|base.B2i32(e == 25515592)) != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a7&48 == 0 {
		goto a
	}
	if base.B2i32(e != 25454128)&base.B2i32(e != 25454104) == 0 {
		goto n
	}
	if base.B2i32(e == 25377296)|base.B2i32(e == 25377320) == 0 {
		goto o
	}
	K = *(*int64)(unsafe.Add(a, uint32(d+24)))
	if K&-4294967296 == -523986010112 {
		J = 0
		goto d
	}
	if K&4294967295 == 0 {
		J = 0
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+32))
	m.StepsLeft = c - 1
	bW = Fn3419(m, bV+996, base.I32_wrap_i64(K))
	a = m.M
	c = m.StepsLeft
	J = bW
d:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + bX
	q = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if q != 0 {
		goto p
	}
	ax = 0
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + b0
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[26]))))
	h = b1 + (b2 + (b3 + (b4 + (b5 + (b6 + (b7 + (b8 + (b9 + (ca + (cb + (cc + ce)))))))))))
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return base.I64_extend_i32_u(h)
r:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = c - 1
	aF = Fn6878(m, d, aE+5824)
	a = m.M
	c = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[26]))))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aG&16 != 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(u != 25520488)&base.B2i32(u != 25520512) == 0 {
		goto t
	}
	if u != 25520464 {
		h = l
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y-4))))
	if aS&1 == 0 {
		y = k
		goto e
	}
	x = Y - 8
	if x&1048575 != 0 {
		goto u
	}
v:
	aU = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+32))
	m.StepsLeft = c - 1
	aV = Fn3419(m, aU+996, x)
	a = m.M
	c = m.StepsLeft
	y = aV
e:
	h = l + y
	goto b
s:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aH-16)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(s == 25516576)|base.B2i32(s == 25516600) != 0 {
		t = r
		goto f
	}
	N = s - 16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O&1 != 0 {
		t = r
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	t = aI + (int32(uint32(O)>>21) + r)
f:
	P = t<<3 + l
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(Q != 25454128)&base.B2i32(Q != 25454104) != 0 {
		h = P
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+24)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK != 0 {
		goto w
	}
	T = 0
x:
	U = 1
	if uint32(S) <= uint32(U) {
		goto y
	}
	V = S
z:
	h = T + (P + V<<3) + 16
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	T = int32(uint32(int32(uint32(aL)>>5)+31)>>3) & 33554428
	goto x
y:
	V = U
	goto z
t:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(W)+15)))
	if aO != 2 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if X == -1 {
		w = k
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+X)))
	if v&1048575 != 0 {
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+32))
	m.StepsLeft = c - 1
	aR = Fn3419(m, aQ+996, v)
	a = m.M
	c = m.StepsLeft
	w = aR
g:
	h = l + w
	goto b
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v&-1048576)+8)))
	if aP != 2 {
		w = k
		goto g
	}
	goto B
u:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x&-1048576)+8)))
	if aT != 2 {
		y = k
		goto e
	}
	goto v
l:
	aY = *(*int32)(unsafe.Add(a, uint32(n&-1048576)+32))
	m.StepsLeft = c - 1
	aZ = Fn3419(m, aY+996, Z)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ + a0
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a1&16 == 0 {
		f = z
		goto c
	}
	o = z
	goto m
n:
	ac = d + 24
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		goto C
	}
	ag = 0
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + be
	goto a
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+32))
	m.StepsLeft = c - 1
	a9 = Fn3419(m, a8+996, ad)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ae != 0 {
		goto E
	}
	af = 0
F:
	ag = af + a9
	goto D
E:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb&-1048576)+32))
	m.StepsLeft = c - 1
	bd = Fn3419(m, bc+996, ae)
	a = m.M
	c = m.StepsLeft
	af = bd
	goto F
o:
	if e == 25515544 {
		goto G
	}
	ai = 0
	if base.B2i32(base.B2i32(e == 25454080)|base.B2i32(e == 25454032) == ai)&base.B2i32(e != 25454056) == ai {
		goto H
	}
	if base.B2i32(e != 25489032)&base.B2i32(e != 25489056) == 0 {
		goto I
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bu&2 != 0 {
		goto J
	}
	if base.B2i32(e != 25394792)&base.B2i32(e != 25394816) == 0 {
		goto K
	}
	if base.B2i32(e != 25520488)&base.B2i32(e != 25520512) == 0 {
		goto L
	}
	if e != 25520464 {
		goto a
	}
	G = 0
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(au-4))))
	if bP&1 == G {
		I = G
		goto h
	}
	H = au - 8
	if H&1048575 != 0 {
		goto M
	}
N:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR&-1048576)+32))
	m.StepsLeft = c - 1
	bT = Fn3419(m, bS+996, H)
	a = m.M
	c = m.StepsLeft
	I = bT
h:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU + I
	goto a
G:
	ay = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if ay&-4294967296 != -523986010112 {
		goto O
	}
	ah = 0
P:
	m.StepsLeft = c - 1
	bf = m.T0[l1].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + bg
	goto a
O:
	ah = base.I32_wrap_i64(ay)
	goto P
H:
	az = *(*int64)(unsafe.Add(a, uint32(d+40)))
	switch base.I32_wrap_i64(az)&7 - 1 {
	case 0, 6:
		goto Q
	default:
		goto a
	case 3:
	case 4:
		goto R
	}
	if az&8 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + bn
	goto a
R:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk + bl
	goto a
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = c - 1
	bi = m.T0[l1].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + bj
	goto a
I:
	aj = d + 16
	aA = *(*int64)(unsafe.Add(a, uint32(aj)))
	if 18446743528248705023 < uint64(aA) {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aA))+4))))
	ak = base.I32_div_u_s(bo, bp)
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if br != 1 {
		bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt + ak
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs + ak
	goto a
J:
	B = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if B == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bv = m.T0[l1].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	c = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv + bw
	p = *(*int32)(unsafe.Add(a, uint32(B)+920))
	if p != 0 {
		goto S
	}
T:
	goto a
S:
	m.StepsLeft = c - 1
	bx = m.T0[l1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if al == p+20 {
		goto U
	}
	m.StepsLeft = c - 1
	by = m.T0[l1].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	c = m.StepsLeft
	am = by
V:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz + (am + bx)
	goto T
U:
	am = 0
	goto V
K:
	C = 0
	aB = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aB&-4294967296 == -523986010112 {
		D = C
		goto i
	}
	g = base.I32_wrap_i64(aB)
	if g == 0 {
		D = C
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA&-1048576)+32))
	m.StepsLeft = c - 1
	bC = Fn3419(m, bB+996, g)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if an != 0 {
		goto W
	}
	ao = C
X:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if ap != 8 {
		goto Y
	}
	aq = 0
Z:
	D = aq + (ao + bC)
i:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH + D
	goto a
W:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = c - 1
	bE = Fn3419(m, bD+996, an)
	a = m.M
	c = m.StepsLeft
	ao = bE
	goto X
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+64))
	m.StepsLeft = c - 1
	bG = Fn3419(m, bF+996, ap)
	a = m.M
	c = m.StepsLeft
	aq = bG
	goto Z
L:
	ar = 0
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+15)))
	if bJ == 2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + bO
	goto a
aa:
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if at == -1 {
		F = ar
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+at)))
	if E&1048575 != 0 {
		goto ac
	}
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL&-1048576)+32))
	m.StepsLeft = c - 1
	bN = Fn3419(m, bM+996, E)
	a = m.M
	c = m.StepsLeft
	F = bN
j:
	goto ab
ac:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(E&-1048576)+8)))
	if bK != 2 {
		F = ar
		goto j
	}
	goto ad
M:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(H&-1048576)+8)))
	if bQ != 2 {
		I = G
		goto h
	}
	goto N
p:
	m.StepsLeft = c - 1
	bY = m.T0[l1].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	c = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av == q+16 {
		goto ae
	}
	m.StepsLeft = c - 1
	bZ = m.T0[l1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	c = m.StepsLeft
	aw = bZ
af:
	ax = aw + bY
	goto q
ae:
	aw = 0
	goto af
}
func Fn6903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, f, N, O, l, h, P, g, t, u, i, v, j, n, w, x int32
	var o, y, Q, R, z, A, B, C, p, k, q, D, S, T, E, F int32
	var G, H, I, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var c, J, r, d, s, ah, ai, aj, ak, al, K, e int32
	L = m.G0
	f = L - 16
	m.G0 = f
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8586425
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch O - 1 {
	case 0, 1, 2, 4, 6, 7, 8, 9:
		goto h
	case 3, 5:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if l1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if P == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = -2
	u = (base.I32_rotl(l0*-1640531527, int32(5)) ^ l3) * -480352335
	if uint32(u) <= 1 {
		goto k
	}
	i = u & t
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	j = int32(uint32(i) >> (uint(v) % 32))
	n = *(*int32)(unsafe.Add(a, uint32(g+j<<2)))
	if n == 0 {
		goto c
	}
	w = 32 - v
	if g != 0 {
		goto m
	}
	x = 0
n:
	o = g + x<<2
	if n&-2 != i {
		goto d
	}
	y = o + j*12
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q != l0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if R == l3 {
		G = j
		H = n
		goto e
	}
d:
	z = -1
	A = int32(int64(z<<(uint(w)%32)) ^ int64(z))
	B = A & (j + 1)
	C = *(*int32)(unsafe.Add(a, uint32(g+B<<2)))
	if C == 0 {
		goto c
	}
	p = 2
	k = B
	q = C
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q&-2 != i {
		goto f
	}
	D = o + k*12
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if S != l0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if T == l3 {
		G = k
		H = q
		goto e
	}
f:
	E = (p + k) & A
	F = *(*int32)(unsafe.Add(a, uint32(g+E<<2)))
	if F != 0 {
		p = p + 1
		k = E
		q = F
		goto o
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch U {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8586425
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto j
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
k:
	i = t
	goto l
m:
	x = int32(1) << (uint(w) % 32)
	goto n
e:
	if uint32(H) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 23928
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))) = l2
	I = *(*int32)(unsafe.Add(a, uint32(o+G*12)+8))
	if I != 0 {
		e = I
		goto a
	}
	goto c
b:
	J = c<<1 - l3<<16
	if 65536 <= uint32(J) {
		goto A
	}
	r = J
B:
	m.StepsLeft = b - 1
	d = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	aj = Fn6456(m, ai, l3, d, r)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto D
	}
	if l1 != 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
	if K == 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c = int32(uint32(ag) >> 1)
	goto b
z:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8602982
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = ae
	goto b
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = int32(uint32(ad) >> 1)
	goto b
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = ab
	goto b
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c = aa
	goto b
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Y
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = X
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = V
	goto b
A:
	r = 65536
	goto B
C:
	s = 0
	if l1 == s {
		e = s
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	e = s
	goto a
D:
	if l1 != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
F:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	al = Fn6898(m, ak+23928, f+4, d, l2)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
}
func Fn8983(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, bb, bc, bd, ar, as, at, be, y, au, g, d, z, av, A int32
	var aw, ax, bf, B, bg, bh, bi, bj, C, bk, bl, bm, ay, az, aA, bn int32
	var D, aB, k, aC, aD, E, F, G, H, I, J, l, aE, t, aF, aG int32
	var bo, K, bp, bq, br, bs, L, bt, bu, bv, aH, aI, aJ, bw, N, aK int32
	var u, aL, aM, aN, h, O, aO, P, aP, aQ, bx, Q, by, bz, bA, bB int32
	var R, bC, bD, bE, aR, aS, aT, bF, S, aU, n, T, U, V, W, X int32
	var v, i, bG, w, aV, aW, bH, Y, bI, bJ, bK, bL, Z, bM, bN, bO int32
	var aX, aY, aZ, bP, aa, a0, x, a1, a2, a3, ab, j, a4, a5, bQ, ac int32
	var bR, bS, e, bT, bU, a6, bV, a7, o int32
	var a8, bW, c, ad, ae, bX, p, af, ag, bY, q, ah, ai, bZ, r, aj float64
	var ak, b0, s, a9, ba, al float64
	var am, an, ao, ap int64
	f = 0
	a8 = float64(0)
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < aq {
		o = f
		goto b
	}
	if 24 <= uint32(l2) {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bb&1 == 0 {
		goto u
	}
	au = aq
v:
	bW = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	g = au
	c = bW
m:
	if base.F64_gt(l1, c) != 0 {
		goto w
	}
	if base.F64_lt(l1, c) == 0 {
		ab = g
		j = f
		goto d
	}
	if 0 < g {
		goto x
	}
	ao = base.I64_reinterpret_f64(c) & 9223372036854775807
	O = -1
	P = f
	h = O
	aO = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.F64_gt(c, float64(1.838821689216e+17)) != 0 {
		goto z
	}
	if base.F64_lt(c, float64(-1.84303902528e+17)) != 0 {
		goto A
	}
	if 9218868437227405312 < uint64(ao) {
		goto B
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Q = bx
	ah = c
n:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ah
	by = Q&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(by)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bz = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bz)
e:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+28))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, h, l3)
	a = m.M
	b = m.StepsLeft
	ai = float64(0)
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < R {
		n = R
		r = ai
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bC&1 == 0 {
		goto C
	}
	aU = R
D:
	bZ = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	n = aU
	r = bZ
f:
	if base.F64_eq(l1, r) != 0 {
		o = h
		goto b
	}
	if base.F64_gt(l1, r) != 0 {
		goto E
	}
	T = h << 1
	if T == 0 {
		goto c
	}
	if n <= 0 {
		O = T
		P = h
		h = O
		aO = P
		goto y
	}
	U = n
	V = T
	W = h
	ap = ao
o:
	X = U
	v = V
	i = W
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i-v < 2 {
		ab = X
		j = i
		goto d
	}
	if 0 < X {
		e = i
		goto a
	}
	bG = base.I32_div_s(v-i, int32(2))
	w = bG + i
	if base.F64_gt(c, float64(1.838821689216e+17)) != 0 {
		goto G
	}
	if base.F64_lt(c, float64(-1.84303902528e+17)) != 0 {
		goto H
	}
	if 9218868437227405312 < uint64(ap) {
		goto I
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Y = bH
	aj = c
p:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = aj
	bI = Y&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bI)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bJ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bJ)
g:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+28))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, w, l3)
	a = m.M
	b = m.StepsLeft
	ak = float64(0)
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Z {
		x = Z
		s = ak
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bM&1 == 0 {
		goto J
	}
	a0 = Z
K:
	b0 = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	x = a0
	s = b0
h:
	a1 = base.F64_gt(l1, s)
	if a1 != 0 {
		goto L
	}
	a2 = w
M:
	if a1 != 0 {
		goto N
	}
	a3 = v
O:
	if base.F64_ne(l1, s) != 0 {
		X = x
		v = a3
		i = a2
		goto F
	}
	o = w
b:
	m.StepsLeft = b
	return o
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return 0
u:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+124))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ar {
		g = ar
		c = a8
		goto m
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if as&20 == 4 {
		goto P
	}
	at = -12
Q:
	be = at&as | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(be)
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		g = y
		c = a8
		goto m
	}
	au = y
	goto v
P:
	at = -10
	goto Q
a:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, e, l3)
	a = m.M
	b = m.StepsLeft
	a6 = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bV <= a6 {
		goto R
	}
	a7 = a6
S:
	o = a7
	goto b
d:
	if 0 < ab {
		e = j
		goto a
	}
	a9 = float64(1.838821689216e+17)
	if base.F64_gt(c, a9) != 0 {
		goto T
	}
	ba = float64(-1.84303902528e+17)
	if base.F64_lt(c, ba) != 0 {
		goto U
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto V
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	al = c
	ac = bQ
q:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = al
	bR = ac&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bR)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bS = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bS)
	e = j
	goto a
w:
	if 0 < g {
		goto W
	}
	am = base.I64_reinterpret_f64(c) & 9223372036854775807
	z = 1
	A = f
	d = z
	av = A
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.F64_gt(c, float64(1.838821689216e+17)) != 0 {
		goto Y
	}
	if base.F64_lt(c, float64(-1.84303902528e+17)) != 0 {
		goto Z
	}
	if 9218868437227405312 < uint64(am) {
		goto aa
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	B = bf
	ad = c
r:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ad
	bg = B&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bg)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bh = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bh)
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, d, l3)
	a = m.M
	b = m.StepsLeft
	ae = float64(0)
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		k = C
		p = ae
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bk&1 == 0 {
		goto ab
	}
	aB = C
ac:
	bX = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	k = aB
	p = bX
j:
	if base.F64_eq(l1, p) != 0 {
		o = d
		goto b
	}
	if base.F64_lt(l1, p) != 0 {
		goto ad
	}
	if d == 2147483647 {
		goto c
	}
	aC = 2147483647
	aD = d << 1
	if uint32(aC) <= uint32(aD) {
		goto ae
	}
	E = aD
af:
	if k <= 0 {
		z = E
		A = d
		d = z
		av = A
		goto X
	}
	F = k
	G = E
	H = d
	an = am
s:
	I = F
	J = G
	l = H
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = J - l
	if aE < 2 {
		ab = I
		j = l
		goto d
	}
	if 0 < I {
		e = l
		goto a
	}
	t = int32(uint32(aE)>>1) + l
	if base.F64_gt(c, float64(1.838821689216e+17)) != 0 {
		goto ah
	}
	if base.F64_lt(c, float64(-1.84303902528e+17)) != 0 {
		goto ai
	}
	if 9218868437227405312 < uint64(an) {
		goto aj
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	K = bo
	af = c
t:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = af
	bp = K&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bp)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bq = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bq)
k:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+28))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, t, l3)
	a = m.M
	b = m.StepsLeft
	ag = float64(0)
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < L {
		u = L
		q = ag
		goto l
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bt&1 == 0 {
		goto ak
	}
	aK = L
al:
	bY = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	u = aK
	q = bY
l:
	aL = base.F64_lt(l1, q)
	if aL != 0 {
		goto am
	}
	aM = t
an:
	if aL != 0 {
		goto ao
	}
	aN = J
ap:
	if base.F64_ne(l1, q) != 0 {
		I = u
		J = aN
		l = aM
		goto ag
	}
	o = t
	goto b
W:
	F = g
	G = 1
	H = f
	an = base.I64_reinterpret_f64(c) & 9223372036854775807
	goto s
aa:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
Y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aw&16 != 0 {
		B = aw
		ad = float64(1.838821689216e+17)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
Z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ax&16 != 0 {
		B = ax
		ad = float64(-1.84303902528e+17)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
ab:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+124))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ay {
		k = ay
		p = ae
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if az&20 == 4 {
		goto aq
	}
	aA = -12
ar:
	bn = aA&az | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bn)
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		k = D
		p = ae
		goto j
	}
	aB = D
	goto ac
aq:
	aA = -10
	goto ar
ad:
	F = k
	G = d
	H = av
	an = am
	goto s
ae:
	E = aC
	goto af
aj:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
ah:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aF&16 != 0 {
		K = aF
		af = float64(1.838821689216e+17)
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
ai:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aG&16 != 0 {
		K = aG
		af = float64(-1.84303902528e+17)
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
ak:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+124))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aH {
		u = aH
		q = ag
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aI&20 == 4 {
		goto as
	}
	aJ = -12
at:
	bw = aJ&aI | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bw)
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < N {
		u = N
		q = ag
		goto l
	}
	aK = N
	goto al
as:
	aJ = -10
	goto at
am:
	aM = l
	goto an
ao:
	aN = t
	goto ap
x:
	U = g
	V = -1
	W = f
	ap = base.I64_reinterpret_f64(c) & 9223372036854775807
	goto o
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aP&16 != 0 {
		Q = aP
		ah = float64(1.838821689216e+17)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
A:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aQ&16 != 0 {
		Q = aQ
		ah = float64(-1.84303902528e+17)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
C:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+124))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aR {
		n = aR
		r = ai
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aS&20 == 4 {
		goto au
	}
	aT = -12
av:
	bF = aT&aS | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bF)
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < S {
		n = S
		r = ai
		goto f
	}
	aU = S
	goto D
au:
	aT = -10
	goto av
E:
	U = n
	V = h
	W = aO
	ap = ao
	goto o
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aV&16 != 0 {
		Y = aV
		aj = float64(1.838821689216e+17)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
H:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aW&16 != 0 {
		Y = aW
		aj = float64(-1.84303902528e+17)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+124))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aX {
		x = aX
		s = ak
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aY&20 == 4 {
		goto aw
	}
	aZ = -12
ax:
	bP = aZ&aY | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bP)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aa {
		x = aa
		s = ak
		goto h
	}
	a0 = aa
	goto K
aw:
	aZ = -10
	goto ax
L:
	a2 = i
	goto M
N:
	a3 = w
	goto O
V:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = j
	goto a
T:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a4&16 != 0 {
		al = a9
		ac = a4
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = j
	goto a
U:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a5&16 != 0 {
		al = ba
		ac = a5
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = j
	goto a
R:
	a7 = e
	goto S
}
func Fn10047(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aC, co, f, cp, cq, Z, cr, aD, d, cs, b, ct, aE, n, cu, E int32
	var aF, aa, cv, cw, cx, aG, aH, cy, i, cz, F, cA, aI, aJ, cB, cC int32
	var aK, p, P, Q, ab, aL, cD, aM, cE, aN, cF, cG, cH, aO, aP, aQ int32
	var aR, cI, aS, cJ, cK, aT, cL, cM, aU, aV, cN, cO, cP, cQ, cR, cS int32
	var cT, R, cU, cV, aW, aX, cW, cX, aY, aZ, cY, cZ, c0, c1, c2, c3 int32
	var a0, c4, a1, c5, a2, S, c6, o, c7, T, c8, a3, G, ac, x, c9 int32
	var da, ad, db, dc, dd, de, a4, df, a5, dg, y, dh, di, a6, ae, dj int32
	var U, af, dk, a7, dl, ag, ah, dm, r, dn, do, ai, dp, dq, dr, ds int32
	var a8, dt, a9, du, H, dv, aj, ak, al, am, dw, dx, ba, dy, an, bb int32
	var dz, bc, dA, bd, dB, dC, be, bf, bg, bh, dD, dE, bi, dF, bj, dG int32
	var bk, dH, bl, ao, ap, dI, bm, dJ, bn, dK, bo, dL, bp, dM, dN, bq int32
	var dO, br, dP, bs, dQ, dR, aq, ar, dS, bt, dT, bu, dU, bv, dV, bw int32
	var j, dW, dX, bx, by, dY, bz, dZ, bA, bB, bC, g, bD, d0, h, d1 int32
	var l, bE, d2, bF, bG, bH, bI, d3, V, d4, d5, bJ, d6, as, z, d7 int32
	var bK, at, d8, d9, ea, I, eb, ec, ed, bL, ee, au, s, ef, bM, W int32
	var eg, eh, ei, bN, ej, av, t, ek, bO, X, el, em, en, bP, eo, A int32
	var ep, eq, er, es, bQ, et, aw, q, eu, bR, J, ev, ew, ex, ey, ez int32
	var u, eA, eB, eC, eD, eE, K, v, bS, eF, eG, bT, eH, bU, eI, bV int32
	var k, eJ, eK, bW, bX, eL, bY, eM, bZ, b0, eN, b1, eO, eP, ax, ay int32
	var b2, b3, b4, L, eQ, e, eR, eS, eT, eU, w, eV, az, b5, eW, B int32
	var eX, eY, b6, eZ, aA, b7, e0, b8, b9, aB, ca, Y, cb, e1, cc, e2 int32
	var cd, ce, N, e3, e4, cf, e5, e6, cg, e7, e8, e9, ch, ci, fa, cj int32
	var fb, fc, fd, fe, ck, ff, cl, fg, cm int32
	var O, C float64
	var D, cn, fh, fi, fj, fk int64
	_, _, _, _, _, _, _, _ = c1, dR, dW, eJ, eT, e6, e8, fc
	aC = 0
	co = m.G0
	f = co - 128
	m.G0 = f
	cp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aC < cp {
		goto b
	}
	if 15 <= uint32(l2) {
		goto T
	}
	O = base.F64_abs(l1)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	d = l3 + 4
	cs = m.G0
	b = cs - 528
	m.G0 = b
	ct = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+452)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25837860
	m.StepsLeft = c - 1
	aE = Fn899(m, Z, 25896052, 25895488, 0)
	a = m.M
	c = m.StepsLeft
	if aE != 0 {
		goto U
	}
	cX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(cX)
	aY = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25872580
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(aZ)
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = O
	cY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cY <= 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if c2&4 == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a0 = c3 - 4
	c4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a2 = c5 - 4
	if a2 == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, a2)
	a = m.M
	c = m.StepsLeft
q:
	S = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c6 <= 0 {
		goto X
	}
	bi = S
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if bi&4 == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bj = dF - 4
	dG = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dG - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = dH - 4
	if bl == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bl)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 528
	eN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eN {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+112))
	ax = eP
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = eO
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+l2<<6+base.B2i32(0 <= base.I64_reinterpret_f64(l1))<<5+17296+ax<<2+ay*960)))
	if b2 != 0 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b1+20240+ay<<2)))
	if b3 != -1 {
		ay = b3
		goto aa
	}
	b4 = 5
	if ax != b4 {
		ax = b4
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
b:
	m.G0 = f + 128
	m.StepsLeft = c
	return
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
r:
	k = b + 80
	*(*int32)(unsafe.Add(a, uint32(k))) = 25887292
	m.StepsLeft = c - 1
	eJ = Fn9506(m, b+432)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+288)) = 25882208
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+344)))
	if eK == 1 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25879664
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+148)))
	if eL == 0 {
		goto z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)+140))
	if bY == 25542640 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, bY)
	a = m.M
	c = m.StepsLeft
z:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if eM != 1 {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bZ != 25542640 {
		goto ae
	}
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if b0 == 25542640 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn1062(m, b0)
	a = m.M
	c = m.StepsLeft
A:
	goto a
e:
	bC = 5
	g = b + 448
	bD = 0
	d0 = m.G0
	h = d0 + -64
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if l < bD {
		goto ag
	}
	bE = l >> (uint(bC) % 32)
ah:
	switch bE - 1 {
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
c:
	K = -1
l:
	v = K
f:
	if v < 0 {
		goto an
	}
	bS = v
ao:
	*(*int32)(unsafe.Add(a, uint32(f+112))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25837860
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+452)))
	if eF&4 == 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+464))
	bT = eG - 4
	eH = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = eH - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+464))
	bV = eI - 4
	if bV == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bV)
	a = m.M
	c = m.StepsLeft
	goto a
s:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+452)) = uint16(aq)
	ar = base.I32_extend16_s(aq)
	if aq&2 == 0 {
		goto ap
	}
	bt = ar >> 5 << 1
	if bt != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if ar&4 == 0 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bu = dT - 4
	dU = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dU - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bw = dV - 4
	if bw == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, bw)
	a = m.M
	c = m.StepsLeft
g:
	j = b + 80
	*(*int32)(unsafe.Add(a, uint32(j))) = 25887292
	m.StepsLeft = c - 1
	dW = Fn9506(m, b+432)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+288)) = 25882208
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+344)))
	if dX == 1 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25879664
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+148)))
	if dY == 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if bz == 25542640 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn1062(m, bz)
	a = m.M
	c = m.StepsLeft
B:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dZ != 1 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bA != 25542640 {
		goto au
	}
av:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if bB == 25542640 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn1062(m, bB)
	a = m.M
	c = m.StepsLeft
C:
	goto e
aw:
	dQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(dQ)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	m.StepsLeft = c - 1
	dR = Fn8750(m, b+16, R+4, 0)
	a = m.M
	c = m.StepsLeft
	goto s
U:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+228)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(n)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	*(*uint16)(unsafe.Add(a, uint32(b)+424)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 8637602
	cu = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+442)) = uint8(cu)
	*(*uint16)(unsafe.Add(a, uint32(b)+440)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(n)
	E = b + 368
	if base.I64_reinterpret_f64(O) < D {
		goto ax
	}
	aa = aC
	C = O
ay:
	if base.F64_ne(C, C) != 0 {
		goto az
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(C)&9223372036854775807) {
		goto aA
	}
	if base.F64_eq(C, float64(0)) != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn9530(m, E, C)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, E)
	a = m.M
	c = m.StepsLeft
t:
	cx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cx {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if aG == 0 {
		goto aB
	}
	aH = b + 80
	m.StepsLeft = c - 1
	Fn9548(m, aG+752, aH, l4)
	a = m.M
	c = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cy {
		goto r
	}
	i = aH | 4
	cz = m.G0
	F = cz - 144
	m.G0 = F
	if d == i {
		goto D
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cA == 1 {
		goto aC
	}
aD:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aK != 0 {
		goto aE
	}
	p = 40
aF:
	P = p << 1
	if 41 <= p {
		goto aG
	}
	aM = 0
	if P == aM {
		aR = aM
		goto aH
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aK != 0 {
		goto aI
	}
	aN = i + 4
aJ:
	aP = l3 + 8
	aQ = aN
aK:
	if P != 0 {
		goto aL
	}
aM:
	aR = base.B2i32(40 < p)
aH:
	if p != 0 {
		goto aN
	}
aO:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+124))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = cM
D:
	m.G0 = F + 144
	aU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aU == 0 {
		goto aP
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+368))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	m.StepsLeft = c - 1
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	c = m.StepsLeft
	if cQ != 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	m.StepsLeft = c - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	c = m.StepsLeft
	if cT != 0 {
		goto E
	}
	R = aU
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = c - 1
	cV = Fn9976(m, cU, E)
	a = m.M
	c = m.StepsLeft
	if cV != 0 {
		goto aw
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if aW != 0 {
		R = aW
		goto aQ
	}
E:
	aX = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	cW = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	goto s
ax:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(aF)
	aa = aF
	C = base.F64_neg(O)
	goto ay
az:
	cv = aa | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(cv)
	goto t
aA:
	cw = aa | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(cw)
	goto t
aB:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto r
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != 25542640 {
		goto aR
	}
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aJ != 25542640 {
		goto aT
	}
aU:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cB)
	goto aD
aR:
	m.StepsLeft = c - 1
	Fn1062(m, aI)
	a = m.M
	c = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	goto aU
aE:
	p = cC
	goto aF
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ab
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cH != 0 {
		goto aW
	}
	aO = i + 4
aX:
	aP = Q
	aQ = aO
	goto aK
aG:
	m.StepsLeft = c - 1
	Q = Fn1061(m, P)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ab = Fn1061(m, p)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto aY
	}
	aL = 0
aZ:
	if aL != 0 {
		goto aV
	}
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(F)+136)) = 20
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(cD)
	m.StepsLeft = c - 1
	Fn9497(m, d, F+12)
	a = m.M
	c = m.StepsLeft
	goto D
aY:
	aL = Q
	goto aZ
aI:
	aN = cE
	goto aJ
aW:
	aO = cG
	goto aX
aL:
	base.MemoryCopy(m, aP, aQ, P)
	goto aM
aN:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aR != 0 {
		goto a0
	}
	aS = l3 + 88
a1:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+84))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cK != 0 {
		goto a2
	}
	aT = i + 84
a3:
	base.MemoryCopy(m, aS, aT, p)
	goto aO
a0:
	aS = cI
	goto a1
a2:
	aT = cJ
	goto a3
aP:
	aV = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	cN = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	goto s
V:
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 25872676
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	m.StepsLeft = c - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, Z, b+80, b+16, b+512, l4)
	a = m.M
	c = m.StepsLeft
	goto W
a4:
	m.StepsLeft = c - 1
	Fn9977(m, b+80, aD, O)
	a = m.M
	c = m.StepsLeft
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	*(*uint16)(unsafe.Add(a, uint32(b)+452)) = uint16(ao)
	ap = base.I32_extend16_s(ao)
	if ao&2 == 0 {
		goto a5
	}
	bm = ap >> 5 << 1
	if bm != 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	if ap&4 == 0 {
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bn = dJ - 4
	dK = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dK - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	if bo != 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = dL - 4
	if bp == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bp)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dM&4 == 0 {
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bq = dN - 4
	dO = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dO - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bs = dP - 4
	if bs == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, bs)
	a = m.M
	c = m.StepsLeft
	goto e
X:
	o = *(*int32)(unsafe.Add(a, uint32(d)+128))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S < 0 {
		goto a8
	}
	T = S >> 5
a9:
	switch T {
	case 0:
		goto m
	case 1:
		goto ba
	default:
	}
	ag = b + 16
	ah = 0
	dm = 1
	r = T - ah
	dn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ah < dn {
		H = r
		goto u
	}
	if o != 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+124))
	ai = do - r
	if ai < 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ai
	dp = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = dp + r
	H = ai
u:
	if r <= 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dv {
		goto m
	}
	aj = 0
	ak = ah
	al = H << 1
	am = H
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dx != 0 {
		goto bc
	}
	ba = l3 + 8
bd:
	dy = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(ag)+4)))
	if an < 0 {
		goto be
	}
	bb = an >> 5
bf:
	if uint32(ak) < uint32(bb) {
		goto bg
	}
	bd = 65535
bh:
	*(*uint16)(unsafe.Add(a, uint32(ba+al))) = uint16(bd)
	dB = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dC != 0 {
		goto bi
	}
	be = l3 + 88
bj:
	*(*uint8)(unsafe.Add(a, uint32(be+am))) = uint8(dm)
	bf = 2
	bg = 1
	bh = ak + bg
	if T != bh {
		aj = aj + bf
		ak = bh
		al = al + bf
		am = am + bg
		goto bb
	}
m:
	dD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dD <= 0 {
		goto a4
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	bi = dE
	goto Y
ba:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S&2 != 0 {
		goto bk
	}
	a3 = c8
bl:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	ac = 1
	if uint32(G) < 65536 {
		goto bm
	}
	x = 2
bn:
	c9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < c9 {
		goto G
	}
	if o != 0 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+124))
	ad = da - x
	if ad < 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ad
	db = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = db + x
	y = ad
I:
	dh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dh {
		goto G
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 != 0 {
		goto bo
	}
	ae = l3 + 88
bp:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a6 != 0 {
		goto bq
	}
	U = l3 + 8
br:
	if uint32(G) <= 65535 {
		goto bs
	}
	af = 1
	dk = int32(uint32(G)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(U+y<<(uint(af)%32)))) = uint16(dk)
	a7 = y + af
	dl = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(U+a7<<(uint(af)%32)))) = uint16(dl)
	*(*uint8)(unsafe.Add(a, uint32(ae+a7))) = uint8(ac)
bt:
	*(*uint8)(unsafe.Add(a, uint32(ae+y))) = uint8(ac)
G:
	goto m
a8:
	T = c7
	goto a9
bk:
	a3 = b + 22
	goto bl
bm:
	x = ac
	goto bn
H:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if o != dc {
		goto bu
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if de != 0 {
		goto bv
	}
	a4 = 40
bw:
	df = *(*int32)(unsafe.Add(a, uint32(d)+124))
	a5 = df + o
	if !(a4-a5 < x) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = o + x
		y = a5
		goto I
	}
bu:
	m.StepsLeft = c - 1
	dg = Fn9499(m, d, o, x, l4)
	a = m.M
	c = m.StepsLeft
	y = dg
	goto I
bv:
	a4 = dd
	goto bw
bo:
	ae = di
	goto bp
bq:
	U = dj
	goto br
bs:
	*(*uint16)(unsafe.Add(a, uint32(U+y<<1))) = uint16(G)
	goto bt
F:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if o != dq {
		goto bx
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ds != 0 {
		goto by
	}
	a8 = 40
bz:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+124))
	a9 = dt + o
	if !(a8-a9 < r) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = o + r
		H = a9
		goto u
	}
bx:
	m.StepsLeft = c - 1
	du = Fn9499(m, d, o, r, l4)
	a = m.M
	c = m.StepsLeft
	H = du
	goto u
by:
	a8 = dr
	goto bz
bc:
	ba = dw
	goto bd
be:
	bb = dy
	goto bf
bg:
	dz = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if an&2 != 0 {
		goto bA
	}
	bc = dz
bB:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bc+aj))))
	bd = dA
	goto bh
bA:
	bc = b + 22
	goto bB
bi:
	be = dB
	goto bj
a5:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fh
	if 0 <= ap {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dI
	goto h
a6:
	base.MemoryCopy(m, b+454, b+86, bm)
	goto a7
ap:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fi
	if 0 <= ar {
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dS
	goto g
aq:
	base.MemoryCopy(m, b+454, b+22, bt)
	goto ar
as:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+336))
	if bx != 25542640 {
		goto bC
	}
bD:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+344)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(j)+336)) = by
	goto at
bC:
	m.StepsLeft = c - 1
	Fn1062(m, bx)
	a = m.M
	c = m.StepsLeft
	goto bD
au:
	m.StepsLeft = c - 1
	Fn1062(m, bA)
	a = m.M
	c = m.StepsLeft
	goto av
J:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 25905956
	v = 4
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 25905932
	v = 1
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25905920
	v = 6
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25905926
	if z == 2 {
		K = 7
		goto l
	}
	goto c
am:
	if l&1 != 0 {
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l&2 != 0 {
		goto bE
	}
	u = ez
bF:
	if u == 25905976 {
		goto M
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if eA != 111 {
		goto i
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if eB != 116 {
		goto i
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if eC != 104 {
		goto i
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if eD != 101 {
		goto i
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	if eE == 114 {
		goto M
	}
i:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 25905976
	goto c
al:
	if l&1 != 0 {
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l&2 != 0 {
		goto bG
	}
	A = eo
bH:
	if A == 25905956 {
		goto J
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if ep != 109 {
		goto o
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	if eq != 97 {
		goto o
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if er != 110 {
		goto o
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if es == 121 {
		goto J
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 25905956
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bQ&1 != 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = base.I32_extend16_s(bQ)
	if aw < 0 {
		goto bI
	}
	q = aw >> 5
bJ:
	if q <= 0 {
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aw&2 != 0 {
		goto bK
	}
	bR = eu
bL:
	J = q>>31&q<<1 + bR
	if J == 25905966 {
		goto d
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if ev != 122 {
		goto p
	}
	if uint32(q) < 2 {
		goto d
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	if ew != 101 {
		goto p
	}
	if q == 2 {
		goto d
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if ex != 114 {
		goto p
	}
	if uint32(q) < 4 {
		goto d
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if ey == 111 {
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 25905966
	goto c
ak:
	if l&1 != 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l&2 != 0 {
		goto bM
	}
	I = ea
bN:
	if I == 25905932 {
		goto K
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if eb != 111 {
		goto v
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	if ec != 110 {
		goto v
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if ed == 101 {
		goto K
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 25905932
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bL&1 != 0 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = base.I32_extend16_s(bL)
	if au < 0 {
		goto bO
	}
	s = au >> 5
bP:
	if s <= 0 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au&2 != 0 {
		goto bQ
	}
	bM = ef
bR:
	W = s>>31&s<<1 + bM
	if W == 25905940 {
		goto j
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if eg != 116 {
		goto w
	}
	if uint32(s) < 2 {
		goto j
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	if eh != 119 {
		goto w
	}
	if s == 2 {
		goto j
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if ei == 111 {
		goto j
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 25905940
bS:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bN&1 != 0 {
		goto x
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = base.I32_extend16_s(bN)
	if av < 0 {
		goto bT
	}
	t = av >> 5
bU:
	if t <= 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if av&2 != 0 {
		goto bV
	}
	bO = ek
bW:
	X = t>>31&t<<1 + bO
	if X == 25905948 {
		goto k
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if el != 102 {
		goto x
	}
	if uint32(t) < 2 {
		goto k
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if em != 101 {
		goto x
	}
	if t == 2 {
		goto k
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if en == 119 {
		goto k
	}
x:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25905948
	goto c
aj:
	if l&1 != 0 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l&2 != 0 {
		goto bX
	}
	V = d3
bY:
	if V == 25905920 {
		goto L
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if d4 != 61 {
		goto N
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	if d5 == 48 {
		goto L
	}
N:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25905920
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bJ&1 != 0 {
		goto O
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = base.I32_extend16_s(bJ)
	if as < 0 {
		goto bZ
	}
	z = as >> 5
b0:
	if z <= 0 {
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if as&2 != 0 {
		goto b1
	}
	bK = d7
b2:
	at = z>>31&z<<1 + bK
	if at == 25905926 {
		goto n
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if d8 != 61 {
		goto O
	}
	if uint32(z) < 2 {
		goto n
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(at)+2)))
	if d9 == 49 {
		goto n
	}
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25905926
	goto c
ai:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l&2 != 0 {
		goto b3
	}
	bF = d2
b4:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if bG == 49 {
		goto b5
	}
	bH = -1
b6:
	if bG == 48 {
		goto b7
	}
	bI = bH
b8:
	v = bI
	goto f
ag:
	bE = d1
	goto ah
b3:
	bF = b + 454
	goto b4
b5:
	bH = 7
	goto b6
b7:
	bI = 6
	goto b8
bX:
	V = b + 454
	goto bY
bZ:
	z = d6
	goto b0
b1:
	bK = b + 454
	goto b2
bM:
	I = b + 454
	goto bN
j:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 25905940
	if s == 3 {
		K = 2
		goto l
	}
	goto bS
bO:
	s = ee
	goto bP
bQ:
	bM = b + 454
	goto bR
k:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 25905948
	bP = 3
	if t != bP {
		goto c
	}
	K = bP
	goto l
bT:
	t = ej
	goto bU
bV:
	bO = b + 454
	goto bW
bG:
	A = b + 454
	goto bH
d:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 25905966
	if q != 4 {
		goto c
	}
	K = bD
	goto l
bI:
	q = et
	goto bJ
bK:
	bR = b + 454
	goto bL
M:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 25905976
	v = 5
	goto f
bE:
	u = b + 454
	goto bF
an:
	bS = bC
	goto ao
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+336))
	if bW != 25542640 {
		goto b9
	}
ca:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+344)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(k)+336)) = bX
	goto ad
b9:
	m.StepsLeft = c - 1
	Fn1062(m, bW)
	a = m.M
	c = m.StepsLeft
	goto ca
ae:
	m.StepsLeft = c - 1
	Fn1062(m, bZ)
	a = m.M
	c = m.StepsLeft
	goto af
ab:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = L
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+124))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eQ
	fj = *(*int64)(unsafe.Add(a, uint32(f)+116))
	*(*int64)(unsafe.Add(a, uint32(f))) = fj
	e = f + 16
	eR = 64
	eS = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(eS)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25886640
	m.StepsLeft = c - 1
	eT = Fn8750(m, f+20, b2+4, L)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = -4294967296
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(eR)
	fk = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = fk
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = eU
	w = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if w&17 != 0 {
		az = L
		goto P
	}
	if w&2 != 0 {
		az = f + 26
		goto P
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	az = eV
P:
	b5 = 65279
	eW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w < 0 {
		goto cb
	}
	B = w >> 5
cc:
	if B == 0 {
		aA = b5
		goto Q
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if eX != 0 {
		goto cd
	}
	if B == 1 {
		aA = b5
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w&2 != 0 {
		goto ce
	}
	b6 = eY
cf:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+2)))
	aA = eZ - 256
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
y:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	N = *(*int32)(unsafe.Add(a, uint32(e)+72))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if e3 != -1 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if e4+N <= 0 {
		goto R
	}
	cf = 2
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	m.StepsLeft = c - 1
	e6 = Fn9501(m, d, cd, ce, f+20, cf, N+cf, e5, l4)
	a = m.M
	c = m.StepsLeft
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25886640
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fd&4 == 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ck = fe - 4
	ff = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = ff - 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	if cl != 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cm = fg - 4
	if cm == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, cm)
	a = m.M
	c = m.StepsLeft
	goto b
cd:
	if B == 1 {
		aB = 65535
		goto S
	}
	b7 = 2
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w&b7 != 0 {
		goto ch
	}
	b8 = e0
ci:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+2)))
	if b9 != 0 {
		aB = b9
		goto S
	}
	Y = b7
	cb = 3
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = Y
	if B <= cb {
		goto ck
	}
	if uint32(B) <= uint32(Y) {
		goto cl
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w&2 != 0 {
		goto cm
	}
	cc = e1
cn:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1+cc))))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = e2 - 256
	goto y
cb:
	B = eW
	goto cc
ce:
	b6 = f + 26
	goto cf
S:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aB - 256
	ca = aB - 253
	Y = ca
	cb = ca
	goto cj
ch:
	b8 = f + 26
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	goto y
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 65279
	goto y
cm:
	cc = f + 26
	goto cn
R:
	if 0 < N {
		goto co
	}
	ch = N
cp:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if 0 < ci {
		goto cq
	}
cr:
	goto cg
co:
	cg = 2
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	m.StepsLeft = c - 1
	e8 = Fn9500(m, d, cd, f+20, cg, N+cg, e7, l4)
	a = m.M
	c = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ch = e9
	goto cp
cq:
	fa = *(*int32)(unsafe.Add(a, uint32(e)+76))
	cj = fa + 1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	m.StepsLeft = c - 1
	fc = Fn9500(m, d, ce+ch, f+20, cj, cj+ci, fb, l4)
	a = m.M
	c = m.StepsLeft
	goto cr
}
func Fn10214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, ba, aa, bb, ab, bc, ac, bd, ad, be, ae, bf, af, bg, al, am int64
	var an, bh, ag, bi int64
	var bj, b, bk, ao, ap, aq, k, X, Y, ar, as, at, O, bl, bm, bn int32
	var bo, v, w, bp, bq, au, br, av, bs, aw, e, d, f, ax, bt, ay int32
	var az, P, bu, bv, bw, bx, x, y, by, bz, aA, bA, aB, bB, aC, l int32
	var g, n, aD, bC, aE, Q, bD, bE, bF, bG, z, A, bH, bI, aF, bJ int32
	var aG, bK, aH, o, h, p, aI, bL, aJ, R, bM, bN, bO, bP, B, C int32
	var bQ, bR, aK, bS, aL, bT, aM, q, i, r, aN, bU, aO, S, bV, bW int32
	var bX, bY, D, E, bZ, b0, aP, b1, aQ, b2, aR, s, j, t, aS, b3 int32
	var aT, T, b4, b5, b6, b7, F, G, b8, b9, aU, ca, aV, cb, aW, U int32
	var H, I, aX, ah, Z, u, V, aY, cc, aZ, a0, a1, a2, cd, ce, cf int32
	var cg, ch, ci, cj, J, K, ck, cl, a3, cm, a4, cn, a5, L, N, a6 int32
	var a7, ai, aj int32
	var a8, W, a9 float64
	ak = 0
	bj = m.G0
	b = bj - 112
	m.G0 = b
	m.StepsLeft = c - 1
	Fn9332(m, l6)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = 2
	if 63 < l5 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ao < 0 {
		goto s
	}
	ap = ao >> 5
t:
	if ap == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 25808856
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	aq = 1
	k = l5 + aq
	X = 0
	Y = -1
	if l4&aq != 0 {
		e = l4
		d = X
		f = Y
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ar == 0 {
		e = l4
		d = X
		f = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(as)
	at = 0
	O = l4 | as
	m.StepsLeft = c - 1
	bl = Fn10225(m, ar, l1, b+100, at, l3, O, k, b)
	a = m.M
	c = m.StepsLeft
	if bl == at {
		v = X
		w = Y
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm <= 0 {
		v = X
		w = Y
		goto i
	}
	m.StepsLeft = c - 1
	Fn9333(m, l6, b)
	a = m.M
	c = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = bo
	w = bn
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bp&4 == 0 {
		e = O
		d = v
		f = w
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = bq - 4
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	av = br - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		e = O
		d = v
		f = w
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aw = bs - 4
	if aw == 25542640 {
		e = O
		d = v
		f = w
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aw)
	a = m.M
	c = m.StepsLeft
	e = O
	d = v
	f = w
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if base.B2i32(ax == 0)|e&2 != 0 {
		l = e
		g = d
		n = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	bt = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ay = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	az = 0
	P = e | ay
	m.StepsLeft = c - 1
	bu = Fn10225(m, ax, l1, b+100, az, l3, P, k, b)
	a = m.M
	c = m.StepsLeft
	if bu == az {
		x = d
		y = f
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv <= d {
		x = d
		y = f
		goto j
	}
	m.StepsLeft = c - 1
	Fn9333(m, l6, b)
	a = m.M
	c = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = bx
	y = bw
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if by&4 == 0 {
		l = P
		g = x
		n = y
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bA - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		l = P
		g = x
		n = y
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = bB - 4
	if aC == 25542640 {
		l = P
		g = x
		n = y
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, aC)
	a = m.M
	c = m.StepsLeft
	l = P
	g = x
	n = y
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(aD == 0)|l&4 != 0 {
		o = l
		h = g
		p = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	aE = 0
	Q = l | 4
	m.StepsLeft = c - 1
	bD = Fn10225(m, aD, l1, b+100, aE, l3, Q, k, b)
	a = m.M
	c = m.StepsLeft
	if bD == aE {
		z = g
		A = n
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bE <= g {
		z = g
		A = n
		goto k
	}
	m.StepsLeft = c - 1
	Fn9333(m, l6, b)
	a = m.M
	c = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = bG
	A = bF
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bH&4 == 0 {
		o = Q
		h = z
		p = A
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF = bI - 4
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		o = Q
		h = z
		p = A
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = bK - 4
	if aH == 25542640 {
		o = Q
		h = z
		p = A
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, aH)
	a = m.M
	c = m.StepsLeft
	o = Q
	h = z
	p = A
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if base.B2i32(aI == 0)|o&8 != 0 {
		q = o
		i = h
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bL)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	aJ = 0
	R = o | 8
	m.StepsLeft = c - 1
	bM = Fn10225(m, aI, l1, b+100, aJ, l3, R, k, b)
	a = m.M
	c = m.StepsLeft
	if bM == aJ {
		B = h
		C = p
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bN <= h {
		B = h
		C = p
		goto l
	}
	m.StepsLeft = c - 1
	Fn9333(m, l6, b)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = bP
	C = bO
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	be = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bQ&4 == 0 {
		q = R
		i = B
		r = C
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = bR - 4
	bS = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bS - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		q = R
		i = B
		r = C
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = bT - 4
	if aM == 25542640 {
		q = R
		i = B
		r = C
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aM)
	a = m.M
	c = m.StepsLeft
	q = R
	i = B
	r = C
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(aN == 0)|q&16 != 0 {
		s = q
		j = i
		t = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bU)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	aO = 0
	S = q | 16
	m.StepsLeft = c - 1
	bV = Fn10225(m, aN, l1, b+100, aO, l3, S, k, b)
	a = m.M
	c = m.StepsLeft
	if bV == aO {
		D = i
		E = r
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bW <= i {
		D = i
		E = r
		goto m
	}
	m.StepsLeft = c - 1
	Fn9333(m, l6, b)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = bY
	E = bX
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bZ&4 == 0 {
		s = S
		j = D
		t = E
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = b0 - 4
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		s = S
		j = D
		t = E
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = b2 - 4
	if aR == 25542640 {
		s = S
		j = D
		t = E
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
	s = S
	j = D
	t = E
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(aS == 0)|s&32 != 0 {
		U = s
		H = j
		I = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	b3 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(b3)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	aT = 0
	T = s | 32
	m.StepsLeft = c - 1
	b4 = Fn10225(m, aS, l1, b+100, aT, l3, T, k, b)
	a = m.M
	c = m.StepsLeft
	if b4 == aT {
		F = j
		G = t
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 <= j {
		F = j
		G = t
		goto n
	}
	m.StepsLeft = c - 1
	Fn9333(m, l6, b)
	a = m.M
	c = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = b7
	G = b6
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if b8&4 == 0 {
		U = T
		H = F
		I = G
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aU = b9 - 4
	ca = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		U = T
		H = F
		I = G
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = cb - 4
	if aW == 25542640 {
		U = T
		H = F
		I = G
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
	U = T
	H = F
	I = G
f:
	if uint64(base.I64_reinterpret_f64(l3)&9223372036854775807) < 9218868437227405313 {
		goto u
	}
	an = ak
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ah <= 0 {
		ai = H
		aj = I
		goto o
	}
	Z = ah<<2 - 4
	u = H
	V = I
	aY = ah + 1
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aZ < 0 {
		goto x
	}
	a0 = aZ >> 5
y:
	if a0 <= u {
		ai = u
		aj = V
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+120)))
	if a2 == 0 {
		goto z
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ce)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	cf = *(*int32)(unsafe.Add(a, uint32(Z+a1)))
	m.StepsLeft = c - 1
	cg = Fn10225(m, cf, l1, b+100, a2, l3, U, k, b)
	a = m.M
	c = m.StepsLeft
	if cg == 0 {
		J = u
		K = V
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ch <= u {
		J = u
		K = V
		goto q
	}
	m.StepsLeft = c - 1
	Fn9333(m, l6, b)
	a = m.M
	c = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = cj
	K = ci
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ck&4 == 0 {
		L = J
		N = K
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a3 = cl - 4
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cm - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		L = J
		N = K
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = cn - 4
	if a5 == 25542640 {
		L = J
		N = K
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, a5)
	a = m.M
	c = m.StepsLeft
	L = J
	N = K
g:
	a6 = 1
	a7 = aY - a6
	if uint32(a6) < uint32(a7) {
		Z = Z - 4
		u = L
		V = N
		aY = a7
		goto w
	}
	ai = L
	aj = N
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ai
h:
	m.G0 = b + 112
	m.StepsLeft = c
	return
s:
	ap = bk
	goto t
u:
	a8 = float64(-1.8014398509481984e+16)
	if base.F64_lt(l3, a8) != 0 {
		W = a8
		goto r
	}
	if base.F64_gt(l3, float64(1.8014398509481984e+16)) == 0 {
		W = l3
		goto r
	}
	W = float64(1.8014398509481984e+16)
r:
	aX = base.F64_lt(W, float64(0))
	if aX != 0 {
		goto A
	}
	a9 = W
B:
	al = base.I64_trunc_sat_f64_s(base.F64_floor(a9))
	if aX != 0 {
		goto C
	}
	am = al
D:
	an = am
	goto v
A:
	a9 = base.F64_neg(W)
	goto B
C:
	am = 0 - al
	goto D
x:
	a0 = cc
	goto y
z:
	cd = *(*int32)(unsafe.Add(a, uint32(Z+a1)))
	bh = *(*int64)(unsafe.Add(a, uint32(cd)))
	if an <= bh {
		L = u
		N = V
		goto g
	}
	goto p
	goto p
}
func Fn10612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, cv, c, cw, cx, aI, cy, aJ, cz, aK, cA, cB, aL, h, ac, C int32
	var aM, d, cC, f, cD, aN, p, D, ad, k, aO, ae, E, aP, aQ, aR int32
	var aS, af, cE, cF, cG, aT, aU, aV, ag, aW, e, aX, aY, aZ, a0, ah int32
	var a1, a2, a3, a4, ai, a5, a6, a7, a8, a9, aj, q, ba, F, cH, cI int32
	var bb, ak, bc, w, l, G, bd, cJ, be, bf, x, bg, bh, bi, n, al int32
	var am, an, H, bj, cK, bk, cL, cM, cN, I, bl, bm, bn, i, y, bo int32
	var cO, J, cP, cQ, bp, cR, cS, cT, j, ao, K, z, ap, bq, aq, br int32
	var r, bs, bt, bu, ar, bv, A, bw, L, cU, bx, o, g, by, B, bz int32
	var N, bA, as, O, cV, bB, at, bC, cW, P, bD, s, au, cX, Q, bE int32
	var cY, av, R, cZ, c0, S, T, bF, aw, bG, c1, bH, c2, bI, c3, bJ int32
	var ax, U, ay, bK, c4, bL, az, V, aA, bM, bN, aB, bO, t, bP, c5 int32
	var bQ, bR, bS, bT, bU, bV, W, bW, c6, X, c7, aC, Y, c8, bX, Z int32
	var bY, aD, c9, bZ, da, b0, db, b1, dc, b2, aE, aa, aF, b3, b4, b5 int32
	var aG, b6, b7, u, b8, dd, b9, ca, cb, cc, cd, ce, de, df, dg, cf int32
	var dh, cg, di, ch, ci, aH, cj, ck, v, cl, dj, cm, cn, co, cp, cq int32
	var cr, dk, dl, dm, cs, dn, ct, do, cu int32
	_, _, _ = cD, de, dk
	ab = 0
	cv = m.G0
	c = cv - 96
	m.G0 = c
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cw&4 == ab {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = cx - 4
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cy - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = cz - 4
	if aK == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
h:
	cA = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(cA)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cB {
		goto b
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if aL&1 != 0 {
		goto p
	}
	h = l0 + 6
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = base.I32_extend16_s(aL)
	aM = C & 2
	if aM != 0 {
		goto F
	}
	d = ac
G:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C < 0 {
		goto H
	}
	f = C >> 5
I:
	cD = 25906946
	aN = 2
	if base.B2i32(d == 0)|base.B2i32(f < -1) != 0 {
		goto a
	}
	if f&aN < 0 {
		goto J
	}
	e = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	if base.B2i32(e&-2048 == 55296)|1 == 0 {
		goto K
	}
	x = 4
	if f < 0 {
		goto L
	}
	if f < aN {
		goto a
	}
	bm = f << 1
	if bm == 2 {
		goto a
	}
	bn = d + bm
	i = d
	y = d + x
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = i + 2
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cO != e {
		goto i
	}
	J = 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(i+J))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))))
	if cP != cQ {
		goto i
	}
	bp = J + 2
	if x != bp {
		J = bp
		goto N
	}
	if base.B2i32(e&64512 != 56320)|base.B2i32(d == i) == 0 {
		goto O
	}
P:
	if y == bn {
		j = i
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if cS&-1024 != 55296 {
		j = i
		goto c
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cT&64512 != 56320 {
		j = i
		goto c
	}
i:
	if bo != bn-x+2 {
		i = bo
		y = y + 2
		goto M
	}
a:
	j = 0
c:
	K = j
q:
	if K == 0 {
		goto p
	}
	z = (K - d) >> 1
	if 0 <= z {
		goto Q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 4718664
	ap = f >> 31 & f
	if C&16 == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	bs = h + ap<<1
T:
	bt = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bt)
	bu = 0
	bv = bs
	A = bt
	bw = bu
	L = bu
U:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	if A&1 == 0 {
		goto V
	}
	aw = -1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	if A&4 == 0 {
		goto j
	}
	bG = L - 4
	c1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH != 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bI = c2 - 4
	if bI == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
j:
	if 0 <= aw {
		goto X
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	az = base.I32_extend16_s(bL)
	if az < 0 {
		goto Y
	}
	V = az >> 5
Z:
	aA = V >> 31 & V
	if bL&17 == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	bP = h + aA<<1
ac:
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(c5)
	bQ = 0
	bS = bP
	bT = bQ
	bU = bQ
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bS
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	W = base.I32_extend16_s(bV)
	if bV&1 == 0 {
		goto ae
	}
	aD = -1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	if W&4 == 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bZ = c9 - 4
	da = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = da - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b1 = db - 4
	if b1 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
k:
	if 0 <= aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
F:
	d = h
	goto G
H:
	f = cC
	goto I
l:
	K = ao
	goto q
J:
	p = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	if p == 0 {
		ao = d
		goto l
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ad = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	if ad|base.B2i32(p&63488 == 55296) == 0 {
		goto ah
	}
	if D&65535 == 0 {
		goto a
	}
	k = d
	aO = D
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = k + 2
	if aO&65535 != p {
		goto m
	}
	if ad != 0 {
		goto aj
	}
	af = ae
ak:
	if base.B2i32(p&64512 != 56320)|base.B2i32(d == k) == 0 {
		goto al
	}
am:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(af-2))))
	if cF&64512 != 55296 {
		j = k
		goto c
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if cG&64512 != 56320 {
		j = k
		goto c
	}
m:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if aT != 0 {
		k = ae
		aO = aT
		goto ai
	}
	goto a
an:
	aU = d
	aV = D
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV&65535 == 0 {
		goto a
	}
	ag = aU + 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if aW != p {
		aU = ag
		aV = aW
		goto ao
	}
	j = ag
	goto c
ah:
	if D&65535 != p {
		goto an
	}
	ao = d
	goto l
aj:
	E = 2
	aP = ad
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(k+E))))
	if aQ == 0 {
		goto a
	}
	if aQ != aP&65535 {
		goto m
	}
	aR = E + 2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(E)+uint32(_consts[71]))))
	if aS != 0 {
		E = aR
		aP = aS
		goto ap
	}
	af = k + aR
	goto ak
al:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(k-2))))
	if cE&64512 == 55296 {
		goto m
	}
	goto am
K:
	if f < 0 {
		goto aq
	}
	if f == 0 {
		goto a
	}
	G = d
	bd = f << 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if e == cJ {
		ao = G
		goto l
	}
	be = 2
	bf = bd - be
	if bf != 0 {
		G = G + be
		bd = bf
		goto ar
	}
	goto a
aq:
	if e&63488 != 55296 {
		goto as
	}
	a2 = 0
	if d == a2 {
		l = a2
		goto d
	}
	a3 = 0
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if a4 == a3 {
		l = a3
		goto d
	}
	ai = d + 2
	if a4 == e {
		goto at
	}
	a7 = 0
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if a8 == a7 {
		l = a7
		goto d
	}
	a9 = a8
	aj = e & 56320
au:
	q = d
	ba = a9
	F = ai
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba != e {
		goto r
	}
	if aj == 55296 {
		goto aw
	}
	if aj != 56320 {
		l = F
		goto d
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if cH&64512 == 55296 {
		goto r
	}
	l = F
d:
	K = l
	goto q
e:
	l = w
	goto d
as:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aX == e {
		w = d
		goto e
	}
	aY = d
	aZ = aX
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 0
	if aZ == a0 {
		l = a0
		goto d
	}
	ah = aY + 2
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if a1 != e {
		aY = ah
		aZ = a1
		goto ax
	}
	w = ah
	goto e
at:
	a5 = 55296
	if e&56320 != a5 {
		w = d
		goto e
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if a6&64512 == 56320 {
		a9 = a6
		aj = a5
		goto au
	}
	w = d
	goto e
ay:
	l = 0
	goto d
s:
	bc = 2
	if ak != 0 {
		q = q + bc
		ba = ak
		F = F + bc
		goto av
	}
	goto ay
aw:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	if bb&64512 == 56320 {
		ak = bb
		goto s
	}
	w = q + 2
	goto e
r:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	ak = cI
	goto s
L:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bg == 0 {
		goto a
	}
	bh = d + x
	bi = bg
	n = d
	al = d + 2
	am = bh
	an = bh - 2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi&65535 != e {
		goto n
	}
	H = 2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(n+H))))
	if bj == 0 {
		goto a
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[70]))))
	if bj != cK {
		goto n
	}
	bk = H + 2
	if x != bk {
		H = bk
		goto aA
	}
	if base.B2i32(d == n)|base.B2i32(e&64512 != 56320) == 0 {
		goto aB
	}
aC:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if cM&64512 != 55296 {
		j = n
		goto c
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if cN&64512 != 56320 {
		j = n
		goto c
	}
n:
	I = 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if bl != 0 {
		bi = bl
		n = n + I
		al = al + I
		am = am + I
		an = an + I
		goto az
	}
	goto a
aB:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(n-2))))
	if cL&64512 == 55296 {
		goto n
	}
	goto aC
O:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(i-2))))
	if cR&64512 == 55296 {
		goto i
	}
	goto P
aD:
	if uint32(r) <= 1023 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	ar = 65512
aF:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(ar)
	bv = aq
	A = ar
	bw = r
	L = aq
	goto U
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	aq = bq + ap<<1
	br = f - ap
	if z < br {
		goto aG
	}
	r = br
aH:
	if 0 <= r {
		goto aD
	}
	bs = aq
	goto T
R:
	if aM != 0 {
		bq = h
		goto t
	}
	if ac != 0 {
		bq = ac
		goto t
	}
	goto S
aG:
	r = z
	goto aH
aE:
	ar = r<<5 | 8
	goto aF
V:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bx = base.I32_extend16_s(A)
	if bx < 0 {
		goto aI
	}
	o = bx >> 5
aJ:
	if A&2 != 0 {
		goto aK
	}
	g = L
aL:
	by = c + 92
	if by == 0 {
		T = g
		goto u
	}
	if base.B2i32(g == 0)|base.B2i32(o < -1) != 0 {
		goto f
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+94))))
	if base.B2i32(B&-2048 == 55296)|1 == 0 {
		goto aM
	}
	if o < 0 {
		goto aN
	}
	P = o
aO:
	if base.B2i32(P == 1)|base.B2i32(P < 2) != 0 {
		goto f
	}
	bD = g + P<<1
	s = bD
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = s - 2
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if cX != B {
		goto o
	}
	Q = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(s+Q-4))))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(Q+by))))
	if bE != cY {
		goto o
	}
	av = Q - 2
	if av != -2 {
		Q = av
		goto aQ
	}
	R = s + av - 2
	if base.B2i32(R == g)|base.B2i32(bE&64512 != 56320) == 0 {
		goto aR
	}
aS:
	if base.B2i32(B&64512 != 55296)|base.B2i32(s == bD) != 0 {
		S = R
		goto g
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if c0&64512 != 56320 {
		S = R
		goto g
	}
o:
	if au != g+2 {
		s = au
		goto aP
	}
f:
	T = 0
u:
	if T != 0 {
		goto aT
	}
	bF = -1
aU:
	aw = bF
	goto W
aI:
	o = cU
	goto aJ
aK:
	g = c + 34
	goto aL
g:
	T = S
	goto u
aV:
	S = O + g - 2
	goto g
aM:
	if o < 0 {
		goto aW
	}
	if o == 0 {
		goto f
	}
	O = o << 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(g-2+O))))
	if cV == B {
		goto aV
	}
	bB = O - 2
	if bB != 0 {
		O = bB
		goto aX
	}
	goto f
aW:
	bz = ab
	N = g
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if bA == B {
		goto aZ
	}
	as = bz
a0:
	if bA != 0 {
		bz = as
		N = N + 2
		goto aY
	}
	S = as
	goto g
aZ:
	as = N
	goto a0
aN:
	at = ab
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = at + 2
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(at+g))))
	if cW != 0 {
		at = bC
		goto a1
	}
	P = (bC - 2) >> 1
	goto aO
aR:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(R-2))))
	if cZ&64512 == 55296 {
		goto o
	}
	goto aS
aT:
	bF = (T - g) >> 1
	goto aU
v:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = co
	cr = 0
	m.StepsLeft = b - 1
	dk = Fn8750(m, l1, c+28, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if dl&4 == cr {
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cs = dm - 4
	dn = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = dn - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cu = do - 4
	if cu == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cn)
	co = aH
	cp = v
	cq = aH
	goto v
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	cn = 65512
	goto w
x:
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(dj)
	cm = 0
	co = cl
	cp = cm
	cq = cm
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	aH = ci + ay<<1
	cj = aw + 2
	ck = U - ay
	if cj < ck {
		goto a3
	}
	v = ck
a4:
	if v < 0 {
		cl = aH
		goto x
	}
	if 1023 < uint32(v) {
		goto a2
	}
	cn = v<<5 | 8
	goto w
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ax = base.I32_extend16_s(bJ)
	if ax < 0 {
		goto a5
	}
	U = ax >> 5
a6:
	ay = U >> 31 & U
	if bJ&17 == 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	cl = h + ay<<1
	goto x
a5:
	U = c3
	goto a6
a7:
	if ax&2 != 0 {
		goto a9
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bK != 0 {
		ci = bK
		goto y
	}
	goto a8
a9:
	ci = h
	goto y
Y:
	V = c4
	goto Z
ba:
	if uint32(t) <= 1023 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	bR = 65512
bc:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bR)
	bS = aB
	bT = t
	bU = aB
	goto ad
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	aB = bN + aA<<1
	bO = V - aA
	if z < bO {
		goto bd
	}
	t = bO
be:
	if 0 <= t {
		goto ba
	}
	bP = aB
	goto ac
aa:
	if az&2 != 0 {
		bN = h
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bM != 0 {
		bN = bM
		goto z
	}
	goto ab
bd:
	t = z
	goto be
bb:
	bR = t<<5 | 8
	goto bc
ae:
	bW = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if W&2 != 0 {
		goto bf
	}
	X = c6
bg:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if W < 0 {
		goto bh
	}
	aC = W >> 5
bi:
	if aC <= 0 {
		Z = bW
		goto A
	}
	Y = aC << 1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y+(X-2)))))
	if c8 != 72 {
		goto bk
	}
	Z = Y + X - 2
A:
	if Z != 0 {
		goto bl
	}
	bY = -1
bm:
	aD = bY
	goto af
bf:
	X = c + 34
	goto bg
bh:
	aC = c7
	goto bi
bk:
	bX = Y - 2
	if bX != 0 {
		Y = bX
		goto bj
	}
	Z = bW
	goto A
bl:
	bY = (Z - X) >> 1
	goto bm
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cb
	ce = 0
	m.StepsLeft = b - 1
	de = Fn8750(m, l1, c+28, ce)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if df&4 == ce {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cf = dg - 4
	dh = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = dh - 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ch = di - 4
	if ch == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(ca)
	cb = aG
	cc = u
	cd = aG
	goto B
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	ca = 65512
	goto C
D:
	dd = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(dd)
	b9 = 0
	cb = b8
	cc = b9
	cd = b9
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	b5 = 1
	aG = b4 + aF<<(uint(b5)%32)
	b6 = aD + b5
	b7 = aa - aF
	if b6 < b7 {
		goto bo
	}
	u = b7
bp:
	if u < 0 {
		b8 = aG
		goto D
	}
	if 1023 < uint32(u) {
		goto bn
	}
	ca = u<<5 | 8
	goto C
ag:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	aE = base.I32_extend16_s(b2)
	if aE < 0 {
		goto bq
	}
	aa = aE >> 5
br:
	aF = aa >> 31 & aa
	if b2&17 == 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	b8 = h + aF<<1
	goto D
bq:
	aa = dc
	goto br
bs:
	if aE&2 != 0 {
		goto bu
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b3 != 0 {
		b4 = b3
		goto E
	}
	goto bt
bu:
	b4 = h
	goto E
bo:
	u = b6
	goto bp
a3:
	v = cj
	goto a4
}
func Fn10888(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, gU, d, ce, cf, gV, gW, gX, cg, ch, Y, aS, gY, gZ, g0, ci int32
	var aT, q, c, f, g1, n, g2, e, cj, aU, Z, aV, g3, ck, cl, g4 int32
	var cm, g5, aW, aa, cn, co, aX, aY, cp, g6, cq, g7, cr, cs, ct, g8 int32
	var aZ, h, a0, cu, a1, cv, g, cw, i, g9, ha, a2, hb, hc, hd, a3 int32
	var he, hf, hg, hh, a4, cx, cy, B, cz, hi, hj, cA, hk, hl, hm, cB int32
	var hn, ho, hp, hq, cC, hr, hs, ht, hu, cD, hv, hw, hx, hy, cE, hz int32
	var hA, hB, hC, cF, hD, hE, hF, cG, cH, C, cI, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, cJ, h4, ab, s, t, o, ac, a5, h5, cK, cL, h6, a6 int32
	var ad, cM, a7, a8, cN, h7, cO, cP, cQ, h8, cR, h9, cS, cT, D, cU int32
	var E, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, cV, F, ae, a9, iz, cW, cX int32
	var iA, ba, af, cY, bb, bc, cZ, iB, c0, c1, c2, iC, c3, iD, c4, c5 int32
	var bd, ag, iE, c6, c7, iF, c8, be, bf, c9, da, bg, bh, db, iG, dc int32
	var iH, dd, de, df, dg, u, G, dh, H, iI, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, di, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, dj, i5, dk, i6, ah, v, w, p, ai, bi, i7, dl, dm, i8, bj int32
	var aj, dn, bk, bl, do, i9, dp, dq, dr, ja, ds, jb, dt, du, I, dv int32
	var J, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, dw, K, ak, bm, jA, dx, dy int32
	var jB, bn, al, dz, bo, bp, dA, jC, dB, dC, dD, jD, dE, jE, dF, dG int32
	var bq, am, jF, dH, dI, jG, dJ, br, bs, dK, dL, bt, bu, dM, jH, dN int32
	var jI, dO, dP, dQ, dR, x, L, dS, N, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, dT, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, dU, j6, dV, j7, bv, an, bw, j8, dW, dX, j9, dY, ka, ao, bx int32
	var dZ, d0, by, bz, d1, kb, d2, kc, d3, d4, d5, kd, bA, d6, bB, ke int32
	var d7, d8, kf, bC, bD, kg, kh, d9, ea, S, eb, ec, ed, ki, kj, ee int32
	var bE, ef, eg, kk, kl, eh, km, ei, kn, ej, ko, kp, kq, kr, bF, ks int32
	var kt, ku, ek, el, O, kv, em, T, en, eo, ep, kw, kx, eq, bG, er int32
	var es, ky, kz, et, kA, eu, kB, ev, kC, kD, kE, ew, kF, ex, ey, bH int32
	var ez, ap, bI, kG, eA, eB, kH, bJ, bK, kI, kJ, eC, eD, U, eE, eF int32
	var eG, kK, kL, eH, bL, eI, eJ, kM, kN, eK, kO, eL, kP, eM, kQ, kR int32
	var kS, kT, bM, kU, kV, kW, eN, eO, P, kX, eP, V, eQ, eR, eS, kY int32
	var kZ, eT, bN, eU, eV, k0, k1, eW, k2, eX, k3, eY, k4, k5, k6, eZ int32
	var k7, e0, y, bO, r, k8, z, e1, k9, e2, bP, bQ, aq, la, e3, e4 int32
	var bR, ar, lb, lc, as, ld, le, lf, lg, e5, lh, li, e6, lj, lk, at int32
	var k, j, e7, ll, lm, e8, ln, lo, e9, fa, fb, fc, au, lp, av, fd int32
	var lq, fe, lr, ff, ls, fg, fh, fi, fj, lt, lu, fk, lv, lw, lx, bS int32
	var fl, fm, fn, aw, ly, ax, fo, lz, fp, lA, fq, lB, fr, fs, ft, fu int32
	var lC, lD, fv, lE, lF, fw, lG, bT, fx, fy, fz, ay, lH, az, fA, lI int32
	var fB, lJ, fC, lK, fD, fE, fF, fG, lL, lM, fH, fI, lN, lO, fJ, fK int32
	var fL, aA, lP, aB, fM, lQ, fN, lR, fO, lS, fP, fQ, fR, fS, lT, lU int32
	var fT, lV, fU, lW, lX, aC, lY, lZ, l4, bU, fV, fW, fX, aD, l5, aE int32
	var fY, l6, fZ, l7, f0, l8, f1, f2, f3, f4, l9, ma, f5, f6, f7, mb int32
	var mc, md, f8, f9, me, mf, W int32
	var ga, gb, mg, X, gc, l, gd, ge, gf, gg, gh, bV, aF, mh, bW, gi int64
	var mi, aG, bX, bY, gj, gk, gl, mj, gm, A, Q, bZ, b0, gn, gp, gq int64
	var mk, ml, aH, b1, gr, gs, gt, gu, b2, gv, aI, aJ, aK, b3, aL, b4 int64
	var aM, gw, gx, gy, gz, gA, gB, gC, gD, b5, b6, gE, b7, b8, gF, gG int64
	var gH, gI, b9, gJ, aN, aO, aP, ca, aQ, cb, aR, gK, gL, gM, gN, gO int64
	var gP, gQ, gR, cc, cd, gS, mm int64
	var gT float64
	_, _, _ = g2, kv, kX
	R = 0
	gU = m.G0
	d = gU - 464
	m.G0 = d
	ga = base.I64_reinterpret_f64(l1)
	gb = 9218868437227405312
	if ga&gb == gb {
		goto w
	}
	if 100 < uint32(l2) {
		goto x
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto y
	}
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e5
	lh = 48
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(lh)
	*(*int32)(unsafe.Add(a, uint32(d)+444)) = e5
i:
	if 0 <= ga {
		goto j
	}
	if base.F64_eq(l1, float64(0)) != 0 {
		goto z
	}
A:
	e6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e6 + 1
	lj = *(*int32)(unsafe.Add(a, uint32(l3)))
	lk = 45
	*(*uint8)(unsafe.Add(a, uint32(e6+lj))) = uint8(lk)
j:
	at = d + 32
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = *(*int32)(unsafe.Add(a, uint32(d)+444))
	if j <= 0 {
		goto B
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l3)))
	lF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fw = lE + lF
	if k <= j {
		goto C
	}
	if j != 0 {
		goto D
	}
E:
	lV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fU = lV + j
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fU + 1
	lW = *(*int32)(unsafe.Add(a, uint32(l3)))
	lX = 46
	*(*uint8)(unsafe.Add(a, uint32(lW+fU))) = uint8(lX)
	aC = k - j
	if aC != 0 {
		goto F
	}
G:
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l4 + aC
	bU = l2 - aC
	if bU <= 0 {
		goto d
	}
	fV = bU & 3
	if uint32(k-(j+l2)) <= 4294967292 {
		goto H
	}
I:
	f2 = fV
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f3 + f4
	l9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ma = 48
	*(*uint8)(unsafe.Add(a, uint32(f3+l9))) = uint8(ma)
	f5 = f2 - f4
	if f5 != 0 {
		f2 = f5
		goto J
	}
d:
	if l2 != 0 {
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f6&2 != 0 {
		goto K
	}
	f8 = f6
L:
	if f8&4 == 0 {
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f9 + 1
	me = *(*int32)(unsafe.Add(a, uint32(l3)))
	mf = 48
	*(*uint8)(unsafe.Add(a, uint32(f9+me))) = uint8(mf)
c:
	W = 1
e:
	m.G0 = d + 464
	m.StepsLeft = b
	return W
w:
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto M
	}
	cg = 0
	if base.F64_eq(l1, l1) != 0 {
		W = cg
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ch == 0 {
		W = cg
		goto e
	}
	Y = ch
k:
	m.StepsLeft = b - 1
	aS = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto N
	}
O:
	g0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = g0 + aS
	goto c
M:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ce == 0 {
		goto P
	}
	if base.F64_lt(l1, float64(0)) == 0 {
		Y = ce
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cf + 1
	gV = *(*int32)(unsafe.Add(a, uint32(l3)))
	gW = 45
	*(*uint8)(unsafe.Add(a, uint32(cf+gV))) = uint8(gW)
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = gX
	goto k
P:
	W = 0
	goto e
N:
	gY = *(*int32)(unsafe.Add(a, uint32(l3)))
	gZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, gY+gZ, Y, aS)
	goto O
x:
	W = 0
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = 410
	ci = 32
	aT = d + ci
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = aT
	mg = *(*int64)(unsafe.Add(a, uint32(d)+456))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = mg
	q = d + 16
	c = d + 28
	f = d + 444
	g1 = m.G0
	n = g1 - ci
	m.G0 = n
	gT = base.F64_abs(l1)
	X = base.I64_reinterpret_f64(gT)
	g2 = base.B2i32(X&9218868437227405312 == 0)
	if X&9218868437227405312 == 0 {
		goto Q
	}
	e = base.I32_wrap_i64(int64(uint64(X)>>52))&2047 - 1075
R:
	cj = base.B2i32(l2 < 21) & base.B2i32(e < 21)
	if cj == 0 {
		goto l
	}
	gc = X & 4503599627370495
	if X&9218868437227405312 == 0 {
		goto S
	}
	l = gc | 4503599627370496
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if 12 <= e {
		goto U
	}
	if 0 <= e {
		goto V
	}
	if 4294967244 <= uint32(e) {
		goto W
	}
	if uint32(e) <= 4294967167 {
		goto X
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ez
	b7 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = b7
	ap = n + 8
	bI = ez - e
	if uint32(bI) <= 64 {
		goto Y
	}
	if e == -64 {
		goto Z
	}
	if e == -128 {
		aN = 0
		aO = l
		goto m
	}
	aN = int64(uint64(l) >> (uint(base.I64_extend_i32_u(-64-e)) % 64))
	aO = l << (uint(base.I64_extend_i32_u(e+128)) % 64)
m:
	if l2 <= 0 {
		goto aa
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ap)))
	aP = 63
	ca = aN
	aQ = aO
	bM = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(ca|aQ == 0) == 0 {
		goto ac
	}
	gR = 0
	P = 128 - bM
	cc = gR
	cd = gR
n:
	kX = base.B2i32(64 < P)
	if 64 < P {
		goto ad
	}
	gS = cd
ae:
	if 64 < P {
		goto af
	}
	eP = -1
ag:
	if int64(uint64(gS)>>(uint(base.I64_extend_i32_u(eP+P))%64))&1 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(ap)))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eQ == 0 {
		eZ = V
		goto o
	}
	eR = 1
	eS = V + eQ - eR
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	kZ = kY + eR
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(kZ)
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= eT {
		goto ah
	}
ai:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if k4 != 58 {
		goto a
	}
	k5 = 49
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(k5)
	k6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k6 + 1
a:
	y = base.I32_wrap_i64(b7)
f:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO <= 0 {
		as = bO
		goto g
	}
	r = bO
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+(y-1)))))
	if k8 != 48 {
		goto ak
	}
	bP = 1
	bQ = r - bP
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if uint32(bP) < uint32(bQ+bP) {
		r = bQ
		goto aj
	}
	as = 0
g:
	ld = 0
	*(*uint8)(unsafe.Add(a, uint32(as+y))) = uint8(ld)
	le = *(*int32)(unsafe.Add(a, uint32(c)))
	if le != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0 - l2
l:
	m.G0 = n + 32
	if cj != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = 410
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = aT
	mm = *(*int64)(unsafe.Add(a, uint32(d)+448))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mm
	m.StepsLeft = b - 1
	Fn10875(m, gT, 2, l2, d+8, c, f)
	a = m.M
	b = m.StepsLeft
	lf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lg = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+lf))) = uint8(lg)
	goto i
Q:
	e = -1074
	goto R
S:
	l = gc
	goto T
U:
	if 18 <= uint32(e) {
		goto al
	}
	gg = int64(762939453125) << (uint(base.I64_extend_i32_u(17-e)) % 64)
	gh = base.I64_div_u_s(l, gg)
	bV = gh
	aF = (l - gh*gg) << (uint(base.I64_extend_i32_u(e)) % 64)
am:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if bV == 0 {
		goto an
	}
	Z = base.I32_wrap_i64(bV)
	aV = R
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = 10
	cl = base.I32_div_u_s(Z, ck)
	g4 = Z - cl*ck | 48
	*(*uint8)(unsafe.Add(a, uint32(aU+(aV+g3)))) = uint8(g4)
	cm = aV + 1
	if 9 < uint32(Z) {
		Z = cl
		aV = cm
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = cm
	aa = g5
ap:
	cn = aa + aW
	co = cn - 1
	if aa < co {
		goto aq
	}
	aZ = cn
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = 2
	mh = base.I64_div_u_s(aF, int64(100000000000000))
	cu = base.I32_wrap_i64(mh)
	a1 = 65535
	cv = cu & a1
	g = 10
	cw = base.I32_div_u_s(cv, g)
	i = 48
	g9 = cu - cw*g | i
	*(*uint8)(unsafe.Add(a, uint32(h+aZ+a0))) = uint8(g9)
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 1
	hb = base.I32_rem_u_s(cw, g)
	hc = hb | i
	*(*uint8)(unsafe.Add(a, uint32(h+ha+a2))) = uint8(hc)
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = 100
	he = base.I32_div_u_s(cv, a3)
	hf = base.I32_rem_u_s(he, g)
	hg = hf | i
	*(*uint8)(unsafe.Add(a, uint32(h+hd))) = uint8(hg)
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 3
	cx = hh + a4
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	cy = 6
	bW = 10000000
	gi = base.I64_div_u_s(aF, bW)
	mi = base.I64_rem_u_s(gi, bW)
	B = base.I32_wrap_i64(mi)
	cz = base.I32_div_u_s(B, g)
	hi = B - cz*g | i
	*(*uint8)(unsafe.Add(a, uint32(h+cx+cy))) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = 5
	hk = base.I32_rem_u_s(cz, g)
	hl = hk | i
	*(*uint8)(unsafe.Add(a, uint32(h+hj+cA))) = uint8(hl)
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = 4
	hn = base.I32_div_u_s(B, a3)
	ho = base.I32_rem_u_s(hn, g)
	hp = ho | i
	*(*uint8)(unsafe.Add(a, uint32(h+hm+cB))) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = 1000
	hr = base.I32_div_u_s(B, cC)
	hs = base.I32_rem_u_s(hr, g)
	ht = hs | i
	*(*uint8)(unsafe.Add(a, uint32(h+hq+a4))) = uint8(ht)
	hu = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = 10000
	hv = base.I32_div_u_s(B, cD)
	hw = base.I32_rem_u_s(hv, g)
	hx = hw | i
	*(*uint8)(unsafe.Add(a, uint32(h+hu+a0))) = uint8(hx)
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = 100000
	hz = base.I32_div_u_s(B, cE)
	hA = base.I32_rem_u_s(hz, g)
	hB = hA | i
	*(*uint8)(unsafe.Add(a, uint32(h+hy+a2))) = uint8(hB)
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = 1000000
	hD = base.I32_div_u_s(B, cF)
	hE = hD | i
	*(*uint8)(unsafe.Add(a, uint32(h+hC))) = uint8(hE)
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = 7
	cH = hF + cG
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	C = base.I32_wrap_i64(aF - gi*bW)
	cI = base.I32_div_u_s(C, g)
	hG = C - cI*g | i
	*(*uint8)(unsafe.Add(a, uint32(h+cH+cy))) = uint8(hG)
	hH = *(*int32)(unsafe.Add(a, uint32(c)))
	hI = base.I32_rem_u_s(cI, g)
	hJ = hI | i
	*(*uint8)(unsafe.Add(a, uint32(h+hH+cA))) = uint8(hJ)
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	hL = base.I32_div_u_s(C, a3)
	hM = base.I32_rem_u_s(hL, g)
	hN = hM | i
	*(*uint8)(unsafe.Add(a, uint32(h+hK+cB))) = uint8(hN)
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	hP = base.I32_div_u_s(C, cC)
	hQ = base.I32_rem_u_s(hP&a1, g)
	hR = hQ | i
	*(*uint8)(unsafe.Add(a, uint32(h+hO+a4))) = uint8(hR)
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	hT = base.I32_div_u_s(C, cD)
	hU = base.I32_rem_u_s(hT&a1, g)
	hV = hU | i
	*(*uint8)(unsafe.Add(a, uint32(h+hS+a0))) = uint8(hV)
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	hX = base.I32_div_u_s(C, cE)
	hY = base.I32_rem_u_s(hX&255, g)
	hZ = hY | i
	*(*uint8)(unsafe.Add(a, uint32(h+hW+a2))) = uint8(hZ)
	h0 = *(*int32)(unsafe.Add(a, uint32(c)))
	h1 = base.I32_div_u_s(C, cF)
	h2 = h1 | i
	*(*uint8)(unsafe.Add(a, uint32(h+h0))) = uint8(h2)
	h3 = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = h3 + cG
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	y = h4
	goto f
al:
	gd = l << (uint(base.I64_extend_i32_u(e-17)) % 64)
	ge = 762939453125
	gf = base.I64_div_u_s(gd, ge)
	bV = gf
	aF = (gd - gf*ge) << 17
	goto am
an:
	aW = R
	aa = 0
	goto ap
aq:
	aX = aa
	aY = co
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = aX + aU
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	cq = aY + aU
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(g7)
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(g6)
	cr = 1
	cs = aX + cr
	ct = aY - cr
	if cs < ct {
		aX = cs
		aY = ct
		goto as
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = g8 + aW
	goto ar
V:
	aG = l << (uint(base.I64_extend_i32_u(e)) % 64)
	bX = *(*int64)(unsafe.Add(a, uint32(q)))
	ab = 0
	bY = 10000000
	gj = base.I64_div_u_s(aG, bY)
	gk = base.I64_rem_u_s(gj, bY)
	s = base.I32_wrap_i64(gk)
	gl = aG - gj*bY
	t = base.I32_wrap_i64(gl)
	if 100000000000000 <= uint64(aG) {
		goto at
	}
	F = base.I32_wrap_i64(bX)
	if base.B2i32(gk == 0) == 0 {
		goto au
	}
	if base.B2i32(gl == 0) == 0 {
		goto av
	}
	be = ab
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = be + bf
	da = c9 - 1
	if da <= bf {
		dk = c9
		goto ax
	}
	bg = da
	bh = bf
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = F + bh
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	dc = bg + F
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(iH)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(iG)
	dd = 1
	de = bh + dd
	df = bg - dd
	if de < df {
		bg = df
		bh = de
		goto ay
	}
	dj = be
az:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	dk = i5 + dj
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i6
	y = base.I32_wrap_i64(bX)
	goto f
p:
	G = 10
	dh = base.I32_div_u_s(t, G)
	H = 48
	iI = t - dh*G | H
	*(*uint8)(unsafe.Add(a, uint32(dg+u+6))) = uint8(iI)
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	iK = base.I32_rem_u_s(dh, G)
	iL = iK | H
	*(*uint8)(unsafe.Add(a, uint32(u+iJ+5))) = uint8(iL)
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	iN = base.I32_div_u_s(t, int32(100))
	iO = base.I32_rem_u_s(iN, G)
	iP = iO | H
	*(*uint8)(unsafe.Add(a, uint32(u+iM+4))) = uint8(iP)
	iQ = *(*int32)(unsafe.Add(a, uint32(c)))
	iR = base.I32_div_u_s(t, int32(1000))
	di = 65535
	iS = base.I32_rem_u_s(iR&di, G)
	iT = iS | H
	*(*uint8)(unsafe.Add(a, uint32(u+iQ+3))) = uint8(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(c)))
	iV = base.I32_div_u_s(t, int32(10000))
	iW = base.I32_rem_u_s(iV&di, G)
	iX = iW | H
	*(*uint8)(unsafe.Add(a, uint32(u+iU+2))) = uint8(iX)
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	iZ = base.I32_div_u_s(t, int32(100000))
	i0 = base.I32_rem_u_s(iZ&255, G)
	i1 = i0 | H
	*(*uint8)(unsafe.Add(a, uint32(u+iY+1))) = uint8(i1)
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	i3 = base.I32_div_u_s(t, int32(1000000))
	i4 = i3 | H
	*(*uint8)(unsafe.Add(a, uint32(u+i2))) = uint8(i4)
	dj = 7
	goto az
at:
	mj = base.I64_div_u_s(aG, int64(100000000000000))
	o = base.I32_wrap_i64(bX)
	ac = base.I32_wrap_i64(mj)
	a5 = ab
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = 10
	cL = base.I32_div_u_s(ac, cK)
	h6 = ac - cL*cK | 48
	*(*uint8)(unsafe.Add(a, uint32(o+(a5+h5)))) = uint8(h6)
	a6 = a5 + 1
	if 9 < uint32(ac) {
		ac = cL
		a5 = a6
		goto aA
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	cM = ad + a6
	if ad < cM-1 {
		goto aB
	}
	cS = ad
aC:
	cT = cS + a6
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	D = 10
	cU = base.I32_div_u_s(s, D)
	E = 48
	ia = s - cU*D | E
	*(*uint8)(unsafe.Add(a, uint32(o+cT+6))) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	ic = base.I32_rem_u_s(cU, D)
	id = ic | E
	*(*uint8)(unsafe.Add(a, uint32(o+ib+5))) = uint8(id)
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	ig = base.I32_div_u_s(s, int32(100))
	ih = base.I32_rem_u_s(ig, D)
	ii = ih | E
	*(*uint8)(unsafe.Add(a, uint32(o+ie+4))) = uint8(ii)
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	ik = base.I32_div_u_s(s, int32(1000))
	il = base.I32_rem_u_s(ik, D)
	im = il | E
	*(*uint8)(unsafe.Add(a, uint32(o+ij+3))) = uint8(im)
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	io = base.I32_div_u_s(s, int32(10000))
	ip = base.I32_rem_u_s(io, D)
	iq = ip | E
	*(*uint8)(unsafe.Add(a, uint32(o+in+2))) = uint8(iq)
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	is = base.I32_div_u_s(s, int32(100000))
	it = base.I32_rem_u_s(is, D)
	iu = it | E
	*(*uint8)(unsafe.Add(a, uint32(o+ir+1))) = uint8(iu)
	iv = *(*int32)(unsafe.Add(a, uint32(c)))
	iw = base.I32_div_u_s(s, int32(1000000))
	ix = iw | E
	*(*uint8)(unsafe.Add(a, uint32(o+iv))) = uint8(ix)
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = iy + 7
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	dg = cV
	u = o
	goto p
aB:
	a7 = ad
	a8 = cM
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = o + a7
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = 1
	cP = a8 - cO
	cQ = cP + o
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(h8)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(h7)
	cR = a7 + cO
	if cR < a8-2 {
		a7 = cR
		a8 = cP
		goto aD
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = h9
	goto aC
au:
	ae = s
	a9 = ab
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	cW = 10
	cX = base.I32_div_u_s(ae, cW)
	iA = ae - cX*cW | 48
	*(*uint8)(unsafe.Add(a, uint32(F+(a9+iz)))) = uint8(iA)
	ba = a9 + 1
	if 9 < uint32(ae) {
		ae = cX
		a9 = ba
		goto aE
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = ba + af
	if af < cY-1 {
		goto aF
	}
	c4 = af
aG:
	c5 = c4 + ba
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	dg = c5
	u = F
	goto p
aF:
	bb = cY
	bc = af
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = F + bc
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = 1
	c1 = bb - c0
	c2 = c1 + F
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(iB)
	c3 = bc + c0
	if c3 < bb-2 {
		bb = c1
		bc = c3
		goto aH
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	c4 = iD
	goto aG
av:
	bd = ab
	ag = t
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = 10
	c7 = base.I32_div_u_s(ag, c6)
	iF = ag - c7*c6 | 48
	*(*uint8)(unsafe.Add(a, uint32(F+(bd+iE)))) = uint8(iF)
	c8 = bd + 1
	if 9 < uint32(ag) {
		bd = c8
		ag = c7
		goto aI
	}
	be = c8
	goto aw
W:
	gm = base.I64_extend_i32_u(0 - e)
	A = int64(uint64(l) >> (uint(gm) % 64))
	Q = l - A<<(uint(gm)%64)
	if 4294967296 <= uint64(A) {
		goto aJ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(A == 0) == 0 {
		goto aK
	}
	ao = R
	bx = R
aL:
	dZ = ao + bx
	d0 = dZ - 1
	if ao < d0 {
		goto aM
	}
	bA = dZ
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	ml = *(*int64)(unsafe.Add(a, uint32(q)))
	d6 = bA
	aH = ml
aO:
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(n))) = aH
	bB = 0 - e
	if uint32(bB) <= 64 {
		goto aP
	}
	if e == -64 {
		goto aQ
	}
	if e == -128 {
		aI = 0
		aJ = Q
		goto q
	}
	aI = int64(uint64(Q) >> (uint(base.I64_extend_i32_u(-64-e)) % 64))
	aJ = Q << (uint(base.I64_extend_i32_u(e+128)) % 64)
q:
	if l2 <= 0 {
		goto aR
	}
	kr = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = 63
	b3 = aI
	aL = aJ
	bF = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(b3|aL == 0) == 0 {
		goto aT
	}
	gD = 0
	O = 128 - bF
	b5 = gD
	b6 = gD
r:
	kv = base.B2i32(64 < O)
	if 64 < O {
		goto aU
	}
	gE = b6
aV:
	if 64 < O {
		goto aW
	}
	em = -1
aX:
	if int64(uint64(gE)>>(uint(base.I64_extend_i32_u(em+O))%64))&1 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en == 0 {
		ew = T
		goto s
	}
	eo = 1
	ep = T + en - eo
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	kx = kw + eo
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(kx)
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= eq {
		goto aY
	}
aZ:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if kC != 58 {
		goto b
	}
	kD = 49
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(kD)
	kE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = kE + 1
b:
	y = base.I32_wrap_i64(aH)
	goto f
aJ:
	bZ = *(*int64)(unsafe.Add(a, uint32(q)))
	ah = 0
	b0 = 10000000
	gn = base.I64_div_u_s(A, b0)
	gp = base.I64_rem_u_s(gn, b0)
	v = base.I32_wrap_i64(gp)
	gq = A - gn*b0
	w = base.I32_wrap_i64(gq)
	if 100000000000000 <= uint64(A) {
		goto a0
	}
	K = base.I32_wrap_i64(bZ)
	if base.B2i32(gp == 0) == 0 {
		goto a1
	}
	if base.B2i32(gq == 0) == 0 {
		goto a2
	}
	br = ah
a3:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	dK = br + bs
	dL = dK - 1
	if dL <= bs {
		dV = dK
		goto a4
	}
	bt = dL
	bu = bs
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = K + bu
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	dN = bt + K
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(jH)
	dO = 1
	dP = bu + dO
	dQ = bt - dO
	if dP < dQ {
		bt = dQ
		bu = dP
		goto a5
	}
	dU = br
a6:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = j6 + dU
a4:
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	j7 = *(*int32)(unsafe.Add(a, uint32(c)))
	d6 = j7
	aH = bZ
	goto aO
t:
	L = 10
	dS = base.I32_div_u_s(w, L)
	N = 48
	jJ = w - dS*L | N
	*(*uint8)(unsafe.Add(a, uint32(dR+x+6))) = uint8(jJ)
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	jL = base.I32_rem_u_s(dS, L)
	jM = jL | N
	*(*uint8)(unsafe.Add(a, uint32(x+jK+5))) = uint8(jM)
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	jO = base.I32_div_u_s(w, int32(100))
	jP = base.I32_rem_u_s(jO, L)
	jQ = jP | N
	*(*uint8)(unsafe.Add(a, uint32(x+jN+4))) = uint8(jQ)
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	jS = base.I32_div_u_s(w, int32(1000))
	dT = 65535
	jT = base.I32_rem_u_s(jS&dT, L)
	jU = jT | N
	*(*uint8)(unsafe.Add(a, uint32(x+jR+3))) = uint8(jU)
	jV = *(*int32)(unsafe.Add(a, uint32(c)))
	jW = base.I32_div_u_s(w, int32(10000))
	jX = base.I32_rem_u_s(jW&dT, L)
	jY = jX | N
	*(*uint8)(unsafe.Add(a, uint32(x+jV+2))) = uint8(jY)
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	j0 = base.I32_div_u_s(w, int32(100000))
	j1 = base.I32_rem_u_s(j0&255, L)
	j2 = j1 | N
	*(*uint8)(unsafe.Add(a, uint32(x+jZ+1))) = uint8(j2)
	j3 = *(*int32)(unsafe.Add(a, uint32(c)))
	j4 = base.I32_div_u_s(w, int32(1000000))
	j5 = j4 | N
	*(*uint8)(unsafe.Add(a, uint32(x+j3))) = uint8(j5)
	dU = 7
	goto a6
a0:
	mk = base.I64_div_u_s(A, int64(100000000000000))
	p = base.I32_wrap_i64(bZ)
	ai = base.I32_wrap_i64(mk)
	bi = ah
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = 10
	dm = base.I32_div_u_s(ai, dl)
	i8 = ai - dm*dl | 48
	*(*uint8)(unsafe.Add(a, uint32(p+(bi+i7)))) = uint8(i8)
	bj = bi + 1
	if 9 < uint32(ai) {
		ai = dm
		bi = bj
		goto a7
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	dn = aj + bj
	if aj < dn-1 {
		goto a8
	}
	dt = aj
a9:
	du = dt + bj
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	I = 10
	dv = base.I32_div_u_s(v, I)
	J = 48
	jc = v - dv*I | J
	*(*uint8)(unsafe.Add(a, uint32(p+du+6))) = uint8(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	je = base.I32_rem_u_s(dv, I)
	jf = je | J
	*(*uint8)(unsafe.Add(a, uint32(p+jd+5))) = uint8(jf)
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	jh = base.I32_div_u_s(v, int32(100))
	ji = base.I32_rem_u_s(jh, I)
	jj = ji | J
	*(*uint8)(unsafe.Add(a, uint32(p+jg+4))) = uint8(jj)
	jk = *(*int32)(unsafe.Add(a, uint32(c)))
	jl = base.I32_div_u_s(v, int32(1000))
	jm = base.I32_rem_u_s(jl, I)
	jn = jm | J
	*(*uint8)(unsafe.Add(a, uint32(p+jk+3))) = uint8(jn)
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	jp = base.I32_div_u_s(v, int32(10000))
	jq = base.I32_rem_u_s(jp, I)
	jr = jq | J
	*(*uint8)(unsafe.Add(a, uint32(p+jo+2))) = uint8(jr)
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	jt = base.I32_div_u_s(v, int32(100000))
	ju = base.I32_rem_u_s(jt, I)
	jv = ju | J
	*(*uint8)(unsafe.Add(a, uint32(p+js+1))) = uint8(jv)
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	jx = base.I32_div_u_s(v, int32(1000000))
	jy = jx | J
	*(*uint8)(unsafe.Add(a, uint32(p+jw))) = uint8(jy)
	jz = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = jz + 7
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	dR = dw
	x = p
	goto t
a8:
	bk = aj
	bl = dn
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = p + bk
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	dp = 1
	dq = bl - dp
	dr = dq + p
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(ja)
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(i9)
	ds = bk + dp
	if ds < bl-2 {
		bk = ds
		bl = dq
		goto ba
	}
	jb = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = jb
	goto a9
a1:
	ak = v
	bm = ah
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = 10
	dy = base.I32_div_u_s(ak, dx)
	jB = ak - dy*dx | 48
	*(*uint8)(unsafe.Add(a, uint32(K+(bm+jA)))) = uint8(jB)
	bn = bm + 1
	if 9 < uint32(ak) {
		ak = dy
		bm = bn
		goto bb
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = bn + al
	if al < dz-1 {
		goto bc
	}
	dF = al
bd:
	dG = dF + bn
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	dR = dG
	x = K
	goto t
bc:
	bo = dz
	bp = al
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = K + bp
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	dB = 1
	dC = bo - dB
	dD = dC + K
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(jD)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(jC)
	dE = bp + dB
	if dE < bo-2 {
		bo = dC
		bp = dE
		goto be
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = jE
	goto bd
a2:
	bq = ah
	am = w
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = 10
	dI = base.I32_div_u_s(am, dH)
	jG = am - dI*dH | 48
	*(*uint8)(unsafe.Add(a, uint32(K+(bq+jF)))) = uint8(jG)
	dJ = bq + 1
	if 9 < uint32(am) {
		bq = dJ
		am = dI
		goto bf
	}
	br = dJ
	goto a3
aK:
	an = base.I32_wrap_i64(A)
	bw = R
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = 10
	dX = base.I32_div_u_s(an, dW)
	j9 = an - dX*dW | 48
	*(*uint8)(unsafe.Add(a, uint32(bv+(bw+j8)))) = uint8(j9)
	dY = bw + 1
	if 9 < uint32(an) {
		an = dX
		bw = dY
		goto bg
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = ka
	bx = dY
	goto aL
aM:
	by = ao
	bz = d0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = by + bv
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	d2 = bz + bv
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(kc)
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(kb)
	d3 = 1
	d4 = by + d3
	d5 = bz - d3
	if d4 < d5 {
		by = d4
		bz = d5
		goto bh
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = kd + bx
	goto aN
s:
	kF = 49
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(kF)
	ex = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	goto b
aP:
	if 0 < l2 {
		goto bi
	}
	b2 = Q
	ea = bB
bj:
	gv = 0
	if base.B2i32(b2 == gv)|base.B2i32(int64(uint64(b2)>>(uint(base.I64_extend_i32_u(ea-1))%64))&1 == gv) != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if eb == 0 {
		ew = S
		goto s
	}
	ec = 1
	ed = S + eb - ec
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	kj = ki + ec
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(kj)
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= ee {
		goto bk
	}
bl:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ko != 58 {
		goto b
	}
	kp = 49
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kp)
	kq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = kq + 1
	goto b
bi:
	ke = *(*int32)(unsafe.Add(a, uint32(n)))
	b1 = Q
	d7 = l2
	d8 = bB
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b1 == 0 {
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)))
	gr = b1 * 5
	bC = 1
	bD = d8 - bC
	gs = base.I64_extend_i32_u(bD)
	gt = int64(uint64(gr) >> (uint(gs) % 64))
	kg = base.I32_wrap_i64(gt) + 48
	*(*uint8)(unsafe.Add(a, uint32(ke+kf))) = uint8(kg)
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kh + bC
	gu = gr - base.I64_extend32_s(gt)<<(uint(gs)%64)
	d9 = d7 - bC
	if d9 != 0 {
		b1 = gu
		d7 = d9
		d8 = bD
		goto bm
	}
	b2 = gu
	ea = bD
	goto bj
bk:
	bE = ee + 1
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = S + bE
	eg = ef - 2
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if kk != 58 {
		goto b
	}
	kl = 48
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(kl)
	eh = ef - 3
	km = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	ei = 1
	kn = km + ei
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(kn)
	ej = bE - ei
	if 2 < uint32(ej) {
		bE = ej
		goto bn
	}
	goto bl
aQ:
	aI = Q
	aJ = 0
	goto q
aR:
	O = 128
	b5 = aI
	b6 = aJ
	goto r
aT:
	ks = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = 5
	aM = 32
	gw = 4294967295
	gx = aL & gw * b4
	gy = int64(uint64(aL)>>(uint(aM)%64))*b4 + int64(uint64(gx)>>(uint(aM)%64))
	gz = b3*b4 + int64(uint64(gy)>>(uint(aM)%64))
	gA = int64(uint64(gz) >> (uint(aK) % 64))
	kt = base.I32_wrap_i64(gA) + 48
	*(*uint8)(unsafe.Add(a, uint32(kr+ks))) = uint8(kt)
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	ek = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ku + ek
	gB = gz - base.I64_extend32_s(gA)<<(uint(aK)%64)
	gC = gx&gw | gy<<(uint(aM)%64)
	el = bF + ek
	if l2 != el {
		aK = aK - 1
		b3 = gB
		aL = gC
		bF = el
		goto aS
	}
	O = 128 - l2
	b5 = gB
	b6 = gC
	goto r
aU:
	gE = b5
	goto aV
aW:
	em = -65
	goto aX
aY:
	bG = eq + 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = T + bG
	es = er - 2
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if ky != 58 {
		goto b
	}
	kz = 48
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(kz)
	et = er - 3
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	eu = 1
	kB = kA + eu
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(kB)
	ev = bG - eu
	if 2 < uint32(ev) {
		bG = ev
		goto bo
	}
	goto aZ
X:
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	*(*int32)(unsafe.Add(a, uint32(f))) = bH - l2
	y = ey
	goto f
o:
	k7 = 49
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(k7)
	e0 = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	goto a
Y:
	if 0 < l2 {
		goto bp
	}
	b9 = l
	eD = bI
bq:
	gJ = 0
	if base.B2i32(b9 == gJ)|base.B2i32(int64(uint64(b9)>>(uint(base.I64_extend_i32_u(eD-1))%64))&1 == gJ) != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(ap)))
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if eE == 0 {
		eZ = U
		goto o
	}
	eF = 1
	eG = U + eE - eF
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	kL = kK + eF
	*(*uint8)(unsafe.Add(a, uint32(eG))) = uint8(kL)
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= eH {
		goto br
	}
bs:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if kQ != 58 {
		goto a
	}
	kR = 49
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(kR)
	kS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = kS + 1
	goto a
bp:
	kG = *(*int32)(unsafe.Add(a, uint32(ap)))
	b8 = l
	eA = l2
	eB = bI
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == 0 {
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)))
	gF = b8 * 5
	bJ = 1
	bK = eB - bJ
	gG = base.I64_extend_i32_u(bK)
	gH = int64(uint64(gF) >> (uint(gG) % 64))
	kI = base.I32_wrap_i64(gH) + 48
	*(*uint8)(unsafe.Add(a, uint32(kG+kH))) = uint8(kI)
	kJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kJ + bJ
	gI = gF - base.I64_extend32_s(gH)<<(uint(gG)%64)
	eC = eA - bJ
	if eC != 0 {
		b8 = gI
		eA = eC
		eB = bK
		goto bt
	}
	b9 = gI
	eD = bK
	goto bq
br:
	bL = eH + 1
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = U + bL
	eJ = eI - 2
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if kM != 58 {
		goto a
	}
	kN = 48
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(kN)
	eK = eI - 3
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	eL = 1
	kP = kO + eL
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(kP)
	eM = bL - eL
	if 2 < uint32(eM) {
		bL = eM
		goto bu
	}
	goto bs
Z:
	aN = l
	aO = 0
	goto m
aa:
	P = 128
	cc = aN
	cd = aO
	goto n
ac:
	kU = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = 5
	aR = 32
	gK = 4294967295
	gL = aQ & gK * cb
	gM = int64(uint64(aQ)>>(uint(aR)%64))*cb + int64(uint64(gL)>>(uint(aR)%64))
	gN = ca*cb + int64(uint64(gM)>>(uint(aR)%64))
	gO = int64(uint64(gN) >> (uint(aP) % 64))
	kV = base.I32_wrap_i64(gO) + 48
	*(*uint8)(unsafe.Add(a, uint32(kT+kU))) = uint8(kV)
	kW = *(*int32)(unsafe.Add(a, uint32(c)))
	eN = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = kW + eN
	gP = gN - base.I64_extend32_s(gO)<<(uint(aP)%64)
	gQ = gL&gK | gM<<(uint(aR)%64)
	eO = bM + eN
	if l2 != eO {
		aP = aP - 1
		ca = gP
		aQ = gQ
		bM = eO
		goto ab
	}
	P = 128 - l2
	cc = gP
	cd = gQ
	goto n
ad:
	gS = cc
	goto ae
af:
	eP = -65
	goto ag
ah:
	bN = eT + 1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = V + bN
	eV = eU - 2
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if k0 != 58 {
		goto a
	}
	k1 = 48
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(k1)
	eW = eU - 3
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	eX = 1
	k3 = k2 + eX
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(k3)
	eY = bN - eX
	if 2 < uint32(eY) {
		bN = eY
		goto bv
	}
	goto ai
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = bR - ar
	lb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lb - ar
	lc = *(*int32)(unsafe.Add(a, uint32(c)))
	as = lc
	goto g
bw:
	if z == 0 {
		as = r
		goto g
	}
	if r <= z {
		bR = r
		ar = z
		goto h
	}
	aq = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aq+e1))))
	*(*uint8)(unsafe.Add(a, uint32(y+aq))) = uint8(la)
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	e4 = aq + 1
	if e4+z < e3 {
		aq = e4
		goto bx
	}
	bR = e3
	ar = z
	goto h
ak:
	z = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = z + y
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if k9 != 48 {
		goto bw
	}
	e2 = z + 1
	if r != e2 {
		z = e2
		goto by
	}
	bR = r
	ar = r
	goto h
z:
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	if li&8 != 0 {
		goto j
	}
	goto A
B:
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e7 + 1
	ll = *(*int32)(unsafe.Add(a, uint32(l3)))
	lm = 48
	*(*uint8)(unsafe.Add(a, uint32(e7+ll))) = uint8(lm)
	if l2 <= 0 {
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e8 + 1
	ln = *(*int32)(unsafe.Add(a, uint32(l3)))
	lo = 46
	*(*uint8)(unsafe.Add(a, uint32(e8+ln))) = uint8(lo)
	if j == 0 {
		goto u
	}
	e9 = 0 - j
	fa = e9 & 3
	if uint32(j) <= 4294967292 {
		goto bz
	}
bA:
	fh = fa
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fi + fj
	lt = *(*int32)(unsafe.Add(a, uint32(l3)))
	lu = 48
	*(*uint8)(unsafe.Add(a, uint32(fi+lt))) = uint8(lu)
	fk = fh - fj
	if fk != 0 {
		fh = fk
		goto bB
	}
u:
	if k != 0 {
		goto bC
	}
bD:
	lx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = lx + k
	bS = j - k + l2
	if bS <= 0 {
		goto c
	}
	fl = bS & 3
	if uint32(k-(j+l2)) <= 4294967292 {
		goto bE
	}
bF:
	fs = fl
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fu = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ft + fu
	lC = *(*int32)(unsafe.Add(a, uint32(l3)))
	lD = 48
	*(*uint8)(unsafe.Add(a, uint32(ft+lC))) = uint8(lD)
	fv = fs - fu
	if fv != 0 {
		fs = fv
		goto bG
	}
	goto c
bz:
	fb = e9 & -4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fc + au
	lp = *(*int32)(unsafe.Add(a, uint32(l3)))
	av = 48
	*(*uint8)(unsafe.Add(a, uint32(fc+lp))) = uint8(av)
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fd + au
	lq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fd+lq))) = uint8(av)
	fe = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fe + au
	lr = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fe+lr))) = uint8(av)
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ff + au
	ls = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(ff+ls))) = uint8(av)
	fg = fb - 4
	if fg != 0 {
		fb = fg
		goto bH
	}
	if fa == 0 {
		goto u
	}
	goto bA
bC:
	lv = *(*int32)(unsafe.Add(a, uint32(l3)))
	lw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, lv+lw, at, k)
	goto bD
bE:
	fm = bS & 2147483644
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fn + aw
	ly = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = 48
	*(*uint8)(unsafe.Add(a, uint32(fn+ly))) = uint8(ax)
	fo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fo + aw
	lz = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fo+lz))) = uint8(ax)
	fp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fp + aw
	lA = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fp+lA))) = uint8(ax)
	fq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fq + aw
	lB = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fq+lB))) = uint8(ax)
	fr = fm - 4
	if fr != 0 {
		fm = fr
		goto bI
	}
	if fl == 0 {
		goto c
	}
	goto bF
C:
	if k != 0 {
		goto bJ
	}
bK:
	lG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = lG + k
	bT = j - k
	if bT <= 0 {
		goto v
	}
	fx = bT & 3
	if uint32(k-j) <= 4294967292 {
		goto bL
	}
bM:
	fE = fx
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fG = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fF + fG
	lL = *(*int32)(unsafe.Add(a, uint32(l3)))
	lM = 48
	*(*uint8)(unsafe.Add(a, uint32(fF+lL))) = uint8(lM)
	fH = fE - fG
	if fH != 0 {
		fE = fH
		goto bN
	}
v:
	if l2 <= 0 {
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fI + 1
	lN = *(*int32)(unsafe.Add(a, uint32(l3)))
	lO = 46
	*(*uint8)(unsafe.Add(a, uint32(fI+lN))) = uint8(lO)
	fJ = l2 & 3
	if 4 <= uint32(l2) {
		goto bO
	}
bP:
	fQ = fJ
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fR + fS
	lT = *(*int32)(unsafe.Add(a, uint32(l3)))
	lU = 48
	*(*uint8)(unsafe.Add(a, uint32(fR+lT))) = uint8(lU)
	fT = fQ - fS
	if fT != 0 {
		fQ = fT
		goto bQ
	}
	goto c
bJ:
	base.MemoryCopy(m, fw, at, k)
	goto bK
bL:
	fy = bT & 2147483644
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fz + ay
	lH = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = 48
	*(*uint8)(unsafe.Add(a, uint32(fz+lH))) = uint8(az)
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fA + ay
	lI = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fA+lI))) = uint8(az)
	fB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fB + ay
	lJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fB+lJ))) = uint8(az)
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fC + ay
	lK = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fC+lK))) = uint8(az)
	fD = fy - 4
	if fD != 0 {
		fy = fD
		goto bR
	}
	if fx == 0 {
		goto v
	}
	goto bM
bO:
	fK = l2 & 2147483644
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fL + aA
	lP = *(*int32)(unsafe.Add(a, uint32(l3)))
	aB = 48
	*(*uint8)(unsafe.Add(a, uint32(fL+lP))) = uint8(aB)
	fM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fM + aA
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fM+lQ))) = uint8(aB)
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fN + aA
	lR = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fN+lR))) = uint8(aB)
	fO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fO + aA
	lS = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fO+lS))) = uint8(aB)
	fP = fK - 4
	if fP != 0 {
		fK = fP
		goto bS
	}
	if fJ == 0 {
		goto c
	}
	goto bP
D:
	base.MemoryCopy(m, fw, at, j)
	goto E
F:
	lY = *(*int32)(unsafe.Add(a, uint32(l3)))
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, lY+lZ, at+j, aC)
	goto G
H:
	fW = bU & 2147483644
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fX + aD
	l5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aE = 48
	*(*uint8)(unsafe.Add(a, uint32(fX+l5))) = uint8(aE)
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fY + aD
	l6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fY+l6))) = uint8(aE)
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fZ + aD
	l7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fZ+l7))) = uint8(aE)
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f0 + aD
	l8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(f0+l8))) = uint8(aE)
	f1 = fW - 4
	if f1 != 0 {
		fW = f1
		goto bT
	}
	if fV == 0 {
		goto d
	}
	goto I
K:
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f7 + 1
	mb = *(*int32)(unsafe.Add(a, uint32(l3)))
	mc = 46
	*(*uint8)(unsafe.Add(a, uint32(f7+mb))) = uint8(mc)
	md = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = md
	goto L
}
