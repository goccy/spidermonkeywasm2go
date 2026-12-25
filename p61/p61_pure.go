//go:build !arm64 && !amd64

package p61

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p60"
	"sync/atomic"
	"unsafe"
)

func Fn25(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var dy, by, c, i, dz, dA, bz, bA, ay, af, bB, bC, az, dB, bD, bE int32
	var dC, bF, bG, aA, ag, bH, bI, aB, dD, bJ, dE, bK, bL, bM, aC, ah int32
	var bN, bO, ai, dF, bP, bQ, bR, bS, aD, aj, bT, bU, ak, dG, bV, C int32
	var aE, bW, bX, bY, aF, al, bZ, b0, l, b1, aG, b2, b3, aH, b4, b5 int32
	var aI, aJ, aK, b6, b7, aL, dH, b8, dI, O, am, b9, D, u, P, ca int32
	var aM, aN, cb, cc, dJ, cd, aO, aP, ce, aQ, aR, aS, cf, cg, ch, ci int32
	var cj, Q, v, R, ck, cl, cm, w, E, aT, aU, cn, co, dK, aV, cp int32
	var f, dL, x, cq, j, d, aW, cr, aX, cs, aY, ct, cu, dM, an, dN int32
	var ao, cv, cw, cx, cy, cz, cA, aZ, n, cB, dO, a0, y, dP, cC, ap int32
	var cD, a1, cE, dQ, a2, o, S, dR, a3, cF, a4, cG, cH, dS, a5, p int32
	var dT, a6, T, cI, a7, cJ, cK, dU, a8, a9, aq, dV, ar, F, as, G int32
	var cL, cM, cN, ba, cO, dW, q, H, z, U, bb, cP, cQ, cR, cS, cT int32
	var dX, dY, V, W, X, bc, cU, cV, bd, be, bf, cW, cX, bg, Y, bh int32
	var Z, at, cY, I, J, au, cZ, bi, bj, c0, c1, c2, bk, c3, bl, bm int32
	var c4, c5, bn, bo, bp, c6, c7, c8, c9, da, bq, aa, K, db, ab, ac int32
	var dc, k, e, br, dd, ad, de, dZ, L, df, dg, d0, dh, di, dj, A int32
	var dk, d1, dl, bs, dm, r, dn, d2, bt, av, do, s, dp, d3, bu, aw int32
	var bv, dq, ax, dr, d4, N, B, ae, d5, ds, dt, du, bw, bx, dv, d6 int32
	var t, g, h int32
	var d7, d8, dw, dx int64
	_, _ = d0, d5
	dy = m.G0
	by = 16
	c = dy - by
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	i = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	dz = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(i+2))))
	bz = int32(uint32(base.I32_clz(dz|dA<<(uint(by)%32))) >> 3)
	if bz != 4 {
		goto n
	}
	az = 0
o:
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(i)+3)))
	if dB == 128 {
		aB = az
		goto g
	}
	bD = 3
	bE = i + bD
	dC = *(*int32)(unsafe.Add(b, uint32(bE)))
	m.StepsLeft = a - 1
	Fn506(m, c+8, 45)
	b = m.M
	a = m.StepsLeft
	bF = int32(uint32(base.I32_clz(dC)) >> (uint(bD) % 32))
	if bF == 4 {
		aB = az
		goto g
	}
	bG = bF - 4
	aA = bE
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*int8)(unsafe.Add(b, uint32(aA))))
	if ag < 0 {
		l = ag
		goto b
	}
	m.StepsLeft = a - 1
	Fn506(m, c+8, ag)
	b = m.M
	a = m.StepsLeft
	bH = 1
	bI = bG + bH
	if bI != 0 {
		bG = bI
		aA = aA + bH
		goto p
	}
	aB = ag
g:
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(i)+7)))
	if dD == 128 {
		ai = aB
		goto h
	}
	bJ = i + 7
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(i+9))))
	bK = int32(*(*uint16)(unsafe.Add(b, uint32(bJ))))
	m.StepsLeft = a - 1
	Fn506(m, c+8, 45)
	b = m.M
	a = m.StepsLeft
	bL = int32(uint32(base.I32_clz(bK|dE<<16)) >> 3)
	if bL == 4 {
		ai = bK
		goto h
	}
	bM = bL - 4
	aC = bJ
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*int8)(unsafe.Add(b, uint32(aC))))
	if ah < 0 {
		l = ah
		goto b
	}
	m.StepsLeft = a - 1
	Fn506(m, c+8, ah)
	b = m.M
	a = m.StepsLeft
	bN = 1
	bO = bM + bN
	if bO != 0 {
		bM = bO
		aC = aC + bN
		goto q
	}
	ai = ah
h:
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(i)+10)))
	if dF == 128 {
		ak = ai
		goto i
	}
	bP = i + 10
	d7 = *(*int64)(unsafe.Add(b, uint32(bP)))
	bQ = 8
	m.StepsLeft = a - 1
	Fn506(m, c+bQ, 45)
	b = m.M
	a = m.StepsLeft
	bR = int32(uint32(base.I32_wrap_i64(base.I64_clz(d7))) >> 3)
	if bR == bQ {
		ak = ai
		goto i
	}
	bS = bR - 8
	aD = bP
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*int8)(unsafe.Add(b, uint32(aD))))
	if aj < 0 {
		l = aj
		goto b
	}
	m.StepsLeft = a - 1
	Fn506(m, c+8, aj)
	b = m.M
	a = m.StepsLeft
	bT = 1
	bU = bS + bT
	if bU != 0 {
		bS = bU
		aD = aD + bT
		goto r
	}
	ak = aj
i:
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(i)+18)))
	if dG == 128 {
		l = ak
		goto b
	}
	bV = 8
	C = c + bV
	aE = 45
	m.StepsLeft = a - 1
	Fn506(m, C, aE)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn506(m, C, 117)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn506(m, C, aE)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn506(m, C, 115)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn506(m, C, 100)
	b = m.M
	a = m.StepsLeft
	bW = i + 18
	d8 = *(*int64)(unsafe.Add(b, uint32(bW)))
	m.StepsLeft = a - 1
	Fn506(m, C, aE)
	b = m.M
	a = m.StepsLeft
	bX = int32(uint32(base.I32_wrap_i64(base.I64_clz(d8))) >> 3)
	if bX == bV {
		l = ak
		goto b
	}
	bY = bX - 8
	aF = bW
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*int8)(unsafe.Add(b, uint32(aF))))
	if al < 0 {
		l = al
		goto b
	}
	m.StepsLeft = a - 1
	Fn506(m, c+8, al)
	b = m.M
	a = m.StepsLeft
	bZ = 1
	b0 = bY + bZ
	if b0 != 0 {
		bY = b0
		aF = aF + bZ
		goto s
	}
	l = al
b:
	b1 = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if b1 == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(b, uint32(l3)))
	b8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if b8 == 0 {
		U = l
		goto d
	}
	dI = *(*int32)(unsafe.Add(b, uint32(c)+8))
	O = dI
	am = b8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = 1
	D = am - b9
	u = O + b9
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	ca = int32(uint32(P) >> 5)
	if ca != 4 {
		goto v
	}
	if P&16 == 0 {
		goto w
	}
	aM = D
	aN = u
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aM == 0 {
		goto y
	}
	cb = 1
	cc = aM - cb
	dJ = int32(*(*int8)(unsafe.Add(b, uint32(aN))))
	cd = aN + cb
	if dJ < 0 {
		aM = cc
		aN = cd
		goto x
	}
	aO = cc
	aP = cd
z:
	if aO != 0 {
		O = aP
		am = aO
		goto u
	}
	H = 0
	z = aP
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = z
	U = z
d:
	bb = dH
	cP = b1
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = 0
	cR = int32(*(*int8)(unsafe.Add(b, uint32(bb))))
	if cR < cQ {
		g = cQ
		h = U
		goto a
	}
	m.StepsLeft = a - 1
	Fn506(m, c+8, cR)
	b = m.M
	a = m.StepsLeft
	cS = 1
	cT = cP - cS
	if cT != 0 {
		bb = bb + cS
		cP = cT
		goto A
	}
	dX = *(*int32)(unsafe.Add(b, uint32(c)+8))
	dY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	V = dY
	W = U
	X = dX
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V != 0 {
		goto B
	}
	g = 0
	h = W
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = c + 16
	m.StepsLeft = a
	return
n:
	bA = bz - 4
	ay = i
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*int8)(unsafe.Add(b, uint32(ay))))
	if af < 0 {
		l = af
		goto b
	}
	m.StepsLeft = a - 1
	Fn506(m, c+8, af)
	b = m.M
	a = m.StepsLeft
	bB = 1
	bC = bA + bB
	if bC != 0 {
		bA = bC
		ay = ay + bB
		goto C
	}
	az = af
	goto o
t:
	aG = 0
	b2 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if b2 == aG {
		g = aG
		h = l
		goto a
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aH = int32(*(*int8)(unsafe.Add(b, uint32(b3))))
	if -97 < aH {
		g = aG
		h = l
		goto a
	}
	b4 = aH & 15
	if aH&16 == 0 {
		goto D
	}
	b5 = 1
	aI = b3 + b5
	aJ = b2 - b5
	aK = b4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aJ == 0 {
		goto F
	}
	b6 = int32(*(*int8)(unsafe.Add(b, uint32(aI))))
	b7 = b6&127 | aK<<7 + 16
	aL = 1
	if b6 < 0 {
		aI = aI + aL
		aJ = aJ - aL
		aK = b7
		goto E
	}
	g = aL
	h = b7
	goto a
D:
	g = 1
	h = b4
	goto a
F:
	g = 1
	h = aK
	goto a
k:
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(Q+f))))
	if dL != 30 {
		goto G
	}
	if uint32(v) < uint32(w) {
		goto H
	}
	x = Q + w
I:
	cq = v - w
	if uint32(cq) <= uint32(v) {
		goto J
	}
	j = 0
K:
	d = w - 1
	if 256 <= uint32(R) {
		goto L
	}
M:
	cr = j - d
	if uint32(d) < uint32(j) {
		goto N
	}
	aX = j
O:
	cs = 0
	if uint32(j) < uint32(cr) {
		goto P
	}
	aY = cr
Q:
	if f != 0 {
		goto R
	}
	an = cs
S:
	if uint32(f) < uint32(aX) {
		goto T
	}
	ao = aY
U:
	cv = 1
	if uint32(j) < uint32(d) {
		goto V
	}
	cw = x + d
W:
	cx = base.B2i32(uint32(ao) < uint32(an)) | base.B2i32(uint32(aY) < uint32(ao))
	if cx != 0 {
		goto X
	}
	cy = cw + an
Y:
	if cx != 0 {
		goto Z
	}
	cz = ao - an
aa:
	ba = cy
	cO = cz
ab:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = cO
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = ba
	if uint32(f) < uint32(E) {
		U = ba
		goto d
	}
	dW = m.G0
	q = dW - 32
	m.G0 = q
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = f
	dw = 154618822656
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = base.I64_extend_i32_u(q+8) | dw
	*(*int64)(unsafe.Add(b, uint32(q)+16)) = base.I64_extend_i32_u(q+12) | dw
	m.StepsLeft = a - 1
	Fn197(m, 8389145, q+16, 25338988)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = u
	if P == 30 {
		U = u
		goto d
	}
	H = 0
	z = 1
	goto c
ad:
	ce = P & 31
	if P&32 == 0 {
		goto ae
	}
	aQ = u
	aR = D
	aS = ce
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR == 0 {
		goto ag
	}
	cf = int32(*(*int8)(unsafe.Add(b, uint32(aQ))))
	cg = cf&127 | aS<<7 + 32
	ch = 1
	ci = aR - ch
	cj = aQ + ch
	if cf < 0 {
		aQ = cj
		aR = ci
		aS = cg
		goto af
	}
	Q = cj
	v = ci
	R = cg
l:
	ck = 1
	cl = 0
	cm = R & 255
	if cm != 0 {
		goto ah
	}
	w = 256
ai:
	if uint32(w) < uint32(v) {
		goto aj
	}
	E = v
ak:
	switch E {
	case 0:
		H = E
		z = ck
		goto c
	case 1:
		f = cl
		goto k
	default:
	}
	aT = cl
	aU = E
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = int32(uint32(aU) >> 1)
	co = cn + aT
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(Q+co))))
	if 30 < uint32(dK) {
		goto am
	}
	aV = co
an:
	cp = aU - cn
	if 1 < uint32(cp) {
		aT = aV
		aU = cp
		goto al
	}
	f = aV
	goto k
v:
	switch ca - 5 {
	case 0:
		H = D
		z = u
		goto c
	case 1, 2:
		goto ad
	default:
		goto ac
	}
w:
	aO = D
	aP = u
	goto z
y:
	H = 0
	z = O + am
	goto c
ae:
	Q = u
	v = D
	R = ce
	goto l
ag:
	Q = O + am
	v = 0
	R = aS
	goto l
ah:
	w = cm
	goto ai
aj:
	E = w
	goto ak
am:
	aV = aT
	goto an
G:
	H = 0
	z = ck
	goto c
H:
	x = 1
	goto I
J:
	j = cq
	goto K
ao:
	cA = j - d
	if uint32(d) < uint32(j) {
		goto ap
	}
	aZ = j
aq:
	n = f - 1
	if f != 0 {
		goto ar
	}
	a0 = 0
as:
	if uint32(j) < uint32(cA) {
		goto at
	}
	y = cA
au:
	if uint32(f) < uint32(aZ) {
		goto av
	}
	cC = y
aw:
	if uint32(j) < uint32(d) {
		goto ax
	}
	ap = x + d
ay:
	cD = y - d
	if uint32(d) < uint32(y) {
		goto az
	}
	a1 = y
aA:
	if f != 0 {
		goto aB
	}
	a2 = a0
aC:
	if uint32(y) < uint32(cD) {
		goto aD
	}
	o = cD
aE:
	if uint32(y) < uint32(d) {
		goto aF
	}
	S = d + ap
aG:
	if uint32(f) < uint32(a1) {
		goto aH
	}
	a3 = o
aI:
	if aW == 1 {
		ar = o
		F = a2
		as = S
		G = a3
		goto e
	}
	cF = o - d
	if uint32(d) < uint32(o) {
		goto aJ
	}
	a4 = o
aK:
	cG = a2 << 8
	if f != 0 {
		goto aL
	}
	a5 = cG
aM:
	if uint32(o) < uint32(cF) {
		goto aN
	}
	p = cF
aO:
	if uint32(f) < uint32(a4) {
		goto aP
	}
	a6 = p
aQ:
	if uint32(o) < uint32(d) {
		goto aR
	}
	T = d + S
aS:
	if aW == 2 {
		goto aT
	}
	cI = p - d
	if uint32(d) < uint32(p) {
		goto aU
	}
	a7 = p
aV:
	cJ = a5 << 8
	if f != 0 {
		goto aW
	}
	a8 = cJ
aX:
	if uint32(p) < uint32(d) {
		goto aY
	}
	a9 = T + d
aZ:
	if uint32(p) < uint32(cI) {
		goto a0
	}
	aq = cI
a1:
	if uint32(a7) <= uint32(f) {
		ar = aq
		F = a8
		as = a9
		G = aq
		goto e
	}
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(f+T))))
	ar = aq
	F = a8
	as = a9
	G = dV | a6<<8
e:
	cL = base.B2i32(uint32(ar) < uint32(G)) | base.B2i32(uint32(G) < uint32(F))
	if cL != 0 {
		goto a2
	}
	cM = F + as
a3:
	if cL != 0 {
		goto a4
	}
	cN = G - F
a5:
	ba = cM
	cO = cN
	goto ab
L:
	aW = int32(uint32(R)>>8) & 3
	if aW != 0 {
		goto ao
	}
	goto M
N:
	aX = d
	goto O
P:
	aY = cs
	goto Q
R:
	ct = f - 1
	if uint32(aX) <= uint32(ct) {
		goto a6
	}
	cu = x + ct
a7:
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(cu))))
	an = dM
	goto S
a6:
	cu = 8637602
	goto a7
T:
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(f+x))))
	ao = dN
	goto U
V:
	cw = cv
	goto W
X:
	cy = cv
	goto Y
Z:
	cz = 0
	goto aa
ap:
	aZ = d
	goto aq
ar:
	if uint32(aZ) <= uint32(n) {
		goto a8
	}
	cB = x + n
a9:
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(cB))))
	a0 = dO << 8
	goto as
a8:
	cB = 8637602
	goto a9
at:
	y = 0
	goto au
av:
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(f+x))))
	cC = dP
	goto aw
ax:
	ap = 1
	goto ay
az:
	a1 = d
	goto aA
aB:
	if uint32(a1) <= uint32(n) {
		goto ba
	}
	cE = n + ap
bb:
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	a2 = a0 | dQ
	goto aC
ba:
	cE = 8637602
	goto bb
aD:
	o = 0
	goto aE
aF:
	S = 1
	goto aG
aH:
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(f+ap))))
	a3 = dR | cC<<8
	goto aI
aJ:
	a4 = d
	goto aK
aL:
	if uint32(a4) <= uint32(n) {
		goto bc
	}
	cH = S + n
bd:
	dS = int32(*(*uint8)(unsafe.Add(b, uint32(cH))))
	a5 = cG | dS
	goto aM
bc:
	cH = 8637602
	goto bd
aN:
	p = 0
	goto aO
aP:
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(f+S))))
	a6 = dT | a3<<8
	goto aQ
aR:
	T = 1
	goto aS
aT:
	ar = p
	F = a5
	as = T
	G = a6
	goto e
aU:
	a7 = d
	goto aV
aW:
	if uint32(a7) <= uint32(n) {
		goto be
	}
	cK = T + n
bf:
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(cK))))
	a8 = cJ | dU
	goto aX
be:
	cK = 8637602
	goto bf
aY:
	a9 = 1
	goto aZ
a0:
	aq = 0
	goto a1
a2:
	cM = 1
	goto a3
a4:
	cN = 0
	goto a5
bg:
	dv = 0
	d6 = m.G0
	t = d6 - 32
	m.G0 = t
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = dv
	*(*int32)(unsafe.Add(b, uint32(t)+8)) = dv
	dx = 154618822656
	*(*int64)(unsafe.Add(b, uint32(t)+24)) = base.I64_extend_i32_u(t+8) | dx
	*(*int64)(unsafe.Add(b, uint32(t)+16)) = base.I64_extend_i32_u(t+12) | dx
	m.StepsLeft = a - 1
	Fn197(m, 8389145, t+16, 25339004)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Y = 0
	if l4 == Y {
		g = Y
		h = W
		goto a
	}
	bh = V
	Z = W
	at = X
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = 1
	I = bh - cY
	J = at + cY
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	cZ = int32(uint32(au) >> 5)
	if cZ != 4 {
		goto bj
	}
	if au&16 == 0 {
		goto bk
	}
	bi = J
	bj = I
	c0 = Z
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bj == 0 {
		g = Y
		h = c0
		goto a
	}
	c1 = 1
	c2 = bj - c1
	bk = int32(*(*int8)(unsafe.Add(b, uint32(bi))))
	c3 = bi + c1
	if bk < 0 {
		bi = c3
		bj = c2
		c0 = bk
		goto bl
	}
	bl = c2
	bm = bk
	c4 = c3
bm:
	if bl != 0 {
		bh = bl
		Z = bm
		at = c4
		goto bi
	}
	g = Y
	h = bm
	goto a
B:
	bc = int32(*(*int8)(unsafe.Add(b, uint32(X))))
	if -97 < bc {
		goto bh
	}
	cU = bc & 15
	if bc&16 == 0 {
		goto bn
	}
	cV = 1
	bd = X + cV
	be = V - cV
	bf = cU
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be == 0 {
		goto bp
	}
	cW = int32(*(*int8)(unsafe.Add(b, uint32(bd))))
	cX = cW&127 | bf<<7 + 16
	bg = 1
	if cW < 0 {
		bd = bd + bg
		be = be - bg
		bf = cX
		goto bo
	}
	g = bg
	h = cX
	goto a
bn:
	g = 1
	h = cU
	goto a
bp:
	g = 1
	h = bf
	goto a
bq:
	c5 = au & 31
	if au&32 == 0 {
		bq = J
		aa = c5
		K = I
		goto m
	}
	bn = J
	bo = c5
	bp = I
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bp == 0 {
		goto bs
	}
	c6 = int32(*(*int8)(unsafe.Add(b, uint32(bn))))
	c7 = c6&127 | bo<<7 + 32
	c8 = 1
	c9 = bp - c8
	da = bn + c8
	if c6 < 0 {
		bn = da
		bo = c7
		bp = c9
		goto br
	}
	bq = da
	aa = c7
	K = c9
m:
	db = aa & 255
	if db != 0 {
		goto bt
	}
	ab = 256
bu:
	if uint32(K) < uint32(ab) {
		goto bv
	}
	ac = bq + ab
bw:
	dc = K - ab
	if uint32(dc) <= uint32(K) {
		goto bx
	}
	k = 0
by:
	e = ab - 1
	if 256 <= uint32(aa) {
		goto bz
	}
bA:
	dd = k - e
	if uint32(dd) <= uint32(k) {
		goto bB
	}
	ad = 0
bC:
	if uint32(e) < uint32(k) {
		goto bD
	}
	de = k
bE:
	if de != 0 {
		goto bF
	}
	L = ad
bG:
	df = 1
	if uint32(k) < uint32(e) {
		goto bH
	}
	dg = ac + e
bI:
	d0 = base.B2i32(uint32(ad) < uint32(L))
	if uint32(ad) < uint32(L) {
		goto bJ
	}
	dh = dg
bK:
	if uint32(ad) < uint32(L) {
		goto bL
	}
	di = L
bM:
	du = L
	bw = dh
	bx = di
bN:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = bx
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = bw
	if K != 0 {
		V = bx
		W = du
		X = bw
		goto j
	}
	goto bg
bj:
	switch cZ - 5 {
	case 0:
		g = Y
		h = Z
		goto a
	case 1, 2:
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = J
	V = I
	W = Z
	X = J
	goto j
bk:
	bl = I
	bm = Z
	c4 = J
	goto bm
bs:
	bq = bh + at
	aa = bo
	K = 0
	goto m
bt:
	ab = db
	goto bu
bv:
	ac = 1
	goto bw
bx:
	k = dc
	goto by
bO:
	dj = k - e
	if uint32(dj) <= uint32(k) {
		goto bP
	}
	A = 0
bQ:
	if uint32(e) < uint32(k) {
		goto bR
	}
	dk = k
bS:
	if dk != 0 {
		goto bT
	}
	dl = A
bU:
	if uint32(k) < uint32(e) {
		goto bV
	}
	bs = ac + e
bW:
	dm = A - e
	if uint32(dm) <= uint32(A) {
		goto bX
	}
	r = 0
bY:
	if uint32(e) < uint32(A) {
		goto bZ
	}
	dn = A
b0:
	if dn != 0 {
		goto b1
	}
	bt = r
b2:
	if uint32(A) < uint32(e) {
		goto b3
	}
	av = bs + e
b4:
	if br == 1 {
		N = r
		B = bt
		ae = av
		goto f
	}
	do = r - e
	if uint32(do) <= uint32(r) {
		goto b5
	}
	s = 0
b6:
	if uint32(e) < uint32(r) {
		goto b7
	}
	dp = r
b8:
	if dp != 0 {
		goto b9
	}
	bu = s
ca:
	if uint32(r) < uint32(e) {
		goto cb
	}
	aw = av + e
cc:
	if br == 2 {
		goto cd
	}
	if uint32(s) < uint32(e) {
		goto ce
	}
	bv = e + aw
cf:
	dq = s - e
	if uint32(dq) <= uint32(s) {
		goto cg
	}
	ax = 0
ch:
	if uint32(e) < uint32(s) {
		goto ci
	}
	dr = s
cj:
	if dr == 0 {
		goto ck
	}
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	N = ax
	B = d4 | bu<<8
	ae = bv
f:
	d5 = base.B2i32(uint32(N) < uint32(B))
	if uint32(N) < uint32(B) {
		goto cl
	}
	ds = ae
cm:
	if uint32(N) < uint32(B) {
		goto cn
	}
	dt = B
co:
	du = ae
	bw = ds
	bx = dt
	goto bN
bz:
	br = int32(uint32(aa)>>8) & 3
	if br != 0 {
		goto bO
	}
	goto bA
bB:
	ad = dd
	goto bC
bD:
	de = e
	goto bE
bF:
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	L = dZ
	goto bG
bH:
	dg = df
	goto bI
bJ:
	dh = df
	goto bK
bL:
	di = 0
	goto bM
bP:
	A = dj
	goto bQ
bR:
	dk = e
	goto bS
bT:
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	dl = d1
	goto bU
bV:
	bs = 1
	goto bW
bX:
	r = dm
	goto bY
bZ:
	dn = e
	goto b0
b1:
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	bt = d2 | dl<<8
	goto b2
b3:
	av = 1
	goto b4
b5:
	s = do
	goto b6
b7:
	dp = e
	goto b8
b9:
	d3 = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	bu = d3 | bt<<8
	goto ca
cb:
	aw = 1
	goto cc
cd:
	N = s
	B = bu
	ae = aw
	goto f
ce:
	bv = 1
	goto cf
cg:
	ax = dq
	goto ch
ci:
	dr = e
	goto cj
ck:
	N = ax
	B = ax
	ae = bv
	goto f
cl:
	ds = 1
	goto cm
cn:
	dt = 0
	goto co
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b5, d, b6, aD, s, b7, aE, b8, b9, ca, aF, cb, aG, w, cc int32
	var cd, aH, ce, cf, h, aI, cg, ch, ci, cj, ck, U, cl, aJ, V, c int32
	var aK, aL, cm, cn, co, cp, cq, W, cr, aM, k, cs, aN, aO, t, aP int32
	var ct, cu, cv, cw, cx, aQ, aR, cy, cz, cA, cB, X, cC, aS, aT, Y int32
	var aU, cD, cE, cF, cG, cH, x, aV, aW, aX, aY, cI, cJ, cK, cL, Z int32
	var aZ, cM, cN, cO, cP, cQ, H, a0, cR, e, a1, cS, cT, cU, cV, cW int32
	var aa, ab, cX, a2, g, a3, cY, cZ, c0, c1, c2, a4, c3, a5, a6, c4 int32
	var c5, c6, c7, c8, a7, a8, ac, c9, da, db, dc, I, a9, dd, l, ba int32
	var de, df, dg, dh, di, ad, ae, dj, bb, af, bc, dk, dl, dm, dn, do int32
	var ag, dp, dq, bd, dr, ds, dt, du, be, dv, dw, dx, dy, dz, bf, bg int32
	var dA, bh, bi, bj, dB, dC, dD, dE, dF, bk, bl, ah, dG, dH, dI, dJ int32
	var J, bm, dK, n, bn, dL, dM, dN, dO, dP, ai, aj, dQ, bo, bp, bq int32
	var dR, dS, dT, dU, dV, ak, dW, dX, br, dY, dZ, d0, d1, bs, y, z int32
	var o, A, bt, u, i, p, q, B, C, D, bu, d2, d3, d4, d5, d6 int32
	var al, d7, bv, am, f, an, bw, d8, d9, ea, eb, ec, ao, ed, ap, K int32
	var bx, ee, ef, eg, eh, ei, aq, ej, by, bz, L, bA, ek, bB, ar, bC int32
	var E, bD, as, bE, N, bF, bG, bH, at, au, av, aw, ax, bI, el, em int32
	var en, eo, j, ep, bJ, bK, bL, ay, bM, bN, bO, eq, er, bP, az, O int32
	var bQ, bR, F, P, Q, es, et, bS, bT, bU, eu, G, ev, ew, R, ex int32
	var bV, S, aA, bW, ey, bX, bY, bZ, b0, ez, b1, eA, eB, eC, eD, eE int32
	var aB, eF, b2, aC, T, b3, eG, eH, eI, eJ, eK, b4, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, r, eU, eV int32
	_, _, _, _, _, _, _, _, _ = b7, cB, cL, c6, du, dD, d1, eo, ew
	v = 0
	b5 = m.G0
	d = b5 - 288
	m.G0 = d
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = b6 & 74
	switch aD {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if aD == 64 {
		s = 8
		goto d
	}
s:
	s = 10
d:
	m.StepsLeft = b - 1
	b7 = Fn805(m, d+284, l3+28)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(d)+284))
	b8 = 25946992
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = b8
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if b9 != -1 {
		goto u
	}
v:
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = ca - 1
	cb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32((cb-aG)>>2) <= uint32(aF) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(aG+aF<<2)))
	if w == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn806(m, d+284)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	m.StepsLeft = b - 1
	aH = m.T0[cd].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	m.StepsLeft = b - 1
	m.T0[cf].(func(*base.Module, int32, int32))(m, d+272, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn717(m, l3, d+160)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI == cg {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	U = ck
y:
	cl = base.B2i32(U == -1)
	if U == -1 {
		goto z
	}
	aJ = l1
A:
	V = cl
	c = aJ
B:
	if l2 == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aL == cm {
		goto D
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	W = cq
E:
	cr = base.B2i32(W == -1)
	if V == cr {
		goto g
	}
	if W == -1 {
		goto F
	}
	aM = l2
G:
	k = aM
H:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aN < 0 {
		goto I
	}
	aO = aN
J:
	if aO == 0 {
		Y = d
		goto h
	}
	t = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aP == ct {
		goto L
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cx
M:
	if aQ != aH {
		Y = t
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aR == cy {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR + 4
O:
	if t-d <= 159 {
		goto P
	}
	X = t
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aS < 0 {
		goto R
	}
	aT = aS
S:
	if aT != 0 {
		t = X
		goto K
	}
	Y = X
h:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU == cD {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	x = cH
U:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+96))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if base.B2i32(x != aV)&base.B2i32(aW != x) != 0 {
		Z = v
		goto i
	}
	aX = base.B2i32(x == aW) | base.B2i32(x != aV)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aY == cI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 4
	Z = aX
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aZ == cM {
		goto W
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	H = cQ
X:
	a0 = 0
	cR = base.B2i32(H == -1)
	if H == -1 {
		goto Y
	}
	e = c
Z:
	if k == 0 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if a1 == cS {
		goto ab
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = cW
ac:
	ab = -1
	cX = base.B2i32(aa == ab)
	if cX^base.B2i32(H == ab) == 0 {
		goto j
	}
	if aa == ab {
		goto ad
	}
	a2 = k
ae:
	g = a2
af:
	if s != 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a3 == cY {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = c2
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 != c3 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a5 == a6 {
		goto ak
	}
	a7 = a5 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	a8 = a6
	ac = a7
al:
	if a8 == ac {
		goto am
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	I = dc
an:
	a9 = 0
	dd = base.B2i32(I == -1)
	if I == -1 {
		goto ao
	}
	l = e
ap:
	if g == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ba == de {
		goto ar
	}
	di = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = di
as:
	ae = -1
	dj = base.B2i32(ad == ae)
	if dj == base.B2i32(I == ae) {
		goto k
	}
	if ad == ae {
		goto at
	}
	bb = g
au:
	af = bb
av:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bc == dk {
		goto aw
	}
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	ag = do
ax:
	dp = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ag == dp {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ag == dq {
		goto l
	}
	y = af
	z = e
	o = 8
	A = 1
b:
	bt = 0
	u = bt
	i = Y
	p = y
	q = z
	B = bt
	C = A
	D = v
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto az
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bu == d2 {
		goto aA
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	al = d6
aB:
	d7 = base.B2i32(al == -1)
	if al == -1 {
		goto aC
	}
	bv = q
aD:
	am = d7
	f = bv
aE:
	if p == 0 {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bw == d8 {
		goto aG
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bw)))
	ao = ec
aH:
	ed = base.B2i32(ao == -1)
	if ao == -1 {
		goto aI
	}
	ap = p
aJ:
	if am == ed {
		j = ap
		goto c
	}
	K = ap
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bx == ee {
		goto aL
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = ei
aM:
	if aH != aq {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+276))
	by = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if by < 0 {
		goto aN
	}
	bz = by
aO:
	if bz == 0 {
		goto m
	}
	if 159 < i-d {
		at = u
		au = i
		av = B
		aw = C
		ax = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	at = u
	au = i + 4
	av = 0
	aw = C
	ax = D
n:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	el = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bI == el {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI + 4
aQ:
	u = at
	i = au
	p = K
	q = f
	B = av
	C = aw
	D = ax
	goto ay
r:
	s = 0
	goto d
t:
	s = 16
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 272
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d
	m.StepsLeft = b - 1
	Fn605(m, 25946992, d+160, 186)
	a = m.M
	b = m.StepsLeft
	goto v
a:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if eU < 0 {
		goto aR
	}
aS:
	m.G0 = d + 288
	m.StepsLeft = b
	return r
g:
	eS = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eT | 6
	r = c
	goto a
j:
	eQ = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(eQ)
	eR = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eR | 6
	r = e
	goto a
k:
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(eO)
	eP = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eP | 2
	r = l
	goto a
o:
	eM = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eN | 2
	r = n
	goto a
c:
	if (C^-1|D)&1 != 0 {
		goto aT
	}
	if Z != 0 {
		goto aU
	}
	bJ = u
aV:
	bK = bJ
aW:
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(d)+276))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if ay < 0 {
		goto aX
	}
	bM = ay
aY:
	bN = i - d
	if base.B2i32(bM == 0)|base.B2i32(159 < bN) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bO = i + 4
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	er = *(*int32)(unsafe.Add(a, uint32(d)+276))
	bP = bO - d
	az = bO
	O = eq
	bQ = er
a0:
	if base.I32_extend8_s(O) < 0 {
		goto a1
	}
	bR = O
a2:
	if base.B2i32(bR == 0)|base.B2i32(bP < 5) != 0 {
		goto e
	}
	F = az - 4
	if base.B2i32(az == d)|base.B2i32(uint32(F) <= uint32(d)) == 0 {
		goto a3
	}
	G = O
a4:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+272))
	ew = base.B2i32(base.I32_extend8_s(G) < 0)
	if base.I32_extend8_s(G) < 0 {
		goto a5
	}
	R = d + 272
a6:
	if uint32(d) < uint32(F) {
		goto a7
	}
	bZ = R
a8:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if 125 < uint32((b0-1)&255) {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ez-1) < uint32(b0) {
		goto e
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
e:
	if f == 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == eA {
		goto bb
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = eE
bc:
	eF = base.B2i32(aB == -1)
	if aB == -1 {
		goto bd
	}
	b2 = f
be:
	aC = eF
	T = b2
bf:
	if j == 0 {
		goto bg
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b3 == eG {
		goto bh
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eK
bi:
	if aC^base.B2i32(b4 == -1) != 0 {
		r = T
		goto a
	}
bj:
	eL = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eL | 2
	r = T
	goto a
f:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	V = 1
	c = 0
	goto B
x:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+36))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	U = cj
	goto y
z:
	aJ = 0
	goto A
C:
	aK = 0
	if V == aK {
		k = aK
		goto H
	}
	goto g
D:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	W = cp
	goto E
F:
	aM = 0
	goto G
I:
	aO = cs
	goto J
L:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+36))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = cw
	goto M
N:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+40))
	m.StepsLeft = b - 1
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	X = t + 4
	goto Q
R:
	aT = cC
	goto S
T:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+36))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = cG
	goto U
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+40))
	m.StepsLeft = b - 1
	cL = m.T0[cK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Z = aX
	goto i
W:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	H = cP
	goto X
Y:
	e = a0
	goto Z
aa:
	if cR == 0 {
		g = a0
		goto af
	}
	goto j
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+36))
	m.StepsLeft = b - 1
	cV = m.T0[cU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	aa = cV
	goto ac
ad:
	a2 = 0
	goto ae
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bi == bj {
		goto bl
	}
	bk = bi + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bk
	bl = bj
	ah = bk
bm:
	if bl == ah {
		goto bn
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	J = dJ
bo:
	bm = 0
	dK = base.B2i32(J == -1)
	if J == -1 {
		goto bp
	}
	n = e
bq:
	if g == 0 {
		goto br
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bn == dL {
		goto bs
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bn)))
	ai = dP
bt:
	aj = -1
	dQ = base.B2i32(ai == aj)
	if dQ^base.B2i32(J == aj) == 0 {
		goto o
	}
	if ai == aj {
		goto bu
	}
	bo = g
bv:
	bp = bo
bw:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bq == dR {
		goto bx
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	ak = dV
by:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ak == dW {
		goto p
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ak == dX {
		goto p
	}
	bs = 1
bz:
	y = bp
	z = e
	o = bg
	A = bs
	goto b
q:
	y = g
	z = c
	o = bh
	A = v
	goto b
bA:
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if be == dv {
		goto bB
	}
	dz = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = dz
bC:
	bg = 16
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if bf == dA {
		goto bk
	}
	bh = bg
	goto q
ag:
	if s == 16 {
		goto bA
	}
	y = g
	z = e
	o = s
	A = v
	goto b
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+36))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = c1
	goto ai
aj:
	bh = 10
	goto q
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+40))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = c7
	ac = c8
	goto al
am:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	I = db
	goto an
ao:
	l = a9
	goto ap
aq:
	if dd == 0 {
		af = a9
		goto av
	}
	goto k
ar:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+36))
	m.StepsLeft = b - 1
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ad = dh
	goto as
at:
	bb = 0
	goto au
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+36))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ag = dn
	goto ax
l:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bd == dr {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bd + 4
bE:
	y = af
	z = e
	o = 16
	A = v
	goto b
bD:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+40))
	m.StepsLeft = b - 1
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bE
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+36))
	m.StepsLeft = b - 1
	dy = m.T0[dx].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bf = dy
	goto bC
bl:
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+40))
	m.StepsLeft = b - 1
	dD = m.T0[dC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = dE
	ah = dF
	goto bm
bn:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+36))
	m.StepsLeft = b - 1
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = dI
	goto bo
bp:
	n = bm
	goto bq
br:
	if dK == 0 {
		bp = bm
		goto bw
	}
	goto o
bs:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+36))
	m.StepsLeft = b - 1
	dO = m.T0[dN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ai = dO
	goto bt
bu:
	bo = 0
	goto bv
bx:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+36))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ak = dU
	goto by
p:
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if br == dY {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = br + 4
bG:
	bs = 0
	goto bz
bF:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+40))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bG
az:
	am = 1
	f = 0
	goto aE
aA:
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+36))
	m.StepsLeft = b - 1
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	al = d5
	goto aB
aC:
	bv = 0
	goto aD
aF:
	an = 0
	if am == an {
		K = an
		goto aK
	}
	j = an
	goto c
aG:
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+36))
	m.StepsLeft = b - 1
	eb = m.T0[ea].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	ao = eb
	goto aH
aI:
	ap = 0
	goto aJ
m:
	L = h
	bA = 26
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq == ek {
		goto bI
	}
	bB = bA - 1
	if bB != 0 {
		L = L + 4
		bA = bB
		goto bH
	}
	ar = 0
bJ:
	if ar != 0 {
		goto bK
	}
	bC = h + 104
bL:
	E = (bC - h) >> 2
	if 21 < E {
		j = K
		goto c
	}
	if 15 < E {
		goto bM
	}
	bD = E
bN:
	if o == 16 {
		goto bO
	}
	as = E
bP:
	if o <= as {
		j = K
		goto c
	}
	bE = 65535
	N = o * (u & bE)
	bF = N + as
	if uint32(bE) < uint32(N) {
		goto bQ
	}
	bG = bF
bR:
	bH = 1
	at = bG
	au = i
	av = B + bH
	aw = bH
	ax = D | base.B2i32(65535 < uint32(N|bF))
	goto n
aL:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+36))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aq = eh
	goto aM
aN:
	bz = ej
	goto aO
bI:
	ar = L
	goto bJ
bK:
	bC = ar
	goto bL
bM:
	bD = E - 6
	goto bN
bO:
	as = bD
	goto bP
bQ:
	bG = N
	goto bR
aP:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+40))
	m.StepsLeft = b - 1
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto aQ
aT:
	ep = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ep | 4
	bK = 0 - C
	goto aW
aU:
	bJ = 0 - u
	goto aV
aX:
	bM = bL
	goto aY
aZ:
	bP = bN
	az = i
	O = ay
	bQ = bL
	goto a0
a1:
	bR = bQ
	goto a2
a3:
	P = d
	Q = F
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(P)))
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = et
	*(*int32)(unsafe.Add(a, uint32(Q))) = es
	bS = 4
	bT = P + bS
	bU = Q - bS
	if uint32(bT) < uint32(bU) {
		P = bT
		Q = bU
		goto bS
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	G = eu
	goto a4
a5:
	R = ev
	goto a6
a7:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if base.I32_extend8_s(G) < 0 {
		goto bT
	}
	bV = G & 255
bU:
	S = R
	aA = d
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32((bW-1)&255) <= 125 {
		goto bW
	}
bX:
	bX = S + base.B2i32(1 < R+bV-S)
	bY = aA + 4
	if uint32(bY) < uint32(F) {
		S = bX
		aA = bY
		goto bV
	}
	bZ = bX
	goto a8
bT:
	bV = ex
	goto bU
bW:
	ey = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ey != bW {
		goto a9
	}
	goto bX
ba:
	aC = 1
	T = 0
	goto bf
bb:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+36))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aB = eD
	goto bc
bd:
	b2 = 0
	goto be
bg:
	if aC != 0 {
		goto bj
	}
	r = T
	goto a
bh:
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+36))
	m.StepsLeft = b - 1
	eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	b4 = eJ
	goto bi
aR:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+272))
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto aS
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b8, d, b9, aD, s, ca, aE, cb, cc, cd, aF, ce, aG, w, cf int32
	var cg, aH, ch, ci, h, aI, cj, ck, cl, cm, cn, T, co, aJ, U, c int32
	var aK, aL, cp, cq, cr, cs, ct, V, cu, aM, k, cv, aN, aO, t, aP int32
	var cw, cx, cy, cz, cA, aQ, aR, cB, cC, cD, cE, W, cF, aS, aT, X int32
	var aU, cG, cH, cI, cJ, cK, x, aV, aW, aX, aY, cL, cM, cN, cO, Y int32
	var aZ, cP, cQ, cR, cS, cT, H, a0, cU, e, a1, cV, cW, cX, cY, cZ int32
	var Z, aa, c0, a2, g, a3, c1, c2, c3, c4, c5, a4, c6, a5, a6, c7 int32
	var c8, c9, da, db, a7, ab, a8, dc, dd, de, df, I, a9, dg, l, ba int32
	var dh, di, dj, dk, dl, ac, ad, dm, bb, ae, bc, dn, do, dp, dq, dr int32
	var af, ds, dt, bd, du, dv, dw, dx, be, dy, dz, dA, dB, dC, bf, bg int32
	var dD, bh, bi, bj, dE, dF, dG, dH, dI, bk, ag, bl, dJ, dK, dL, dM int32
	var J, bm, dN, n, bn, dO, dP, dQ, dR, dS, ah, ai, dT, bo, bp, bq int32
	var dU, dV, dW, dX, dY, aj, dZ, d0, br, d1, d2, d3, d4, bs, y, z int32
	var o, A, bt, u, i, p, q, B, C, D, bu, d5, d6, d7, d8, d9 int32
	var ak, ea, bv, al, f, am, bw, eb, ec, ed, ee, ef, an, eg, ao, K int32
	var bx, eh, ei, ej, ek, el, ap, em, by, bz, L, bA, en, bB, aq, bC int32
	var E, bD, ar, bE, bF, bG, bH, as, at, au, av, aw, bI, eo, ep, eq int32
	var er, j, es, bJ, bK, bL, ax, bM, bN, bO, et, eu, bP, ay, N, bQ int32
	var bR, F, O, P, ev, ew, bS, bT, bU, ex, G, ey, ez, Q, eA, bV int32
	var R, az, bW, eB, bX, bY, bZ, b0, eC, b1, eD, eE, eF, eG, eH, aA int32
	var eI, b2, aB, S, b3, eJ, eK, eL, eM, eN, b4, eO, eP, eQ, eR, eS int32
	var r, eT, eU int32
	var b5, aC, b6, b7 int64
	_, _, _, _, _, _, _, _, _ = ca, cE, cO, c9, dx, dG, d4, er, ez
	v = 0
	b8 = m.G0
	d = b8 - 288
	m.G0 = d
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = b9 & 74
	switch aD {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if aD == 64 {
		s = 8
		goto d
	}
s:
	s = 10
d:
	m.StepsLeft = b - 1
	ca = Fn805(m, d+284, l3+28)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(d)+284))
	cb = 25946992
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = cb
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if cc != -1 {
		goto u
	}
v:
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = cd - 1
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32((ce-aG)>>2) <= uint32(aF) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(aG+aF<<2)))
	if w == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn806(m, d+284)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	m.StepsLeft = b - 1
	aH = m.T0[cg].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32, int32))(m, d+272, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn717(m, l3, d+160)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI == cj {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = cn
y:
	co = base.B2i32(T == -1)
	if T == -1 {
		goto z
	}
	aJ = l1
A:
	U = co
	c = aJ
B:
	if l2 == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aL == cp {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	V = ct
E:
	cu = base.B2i32(V == -1)
	if U == cu {
		goto g
	}
	if V == -1 {
		goto F
	}
	aM = l2
G:
	k = aM
H:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aN < 0 {
		goto I
	}
	aO = aN
J:
	if aO == 0 {
		X = d
		goto h
	}
	t = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aP == cw {
		goto L
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cA
M:
	if aQ != aH {
		X = t
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aR == cB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR + 4
O:
	if t-d <= 159 {
		goto P
	}
	W = t
Q:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aS < 0 {
		goto R
	}
	aT = aS
S:
	if aT != 0 {
		t = W
		goto K
	}
	X = W
h:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU == cG {
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	x = cK
U:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+96))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if base.B2i32(x != aV)&base.B2i32(aW != x) != 0 {
		Y = v
		goto i
	}
	aX = base.B2i32(x == aW) | base.B2i32(x != aV)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aY == cL {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 4
	Y = aX
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aZ == cP {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	H = cT
X:
	a0 = 0
	cU = base.B2i32(H == -1)
	if H == -1 {
		goto Y
	}
	e = c
Z:
	if k == 0 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if a1 == cV {
		goto ab
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = cZ
ac:
	aa = -1
	c0 = base.B2i32(Z == aa)
	if c0^base.B2i32(H == aa) == 0 {
		goto j
	}
	if Z == aa {
		goto ad
	}
	a2 = k
ae:
	g = a2
af:
	if s != 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a3 == c1 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = c5
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 != c6 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a5 == a6 {
		goto ak
	}
	a7 = a5 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	ab = a7
	a8 = a6
al:
	if ab == a8 {
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	I = df
an:
	a9 = 0
	dg = base.B2i32(I == -1)
	if I == -1 {
		goto ao
	}
	l = e
ap:
	if g == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ba == dh {
		goto ar
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = dl
as:
	ad = -1
	dm = base.B2i32(ac == ad)
	if dm == base.B2i32(I == ad) {
		goto k
	}
	if ac == ad {
		goto at
	}
	bb = g
au:
	ae = bb
av:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bc == dn {
		goto aw
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = dr
ax:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if af == ds {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if af == dt {
		goto l
	}
	y = ae
	z = e
	o = 8
	A = 1
b:
	bt = 0
	u = bt
	i = X
	p = y
	q = z
	B = bt
	C = A
	D = v
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto az
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bu == d5 {
		goto aA
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	ak = d9
aB:
	ea = base.B2i32(ak == -1)
	if ak == -1 {
		goto aC
	}
	bv = q
aD:
	al = ea
	f = bv
aE:
	if p == 0 {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bw == eb {
		goto aG
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	an = ef
aH:
	eg = base.B2i32(an == -1)
	if an == -1 {
		goto aI
	}
	ao = p
aJ:
	if al == eg {
		j = ao
		goto c
	}
	K = ao
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bx == eh {
		goto aL
	}
	el = *(*int32)(unsafe.Add(a, uint32(bx)))
	ap = el
aM:
	if aH != ap {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+276))
	by = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if by < 0 {
		goto aN
	}
	bz = by
aO:
	if bz == 0 {
		goto m
	}
	if 159 < i-d {
		as = u
		at = i
		au = B
		av = C
		aw = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	as = u
	at = i + 4
	au = 0
	av = C
	aw = D
n:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bI == eo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI + 4
aQ:
	u = as
	i = at
	p = K
	q = f
	B = au
	C = av
	D = aw
	goto ay
r:
	s = 0
	goto d
t:
	s = 16
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 272
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d
	m.StepsLeft = b - 1
	Fn605(m, 25946992, d+160, 186)
	a = m.M
	b = m.StepsLeft
	goto v
a:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if eT < 0 {
		goto aR
	}
aS:
	m.G0 = d + 288
	m.StepsLeft = b
	return r
g:
	eS = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eS | 6
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	r = c
	goto a
j:
	eR = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eR | 6
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	r = e
	goto a
k:
	eQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eQ | 2
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	r = l
	goto a
o:
	eP = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eP | 2
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	r = n
	goto a
c:
	if (C^-1|D)&1 != 0 {
		goto aT
	}
	if Y != 0 {
		goto aU
	}
	bJ = u
aV:
	bK = bJ
aW:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+276))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if ax < 0 {
		goto aX
	}
	bM = ax
aY:
	bN = i - d
	if base.B2i32(bM == 0)|base.B2i32(159 < bN) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bO = i + 4
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+276))
	bP = bO - d
	ay = bO
	N = et
	bQ = eu
a0:
	if base.I32_extend8_s(N) < 0 {
		goto a1
	}
	bR = N
a2:
	if base.B2i32(bR == 0)|base.B2i32(bP < 5) != 0 {
		goto e
	}
	F = ay - 4
	if base.B2i32(ay == d)|base.B2i32(uint32(F) <= uint32(d)) == 0 {
		goto a3
	}
	G = N
a4:
	ey = *(*int32)(unsafe.Add(a, uint32(d)+272))
	ez = base.B2i32(base.I32_extend8_s(G) < 0)
	if base.I32_extend8_s(G) < 0 {
		goto a5
	}
	Q = d + 272
a6:
	if uint32(d) < uint32(F) {
		goto a7
	}
	bZ = Q
a8:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if 125 < uint32((b0-1)&255) {
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(eC-1) < uint32(b0) {
		goto e
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
e:
	if f == 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == eD {
		goto bb
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b1)))
	aA = eH
bc:
	eI = base.B2i32(aA == -1)
	if aA == -1 {
		goto bd
	}
	b2 = f
be:
	aB = eI
	S = b2
bf:
	if j == 0 {
		goto bg
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b3 == eJ {
		goto bh
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eN
bi:
	if aB^base.B2i32(b4 == -1) != 0 {
		r = S
		goto a
	}
bj:
	eO = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eO | 2
	r = S
	goto a
f:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	U = 1
	c = 0
	goto B
x:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+36))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	T = cm
	goto y
z:
	aJ = 0
	goto A
C:
	aK = 0
	if U == aK {
		k = aK
		goto H
	}
	goto g
D:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+36))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	V = cs
	goto E
F:
	aM = 0
	goto G
I:
	aO = cv
	goto J
L:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = cz
	goto M
N:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	W = t + 4
	goto Q
R:
	aT = cF
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+36))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = cJ
	goto U
V:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	m.StepsLeft = b - 1
	cO = m.T0[cN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Y = aX
	goto i
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	H = cS
	goto X
Y:
	e = a0
	goto Z
aa:
	if cU == 0 {
		g = a0
		goto af
	}
	goto j
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+36))
	m.StepsLeft = b - 1
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	Z = cY
	goto ac
ad:
	a2 = 0
	goto ae
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bi == bj {
		goto bl
	}
	bk = bi + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bk
	ag = bk
	bl = bj
bm:
	if ag == bl {
		goto bn
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = dM
bo:
	bm = 0
	dN = base.B2i32(J == -1)
	if J == -1 {
		goto bp
	}
	n = e
bq:
	if g == 0 {
		goto br
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bn == dO {
		goto bs
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bn)))
	ah = dS
bt:
	ai = -1
	dT = base.B2i32(ah == ai)
	if dT^base.B2i32(J == ai) == 0 {
		goto o
	}
	if ah == ai {
		goto bu
	}
	bo = g
bv:
	bp = bo
bw:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bq == dU {
		goto bx
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bq)))
	aj = dY
by:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if aj == dZ {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if aj == d0 {
		goto p
	}
	bs = 1
bz:
	y = bp
	z = e
	o = bg
	A = bs
	goto b
q:
	y = g
	z = c
	o = bh
	A = v
	goto b
bA:
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if be == dy {
		goto bB
	}
	dC = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = dC
bC:
	bg = 16
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bf == dD {
		goto bk
	}
	bh = bg
	goto q
ag:
	if s == 16 {
		goto bA
	}
	y = g
	z = e
	o = s
	A = v
	goto b
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+36))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = c4
	goto ai
aj:
	bh = 10
	goto q
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+40))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = db
	a8 = da
	goto al
am:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+36))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	I = de
	goto an
ao:
	l = a9
	goto ap
aq:
	if dg == 0 {
		ae = a9
		goto av
	}
	goto k
ar:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ac = dk
	goto as
at:
	bb = 0
	goto au
aw:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+36))
	m.StepsLeft = b - 1
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	af = dq
	goto ax
l:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bd == du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bd + 4
bE:
	y = ae
	z = e
	o = 16
	A = v
	goto b
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+40))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bE
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+36))
	m.StepsLeft = b - 1
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bf = dB
	goto bC
bl:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+40))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = dI
	bl = dH
	goto bm
bn:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+36))
	m.StepsLeft = b - 1
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = dL
	goto bo
bp:
	n = bm
	goto bq
br:
	if dN == 0 {
		bp = bm
		goto bw
	}
	goto o
bs:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ah = dR
	goto bt
bu:
	bo = 0
	goto bv
bx:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+36))
	m.StepsLeft = b - 1
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aj = dX
	goto by
p:
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if br == d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = br + 4
bG:
	bs = 0
	goto bz
bF:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+40))
	m.StepsLeft = b - 1
	d4 = m.T0[d3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bG
az:
	al = 1
	f = 0
	goto aE
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+36))
	m.StepsLeft = b - 1
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	ak = d8
	goto aB
aC:
	bv = 0
	goto aD
aF:
	am = 0
	if al == am {
		K = am
		goto aK
	}
	j = am
	goto c
aG:
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+36))
	m.StepsLeft = b - 1
	ee = m.T0[ed].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	an = ee
	goto aH
aI:
	ao = 0
	goto aJ
m:
	L = h
	bA = 26
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap == en {
		goto bI
	}
	bB = bA - 1
	if bB != 0 {
		L = L + 4
		bA = bB
		goto bH
	}
	aq = 0
bJ:
	if aq != 0 {
		goto bK
	}
	bC = h + 104
bL:
	E = (bC - h) >> 2
	if 21 < E {
		j = K
		goto c
	}
	if 15 < E {
		goto bM
	}
	bD = E
bN:
	if o == 16 {
		goto bO
	}
	ar = E
bP:
	if o <= ar {
		j = K
		goto c
	}
	b5 = base.I64_extend_i32_u(o) * base.I64_extend_i32_u(u)
	bE = base.I32_wrap_i64(b5)
	if base.B2i32(int64(uint64(b5)>>32) == 0) == 0 {
		goto bQ
	}
	aC = base.I64_extend_i32_s(ar) + base.I64_extend_i32_u(bE)
	b6 = 31
	b7 = aC << (uint(b6) % 64) >> (uint(b6) % 64)
	bF = base.B2i32(b7 != aC) | base.B2i32(b7 < 0)
	bG = base.I32_wrap_i64(aC)
bR:
	bH = 1
	as = bG
	at = i
	au = B + bH
	av = 1
	aw = bF | D&bH
	goto n
aL:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ap = ek
	goto aM
aN:
	bz = em
	goto aO
bI:
	aq = L
	goto bJ
bK:
	bC = aq
	goto bL
bM:
	bD = E - 6
	goto bN
bO:
	ar = bD
	goto bP
bQ:
	bF = 1
	bG = bE
	goto bR
aP:
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+40))
	m.StepsLeft = b - 1
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto aQ
aT:
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = es | 4
	bK = 0 - C
	goto aW
aU:
	bJ = 0 - u
	goto aV
aX:
	bM = bL
	goto aY
aZ:
	bP = bN
	ay = i
	N = ax
	bQ = bL
	goto a0
a1:
	bR = bQ
	goto a2
a3:
	O = d
	P = F
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ew
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	bS = 4
	bT = O + bS
	bU = P - bS
	if uint32(bT) < uint32(bU) {
		O = bT
		P = bU
		goto bS
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	G = ex
	goto a4
a5:
	Q = ey
	goto a6
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if base.I32_extend8_s(G) < 0 {
		goto bT
	}
	bV = G & 255
bU:
	R = Q
	az = d
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if uint32((bW-1)&255) <= 125 {
		goto bW
	}
bX:
	bX = R + base.B2i32(1 < Q+bV-R)
	bY = az + 4
	if uint32(bY) < uint32(F) {
		R = bX
		az = bY
		goto bV
	}
	bZ = bX
	goto a8
bT:
	bV = eA
	goto bU
bW:
	eB = *(*int32)(unsafe.Add(a, uint32(az)))
	if eB != bW {
		goto a9
	}
	goto bX
ba:
	aB = 1
	S = 0
	goto bf
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+36))
	m.StepsLeft = b - 1
	eG = m.T0[eF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aA = eG
	goto bc
bd:
	b2 = 0
	goto be
bg:
	if aB != 0 {
		goto bj
	}
	r = S
	goto a
bh:
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+36))
	m.StepsLeft = b - 1
	eM = m.T0[eL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	b4 = eM
	goto bi
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+272))
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	goto aS
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b8, d, b9, aD, s, ca, aE, cb, cc, cd, aF, ce, aG, w, cf int32
	var cg, aH, ch, ci, h, aI, cj, ck, cl, cm, cn, T, co, aJ, U, c int32
	var aK, aL, cp, cq, cr, cs, ct, V, cu, aM, k, cv, aN, aO, t, aP int32
	var cw, cx, cy, cz, cA, aQ, aR, cB, cC, cD, cE, W, cF, aS, aT, X int32
	var aU, cG, cH, cI, cJ, cK, x, aV, aW, aX, aY, cL, cM, cN, cO, Y int32
	var aZ, cP, cQ, cR, cS, cT, H, a0, cU, e, a1, cV, cW, cX, cY, cZ int32
	var Z, aa, c0, a2, g, a3, c1, c2, c3, c4, c5, a4, c6, a5, a6, c7 int32
	var c8, c9, da, db, a7, ab, a8, dc, dd, de, df, I, a9, dg, l, ba int32
	var dh, di, dj, dk, dl, ac, ad, dm, bb, ae, bc, dn, do, dp, dq, dr int32
	var af, ds, dt, bd, du, dv, dw, dx, be, dy, dz, dA, dB, dC, bf, bg int32
	var dD, bh, bi, bj, dE, dF, dG, dH, dI, bk, ag, bl, dJ, dK, dL, dM int32
	var J, bm, dN, n, bn, dO, dP, dQ, dR, dS, ah, ai, dT, bo, bp, bq int32
	var dU, dV, dW, dX, dY, aj, dZ, d0, br, d1, d2, d3, d4, bs, y, z int32
	var o, A, bt, i, p, u, q, B, C, D, bu, d5, d6, d7, d8, d9 int32
	var ak, ea, bv, al, f, am, bw, eb, ec, ed, ee, ef, an, eg, ao, K int32
	var bx, eh, ei, ej, ek, el, ap, em, by, bz, L, bA, en, bB, aq, bC int32
	var E, bD, ar, bE, bF, bG, bH, as, at, au, av, aw, bI, eo, ep, eq int32
	var er, j, es, bJ, bK, bL, ax, bM, bN, bO, et, eu, bP, ay, N, bQ int32
	var bR, F, O, P, ev, ew, bS, bT, bU, ex, G, ey, ez, Q, eA, bV int32
	var R, az, bW, eB, bX, bY, bZ, b0, eC, b1, eD, eE, eF, eG, eH, aA int32
	var eI, b2, aB, S, b3, eJ, eK, eL, eM, eN, b4, eO, eP, eQ, eR, eS int32
	var r, eT, eU int32
	var b5, aC, b6, b7 int64
	_, _, _, _, _, _, _, _, _ = ca, cE, cO, c9, dx, dG, d4, er, ez
	v = 0
	b8 = m.G0
	d = b8 - 288
	m.G0 = d
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aD = b9 & 74
	switch aD {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if aD == 64 {
		s = 8
		goto d
	}
s:
	s = 10
d:
	m.StepsLeft = b - 1
	ca = Fn805(m, d+284, l2+28)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(d)+284))
	cb = 25946992
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = cb
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if cc != -1 {
		goto u
	}
v:
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = cd - 1
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32((ce-aG)>>2) <= uint32(aF) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(aG+aF<<2)))
	if w == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn806(m, d+284)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	m.StepsLeft = b - 1
	aH = m.T0[cg].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32, int32))(m, d+272, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn717(m, l2, d+160)
	a = m.M
	b = m.StepsLeft
	if l0 == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == cj {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = cn
y:
	co = base.B2i32(T == -1)
	if T == -1 {
		goto z
	}
	aJ = l0
A:
	U = co
	c = aJ
B:
	if l1 == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aL == cp {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	V = ct
E:
	cu = base.B2i32(V == -1)
	if U == cu {
		goto g
	}
	if V == -1 {
		goto F
	}
	aM = l1
G:
	k = aM
H:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aN < 0 {
		goto I
	}
	aO = aN
J:
	if aO == 0 {
		X = d
		goto h
	}
	t = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aP == cw {
		goto L
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cA
M:
	if aQ != aH {
		X = t
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aR == cB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR + 4
O:
	if t-d <= 159 {
		goto P
	}
	W = t
Q:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aS < 0 {
		goto R
	}
	aT = aS
S:
	if aT != 0 {
		t = W
		goto K
	}
	X = W
h:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU == cG {
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	x = cK
U:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+96))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if base.B2i32(x != aV)&base.B2i32(aW != x) != 0 {
		Y = v
		goto i
	}
	aX = base.B2i32(x == aW) | base.B2i32(x != aV)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aY == cL {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 4
	Y = aX
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aZ == cP {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	H = cT
X:
	a0 = 0
	cU = base.B2i32(H == -1)
	if H == -1 {
		goto Y
	}
	e = c
Z:
	if k == 0 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if a1 == cV {
		goto ab
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = cZ
ac:
	aa = -1
	c0 = base.B2i32(Z == aa)
	if c0^base.B2i32(H == aa) == 0 {
		goto j
	}
	if Z == aa {
		goto ad
	}
	a2 = k
ae:
	g = a2
af:
	if s != 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a3 == c1 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = c5
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 != c6 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a5 == a6 {
		goto ak
	}
	a7 = a5 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	ab = a7
	a8 = a6
al:
	if ab == a8 {
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	I = df
an:
	a9 = 0
	dg = base.B2i32(I == -1)
	if I == -1 {
		goto ao
	}
	l = e
ap:
	if g == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ba == dh {
		goto ar
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = dl
as:
	ad = -1
	dm = base.B2i32(ac == ad)
	if dm == base.B2i32(I == ad) {
		goto k
	}
	if ac == ad {
		goto at
	}
	bb = g
au:
	ae = bb
av:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bc == dn {
		goto aw
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = dr
ax:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if af == ds {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if af == dt {
		goto l
	}
	y = ae
	z = e
	o = 8
	A = 1
b:
	bt = 0
	i = X
	p = y
	u = bt
	q = z
	B = bt
	C = A
	D = v
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto az
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bu == d5 {
		goto aA
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	ak = d9
aB:
	ea = base.B2i32(ak == -1)
	if ak == -1 {
		goto aC
	}
	bv = q
aD:
	al = ea
	f = bv
aE:
	if p == 0 {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bw == eb {
		goto aG
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	an = ef
aH:
	eg = base.B2i32(an == -1)
	if an == -1 {
		goto aI
	}
	ao = p
aJ:
	if al == eg {
		j = ao
		goto c
	}
	K = ao
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bx == eh {
		goto aL
	}
	el = *(*int32)(unsafe.Add(a, uint32(bx)))
	ap = el
aM:
	if aH != ap {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+276))
	by = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if by < 0 {
		goto aN
	}
	bz = by
aO:
	if bz == 0 {
		goto m
	}
	if 159 < i-d {
		as = i
		at = u
		au = B
		av = C
		aw = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	as = i + 4
	at = u
	au = 0
	av = C
	aw = D
n:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bI == eo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI + 4
aQ:
	i = as
	p = K
	u = at
	q = f
	B = au
	C = av
	D = aw
	goto ay
r:
	s = 0
	goto d
t:
	s = 16
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 272
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d
	m.StepsLeft = b - 1
	Fn605(m, 25946992, d+160, 186)
	a = m.M
	b = m.StepsLeft
	goto v
a:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if eT < 0 {
		goto aR
	}
aS:
	m.G0 = d + 288
	m.StepsLeft = b
	return r
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eS | 6
	r = c
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eR | 6
	r = e
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eQ | 2
	r = l
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eP | 2
	r = n
	goto a
c:
	if (C^-1|D)&1 != 0 {
		goto aT
	}
	if Y != 0 {
		goto aU
	}
	bJ = u
aV:
	bK = bJ
aW:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+276))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if ax < 0 {
		goto aX
	}
	bM = ax
aY:
	bN = i - d
	if base.B2i32(bM == 0)|base.B2i32(159 < bN) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bO = i + 4
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+276))
	bP = bO - d
	ay = bO
	N = et
	bQ = eu
a0:
	if base.I32_extend8_s(N) < 0 {
		goto a1
	}
	bR = N
a2:
	if base.B2i32(bR == 0)|base.B2i32(bP < 5) != 0 {
		goto e
	}
	F = ay - 4
	if base.B2i32(ay == d)|base.B2i32(uint32(F) <= uint32(d)) == 0 {
		goto a3
	}
	G = N
a4:
	ey = *(*int32)(unsafe.Add(a, uint32(d)+272))
	ez = base.B2i32(base.I32_extend8_s(G) < 0)
	if base.I32_extend8_s(G) < 0 {
		goto a5
	}
	Q = d + 272
a6:
	if uint32(d) < uint32(F) {
		goto a7
	}
	bZ = Q
a8:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if 125 < uint32((b0-1)&255) {
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(eC-1) < uint32(b0) {
		goto e
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 4
e:
	if f == 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == eD {
		goto bb
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b1)))
	aA = eH
bc:
	eI = base.B2i32(aA == -1)
	if aA == -1 {
		goto bd
	}
	b2 = f
be:
	aB = eI
	S = b2
bf:
	if j == 0 {
		goto bg
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b3 == eJ {
		goto bh
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eN
bi:
	if aB^base.B2i32(b4 == -1) != 0 {
		r = S
		goto a
	}
bj:
	eO = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eO | 2
	r = S
	goto a
f:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	U = 1
	c = 0
	goto B
x:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+36))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	T = cm
	goto y
z:
	aJ = 0
	goto A
C:
	aK = 0
	if U == aK {
		k = aK
		goto H
	}
	goto g
D:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+36))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	V = cs
	goto E
F:
	aM = 0
	goto G
I:
	aO = cv
	goto J
L:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = cz
	goto M
N:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	W = t + 4
	goto Q
R:
	aT = cF
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+36))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = cJ
	goto U
V:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	m.StepsLeft = b - 1
	cO = m.T0[cN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Y = aX
	goto i
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	H = cS
	goto X
Y:
	e = a0
	goto Z
aa:
	if cU == 0 {
		g = a0
		goto af
	}
	goto j
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+36))
	m.StepsLeft = b - 1
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	Z = cY
	goto ac
ad:
	a2 = 0
	goto ae
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bi == bj {
		goto bl
	}
	bk = bi + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bk
	ag = bk
	bl = bj
bm:
	if ag == bl {
		goto bn
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = dM
bo:
	bm = 0
	dN = base.B2i32(J == -1)
	if J == -1 {
		goto bp
	}
	n = e
bq:
	if g == 0 {
		goto br
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bn == dO {
		goto bs
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bn)))
	ah = dS
bt:
	ai = -1
	dT = base.B2i32(ah == ai)
	if dT^base.B2i32(J == ai) == 0 {
		goto o
	}
	if ah == ai {
		goto bu
	}
	bo = g
bv:
	bp = bo
bw:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bq == dU {
		goto bx
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bq)))
	aj = dY
by:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if aj == dZ {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if aj == d0 {
		goto p
	}
	bs = 1
bz:
	y = bp
	z = e
	o = bg
	A = bs
	goto b
q:
	y = g
	z = c
	o = bh
	A = v
	goto b
bA:
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if be == dy {
		goto bB
	}
	dC = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = dC
bC:
	bg = 16
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bf == dD {
		goto bk
	}
	bh = bg
	goto q
ag:
	if s == 16 {
		goto bA
	}
	y = g
	z = e
	o = s
	A = v
	goto b
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+36))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = c4
	goto ai
aj:
	bh = 10
	goto q
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+40))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = db
	a8 = da
	goto al
am:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+36))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	I = de
	goto an
ao:
	l = a9
	goto ap
aq:
	if dg == 0 {
		ae = a9
		goto av
	}
	goto k
ar:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ac = dk
	goto as
at:
	bb = 0
	goto au
aw:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+36))
	m.StepsLeft = b - 1
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	af = dq
	goto ax
l:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bd == du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bd + 4
bE:
	y = ae
	z = e
	o = 16
	A = v
	goto b
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+40))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bE
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+36))
	m.StepsLeft = b - 1
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bf = dB
	goto bC
bl:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+40))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = dI
	bl = dH
	goto bm
bn:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+36))
	m.StepsLeft = b - 1
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = dL
	goto bo
bp:
	n = bm
	goto bq
br:
	if dN == 0 {
		bp = bm
		goto bw
	}
	goto o
bs:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ah = dR
	goto bt
bu:
	bo = 0
	goto bv
bx:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+36))
	m.StepsLeft = b - 1
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aj = dX
	goto by
p:
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if br == d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = br + 4
bG:
	bs = 0
	goto bz
bF:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+40))
	m.StepsLeft = b - 1
	d4 = m.T0[d3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bG
az:
	al = 1
	f = 0
	goto aE
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+36))
	m.StepsLeft = b - 1
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	ak = d8
	goto aB
aC:
	bv = 0
	goto aD
aF:
	am = 0
	if al == am {
		K = am
		goto aK
	}
	j = am
	goto c
aG:
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+36))
	m.StepsLeft = b - 1
	ee = m.T0[ed].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	an = ee
	goto aH
aI:
	ao = 0
	goto aJ
m:
	L = h
	bA = 26
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap == en {
		goto bI
	}
	bB = bA - 1
	if bB != 0 {
		L = L + 4
		bA = bB
		goto bH
	}
	aq = 0
bJ:
	if aq != 0 {
		goto bK
	}
	bC = h + 104
bL:
	E = (bC - h) >> 2
	if 21 < E {
		j = K
		goto c
	}
	if 15 < E {
		goto bM
	}
	bD = E
bN:
	if o == 16 {
		goto bO
	}
	ar = E
bP:
	if o <= ar {
		j = K
		goto c
	}
	b5 = base.I64_extend_i32_u(o) * base.I64_extend_i32_u(u)
	bE = base.I32_wrap_i64(b5)
	if base.B2i32(int64(uint64(b5)>>32) == 0) == 0 {
		goto bQ
	}
	aC = base.I64_extend_i32_s(ar) + base.I64_extend_i32_u(bE)
	b6 = 31
	b7 = aC << (uint(b6) % 64) >> (uint(b6) % 64)
	bF = base.B2i32(b7 != aC) | base.B2i32(b7 < 0)
	bG = base.I32_wrap_i64(aC)
bR:
	bH = 1
	as = i
	at = bG
	au = B + bH
	av = 1
	aw = bF | D&bH
	goto n
aL:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ap = ek
	goto aM
aN:
	bz = em
	goto aO
bI:
	aq = L
	goto bJ
bK:
	bC = aq
	goto bL
bM:
	bD = E - 6
	goto bN
bO:
	ar = bD
	goto bP
bQ:
	bF = 1
	bG = bE
	goto bR
aP:
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+40))
	m.StepsLeft = b - 1
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto aQ
aT:
	es = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = es | 4
	bK = 0 - C
	goto aW
aU:
	bJ = 0 - u
	goto aV
aX:
	bM = bL
	goto aY
aZ:
	bP = bN
	ay = i
	N = ax
	bQ = bL
	goto a0
a1:
	bR = bQ
	goto a2
a3:
	O = d
	P = F
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ew
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	bS = 4
	bT = O + bS
	bU = P - bS
	if uint32(bT) < uint32(bU) {
		O = bT
		P = bU
		goto bS
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	G = ex
	goto a4
a5:
	Q = ey
	goto a6
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if base.I32_extend8_s(G) < 0 {
		goto bT
	}
	bV = G & 255
bU:
	R = Q
	az = d
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if uint32((bW-1)&255) <= 125 {
		goto bW
	}
bX:
	bX = R + base.B2i32(1 < Q+bV-R)
	bY = az + 4
	if uint32(bY) < uint32(F) {
		R = bX
		az = bY
		goto bV
	}
	bZ = bX
	goto a8
bT:
	bV = eA
	goto bU
bW:
	eB = *(*int32)(unsafe.Add(a, uint32(az)))
	if eB != bW {
		goto a9
	}
	goto bX
ba:
	aB = 1
	S = 0
	goto bf
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+36))
	m.StepsLeft = b - 1
	eG = m.T0[eF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aA = eG
	goto bc
bd:
	b2 = 0
	goto be
bg:
	if aB != 0 {
		goto bj
	}
	r = S
	goto a
bh:
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+36))
	m.StepsLeft = b - 1
	eM = m.T0[eL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	b4 = eM
	goto bi
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+272))
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	goto aS
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, a3, R, a4, a5, a6, S, a7, T, e, a8, a9, F, ba, U int32
	var bb, bc, bd, be, G, bf, V, W, bg, bh, bi, bj, v, bk, bl, w int32
	var bm, H, bn, X, bo, Y, Z, bp, bq, br, bs, aa, ab, ac, ad, ae int32
	var af, bt, ag, ah, ai, aj, i, f, ak, p, al, bu, bv, bw, bx, by int32
	var am, an, ao, q, x, I, ap, bz, bA, bB, bC, bD, bE, J, K, bF int32
	var L, r, y, aq, bG, bH, bI, bJ, bK, ar, bL, bM, bN, l, as, bO int32
	var bP, bQ, bR, j, k, at, au, bS, bT, bU, bV, bW, av, bX, z, aw int32
	var bY, bZ, b0, b1, b2, ax, b3, b4, b5, g, b6, ay, az, aA, b7, aB int32
	var aC, b8, aD, aE, N, b9, ca, cb, cc, cd, ce, aF, aG, cf, cg, aH int32
	var aI, ch, ci, cj, ck, cl, cm, A, cn, co, B, cp, O, cq, aJ, cr int32
	var aK, s, cs, aL, aM, aN, ct, cu, aO, h, t, aP, cv, cw, cx, cy int32
	var cz, aQ, cA, C, aR, aS, cB, cC, cD, cE, cF, P, cG, aT, n, D int32
	var aU, cH, cI, cJ, cK, cL, aV, cM, cN, cO, o, aW, cP, cQ, cR, cS int32
	var aX, u, aY, cT, cU, cV, cW, cX, aZ, cY, Q, a0, cZ, c0, c1, c2 int32
	var c3, a1, E, c4, c5, c6, a2 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp int64
	_, _, _, _, _ = a3, bm, bR, cp, cS
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	m.StepsLeft = b - 1
	a3 = Fn805(m, d+-16, l3+28)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a4 = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a4
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if a5 != -1 {
		goto k
	}
l:
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	S = a6 - 1
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32((a7-T)>>2) <= uint32(S) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(T+S<<2)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn806(m, d+-16)
	a = m.M
	b = m.StepsLeft
	switch l6 - 37 {
	case 0:
		goto m
	default:
	case 28, 60:
		goto n
	case 29, 61, 67:
		goto o
	case 31:
		goto p
	case 33:
		goto q
	case 35:
		goto r
	case 36:
		goto s
	case 40:
		goto t
	case 45:
		goto u
	case 46:
		goto v
	case 47:
		goto w
	case 51:
		goto x
	case 52:
		goto y
	case 62:
		goto z
	case 63, 64:
		goto A
	case 69:
		goto B
	case 72:
		goto C
	case 73, 79:
		goto D
	case 75:
		goto E
	case 77:
		goto F
	case 82:
		goto G
	case 83:
		goto H
	case 84:
		goto I
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c5 | 4
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a2 = c6
J:
	m.G0 = c - -64
	m.StepsLeft = b
	return a2
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c
	m.StepsLeft = b - 1
	Fn605(m, 25946920, d+-4, 186)
	a = m.M
	b = m.StepsLeft
	goto l
d:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aO = 1
	h = d + -12
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		C = aO
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aP == cv {
		goto K
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cz
L:
	if aQ != -1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	C = aO
e:
	if l2 == 0 {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aS == cB {
		goto O
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = cF
P:
	cG = base.B2i32(P == -1)
	if C == cG {
		goto Q
	}
	if P == -1 {
		goto R
	}
	aT = l2
S:
	n = aT
T:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aU == cH {
		goto U
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cL
V:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	m.StepsLeft = b - 1
	cO = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, e, aV, 0)
	a = m.M
	b = m.StepsLeft
	if cO != 37 {
		E = 4
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aW != cP {
		goto W
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+40))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX == 0 {
		goto X
	}
	u = aX
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aY == cT {
		goto Z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cX
aa:
	if aZ != -1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
X:
	Q = 1
ac:
	if n == 0 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a0 == cZ {
		goto ae
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = c3
af:
	if Q^base.B2i32(a1 == -1) != 0 {
		goto f
	}
ag:
	E = 2
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = E | c4
f:
	goto a
y:
	aN = 4
	m.StepsLeft = b - 1
	ct = Fn773(m, d+-12, l2, l4, e, aN)
	a = m.M
	b = m.StepsLeft
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if cu&aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = ct - 1900
	goto a
I:
	aK = 4
	m.StepsLeft = b - 1
	s = Fn773(m, d+-12, l2, l4, e, aK)
	a = m.M
	b = m.StepsLeft
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if cs&aK != 0 {
		goto a
	}
	if uint32(s) < 100 {
		goto ah
	}
	aL = s
ai:
	if s < 69 {
		goto aj
	}
	aM = aL
ak:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aM - 1900
	goto a
x:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	m.StepsLeft = b - 1
	A = m.T0[cm].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(A)+11)))
	cp = base.B2i32(B < 0)
	if B < 0 {
		goto al
	}
	O = A
am:
	cq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B < 0 {
		goto an
	}
	aJ = B
ao:
	m.StepsLeft = b - 1
	cr = Fn767(m, l0, cn, l2, l3, l4, l5, O, O+aJ<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	goto a
H:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, ch, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	a2 = ck
	goto J
G:
	m.StepsLeft = b - 1
	aH = Fn773(m, d+-12, l2, l4, e, 1)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aI&4|base.B2i32(6 < aH) == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aI | 4
	goto a
w:
	dm = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = do
	dp = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(c))) = dp
	cf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	cg = Fn767(m, l0, cf, l2, l3, l4, l5, c, d+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cg
	goto a
v:
	m.StepsLeft = b - 1
	aF = Fn773(m, d+-12, l2, l4, e, 2)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aG&4|base.B2i32(60 < aF) == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aG | 4
	goto a
u:
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cc
	dk = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c))) = dl
	cd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	ce = Fn767(m, l0, cd, l2, l3, l4, l5, c, d+-44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ce
	goto a
F:
	b9 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b9
	df = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = df
	dg = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = di
	dj = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c))) = dj
	ca = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	cb = Fn767(m, l0, ca, l2, l3, l4, l5, c, d+-20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	goto a
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	m.StepsLeft = b - 1
	g = m.T0[b5].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if ay < 0 {
		goto ar
	}
	az = ay
as:
	aA = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(g)+23)))
	if aB < aA {
		goto at
	}
	aC = aB
au:
	if az == aA-aC {
		goto av
	}
	aD = 0
	m.StepsLeft = b - 1
	aE = Fn715(m, d+-12, l2, g, g+24, e, l4, aD)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(aE != g)|base.B2i32(N != 12) == aD {
		goto aw
	}
	if base.B2i32(aE-g != 12)|base.B2i32(11 < N) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = N + 12
	goto a
D:
	i = d + -12
	f = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 0
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p == ak {
		q = ak
		x = 1
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if al == bu {
		goto ax
	}
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	am = by
ay:
	if am != -1 {
		goto az
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	q = ao
	x = 1
h:
	if f == 0 {
		goto aA
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ap == bz {
		goto aB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	J = q
	K = bE
aC:
	bF = base.B2i32(K == -1)
	if K == -1 {
		goto aD
	}
	L = f
aE:
	if bF == x {
		j = J
		k = L
		goto c
	}
	r = J
	y = L
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aq == bG {
		goto aG
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bK
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	m.StepsLeft = b - 1
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, e, 1, ar)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN == 0 {
		j = l
		k = y
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if as == bO {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as + 4
	f = y
	goto g
t:
	m.StepsLeft = b - 1
	ai = Fn773(m, d+-12, l2, l4, e, 2)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aj&4|base.B2i32(59 < ai) == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aj | 4
	goto a
C:
	m.StepsLeft = b - 1
	bt = Fn773(m, d+-12, l2, l4, e, 2)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = bt - 1
	if ag&4|base.B2i32(11 < uint32(ah)) == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag | 4
	goto a
B:
	m.StepsLeft = b - 1
	ae = Fn773(m, d+-12, l2, l4, e, 3)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af&4|base.B2i32(365 < ae) == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = af | 4
	goto a
s:
	m.StepsLeft = b - 1
	ac = Fn773(m, d+-12, l2, l4, e, 2)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad&4|base.B2i32(11 < uint32(ac-1)) == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad | 4
	goto a
r:
	m.StepsLeft = b - 1
	aa = Fn773(m, d+-12, l2, l4, e, 2)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab&4|base.B2i32(23 < aa) == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab | 4
	goto a
q:
	db = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = db
	dc = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(c))) = de
	br = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bs = Fn767(m, l0, br, l2, l3, l4, l5, c, d+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bs
	goto a
p:
	c7 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c9
	da = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(c))) = da
	bp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bq = Fn767(m, l0, bp, l2, l3, l4, l5, c, d+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bq
	goto a
A:
	m.StepsLeft = b - 1
	Y = Fn773(m, d+-12, l2, l4, e, 2)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Z&4|base.B2i32(30 < uint32(Y-1)) == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z | 4
	goto a
z:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	m.StepsLeft = b - 1
	v = m.T0[bj].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	bm = base.B2i32(w < 0)
	if w < 0 {
		goto aP
	}
	H = v
aQ:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w < 0 {
		goto aR
	}
	X = w
aS:
	m.StepsLeft = b - 1
	bo = Fn767(m, l0, bk, l2, l3, l4, l5, H, H+X<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bo
	goto a
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	G = m.T0[be].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bf = Fn715(m, d+-12, l2, G, G+288, e, l4, 0)
	a = m.M
	b = m.StepsLeft
	V = bf - G
	if 287 < V {
		goto a
	}
	W = 12
	bg = base.I32_div_s(V, W)
	bh = base.I32_rem_s(bg, W)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = bh
	goto a
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	F = m.T0[a9].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn715(m, d+-12, l2, F, F+168, e, l4, 0)
	a = m.M
	b = m.StepsLeft
	U = ba - F
	if 167 < U {
		goto a
	}
	bb = base.I32_div_s(U, int32(12))
	bc = base.I32_rem_s(bb, int32(7))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = bc
	goto a
aP:
	H = bl
	goto aQ
aR:
	X = bn
	goto aS
aO:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = Y
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aa
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ac
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = ae
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = ah
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ai
	goto a
aT:
	at = 1
	if j == 0 {
		z = at
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if au == bS {
		goto aU
	}
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bW
aV:
	if av != -1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	z = at
i:
	if k == 0 {
		goto aX
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aw == bY {
		goto aY
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = b2
aZ:
	if z^base.B2i32(ax == -1) != 0 {
		goto j
	}
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b3 | 2
j:
	goto a
ax:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+36))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	am = bx
	goto ay
az:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	q = an
	x = base.B2i32(an == 0)
	goto h
c:
	goto aT
aA:
	I = 0
	if x == I {
		r = q
		y = I
		goto aF
	}
	j = q
	k = I
	goto c
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	J = bD
	K = bC
	goto aC
aD:
	L = 0
	goto aE
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+36))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	ar = bJ
	goto aH
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	m.StepsLeft = b - 1
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	f = y
	goto g
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+36))
	m.StepsLeft = b - 1
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	av = bV
	goto aV
aW:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	z = base.B2i32(bX == 0)
	goto i
aX:
	if z != 0 {
		goto a0
	}
	goto j
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+36))
	m.StepsLeft = b - 1
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	ax = b1
	goto aZ
ar:
	az = b6
	goto as
at:
	aC = b7
	goto au
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b8 | 4
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 0
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aF
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = aH
	goto a
al:
	O = co
	goto am
an:
	aJ = cq
	goto ao
ah:
	aL = s + 1900
	goto ai
aj:
	aM = s + 2000
	goto ak
K:
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+36))
	m.StepsLeft = b - 1
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	aQ = cy
	goto L
M:
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	C = base.B2i32(cA == 0)
	goto e
Q:
	E = 6
	goto b
N:
	aR = 0
	if C == aR {
		n = aR
		goto T
	}
	E = 6
	goto b
O:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	P = cE
	goto P
R:
	aT = 0
	goto S
U:
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+36))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	aV = cK
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aW + 4
	u = o
	goto Y
Z:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+36))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = cW
	goto aa
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = base.B2i32(cY == 0)
	goto ac
ad:
	if Q != 0 {
		goto ag
	}
	goto f
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	m.StepsLeft = b - 1
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = c2
	goto af
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ej, g, bh, ek, bi, bj, am, el, an, em, bk, ao, bl, en, bm, bn int32
	var eo, ep, ap, eq, er, z, es, bo, aq, A, bp, p, bq, br, bs, ar int32
	var bt, bu, bv, et, eu, bw, bx, as, by, bz, bA, bB, bC, ev, bD, Q int32
	var q, bE, bF, ew, at, au, R, bG, bH, ex, ey, bI, bJ, bK, bL, bM int32
	var av, ez, B, eA, eB, bN, bO, S, bP, k, bQ, C, r, eC, eD, eE int32
	var eF, eG, aw, bR, eH, ax, bS, ay, az, bT, eI, eJ, bU, bV, bW, eK int32
	var bX, D, T, eL, aA, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bY int32
	var E, eW, s, F, U, eX, aB, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, aC, e8, G, e9, fa, bZ, b0, fb, d, b1, V, b2, b3, b4, aD int32
	var fc, aE, aF, b5, aG, b6, b7, W, b8, b9, ca, aH, fd, aI, aJ, cb int32
	var aK, cc, t, fe, cd, ff, fg, fh, fi, aL, fj, aM, ce, aN, fk, aO int32
	var cf, h, aP, fl, cg, aQ, ch, fm, ci, cj, fn, fo, aR, fp, fq, H int32
	var fr, ck, aS, I, cl, u, cm, cn, co, aT, cp, cq, cr, fs, ft, cs int32
	var ct, aU, cu, cv, cw, cx, cy, fu, cz, X, v, cA, cB, fv, aV, aW int32
	var Y, cC, cD, fw, fx, cE, cF, cG, cH, cI, aX, fy, J, fz, fA, cJ int32
	var cK, Z, cL, i, cM, K, w, fB, fC, fD, fE, fF, aY, cN, fG, aZ int32
	var cO, a0, a1, cP, fH, fI, cQ, cR, cS, cT, L, aa, fJ, a2, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, N, ab, fU, a3, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, cU, cV, f5, e, cW, ac, cX, cY, cZ, a4 int32
	var f6, a5, a6, c0, a7, c1, c2, ad, c3, c4, c5, a8, f7, a9, ba, c6 int32
	var bb, c7, x, f8, c8, f9, ga, gb, gc, bc, gd, bd, c9, be, ge, bf int32
	var da, f, db int32
	var j, c, dc, dd, de, df, ae, dg, dh, di, dj, dk, dl, l, af, dm int64
	var ag, dn, do, dp, dq, ah, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, O, gf, dJ, y, bg, gg, gh, gi int64
	var gj, gk, gl, dK, dL, dM, dN, ai, dO, dP, dQ, dR, dS, dT, n, aj int64
	var dU, ak, dV, dW, dX, dY, al, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, P, gm, eh, ei, gn, gp, gq int64
	var gr, gs, gt int64
	var o float64
	_, _ = eG, fF
	ej = m.G0
	g = ej - 16
	m.G0 = g
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	if j&-4294967296 == -489626271744 {
		goto C
	}
	if 18446743528248705023 < uint64(j) {
		c = j
		goto d
	}
	o = base.F64_reinterpret_i64(j)
	am = 0
	if base.B2i32(base.F64_ge(o, float64(-2.147483648e+09)) == am)|base.B2i32(9218868437227405311 < uint64(j&9223372036854775807))|(base.B2i32(base.F64_le(o, float64(2.147483647e+09)) == am)|base.F64_ne(o, base.F64_trunc(o))) == am {
		goto D
	}
	if base.F64_eq(o, o) != 0 {
		c = j
		goto d
	}
	c = 9221120237041090560
d:
	el = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if el == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	aP = 0
	fl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if fl == aP {
		f = aP
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	dK = *(*int64)(unsafe.Add(a, uint32(cg)))
	dL = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	aQ = 0
	dM = int64(uint64(c+498216206336) >> 32)
	if uint64(dM) <= 3 {
		goto F
	}
	cw = -1640531527
	J = (base.I32_wrap_i64(int64(uint64(c)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(c)*cw, int32(5))) * cw
i:
	fz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cJ = *(*int32)(unsafe.Add(a, uint32(fz+int32(uint32(J*-1640531527)>>(uint(fA)%32))<<2)))
	if cJ == 0 {
		f = aP
		goto a
	}
	if 18446743528248705024 <= uint64(c) {
		goto G
	}
	cK = 0
H:
	Z = base.I32_wrap_i64(c)
	cL = Z + 8
	i = cJ
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	if P == c {
		goto m
	}
	if 18446743528248705024 <= uint64(P) {
		goto J
	}
	cM = 0
K:
	if base.B2i32(cM != cK)|base.B2i32(P&-4294967296 != -493921239040) != 0 {
		goto j
	}
	K = base.I32_wrap_i64(P)
	if K == Z {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if w != fB {
		goto j
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if (fC^fD)&8 != 0 {
		goto j
	}
	if w == 0 {
		goto m
	}
	fE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fF = base.B2i32(uint32(w) < 3)
	if uint32(w) < 3 {
		goto L
	}
	aY = fE
M:
	if aY != 0 {
		goto N
	}
	cN = 4
O:
	fG = *(*int32)(unsafe.Add(a, uint32(cL)))
	if uint32(w) < 3 {
		goto P
	}
	aZ = fG
Q:
	if aZ != 0 {
		goto R
	}
	cO = 4
S:
	a0 = cN
	a1 = cO
	cP = w
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a0)))
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fH != fI {
		goto j
	}
	cQ = 4
	cR = cP - 1
	if cR != 0 {
		a0 = a0 + cQ
		a1 = a1 + cQ
		cP = cR
		goto T
	}
m:
	cT = l0 + 48
	gm = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(cT))) = (gm-1)&4294967295 | -541165879296
	eh = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(eh) < 18446743571198377984 {
		goto e
	}
	L = base.I32_wrap_i64(eh)
	aa = L & -1048576
	fJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fJ != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+8))))
	if fK == 0 {
		goto e
	}
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(fL)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto e
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if fM == 1 {
		goto U
	}
V:
	fR = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, fR, L, fT)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(i))) = -506806140922
	ei = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if uint64(ei) < 18446743571198377984 {
		goto f
	}
	N = base.I32_wrap_i64(ei)
	ab = N & -1048576
	fU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fU != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)+8))))
	if fV == 0 {
		goto f
	}
	fW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(fW)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		goto f
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if fX == 1 {
		goto W
	}
X:
	f2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, f2, N, f4)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -523986010112
	cU = 24
	cV = l0 + cU
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	e = base.I32_div_s(i-f5, cU)
	cW = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	if cW != 0 {
		goto Y
	}
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if c2 != 0 {
		goto aa
	}
ab:
	x = 1
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f8 == 0 {
		f = x
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if 4294967293 < uint32(c8-33) {
		f = x
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ga = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.F64_lt(base.F64_convert_i32_u(f9), base.F64_mul(base.F64_convert_i32_u(ga), float64(0.25))) == 0 {
		f = x
		goto a
	}
	m.StepsLeft = b - 1
	gb = Fn1627(m, g+8, l1, c8+1)
	a = m.M
	b = m.StepsLeft
	if gb != 0 {
		f = x
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if gc < 2 {
		f = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	bc = l1 + 1104
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if bc == gd {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	be = l1 + 1128
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if be == ge {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	f = x
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(f)
q:
	db = 1
ag:
	m.G0 = g + 16
	m.StepsLeft = b
	return db
C:
	bh = base.I32_wrap_i64(j)
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if ek&8 != 0 {
		c = j
		goto d
	}
	bi = 0
	m.StepsLeft = b - 1
	bj = Fn6706(m, l1, bh)
	a = m.M
	b = m.StepsLeft
	if bj == bi {
		db = bi
		goto ag
	}
	c = base.I64_extend_i32_u(bj) | -489626271744
	goto d
D:
	c = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(o)) | -541165879296
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	an = 0
	em = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if em == an {
		h = an
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	dc = *(*int64)(unsafe.Add(a, uint32(bk)))
	dd = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	ao = 0
	de = int64(uint64(c+498216206336) >> 32)
	if uint64(de) <= 3 {
		goto ah
	}
	bA = -1640531527
	B = (base.I32_wrap_i64(int64(uint64(c)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(c)*bA, int32(5))) * bA
k:
	eA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	eB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bN = *(*int32)(unsafe.Add(a, uint32(eA+int32(uint32(B*-1640531527)>>(uint(eB)%32))<<2)))
	if bN == 0 {
		h = an
		goto b
	}
	if 18446743528248705024 <= uint64(c) {
		goto ai
	}
	bO = 0
aj:
	S = base.I32_wrap_i64(c)
	bP = S + 8
	k = bN
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(k)))
	if O == c {
		goto n
	}
	if 18446743528248705024 <= uint64(O) {
		goto al
	}
	bQ = 0
am:
	if base.B2i32(bQ != bO)|base.B2i32(O&-4294967296 != -493921239040) != 0 {
		goto l
	}
	C = base.I32_wrap_i64(O)
	if C == S {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if r != eC {
		goto l
	}
	eD = *(*int32)(unsafe.Add(a, uint32(S)))
	eE = *(*int32)(unsafe.Add(a, uint32(C)))
	if (eD^eE)&8 != 0 {
		goto l
	}
	if r == 0 {
		goto n
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eG = base.B2i32(uint32(r) < 3)
	if uint32(r) < 3 {
		goto an
	}
	aw = eF
ao:
	if aw != 0 {
		goto ap
	}
	bR = 4
aq:
	eH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(r) < 3 {
		goto ar
	}
	ax = eH
as:
	if ax != 0 {
		goto at
	}
	bS = 4
au:
	ay = bR
	az = bS
	bT = r
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	eJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if eI != eJ {
		goto l
	}
	bU = 4
	bV = bT - 1
	if bV != 0 {
		ay = ay + bU
		az = az + bU
		bT = bV
		goto av
	}
n:
	bX = l0 + 48
	gf = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = (gf-1)&4294967295 | -541165879296
	dJ = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(dJ) < 18446743571198377984 {
		goto g
	}
	D = base.I32_wrap_i64(dJ)
	T = D & -1048576
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	if eL != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)+32))
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if eM == 0 {
		goto g
	}
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(eN)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto g
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if eO == 1 {
		goto aw
	}
ax:
	eT = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, eT, D, eV)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(k))) = -506806140922
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -523986010112
	bY = 8
	E = k + bY
	eW = m.G0
	s = eW - 16
	m.G0 = s
	y = *(*int64)(unsafe.Add(a, uint32(E)))
	if uint64(y) < 18446743571198377984 {
		goto h
	}
	F = base.I32_wrap_i64(y)
	U = F & -1048576
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if eX != 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(U)+32))
	eY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	if eY == 0 {
		goto h
	}
	eZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(eZ)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		goto h
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if e0 == 1 {
		goto ay
	}
az:
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, e5, F, e7)
	a = m.M
	b = m.StepsLeft
h:
	bg = *(*int64)(unsafe.Add(a, uint32(g+bY)))
	*(*int64)(unsafe.Add(a, uint32(E))) = bg
	if uint64(bg) < 18446743571198377984 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bg)&-1048576)))
	if aC == 0 {
		goto r
	}
	if 18446743571198377984 <= uint64(y) {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	m.StepsLeft = b - 1
	Fn1422(m, aC, aC, s+8, 19)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = s + 16
	bZ = 24
	b0 = l0 + bZ
	fb = *(*int32)(unsafe.Add(a, uint32(b0)))
	d = base.I32_div_s(k-fb, bZ)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	if b1 != 0 {
		goto aC
	}
aD:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if b7 != 0 {
		goto aE
	}
aF:
	t = 1
	fe = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if fe == 0 {
		h = t
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if 4294967293 < uint32(cd-33) {
		h = t
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fg = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.F64_lt(base.F64_convert_i32_u(ff), base.F64_mul(base.F64_convert_i32_u(fg), float64(0.25))) == 0 {
		h = t
		goto b
	}
	m.StepsLeft = b - 1
	fh = Fn1629(m, g+4, l1, cd+1)
	a = m.M
	b = m.StepsLeft
	if fh != 0 {
		h = t
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if fi < 2 {
		h = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	aL = l1 + 1104
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if aL == fj {
		goto aG
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	aN = l1 + 1128
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if aN == fk {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	h = t
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(h)
	goto q
o:
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	B = (int32(uint32(ez)>>3)&1 ^ base.I32_rotl(av, int32(5))) * -1640531527
	goto k
s:
	if uint32(p) <= uint32(q) {
		av = Q
		goto o
	}
	bE = 1
	bF = q + bE
	if q&bE != 0 {
		goto aK
	}
	at = q
	au = Q
aL:
	if bF == p {
		av = au
		goto o
	}
	R = at + A
	bG = au
	bH = at - p
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bI = 5
	bJ = -1640531527
	bK = (ex ^ base.I32_rotl((ey^base.I32_rotl(bG, bI))*bJ, bI)) * bJ
	bL = 2
	bM = bH + bL
	if bM != 0 {
		R = R + bL
		bG = bK
		bH = bM
		goto aM
	}
	av = bK
	goto o
t:
	Q = bD
	q = (p-1)&-4 + 4
	goto s
u:
	ev = *(*int32)(unsafe.Add(a, uint32(bB+A)))
	bD = (ev ^ base.I32_rotl(bC, int32(5))) * -1640531527
	goto t
aN:
	if bs&br == 0 {
		bD = as
		goto t
	}
	bB = by
	bC = as
	goto u
ah:
	switch base.I32_wrap_i64(de) - 1 {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
	}
	df = dd ^ 7237128888997146477
	ae = 13
	dg = df + (dc ^ 8317987319222330741)
	dh = base.I64_rotl(df, ae) ^ dg
	di = c & 4294967295
	dj = di ^ dd ^ 8387220255154660723
	dk = dj + (dc ^ 7816392313619706465)
	dl = dh + dk
	l = 32
	af = 16
	dm = dk ^ base.I64_rotl(dj, af)
	ag = 21
	dn = dm + base.I64_rotl(dg, l)
	do = base.I64_rotl(dm, ag) ^ dn
	dp = base.I64_rotl(dl, l) ^ 255 + do
	dq = dp ^ base.I64_rotl(do, af)
	ah = 17
	dr = dl ^ base.I64_rotl(dh, ah)
	ds = dr + (dn ^ di)
	dt = dq + base.I64_rotl(ds, l)
	du = base.I64_rotl(dq, ag) ^ dt
	dv = base.I64_rotl(dr, ae) ^ ds
	dw = dp + dv
	dx = du + base.I64_rotl(dw, l)
	dy = dw ^ base.I64_rotl(dv, ah)
	dz = dy + dt
	dA = base.I64_rotl(dy, ae) ^ dz
	dB = dx + dA
	dC = dB ^ base.I64_rotl(dA, ah)
	dD = base.I64_rotl(du, af) ^ dx
	dE = dD + base.I64_rotl(dz, l)
	dF = base.I64_rotl(dC, ae) ^ (dC + dE)
	dG = base.I64_rotl(dD, ag) ^ dE
	dH = dG + base.I64_rotl(dB, l)
	dI = dH + dF
	B = base.I32_wrap_i64(base.I64_rotl(dF, ah) ^ int64(uint64(dI)>>(uint(l)%64)) ^ base.I64_rotl(base.I64_rotl(dG, af)^dH, ag) ^ dI)
	goto k
aO:
	ap = base.I32_wrap_i64(c)
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if eq&1 != 0 {
		goto aR
	}
	z = ap
aS:
	es = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(bo) < 3 {
		goto aT
	}
	aq = es
aU:
	if aq != 0 {
		goto aV
	}
	A = 4
aW:
	bp = 0
	p = bo << 2
	if p == bp {
		Q = ao
		q = bp
		goto s
	}
	bq = int32(uint32(p-1) >> 2)
	if bq == 0 {
		goto aX
	}
	br = 1
	bs = bq + br
	ar = 0
	bt = ao
	bu = bs & 2147483646
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = ar + A
	et = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = 5
	bx = -1640531527
	as = (et ^ base.I32_rotl((eu^base.I32_rotl(bt, bw))*bx, bw)) * bx
	by = ar + 8
	bz = bu - 2
	if bz != 0 {
		ar = by
		bt = as
		bu = bz
		goto aY
	}
	goto aN
aQ:
	ep = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+8))
	B = ep
	goto k
aP:
	bl = base.I32_wrap_i64(c)
	en = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 192
	if en&bm == bm {
		goto aZ
	}
	bn = 20
a0:
	eo = *(*int32)(unsafe.Add(a, uint32(bl+bn)))
	B = eo
	goto k
aZ:
	bn = 28
	goto a0
aR:
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	z = er & -8
	goto aS
aT:
	aq = z + 8
	goto aU
aV:
	A = aq
	goto aW
aX:
	bB = 0
	bC = ao
	goto u
aK:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(q+A))))
	at = bF
	au = (ew ^ base.I32_rotl(Q, int32(5))) * -1640531527
	goto aL
ai:
	bO = base.I32_wrap_i64(int64(uint64(c)>>32)) & 15
	goto aj
a1:
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(eK)
	goto q
l:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bW != 0 {
		k = bW
		goto ak
	}
	goto a1
al:
	bQ = base.I32_wrap_i64(int64(uint64(O)>>32)) & 15
	goto am
an:
	aw = C + 8
	goto ao
ap:
	bR = aw
	goto aq
ar:
	ax = bP
	goto as
at:
	bS = ax
	goto au
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+68))
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR+172)))
	if eQ != eS {
		goto g
	}
	goto ax
ay:
	e1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+68))
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+172)))
	if e2 != e4 {
		goto h
	}
	goto az
r:
	if uint64(y) < 18446743571198377984 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&-1048576)))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if e9 != 1 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if E == fa {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1413(m, G, s+12)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	e8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&-1048576)))
	if e8 != 0 {
		goto c
	}
	goto aB
a2:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 0
	goto c
aC:
	V = b1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int64)(unsafe.Add(a, uint32(V+56)))
	b2 = V + 32
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(d) < uint32(b3) {
		goto a4
	}
a5:
	if b3 == d {
		goto a6
	}
a7:
	b6 = base.I32_wrap_i64(gg)
	if b6 != 0 {
		V = b6
		goto a3
	}
	goto aD
a4:
	b4 = V + 40
	gh = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = (gh-1)&4294967295 | -541165879296
	goto a5
a6:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if uint32(aD) <= uint32(d) {
		aG = d
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b0)))
	aE = fc + d*24
	aF = d
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int64)(unsafe.Add(a, uint32(aE)))
	if gi != -506806140922 {
		aG = aF
		goto v
	}
	b5 = aF + 1
	if aD != b5 {
		aE = aE + 24
		aF = b5
		goto a8
	}
	aG = aD
v:
	*(*int64)(unsafe.Add(a, uint32(b2))) = base.I64_extend_i32_u(aG) | -541165879296
	goto a7
aE:
	W = b7
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = *(*int64)(unsafe.Add(a, uint32(W+56)))
	b8 = W + 32
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(d) < uint32(b9) {
		goto ba
	}
bb:
	if b9 == d {
		goto bc
	}
bd:
	cc = base.I32_wrap_i64(gj)
	if cc != 0 {
		W = cc
		goto a9
	}
	goto aF
ba:
	ca = W + 40
	gk = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = (gk-1)&4294967295 | -541165879296
	goto bb
bc:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if uint32(aH) <= uint32(d) {
		aK = d
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aI = fd + d*24
	aJ = d
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int64)(unsafe.Add(a, uint32(aI)))
	if gl != -506806140922 {
		aK = aJ
		goto w
	}
	cb = aJ + 1
	if aH != cb {
		aI = aI + 24
		aJ = cb
		goto be
	}
	aK = aH
w:
	*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_extend_i32_u(aK) | -541165879296
	goto bd
aG:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = aM + 3936
	ce = *(*int32)(unsafe.Add(a, uint32(aM)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = ce
	*(*int32)(unsafe.Add(a, uint32(ce))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+3940)) = aL
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = aO + 3816
	cf = *(*int32)(unsafe.Add(a, uint32(aO)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = cf
	*(*int32)(unsafe.Add(a, uint32(cf))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+3820)) = aN
	goto aJ
p:
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	J = (int32(uint32(fy)>>3)&1 ^ base.I32_rotl(aX, int32(5))) * -1640531527
	goto i
x:
	if uint32(u) <= uint32(v) {
		aX = X
		goto p
	}
	cA = 1
	cB = v + cA
	if v&cA != 0 {
		goto bf
	}
	aV = v
	aW = X
bg:
	if cB == u {
		aX = aW
		goto p
	}
	Y = aV + I
	cC = aW
	cD = aV - u
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cE = 5
	cF = -1640531527
	cG = (fw ^ base.I32_rotl((fx^base.I32_rotl(cC, cE))*cF, cE)) * cF
	cH = 2
	cI = cD + cH
	if cI != 0 {
		Y = Y + cH
		cC = cG
		cD = cI
		goto bh
	}
	aX = cG
	goto p
y:
	X = cz
	v = (u-1)&-4 + 4
	goto x
z:
	fu = *(*int32)(unsafe.Add(a, uint32(cx+I)))
	cz = (fu ^ base.I32_rotl(cy, int32(5))) * -1640531527
	goto y
bi:
	if co&cn == 0 {
		cz = aU
		goto y
	}
	cx = cu
	cy = aU
	goto z
F:
	switch base.I32_wrap_i64(dM) - 1 {
	case 0:
		goto bj
	case 1:
		goto bk
	case 2:
		goto bl
	default:
	}
	dN = dL ^ 7237128888997146477
	ai = 13
	dO = dN + (dK ^ 8317987319222330741)
	dP = base.I64_rotl(dN, ai) ^ dO
	dQ = c & 4294967295
	dR = dQ ^ dL ^ 8387220255154660723
	dS = dR + (dK ^ 7816392313619706465)
	dT = dP + dS
	n = 32
	aj = 16
	dU = dS ^ base.I64_rotl(dR, aj)
	ak = 21
	dV = dU + base.I64_rotl(dO, n)
	dW = base.I64_rotl(dU, ak) ^ dV
	dX = base.I64_rotl(dT, n) ^ 255 + dW
	dY = dX ^ base.I64_rotl(dW, aj)
	al = 17
	dZ = dT ^ base.I64_rotl(dP, al)
	d0 = dZ + (dV ^ dQ)
	d1 = dY + base.I64_rotl(d0, n)
	d2 = base.I64_rotl(dY, ak) ^ d1
	d3 = base.I64_rotl(dZ, ai) ^ d0
	d4 = dX + d3
	d5 = d2 + base.I64_rotl(d4, n)
	d6 = d4 ^ base.I64_rotl(d3, al)
	d7 = d6 + d1
	d8 = base.I64_rotl(d6, ai) ^ d7
	d9 = d5 + d8
	ea = d9 ^ base.I64_rotl(d8, al)
	eb = base.I64_rotl(d2, aj) ^ d5
	ec = eb + base.I64_rotl(d7, n)
	ed = base.I64_rotl(ea, ai) ^ (ea + ec)
	ee = base.I64_rotl(eb, ak) ^ ec
	ef = ee + base.I64_rotl(d9, n)
	eg = ef + ed
	J = base.I32_wrap_i64(base.I64_rotl(ed, al) ^ int64(uint64(eg)>>(uint(n)%64)) ^ base.I64_rotl(base.I64_rotl(ee, aj)^ef, ak) ^ eg)
	goto i
bj:
	aR = base.I32_wrap_i64(c)
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	if fp&1 != 0 {
		goto bm
	}
	H = aR
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(ck) < 3 {
		goto bo
	}
	aS = fr
bp:
	if aS != 0 {
		goto bq
	}
	I = 4
br:
	cl = 0
	u = ck << 2
	if u == cl {
		X = aQ
		v = cl
		goto x
	}
	cm = int32(uint32(u-1) >> 2)
	if cm == 0 {
		goto bs
	}
	cn = 1
	co = cm + cn
	aT = 0
	cp = aQ
	cq = co & 2147483646
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = aT + I
	fs = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	ft = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = 5
	ct = -1640531527
	aU = (fs ^ base.I32_rotl((ft^base.I32_rotl(cp, cs))*ct, cs)) * ct
	cu = aT + 8
	cv = cq - 2
	if cv != 0 {
		aT = cu
		cp = aU
		cq = cv
		goto bt
	}
	goto bi
bl:
	fo = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+8))
	J = fo
	goto i
bk:
	ch = base.I32_wrap_i64(c)
	fm = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = 192
	if fm&ci == ci {
		goto bu
	}
	cj = 20
bv:
	fn = *(*int32)(unsafe.Add(a, uint32(ch+cj)))
	J = fn
	goto i
bu:
	cj = 28
	goto bv
bm:
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	H = fq & -8
	goto bn
bo:
	aS = H + 8
	goto bp
bq:
	I = aS
	goto br
bs:
	cx = 0
	cy = aQ
	goto z
bf:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(v+I))))
	aV = cB
	aW = (fv ^ base.I32_rotl(X, int32(5))) * -1640531527
	goto bg
G:
	cK = base.I32_wrap_i64(int64(uint64(c)>>32)) & 15
	goto H
bw:
	f = 0
	goto a
j:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cS != 0 {
		i = cS
		goto I
	}
	goto bw
J:
	cM = base.I32_wrap_i64(int64(uint64(P)>>32)) & 15
	goto K
L:
	aY = K + 8
	goto M
N:
	cN = aY
	goto O
P:
	aZ = cL
	goto Q
R:
	cO = aZ
	goto S
U:
	fN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+68))
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+172)))
	if fO != fQ {
		goto e
	}
	goto V
W:
	fY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+68))
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+172)))
	if fZ != f1 {
		goto f
	}
	goto X
Y:
	ac = cW
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int64)(unsafe.Add(a, uint32(ac+56)))
	cX = ac + 32
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uint32(e) < uint32(cY) {
		goto by
	}
bz:
	if cY == e {
		goto bA
	}
bB:
	c1 = base.I32_wrap_i64(gn)
	if c1 != 0 {
		ac = c1
		goto bx
	}
	goto Z
by:
	cZ = ac + 40
	gp = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = (gp-1)&4294967295 | -541165879296
	goto bz
bA:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if uint32(a4) <= uint32(e) {
		a7 = e
		goto A
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	a5 = f6 + e*24
	a6 = e
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int64)(unsafe.Add(a, uint32(a5)))
	if gq != -506806140922 {
		a7 = a6
		goto A
	}
	c0 = a6 + 1
	if a4 != c0 {
		a5 = a5 + 24
		a6 = c0
		goto bC
	}
	a7 = a4
A:
	*(*int64)(unsafe.Add(a, uint32(cX))) = base.I64_extend_i32_u(a7) | -541165879296
	goto bB
aa:
	ad = c2
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int64)(unsafe.Add(a, uint32(ad+56)))
	c3 = ad + 32
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if uint32(e) < uint32(c4) {
		goto bE
	}
bF:
	if c4 == e {
		goto bG
	}
bH:
	c7 = base.I32_wrap_i64(gr)
	if c7 != 0 {
		ad = c7
		goto bD
	}
	goto ab
bE:
	c5 = ad + 40
	gs = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = (gs-1)&4294967295 | -541165879296
	goto bF
bG:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if uint32(a8) <= uint32(e) {
		bb = e
		goto B
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	a9 = f7 + e*24
	ba = e
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int64)(unsafe.Add(a, uint32(a9)))
	if gt != -506806140922 {
		bb = ba
		goto B
	}
	c6 = ba + 1
	if a8 != c6 {
		a9 = a9 + 24
		ba = c6
		goto bI
	}
	bb = a8
B:
	*(*int64)(unsafe.Add(a, uint32(c3))) = base.I64_extend_i32_u(bb) | -541165879296
	goto bH
ac:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = bd + 3936
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = c9
	*(*int32)(unsafe.Add(a, uint32(c9))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+3940)) = bc
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bf + 3816
	da = *(*int32)(unsafe.Add(a, uint32(bf)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = da
	*(*int32)(unsafe.Add(a, uint32(da))) = be
	*(*int32)(unsafe.Add(a, uint32(bf)+3820)) = be
	goto af
}
func Fn1627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var eb uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, ec, aY, aZ, ao, a0, I, a1, a2, a3, ed, ee, a4, c, n, a5 int32
	var ef, a6, ap, a7, eg, a8, a9, eh, ei, aq, ej, ek, u, el, ba, ar int32
	var v, bb, o, bc, bd, be, as, bf, bg, bh, em, en, bi, bj, at, bk int32
	var bl, bm, bn, bo, eo, bp, J, p, bq, br, ep, au, av, K, bs, bt int32
	var eq, er, bu, bv, bw, bx, by, aw, es, w, x, L, et, ax, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, bz, y, N, eD, ay, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, bA, eN, az, bB, bC, aA, eO, bD, O, z, P int32
	var eP, aB, eQ, eR, eS, eT, eU, eV, eW, eX, eY, A, Q, eZ, aC, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, bE, bF, bG, bH, R, bI, e9, bJ int32
	var fa, fb, aD, bK, aE, aF, d, q, fc, bL, bM, fd, bN, bO, fe, bP int32
	var bQ, e, aG, S, ff, fg, r, bR, bS, bT, B, aH, bU, bV, bW, bX int32
	var bY, bZ, fh, aI, b0, fi, fj, T, fk, b1, fl, b2, fm, fn, fo, aJ int32
	var fp, f, b3, fq, b4, aK, b5, fr, b6, aL, b7, U, V, W, fs, b8 int32
	var aM, b9, g, ca, cb, C, j, cc, ft, cd, aN, ce, fu, cf, cg, fv int32
	var fw, aO, fx, fy, D, fz, ch, aP, E, ci, s, cj, ck, cl, aQ, cm int32
	var cn, co, fA, fB, cp, cq, aR, cr, cs, ct, cu, cv, fC, cw, X, t int32
	var cx, cy, fD, aS, aT, Y, cz, cA, fE, fF, cB, cC, cD, cE, cF, aU int32
	var fG, F, cG, fH, cH, cI, cJ, cK, fI, cL, Z, cM, G, aa, fJ, aV int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, H, ab, fT, aW, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, cN, cO, cP, cQ, f3, f4, f5, f6, cR, f7 int32
	var f8, f9, cS, cT, ac, cU, ga, cV, cW, ad, cX, gb, cY, cZ, ae, c0 int32
	var h, c1, c2, c3, c4, af, c5, c6, c7, c8, c9, da, k, ag, db, ah int64
	var dc, dd, de, df, ai, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, gc, gd, dz, dA, dB, ge, gf, gg int64
	var gh, i, dC, dD, dE, dF, aj, dG, dH, dI, dJ, dK, dL, l, ak, dM int64
	var al, dN, dO, dP, dQ, am, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, gi, gj, d9, ea, gk, aX, gl, gm int64
	var gn int64
	_, _, _, _, _ = fi, fj, fm, fn, fo
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = *(*int32)(unsafe.Add(a, uint32(an+56)))
	if ec == l2 {
		goto y
	}
	if uint32(l2) <= 7 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aD = *(*int32)(unsafe.Add(a, uint32(an&-1048576)))
	bK = 32 - l2
	aE = int32(4) << (uint(bK) % 32)
	aF = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(bK)%32)), float64(2.6666666666666665)))
	d = (int32(int64(aE)+int64(aF*24)) + 23) & -8
	if base.B2i32(aD == 0)|base.B2i32(1024 < uint32(d)) != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	bM = bL + d
	if uint32(fc) < uint32(bM) {
		goto A
	}
	bP = bM
	bQ = bL
B:
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	V = bQ
C:
	W = V + aF*24
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(fs+80)))
	gg = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(W))) = gh
	aM = W + 16
	if aE != 0 {
		goto D
	}
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b9+24)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+32)))
	if ca != 0 {
		goto F
	}
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if g&1048575 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3416(m, cP+996, g)
	a = m.M
	b = m.StepsLeft
j:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f5+16))) = base.I64_extend_i32_u(aM)
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f6+24))) = base.I64_extend_i32_u(V)
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(cR+48))))
	aX = -541165879296
	*(*int64)(unsafe.Add(a, uint32(cR+32))) = gk | aX
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f7+40))) = base.I64_extend_i32_u(aF) | aX
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f8+56))) = base.I64_extend_i32_u(l2) | aX
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f9+80))) = base.I64_extend_i32_u(W)
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS - -64)))
	if cT == 0 {
		goto I
	}
	ac = cT
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(ac+40))))
	*(*int64)(unsafe.Add(a, uint32(ac+32))) = gl | -541165879296
	cU = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	if cU != 0 {
		ac = cU
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	cV = ga + 16
K:
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+56))
	if cW == 0 {
		goto k
	}
	ad = cW
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(ad+40))))
	*(*int64)(unsafe.Add(a, uint32(ad+32))) = gm | -541165879296
	cX = *(*int32)(unsafe.Add(a, uint32(ad+56)))
	if cX != 0 {
		ad = cX
		goto L
	}
k:
	m.StepsLeft = b
	return 1
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	if cZ == 0 {
		goto k
	}
	ae = cZ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(ae+40))))
	*(*int64)(unsafe.Add(a, uint32(ae+32))) = gn | -541165879296
	c0 = *(*int32)(unsafe.Add(a, uint32(ae+56)))
	if c0 != 0 {
		ae = c0
		goto M
	}
	goto k
N:
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = gb + 16
	goto q
y:
	aY = *(*int32)(unsafe.Add(a, uint32(an+16)))
	aZ = int32(4) << (uint(32-l2) % 32)
	if aZ != 0 {
		goto O
	}
P:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = 24
	I = *(*int32)(unsafe.Add(a, uint32(ao+a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	a2 = a1 * a0
	a3 = I + a2
	if a1 != 0 {
		goto Q
	}
	aA = I
R:
	if aA != a3 {
		goto S
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ge = int64(*(*uint32)(unsafe.Add(a, uint32(bF+48))))
	*(*int64)(unsafe.Add(a, uint32(bF+32))) = ge | -541165879296
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG - -64)))
	if bH == 0 {
		goto U
	}
	R = bH
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int64(*(*uint32)(unsafe.Add(a, uint32(R+40))))
	*(*int64)(unsafe.Add(a, uint32(R+32))) = gf | -541165879296
	bI = *(*int32)(unsafe.Add(a, uint32(R+56)))
	if bI != 0 {
		R = bI
		goto V
	}
	goto N
O:
	base.MemoryFill(m, aY, int32(0), aZ)
	goto P
Q:
	ed = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	ee = m.G1
	a4 = ee + 172
	c = I
	n = I
	a5 = a2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int64)(unsafe.Add(a, uint32(n)))
	if h != -506806140922 {
		goto X
	}
	az = c
Y:
	bB = 24
	bC = a5 - bB
	if bC != 0 {
		c = az
		n = n + bB
		a5 = bC
		goto W
	}
	aA = az
	goto R
X:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ef+80)))
	c1 = *(*int64)(unsafe.Add(a, uint32(a6)))
	c2 = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	ap = 0
	c3 = int64(uint64(h+498216206336) >> 32)
	if uint64(c3) <= 3 {
		goto Z
	}
	bm = -1640531527
	w = (base.I32_wrap_i64(int64(uint64(h)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(h)*bm, int32(5))) * bm
g:
	if c != n {
		goto aa
	}
ab:
	bA = aY + int32(uint32(w*-1640531527)>>(uint(ed)%32))<<2
	eN = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eN
	*(*int32)(unsafe.Add(a, uint32(bA))) = c
	az = c + 24
	goto Y
l:
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	w = (int32(uint32(es)>>3)&1 ^ base.I32_rotl(aw, int32(5))) * -1640531527
	goto g
r:
	if uint32(o) <= uint32(p) {
		aw = J
		goto l
	}
	bq = 1
	br = p + bq
	if p&bq != 0 {
		goto ac
	}
	au = p
	av = J
ad:
	if br == o {
		aw = av
		goto l
	}
	K = au + v
	bs = av
	bt = au - o
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bu = 5
	bv = -1640531527
	bw = (eq ^ base.I32_rotl((er^base.I32_rotl(bs, bu))*bv, bu)) * bv
	bx = 2
	by = bt + bx
	if by != 0 {
		K = K + bx
		bs = bw
		bt = by
		goto ae
	}
	aw = bw
	goto l
s:
	J = bp
	p = (o-1)&-4 + 4
	goto r
t:
	eo = *(*int32)(unsafe.Add(a, uint32(bn+v)))
	bp = (eo ^ base.I32_rotl(bo, int32(5))) * -1640531527
	goto s
af:
	if be&bd == 0 {
		bp = at
		goto s
	}
	bn = bk
	bo = at
	goto t
Z:
	switch base.I32_wrap_i64(c3) - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	c4 = c2 ^ 7237128888997146477
	af = 13
	c5 = c4 + (c1 ^ 8317987319222330741)
	c6 = base.I64_rotl(c4, af) ^ c5
	c7 = h & 4294967295
	c8 = c7 ^ c2 ^ 8387220255154660723
	c9 = c8 + (c1 ^ 7816392313619706465)
	da = c6 + c9
	k = 32
	ag = 16
	db = c9 ^ base.I64_rotl(c8, ag)
	ah = 21
	dc = db + base.I64_rotl(c5, k)
	dd = base.I64_rotl(db, ah) ^ dc
	de = base.I64_rotl(da, k) ^ 255 + dd
	df = de ^ base.I64_rotl(dd, ag)
	ai = 17
	dg = da ^ base.I64_rotl(c6, ai)
	dh = dg + (dc ^ c7)
	di = df + base.I64_rotl(dh, k)
	dj = base.I64_rotl(df, ah) ^ di
	dk = base.I64_rotl(dg, af) ^ dh
	dl = de + dk
	dm = dj + base.I64_rotl(dl, k)
	dn = dl ^ base.I64_rotl(dk, ai)
	do = dn + di
	dp = base.I64_rotl(dn, af) ^ do
	dq = dm + dp
	dr = dq ^ base.I64_rotl(dp, ai)
	ds = base.I64_rotl(dj, ag) ^ dm
	dt = ds + base.I64_rotl(do, k)
	du = base.I64_rotl(dr, af) ^ (dr + dt)
	dv = base.I64_rotl(ds, ah) ^ dt
	dw = dv + base.I64_rotl(dq, k)
	dx = dw + du
	w = base.I32_wrap_i64(base.I64_rotl(du, ai) ^ int64(uint64(dx)>>(uint(k)%64)) ^ base.I64_rotl(base.I64_rotl(dv, ag)^dw, ah) ^ dx)
	goto g
ag:
	aq = base.I32_wrap_i64(h)
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if ej&1 != 0 {
		goto aj
	}
	u = aq
ak:
	el = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(ba) < 3 {
		goto al
	}
	ar = el
am:
	if ar != 0 {
		goto an
	}
	v = 4
ao:
	bb = 0
	o = ba << 2
	if o == bb {
		J = ap
		p = bb
		goto r
	}
	bc = int32(uint32(o-1) >> 2)
	if bc == 0 {
		goto ap
	}
	bd = 1
	be = bc + bd
	as = 0
	bf = ap
	bg = be & 2147483646
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = as + v
	em = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	en = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 5
	bj = -1640531527
	at = (em ^ base.I32_rotl((en^base.I32_rotl(bf, bi))*bj, bi)) * bj
	bk = as + 8
	bl = bg - 2
	if bl != 0 {
		as = bk
		bf = at
		bg = bl
		goto aq
	}
	goto af
ai:
	ei = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h))+8))
	w = ei
	goto g
ah:
	a7 = base.I32_wrap_i64(h)
	eg = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 192
	if eg&a8 == a8 {
		goto ar
	}
	a9 = 20
as:
	eh = *(*int32)(unsafe.Add(a, uint32(a7+a9)))
	w = eh
	goto g
ar:
	a9 = 28
	goto as
aj:
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	u = ek & -8
	goto ak
al:
	ar = u + 8
	goto am
an:
	v = ar
	goto ao
ap:
	bn = 0
	bo = ap
	goto t
ac:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(p+v))))
	au = br
	av = (ep ^ base.I32_rotl(J, int32(5))) * -1640531527
	goto ad
aa:
	dy = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(dy) < 18446743571198377984 {
		goto a
	}
	x = base.I32_wrap_i64(dy)
	L = x & -1048576
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	if et != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)+32))
	eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	if eu == 0 {
		goto a
	}
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(ev)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if ew == 1 {
		goto at
	}
au:
	eA = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, eA, x, eC)
	a = m.M
	b = m.StepsLeft
a:
	gc = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = gc
	bz = n + 8
	gd = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = -523986010112
	dz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(dz) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(dz)
	N = y & -1048576
	eD = *(*int32)(unsafe.Add(a, uint32(N)))
	if eD != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N)+32))
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	if eE == 0 {
		goto b
	}
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(eF)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if eG == 1 {
		goto av
	}
aw:
	eK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, eK, y, eM)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gd
	goto ab
at:
	ex = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+68))
	ez = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ey != ez {
		goto a
	}
	goto au
av:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eI != eJ {
		goto b
	}
	goto aw
S:
	eO = m.G1
	bD = eO + 172
	O = aA
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int64)(unsafe.Add(a, uint32(O+8)))
	if uint64(dA) < 18446743571198377984 {
		goto c
	}
	z = base.I32_wrap_i64(dA)
	P = z & -1048576
	eP = *(*int32)(unsafe.Add(a, uint32(P)))
	if eP != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P)+32))
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	if eQ == 0 {
		goto c
	}
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(eR)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if eS == 1 {
		goto ay
	}
az:
	eW = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, eW, z, eY)
	a = m.M
	b = m.StepsLeft
c:
	dB = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(dB) < 18446743571198377984 {
		goto d
	}
	A = base.I32_wrap_i64(dB)
	Q = A & -1048576
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eZ != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	e0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if e0 == 0 {
		goto d
	}
	e1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(e1)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto d
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if e2 == 1 {
		goto aA
	}
aB:
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, e6, A, e8)
	a = m.M
	b = m.StepsLeft
d:
	bE = O + 24
	if bE != a3 {
		O = bE
		goto ax
	}
	goto T
ay:
	eT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+68))
	eV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if eU != eV {
		goto c
	}
	goto az
aA:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+68))
	e5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if e4 != e5 {
		goto d
	}
	goto aB
U:
	cY = bG + 16
	goto q
z:
	if l1 != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b
	return 0
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = e9 + bJ
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = fa - bJ
	goto aD
i:
	e = fb + 996
	aG = 0
	S = base.B2i32(aD != aG)
	if 1044481 <= uint32(d) {
		goto aE
	}
	if uint32(d) <= 4080 {
		goto aF
	}
	r = (d + 4095) & 2093056
	bR = 28 - base.I32_clz(r-1)
	m.StepsLeft = b - 1
	bS = Fn3409(m, e, r, bR, 16, S)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto aG
	}
	B = bS
aH:
	aH = B & -1048576
	bU = int32(uint32(B)>>15) & 28
	bV = aH | bU
	bW = 1
	bX = 12
	bY = int32(uint32(B) >> (uint(bX) % 32))
	bZ = bW << (uint(bY) % 32)
	fh = *(*int32)(unsafe.Add(a, uint32(bV)+52))
	*(*int32)(unsafe.Add(a, uint32(bV)+52)) = int32(int64(bZ) | int64(fh))
	aI = bY&255 + int32(uint32(r)>>(uint(bX)%32)) - bW
	b0 = int32(uint32(aI) >> 5)
	if uint32(aI) < 256 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn10874(m, b0, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	fd = Fn3680(m, q)
	a = m.M
	b = m.StepsLeft
	if fd != 99 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	bO = bN + d
	fe = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(fe) < uint32(bO) {
		goto i
	}
	bP = bO
	bQ = bN
	goto B
m:
	if U != 0 {
		V = U
		goto C
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
aE:
	m.StepsLeft = b - 1
	ff = Fn3407(m, e, d, S, 0)
	a = m.M
	b = m.StepsLeft
	U = ff
	goto m
aF:
	m.StepsLeft = b - 1
	fg = Fn3408(m, e, d, S, 0)
	a = m.M
	b = m.StepsLeft
	U = fg
	goto m
u:
	U = b7
	goto m
aG:
	m.StepsLeft = b - 1
	bT = Fn3410(m, e, r, bR, S)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		b7 = aG
		goto u
	}
	B = bT
	goto aH
n:
	b7 = B
	goto u
aI:
	fi = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aH+b0<<2)+84)), base.Ui32(int32(1)<<(uint(aI)%32))))
	if aD != aG {
		goto aJ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fm = 48
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b2)+48))))
	fo = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b2)+48)), base.Ui32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aJ)+136))
	if fp != 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+60))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if b4 == -1 {
		goto aK
	}
	aK = b4
aL:
	if uint32(aK) <= uint32(b3) {
		goto aM
	}
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+72))))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+84))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if b6 == -1 {
		goto aN
	}
	aL = b6
aO:
	if uint32(b5) < uint32(aL) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3485(m, aJ, f, 29, b5, aL)
	a = m.M
	b = m.StepsLeft
o:
	goto n
aJ:
	fj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aH+bU)+116)), base.Ui32(bZ)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	b1 = fk + r
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26]))) = b1
	fl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27])))
	if uint32(b1) <= uint32(fl<<3) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3683(m, T+4992)
	a = m.M
	b = m.StepsLeft
	goto n
aK:
	aK = fq
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3485(m, aJ, f, 5, b3, aK)
	a = m.M
	b = m.StepsLeft
	goto n
aN:
	aL = fr
	goto aO
D:
	base.MemoryFill(m, aM, int32(0), aE)
	goto E
F:
	cb = ca * 24
	C = g
	j = V
	cc = cb
aP:
	eb++
	if eb&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int64)(unsafe.Add(a, uint32(C)))
	if i != -506806140922 {
		goto aQ
	}
	cI = j
aR:
	cJ = 24
	cK = cc - cJ
	if cK != 0 {
		C = C + cJ
		j = cI
		cc = cK
		goto aP
	}
	fI = m.G1
	cL = fI + 172
	Z = g
	cM = cb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(Z+8)))
	if uint64(d9) < 18446743571198377984 {
		goto e
	}
	G = base.I32_wrap_i64(d9)
	aa = G & -1048576
	fJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fJ != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+8))))
	if fK == 0 {
		goto e
	}
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(G)>>6)&16380-192)))))
	if int32(uint32(fL)>>(uint(int32(uint32(G)>>3))%32))&1 != 0 {
		goto e
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	if fM == 1 {
		goto aT
	}
aU:
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, fQ, G, fS)
	a = m.M
	b = m.StepsLeft
e:
	ea = *(*int64)(unsafe.Add(a, uint32(Z)))
	if uint64(ea) < 18446743571198377984 {
		goto f
	}
	H = base.I32_wrap_i64(ea)
	ab = H & -1048576
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fT != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if fU == 0 {
		goto f
	}
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(fV)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto f
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if fW == 1 {
		goto aV
	}
aW:
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, f0, H, f2)
	a = m.M
	b = m.StepsLeft
f:
	cN = 24
	cO = cM - cN
	if cO != 0 {
		Z = Z + cN
		cM = cO
		goto aS
	}
	goto G
aQ:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(ft+80)))
	dC = *(*int64)(unsafe.Add(a, uint32(cd)))
	dD = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	aN = 0
	dE = int64(uint64(i+498216206336) >> 32)
	if uint64(dE) <= 3 {
		goto aX
	}
	ct = -1640531527
	F = (base.I32_wrap_i64(int64(uint64(i)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(i)*ct, int32(5))) * ct
h:
	cG = aM + int32(uint32(F*-1640531527)>>(uint(l2)%32))<<2
	fH = *(*int32)(unsafe.Add(a, uint32(cG)))
	gi = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(j))) = gi
	cH = C + 8
	gj = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = fH
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(cG))) = j
	cI = j + 24
	goto aR
p:
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	F = (int32(uint32(fG)>>3)&1 ^ base.I32_rotl(aU, int32(5))) * -1640531527
	goto h
v:
	if uint32(s) <= uint32(t) {
		aU = X
		goto p
	}
	cx = 1
	cy = t + cx
	if t&cx != 0 {
		goto aY
	}
	aS = t
	aT = X
aZ:
	if cy == s {
		aU = aT
		goto p
	}
	Y = aS + E
	cz = aT
	cA = aS - s
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cB = 5
	cC = -1640531527
	cD = (fE ^ base.I32_rotl((fF^base.I32_rotl(cz, cB))*cC, cB)) * cC
	cE = 2
	cF = cA + cE
	if cF != 0 {
		Y = Y + cE
		cz = cD
		cA = cF
		goto a0
	}
	aU = cD
	goto p
w:
	X = cw
	t = (s-1)&-4 + 4
	goto v
x:
	fC = *(*int32)(unsafe.Add(a, uint32(cu+E)))
	cw = (fC ^ base.I32_rotl(cv, int32(5))) * -1640531527
	goto w
a1:
	if cl&ck == 0 {
		cw = aR
		goto w
	}
	cu = cr
	cv = aR
	goto x
aX:
	switch base.I32_wrap_i64(dE) - 1 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
	dF = dD ^ 7237128888997146477
	aj = 13
	dG = dF + (dC ^ 8317987319222330741)
	dH = base.I64_rotl(dF, aj) ^ dG
	dI = i & 4294967295
	dJ = dI ^ dD ^ 8387220255154660723
	dK = dJ + (dC ^ 7816392313619706465)
	dL = dH + dK
	l = 32
	ak = 16
	dM = dK ^ base.I64_rotl(dJ, ak)
	al = 21
	dN = dM + base.I64_rotl(dG, l)
	dO = base.I64_rotl(dM, al) ^ dN
	dP = base.I64_rotl(dL, l) ^ 255 + dO
	dQ = dP ^ base.I64_rotl(dO, ak)
	am = 17
	dR = dL ^ base.I64_rotl(dH, am)
	dS = dR + (dN ^ dI)
	dT = dQ + base.I64_rotl(dS, l)
	dU = base.I64_rotl(dQ, al) ^ dT
	dV = base.I64_rotl(dR, aj) ^ dS
	dW = dP + dV
	dX = dU + base.I64_rotl(dW, l)
	dY = dW ^ base.I64_rotl(dV, am)
	dZ = dY + dT
	d0 = base.I64_rotl(dY, aj) ^ dZ
	d1 = dX + d0
	d2 = d1 ^ base.I64_rotl(d0, am)
	d3 = base.I64_rotl(dU, ak) ^ dX
	d4 = d3 + base.I64_rotl(dZ, l)
	d5 = base.I64_rotl(d2, aj) ^ (d2 + d4)
	d6 = base.I64_rotl(d3, al) ^ d4
	d7 = d6 + base.I64_rotl(d1, l)
	d8 = d7 + d5
	F = base.I32_wrap_i64(base.I64_rotl(d5, am) ^ int64(uint64(d8)>>(uint(l)%64)) ^ base.I64_rotl(base.I64_rotl(d6, ak)^d7, al) ^ d8)
	goto h
a2:
	aO = base.I32_wrap_i64(i)
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	if fx&1 != 0 {
		goto a5
	}
	D = aO
a6:
	fz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(ch) < 3 {
		goto a7
	}
	aP = fz
a8:
	if aP != 0 {
		goto a9
	}
	E = 4
ba:
	ci = 0
	s = ch << 2
	if s == ci {
		X = aN
		t = ci
		goto v
	}
	cj = int32(uint32(s-1) >> 2)
	if cj == 0 {
		goto bb
	}
	ck = 1
	cl = cj + ck
	aQ = 0
	cm = aN
	cn = cl & 2147483646
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = aQ + E
	fA = *(*int32)(unsafe.Add(a, uint32(co+4)))
	fB = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = 5
	cq = -1640531527
	aR = (fA ^ base.I32_rotl((fB^base.I32_rotl(cm, cp))*cq, cp)) * cq
	cr = aQ + 8
	cs = cn - 2
	if cs != 0 {
		aQ = cr
		cm = aR
		cn = cs
		goto bc
	}
	goto a1
a4:
	fw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))+8))
	F = fw
	goto h
a3:
	ce = base.I32_wrap_i64(i)
	fu = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = 192
	if fu&cf == cf {
		goto bd
	}
	cg = 20
be:
	fv = *(*int32)(unsafe.Add(a, uint32(ce+cg)))
	F = fv
	goto h
bd:
	cg = 28
	goto be
a5:
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	D = fy & -8
	goto a6
a7:
	aP = D + 8
	goto a8
a9:
	E = aP
	goto ba
bb:
	cu = 0
	cv = aN
	goto x
aY:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(t+E))))
	aS = cy
	aT = (fD ^ base.I32_rotl(X, int32(5))) * -1640531527
	goto aZ
aT:
	fN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+68))
	fP = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fO != fP {
		goto e
	}
	goto aU
aV:
	fX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+68))
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fY != fZ {
		goto f
	}
	goto aW
H:
	cQ = g & -1048576
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if f3 != 2 {
		goto j
	}
	f4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ+int32(uint32(g)>>17)&4)+192))))
	if int32(uint32(f4)>>(uint(int32(uint32(g)>>14))%32))&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3417(m, cP+996, g)
	a = m.M
	b = m.StepsLeft
	goto j
I:
	cV = cS + 16
	goto K
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c9, f, o, bc, da, z, af, db, dc, dd, de, df, dg, bd, dh int32
	var be, di, dj, e, k, bf, bg, dk, dl, c, ag, dm, bh, R, bi, v int32
	var ah, S, dn, bj, do, bk, dp, dq, ai, aj, bl, ak, al, bm, dr, bn int32
	var bo, T, am, ds, bp, U, bq, br, bs, w, an, V, dt, bt, du, bu int32
	var dv, dw, ao, ap, aq, ar, bv, dx, bw, bx, dy, as, dz, by, bz, bA int32
	var bB, bC, bD, bE, bF, at, bG, A, dA, g, B, dB, au, bH, dC, bI int32
	var bJ, dD, av, dE, C, bK, aw, bL, bM, dF, dG, bN, dH, dI, dJ, dK int32
	var p, dL, ax, bO, bP, dM, bQ, dN, ay, bR, bS, dO, dP, bT, bU, dQ int32
	var W, az, bV, dR, aA, dS, q, D, dT, h, E, dU, aB, bW, dV, bX int32
	var bY, dW, aC, dX, F, bZ, aD, b0, b1, dY, dZ, b2, d0, d1, d2, d3 int32
	var r, d4, aE, b3, b4, d5, b5, d6, aF, b6, b7, d7, d8, b8, b9, d9 int32
	var X, aG, ca, ea, aH, eb, l, ec, ed, G, ee, d, aI, ef, cb, Y int32
	var cc, x, aJ, Z, eg, cd, eh, ce, ei, ej, aK, aL, aM, aN, cf, ek int32
	var cg, ch, ci, aa, aO, el, cj, ab, ck, cl, cm, y, aP, ac, em, cn int32
	var en, co, eo, ep, aQ, aR, cp, aS, aT, cq, eq, cr, cs, ct, er, aU int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, aV, cD, H, es, i, I, et int32
	var aW, cE, eu, cF, cG, ev, aX, ew, J, cH, aY, cI, cJ, ex, ey, cK int32
	var ez, eA, eB, eC, s, eD, aZ, cL, cM, eE, cN, eF, a0, cO, cP, eG int32
	var eH, cQ, cR, eI, ad, a1, cS, eJ, a2, eK, t, K, eL, j, L, eM int32
	var a3, cT, eN, cU, cV, eO, a4, eP, N, cW, a5, cX, cY, eQ, eR, cZ int32
	var eS, eT, eU, eV, u, eW, a6, c0, c1, eX, c2, eY, a7, c3, c4, eZ int32
	var e0, c5, c6, e1, ae, a8, c7, e2, a9, e3, n, e4, e5, O, c8, e6 int32
	var e7, e8, e9, fa, P int32
	var ba, fb, fc, fd, fe, bb, ff, fg, fh, fi int64
	Q = 0
	c9 = m.G0
	f = c9 - 32
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if bc&16 != 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if da == l3 {
		P = o
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(l2+l3) <= uint32(af) {
		goto C
	}
	if uint32(af) <= uint32(l2) {
		goto D
	}
	if bc&1024 != 0 {
		goto E
	}
	if 12 < uint32(l3) {
		goto c
	}
F:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if de&16 == 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if dg&16 == 0 {
		goto c
	}
	bd = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bd
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = f + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dh
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	di = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	dj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = dj - l2
	k = l3 - e
	bf = f + 16
	bg = f + 28
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dk&4 != 0 {
		goto G
	}
	ee = m.G0
	d = ee - 32
	m.G0 = d
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bb
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	aI = *(*int32)(unsafe.Add(a, uint32(bg)))
	ef = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cb&64 != 0 {
		goto H
	}
	Y = ef
I:
	if cb&1024 != 0 {
		goto J
	}
	ci = e << 1
	if ci == 0 {
		goto e
	}
	base.MemoryCopy(m, d, Y+l2<<1, ci)
e:
	aa = e + k
	aO = *(*int32)(unsafe.Add(a, uint32(bf)))
	el = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cj&64 != 0 {
		goto K
	}
	ab = el
L:
	ck = d + e<<1
	if cj&1024 != 0 {
		goto M
	}
	ct = k << 1
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, ck, ab, ct)
f:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[28])))
	switch aa - 1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	if 4 < uint32(aa) {
		goto Q
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1312)))
	if es != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	eK = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	t = eK
s:
	if t != 0 {
		goto S
	}
	O = 0
g:
	m.G0 = d + 32
	c8 = O
T:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	P = c8
d:
	m.G0 = f + 32
	m.StepsLeft = b
	return P
c:
	m.StepsLeft = b - 1
	fa = Fn5972(m, l0, o, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	P = fa
	goto d
C:
	m.StepsLeft = b - 1
	db = Fn5972(m, l0, z, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	P = db
	goto d
D:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	dd = Fn5972(m, l0, dc, l2-af, l3, 0)
	a = m.M
	b = m.StepsLeft
	P = dd
	goto d
E:
	if uint32(l3) < 25 {
		goto F
	}
	goto c
G:
	dl = m.G0
	c = dl - 32
	m.G0 = c
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bh&64 != 0 {
		goto U
	}
	R = dm
V:
	if bh&1024 != 0 {
		goto W
	}
	if e == 0 {
		goto h
	}
	bi = e & 3
	if 4 <= uint32(e) {
		goto X
	}
	aj = Q
Y:
	bl = 1
	ak = c + aj
	al = R + (aj<<(uint(bl)%32) + l2<<(uint(bl)%32))
	bm = bi
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(dr)
	bn = 1
	bo = bm - bn
	if bo != 0 {
		ak = ak + bn
		al = al + 2
		bm = bo
		goto Z
	}
h:
	T = e + k
	am = *(*int32)(unsafe.Add(a, uint32(bf)))
	ds = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if bp&64 != 0 {
		goto aa
	}
	U = ds
ab:
	bq = c + e
	if bp&1024 != 0 {
		goto ac
	}
	if k == 0 {
		goto i
	}
	br = k & 3
	bs = 0
	if 4 <= uint32(k) {
		goto ad
	}
	ap = bs
ae:
	aq = c + (ap + e)
	ar = U + ap<<1
	bv = br
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dx)
	bw = 1
	bx = bv - bw
	if bx != 0 {
		aq = aq + bw
		ar = ar + 2
		bv = bx
		goto af
	}
i:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[28])))
	switch T - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	if 8 < uint32(T) {
		goto aj
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1312)))
	if dA != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	dS = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	q = dS
t:
	if q != 0 {
		goto al
	}
	G = 0
j:
	m.G0 = c + 32
	c8 = G
	goto T
U:
	R = ag + 8
	goto V
W:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, c, R+l2, e)
	goto h
X:
	v = R + l2<<1
	ah = Q
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = c + ah
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dn)
	bj = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v+bj))))
	*(*uint8)(unsafe.Add(a, uint32(S+1))) = uint8(do)
	bk = 4
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(v+bk))))
	*(*uint8)(unsafe.Add(a, uint32(S+bj))) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	*(*uint8)(unsafe.Add(a, uint32(S+3))) = uint8(dq)
	ai = ah + bk
	if e&-4 != ai {
		v = v + 8
		ah = ai
		goto am
	}
	if bi == 0 {
		goto h
	}
	aj = ai
	goto Y
aa:
	U = am + 8
	goto ab
ac:
	if k == 0 {
		goto i
	}
	base.MemoryCopy(m, bq, U, k)
	goto i
ad:
	w = U
	an = bs
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = an + bq
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(dt)
	bt = 2
	du = int32(*(*uint8)(unsafe.Add(a, uint32(w+bt))))
	*(*uint8)(unsafe.Add(a, uint32(V+1))) = uint8(du)
	bu = 4
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(w+bu))))
	*(*uint8)(unsafe.Add(a, uint32(V+bt))) = uint8(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	*(*uint8)(unsafe.Add(a, uint32(V+3))) = uint8(dw)
	ao = an + bu
	if k&-4 != ao {
		w = w + 8
		an = ao
		goto an
	}
	if br == 0 {
		goto i
	}
	ap = ao
	goto ae
al:
	ed = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(ed))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	fe = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fe
	G = q
	goto j
aj:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1312)))
	if dT != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	eb = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	l = eb
u:
	if l == 0 {
		goto ap
	}
	ec = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(ec))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	fb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fd
	G = l
	goto j
v:
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	if bG == 0 {
		goto b
	}
	G = bG
	goto j
ai:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((bC-49)&255) {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((bD-48)&255) {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((bE-48)&255) {
		goto b
	}
	bF = bC*100 + bD*10 + bE - 5328
	if 255 < uint32(bF) {
		goto b
	}
	at = as + bF<<2 + 17408
	goto v
ah:
	by = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if by < 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[29]))))
	if bz == 255 {
		goto b
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if bA < 0 {
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[29]))))
	if bB == 255 {
		goto b
	}
	at = as + bz<<8 + bB<<2
	goto v
ag:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = as + dz<<2 + 16384
	goto v
ak:
	g = A + 1448
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	bH = au + 24
	if uint32(bH) <= uint32(dB) {
		goto aq
	}
	av = 2
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bK = Fn3680(m, C)
	a = m.M
	b = m.StepsLeft
	if bK == 99 {
		goto ar
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dH != 0 {
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dI+832, bK)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, _consts[30]))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dE+dJ))))
	if dK != 1 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = ax + 8
	bP = ax + 24
	if uint32(bP) <= uint32(dL) {
		goto as
	}
	m.StepsLeft = b - 1
	dN = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if dN != 99 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	bR = ay + 8
	bS = ay + 24
	dO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(dO) < uint32(bS) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay))) = av | g
	dP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = dP + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bT
	if bT != 200 {
		W = bR
		goto l
	}
	bU = bR
at:
	az = p
	bV = bU
au:
	dR = *(*int32)(unsafe.Add(a, uint32(az)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(az)+156)) = g
	aA = bV
y:
	q = aA
	goto t
aq:
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	*(*int32)(unsafe.Add(a, uint32(au))) = g | 2
	dC = *(*int32)(unsafe.Add(a, uint32(A)+1464))
	bI = dC + 1
	*(*int32)(unsafe.Add(a, uint32(A)+1464)) = bI
	bJ = au + 8
	if bI != 200 {
		q = bJ
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1456)) = dD
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = g
	q = bJ
	goto t
l:
	aA = W
	goto y
ar:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = aw + 8
	bM = aw + 24
	dF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(dF) < uint32(bM) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | g
	dG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = dG + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bN
	if bN != 200 {
		W = bL
		goto l
	}
	az = C
	bV = bL
	goto au
av:
	aA = 0
	goto y
k:
	m.StepsLeft = b - 1
	dQ = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	W = dQ
	goto l
as:
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	*(*int32)(unsafe.Add(a, uint32(ax))) = av | g
	dM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = dM + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bQ
	if bQ == 200 {
		bU = bO
		goto at
	}
	W = bO
	goto l
ao:
	h = D + 1448
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	bW = aB + 40
	if uint32(bW) <= uint32(dU) {
		goto aw
	}
	aC = 2
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bZ = Fn3680(m, F)
	a = m.M
	b = m.StepsLeft
	if bZ == 99 {
		goto ax
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if d0 != 0 {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, d1+832, bZ)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, _consts[30]))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(dX+d2))))
	if d3 != 1 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = aE + 8
	b4 = aE + 40
	if uint32(b4) <= uint32(d4) {
		goto ay
	}
	m.StepsLeft = b - 1
	d6 = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if d6 != 99 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	b6 = aF + 8
	b7 = aF + 40
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(d7) < uint32(b7) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC | h
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b8 = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b8
	if b8 != 200 {
		X = b6
		goto n
	}
	b9 = b6
az:
	aG = r
	ca = b9
aA:
	ea = *(*int32)(unsafe.Add(a, uint32(aG)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(aG)+156)) = h
	aH = ca
z:
	l = aH
	goto u
aw:
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	*(*int32)(unsafe.Add(a, uint32(aB))) = h | 2
	dV = *(*int32)(unsafe.Add(a, uint32(D)+1464))
	bX = dV + 1
	*(*int32)(unsafe.Add(a, uint32(D)+1464)) = bX
	bY = aB + 8
	if bX != 200 {
		l = bY
		goto u
	}
	dW = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(D)+1456)) = dW
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = h
	l = bY
	goto u
n:
	aH = X
	goto z
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	b0 = aD + 8
	b1 = aD + 40
	dY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(dY) < uint32(b1) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC | h
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b2 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b2
	if b2 != 200 {
		X = b0
		goto n
	}
	aG = F
	ca = b0
	goto aA
aB:
	aH = 0
	goto z
m:
	m.StepsLeft = b - 1
	d9 = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	X = d9
	goto n
ay:
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC | h
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b5 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b5
	if b5 == 200 {
		b9 = b3
		goto az
	}
	X = b3
	goto n
ap:
	G = 0
	goto j
H:
	Y = aI + 8
	goto I
J:
	if e == 0 {
		goto e
	}
	cc = e & 3
	if 4 <= uint32(e) {
		goto aC
	}
	aL = Q
aD:
	aM = Y + (l2 + aL)
	aN = d + aL<<1
	cf = cc
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(ek)
	cg = 1
	ch = cf - cg
	if ch != 0 {
		aM = aM + cg
		aN = aN + 2
		cf = ch
		goto aE
	}
	goto e
aC:
	x = d
	aJ = Q
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aJ + (l2 + Y)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(eg)
	cd = 2
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	*(*uint16)(unsafe.Add(a, uint32(x+cd))) = uint16(eh)
	ce = 4
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cd))))
	*(*uint16)(unsafe.Add(a, uint32(x+ce))) = uint16(ei)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(Z+3))))
	*(*uint16)(unsafe.Add(a, uint32(x+6))) = uint16(ej)
	aK = aJ + ce
	if e&-4 != aK {
		x = x + 8
		aJ = aK
		goto aF
	}
	if cc == 0 {
		goto e
	}
	aL = aK
	goto aD
K:
	ab = aO + 8
	goto L
M:
	if k == 0 {
		goto f
	}
	cl = k & 3
	cm = 0
	if 4 <= uint32(k) {
		goto aG
	}
	aR = cm
aH:
	cp = 1
	aS = d + (aR<<(uint(cp)%32) + e<<(uint(cp)%32))
	aT = ab + aR
	cq = cl
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(eq)
	cr = 1
	cs = cq - cr
	if cs != 0 {
		aS = aS + 2
		aT = aT + cr
		cq = cs
		goto aI
	}
	goto f
aG:
	y = ck
	aP = cm
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + aP
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(em)
	cn = 2
	en = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	*(*uint16)(unsafe.Add(a, uint32(y+cn))) = uint16(en)
	co = 4
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ac+cn))))
	*(*uint16)(unsafe.Add(a, uint32(y+co))) = uint16(eo)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ac+3))))
	*(*uint16)(unsafe.Add(a, uint32(y+6))) = uint16(ep)
	aQ = aP + co
	if k&-4 != aQ {
		y = y + 8
		aP = aQ
		goto aJ
	}
	if cl == 0 {
		goto f
	}
	aR = aQ
	goto aH
S:
	e5 = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(e5))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aa
	fi = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fi
	O = t
	goto g
Q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1312)))
	if eL != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	e3 = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	n = e3
w:
	if n == 0 {
		goto aL
	}
	e4 = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(e4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	ff = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fh
	O = n
	goto g
x:
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cD == 0 {
		goto a
	}
	O = cD
	goto g
P:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 1 < uint32((cz-49)&65535) {
		goto a
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((cA-48)&65535) {
		goto a
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 9 < uint32((cB-48)&65535) {
		goto a
	}
	cC = cA*10 + cz*100 + cB
	if 5583 < uint32(cC&65535) {
		goto a
	}
	aV = aU + cC&65535<<2 - 3904
	goto x
O:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 127 < uint32(cv) {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[29]))))
	if cw == 255 {
		goto a
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if 127 < uint32(cx) {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[29]))))
	if cy == 255 {
		goto a
	}
	aV = aU + cw<<8 + cy<<2
	goto x
N:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 255 < uint32(cu) {
		goto a
	}
	aV = aU + cu<<2 + 16384
	goto x
R:
	i = H + 1448
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	et = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	cE = aW + 24
	if uint32(cE) <= uint32(et) {
		goto aM
	}
	aX = 2
	ew = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cH = Fn3680(m, J)
	a = m.M
	b = m.StepsLeft
	if cH == 99 {
		goto aN
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ez != 0 {
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eA+832, cH)
	a = m.M
	b = m.StepsLeft
	eB = *(*int32)(unsafe.Add(a, _consts[30]))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ew+eB))))
	if eC != 1 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = aZ + 8
	cM = aZ + 24
	if uint32(cM) <= uint32(eD) {
		goto aO
	}
	m.StepsLeft = b - 1
	eF = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if eF != 99 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	cO = a0 + 8
	cP = a0 + 24
	eG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(eG) < uint32(cP) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX | i
	eH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cQ = eH + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cQ
	if cQ != 200 {
		ad = cO
		goto p
	}
	cR = cO
aP:
	a1 = s
	cS = cR
aQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(a1)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(a1)+156)) = i
	a2 = cS
A:
	t = a2
	goto s
aM:
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	*(*int32)(unsafe.Add(a, uint32(aW))) = i | 2
	eu = *(*int32)(unsafe.Add(a, uint32(H)+1464))
	cF = eu + 1
	*(*int32)(unsafe.Add(a, uint32(H)+1464)) = cF
	cG = aW + 8
	if cF != 200 {
		t = cG
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)+156))
	*(*int32)(unsafe.Add(a, uint32(H)+1456)) = ev
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = i
	t = cG
	goto s
p:
	a2 = ad
	goto A
aN:
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	cI = aY + 8
	cJ = aY + 24
	ex = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(ex) < uint32(cJ) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | i
	ey = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = ey + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cK
	if cK != 200 {
		ad = cI
		goto p
	}
	a1 = J
	cS = cI
	goto aQ
aR:
	a2 = 0
	goto A
o:
	m.StepsLeft = b - 1
	eI = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	ad = eI
	goto p
aO:
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX | i
	eE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cN = eE + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cN
	if cN == 200 {
		cR = cL
		goto aP
	}
	ad = cL
	goto p
aK:
	j = K + 1448
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	cT = a3 + 40
	if uint32(cT) <= uint32(eM) {
		goto aS
	}
	a4 = 2
	eP = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cW = Fn3680(m, N)
	a = m.M
	b = m.StepsLeft
	if cW == 99 {
		goto aT
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if eS != 0 {
		goto q
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eT+832, cW)
	a = m.M
	b = m.StepsLeft
	eU = *(*int32)(unsafe.Add(a, _consts[30]))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eP+eU))))
	if eV != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	c0 = a6 + 8
	c1 = a6 + 40
	if uint32(c1) <= uint32(eW) {
		goto aU
	}
	m.StepsLeft = b - 1
	eY = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if eY != 99 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	c3 = a7 + 8
	c4 = a7 + 40
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(eZ) < uint32(c4) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a4 | j
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c5 = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c5
	if c5 != 200 {
		ae = c3
		goto r
	}
	c6 = c3
aV:
	a8 = u
	c7 = c6
aW:
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(a8)+156)) = j
	a9 = c7
B:
	n = a9
	goto w
aS:
	*(*int32)(unsafe.Add(a, uint32(L))) = cT
	*(*int32)(unsafe.Add(a, uint32(a3))) = j | 2
	eN = *(*int32)(unsafe.Add(a, uint32(K)+1464))
	cU = eN + 1
	*(*int32)(unsafe.Add(a, uint32(K)+1464)) = cU
	cV = a3 + 8
	if cU != 200 {
		n = cV
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(L)+156))
	*(*int32)(unsafe.Add(a, uint32(K)+1456)) = eO
	*(*int32)(unsafe.Add(a, uint32(L)+156)) = j
	n = cV
	goto w
r:
	a9 = ae
	goto B
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	cX = a5 + 8
	cY = a5 + 40
	eQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(eQ) < uint32(cY) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cY
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 | j
	eR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cZ = eR + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cZ
	if cZ != 200 {
		ae = cX
		goto r
	}
	a8 = N
	c7 = cX
	goto aW
aX:
	a9 = 0
	goto B
q:
	m.StepsLeft = b - 1
	e1 = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	ae = e1
	goto r
aU:
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a4 | j
	eX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c2 = eX + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c2
	if c2 == 200 {
		c6 = c0
		goto aV
	}
	ae = c0
	goto r
aL:
	O = 0
	goto g
}
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bv, b, s, bw, al, am, bx, D, an, E, ao, F, d, G, by, ap int32
	var bz, bA, aq, f, bB, t, bC, bD, H, bE, h, u, bF, ar, n, v int32
	var w, bG, as, x, bH, at, bI, bJ, y, bK, I, z, bL, J, au, bM int32
	var av, K, L, aw, N, bN, bO, bP, bQ, bR, ax, ay, az, bS, bT, i int32
	var O, bU, j, bV, aA, bW, bX, aB, o, aC, bY, bZ, b0, b1, b2, A int32
	var b3, aD, P, aE, aF, b4, b5, aG, aH, b6, b7, b8, b9, p, ca, aI int32
	var aJ, cb, aK, cc, cd, ce, e, cf, aL, aM, aN, cg, ch, ci, aO, Q int32
	var q, aP, cj, ck, aQ, R, aR, aS, S, cl, T, U, cm, cn, co, cp int32
	var aT, cq, cr, aU, V, cs, ct, W, aV, cu, cv, r, aW, X, aX, aY int32
	var aZ, g, B, cw, cx, Y, Z, a0, a1, cy, a2, cz, cA, a3, a4, cB int32
	var cC, a5, a6, cD, a7, a8, a9, ba, bb, cE, bc, cF, cG, aa, cH, ab int32
	var bd, cI, ac, ad, cJ, cK, cL, cM, be, cN, cO, bf, ae, cP, af, cQ int32
	var cR, bg, cS, bh, ag, k, bi, cT, bj, bk, bl, cU, bm, bn, cV, cW int32
	var cX, bo, bp, bq, ah, cY, cZ, ai, c0, c1, c2, C, c3, c4, aj, c5 int32
	var c6, c7, c8, br, l, c9, da, ak, db, dc, bs, bt, bu int32
	bv = m.G0
	b = bv - 192
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bw&16 != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	D = Fn5955(m, s, l0)
	a = m.M
	c = m.StepsLeft
	an = 24
	E = l0 + an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	if D != 0 {
		F = D
		d = E
		goto j
	}
	bs = ao
	bt = 0
	bu = E
t:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bs
	m.G0 = b + 192
	m.StepsLeft = c
	return bt
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if by&16 == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	aq = Fn2007(m, G, F, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	f = aq
v:
	if f < 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bC&16 != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	H = Fn5955(m, t, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	if H == 0 {
		goto y
	}
	h = H
	u = b + 16
z:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if ar&64 != 0 {
		goto A
	}
	n = bF
B:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ar&1024 != 0 {
		goto C
	}
	if v == 0 {
		goto d
	}
	x = 0
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(n+x))))
	if bH == 36 {
		goto E
	}
	at = x + 2
	if uint32(n+at) < uint32(n+v<<1) {
		x = at
		goto D
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	Q = bJ
F:
	q = Q + f
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cj&16 != 0 {
		bh = aP
		ag = q
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40
	aQ = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aQ
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25380868
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 | 1
	aR = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 8
	aS = b + 48
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cl&16 == R {
		goto G
	}
	W = S
	aV = aQ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cv
	r = b + 188
	if Q == 0 {
		goto I
	}
	aY = W
J:
	aZ = b + 160
	g = 0
	B = aY
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if uint32(q) <= uint32(g) {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Y = cx + g
	if uint32(Y) <= uint32(f) {
		goto l
	}
	if uint32(g) <= uint32(f) {
		goto L
	}
M:
	if uint32(Y) <= uint32(q) {
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	m.StepsLeft = c - 1
	a5 = Fn5972(m, l0, cC, q-g, Y-q, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	if a5 != 0 {
		goto N
	}
	ba = a6
	bb = d
O:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	C = 0
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	aj = C
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25380868
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	br = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if br == aR {
		l = aj
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, br)
	a = m.M
	c = m.StepsLeft
	l = aj
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	da = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	ak = l
m:
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = dc
	bt = ak
	bu = db
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	al = 24
	am = l0 + al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	F = s
	d = am
	goto j
u:
	ap = 0
	m.StepsLeft = c - 1
	bz = Fn2014(m, l0, G, F, b+20)
	a = m.M
	c = m.StepsLeft
	if bz == ap {
		ak = ap
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = bA
	goto v
w:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = bB
	goto m
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ai
	goto f
k:
	k = 0
	m.StepsLeft = c - 1
	bi = Fn5972(m, l0, bh, k, f, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	if bi == k {
		ah = k
		goto n
	}
	bj = b + 44
	m.StepsLeft = c - 1
	bk = Fn5956(m, l0, bj, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	if bk == 0 {
		ah = k
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = c - 1
	bm = Fn5972(m, l0, bl, ag, cU-ag, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	if bm != 0 {
		goto Q
	}
	bo = bn
	bp = k
	bq = d
R:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bo
	ah = bp
n:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	l = ah
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	l = aO
	goto b
y:
	l = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	h = t
	u = b + 16
	goto z
A:
	n = h + 8
	goto B
o:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if y == -1 {
		Q = I
		goto F
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bL&16 != 0 {
		goto T
	}
	m.StepsLeft = c - 1
	J = Fn5955(m, z, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = au
	if J == 0 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = J
	K = bM
U:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 1
	L = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 | 1
	aw = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(aw)
	N = I + f
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if bN&4 == 0 {
		goto V
	}
	ax = av
	ay = K
	az = aw
W:
	bS = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	i = bS + (bT - I)
	if uint32(i) <= 1073741822 {
		goto X
	}
Y:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j != 0 {
		goto Z
	}
aa:
	e = 0
a:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	switch cf - 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
i:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto ad
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = ci
	ag = N
	goto k
E:
	y = x >> 1
	goto o
C:
	if v == 0 {
		goto d
	}
	w = 0
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
	if bG == 36 {
		y = w
		goto o
	}
	as = w + 1
	if v != as {
		w = as
		goto ae
	}
	goto d
T:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	av = z
	K = h
	goto U
V:
	m.StepsLeft = c - 1
	bO = Fn5134(m, b+36)
	a = m.M
	c = m.StepsLeft
	if bO != 0 {
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+184))
		ax = bR
		ay = bQ
		az = bP
		goto W
	}
	e = 0
	goto a
af:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(bX) < uint32(i) {
		goto ag
	}
ah:
	aB = b + 40
	if uint32(O) < uint32(i) {
		goto ai
	}
	o = O
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY == 1 {
		goto ak
	}
	if uint32(o) <= uint32(aC) {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	b2 = Fn1106(m, aB, o-b1)
	a = m.M
	c = m.StepsLeft
	if b2 != 0 {
		goto c
	}
	e = 0
	goto a
X:
	O = i + az
	bU = base.B2i32(uint32(O) < uint32(i))
	if bU == 0 {
		goto af
	}
	goto Y
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+160))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = bV + aA
	m.StepsLeft = c - 1
	Fn1069(m, j, 129, 0)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = bW - aA
	goto aa
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	goto ah
ai:
	o = 0
	goto aj
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD&64 != 0 {
		goto al
	}
	P = b3
am:
	aE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aD&1024 != 0 {
		goto an
	}
	m.StepsLeft = c - 1
	b5 = Fn2016(m, b+36, y, f, N, aF, P, aE)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto p
	}
	e = 0
	goto a
ak:
	if uint32(o) <= uint32(aC) {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	b0 = Fn1105(m, aB, o-bZ)
	a = m.M
	c = m.StepsLeft
	if b0 != 0 {
		goto c
	}
	e = 0
	goto a
al:
	P = A + 8
	goto am
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if aG == aH {
		goto ao
	}
	if 1073741823 <= uint32(aG-aH) {
		goto ap
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cc == 1 {
		goto aq
	}
	m.StepsLeft = c - 1
	ce = Fn5138(m, b+36, aK, 0)
	a = m.M
	c = m.StepsLeft
	e = ce
	goto a
an:
	m.StepsLeft = c - 1
	b4 = Fn2015(m, b+36, y, f, N, aF, P, aE)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		goto p
	}
	e = 0
	goto a
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[32])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+448))
	e = b9
	goto a
ap:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+160))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = ca + aI
	aJ = 0
	m.StepsLeft = c - 1
	Fn11038(m, p, 129, aJ, aI)
	a = m.M
	c = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = cb - 1
	e = aJ
	goto a
aq:
	m.StepsLeft = c - 1
	cd = Fn5137(m, b+36, aK, 0)
	a = m.M
	c = m.StepsLeft
	e = cd
	goto a
q:
	m.StepsLeft = c - 1
	Fn1062(m, aN)
	a = m.M
	c = m.StepsLeft
	goto i
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aM == L {
		goto i
	}
	aN = aM
	goto q
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != L {
		aN = aL
		goto q
	}
	goto i
ad:
	l = 0
	goto b
G:
	T = S
	U = R
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn == U {
		goto as
	}
	aT = U
at:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cq+aT<<2))) = cm
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU = cr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	V = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cs&16 == 0 {
		T = V
		U = aU
		goto ar
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	W = V
	aV = ct
	goto H
as:
	m.StepsLeft = c - 1
	co = Fn11093(m, aS, 32)
	a = m.M
	c = m.StepsLeft
	if co != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
		aT = cp
		goto at
	}
	aj = 0
	goto P
I:
	aW = 0
	m.StepsLeft = c - 1
	X = Fn5956(m, l0, r, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	if X == aW {
		C = aW
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aX == 0 {
		C = X
		goto g
	}
	aY = aX
	goto J
au:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	C = cS
	goto g
e:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(cH+aa<<2-4)))
	bd = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cI&16 != 0 {
		af = ab
		goto r
	}
	ac = bd
	ad = ab
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cK == ac {
		goto ax
	}
	be = ac
ay:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cN+be<<2))) = cJ
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = cO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cP&16 == 0 {
		ac = bf
		ad = ae
		goto aw
	}
	af = ae
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	bg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bg != 0 {
		g = g + cG
		B = bg
		goto K
	}
	goto au
az:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	goto e
l:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m.StepsLeft = c - 1
	bc = Fn5956(m, cE, r, b+172)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	if bc == 0 {
		goto f
	}
	goto e
L:
	Z = 0
	m.StepsLeft = c - 1
	a0 = Fn5972(m, l0, B, Z, f-g, Z)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	if a0 == Z {
		ai = a1
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m.StepsLeft = c - 1
	a2 = Fn5956(m, cy, r, aZ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a2
	if a2 == 0 {
		goto aA
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m.StepsLeft = c - 1
	a3 = Fn5956(m, cA, r, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 == 0 {
		ai = a4
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a4
	goto M
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ai = cz
	goto h
N:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m.StepsLeft = c - 1
	a7 = Fn5956(m, cD, r, aZ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a7 != 0 {
		goto az
	}
	ba = a9
	bb = a8
	goto O
av:
	af = 0
	goto r
ax:
	m.StepsLeft = c - 1
	cL = Fn11093(m, aS, 32)
	a = m.M
	c = m.StepsLeft
	if cL == 0 {
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = cM
	goto ay
Q:
	m.StepsLeft = c - 1
	cV = Fn5956(m, l0, bj, b+184)
	a = m.M
	c = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bo = cX
	bp = cV
	bq = cW
	goto R
}
func Fn2475(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dg, b, dh, a0, a1, di, dj, dk, dl, a2, a3, f, dm, C, a4, dn int32
	var k, D, do, a5, dp, dq, dr, ds, dt, a6, du, a7, a8, a9, dv, dw int32
	var ba, dx, bb, bc, aa, ab, dy, l, dz, bd, ac, be, bf, bg, ad, dA int32
	var dB, bh, dC, dD, bi, dE, dF, dG, dH, bj, ae, dI, dJ, dK, bk, bl int32
	var E, bm, bn, F, bo, dL, dM, dN, dO, dP, dQ, dR, dS, af, bp, ag int32
	var dT, dU, dV, ah, dW, dX, G, dY, dZ, bq, d0, d1, t, d2, d3, d4 int32
	var d5, d6, d7, d8, H, br, bs, d9, bt, ea, ai, aj, bu, bv, u, ak int32
	var eb, ec, al, I, bw, ed, J, bx, K, by, L, am, bz, ee, ef, an int32
	var eg, bA, eh, ei, bB, bC, o, ej, bD, ek, el, p, bE, em, en, x int32
	var bF, ao, v, bG, bH, ap, aq, bI, ar, as, bJ, at, N, eo, au, ep int32
	var av, eq, j, aw, bK, r, ax, er, i, es, bL, et, bM, bN, bO, O int32
	var bP, bQ, bR, y, bS, bT, ay, bU, bV, eu, ev, ew, bW, bX, ex, bY int32
	var bZ, b0, b1, az, b2, b3, aA, aB, b4, b5, b6, aC, b7, b8, ey, ez int32
	var eA, b9, ca, P, eB, cb, cc, s, eC, aD, cd, Q, ce, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, aE, cf, aF, eL, eM, eN, aG, eO, eP, R, eQ int32
	var eR, cg, eS, eT, w, eU, eV, eW, eX, eY, eZ, e0, S, ch, ci, cj int32
	var aH, e1, e2, T, e3, e4, e5, e6, ck, e7, e8, g, e9, fa, cl, fb int32
	var fc, fd, fe, ff, fg, fh, cm, fi, cn, z, fj, fk, aI, fl, fm, fn int32
	var fo, aJ, fp, fq, co, cp, fr, fs, ft, cq, cr, cs, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, aK, fG, fH, ct, q, U, fI, A int32
	var cu, cv, V, cw, aL, aM, cx, cy, cz, cA, fJ, cB, cC, cD, cE, aN int32
	var aO, aP, cF, fK, cG, cH, cI, aQ, fL, fM, fN, n, cJ, B, cK, aR int32
	var fO, W, fP, h, fQ, cL, cM, fR, fS, cN, fT, cO, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, X, f2, cP, aS, cQ, f3, d, aT, f4, cR, aU, f5 int32
	var f6, cS, cT, f7, cU, f8, f9, ga, gb, gc, aV, cV, gd, cW, ge, gf int32
	var Y, gg, gh, gi, gj, gk, gl, gm, gn, cX, gp, gq, gr, gs, gt, gu int32
	var gv, cY, Z, aW, gw, cZ, gx, gy, gz, c0, gA, gB, gC, c1, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, c2, gP, gQ, c3, gR, gS int32
	var c4 int32
	var c5, gT, gU, c6, gV, gW, gX, gY, gZ, c7, c8, e, g0, aX, g1, c9 int64
	var da, db, g2, g3, aY, dc, dd, de, g4, df, aZ, g5, g6 int64
	_, _, _ = dI, gF, gO
	dg = m.G0
	b = dg - 688
	m.G0 = b
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | 1
	a0 = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	a1 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+824))
	if a3 != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	ek = *(*int32)(unsafe.Add(a, uint32(bD)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+32))
	m.StepsLeft = c - 1
	p = m.T0[el].(func(*base.Module, int32, int32) int32)(m, bD, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	if p != 0 {
		goto C
	}
D:
	c2 = 0
E:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ
	c3 = c2
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8637672
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 != c4 {
		goto G
	}
H:
	m.G0 = b + 688
	m.StepsLeft = c
	return c3
A:
	f = b + 16
	dm = *(*int32)(unsafe.Add(a, uint32(a2)+820))
	C = dm
	a4 = a3 << 3
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	k = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if k == 0 {
		goto b
	}
	D = k & -1048576
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if do != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)+8))))
	if dp != 0 {
		goto J
	}
	a6 = D - -64
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(k)>>6)&16380-256)))))
	a7 = int32(uint32(k) >> 3)
	if int32(uint32(du)>>(uint(a7)%32))&1 != 0 {
		goto b
	}
	a8 = 1
	a9 = a7&131071 + a8
	dv = 0
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(a9)>>3)&32764-256)))))
	if int32(uint32(dw)>>(uint(a9)%32))&a8 == dv {
		goto b
	}
	ba = 7
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(dx<<2)+uint32(_consts[25])))
	if uint32(ba) <= uint32(bb) {
		goto K
	}
	bc = bb
L:
	aa = k | bc
	ab = 0
	dy = m.G0
	l = dy - 16
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ab)
	dz = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dz+172)))
	if bd != 0 {
		goto M
	}
	bg = ab
N:
	ad = aa & -1048576
	dA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dA == 0 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aa&-8-8)))
	bh = dB & -4
P:
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if dD != 1 {
		goto Q
	}
	bj = bg
R:
	if bj == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ae == 0 {
		goto r
	}
	dI = 8
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	dK = dJ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+8)), uint32(dK))
r:
	m.G0 = l + 16
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	if bl != E {
		goto S
	}
	bm = 0
T:
	if bm != 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = bn & -4
	switch bn&3 - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	t = dS
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	m.StepsLeft = c - 1
	d7 = Fn2505(m, E, d6)
	a = m.M
	c = m.StepsLeft
	if d7 == 0 {
		goto X
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	H = base.B2i32(d8&8 == 0)
j:
	if H == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c5 = *(*int64)(unsafe.Add(a, uint32(br+104)))
	if base.B2i32(c5&-4294967296 == -523986010112)|base.B2i32(c5&4294967295 == 0) != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bs == d9 {
		goto Y
	}
	bA = bs
Z:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eh+bA<<3))) = base.I64_extend_i32_u(br) | -498216206336
	ei = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ei + 1
i:
	bB = 8
	bC = a4 - bB
	if bC != 0 {
		C = C + bB
		a4 = bC
		goto I
	}
	goto B
J:
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(dq)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds<<2)+uint32(_consts[25])))
	m.StepsLeft = c - 1
	Fn3508(m, dr, k, dt)
	a = m.M
	c = m.StepsLeft
	goto b
K:
	bc = ba
	goto L
M:
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	if ac != 0 {
		goto aa
	}
ab:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bf)
	bg = bf
	goto N
aa:
	be = 0
	m.StepsLeft = c - 1
	Fn1154(m, ac, 8495374, be, l+8, 31, be)
	a = m.M
	c = m.StepsLeft
	goto ab
ac:
	bk = 0
	m.StepsLeft = c - 1
	Fn10874(m, bk, bk)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bh = ad + 32
	goto P
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bi)+3444))
	if dE == 0 {
		goto ac
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bi)+3440))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.StepsLeft = c - 1
	Fn3524(m, dG, aa)
	a = m.M
	c = m.StepsLeft
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	bj = dH
	goto R
S:
	bm = bl
	goto T
V:
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	t = d1
	goto f
U:
	af = *(*int32)(unsafe.Add(a, uint32(F)+60))
	bp = af & 3
	if 2 <= uint32(bp) {
		goto ad
	}
	ah = af & -4
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if dW&1 != 0 {
		goto ae
	}
	G = ah
af:
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if dY&1 != 0 {
		goto ag
	}
	bq = G
ah:
	d0 = *(*int32)(unsafe.Add(a, uint32(bq+32)))
	t = d0
	goto f
W:
	m.StepsLeft = c - 1
	bo = Fn7117(m, F)
	a = m.M
	c = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(bo)+136))
	if dL != 0 {
		m.StepsLeft = c - 1
		dM = Fn7170(m, bo)
		a = m.M
		c = m.StepsLeft
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = *(*int32)(unsafe.Add(a, uint32(dN)))
		dP = *(*int32)(unsafe.Add(a, uint32(dO)+4))
		dQ = *(*int32)(unsafe.Add(a, uint32(dP)+72))
		m.StepsLeft = c - 1
		dR = Fn2505(m, E, dQ)
		a = m.M
		c = m.StepsLeft
		H = dR
		goto j
	}
	H = 0
	goto j
ai:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if bp == 3 {
		goto ai
	}
	ag = af & -4
	dT = 0
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if dU&1 == dT {
		t = ag
		goto f
	}
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	t = dV & -8
	goto f
ae:
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	G = dX & -8
	goto af
ag:
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	bq = dZ & -8
	goto ah
X:
	H = 0
	goto j
Y:
	bt = b + 40
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ea == bt {
		al = 16
		goto aj
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai == 0 {
		goto ak
	}
	if 134217727 < uint32(ai) {
		u = 0
		goto s
	}
	aj = 1
	bu = ai << (uint(aj) % 32)
	bv = bu << 3
	u = base.B2i32(7 < uint32(aj<<(uint(0-base.I32_clz(bv-aj))%32)-bv)) | bu
s:
	if u == 0 {
		goto al
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ec != bt {
		goto am
	}
	al = u
aj:
	m.StepsLeft = c - 1
	I = Fn163(m, f, al)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		goto an
	}
ao:
	an = base.B2i32(I != 0)
t:
	if an == 0 {
		goto ap
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = eg
	goto Z
am:
	m.StepsLeft = c - 1
	K = Fn163(m, f, u)
	a = m.M
	c = m.StepsLeft
	if K != 0 {
		goto aq
	}
ar:
	an = base.B2i32(K != 0)
	goto t
ak:
	u = 1
	goto s
al:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak&1 != 0 {
		goto as
	}
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+74)) = uint8(eb)
at:
	an = 0
	goto t
as:
	m.StepsLeft = c - 1
	Fn6732(m, ak&-2)
	a = m.M
	c = m.StepsLeft
	goto at
an:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = 0
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = J + bw
	if !(uint32(bx) < uint32(bw+ed<<3)) {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = al
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
		goto ao
	}
	gT = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(J+I))) = gT
	J = J + 8
	goto au
aq:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = 0
	am = by
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = L + by
	ee = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(uint32(bz) < uint32(am+ee<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, am)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
		goto ar
	}
	gU = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(L+K))) = gU
	ef = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = L + 8
	am = ef
	goto av
ap:
	c3 = 0
	goto F
C:
	bE = b + 120
	em = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if em != 0 {
		goto aw
	}
	c1 = 0
ax:
	gD = *(*int32)(unsafe.Add(a, uint32(p)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	m.StepsLeft = c - 1
	gF = m.T0[gE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gG
	m.StepsLeft = c - 1
	gH = Fn2481(m, l0, l1, c1, bE, b+200)
	a = m.M
	c = m.StepsLeft
	gI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	c2 = gH
	goto E
u:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(p)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.StepsLeft = c - 1
	gO = m.T0[gN].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	goto D
ay:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = en + 72
	bF = l0 + 12
	ao = l0 + 152
	v = b + 624
	bG = b + 168
	bH = b + 184
	ap = b + 544
	aq = b + 504
	bI = b + 472
	ar = b + 432
	as = b + 408
	bJ = b + 376
	at = b + 336
	N = b + 192 | 4
	eo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = eo
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	c6 = *(*int64)(unsafe.Add(a, uint32(ep+72)))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	eq = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eq
	j = base.I32_wrap_i64(c6)
	if c6&-4294967296 != -523986010112 {
		goto aA
	}
	aw = av
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	bK = 16
	r = j + bK
	ax = 0
	er = m.G0
	i = er - bK
	m.G0 = i
	es = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if es == ax {
		aD = ax
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if bL != 0 {
		goto aC
	}
	O = -2
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	bR = int32(uint32(O) >> (uint(bQ) % 32))
	y = bP + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if bS == 0 {
		s = y
		goto c
	}
	if bS&-2 != O {
		goto k
	}
	if bP != 0 {
		goto aE
	}
	bT = 0
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(y+bT<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == bU {
		s = y
		goto c
	}
	bV = 0
	if base.B2i32(ay == bV)|base.B2i32(bU == bV) != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	eu = Fn1424(m, ay, i)
	a = m.M
	c = m.StepsLeft
	if eu == 0 {
		goto k
	}
	gW = *(*int64)(unsafe.Add(a, uint32(i)))
	ev = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	ew = Fn1423(m, ev, i+8)
	a = m.M
	c = m.StepsLeft
	if ew == 0 {
		goto aG
	}
	gX = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if gW == gX {
		s = y
		goto c
	}
k:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bX = -1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	bY = 32 - ex
	bZ = int32(int64(bX<<(uint(bY)%32)) ^ int64(bX))
	b0 = bZ & (bR + 1)
	b1 = b0 << 2
	az = bW + b1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if b2 == 0 {
		s = az
		goto c
	}
	b3 = 2
	aA = b3
	aB = az
	b4 = b2
	b5 = bW + int32(1)<<(uint(bY)%32)<<(uint(b3)%32) + b1
	b6 = b0
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b4&-2 != O {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == b7 {
		s = aB
		goto c
	}
	b8 = 0
	if base.B2i32(aC == b8)|base.B2i32(b7 == b8) != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	ey = Fn1424(m, aC, i)
	a = m.M
	c = m.StepsLeft
	if ey == 0 {
		goto l
	}
	gY = *(*int64)(unsafe.Add(a, uint32(i)))
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	eA = Fn1423(m, ez, i+8)
	a = m.M
	c = m.StepsLeft
	if eA == 0 {
		goto aI
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if gY == gZ {
		s = aB
		goto c
	}
l:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ca = (aA + b6) & bZ
	P = b9 + ca<<2
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b9 != 0 {
		goto aJ
	}
	cb = 0
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if cc != 0 {
		aA = aA + 1
		aB = P
		b4 = cc
		b5 = P + cb<<2
		b6 = ca
		goto aH
	}
	s = P
c:
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = base.B2i32(1 < uint32(eC))
v:
	m.G0 = i + 16
	if aD == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = cd & -4
	switch cd&3 - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	w = eK
g:
	eU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	m.StepsLeft = c - 1
	eZ = Fn2505(m, j, eY)
	a = m.M
	c = m.StepsLeft
	if eZ == 0 {
		goto aO
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	S = base.B2i32(e0&8 == 0)
m:
	if S == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = *(*int64)(unsafe.Add(a, uint32(ch+104)))
	if base.B2i32(c7&-4294967296 == -523986010112)|base.B2i32(c7&4294967295 == 0) != 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	cj = 0
	if base.B2i32(ci == cj)|base.B2i32(aw == ci) == cj {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	T = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)+792))
	*(*int32)(unsafe.Add(a, uint32(T)+792)) = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = T
	e4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bF
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c8 = *(*int64)(unsafe.Add(a, uint32(e6+104)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 604
	if c8&-4294967296 != -523986010112 {
		goto aQ
	}
	ck = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = -523986010112
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 584
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = e7
	e = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = e
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(bJ))) = e
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = e
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 316
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	e9 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(e9)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 25432296
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e8
	*(*int64)(unsafe.Add(a, uint32(bI))) = e
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(at))) = e
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(as))) = e
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(ar))) = e
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(aq))) = e
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(ap))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+580)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g
	cl = b + 192
	m.StepsLeft = c - 1
	Fn6591(m, cl)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = g
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 616
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fb
	m.StepsLeft = c - 1
	fc = Fn2459(m, j, l0, cl, v)
	a = m.M
	c = m.StepsLeft
	if fc == g {
		goto aS
	}
	g0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+624)))
	aX = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g0 | aX
	ff = *(*int32)(unsafe.Add(a, uint32(b)+616))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+612)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g1 | aX
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = o
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -523986010112
	cm = b + 160
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 672
	if c9 == 0 {
		goto aT
	}
	da = c9 | aX
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cm
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 636
	db = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = a1
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+624)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = b + 664
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g2
	z = b + 616
	fj = *(*int32)(unsafe.Add(a, uint32(z)))
	g3 = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(fj-16))) = g3
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(fk-8))) = aY
	if aY&-4294967296 != -498216206336 {
		goto n
	}
	aI = base.I32_wrap_i64(aY)
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+6)))
	if fo&2 == 0 {
		goto n
	}
	dc = *(*int64)(unsafe.Add(a, uint32(bH)))
	if dc&-4294967296 != -498216206336 {
		goto e
	}
	aJ = base.I32_wrap_i64(dc)
	fp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	co = *(*int32)(unsafe.Add(a, uint32(fq)))
	if base.B2i32(co != 25515568)&base.B2i32(co != 25515592) != 0 {
		goto e
	}
	dd = *(*int64)(unsafe.Add(a, uint32(aJ+16)))
	if dd&96 != 0 {
		goto e
	}
	cp = base.I32_wrap_i64(dd)
	if cp&128|base.B2i32(cp&7 == 6) != 0 {
		goto e
	}
	de = int64(*(*uint32)(unsafe.Add(a, uint32(aJ+32))))
	if de == 0 {
		goto e
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(de))+8)))
	if fr&14 == 0 {
		goto n
	}
e:
	fs = *(*int32)(unsafe.Add(a, uint32(z)))
	ft = *(*int32)(unsafe.Add(a, uint32(aI+56)))
	cq = *(*int32)(unsafe.Add(a, uint32(ft)+840))
	if cq != 0 {
		goto aV
	}
	cr = aI
aW:
	*(*int64)(unsafe.Add(a, uint32(fs-8))) = base.I64_extend_i32_u(cr) | -498216206336
n:
	m.StepsLeft = c - 1
	cs = Fn5155(m, l0, z, 0, cn)
	a = m.M
	c = m.StepsLeft
	if cs != 0 {
		goto aX
	}
aY:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+636))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b)+672))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+676))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	switch fz - 1 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c1 = gC
	goto ax
aA:
	aw = j
	goto aB
d:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz
	c0 = au + 8
	gA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c0 != gA+gB<<3 {
		au = c0
		goto az
	}
	goto a1
aI:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = c - 1
	et = Fn1424(m, bL, i+8)
	a = m.M
	c = m.StepsLeft
	if et == 0 {
		aD = ax
		goto v
	}
	bM = -2
	gV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bN = base.I32_wrap_i64(gV) * -1640531527
	if uint32(bN) <= 1 {
		goto a2
	}
	bO = bN & bM
a3:
	O = bO
	goto aD
a2:
	bO = bM
	goto a3
aE:
	bT = int32(1) << (uint(32-bQ) % 32)
	goto aF
aJ:
	cb = int32(1) << (uint(32-eB) % 32)
	goto aK
aM:
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	w = eT
	goto g
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	cf = aE & 3
	if 2 <= uint32(cf) {
		goto a4
	}
	aG = aE & -4
	eO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if eO&1 != 0 {
		goto a5
	}
	R = aG
a6:
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if eQ&1 != 0 {
		goto a7
	}
	cg = R
a8:
	eS = *(*int32)(unsafe.Add(a, uint32(cg+32)))
	w = eS
	goto g
aN:
	m.StepsLeft = c - 1
	ce = Fn7117(m, Q)
	a = m.M
	c = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+136))
	if eD != 0 {
		m.StepsLeft = c - 1
		eE = Fn7170(m, ce)
		a = m.M
		c = m.StepsLeft
		eF = *(*int32)(unsafe.Add(a, uint32(eE)))
		eG = *(*int32)(unsafe.Add(a, uint32(eF)))
		eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
		eI = *(*int32)(unsafe.Add(a, uint32(eH)+72))
		m.StepsLeft = c - 1
		eJ = Fn2505(m, j, eI)
		a = m.M
		c = m.StepsLeft
		S = eJ
		goto m
	}
	S = 0
	goto m
a9:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	if cf == 3 {
		goto a9
	}
	aF = aE & -4
	eL = 0
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	if eM&1 == eL {
		w = aF
		goto g
	}
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	w = eN & -8
	goto g
a5:
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	R = eP & -8
	goto a6
a7:
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	cg = eR & -8
	goto a8
aO:
	S = 0
	goto m
aP:
	m.StepsLeft = c - 1
	Fn1990(m, b+152)
	a = m.M
	c = m.StepsLeft
	goto d
aQ:
	ck = base.I32_wrap_i64(c8)
	goto aR
w:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 25432296
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+580)))
	if 3 <= uint32(gp) {
		goto ay
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(b)+584))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+588))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+608))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	if cX != 0 {
		Z = 1
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(cY < 2)|base.B2i32(cY == 3) != 0 {
		Z = 0
		goto x
	}
	m.StepsLeft = c - 1
	Fn2480(m, l0)
	a = m.M
	c = m.StepsLeft
	Z = 1
x:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aH
	if aH != 0 {
		goto ba
	}
	cZ = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cZ
	if aW != 0 {
		goto bc
	}
	m.StepsLeft = c - 1
	Fn1990(m, b+152)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto u
	}
	goto d
aS:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+616))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	cX = 0
	goto w
aT:
	da = -532575944704
	goto aU
aV:
	cr = cq
	goto aW
aX:
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	g4 = *(*int64)(unsafe.Add(a, uint32(fu-16)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = g4
	goto aY
h:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = -523986010112
	fO = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 616
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fO
	if cs != 0 {
		goto bd
	}
	cP = aR
	aS = aR
be:
	cQ = b + 128
	f3 = m.G0
	d = f3 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	aT = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aT
	g5 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g5
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cR = d + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cR
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f4
	aU = d + 32
	if cP != 0 {
		goto bf
	}
	cS = cR
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	cT = d + 16
	m.StepsLeft = c - 1
	f7 = Fn2500(m, j, l0, cT)
	a = m.M
	c = m.StepsLeft
	if f7 == 0 {
		goto o
	}
	cU = d + 44
	m.StepsLeft = c - 1
	f8 = Fn2478(m, l0, cT, cU, aU)
	a = m.M
	c = m.StepsLeft
	if f8 == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	f9 = Fn2499(m, j, l0, B, cK, cU, aU)
	a = m.M
	c = m.StepsLeft
	if f9 == 0 {
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aV = gc
bh:
	cV = 1
	if aV == 0 {
		Y = cV
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if gd != 0 {
		goto bi
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(bE))) = g6
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aV
	Y = cV
p:
	gg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	m.G0 = d + 48
	gi = *(*int32)(unsafe.Add(a, uint32(b)+616))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	cX = Y
	goto w
bj:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+532))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+528))
	ct = fG - fH
	q = 0
	U = *(*int32)(unsafe.Add(a, uint32(fF)+48))
	if U == q {
		n = q
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if fI == 0 {
		n = q
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cu = -2
	cv = aK * -480352335
	if uint32(cv) <= 1 {
		goto bk
	}
	V = cv & cu
bl:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	aL = int32(uint32(V) >> (uint(cw) % 32))
	aM = *(*int32)(unsafe.Add(a, uint32(A+aL<<2)))
	if aM == 0 {
		n = q
		goto a
	}
	cx = 32 - cw
	if A != 0 {
		goto bm
	}
	cy = 0
bn:
	cz = A + cy<<2
	if V == aM&-2 {
		goto bo
	}
bp:
	cB = -1
	cC = int32(int64(cB<<(uint(cx)%32)) ^ int64(cB))
	cD = cC & (aL + 1)
	cE = *(*int32)(unsafe.Add(a, uint32(A+cD<<2)))
	if cE == 0 {
		n = q
		goto a
	}
	aN = 2
	aO = cE
	aP = cD
bq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if V == aO&-2 {
		goto br
	}
bs:
	cG = (aN + aP) & cC
	cH = *(*int32)(unsafe.Add(a, uint32(A+cG<<2)))
	if cH != 0 {
		aN = aN + 1
		aO = cH
		aP = cG
		goto bq
	}
	n = q
a:
	if n != 0 {
		goto bt
	}
	cJ = 0
bu:
	B = cJ
	goto h
aZ:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	B = fE
	goto h
a0:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if fA != 1 {
		fD = *(*int32)(unsafe.Add(a, uint32(b)+272))
		B = fD - 32 | 3
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fB != 1 {
		goto bj
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	B = fC - 48 | 1
	goto h
bk:
	V = cu
	goto bl
bm:
	cy = int32(1) << (uint(cx) % 32)
	goto bn
y:
	if uint32(cI) < 2 {
		n = q
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if uint32(fL) <= uint32(ct) {
		n = q
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+ct<<2)))
	n = fN
	goto a
bo:
	cA = cz + aL*20
	fJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fJ == aK {
		cI = aM
		aQ = cA
		goto y
	}
	goto bp
br:
	cF = cz + aP*20
	fK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fK == aK {
		cI = aO
		aQ = cF
		goto y
	}
	goto bs
bt:
	cJ = n | 2
	goto bu
bd:
	W = b + 672
	fP = m.G0
	h = fP - 16
	m.G0 = h
	df = *(*int64)(unsafe.Add(a, uint32(bG)))
	aZ = df & -4294967296
	if aZ != -532575944704 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = -523986010112
	X = 1
q:
	m.G0 = h + 16
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	cP = X
	aS = f2
	goto be
bw:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	if aZ == -498216206336 {
		goto bx
	}
by:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 488, 0)
	a = m.M
	c = m.StepsLeft
z:
	X = 0
	goto q
bv:
	if aZ != -523986010112 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = -523986010112
	X = 1
	goto q
bz:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	goto z
bx:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(df)
	cL = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + cL
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fQ
	cM = h + 8
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[32])))
	cN = h + cL
	m.StepsLeft = c - 1
	fT = Fn2498(m, l0, cM, fS+1584, 3, W, v, cN)
	a = m.M
	c = m.StepsLeft
	if fT == 0 {
		goto bz
	}
	cO = 1
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[32])))
	m.StepsLeft = c - 1
	fW = Fn2498(m, l0, cM, fV+1780, cO, W, v, cN)
	a = m.M
	c = m.StepsLeft
	fX = *(*int32)(unsafe.Add(a, uint32(h)))
	fY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	if fW == 0 {
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fZ == 1 {
		X = cO
		goto q
	}
	goto by
o:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	Y = 0
	goto p
bf:
	m.StepsLeft = c - 1
	f5 = Fn2499(m, j, l0, B, cK, d+44, aU)
	a = m.M
	c = m.StepsLeft
	if f5 != 0 {
		aV = aS
		goto bh
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	cS = f6
	goto bg
bi:
	cW = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 489, cW)
	a = m.M
	c = m.StepsLeft
	Y = cW
	goto p
ba:
	gw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cZ = gw
	goto bb
bc:
	gx = *(*int32)(unsafe.Add(a, uint32(aW)+792))
	*(*int32)(unsafe.Add(a, uint32(aW)+792)) = gx - 1
	m.StepsLeft = c - 1
	Fn1990(m, b+152)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		goto d
	}
	goto u
G:
	m.StepsLeft = c - 1
	Fn1062(m, c4)
	a = m.M
	c = m.StepsLeft
	goto H
}
func Fn2494(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cW, b, cX, aM, aN, cY, cZ, c0, c1, aO, aP, f, c2, A, aQ, c3 int32
	var j, B, c4, aR, c5, c6, c7, c8, c9, aS, da, aT, aU, aV, db, dc int32
	var aW, dd, aX, aY, R, S, de, k, df, aZ, T, a0, a1, a2, U, dg int32
	var dh, a3, di, dj, a4, dk, dl, dm, dn, a5, V, do, dp, dq, a6, a7 int32
	var a8, a9, ba, bb, dr, bc, ds, W, X, bd, be, t, Y, dt, du, Z int32
	var C, bf, dv, D, bg, E, bh, F, aa, bi, dw, dx, ab, dy, bj, dz int32
	var dA, bk, bl, n, dB, bm, dC, dD, o, bn, dE, dF, v, bo, ac, u int32
	var bp, bq, ad, ae, br, af, ag, bs, ah, G, dG, ai, dH, aj, dI, q int32
	var ak, bt, r, al, dJ, i, dK, bu, dL, bv, bw, bx, H, by, bz, bA int32
	var w, bB, bC, am, bD, bE, dM, dN, dO, bF, bG, dP, bH, bI, bJ, bK int32
	var an, bL, bM, ao, ap, bN, bO, bP, aq, bQ, bR, dQ, dR, dS, bS, bT int32
	var I, dT, bU, bV, s, dU, ar, as, bW, bX, bY, at, dV, dW, J, dX int32
	var dY, dZ, d0, bZ, d1, h, d2, d3, b0, d4, d5, d6, b1, d7, d8, d9 int32
	var ea, eb, ec, ed, b2, ee, b3, x, ef, eg, au, eh, ei, ej, ek, av int32
	var el, em, b4, b5, en, eo, ep, b6, b7, b8, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, aw, eC, eD, b9, p, K, eE, y, ca, cb int32
	var L, cc, ax, ay, cd, ce, cf, cg, eF, ch, ci, cj, ck, az, aA, aB int32
	var cl, eG, cm, cn, co, aC, eH, eI, eJ, l, cp, z, cq, aD, eK, N int32
	var eL, g, eM, cr, cs, eN, eO, ct, eP, cu, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, O, eY, cv, aE, cw, eZ, d, aF, e0, cx, aG, e1, e2, cy int32
	var cz, e3, cA, e4, e5, e6, e7, e8, aH, cB, e9, cC, fa, fb, P, fc int32
	var fd, fe, ff, fg, fh, fi, fj, cD, fk, fl, fm, fn, fo, fp, fq, cE int32
	var Q, aI, fr, cF, fs, ft, fu, cG, fv, fw, fx, cH, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, cI, fK, fL, cJ, fM, fN, cK int32
	var cL, fO, fP, cM, fQ, fR, fS, fT, fU, cN, cO, e, fV, aJ, fW, cP int64
	var cQ, cR, fX, fY, aK, cS, cT, cU, fZ, cV, aL, f0, f1 int64
	_, _, _, _ = do, d5, fA, fJ
	cW = m.G0
	b = cW - 688
	m.G0 = b
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | 1
	aM = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	aN = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aO = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+824))
	if aP != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	n = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	dC = *(*int32)(unsafe.Add(a, uint32(bm)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+32))
	m.StepsLeft = c - 1
	o = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, bm, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	if o != 0 {
		goto z
	}
A:
	cI = 0
B:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	cJ = cI
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8637672
	fM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	cK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aM != cK {
		goto D
	}
E:
	m.G0 = b + 688
	m.StepsLeft = c
	return cJ
x:
	f = b + 16
	c2 = *(*int32)(unsafe.Add(a, uint32(aO)+820))
	A = c2
	aQ = aP << 3
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if j == 0 {
		goto b
	}
	B = j & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if c4 != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)+32))
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	if c5 != 0 {
		goto G
	}
	aS = B - -64
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS+int32(uint32(j)>>6)&16380-256)))))
	aT = int32(uint32(j) >> 3)
	if int32(uint32(da)>>(uint(aT)%32))&1 != 0 {
		goto b
	}
	aU = 1
	aV = aT&131071 + aU
	db = 0
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS+int32(uint32(aV)>>3)&32764-256)))))
	if int32(uint32(dc)>>(uint(aV)%32))&aU == db {
		goto b
	}
	aW = 7
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(dd<<2)+uint32(_consts[25])))
	if uint32(aW) <= uint32(aX) {
		goto H
	}
	aY = aX
I:
	R = j | aY
	S = 0
	de = m.G0
	k = de - 16
	m.G0 = k
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(S)
	df = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(df+172)))
	if aZ != 0 {
		goto J
	}
	a2 = S
K:
	U = R & -1048576
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if dg == 0 {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R&-8-8)))
	a3 = dh & -4
M:
	di = *(*int32)(unsafe.Add(a, uint32(a3)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if dj != 1 {
		goto N
	}
	a5 = a2
O:
	if a5 == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if V == 0 {
		goto m
	}
	do = 8
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	dq = dp - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+8)), uint32(dq))
m:
	m.G0 = k + 16
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a7 != a8 {
		goto P
	}
	a9 = 0
Q:
	if a9 != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	cL = *(*int64)(unsafe.Add(a, uint32(ba+80)))
	if base.B2i32(cL&-4294967296 == -523986010112)|base.B2i32(cL&4294967295 == 0) != 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb == dr {
		goto R
	}
	bj = bb
S:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(dz+bj<<3))) = base.I64_extend_i32_u(ba) | -498216206336
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA + 1
n:
	bk = 8
	bl = aQ - bk
	if bl != 0 {
		A = A + bk
		aQ = bl
		goto F
	}
	goto y
G:
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(c6)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8<<2)+uint32(_consts[25])))
	m.StepsLeft = c - 1
	Fn3508(m, c7, j, c9)
	a = m.M
	c = m.StepsLeft
	goto b
H:
	aY = aW
	goto I
J:
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	if T != 0 {
		goto T
	}
U:
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(a1)
	a2 = a1
	goto K
T:
	a0 = 0
	m.StepsLeft = c - 1
	Fn1154(m, T, 8495374, a0, k+8, 31, a0)
	a = m.M
	c = m.StepsLeft
	goto U
V:
	a6 = 0
	m.StepsLeft = c - 1
	Fn10874(m, a6, a6)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a3 = U + 32
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(a4)+3444))
	if dk == 0 {
		goto V
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a4)+3440))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.StepsLeft = c - 1
	Fn3524(m, dm, R)
	a = m.M
	c = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	a5 = dn
	goto O
P:
	a9 = a7
	goto Q
R:
	bc = b + 40
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ds == bc {
		Z = 16
		goto W
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W == 0 {
		goto X
	}
	if 134217727 < uint32(W) {
		t = 0
		goto o
	}
	X = 1
	bd = W << (uint(X) % 32)
	be = bd << 3
	t = base.B2i32(7 < uint32(X<<(uint(0-base.I32_clz(be-X))%32)-be)) | bd
o:
	if t == 0 {
		goto Y
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if du != bc {
		goto Z
	}
	Z = t
W:
	m.StepsLeft = c - 1
	C = Fn163(m, f, Z)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto aa
	}
ab:
	ab = base.B2i32(C != 0)
p:
	if ab == 0 {
		goto ac
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bj = dy
	goto S
Z:
	m.StepsLeft = c - 1
	E = Fn163(m, f, t)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto ad
	}
ae:
	ab = base.B2i32(E != 0)
	goto p
X:
	t = 1
	goto o
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y&1 != 0 {
		goto af
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+74)) = uint8(dt)
ag:
	ab = 0
	goto p
af:
	m.StepsLeft = c - 1
	Fn6732(m, Y&-2)
	a = m.M
	c = m.StepsLeft
	goto ag
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = D + bf
	if !(uint32(bg) < uint32(bf+dv<<3)) {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
		goto ab
	}
	fO = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(D+C))) = fO
	D = D + 8
	goto ah
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = 0
	aa = bh
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bi = F + bh
	dw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(uint32(bi) < uint32(aa+dw<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, aa)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
		goto ae
	}
	fP = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(F+E))) = fP
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = F + 8
	aa = dx
	goto ai
ac:
	cJ = 0
	goto C
z:
	bn = b + 120
	dE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dE != 0 {
		goto aj
	}
	cH = 0
ak:
	fy = *(*int32)(unsafe.Add(a, uint32(o)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	m.StepsLeft = c - 1
	fA = m.T0[fz].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fB
	m.StepsLeft = c - 1
	fC = Fn2481(m, l0, l1, cH, bn, b+216)
	a = m.M
	c = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	cI = fC
	goto B
q:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.StepsLeft = c - 1
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	goto A
al:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = dF + 72
	bo = l0 + 12
	ac = l0 + 152
	u = b + 624
	bp = b + 168
	bq = b + 184
	ad = b + 560
	ae = b + 520
	br = b + 488
	af = b + 448
	ag = b + 424
	bs = b + 392
	ah = b + 352
	G = b + 208 | 4
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ai = dG
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ai)))
	cM = *(*int64)(unsafe.Add(a, uint32(dH+72)))
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dI
	q = base.I32_wrap_i64(cM)
	if cM&-4294967296 != -523986010112 {
		goto an
	}
	ak = aj
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	bt = 16
	r = q + bt
	al = 0
	dJ = m.G0
	i = dJ - bt
	m.G0 = i
	dK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if dK == al {
		ar = al
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu != 0 {
		goto ap
	}
	H = -2
aq:
	by = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	bA = int32(uint32(H) >> (uint(bz) % 32))
	w = by + bA<<2
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if bB == 0 {
		s = w
		goto c
	}
	if bB&-2 != H {
		goto g
	}
	if by != 0 {
		goto ar
	}
	bC = 0
as:
	am = *(*int32)(unsafe.Add(a, uint32(w+bC<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == bD {
		s = w
		goto c
	}
	bE = 0
	if base.B2i32(am == bE)|base.B2i32(bD == bE) != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	dM = Fn1424(m, am, i)
	a = m.M
	c = m.StepsLeft
	if dM == 0 {
		goto g
	}
	fR = *(*int64)(unsafe.Add(a, uint32(i)))
	dN = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = c - 1
	dO = Fn1423(m, dN, i+8)
	a = m.M
	c = m.StepsLeft
	if dO == 0 {
		goto at
	}
	fS = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if fR == fS {
		s = w
		goto c
	}
g:
	bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bG = -1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	bH = 32 - dP
	bI = int32(int64(bG<<(uint(bH)%32)) ^ int64(bG))
	bJ = bI & (bA + 1)
	bK = bJ << 2
	an = bF + bK
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if bL == 0 {
		s = an
		goto c
	}
	bM = 2
	ao = bM
	ap = an
	bN = bL
	bO = bF + int32(1)<<(uint(bH)%32)<<(uint(bM)%32) + bK
	bP = bJ
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bN&-2 != H {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aq == bQ {
		s = ap
		goto c
	}
	bR = 0
	if base.B2i32(aq == bR)|base.B2i32(bQ == bR) != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	dQ = Fn1424(m, aq, i)
	a = m.M
	c = m.StepsLeft
	if dQ == 0 {
		goto h
	}
	fT = *(*int64)(unsafe.Add(a, uint32(i)))
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = c - 1
	dS = Fn1423(m, dR, i+8)
	a = m.M
	c = m.StepsLeft
	if dS == 0 {
		goto av
	}
	fU = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if fT == fU {
		s = ap
		goto c
	}
h:
	bS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bT = (ao + bP) & bI
	I = bS + bT<<2
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bS != 0 {
		goto aw
	}
	bU = 0
ax:
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if bV != 0 {
		ao = ao + 1
		ap = I
		bN = bV
		bO = I + bU<<2
		bP = bT
		goto au
	}
	s = I
c:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = base.B2i32(1 < uint32(dU))
r:
	m.G0 = i + 16
	if ar == 0 {
		goto d
	}
	as = q + 12
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	cN = *(*int64)(unsafe.Add(a, uint32(bW+80)))
	if base.B2i32(cN&-4294967296 == -523986010112)|base.B2i32(cN&4294967295 == 0) != 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	bY = 0
	if base.B2i32(bX == bY)|base.B2i32(ak == bX) == bY {
		goto ay
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dV = *(*int32)(unsafe.Add(a, uint32(bW)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	J = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+792))
	*(*int32)(unsafe.Add(a, uint32(J)+792)) = dX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
	dY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bo
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = d0
	cO = *(*int64)(unsafe.Add(a, uint32(dZ+80)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 604
	if cO&-4294967296 != -523986010112 {
		goto az
	}
	bZ = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bZ
	e = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = e
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(bs))) = e
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = e
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = h
	d2 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+340)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 25432296
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d1
	*(*int64)(unsafe.Add(a, uint32(br))) = e
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(ah))) = e
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(ag))) = e
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(af))) = e
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(ae))) = e
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(ad))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+596)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h
	m.StepsLeft = c - 1
	Fn6591(m, b+208)
	a = m.M
	c = m.StepsLeft
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if base.B2i32(b0 == 0)|base.B2i32(b0 != 2) != 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if d4 != 2 {
		goto s
	}
	m.StepsLeft = c - 1
	d5 = Fn6593(m, b+208)
	a = m.M
	c = m.StepsLeft
	goto aB
aC:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cH = fx
	goto ak
an:
	ak = q
	goto ao
d:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	cG = ai + 8
	fv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cG != fv+fw<<3 {
		ai = cG
		goto am
	}
	goto aC
av:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = c - 1
	dL = Fn1424(m, bu, i+8)
	a = m.M
	c = m.StepsLeft
	if dL == 0 {
		ar = al
		goto r
	}
	bv = -2
	fQ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bw = base.I32_wrap_i64(fQ) * -1640531527
	if uint32(bw) <= 1 {
		goto aD
	}
	bx = bw & bv
aE:
	H = bx
	goto aq
aD:
	bx = bv
	goto aE
ar:
	bC = int32(1) << (uint(32-bz) % 32)
	goto as
aw:
	bU = int32(1) << (uint(32-dT) % 32)
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn1990(m, b+152)
	a = m.M
	c = m.StepsLeft
	goto d
az:
	bZ = base.I32_wrap_i64(cO)
	goto aA
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -523986010112
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bo
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = b1
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 616
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = d7
	m.StepsLeft = c - 1
	d8 = Fn2459(m, q, l0, b+208, u)
	a = m.M
	c = m.StepsLeft
	if d8 == b1 {
		goto aG
	}
	fV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+624)))
	aJ = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fV | aJ
	eb = *(*int32)(unsafe.Add(a, uint32(b)+616))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+612)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fW | aJ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -523986010112
	b2 = b + 160
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 672
	if cP == 0 {
		goto aH
	}
	cQ = cP | aJ
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = b2
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 636
	cR = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = aN
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+624)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = b + 664
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 1
	fX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fX
	x = b + 616
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	fY = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(ef-16))) = fY
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(eg-8))) = aK
	if aK&-4294967296 != -498216206336 {
		goto i
	}
	au = base.I32_wrap_i64(aK)
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+6)))
	if ek&2 == 0 {
		goto i
	}
	cS = *(*int64)(unsafe.Add(a, uint32(bq)))
	if cS&-4294967296 != -498216206336 {
		goto e
	}
	av = base.I32_wrap_i64(cS)
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	b4 = *(*int32)(unsafe.Add(a, uint32(em)))
	if base.B2i32(b4 != 25515568)&base.B2i32(b4 != 25515592) != 0 {
		goto e
	}
	cT = *(*int64)(unsafe.Add(a, uint32(av+16)))
	if cT&96 != 0 {
		goto e
	}
	b5 = base.I32_wrap_i64(cT)
	if b5&128|base.B2i32(b5&7 == 6) != 0 {
		goto e
	}
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(av+32))))
	if cU == 0 {
		goto e
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cU))+8)))
	if en&14 == 0 {
		goto i
	}
e:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	ep = *(*int32)(unsafe.Add(a, uint32(au+56)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ep)+840))
	if b6 != 0 {
		goto aJ
	}
	b7 = au
aK:
	*(*int64)(unsafe.Add(a, uint32(eo-8))) = base.I64_extend_i32_u(b7) | -498216206336
i:
	m.StepsLeft = c - 1
	b8 = Fn5155(m, l0, x, 0, b3)
	a = m.M
	c = m.StepsLeft
	if b8 != 0 {
		goto aL
	}
aM:
	er = *(*int32)(unsafe.Add(a, uint32(b)+636))
	es = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	et = *(*int32)(unsafe.Add(a, uint32(b)+672))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+676))
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(b)+220))
	switch ev - 1 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto aF
t:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 25432296
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+596)))
	if 3 <= uint32(fm) {
		goto al
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+336))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(b)+604))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+608))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	if cD != 0 {
		Q = 1
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(cE < 2)|base.B2i32(cE == 3) != 0 {
		Q = 0
		goto u
	}
	m.StepsLeft = c - 1
	Fn2480(m, l0)
	a = m.M
	c = m.StepsLeft
	Q = 1
u:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = at
	if at != 0 {
		goto aP
	}
	cF = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cF
	if aI != 0 {
		goto aR
	}
	m.StepsLeft = c - 1
	Fn1990(m, b+152)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto q
	}
	goto d
aG:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	cD = 0
	goto t
aH:
	cQ = -532575944704
	goto aI
aJ:
	b7 = b6
	goto aK
aL:
	eq = *(*int32)(unsafe.Add(a, uint32(x)))
	fZ = *(*int64)(unsafe.Add(a, uint32(eq-16)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = fZ
	goto aM
f:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = -523986010112
	eK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 616
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = eK
	if b8 != 0 {
		goto aS
	}
	cv = aD
	aE = aD
aT:
	cw = b + 128
	eZ = m.G0
	d = eZ - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aE
	aF = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	f0 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f0
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cx = d + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e0
	aG = d + 32
	if cv != 0 {
		goto aU
	}
	cy = cx
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	cz = d + 16
	m.StepsLeft = c - 1
	e3 = Fn2500(m, q, l0, cz)
	a = m.M
	c = m.StepsLeft
	if e3 == 0 {
		goto j
	}
	cA = d + 44
	m.StepsLeft = c - 1
	e4 = Fn2478(m, l0, cz, cA, aG)
	a = m.M
	c = m.StepsLeft
	if e4 == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	e5 = Fn2499(m, q, l0, z, cq, cA, aG)
	a = m.M
	c = m.StepsLeft
	if e5 == 0 {
		goto j
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aH = e8
aW:
	cB = 1
	if aH == 0 {
		P = cB
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if e9 != 0 {
		goto aX
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(bn))) = f1
	*(*int32)(unsafe.Add(a, uint32(cw))) = aH
	P = cB
k:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	m.G0 = d + 48
	fe = *(*int32)(unsafe.Add(a, uint32(b)+616))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	cD = P
	goto t
aY:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+548))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+544))
	b9 = eC - eD
	p = 0
	K = *(*int32)(unsafe.Add(a, uint32(eB)+48))
	if K == p {
		l = p
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if eE == 0 {
		l = p
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ca = -2
	cb = aw * -480352335
	if uint32(cb) <= 1 {
		goto aZ
	}
	L = cb & ca
a0:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	ax = int32(uint32(L) >> (uint(cc) % 32))
	ay = *(*int32)(unsafe.Add(a, uint32(y+ax<<2)))
	if ay == 0 {
		l = p
		goto a
	}
	cd = 32 - cc
	if y != 0 {
		goto a1
	}
	ce = 0
a2:
	cf = y + ce<<2
	if L == ay&-2 {
		goto a3
	}
a4:
	ch = -1
	ci = int32(int64(ch<<(uint(cd)%32)) ^ int64(ch))
	cj = ci & (ax + 1)
	ck = *(*int32)(unsafe.Add(a, uint32(y+cj<<2)))
	if ck == 0 {
		l = p
		goto a
	}
	az = 2
	aA = ck
	aB = cj
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if L == aA&-2 {
		goto a6
	}
a7:
	cm = (az + aB) & ci
	cn = *(*int32)(unsafe.Add(a, uint32(y+cm<<2)))
	if cn != 0 {
		az = az + 1
		aA = cn
		aB = cm
		goto a5
	}
	l = p
a:
	if l != 0 {
		goto a8
	}
	cp = 0
a9:
	z = cp
	goto f
aN:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	z = eA
	goto f
aO:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ew != 1 {
		ez = *(*int32)(unsafe.Add(a, uint32(b)+288))
		z = ez - 32 | 3
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ex != 1 {
		goto aY
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+252))
	z = ey - 48 | 1
	goto f
aZ:
	L = ca
	goto a0
a1:
	ce = int32(1) << (uint(cd) % 32)
	goto a2
v:
	if uint32(co) < 2 {
		l = p
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if uint32(eH) <= uint32(b9) {
		l = p
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+b9<<2)))
	l = eJ
	goto a
a3:
	cg = cf + ax*20
	eF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eF == aw {
		co = ay
		aC = cg
		goto v
	}
	goto a4
a6:
	cl = cf + aB*20
	eG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eG == aw {
		co = aA
		aC = cl
		goto v
	}
	goto a7
a8:
	cp = l | 2
	goto a9
aS:
	N = b + 672
	eL = m.G0
	g = eL - 16
	m.G0 = g
	cV = *(*int64)(unsafe.Add(a, uint32(bp)))
	aL = cV & -4294967296
	if aL != -532575944704 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = -523986010112
	O = 1
l:
	m.G0 = g + 16
	eY = *(*int32)(unsafe.Add(a, uint32(b)+672))
	cv = O
	aE = eY
	goto aT
bb:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	if aL == -498216206336 {
		goto bc
	}
bd:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 488, 0)
	a = m.M
	c = m.StepsLeft
w:
	O = 0
	goto l
ba:
	if aL != -523986010112 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = -523986010112
	O = 1
	goto l
be:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	goto w
bc:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(cV)
	cr = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + cr
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eM
	cs = g + 8
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[32])))
	ct = g + cr
	m.StepsLeft = c - 1
	eP = Fn2498(m, l0, cs, eO+1584, 3, N, u, ct)
	a = m.M
	c = m.StepsLeft
	if eP == 0 {
		goto be
	}
	cu = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[32])))
	m.StepsLeft = c - 1
	eS = Fn2498(m, l0, cs, eR+1780, cu, N, u, ct)
	a = m.M
	c = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	if eS == 0 {
		goto w
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eV == 1 {
		O = cu
		goto l
	}
	goto bd
j:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	P = 0
	goto k
aU:
	m.StepsLeft = c - 1
	e1 = Fn2499(m, q, l0, z, cq, d+44, aG)
	a = m.M
	c = m.StepsLeft
	if e1 != 0 {
		aH = aE
		goto aW
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	cy = e2
	goto aV
aX:
	cC = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 489, cC)
	a = m.M
	c = m.StepsLeft
	P = cC
	goto k
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cF = fr
	goto aQ
aR:
	fs = *(*int32)(unsafe.Add(a, uint32(aI)+792))
	*(*int32)(unsafe.Add(a, uint32(aI)+792)) = fs - 1
	m.StepsLeft = c - 1
	Fn1990(m, b+152)
	a = m.M
	c = m.StepsLeft
	if Q != 0 {
		goto d
	}
	goto q
D:
	m.StepsLeft = c - 1
	Fn1062(m, cK)
	a = m.M
	c = m.StepsLeft
	goto E
}
func Fn2973(m *base.Module, l0 int32, l1 int32) int32 {
	var Y uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cX, f, D, n, a6, r, a7, s, cY, h, cZ, c0, a8, c1, c2 int32
	var a9, c3, c4, E, j, c5, c6, e, i, F, ba, bb, bc, c7, c8, bd int32
	var be, bf, Z, bg, bh, c9, bi, da, bj, bk, bl, bm, aa, bn, bo, bp int32
	var ab, bq, br, bs, db, dc, bt, bu, ac, bv, bw, bx, by, dd, bz, G int32
	var x, bA, bB, de, ad, ae, H, bC, bD, df, dg, bE, bF, bG, bH, bI int32
	var A, g, bJ, bK, bL, y, bM, af, bN, bO, bP, I, bQ, bR, ag, bS int32
	var dh, bT, ah, ai, aj, bU, bV, bW, ak, bX, al, di, bY, bZ, am, b0 int32
	var b1, an, ao, b2, dj, B, ap, aq, b3, J, b4, b5, ar, b6, dk, b7 int32
	var b8, as, at, au, b9, ca, cb, av, cc, aw, ax, cd, dl, dm, ce, cf int32
	var dn, K, ay, do, dp, cg, az, dq, t, dr, k, aA, ds, ch, dt, ci int32
	var du, cj, aB, dv, aC, L, ck, dw, cl, cm, N, dx, cn, co, cp, cq int32
	var aD, aE, aF, aG, aH, dy, aI, O, dz, aJ, aK, dA, aL, dB, aM, dC int32
	var cr, dD, dE, dF, dG, dH, dI, aN, aO, P, cs, dJ, ct, cu, Q, dK int32
	var cv, cw, cx, cy, aP, aQ, aR, aS, aT, dL, aU, R, dM, aV, aW, cz int32
	var aX, dN, dO, cA, dP, aY, z, dQ, dR, o, c, dS, dT, dU, dV, dW int32
	var dX, dY, S, dZ, d0, d1, d2, cB, d3, aZ, d4, d5, d6, d7, cC, d8 int32
	var a0, u, d9, ea, p, eb, d, ec, ed, ee, ef, eg, eh, ei, T, ej int32
	var cD, ek, el, cE, em, cF, en, eo, ep, eq, er, cG, es, cH, et, eu int32
	var ev, U, V, ew, l, ex, ey, ez, cI, a1, eA, cJ, eB, cK, cL, eC int32
	var eD, cM, eE, eF, cN, eG, eH, eI, eJ, a2, eK, eL, cO, eM, cP, eN int32
	var eO, cQ, eP, eQ, cR, eR, eS, eT, eU, a3, eV, eW, cS, eX int32
	var cT, eY, eZ, e0, a4, a5, e1, e2, W, X, e3, C, cU, v, cV, cW int64
	var w int64
	_, _, _, _, _, _, _, _, _, _, _, _ = c3, dz, dD, dF, dG, dH, dI, dM, eK, eM, eV, eX
	q = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	f = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+2672)) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = D + 20
	m.StepsLeft = b - 1
	a6 = Fn1044(m, n)
	a = m.M
	b = m.StepsLeft
	if a6 == q {
		goto w
	}
	cJ = a6
x:
	eB = m.G1
	cK = 40
	*(*int32)(unsafe.Add(a, uint32(eB+cK))) = cJ
	cL = 8530256
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC+cK)))
	m.StepsLeft = b - 1
	cM = Fn927(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, _consts[34]))
	if eE < 0 {
		goto y
	}
	m.StepsLeft = b - 1
	eF = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cN = eF
z:
	eG = *(*int32)(unsafe.Add(a, _consts[35]))
	eH = *(*int32)(unsafe.Add(a, _consts[36]))
	eI = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if eI == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	eJ = Fn1018(m, cL)
	a = m.M
	b = m.StepsLeft
	a2 = 25925896
	m.StepsLeft = b - 1
	eK = Fn985(m, cL, eJ, 1, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a2)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	eL = Fn1018(m, cM)
	a = m.M
	b = m.StepsLeft
	cO = 25925896
	m.StepsLeft = b - 1
	eM = Fn985(m, cM, eL, 1, cO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = eH
	*(*int32)(unsafe.Add(a, _consts[35])) = eG
	if base.B2i32(cN == 0) == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cP = 8530192
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN+40)))
	m.StepsLeft = b - 1
	cQ = Fn927(m, eO)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, _consts[34]))
	if eP < 0 {
		goto D
	}
	m.StepsLeft = b - 1
	eQ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cR = eQ
E:
	eR = *(*int32)(unsafe.Add(a, _consts[35]))
	eS = *(*int32)(unsafe.Add(a, _consts[36]))
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if eT == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	eU = Fn1018(m, cP)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	eV = Fn985(m, cP, eU, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a3)
	a = m.M
	b = m.StepsLeft
F:
	m.StepsLeft = b - 1
	eW = Fn1018(m, cQ)
	a = m.M
	b = m.StepsLeft
	cS = 25925896
	m.StepsLeft = b - 1
	eX = Fn985(m, cQ, eW, 1, cS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = eS
	*(*int32)(unsafe.Add(a, _consts[35])) = eR
	if base.B2i32(cR == 0) == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eA = m.G1
	*(*int32)(unsafe.Add(a, uint32(eA+40))) = aW
	goto j
w:
	r = D + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = m.G0
	h = cY - 32
	m.G0 = h
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(a7)+104)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	*(*uint8)(unsafe.Add(a, uint32(a7)+105)) = uint8(c0)
	a8 = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if c1 != 0 {
		aN = a8
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if c2 == 1 {
		goto L
	}
	E = h + 28
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c6 = m.G0
	e = c6 - 32
	m.G0 = e
	i = c5 << 1
	if 8193 <= uint32(i) {
		goto M
	}
	aa = i & 16380
	if aa != 0 {
		goto N
	}
	G = q
	x = 0
O:
	if uint32(i) <= uint32(x) {
		A = G
		goto c
	}
	bA = 1
	bB = x + bA
	if x&bA != 0 {
		goto P
	}
	ad = x
	ae = G
Q:
	if bB == i {
		A = ae
		goto c
	}
	H = ad + j
	bC = ad - i
	bD = ae
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bE = 5
	bF = -1640531527
	bG = (df ^ base.I32_rotl((dg^base.I32_rotl(bD, bE))*bF, bE)) * bF
	bH = 2
	bI = bC + bH
	if bI != 0 {
		H = H + bH
		bC = bI
		bD = bG
		goto R
	}
	A = bG
c:
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	bJ = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto S
	}
	cJ = bJ
	goto x
b:
	m.G0 = h + 32
	aO = 0
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = P & 128
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ct = P & 15
	if ct == aO {
		aQ = aO
		aR = aO
		goto d
	}
	cu = m.G1
	Q = cu + 52
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dK != cv&1073741823 {
		aV = 63
		goto e
	}
	if P&3 != 1 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cw == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cw - 1
	aW = 0
T:
	if aW != 0 {
		goto K
	}
	cz = 0
	if aN == cz {
		a1 = cz
		goto l
	}
	aX = l0 + 8
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dN == 1 {
		goto U
	}
V:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2664)))
	if d7 != 0 {
		goto I
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cC)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	*(*int32)(unsafe.Add(a, uint32(l0)+1612)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25396200
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1616)) = ea
	*(*int32)(unsafe.Add(a, uint32(l0)+1628)) = l0 + 416
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1624)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+1620)) = aX
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1600)))
	d = l0 + 1632
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 1608
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cW
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+592)) = ee
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l0 + 1712
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ed
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+696)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+664)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+632)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+600)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(d)+700)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+668)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+636)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+604)) = w
	ef = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = ef
	*(*int64)(unsafe.Add(a, uint32(d)+752)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+744)) = -4294967296
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+740)))
	eh = eg & 224
	*(*uint8)(unsafe.Add(a, uint32(d)+740)) = uint8(eh)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+760)) = uint8(ei)
	base.MemoryFill(m, l0+2393, p, int32(126))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+777)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+766)) = uint8(T)
	ej = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+763)) = uint16(ej)
	*(*uint8)(unsafe.Add(a, uint32(d)+775)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+773)) = uint8(T)
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2520)) = cD
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2524)))
	el = ek & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+2524)) = uint8(el)
	cE = 1
	em = *(*int32)(unsafe.Add(a, uint32(l0)+1612))
	cF = *(*int32)(unsafe.Add(a, uint32(em)+80))
	en = *(*int32)(unsafe.Add(a, uint32(cF)+840))
	*(*int32)(unsafe.Add(a, uint32(cF)+840)) = en + cE
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25396104
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(l0)+2540)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2536)) = l0 + 472
	*(*int32)(unsafe.Add(a, uint32(l0)+2532)) = ep
	*(*int32)(unsafe.Add(a, uint32(l0)+2528)) = u
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25379072
	if eb != 0 {
		goto W
	}
	cG = cD
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+2552)) = cG
	*(*uint8)(unsafe.Add(a, uint32(l0)+2548)) = uint8(base.B2i32(er == 6))
	es = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25379048
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2664)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(l0)+2556)) = 25397468
	*(*int32)(unsafe.Add(a, uint32(l0)+2568)) = l0 + 2580
	*(*int32)(unsafe.Add(a, uint32(l0)+2644)) = l0 + 248
	*(*int32)(unsafe.Add(a, uint32(l0)+2648)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+2656)) = a0 + d8<<(uint(cH)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+2660)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+2564)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+2572)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(l0)+2560)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+2652)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+2520)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+1636))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+52))
	if uint32(ev) < 1073741824 {
		a1 = cE
		goto l
	}
	U = d
Y:
	V = 0
	ew = m.G0
	l = ew - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4294967296
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(U)+760)))
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	Fn6544(m, ez, l+4, V, 312, l)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cI != 0 {
		goto Z
	}
aa:
	m.G0 = l + 32
	a1 = V
l:
	m.StepsLeft = b
	return a1
L:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if 8 <= uint32(a9) {
		goto ab
	}
	m.StepsLeft = b - 1
	c3 = Fn5928(m, r)
	a = m.M
	b = m.StepsLeft
ac:
	c4 = 9
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(c4)
	aN = a8
	goto b
ab:
	if uint32(a9) < 11 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
M:
	F = 0
	ba = q
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = F + j
	bc = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(bb+bc)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 5
	be = -1640531527
	bf = (c7 ^ base.I32_rotl((c8^base.I32_rotl(ba, bd))*be, bd)) * be
	if uint32(F+bc) < 4092 {
		F = F + 8
		ba = bf
		goto ad
	}
	Z = -4
	bg = q
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = Z + (j + i)
	c9 = *(*int32)(unsafe.Add(a, uint32(bh-4088)))
	bi = 4092
	da = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	bj = 5
	bk = -1640531527
	bl = (c9 ^ base.I32_rotl((da^base.I32_rotl(bg, bj))*bk, bj)) * bk
	bm = Z + 8
	if uint32(bm) < uint32(bi) {
		Z = bm
		bg = bl
		goto ae
	}
	A = (bl ^ base.I32_rotl(bf, int32(5))) * -1640531527
	goto c
N:
	bn = int32(uint32(aa-1) >> 2)
	if bn == 0 {
		goto af
	}
	bo = 1
	bp = bn + bo
	ab = 0
	bq = bp & 2147483646
	br = q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = ab + j
	db = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 5
	bu = -1640531527
	ac = (db ^ base.I32_rotl((dc^base.I32_rotl(br, bt))*bu, bt)) * bu
	bv = ab + 8
	bw = bq - 2
	if bw != 0 {
		ab = bv
		bq = bw
		br = ac
		goto ag
	}
	if bp&bo == 0 {
		bz = ac
		goto ah
	}
	bx = bv
	by = ac
ai:
	dd = *(*int32)(unsafe.Add(a, uint32(bx+j)))
	bz = (dd ^ base.I32_rotl(by, int32(5))) * -1640531527
ah:
	G = bz
	x = (aa-1)&-4 + 4
	goto O
af:
	bx = 0
	by = q
	goto ai
P:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(x+j))))
	ad = bB
	ae = (de ^ base.I32_rotl(G, int32(5))) * -1640531527
	goto Q
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aL == 0 {
		goto ak
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aM
	dC = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aM
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if 8 <= uint32(cr) {
		goto al
	}
	m.StepsLeft = b - 1
	dD = Fn5928(m, r)
	a = m.M
	b = m.StepsLeft
am:
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	dE = 7
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	m.StepsLeft = b - 1
	dF = Fn5928(m, h+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dG = Fn5928(m, h+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dH = Fn5928(m, h+8)
	a = m.M
	b = m.StepsLeft
an:
	m.StepsLeft = b - 1
	dI = Fn5928(m, h+28)
	a = m.M
	b = m.StepsLeft
	aN = base.B2i32(aL != 0)
	goto b
ao:
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(dA+40))) = aK
	goto j
ap:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = 0
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	ck = L & 128
	dw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cl = L & 15
	if cl == aC {
		aE = aC
		aF = aC
		goto f
	}
	cm = m.G1
	N = cm + 52
	dx = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dx != cn&1073741823 {
		aJ = 63
		goto g
	}
	if L&3 != 1 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if co == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = co - 1
	aK = 0
ar:
	if aK != 0 {
		goto ao
	}
	m.G0 = e + 32
	goto aj
n:
	aB = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = dv + 1
	goto a
o:
	dq = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	t = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	bK = -2
	bL = A * -1640531527
	if uint32(bL) <= 1 {
		goto at
	}
	y = bL & bK
au:
	bM = g + 24
	af = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if af == 0 {
		goto av
	}
	cT = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = base.I32_wrap_i64(cT) & 255
	bO = int32(uint32(y) >> (uint(bN) % 32))
	bP = 2
	I = af + bO<<(uint(bP)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	bQ = 32 - bN
	bR = I + int32(1)<<(uint(bQ)%32)<<(uint(bP)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bR
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag == 0 {
		goto aw
	}
	if ag&-2 != y {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	dh = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if dh != i {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if j != bT {
		goto ax
	}
ay:
	eZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	C = eZ
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	cd = base.I32_wrap_i64(C)
	if cd == 0 {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>32)))))
	if 1 < uint32(dl) {
		cj = cd
		goto n
	}
q:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dm == 0 {
		goto az
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(dp)
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if cg != 0 {
		az = cg
		goto o
	}
r:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto a
at:
	y = bK
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	goto q
aw:
	eY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	C = eY
	goto p
h:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(di)
	bY = -1
	e0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bZ = I
	am = 1
	b0 = bO
	b1 = q
	an = ag
	ao = af
	a4 = e0
	a5 = cT
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = e + 8
	if b1 != 0 {
		B = ao
		ap = b2
		W = a4
		X = a5
		aq = 1
		goto s
	}
	if an == 1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = an | 1
	e2 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	B = dj
	ap = e + 24
	W = a4
	X = e2
	aq = 0
s:
	b3 = (am + b0) & int32(int64(bY<<(uint(bQ)%32))^int64(bY))
	J = B + b3<<2
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	if B != 0 {
		goto aC
	}
	b4 = 0
aD:
	b5 = J + b4<<2
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b5
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if ar == 0 {
		ax = ap
		goto i
	}
	if ar&-2 != y {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	dk = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if dk != i {
		goto t
	}
	b7 = e + 24
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b8 == j {
		ax = b7
		goto i
	}
	as = 0
	if i == as {
		aw = as
		goto u
	}
	at = b8
	au = j
	b9 = i
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ca == cb {
		goto aF
	}
	aw = ca - cb
u:
	if aw == 0 {
		ax = b7
		goto i
	}
t:
	bZ = J
	am = am + 1
	b0 = b3
	b1 = aq
	an = ar
	ao = B
	a4 = W
	a5 = X
	goto aA
ax:
	ah = 0
	if i == ah {
		al = ah
		goto v
	}
	ai = bT
	aj = j
	bU = i
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bV == bW {
		goto aH
	}
	al = bV - bW
v:
	if al != 0 {
		goto h
	}
	goto ay
aH:
	ak = 1
	bX = bU - ak
	if bX != 0 {
		ai = ai + ak
		aj = aj + ak
		bU = bX
		goto aG
	}
	al = ah
	goto v
aI:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	e3 = *(*int64)(unsafe.Add(a, uint32(ax)))
	C = e3
	goto p
aB:
	e1 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	B = ao
	ap = b2
	W = e1
	X = a5
	aq = 1
	goto s
aC:
	b4 = int32(1) << (uint(32-base.I32_wrap_i64(X)&255) % 32)
	goto aD
i:
	goto aI
aF:
	av = 1
	cc = b9 - av
	if cc != 0 {
		at = at + av
		au = au + av
		b9 = cc
		goto aE
	}
	aw = as
	goto u
az:
	ce = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = ce + 1
	if cf < 0 {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	K = Fn1061(m, cf<<1)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto r
	}
	ay = ce << 1
	if ay != 0 {
		goto aJ
	}
aK:
	do = 0
	*(*uint16)(unsafe.Add(a, uint32(ay+K))) = uint16(do)
	az = K
	goto o
aJ:
	base.MemoryCopy(m, K, dn, ay)
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if k != 0 {
		goto aM
	}
aN:
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cj = du
	goto n
as:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	m.StepsLeft = b - 1
	dr = Fn5931(m, bM, e+8, e+24)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dr != 0 {
		goto aL
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aA
	if k == aA {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ds != 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if ch != 0 {
		goto aO
	}
aP:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
aO:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto aP
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dt != 0 {
		goto ap
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if ci != 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto aN
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto aR
g:
	aK = aJ
	goto ar
f:
	aG = g + 4
aS:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	dy = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aG))), base.Ui32(aH), base.Ui32(aE)))
	if aH != dy {
		goto aS
	}
	aI = 0
	if base.B2i32(cl == aI)|base.B2i32(ck == aI) == aI {
		goto aT
	}
aU:
	O = 0
	if base.B2i32(dw == O)&base.B2i32(O <= aH) != 0 {
		aJ = O
		goto g
	}
	dz = base.AtomicNotify(m, aG, int32(0), int32(1))
	aJ = O
	goto g
m:
	if ck != 0 {
		goto aV
	}
aW:
	cp = cn << 1 & (L << 29) >> 31 & 2147483647
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aD
	if aD == cm+124 {
		aE = cp
		aF = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aD-4))) = cq
	aE = cp
	aF = N
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = g + 16
	goto aW
aT:
	*(*int32)(unsafe.Add(a, uint32(aF)+80)) = 0
	goto aU
ak:
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(dB)
	goto an
al:
	if uint32(cr) < 11 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = aV
	goto T
d:
	aS = D + 24
aX:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	dL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aS))), base.Ui32(aT), base.Ui32(aQ)))
	if aT != dL {
		goto aX
	}
	aU = 0
	if base.B2i32(ct == aU)|base.B2i32(cs == aU) == aU {
		goto aY
	}
aZ:
	R = 0
	if base.B2i32(dJ == R)&base.B2i32(R <= aT) != 0 {
		aV = R
		goto e
	}
	dM = base.AtomicNotify(m, aS, int32(0), int32(1))
	aV = R
	goto e
k:
	if cs != 0 {
		goto a0
	}
a1:
	cx = cv << 1 & (P << 29) >> 31 & 2147483647
	cy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP
	if aP == cu+124 {
		aQ = cx
		aR = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aP-4))) = cy
	aQ = cx
	aR = Q
	goto d
a0:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = D + 36
	goto a1
aY:
	*(*int32)(unsafe.Add(a, uint32(aR)+80)) = 0
	goto aZ
U:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1600)))
	if dO != 0 {
		goto J
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cA)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 25396200
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = dR
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = l0 + 416
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = aX
	c = l0 + 576
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 552
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	cU = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cU
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	dU = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 656
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dT
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+696)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+664)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+632)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+600)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+668)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+636)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+604)) = v
	dV = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = dV
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = -4294967296
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+740)))
	dX = dW & 224
	*(*uint8)(unsafe.Add(a, uint32(c)+740)) = uint8(dX)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+760)) = uint8(dY)
	base.MemoryFill(m, l0+1337, o, int32(126))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+777)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+766)) = uint8(S)
	dZ = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+763)) = uint16(dZ)
	*(*uint8)(unsafe.Add(a, uint32(c)+775)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+773)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+1464)) = 0
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1468)))
	d1 = d0 & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+1468)) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	cB = *(*int32)(unsafe.Add(a, uint32(d2)+80))
	d3 = *(*int32)(unsafe.Add(a, uint32(cB)+840))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(cB)+840)) = d3 + aZ
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1480)) = cV
	*(*int64)(unsafe.Add(a, uint32(l0)+1472)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 25396176
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+1504)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(l0)+1496)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+1492)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = aY + dP<<(uint(aZ)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+1584)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0)+1580)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+1576)) = l0 + 248
	*(*int32)(unsafe.Add(a, uint32(l0)+1500)) = l0 + 1512
	*(*int32)(unsafe.Add(a, uint32(l0)+1488)) = 25397548
	*(*uint8)(unsafe.Add(a, uint32(l0)+1600)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 25396272
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+52))
	if 1073741823 < uint32(d6) {
		U = c
		goto Y
	}
	goto V
W:
	cG = l0 + 552
	goto X
Z:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto aa
y:
	cN = 0
	goto z
B:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	cR = 0
	goto E
G:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn3142(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, d0, b, d1, k, i, p, bG, bH, bI, u, bJ, x, bK, ae, bL int32
	var af, bM, bN, ag, d2, d3, bO, ah, ai, bP, aj, bQ, bR, bS, d4, s int32
	var ak, al, am, an, bT, bU, ao, d5, bV, l, j, q, bW, bX, bY, v int32
	var bZ, y, b0, ap, b1, aq, b2, b3, ar, d6, d7, b4, as, at, b5, au int32
	var b6, b7, b8, d8, t, av, aw, ax, ay, b9, ca, az, d9, cb, cc, aA int32
	var z, cd, ea, ce, cf, A, aB, eb, aC, aD, aE, cg, ec, ch, B, C int32
	var D, aF, ed, ci, aG, aH, cj, ck, ee, cl, ef, cm, eg, eh, E, ei int32
	var cn, aI, co, cp, ej, cq, ek, el, aJ, em, en, eo, cr, aK, ep, d int32
	var eq, aL, aM, er, es, cs, ct, cu, et, cv, eu, cw, aN, aO, cx, aP int32
	var cy, cz, ev, cA, cB, ew, cC, F, cD, cE, cF, cG, G, aQ, cH, aR int32
	var aS, cI, cJ, aT, cK, cL, cM, aU, cN, aV, aW, aX, ex, cO, cP, aY int32
	var cQ, ey, cR, cS, ez, eA, eB, cT, eC, eD, eE, eF, eG, eH, eI, H int32
	var eJ, cU, eK, I, eL, eM, aZ, eN, eO, f, eP, eQ, w, J, cV, eR int32
	var eS, eT, eU, eV, cW, a0, eW, eX, eY, cX, cY, eZ, a1, K, e0, e1 int32
	var a2, e2, a3, n, a4, cZ, e3, e4, e5, e6, e7, c0, e8, e9, fa, a5 int32
	var fb, c1, a6, L, c2, fc, c3, c4, N, a7, fd, a8, a9, ba, c5, fe int32
	var c6, O, P, Q, bb, ff, c7, bc, bd, c8, c9, fg, da, fh, db, fi int32
	var fj, R, fk, dc, be, dd, de, fl, df, fm, fn, bf, fo, fp, fq, dg int32
	var bg, fr, e, fs, bh, bi, ft, fu, dh, di, dj, fv, dk, fw, dl, bj int32
	var bk, dm, bl, dn, do, fx, dp, dq, fy, dr, S, ds, dt, du, dv, T int32
	var bm, dw, bn, bo, dx, dy, bp, dz, dA, dB, bq, dC, br, bs, bt, fz int32
	var dD, dE, bu, dF, fA, dG, dH, fB, fC, fD, dI, fE, fF, fG, fH, fI int32
	var fJ, fK, U, fL, dJ, fM, V, fN, fO, bv, g, fP, W, dK, fQ, fR int32
	var fS, fT, fU, dL, fV, fW, fX, fY, dM, dN, fZ, f0, dO, f1, f2, bw int32
	var f3, bx, f4, dP, f5, o, by, dQ, f6, f7, f8, f9, ga, dR, gb, gc int32
	var gd, bz, ge, h, gf, gg, X, dS, gh, gi, gj, gk, gl, dT, gm, gn int32
	var gp, gq, dU, dV, gr, gs, dW, gt, gu, bA, gv, bB, gw, dX int32
	var dY, gx, gy, gz, bC, bD, gA, gB, Y, Z, gC, dZ, gD, gE, gF, bE int64
	var bF, gG, gH, aa, ab, gI, ac, gJ, ad, gK int64
	_, _ = fV, gm
	r = 0
	d0 = m.G0
	b = d0 - 48
	m.G0 = b
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	switch d1 {
	case 0, 8:
		goto D
	case 1:
		goto E
	default:
	case 9:
		goto F
	}
m:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(4 <= uint32(dP-2))&base.B2i32(dP != 7) != 0 {
		goto d
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if f5 == 0 {
		goto G
	}
	m.StepsLeft = c - 1
	gw = Fn3141(m, l0)
	a = m.M
	c = m.StepsLeft
	if gw != 0 {
		goto d
	}
a:
	dX = 0
H:
	m.G0 = b + 48
	m.StepsLeft = c
	return dX
b:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dX = 1
	goto H
c:
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f4)
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bv
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	fP = 185
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dK = W + 5
	if dK < 0 {
		goto I
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(fS-W) <= 4 {
		goto J
	}
	dL = dK
K:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dL
	fV = 25498440
	fW = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if fW&1 != 0 {
		goto L
	}
M:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dM = fY + W
	*(*int32)(unsafe.Add(a, uint32(dM)+1)) = bv
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(fP)
	dN = int32(*(*int8)(unsafe.Add(a, _consts[41])))
	if 0 <= dN {
		dO = dN
		goto N
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(fZ+W)+1)))
	dO = f0 + 2
N:
	f1 = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	bw = f1 + (f2 - dO)
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = bw
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(f3) < uint32(bw) {
		goto O
	}
P:
	bx = 1
o:
	if bx == 0 {
		goto a
	}
	goto c
e:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dc
	if k&-268435456 == 268435456 {
		goto Q
	}
	bf = dc
R:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+324))
	if bf == fo {
		goto S
	}
	dg = bf
T:
	bg = dg + 1
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = bg
	if bg == 0 {
		goto U
	}
	fr = *(*int32)(unsafe.Add(a, uint32(i)+316))
	*(*int32)(unsafe.Add(a, uint32(fr+bg<<2-4))) = k
	e = *(*int32)(unsafe.Add(a, uint32(i)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if bG == 0 {
		goto V
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if fG == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	fH = Fn3013(m, e, b+12, b+40, b+32)
	a = m.M
	c = m.StepsLeft
	if fH != 0 {
		goto f
	}
p:
	fI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(fI)+73)) = uint8(fJ)
	goto a
q:
	if k&-268435456 == 268435456 {
		goto W
	}
X:
	if bc != 0 {
		goto Y
	}
	db = c7
Z:
	fi = *(*int32)(unsafe.Add(a, uint32(db)+8))
	bv = fi
	goto n
g:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if P == bb {
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(ff) < 2 {
		goto e
	}
	c7 = 0
	bc = Q
	goto q
h:
	a9 = base.I32_wrap_i64(int64(uint64(ad) >> 32))
	ba = base.I32_wrap_i64(ad)
	if ba == 0 {
		goto aa
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1 < uint32(fe) {
		goto ab
	}
	c6 = 0
ac:
	O = a9
	P = ba
	Q = c6
	goto g
ad:
	c1 = p + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 != 0 {
		goto ae
	}
af:
	N = c1 + a6<<4
	a7 = 0
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(a7)
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	if a7 != 0 {
		c7 = N
		bc = a8
		goto q
	}
	goto e
F:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cZ = a4 + 1
	if cZ < 0 {
		goto ah
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a4 == e5 {
		goto ai
	}
	c0 = cZ
aj:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = c0
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e9 = 220
	*(*uint8)(unsafe.Add(a, uint32(e8+a4))) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(n)+184))
	a5 = fa + 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = a5
	fb = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(a5) <= uint32(fb) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = a5
	goto c
E:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(j)+372))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+392)))
	if bW != 0 {
		goto ak
	}
	cc = q + 8
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if aA != 0 {
		goto al
	}
am:
	A = cc + aA<<4
	aB = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(aB)
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if aB != 0 {
		ci = A
		aG = aC
		goto r
	}
s:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cn
	if l&-268435456 == 268435456 {
		goto ao
	}
	aJ = cn
ap:
	em = *(*int32)(unsafe.Add(a, uint32(j)+324))
	if aJ == em {
		goto aq
	}
	cr = aJ
ar:
	aK = cr + 1
	*(*int32)(unsafe.Add(a, uint32(j)+320)) = aK
	if aK == 0 {
		goto as
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+316))
	*(*int32)(unsafe.Add(a, uint32(ep+aK<<2-4))) = l
	d = *(*int32)(unsafe.Add(a, uint32(j)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if bW == 0 {
		goto at
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if eE == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	eF = Fn3013(m, d, b+12, b+40, b+32)
	a = m.M
	c = m.StepsLeft
	if eF != 0 {
		goto i
	}
t:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eH = 1
	*(*uint8)(unsafe.Add(a, uint32(eG)+73)) = uint8(eH)
	goto a
D:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+372))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+392)))
	if bG == 0 {
		goto ad
	}
	bH = -2
	bI = k * -1640531527
	if uint32(bI) <= 1 {
		goto au
	}
	u = bI & bH
av:
	bJ = 0
	x = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if x == bJ {
		O = r
		P = r
		Q = bJ
		goto g
	}
	dY = *(*int64)(unsafe.Add(a, uint32(p)))
	bK = base.I32_wrap_i64(dY) & 255
	ae = int32(uint32(u) >> (uint(bK) % 32))
	bL = 2
	af = x + ae<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	bM = 32 - bK
	bN = x + int32(1)<<(uint(bM)%32)<<(uint(bL)%32) + ae<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bN
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto aw
	}
	if ag&-2 != u {
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if k != d2 {
		goto u
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ad = gy
	goto h
au:
	u = bH
	goto av
aw:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ad = gx
	goto h
u:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d3)
	bO = -1
	gz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ah = x
	ai = ag
	bP = ae
	aj = 1
	bQ = af
	bR = r
	bC = dY
	bD = gz
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = b + 32
	if bR != 0 {
		s = ah
		ak = bS
		Y = bC
		Z = bD
		al = 1
		goto v
	}
	if ai == 1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ai | 1
	gB = *(*int64)(unsafe.Add(a, uint32(p)))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	s = d4
	ak = b + 40
	Y = gB
	Z = bD
	al = 0
v:
	am = (bP + aj) & int32(int64(bO<<(uint(bM)%32))^int64(bO))
	an = s + am<<2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	if s != 0 {
		goto az
	}
	bT = 0
aA:
	bU = s + bT<<2 + am<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		goto aB
	}
	bV = ak
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	gC = *(*int64)(unsafe.Add(a, uint32(bV)))
	ad = gC
	goto h
ay:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	s = ah
	ak = bS
	Y = bC
	Z = gA
	al = 1
	goto v
az:
	bT = int32(1) << (uint(32-base.I32_wrap_i64(Y)&255) % 32)
	goto aA
w:
	ah = s
	ai = ao
	bP = am
	aj = aj + 1
	bQ = an
	bR = al
	bC = Y
	bD = Z
	goto ax
aB:
	if ao&-2 != u {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if k != d5 {
		goto w
	}
	bV = b + 40
	goto aC
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aZ
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32((eN-3)&255) <= 2 {
		goto aD
	}
aE:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if eQ&32 != 0 {
		goto aF
	}
	w = 184
aG:
	J = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = J + 5
	if cV < 0 {
		goto aH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(eT-J) <= 4 {
		goto aI
	}
	cW = cV
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cW
	a0 = w << 3
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[43]))))
	if eW&1 != 0 {
		goto aK
	}
aL:
	eY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cX = eY + J
	*(*int32)(unsafe.Add(a, uint32(cX)+1)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(w)
	cY = int32(*(*int8)(unsafe.Add(a, uint32(a0)+uint32(_consts[44]))))
	if 0 <= cY {
		K = cY
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ+J)+1)))
	if 3 <= uint32(w-131) {
		goto aM
	}
	K = a1 + 3
j:
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(a0)+uint32(_consts[45]))))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	a2 = e0 + (e1 - K)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = a2
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(e2) < uint32(a2) {
		goto aN
	}
aO:
	a3 = 1
y:
	if a3 != 0 {
		goto c
	}
	goto a
r:
	if l&-268435456 == 268435456 {
		goto aP
	}
aQ:
	if aG != 0 {
		goto aR
	}
	cm = ci
aS:
	eg = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	aZ = eg
	goto x
k:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if C == aF {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(ed) < 2 {
		goto s
	}
	ci = 0
	aG = D
	goto r
l:
	aD = base.I32_wrap_i64(int64(uint64(ac) >> 32))
	aE = base.I32_wrap_i64(ac)
	if aE == 0 {
		goto aT
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1 < uint32(ec) {
		goto aU
	}
	ch = 0
aV:
	B = aD
	C = aE
	D = ch
	goto k
ak:
	bX = -2
	bY = l * -1640531527
	if uint32(bY) <= 1 {
		goto aW
	}
	v = bY & bX
aX:
	bZ = 0
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if y == bZ {
		B = r
		C = r
		D = bZ
		goto k
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(q)))
	b0 = base.I32_wrap_i64(dZ) & 255
	ap = int32(uint32(v) >> (uint(b0) % 32))
	b1 = 2
	aq = y + ap<<(uint(b1)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	b2 = 32 - b0
	b3 = y + int32(1)<<(uint(b2)%32)<<(uint(b1)%32) + ap<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		goto aY
	}
	if ar&-2 != v {
		goto z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if l != d6 {
		goto z
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ac = gE
	goto l
aW:
	v = bX
	goto aX
aY:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ac = gD
	goto l
z:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d7)
	b4 = -1
	gF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	as = y
	at = ar
	b5 = ap
	au = 1
	b6 = aq
	b7 = r
	bE = dZ
	bF = gF
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b8 = b + 32
	if b7 != 0 {
		t = as
		av = b8
		aa = bE
		ab = bF
		aw = 1
		goto A
	}
	if at == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = at | 1
	gH = *(*int64)(unsafe.Add(a, uint32(q)))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	t = d8
	av = b + 40
	aa = gH
	ab = bF
	aw = 0
A:
	ax = (b5 + au) & int32(int64(b4<<(uint(b2)%32))^int64(b4))
	ay = t + ax<<2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	if t != 0 {
		goto a1
	}
	b9 = 0
a2:
	ca = t + b9<<2 + ax<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		goto a3
	}
	cb = av
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	gI = *(*int64)(unsafe.Add(a, uint32(cb)))
	ac = gI
	goto l
a0:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	t = as
	av = b8
	aa = bE
	ab = gG
	aw = 1
	goto A
a1:
	b9 = int32(1) << (uint(32-base.I32_wrap_i64(aa)&255) % 32)
	goto a2
B:
	as = t
	at = az
	b5 = ax
	au = au + 1
	b6 = ay
	b7 = aw
	bE = aa
	bF = ab
	goto aZ
a3:
	if az&-2 != v {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if l != d9 {
		goto B
	}
	cb = b + 40
	goto a4
al:
	z = cc
	cd = aA << 4
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(z)))
	if ea == l {
		A = z
		aB = 1
		goto an
	}
	ce = 16
	cf = cd - ce
	if cf != 0 {
		z = z + ce
		cd = cf
		goto a5
	}
	goto am
aT:
	cg = 0
	B = aD
	C = cg
	D = cg
	goto k
aU:
	ch = aE
	goto aV
a6:
	eh = m.G0
	E = eh - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	m.StepsLeft = c - 1
	ei = Fn10873(m, 8584077, E)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = ei
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	aH = l & 268435455
	cj = *(*int32)(unsafe.Add(a, uint32(j)+400))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+276))
	if uint32(ck) <= uint32(aH) {
		goto a6
	}
	ee = *(*int32)(unsafe.Add(a, uint32(cj)+272))
	cl = *(*int32)(unsafe.Add(a, uint32(ee+aH<<2)))
	ef = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = ef | 4
	goto aQ
aR:
	cm = aG
	goto aS
i:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = eM
	goto x
as:
	cU = 0
	eK = m.G0
	I = eK - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	m.StepsLeft = c - 1
	eL = Fn10873(m, 8584077, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = eL
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eI = m.G0
	H = eI - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(H))) = aI
	m.StepsLeft = c - 1
	eJ = Fn10873(m, 8584077, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = eJ
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aI = l & 268435455
	co = *(*int32)(unsafe.Add(a, uint32(j)+308))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+276))
	if uint32(cp) <= uint32(aI) {
		goto a7
	}
	ej = *(*int32)(unsafe.Add(a, uint32(co)+272))
	cq = *(*int32)(unsafe.Add(a, uint32(ej+aI<<2)))
	ek = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = ek | 6
	el = *(*int32)(unsafe.Add(a, uint32(j)+320))
	aJ = el
	goto ap
aq:
	m.StepsLeft = c - 1
	en = Fn1084(m, j+312, 1)
	a = m.M
	c = m.StepsLeft
	if en == 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+320))
	cr = eo
	goto ar
at:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if eq != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = d + 392
	if aL == aM {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = l
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = gJ
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eC != 0 {
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eD + 1
	goto i
a8:
	m.StepsLeft = c - 1
	er = Fn2773(m, d)
	a = m.M
	c = m.StepsLeft
	if er == 0 {
		goto t
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if es == 0 {
		goto b
	}
	cs = b + 40
	ct = 32
	cu = 0
	et = *(*int32)(unsafe.Add(a, uint32(cs)))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aN = ct - cw
	aO = int32(1) << (uint(aN) % 32)
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cx != 0 {
		goto a9
	}
	aP = cu
ba:
	if uint32(int32(uint32(aP*3)>>2)) <= uint32(cv+eu) {
		goto bb
	}
	cC = cw
	F = cx
	cD = aN
	cE = aO
bc:
	cF = -2
	cG = et * -1640531527
	if uint32(cG) <= 1 {
		goto bd
	}
	G = cG & cF
be:
	aQ = int32(uint32(G) >> (uint(cC) % 32))
	cH = 2
	aR = F + aQ<<(uint(cH)%32)
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(aS) < uint32(cH) {
		goto bf
	}
	cJ = -1
	aT = 1
	cK = aQ
	cL = aR
	cM = aS
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM | aU
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = (aT + cK) & int32(int64(cJ<<(uint(cD)%32))^int64(cJ))
	aW = cN + aV<<2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(aU) < uint32(aX) {
		aT = aT + aU
		cK = aV
		cL = aW
		cM = aX
		goto bg
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cO = aW
	cP = aX
	aY = cN + int32(1)<<(uint(32-ex)%32)<<2 + aV<<4
bh:
	cQ = 1
	if cP == cQ {
		goto bi
	}
	cS = G
bj:
	*(*int32)(unsafe.Add(a, uint32(cO))) = cS
	ez = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(b+ct)))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eB + 1
	cT = cQ
bk:
	if cT != 0 {
		goto i
	}
	goto t
a9:
	aP = aO
	goto ba
bb:
	cy = 2
	if uint32(cv) < uint32(int32(uint32(aP)>>(uint(cy)%32))) {
		goto bl
	}
	cz = aO
bm:
	m.StepsLeft = c - 1
	ev = Fn2954(m, d, cz)
	a = m.M
	c = m.StepsLeft
	if ev == 2 {
		cT = cu
		goto bk
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cB = 32 - cA
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cC = cA
	F = ew
	cD = cB
	cE = int32(1) << (uint(cB) % 32)
	goto bc
bl:
	cz = cy << (uint(aN) % 32)
	goto bm
bd:
	G = cF
	goto be
bf:
	if F != 0 {
		goto bn
	}
	cI = 0
bo:
	cO = aR
	cP = aS
	aY = F + cI<<2 + aQ<<4
	goto bh
bn:
	cI = cE
	goto bo
bi:
	ey = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ey - cR
	cS = G | cR
	goto bj
aD:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eO == 8 {
		goto m
	}
	goto aE
aF:
	w = 185
	goto aG
aH:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(eR)+74)) = uint8(eS)
	a3 = 0
	goto y
aI:
	m.StepsLeft = c - 1
	eU = Fn2959(m, f+12, 5)
	a = m.M
	c = m.StepsLeft
	if eU != 0 {
		eV = *(*int32)(unsafe.Add(a, uint32(f)+20))
		cW = eV + 5
		goto aJ
	}
	a3 = 0
	goto y
aK:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+300))
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = eX + 1
	goto aL
aM:
	if w == 227 {
		K = a1
		goto j
	}
	K = a1 + 2
	goto j
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = a2
	goto aO
ah:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e3)+74)) = uint8(e4)
	goto a
ai:
	m.StepsLeft = c - 1
	e6 = Fn11124(m, n+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if e6 == 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c0 = e7 + 1
	goto aj
ae:
	L = c1
	c2 = a6 << 4
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(L)))
	if fc == k {
		N = L
		a7 = 1
		goto ag
	}
	c3 = 16
	c4 = c2 - c3
	if c4 != 0 {
		L = L + c3
		c2 = c4
		goto bp
	}
	goto af
aa:
	c5 = 0
	O = a9
	P = c5
	Q = c5
	goto g
ab:
	c6 = ba
	goto ac
bq:
	fj = m.G0
	R = fj - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	m.StepsLeft = c - 1
	fk = Fn10873(m, 8584077, R)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = fk
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bd = k & 268435455
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+400))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+276))
	if uint32(c9) <= uint32(bd) {
		goto bq
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c8)+272))
	da = *(*int32)(unsafe.Add(a, uint32(fg+bd<<2)))
	fh = *(*int32)(unsafe.Add(a, uint32(da)+8))
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = fh | 4
	goto X
Y:
	db = bc
	goto Z
f:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bv = fO
	goto n
U:
	dJ = 0
	fM = m.G0
	V = fM - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(V))) = dJ
	m.StepsLeft = c - 1
	fN = Fn10873(m, 8584077, V)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = fN
	base.Wasm_trap_unreachable()
	for {
	}
br:
	fK = m.G0
	U = fK - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(U))) = be
	m.StepsLeft = c - 1
	fL = Fn10873(m, 8584077, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = fL
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	be = k & 268435455
	dd = *(*int32)(unsafe.Add(a, uint32(i)+308))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+276))
	if uint32(de) <= uint32(be) {
		goto br
	}
	fl = *(*int32)(unsafe.Add(a, uint32(dd)+272))
	df = *(*int32)(unsafe.Add(a, uint32(fl+be<<2)))
	fm = *(*int32)(unsafe.Add(a, uint32(df)+8))
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = fm | 6
	fn = *(*int32)(unsafe.Add(a, uint32(i)+320))
	bf = fn
	goto R
S:
	m.StepsLeft = c - 1
	fp = Fn1084(m, i+312, 1)
	a = m.M
	c = m.StepsLeft
	if fp == 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(i)+320))
	dg = fq
	goto T
V:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if fs != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = e + 392
	if bh == bi {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = k
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = gK
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if fE != 0 {
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fF + 1
	goto f
bs:
	m.StepsLeft = c - 1
	ft = Fn2773(m, e)
	a = m.M
	c = m.StepsLeft
	if ft == 0 {
		goto p
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if fu == 0 {
		goto b
	}
	dh = b + 40
	di = 32
	dj = 0
	fv = *(*int32)(unsafe.Add(a, uint32(dh)))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bj = di - dl
	bk = int32(1) << (uint(bj) % 32)
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dm != 0 {
		goto bt
	}
	bl = dj
bu:
	if uint32(int32(uint32(bl*3)>>2)) <= uint32(dk+fw) {
		goto bv
	}
	dr = dl
	S = dm
	ds = bj
	dt = bk
bw:
	du = -2
	dv = fv * -1640531527
	if uint32(dv) <= 1 {
		goto bx
	}
	T = dv & du
by:
	bm = int32(uint32(T) >> (uint(dr) % 32))
	dw = 2
	bn = S + bm<<(uint(dw)%32)
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(bo) < uint32(dw) {
		goto bz
	}
	dy = -1
	bp = 1
	dz = bm
	dA = bn
	dB = bo
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB | bq
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = (bp + dz) & int32(int64(dy<<(uint(ds)%32))^int64(dy))
	bs = dC + br<<2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(bq) < uint32(bt) {
		bp = bp + bq
		dz = br
		dA = bs
		dB = bt
		goto bA
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dD = bs
	dE = bt
	bu = dC + int32(1)<<(uint(32-fz)%32)<<2 + br<<4
bB:
	dF = 1
	if dE == dF {
		goto bC
	}
	dH = T
bD:
	*(*int32)(unsafe.Add(a, uint32(dD))) = dH
	fB = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(b+di)))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fD + 1
	dI = dF
bE:
	if dI != 0 {
		goto f
	}
	goto p
bt:
	bl = bk
	goto bu
bv:
	dn = 2
	if uint32(dk) < uint32(int32(uint32(bl)>>(uint(dn)%32))) {
		goto bF
	}
	do = bk
bG:
	m.StepsLeft = c - 1
	fx = Fn2954(m, e, do)
	a = m.M
	c = m.StepsLeft
	if fx == 2 {
		dI = dj
		goto bE
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dq = 32 - dp
	fy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dr = dp
	S = fy
	ds = dq
	dt = int32(1) << (uint(dq) % 32)
	goto bw
bF:
	do = dn << (uint(bj) % 32)
	goto bG
bx:
	T = du
	goto by
bz:
	if S != 0 {
		goto bH
	}
	dx = 0
bI:
	dD = bn
	dE = bo
	bu = S + dx<<2 + bm<<4
	goto bB
bH:
	dx = dt
	goto bI
bC:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fA - dG
	dH = T | dG
	goto bD
I:
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ)+74)) = uint8(fR)
	bx = 0
	goto o
J:
	m.StepsLeft = c - 1
	fT = Fn2959(m, g+12, 5)
	a = m.M
	c = m.StepsLeft
	if fT != 0 {
		fU = *(*int32)(unsafe.Add(a, uint32(g)+20))
		dL = fU + 5
		goto K
	}
	bx = 0
	goto o
L:
	fX = *(*int32)(unsafe.Add(a, uint32(g)+300))
	*(*int32)(unsafe.Add(a, uint32(g)+300)) = fX + 1
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = bw
	goto P
G:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dQ = by + 1
	if dQ < 0 {
		goto bJ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if by == f8 {
		goto bK
	}
	dR = dQ
bL:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dR
	gb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gc = 228
	*(*uint8)(unsafe.Add(a, uint32(gb+by))) = uint8(gc)
	gd = *(*int32)(unsafe.Add(a, uint32(o)+184))
	bz = gd + 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bz
	ge = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(ge) < uint32(bz) {
		goto bM
	}
bN:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	gf = 197
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dS = X + 5
	if dS < 0 {
		goto bO
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(gj-X) <= 4 {
		goto bP
	}
	dT = dS
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dT
	gm = 25498536
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if gn&1 != 0 {
		goto bR
	}
bS:
	gq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dU = gq + X
	*(*int32)(unsafe.Add(a, uint32(dU)+1)) = gg
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(gf)
	dV = int32(*(*int8)(unsafe.Add(a, _consts[47])))
	if 0 <= dV {
		dW = dV
		goto bT
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(gr+X)+1)))
	dW = gs + 2
bT:
	gt = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	gu = *(*int32)(unsafe.Add(a, uint32(h)+184))
	bA = gt + (gu - dW)
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = bA
	gv = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(gv) < uint32(bA) {
		goto bU
	}
bV:
	bB = 1
C:
	if bB != 0 {
		goto d
	}
	goto a
bJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(f6)+74)) = uint8(f7)
	goto a
bK:
	m.StepsLeft = c - 1
	f9 = Fn11124(m, o+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if f9 == 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dR = ga + 1
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = bz
	goto bN
bO:
	gh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(gh)+74)) = uint8(gi)
	bB = 0
	goto C
bP:
	m.StepsLeft = c - 1
	gk = Fn2959(m, h+12, 5)
	a = m.M
	c = m.StepsLeft
	if gk != 0 {
		gl = *(*int32)(unsafe.Add(a, uint32(h)+20))
		dT = gl + 5
		goto bQ
	}
	bB = 0
	goto C
bR:
	gp = *(*int32)(unsafe.Add(a, uint32(h)+300))
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = gp + 1
	goto bS
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = bA
	goto bV
}
func Fn7309(m *base.Module, l0 int32) {
	var aC uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aD, h, i, P, Q, aE, R, S, aF, c, d, aG, aH, aI, j int32
	var T, o, aJ, aK, aL, k, s, U, aM, aN, t, V, u, v, aO, aP int32
	var aQ, W, w, aR, aS, x, aT, aU, aV, aW, aX, aY, aZ, X, y, Y int32
	var Z, aa, a0, a1, a2, a3, a4, a5, z, a6, a7, e, ab, a8, ac, a9 int32
	var f, ba, bb, bc, bd, ad, be, bf, bg, bh, A, bi, ae, af, ag, bj int32
	var bk, l, bl, ah, ai, bm, bn, bo, bp, n, aj, bq, br, bs, bt, g int32
	var ak, bu, bv, bw, B, p, al, bx, am, an, q, by, ao, ap, aq, ar int32
	var C, D, E, F, G, bz, H, r, bA, I, J, bB, bC, as, bD, bE int32
	var at, bF, bG, au, bH, bI, bJ, bK, K, bL, bM, av, bN, aw, bO, bP int32
	var ax, bQ, bR, ay, bS, bT, bU, bV, L, bW, bX, az, bY int32
	var aA, bZ, b0, aB, N float64
	var b1, b2 int64
	_, _, _, _, _, _, _, _, _ = aH, ba, bp, bt, bA, bL, bN, bW, bY
	O = 0
	aD = m.G0
	h = aD - 16
	m.G0 = h
	i = h + 12
	P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	R = l0 + 340
	S = l0 + 344
	aF = m.G0
	c = aF - 4208
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = O
	m.StepsLeft = b - 1
	d = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if d == O {
		goto m
	}
	aG = 0
	base.MemoryFill(m, d, aG, int32(88))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 72
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 136
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 20
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 28
	aH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	aI = Fn7065(m, d, P)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
b:
	ag = 1
	bj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(ag)))
	if bj != ag {
		goto h
	}
	m.StepsLeft = b - 1
	bk = Fn7072(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = c + 4208
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = bl
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	if l == ah {
		goto c
	}
	ai = 1
	bm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+4)), base.Ui32(ai)))
	if bm == ai {
		goto o
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n == 0 {
		goto c
	}
	aj = 1
	bq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+4)), base.Ui32(aj)))
	if bq != aj {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
c:
	g = l0 + 40
	m.StepsLeft = b - 1
	ak = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto q
	}
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB+40))) = ak
	as = 8530256
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+40)))
	m.StepsLeft = b - 1
	at = Fn927(m, bE)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, _consts[34]))
	if bF < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bG = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	au = bG
s:
	bH = *(*int32)(unsafe.Add(a, _consts[35]))
	bI = *(*int32)(unsafe.Add(a, _consts[36]))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bJ == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bK = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	K = 25925896
	m.StepsLeft = b - 1
	bL = Fn985(m, as, bK, 1, K)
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
t:
	m.StepsLeft = b - 1
	bM = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	av = 25925896
	m.StepsLeft = b - 1
	bN = Fn985(m, at, bM, 1, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = bI
	*(*int32)(unsafe.Add(a, _consts[35])) = bH
	if base.B2i32(au == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aw = 8530192
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO+40)))
	m.StepsLeft = b - 1
	ax = Fn927(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
	if bQ < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bR = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ay = bR
y:
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
	bT = *(*int32)(unsafe.Add(a, _consts[36]))
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if bU == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bV = Fn1018(m, aw)
	a = m.M
	b = m.StepsLeft
	L = 25925896
	m.StepsLeft = b - 1
	bW = Fn985(m, aw, bV, 1, L)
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
z:
	m.StepsLeft = b - 1
	bX = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	az = 25925896
	m.StepsLeft = b - 1
	bY = Fn985(m, ax, bX, 1, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = bT
	*(*int32)(unsafe.Add(a, _consts[35])) = bS
	if base.B2i32(ay == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8619728
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto h
E:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8618322
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if T != 0 {
		goto G
	}
	o = 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o + aJ
	m.StepsLeft = b - 1
	aK = Fn7413(m, c+192, j, d)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if aL != 1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = 2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+324)))
	if aV != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8471896
	aW = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + aX - aY
	aZ = m.G0
	X = 16
	y = aZ - X
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	m.StepsLeft = b - 1
	Y = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + X
	if Y == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+208))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	if aa == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto b
G:
	o = T
	goto H
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+320))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+316))
	if a0 != a1-a2 {
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if a3 != a4 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	a6 = Fn7339(m, a5, z)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto L
	}
	if 3 <= uint32(z) {
		goto E
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[51])))
	m.StepsLeft = b - 1
	e = Fn7137(m, c+192, j, c+4188, a7, l0+356, R, S)
	a = m.M
	b = m.StepsLeft
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab
	m.StepsLeft = b - 1
	a8 = Fn7140(m, e)
	a = m.M
	b = m.StepsLeft
	if a8 == ab {
		goto M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(3 < uint32(ac))|base.B2i32(ac == 2) == 0 {
		goto N
	}
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	m.StepsLeft = b - 1
	ba = Fn914(m, 25349928, f+16)
	a = m.M
	b = m.StepsLeft
	b1 = int64(*(*int32)(unsafe.Add(a, uint32(f)+24)))
	b2 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b1 + b2*1000000000
	bb = *(*int32)(unsafe.Add(a, _consts[52]))
	if bb == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[53]))
	if bc == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[54]))
	if bd == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[55]))
	if ad == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[56]))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	if bf < 3 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f))) = A & 16777215
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bi - ae
	if bh != 0 {
		goto O
	}
	af = 8509898
P:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	m.StepsLeft = b - 1
	Fn2034(m, 25936688, ad, 3, 8588538, f)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn7142(m, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8606228
	base.Wasm_trap_unreachable()
	for {
	}
I:
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+25)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if (s|U)&1 == 0 {
		goto Q
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+26)))
	if U&s == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+33)))
	if aN == 1 {
		goto R
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if aU == 1 {
		goto i
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = 0
	goto J
R:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	if u == 1 {
		x = t
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+320))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+316))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+324)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(W) < uint32(u) {
		goto S
	}
	w = u
T:
	aA = base.F64_convert_i32_u(w)
	if uint32(w) <= 3 {
		goto U
	}
	m.StepsLeft = b - 1
	b0 = Fn1579(m, aA, float64(0.75))
	a = m.M
	b = m.StepsLeft
	aB = b0
V:
	if aQ != 0 {
		goto W
	}
	N = float64(0)
X:
	if base.F64_lt(base.F64_div(N, aB), float64(15000)) != 0 {
		x = t
		goto j
	}
	aR = 0
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[61]))))
	x = base.B2i32(base.F64_gt(base.F64_add(base.F64_mul(N, float64(7.4418750000000005)), base.F64_sub(float64(1.4680064e+08), base.F64_convert_i32_u((146800640-aS<<16)&-1048576))), float64(1.32120576e+08)) == aR) | t
j:
	if x&1 == 0 {
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if aT&1 == 0 {
		goto e
	}
	goto i
S:
	w = W
	goto T
U:
	m.StepsLeft = b - 1
	bZ = Fn1579(m, aA, float64(0.9))
	a = m.M
	b = m.StepsLeft
	aB = bZ
	goto V
W:
	N = base.F64_convert_i32_u(aO - aP)
	goto X
L:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b - 1
	Fn7138(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	m.StepsLeft = b - 1
	Fn7142(m, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	af = 8492437
	goto P
o:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto p
Y:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC+40))) = J
	goto w
q:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bu != 3 {
		goto k
	}
Z:
	B = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	al = p & 128
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = p & 15
	if am == B {
		D = B
		E = B
		goto f
	}
	an = m.G1
	q = an + 52
	by = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if by != ao&1073741823 {
		I = 63
		goto g
	}
	if p&3 != 1 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ap == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap - 1
	J = 0
aa:
	if J != 0 {
		goto Y
	}
	m.G0 = h + 16
	m.StepsLeft = b
	return
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bv = Fn1039(m, l0+68, g, 0)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bw != 3 {
		goto k
	}
	goto Z
g:
	J = I
	goto aa
f:
	F = l0 + 44
ab:
	aC++
	if aC&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	bz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(G), base.Ui32(D)))
	if G != bz {
		goto ab
	}
	H = 0
	if base.B2i32(am == H)|base.B2i32(al == H) == H {
		goto ac
	}
ad:
	r = 0
	if base.B2i32(bx == r)&base.B2i32(r <= G) != 0 {
		I = r
		goto g
	}
	bA = base.AtomicNotify(m, F, int32(0), int32(1))
	I = r
	goto g
l:
	if al != 0 {
		goto ae
	}
af:
	aq = ao << 1 & (p << 29) >> 31 & 2147483647
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	if C == an+124 {
		D = aq
		E = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C-4))) = ar
	D = aq
	E = q
	goto f
ae:
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = l0 + 56
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = 0
	goto ad
r:
	au = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
x:
	ay = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c0, c, u, aK, c1, X, q, aL, w, aM, aN, Y, Z, aO, aP int32
	var aQ, c2, aR, c3, c4, c5, c6, C, D, c7, c8, aS, aa, c9, x, da int32
	var aT, ab, r, v, aU, db, aV, dc, dd, de, df, dg, dh, di, E, ac int32
	var F, aW, aX, aY, dj, g, dk, dl, dm, dn, aZ, a0, do, a1, a2, ad int32
	var h, dp, dq, ae, dr, ds, dt, a3, a4, du, af, dv, dw, dx, a5, G int32
	var dy, a6, ag, a7, ah, a8, ai, a9, dz, ba, bb, bc, bd, e, dA, l int32
	var dB, dC, dD, dE, dF, dG, dH, be, dI, dJ, dK, dL, dM, aj, dN, dO int32
	var H, bf, dP, bg, dQ, dR, dS, dT, dU, dV, dW, I, ak, J, y, bh int32
	var bi, bj, dX, i, dY, dZ, d0, d1, bk, bl, d2, bm, bn, al, j, d3 int32
	var d4, am, d5, d6, d7, bo, bp, d8, an, d9, ea, eb, bq, K, ec, br int32
	var ao, bs, ap, bt, aq, bu, ed, bv, bw, bx, by, f, ee, n, ef, eg int32
	var eh, ei, ej, ek, el, bz, em, en, eo, ep, eq, ar, er, es, et, bA int32
	var eu, ev, ew, ex, ey, bB, d, z, as, bC, bD, bE, ez, eA, bF, bG int32
	var bH, eB, eC, eD, bI, bJ, bK, eE, bL, bM, eF, eG, bN, bO, bP, eH int32
	var eI, eJ, bQ, bR, bS, eK, bT, bU, eL, eM, bV, bW, bX, eN, eO, eP int32
	var bY, bZ, b0, eQ, s, b1, o, L, b2, at, au, b3, b4, av, b5, aw int32
	var k, ax, b6, b7, ay, eR, az, b8, b9, ca, eS, eT, eU, N, cb, aA int32
	var eV, aB, cc, cd, ce, eW, eX, eY, O, aC, aD, cf, cg, aE, ch, aF int32
	var P, Q, R, S, T, ci, aG, p, eZ, cj, ck, e0, cl, aH, e1, A int32
	var U, e2, aI, e3, e4, e5, e6, e7, e8, e9, fa, fb, cm, fc, cn, fd int32
	var fe, ff, V, fg, fh int32
	var aJ, co, cp, cq, cr, cs, ct, cu, cv, fi, cw, cx, cy, B, cz, cA int64
	var cB, fj, cC, cD, fk, cE, cF, fl, cG, cH, fm, cI, cJ, fn, cK, cL int64
	var fo, cM, t, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = dk, dl, dm, dy, dI, dN, dY, dZ, d0, ec, em, er
	W = 0
	c0 = m.G0
	c = c0 - 80
	m.G0 = c
	if l1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8594741
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	m.G0 = c + 80
	m.StepsLeft = b
	return V
r:
	L = 0
	cN = *(*int64)(unsafe.Add(a, uint32(o)+32))
	if cN&-4294967296 != -523986010112 {
		goto A
	}
	b2 = L
B:
	switch b2 & 255 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		R = L
		S = L
		T = L
	}
g:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cU = base.I64_extend_i32_u(R) | -541165879296
	*(*int64)(unsafe.Add(a, uint32(ci+40))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(ci+48)))
	aG = 0
	m.StepsLeft = b - 1
	p = Fn1181(m, l0, 3, aG, aG)
	a = m.M
	b = m.StepsLeft
	if p == aG {
		V = W
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cj = eZ - 16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if 4 <= uint32(ck) {
		goto F
	}
	cn = cj
G:
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = 3
	fd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(fd))) = base.I64_extend_i32_u(T) | -541165879296
	fe = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(fe)+8)) = cU
	ff = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = -523986010112
	if cV&255 != 1 {
		goto H
	}
	cY = base.I64_extend_i32_u(S) | -515396075520
I:
	if cV&-4294967296 == -523986010112 {
		goto J
	}
	cZ = cY
K:
	*(*int64)(unsafe.Add(a, uint32(ff)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(p) | -498216206336
	V = 1
	goto d
s:
	as = z | base.B2i32(B&1 == 0)
	cz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if cz&-4294967296 != -523986010112 {
		goto L
	}
	bC = 0
M:
	switch bC & 255 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		goto q
	}
a:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	bB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cy = *(*int64)(unsafe.Add(a, uint32(bB+32)))
	d = bB + 16
	B = cy
	z = base.B2i32(cy&-4294967296 == -523986010112)
	goto s
Q:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
z:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	aK = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aK
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c1
	if l1 == 1 {
		goto Q
	}
	X = u + 16
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aJ = *(*int64)(unsafe.Add(a, uint32(u+56)))
	if base.B2i32(aJ&-4294967296 == -523986010112)|base.B2i32(aJ&4294967295 == 0) == 0 {
		goto R
	}
	Z = X
S:
	aO = 16
	cu = *(*int64)(unsafe.Add(a, uint32(Z)))
	aP = base.I32_wrap_i64(cu)
	cv = cu & -4294967296
	if cv == -523986010112 {
		goto T
	}
	aQ = aP + aO
U:
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(aQ)+4)))
	if fi<<32 != -489626271744 {
		goto V
	}
	C = Z
W:
	cw = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if cw&-4294967296 != -523986010112 {
		d = C
		B = cw
		z = 0
		goto s
	}
	cx = *(*int64)(unsafe.Add(a, uint32(C)+8))
	D = base.I32_wrap_i64(cx)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if c7&16 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	aa = Fn5955(m, D, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c9
	if aa == 0 {
		goto h
	}
	x = aa
Y:
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT&64 != 0 {
		goto Z
	}
	ab = da
aa:
	r = *(*int32)(unsafe.Add(a, uint32(x)+4))
	v = r + 1
	if aT&1024 != 0 {
		goto ab
	}
	if 0 <= v {
		goto ac
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = et + bA
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eu - bA
h:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	V = W
	goto d
R:
	co = *(*int64)(unsafe.Add(a, uint32(X)+24))
	if co&-4294967296 != -523986010112 {
		goto ad
	}
	aL = 0
ae:
	if aL <= q {
		o = X
		t = aJ
		goto r
	}
	cp = *(*int64)(unsafe.Add(a, uint32(u+56)))
	if cp&-4294967296 != -523986010112 {
		goto af
	}
	w = 0
ag:
	cq = *(*int64)(unsafe.Add(a, uint32(u+32)))
	cr = -4294967296
	cs = -523986010112
	aM = base.B2i32(cq&cr == cs) | base.B2i32(cq&1 == 0)
	ct = *(*int64)(unsafe.Add(a, uint32(u+48)))
	if ct&cr != cs {
		goto ah
	}
	aN = 0
ai:
	switch aN & 255 {
	case 0, 1:
		goto aj
	case 2:
		goto ak
	default:
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(Y+56))) = 0
	*(*int64)(unsafe.Add(a, uint32(Y+40))) = -541165879296
	Z = Y + 16
	goto S
ad:
	aL = base.I32_wrap_i64(co)
	goto ae
af:
	w = base.I32_wrap_i64(cp)
	goto ag
aj:
	if aM != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn367(m, w)
	a = m.M
	b = m.StepsLeft
	goto e
ak:
	if aM != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn367(m, w)
	a = m.M
	b = m.StepsLeft
	goto e
ah:
	aN = base.I32_wrap_i64(ct)
	goto ai
am:
	m.StepsLeft = b - 1
	Fn367(m, w)
	a = m.M
	b = m.StepsLeft
	goto e
al:
	m.StepsLeft = b - 1
	Fn367(m, w)
	a = m.M
	b = m.StepsLeft
	goto e
T:
	aQ = aO
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aK
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c2
	if cv != -523986010112 {
		goto an
	}
	aR = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aR
	m.StepsLeft = b - 1
	c3 = Fn7717(m, l0, c+76)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	if c3 == 0 {
		V = W
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = c6 + 16
	goto W
an:
	aR = aP
	goto ao
X:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 24
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c8
	if cx&-4294967296 != -523986010112 {
		goto ap
	}
	aS = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aS
	x = D
	goto Y
ap:
	aS = D
	goto aq
Z:
	ab = x + 8
	goto aa
ab:
	m.StepsLeft = b - 1
	aU = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto ar
	}
	F = aU
as:
	if r != 0 {
		goto at
	}
au:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(F+r))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(aX+32))) = base.I64_extend_i32_u(F)
	if r == aW {
		goto a
	}
	aY = aX & -1048576
	dj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dj != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	dk = 48
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	dm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(r)))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(dn) < uint32(aZ) {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	do = *(*int32)(unsafe.Add(a, uint32(a0)+968))
	if do != 0 {
		goto a
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if a2 == -1 {
		goto av
	}
	ad = a2
aw:
	if uint32(a1) < uint32(ad) {
		goto a
	}
	h = a0 + 832
	dp = 5
	dq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dq+172)))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+968))
	if ds != 0 {
		goto i
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	a3 = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(a3)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(a1) | base.I64_extend_i32_u(ad)<<32
	if dt == a4 {
		goto ax
	}
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(dK)
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if dL != 99 {
		goto i
	}
ay:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(dp))
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(dM)+68))
	dN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aj)+1260)), base.Ui32(int32(2))))
	dO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aj)+1276)), uint32(dO))
	m.StepsLeft = b - 1
	Fn7353(m, aj)
	a = m.M
	b = m.StepsLeft
i:
	goto a
ar:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc+172)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+112))
	df = *(*int32)(unsafe.Add(a, uint32(de)+968))
	if df != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3511(m, db+832)
	a = m.M
	b = m.StepsLeft
	switch aV {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if ac == 0 {
		goto h
	}
	F = ac
	goto as
t:
	goto aC
j:
	ac = 0
	goto t
k:
	if E != 0 {
		ac = E
		goto t
	}
	if l0 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto j
az:
	m.StepsLeft = b - 1
	di = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	E = di
	goto k
aB:
	m.StepsLeft = b - 1
	dh = Fn1064(m, aV, v)
	a = m.M
	b = m.StepsLeft
	E = dh
	goto k
aA:
	m.StepsLeft = b - 1
	dg = Fn1063(m, v, 1)
	a = m.M
	b = m.StepsLeft
	E = dg
	goto k
at:
	base.MemoryCopy(m, F, ab, r)
	goto au
av:
	ad = aZ
	goto aw
ax:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(du)+68))
	if af != ae {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+968))
	if dw&-2 == 2 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(af)+112))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+3668)) = uint8(a5)
	G = *(*int32)(unsafe.Add(a, uint32(af)+112))
	dy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(G)+4020)), base.Ui32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+944))
	if a6 == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)+940))
	a7 = a6 << 2
	ah = a7 - 4
	a8 = 28
	if ah&a8 != a8 {
		goto aD
	}
	bd = ag
aE:
	if uint32(ah) < 28 {
		goto v
	}
	e = bd
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(dA)+2316)) = uint8(l)
	dB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(dB)+2316)) = uint8(l)
	dC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(dC)+2316)) = uint8(l)
	dD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(dD)+2316)) = uint8(l)
	dE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(dE)+2316)) = uint8(l)
	dF = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(dF)+2316)) = uint8(l)
	dG = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(dG)+2316)) = uint8(l)
	dH = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(dH)+2316)) = uint8(l)
	be = e + 32
	if be != ag+a7 {
		e = be
		goto aF
	}
v:
	dI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+4020)), base.Ui32(int32(1))))
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if dJ == 99 {
		goto ay
	}
	goto i
u:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ai = ag
	a9 = 0 - (int32(uint32(ah)>>2)+1)&7
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(dz)+2316)) = uint8(ba)
	bb = ai + 4
	bc = a9 + ba
	if bc != 0 {
		ai = bb
		a9 = bc
		goto aG
	}
	bd = bb
	goto aE
ac:
	H = v << 1
	m.StepsLeft = b - 1
	bf = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto aH
	}
	J = bf
aI:
	y = r << 1
	if y != 0 {
		goto aJ
	}
aK:
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(y+J))) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(bi+32))) = base.I64_extend_i32_u(J | 1)
	if y == bh {
		goto a
	}
	bj = bi & -1048576
	dX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dX != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	dY = 48
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	d0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(y)))
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(d1) < uint32(bk) {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)+968))
	if d2 != 0 {
		goto a
	}
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bn == -1 {
		goto aL
	}
	al = bn
aM:
	if uint32(bm) < uint32(al) {
		goto a
	}
	j = bl + 832
	d3 = 5
	d4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(d4+172)))
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+112))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+968))
	if d6 != 0 {
		goto l
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(bo)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(bm) | base.I64_extend_i32_u(al)<<32
	if d7 == bp {
		goto aN
	}
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(eo)
	ep = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if ep != 99 {
		goto l
	}
aO:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(d3))
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(eq)+68))
	er = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ar)+1260)), base.Ui32(int32(2))))
	es = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ar)+1276)), uint32(es))
	m.StepsLeft = b - 1
	Fn7353(m, ar)
	a = m.M
	b = m.StepsLeft
l:
	goto a
aH:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bg = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+172)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+968))
	if dT != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3511(m, dP+832)
	a = m.M
	b = m.StepsLeft
	switch bg {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if ak == 0 {
		goto h
	}
	J = ak
	goto aI
w:
	goto aS
m:
	ak = 0
	goto w
n:
	if I != 0 {
		ak = I
		goto w
	}
	if l0 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto m
aP:
	m.StepsLeft = b - 1
	dW = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	I = dW
	goto n
aR:
	m.StepsLeft = b - 1
	dV = Fn1064(m, bg, H)
	a = m.M
	b = m.StepsLeft
	I = dV
	goto n
aQ:
	m.StepsLeft = b - 1
	dU = Fn1063(m, H, 1)
	a = m.M
	b = m.StepsLeft
	I = dU
	goto n
aJ:
	base.MemoryCopy(m, J, ab, y)
	goto aK
aL:
	al = bk
	goto aM
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(d8)+68))
	if an != am {
		goto x
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(am)+112))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+968))
	if ea&-2 == 2 {
		goto x
	}
	eb = *(*int32)(unsafe.Add(a, uint32(an)+112))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(eb)+3668)) = uint8(bq)
	K = *(*int32)(unsafe.Add(a, uint32(an)+112))
	ec = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(K)+4020)), base.Ui32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(K)+944))
	if br == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)+940))
	bs = br << 2
	ap = bs - 4
	bt = 28
	if ap&bt != bt {
		goto aT
	}
	by = ao
aU:
	if uint32(ap) < 28 {
		goto y
	}
	f = by
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(ee)+2316)) = uint8(n)
	ef = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(ef)+2316)) = uint8(n)
	eg = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(eg)+2316)) = uint8(n)
	eh = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(eh)+2316)) = uint8(n)
	ei = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(ei)+2316)) = uint8(n)
	ej = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(ej)+2316)) = uint8(n)
	ek = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(ek)+2316)) = uint8(n)
	el = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(el)+2316)) = uint8(n)
	bz = f + 32
	if bz != ao+bs {
		f = bz
		goto aV
	}
y:
	em = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+4020)), base.Ui32(int32(1))))
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if en == 99 {
		goto aO
	}
	goto l
x:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	aq = ao
	bu = 0 - (int32(uint32(ap)>>2)+1)&7
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aq)))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(ed)+2316)) = uint8(bv)
	bw = aq + 4
	bx = bu + bv
	if bx != 0 {
		aq = bw
		bu = bx
		goto aW
	}
	by = bw
	goto aU
b:
	if s == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cM = base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b1+56))) = cM
	o = b1 + 16
	t = cM
	goto r
P:
	bT = base.I32_wrap_i64(B) & -2
	if as != 0 {
		goto aX
	}
	cK = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bT
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eP
	bY = 16
	if cK&-4294967296 == -523986010112 {
		goto aY
	}
	bZ = base.I32_wrap_i64(cK) + bY
aZ:
	cL = *(*int64)(unsafe.Add(a, uint32(bZ)+16))
	fo = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fo
	if cL&-4294967296 != -523986010112 {
		goto a0
	}
	b0 = 0
a1:
	m.StepsLeft = b - 1
	eQ = Fn11160(m, b0, c+48, 2, 56)
	a = m.M
	b = m.StepsLeft
	s = eQ
	goto b
O:
	bL = base.I32_wrap_i64(B) & -2
	if as != 0 {
		goto a2
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bL
	eI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eJ
	bQ = 16
	if cG&-4294967296 == -523986010112 {
		goto a3
	}
	bR = base.I32_wrap_i64(cG) + bQ
a4:
	cH = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	fm = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fm
	if cH&-4294967296 != -523986010112 {
		goto a5
	}
	bS = 0
a6:
	m.StepsLeft = b - 1
	eK = Fn11163(m, bS, c+32, 2, 57)
	a = m.M
	b = m.StepsLeft
	s = eK
	goto b
N:
	bD = base.I32_wrap_i64(B) & -2
	if as != 0 {
		goto a7
	}
	cC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bD
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eD
	bI = 16
	if cC&-4294967296 == -523986010112 {
		goto a8
	}
	bJ = base.I32_wrap_i64(cC) + bI
a9:
	cD = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	fk = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fk
	if cD&-4294967296 != -523986010112 {
		goto ba
	}
	bK = 0
bb:
	m.StepsLeft = b - 1
	eE = Fn11150(m, bK, c+16, 2, 56)
	a = m.M
	b = m.StepsLeft
	s = eE
	goto b
L:
	bC = base.I32_wrap_i64(cz)
	goto M
a7:
	cA = *(*int64)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		goto bc
	}
	bE = bD
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bE
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eA
	bF = 16
	if cA&-4294967296 == -523986010112 {
		goto be
	}
	bG = base.I32_wrap_i64(cA) + bF
bf:
	cB = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	fj = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	if cB&-4294967296 != -523986010112 {
		goto bg
	}
	bH = 0
bh:
	m.StepsLeft = b - 1
	eB = Fn11150(m, bH, c+8, 1, 55)
	a = m.M
	b = m.StepsLeft
	s = eB
	goto b
bc:
	bE = 0
	goto bd
be:
	bG = bF
	goto bf
bg:
	bH = base.I32_wrap_i64(cB)
	goto bh
a8:
	bJ = bI
	goto a9
ba:
	bK = base.I32_wrap_i64(cD)
	goto bb
a2:
	cE = *(*int64)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		goto bi
	}
	bM = bL
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bM
	eF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eG
	bN = 16
	if cE&-4294967296 == -523986010112 {
		goto bk
	}
	bO = base.I32_wrap_i64(cE) + bN
bl:
	cF = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	fl = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fl
	if cF&-4294967296 != -523986010112 {
		goto bm
	}
	bP = 0
bn:
	m.StepsLeft = b - 1
	eH = Fn11163(m, bP, c+24, 1, 55)
	a = m.M
	b = m.StepsLeft
	s = eH
	goto b
bi:
	bM = 0
	goto bj
bk:
	bO = bN
	goto bl
bm:
	bP = base.I32_wrap_i64(cF)
	goto bn
a3:
	bR = bQ
	goto a4
a5:
	bS = base.I32_wrap_i64(cH)
	goto a6
aX:
	cI = *(*int64)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		goto bo
	}
	bU = bT
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bU
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eM
	bV = 16
	if cI&-4294967296 == -523986010112 {
		goto bq
	}
	bW = base.I32_wrap_i64(cI) + bV
br:
	cJ = *(*int64)(unsafe.Add(a, uint32(bW)+16))
	fn = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fn
	if cJ&-4294967296 != -523986010112 {
		goto bs
	}
	bX = 0
bt:
	m.StepsLeft = b - 1
	eN = Fn11160(m, bX, c+40, 1, 55)
	a = m.M
	b = m.StepsLeft
	s = eN
	goto b
bo:
	bU = 0
	goto bp
bq:
	bW = bV
	goto br
bs:
	bX = base.I32_wrap_i64(cJ)
	goto bt
aY:
	bZ = bY
	goto aZ
a0:
	b0 = base.I32_wrap_i64(cL)
	goto a1
f:
	R = P
	S = 0
	T = Q
	goto g
E:
	if t&-4294967296 != -523986010112 {
		goto bu
	}
	aC = 0
bv:
	cS = *(*int64)(unsafe.Add(a, uint32(o)+24))
	if cS&-4294967296 != -523986010112 {
		goto bw
	}
	aD = 0
bx:
	cT = *(*int64)(unsafe.Add(a, uint32(o)+16))
	cf = 0
	if base.B2i32(cT&-4294967296 != -523986010112)&base.B2i32(base.B2i32(cT&1 == 0) == cf) == cf {
		goto by
	}
	ch = aD
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn369(m, aC)
	a = m.M
	b = m.StepsLeft
	if aF <= q {
		ch = aF
		goto bz
	}
	P = aF
	Q = ch
	goto f
D:
	if t&-4294967296 != -523986010112 {
		goto bA
	}
	k = 0
bB:
	cQ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	if cQ&-4294967296 != -523986010112 {
		goto bC
	}
	ax = 0
bD:
	cR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	b6 = 0
	if base.B2i32(cR&-4294967296 != -523986010112)&base.B2i32(base.B2i32(cR&1 == 0) == b6) == b6 {
		goto bE
	}
	cb = ax
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aA = Fn369(m, k)
	a = m.M
	b = m.StepsLeft
	if aA <= q {
		cb = aA
		goto bF
	}
	eV = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if eV != 0 {
		O = 1
		goto o
	}
	aB = 0
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+92)))
	if cc == aB {
		O = aB
		goto o
	}
	cd = (cc - 1) & 255
	ce = *(*int32)(unsafe.Add(a, uint32(k)+76))
	eW = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if uint32(eW) <= uint32(cd) {
		O = aB
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+cd))))
	O = base.B2i32(eY != 0)
o:
	R = aA
	S = O
	T = cb
	goto g
C:
	if t&-4294967296 != -523986010112 {
		goto bG
	}
	at = 0
bH:
	cO = *(*int64)(unsafe.Add(a, uint32(o)+24))
	if cO&-4294967296 != -523986010112 {
		goto bI
	}
	au = 0
bJ:
	cP = *(*int64)(unsafe.Add(a, uint32(o)+16))
	b3 = 0
	if base.B2i32(cP&-4294967296 != -523986010112)&base.B2i32(base.B2i32(cP&1 == 0) == b3) == b3 {
		goto bK
	}
	b5 = au
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aw = Fn369(m, at)
	a = m.M
	b = m.StepsLeft
	if aw <= q {
		b5 = aw
		goto bL
	}
	P = aw
	Q = b5
	goto f
A:
	b2 = base.I32_wrap_i64(cN)
	goto B
bG:
	at = base.I32_wrap_i64(t)
	goto bH
bI:
	au = base.I32_wrap_i64(cO)
	goto bJ
bK:
	b4 = au
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	av = Fn368(m, at)
	a = m.M
	b = m.StepsLeft
	if av <= q {
		b4 = av
		goto bM
	}
	P = av
	Q = b4
	goto f
bA:
	k = base.I32_wrap_i64(t)
	goto bB
bC:
	ax = base.I32_wrap_i64(cQ)
	goto bD
bE:
	b7 = ax
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn368(m, k)
	a = m.M
	b = m.StepsLeft
	if ay <= q {
		b7 = ay
		goto bN
	}
	eR = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if eR != 0 {
		N = 1
		goto p
	}
	az = 0
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+92)))
	if b8 == az {
		N = az
		goto p
	}
	b9 = (b8 - 1) & 255
	ca = *(*int32)(unsafe.Add(a, uint32(k)+76))
	eS = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if uint32(eS) <= uint32(b9) {
		N = az
		goto p
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+b9))))
	N = base.B2i32(eU != 0)
p:
	R = ay
	S = N
	T = b7
	goto g
bu:
	aC = base.I32_wrap_i64(t)
	goto bv
bw:
	aD = base.I32_wrap_i64(cS)
	goto bx
by:
	cg = aD
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn368(m, aC)
	a = m.M
	b = m.StepsLeft
	if aE <= q {
		cg = aE
		goto bO
	}
	P = aE
	Q = cg
	goto f
F:
	e0 = m.G1
	cl = ck - 3
	aH = 24
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cW = *(*int64)(unsafe.Add(a, uint32(e1+aH)))
	if uint64(cW) < 18446743571198377984 {
		goto c
	}
	A = base.I32_wrap_i64(cW)
	U = A & -1048576
	e2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if e2 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U)+32))
	e3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)+8))))
	if e3 == 0 {
		goto c
	}
	e4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(e4)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if e5 == 1 {
		goto bQ
	}
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn3508(m, e9, A, fb)
	a = m.M
	b = m.StepsLeft
c:
	cm = cl - 1
	if cm != 0 {
		cl = cm
		aH = aH + 8
		goto bP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cn = fc - 16
	goto G
bQ:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	e8 = *(*int32)(unsafe.Add(a, uint32(e0+172)))
	if e7 != e8 {
		goto c
	}
	goto bR
H:
	cY = cX
	goto I
J:
	cZ = cX
	goto K
}
func Fn7805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, df, c, x, n, aI, bo, bp, bq, br, bs, G, bt, aa, f, bu int32
	var ab, bv, ac, bw, bx, aJ, dg, by, dh, bz, di, dj, dk, bA, aK, dl int32
	var bB, bC, dm, dn, do, dp, aL, dq, aM, am, bD, dr, bE, bF, ds, dt int32
	var bG, bH, R, du, dv, aN, an, bI, ao, aO, dw, H, bJ, aP, dx, ap int32
	var aQ, bK, bL, bM, dy, dz, bN, dA, dB, dC, dD, dE, dF, dG, p, bO int32
	var aR, dH, dI, dJ, I, bP, q, bQ, d, dK, g, ad, aq, ar, bR, bS int32
	var h, bT, bU, bV, bW, bX, dL, dM, bY, bZ, b0, b1, aS, dN, aT, b2 int32
	var aU, b3, aV, b4, aW, aX, b5, dO, b6, r, dP, dQ, b7, dR, dS, dT int32
	var dU, A, ae, B, dV, b8, dW, dX, b9, ca, e, i, cb, cc, cd, ce int32
	var cf, dY, dZ, cg, ch, ci, cj, aY, d0, aZ, ck, a0, cl, a1, cm, a2 int32
	var d1, cn, co, d2, cp, d3, cq, d4, a3, d5, a4, d6, cr, d7, d8, S int32
	var s, cs, ct, d9, cu, t, ea, as, C, l, cv, at, au, eb, J, cw int32
	var a5, ec, av, a6, cx, cy, cz, ed, ee, cA, ef, eg, eh, ei, ej, ek int32
	var el, K, T, u, y, cB, D, em, cC, aw, o, cD, ax, a7, en, L int32
	var cE, a8, eo, ay, a9, cF, cG, cH, ep, eq, cI, er, es, et, eu, ev int32
	var ew, ex, ey, cJ, ez, eA, cK, eB, af, ba, N, bb, U, cL, V, cM int32
	var az, ag, eC, eD, cN, cO, j, ah, W, X, Y, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, eE, cP, eF, eG, eH, cQ, cR, eI, cS, eJ, eK int32
	var cT, cU, O, v, Z, eL, cV, eM, eN, eO, cW, eP, eQ, cX, bm, ai int32
	var eR, eS, eT, eU, cY, w, eV, eW, cZ, eX, eY, eZ, c0, e0, e1, z int32
	var e2, c1, e3, e4, aA, c2, e5, c3, c4, e6, e7, c5, E int32
	var bn, c6, e8, F, e9, aj, ak, c7, c8, c9, da, db, dc, dd, de, k float64
	var P, Q float64
	var aB, aC, aD, aE, aF, aG, aH, fa, fb int64
	al = 0
	df = m.G0
	c = df - 144
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if n == al {
		goto Q
	}
	aI = x & 384
	if aI == 0 {
		G = 8519562
		goto e
	}
	if x&1 == 0 {
		G = 8399302
		goto e
	}
	bo = n & 255
	if uint32(bo-5) < 11 {
		goto v
	}
	switch bo - 1 {
	case 0, 2:
		goto v
	case 1, 3:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8602766
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 144
	m.StepsLeft = b
	return E
g:
	c5 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 759, c5, 1)
	a = m.M
	b = m.StepsLeft
	E = c5
	goto c
h:
	fa = *(*int64)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e7
	fb = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fb
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = fa
	E = 1
	goto c
w:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(R)
	if bH == R {
		goto x
	}
	m.StepsLeft = b - 1
	du = Fn7799(m, l0, n, l2, c+88)
	a = m.M
	b = m.StepsLeft
	if du != 0 {
		goto x
	}
	E = 0
	goto c
S:
	bH = x & 8196
	goto w
T:
	bt = c + 112
	aa = m.G0
	f = aa + -64
	m.G0 = f
	bn = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu&256 == 0 {
		goto U
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bv = 1
	ac = int32(uint32(ab) >> (uint(bv) % 32))
	bw = ab & bv
	bx = 0
	if base.B2i32(bw == bx)&base.B2i32(4294967283 < uint32(ac-13)) == bx {
		goto V
	}
	bA = 0
	c6 = base.F64_convert_i32_u(ac)
	if base.B2i32(bu&128 == bA)|base.F64_eq(c6, bn) == bA {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(bt))) = c6
X:
	aL = 1
y:
	m.G0 = f - -64
	if aL == 0 {
		goto z
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if dq&32 != 0 {
		goto Y
	}
	F = float64(1972)
Z:
	aM = 0
	if base.B2i32(base.F64_ge(F, float64(-2.147483648e+09)) == aM)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(F)&9223372036854775807))|(base.B2i32(base.F64_le(F, float64(2.147483647e+09)) == aM)|base.F64_ne(F, base.F64_trunc(F))) == aM {
		am = base.I32_trunc_sat_f64_s(F)
		goto aa
	}
	m.StepsLeft = b - 1
	e9 = Fn578(m, F, float64(400))
	a = m.M
	b = m.StepsLeft
	am = base.I32_trunc_sat_f64_s(e9)
aa:
	aj = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	ak = *(*float64)(unsafe.Add(a, uint32(c)+112))
	if l3 == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	dt = Fn7798(m, l0, base.F64_convert_i32_s(am), ak, aj)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto z
	}
	bG = base.I32_trunc_sat_f64_s(ak)
	de = aj
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1972
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = base.I32_trunc_sat_f64_s(de)
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn11038(m, l0, 745, c, 1)
	a = m.M
	b = m.StepsLeft
	E = 0
	goto c
Q:
	if x&1 == 0 {
		G = 8399302
		goto e
	}
	if x&384 != 0 {
		goto T
	}
	G = 8488334
	goto e
v:
	bp = 2
	bq = x & bp
	if int32(uint32(bq)>>1) != int32(uint32(x&4)>>(uint(bp)%32)) {
		goto ad
	}
	bs = x & 8196
	if bs|base.B2i32(aI == 256) != 0 {
		bH = bs
		goto w
	}
	G = 8464920
	goto e
R:
	if x&8192|base.B2i32(aI == 256) != 0 {
		goto S
	}
	G = 8464644
	goto e
ad:
	if bq != 0 {
		goto ae
	}
	br = 8536996
af:
	G = br
	goto e
ae:
	br = 8464920
	goto af
z:
	E = al
	goto c
U:
	*(*float64)(unsafe.Add(a, uint32(bt))) = bn
	goto X
V:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aJ)
	dg = 77
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(dg)
	if bw != 0 {
		goto ag
	}
	by = aJ
ah:
	*(*uint8)(unsafe.Add(a, uint32(f)+35)) = uint8(by)
	dh = base.I32_rem_u_s(ac, int32(10))
	bz = 48
	di = dh | bz
	*(*uint8)(unsafe.Add(a, uint32(f)+34)) = uint8(di)
	dj = base.I32_div_u_s(ab, int32(20))
	dk = dj + bz
	*(*uint8)(unsafe.Add(a, uint32(f)+33)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + -32
	m.StepsLeft = b - 1
	Fn1071(m, l0, 747, f)
	a = m.M
	b = m.StepsLeft
	aL = aJ
	goto y
ag:
	by = 76
	goto ah
W:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aB
	aK = 0
	m.StepsLeft = b - 1
	dl = Fn1788(m, aa+-32, bn, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dl
	*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(aK)
	if uint32(ab) < 20 {
		goto ai
	}
	bB = ac + 246
aj:
	bC = 48
	dm = bB | bC
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(dm)
	dn = base.I32_div_u_s(ab, int32(20))
	do = dn + bC
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(do)
	dp = 77
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa + -37
	m.StepsLeft = b - 1
	Fn1071(m, l0, 751, aa+-48)
	a = m.M
	b = m.StepsLeft
	aL = aK
	goto y
ai:
	bB = ac
	goto aj
Y:
	e8 = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	F = e8
	goto Z
ab:
	c7 = float64(1)
	c8 = float64(12)
	if base.F64_gt(ak, c8) != 0 {
		goto ak
	}
	c9 = ak
al:
	if base.F64_lt(ak, float64(1)) != 0 {
		goto am
	}
	da = c9
an:
	bD = base.I32_trunc_sat_f64_s(da)
	dr = base.I32_rem_s(am, int32(100))
	if dr != 0 {
		goto ao
	}
	bE = 15
ap:
	if bE&am != 0 {
		goto aq
	}
	bF = 25534637
ar:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bF))))
	db = base.F64_convert_i32_u(ds)
	if base.F64_gt(aj, db) != 0 {
		goto as
	}
	dc = aj
at:
	if base.F64_lt(aj, float64(1)) != 0 {
		goto au
	}
	dd = dc
av:
	bG = bD
	de = dd
	goto ac
ak:
	c9 = c8
	goto al
am:
	da = c7
	goto an
ao:
	bE = 3
	goto ap
aq:
	bF = 25534624
	goto ar
as:
	dc = db
	goto at
au:
	dd = c7
	goto av
x:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	m.StepsLeft = b - 1
	dv = Fn7800(m, l0, n, l2, l3, c+80)
	a = m.M
	b = m.StepsLeft
	if dv != 0 {
		goto aw
	}
ax:
	E = 0
	goto c
A:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(aA+271820) < 547580 {
		goto h
	}
	if aA < 0 {
		goto ay
	}
	if aA != 275760 {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if c3 == 9 {
		goto az
	}
	c4 = base.B2i32(c3 < 10)
aA:
	if c4 != 0 {
		goto h
	}
	goto g
aB:
	if z != 0 {
		goto A
	}
	E = 0
	goto c
aw:
	k = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	aN = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807))|base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == aN)|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == aN)|base.F64_ne(k, base.F64_trunc(k))) == aN {
		goto aC
	}
	an = 0
aD:
	bI = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[62])))
	if base.B2i32(0 < an)&base.B2i32(an <= bI) != 0 {
		p = an
		goto B
	}
	if l3 != 1 {
		p = bI
		goto B
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aC
	ao = c + 112
	aO = 0
	dw = m.G0
	H = dw - 16
	m.G0 = H
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == aO)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == aO)|base.F64_ne(k, base.F64_trunc(k))) == aO {
		goto aE
	}
	dB = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dB&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	dC = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	dD = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(dD)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
C:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ao
	m.StepsLeft = b - 1
	Fn10886(m, k, H+4)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(dE+dF))) = uint8(dG)
aF:
	m.G0 = H + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8399302
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+16, 1)
	a = m.M
	b = m.StepsLeft
	E = 0
	goto c
B:
	bO = 2
	aR = *(*int32)(unsafe.Add(a, uint32(n<<(uint(bO)%32))+uint32(_consts[70])))
	dH = *(*int32)(unsafe.Add(a, uint32(aR<<(uint(bO)%32))+uint32(_consts[71])))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[72]))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[73]))))
	m.StepsLeft = b - 1
	I = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	an = base.I32_trunc_sat_f64_s(k)
	goto aD
aE:
	bJ = c + 143
	aP = base.I32_trunc_sat_f64_s(k)
	if 0 <= aP {
		goto aH
	}
	dx = 45
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(dx)
	ap = 0 - aP
	aQ = c + 113
aI:
	bK = bJ - aQ
	if bK <= 9 {
		goto aJ
	}
aK:
	m.StepsLeft = b - 1
	dz = Fn622(m, aQ, ap)
	a = m.M
	b = m.StepsLeft
	bN = dz
aL:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(dA)
	goto aF
aH:
	ap = aP
	aQ = ao
	goto aI
aJ:
	bL = 1
	bM = int32(uint32((32-base.I32_clz(ap|bL))*1233) >> 12)
	dy = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[74])))
	if bK < bM-base.B2i32(uint32(ap) < uint32(dy))+bL {
		bN = bJ
		goto aL
	}
	goto aK
aM:
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if dK&8196 != 0 {
		goto aN
	}
	h = c + 112
	switch n {
	case 0, 1, 7, 13, 15:
		goto aO
	case 2, 4:
		goto aP
	case 3, 5, 6:
		goto aQ
	case 8:
		goto aR
	case 9:
		goto aS
	case 10, 11:
		goto aT
	case 12:
		goto p
	case 14:
		goto aU
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bQ = 4
	m.StepsLeft = b - 1
	Fn193(m, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = dH
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bP
	*(*uint8)(unsafe.Add(a, uint32(I)+9)) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	m.StepsLeft = b - 1
	q = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if q == bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	goto aM
d:
	if q == 0 {
		goto aB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = 1
	e3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e2))), base.Ui32(c1)))
	if e3 == c1 {
		goto aW
	}
aX:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto A
	}
	goto ax
D:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c0 = 1
	e0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eZ))), base.Ui32(c0)))
	if e0 == c0 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	z = aw
	goto d
E:
	eW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cZ = 1
	eX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eW))), base.Ui32(cZ)))
	if eX == cZ {
		goto a0
	}
a1:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	z = Z
	goto d
i:
	z = 0
	goto d
q:
	switch n&255 - 2 {
	case 0, 2:
		goto a2
	default:
		as = s
	}
r:
	C = al
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	cv = l >> 31
	if 300001 <= uint32(l^cv-cv) {
		goto a4
	}
	K = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	T = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	cB = 255
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	m.StepsLeft = b - 1
	Fn362(m, c+112, l, y&cB, D&cB, q)
	a = m.M
	b = m.StepsLeft
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if em == 0 {
		goto a5
	}
	aw = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if o == aw {
		z = aw
		goto d
	}
	cD = u >> 31
	if 300001 <= uint32(u^cD-cD) {
		goto a6
	}
	cK = 255
	m.StepsLeft = b - 1
	Fn362(m, c+112, u, K&cK, T&cK, q)
	a = m.M
	b = m.StepsLeft
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if eB == 0 {
		goto a7
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if af == 0 {
		goto D
	}
	ba = 1
	N = 0
	m.StepsLeft = b - 1
	bb = Fn11149(m, o, 24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	U = Fn11149(m, af, 24)
	a = m.M
	b = m.StepsLeft
	if y == K {
		goto a8
	}
	cL = base.B2i32(K < y)
a9:
	if l == u {
		goto ba
	}
	V = base.B2i32(u < l)
bb:
	if V != 0 {
		goto bc
	}
	cM = base.B2i32(bb <= U)
bd:
	if cM != 1 {
		v = N
		Z = ba
		goto n
	}
	if V != 0 {
		goto be
	}
	az = 1
bf:
	ag = bb
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if eC == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	eD = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto F
	}
	v = N
	Z = 0
n:
	eL = *(*int32)(unsafe.Add(a, uint32(af)+16))
	cV = 1
	eM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eL))), base.Ui32(cV)))
	if eM == cV {
		goto bh
	}
bi:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cW = 1
	eP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eO))), base.Ui32(cW)))
	if eP == cW {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto bl
	}
	if v == 0 {
		goto bm
	}
	bm = c + 68
	m.StepsLeft = b - 1
	ai = Fn366(m, v)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, uint32(ai)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+5)))
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(bm))) = eR
	if ai != 0 {
		goto bn
	}
bo:
	goto E
o:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if dT&1 == 0 {
		goto bp
	}
	e = d
bq:
	if l3 != 0 {
		a4 = p
		goto s
	}
	i = c + 112
	switch n {
	case 0, 1, 7, 13, 15:
		goto br
	case 2, 4:
		goto bs
	case 3, 5, 6:
		goto bt
	case 8:
		goto bu
	case 9:
		goto bv
	case 10, 11:
		goto bw
	case 12:
		goto t
	case 14:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 753, 0, 1)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = 1
	dR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dQ))), base.Ui32(b7)))
	if dR == b7 {
		goto by
	}
bz:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	z = al
	goto d
bA:
	if uint32(bR) < 14 {
		goto o
	}
	goto j
aN:
	m.StepsLeft = b - 1
	g = Fn7801(m, l0, n, q, c+88, c+80, p, l2, l3)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ad = Fn366(m, g)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(ad)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if ad != 0 {
		goto bB
	}
bC:
	if uint32(aq+271820) < 547580 {
		goto o
	}
	if aq < 0 {
		goto bD
	}
	if aq != 275760 {
		goto j
	}
	if ar == 9 {
		goto bA
	}
	bS = base.B2i32(uint32(ar) < 10)
bE:
	if bS == 0 {
		goto j
	}
	goto o
bB:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto bC
bF:
	if 18 < uint32(bR) {
		goto o
	}
	goto j
bD:
	if aq != -271821 {
		goto j
	}
	if ar == 4 {
		goto bF
	}
	bS = base.B2i32(3 < uint32(ar))
	goto bE
a:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if l3 == 0 {
		goto bG
	}
	if p <= aX {
		S = p
		s = d
		goto q
	}
	dO = m.G0
	b6 = 48
	r = dO - b6
	m.G0 = r
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aD
	m.StepsLeft = b - 1
	dP = Fn1788(m, r+16, base.F64_convert_i32_u(p), 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(r))) = 8399302
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, r)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + b6
	goto i
p:
	*(*int64)(unsafe.Add(a, uint32(h))) = 128849018909
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(h))) = 128849018910
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(h))) = 128849018909
	goto a
aU:
	b4 = 13
	if b4 < d {
		goto bH
	}
	aW = d
bI:
	if aW <= 6 {
		goto bJ
	}
	if uint32(aW) <= 11 {
		goto k
	}
	goto p
aT:
	b3 = 13
	if b3 < d {
		goto bK
	}
	aV = d
bL:
	if aV&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 29
	if aV <= 11 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 30
	goto a
aS:
	b2 = 13
	if b2 < d {
		goto bN
	}
	aU = d
bO:
	if aU == 1 {
		goto bP
	}
	if aU <= 6 {
		goto bQ
	}
	goto k
aR:
	aS = 13
	dN = base.B2i32(aS < d)
	if aS < d {
		goto bR
	}
	aT = d
bS:
	if aT&-2 == 2 {
		goto p
	}
	if dN|aT&1 != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 124554051613
	goto a
aQ:
	b0 = 13
	if b0 < d {
		goto bT
	}
	b1 = d
bU:
	if b1 <= 12 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 25769803781
	goto a
aO:
	bT = 31
	bU = 13
	if bU < d {
		goto bV
	}
	bV = d
bW:
	bW = bV - 2
	if uint32(bW) <= 9 {
		goto bX
	}
	bY = bT
	bZ = bT
bY:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	goto a
bV:
	bV = d - bU
	goto bW
bX:
	bX = bW << 2
	dL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[81])))
	dM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[82])))
	bY = dM
	bZ = dL
	goto bY
bT:
	b1 = d - b0
	goto bU
bR:
	aT = d - aS
	goto bS
bN:
	aU = d - b2
	goto bO
bP:
	*(*int64)(unsafe.Add(a, uint32(h))) = 133143986206
	goto a
bQ:
	*(*int64)(unsafe.Add(a, uint32(h))) = 133143986207
	goto a
bK:
	aV = d - b3
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 29
	goto a
bH:
	aW = d - b4
	goto bI
bJ:
	*(*int64)(unsafe.Add(a, uint32(h))) = 133143986207
	goto a
bG:
	if aX < p {
		goto bZ
	}
	b5 = p
b0:
	S = b5
	s = d
	goto q
bZ:
	b5 = aX
	goto b0
by:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn349(m, dS)
	a = m.M
	b = m.StepsLeft
	goto bz
bp:
	dU = m.G0
	A = dU - 48
	m.G0 = A
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+44)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = ae
	B = A + 12
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 40
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, g, B)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	b9 = 48
	m.G0 = A + b9
	if 3 < uint32(dV) {
		goto b1
	}
	ca = 0
b2:
	e = (dW-b9)&255 + ca + (dX-48)&255*10
	goto bq
b1:
	ca = 13
	goto b2
s:
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cr = 1
	d7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d6))), base.Ui32(cr)))
	if d7 == cr {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	S = a4
	s = e
	goto q
b:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if p <= d1 {
		a4 = p
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+8)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if co != d2 {
		goto G
	}
	cp = 9
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cn+cp))))
	cq = int32(1) << (uint(co) % 32)
	if cq&63669 != 0 {
		a3 = cp
		goto H
	}
	if cq&1610 != 0 {
		goto b5
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if d3 != d4 {
		goto G
	}
	a3 = 13
H:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+a3))))
	a4 = d5
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(i))) = 128849018909
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(i))) = 128849018910
	goto b
bs:
	*(*int64)(unsafe.Add(a, uint32(i))) = 128849018909
	goto b
bx:
	cm = 13
	if cm < e {
		goto b6
	}
	a2 = e
b7:
	if a2 <= 6 {
		goto b8
	}
	if uint32(a2) <= 11 {
		goto l
	}
	goto t
bw:
	cl = 13
	if cl < e {
		goto b9
	}
	a1 = e
ca:
	if a1&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 29
	if a1 <= 11 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 30
	goto b
bv:
	ck = 13
	if ck < e {
		goto cc
	}
	a0 = e
cd:
	if a0 == 1 {
		goto ce
	}
	if a0 <= 6 {
		goto cf
	}
	goto l
bu:
	aY = 13
	d0 = base.B2i32(aY < e)
	if aY < e {
		goto cg
	}
	aZ = e
ch:
	if aZ&-2 == 2 {
		goto t
	}
	if d0|aZ&1 != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 124554051613
	goto b
bt:
	ci = 13
	if ci < e {
		goto ci
	}
	cj = e
cj:
	if cj <= 12 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 25769803781
	goto b
br:
	cb = 31
	cc = 13
	if cc < e {
		goto ck
	}
	cd = e
cl:
	ce = cd - 2
	if uint32(ce) <= 9 {
		goto cm
	}
	cg = cb
	ch = cb
cn:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	goto b
ck:
	cd = e - cc
	goto cl
cm:
	cf = ce << 2
	dY = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[81])))
	dZ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[82])))
	cg = dZ
	ch = dY
	goto cn
ci:
	cj = e - ci
	goto cj
cg:
	aZ = e - aY
	goto ch
cc:
	a0 = e - ck
	goto cd
ce:
	*(*int64)(unsafe.Add(a, uint32(i))) = 133143986206
	goto b
cf:
	*(*int64)(unsafe.Add(a, uint32(i))) = 133143986207
	goto b
b9:
	a1 = e - cl
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 29
	goto b
b6:
	a2 = e - cm
	goto b7
b8:
	*(*int64)(unsafe.Add(a, uint32(i))) = 133143986207
	goto b
G:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	a3 = 13
	goto H
b3:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn349(m, d8)
	a = m.M
	b = m.StepsLeft
	goto b4
a2:
	if S <= 29 {
		goto co
	}
	if 25 < uint32(s) {
		goto m
	}
	ct = int32(1) << (uint(s) % 32)
	if ct&2039806 != 0 {
		as = s
		goto r
	}
	if ct&65060864 == 0 {
		goto m
	}
cp:
	if l3 == 1 {
		goto cq
	}
	as = s - 13
	goto r
co:
	if 25 < uint32(s) {
		goto m
	}
	cs = int32(1) << (uint(s) % 32)
	if cs&33529854 != 0 {
		as = s
		goto r
	}
	if cs&33570816 != 0 {
		goto cp
	}
	goto m
cq:
	d9 = m.G0
	cu = 48
	t = d9 - cu
	m.G0 = t
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aE
	m.StepsLeft = b - 1
	ea = Fn1788(m, t+16, base.F64_convert_i32_s(S), 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(t))) = 8399302
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, t)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + cu
	goto i
cr:
	eU = m.G0
	cY = 48
	w = eU - cY
	m.G0 = w
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aH
	m.StepsLeft = b - 1
	eV = Fn1788(m, w+16, base.F64_convert_i32_s(S), 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(w))) = 8399302
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + cY
	goto i
bl:
	if v != 0 {
		goto E
	}
	goto i
a4:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aF
	at = 0
	au = c + 112
	P = base.F64_convert_i32_s(l)
	eb = m.G0
	J = eb - 16
	m.G0 = J
	if base.B2i32(base.F64_ge(P, float64(-2.147483648e+09)) == at)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(P)&9223372036854775807))|(base.B2i32(base.F64_le(P, float64(2.147483647e+09)) == at)|base.F64_ne(P, base.F64_trunc(P))) == at {
		goto cs
	}
	eg = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if eg&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	eh = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	ei = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(ei)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
I:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = au
	m.StepsLeft = b - 1
	Fn10886(m, P, J+4)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(J)+4))
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(ej+ek))) = uint8(el)
ct:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+32, 1)
	a = m.M
	b = m.StepsLeft
	z = at
	goto d
cs:
	cw = c + 143
	a5 = base.I32_trunc_sat_f64_s(P)
	if 0 <= a5 {
		goto cu
	}
	ec = 45
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(ec)
	av = 0 - a5
	a6 = c + 113
cv:
	cx = cw - a6
	if cx <= 9 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	ee = Fn622(m, a6, av)
	a = m.M
	b = m.StepsLeft
	cA = ee
cy:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(ef)
	goto ct
cu:
	av = a5
	a6 = au
	goto cv
cw:
	cy = 1
	cz = int32(uint32((32-base.I32_clz(av|cy))*1233) >> 12)
	ed = *(*int32)(unsafe.Add(a, uint32(cz<<2)+uint32(_consts[74])))
	if cx < cz-base.B2i32(uint32(av) < uint32(ed))+cy {
		cA = cw
		goto cy
	}
	goto cx
a5:
	cC = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, cC, 1)
	a = m.M
	b = m.StepsLeft
	z = cC
	goto d
a6:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aG
	ax = c + 112
	Q = base.F64_convert_i32_s(u)
	a7 = 0
	en = m.G0
	L = en - 16
	m.G0 = L
	if base.B2i32(base.F64_ge(Q, float64(-2.147483648e+09)) == a7)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(Q)&9223372036854775807))|(base.B2i32(base.F64_le(Q, float64(2.147483647e+09)) == a7)|base.F64_ne(Q, base.F64_trunc(Q))) == a7 {
		goto cz
	}
	es = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if es&1 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	et = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	eu = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(eu)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
J:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ax
	m.StepsLeft = b - 1
	Fn10886(m, Q, L+4)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(ev+ew))) = uint8(ex)
cA:
	m.G0 = L + 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+48, 1)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cJ = 1
	ez = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ey))), base.Ui32(cJ)))
	if ez == cJ {
		goto cB
	}
cC:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	z = aw
	goto d
cz:
	cE = c + 143
	a8 = base.I32_trunc_sat_f64_s(Q)
	if 0 <= a8 {
		goto cD
	}
	eo = 45
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(eo)
	ay = 0 - a8
	a9 = c + 113
cE:
	cF = cE - a9
	if cF <= 9 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	eq = Fn622(m, a9, ay)
	a = m.M
	b = m.StepsLeft
	cI = eq
cH:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(er)
	goto cA
cD:
	ay = a8
	a9 = ax
	goto cE
cF:
	cG = 1
	cH = int32(uint32((32-base.I32_clz(ay|cG))*1233) >> 12)
	ep = *(*int32)(unsafe.Add(a, uint32(cH<<2)+uint32(_consts[74])))
	if cF < cH-base.B2i32(uint32(ay) < uint32(ep))+cG {
		cI = cE
		goto cH
	}
	goto cG
cB:
	eA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn349(m, eA)
	a = m.M
	b = m.StepsLeft
	goto cC
a7:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto D
a8:
	cL = base.B2i32(T < D)
	goto a9
ba:
	V = cL
	goto bb
bc:
	cM = base.B2i32(U <= bb)
	goto bd
be:
	az = -1
	goto bf
f:
	v = O
	Z = base.B2i32(cO == 0)
	goto n
cI:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, 0, 1)
	a = m.M
	b = m.StepsLeft
	O = N
	goto f
F:
	cN = 0
	m.StepsLeft = b - 1
	Fn7808(m, c+112, n, q, cN, ag, as, S)
	a = m.M
	b = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if cO == cN {
		goto cJ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	switch eH - 1 {
	case 0, 2:
		goto cK
	default:
	}
	goto cI
K:
	ag = ag + az
	goto bg
L:
	if j != 0 {
		goto cL
	}
cM:
	cT = ag + az
	if V != 0 {
		goto cN
	}
	cU = base.B2i32(cT <= U)
cO:
	if cU == 0 {
		v = N
		Z = ba
		goto n
	}
	goto K
cJ:
	j = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	ah = Fn366(m, j)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(ah)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if ah != 0 {
		goto cP
	}
cQ:
	if V != 0 {
		goto cR
	}
	if W != l {
		bg = base.B2i32(W < l)
		goto M
	}
	if y != X {
		bg = base.B2i32(X < y)
		goto M
	}
	if Y == D {
		goto cS
	}
	bg = base.B2i32(Y < D)
M:
	if bg != 0 {
		goto L
	}
	bh = Y
	bi = W
	bj = X
cT:
	if bi == u {
		goto cU
	}
	bl = base.B2i32(u < bi)
N:
	if bl != 0 {
		goto O
	}
	O = j
	goto f
cP:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto cQ
O:
	if j == 0 {
		O = N
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cP = 1
	eF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eE))), base.Ui32(cP)))
	if eF == cP {
		goto cV
	}
cW:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	O = N
	goto f
cU:
	if bj != K {
		bl = base.B2i32(K < bj)
		goto N
	}
	if bh == T {
		goto cX
	}
	bl = base.B2i32(T < bh)
	goto N
u:
	if bk != 0 {
		goto O
	}
	O = j
	goto f
cY:
	if bf != K {
		bk = base.B2i32(bf < K)
		goto u
	}
	if bd == T {
		goto cZ
	}
	bk = base.B2i32(bd < T)
	goto u
cR:
	if W != l {
		bc = base.B2i32(l < W)
		goto P
	}
	if y != X {
		bc = base.B2i32(y < X)
		goto P
	}
	if Y == D {
		goto c0
	}
	bc = base.B2i32(D < Y)
P:
	if bc != 0 {
		goto L
	}
	bd = Y
	be = W
	bf = X
c1:
	if be == u {
		goto cY
	}
	bk = base.B2i32(be < u)
	goto u
c0:
	bd = D
	be = l
	bf = y
	goto c1
cS:
	bh = D
	bi = l
	bj = y
	goto cT
cZ:
	O = j
	goto f
cX:
	O = j
	goto f
cV:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn349(m, eG)
	a = m.M
	b = m.StepsLeft
	goto cW
cK:
	cQ = ag + az
	if V != 0 {
		goto c2
	}
	cR = base.B2i32(cQ <= U)
c3:
	if cR == 1 {
		goto K
	}
	v = N
	Z = ba
	goto n
c2:
	cR = base.B2i32(U <= cQ)
	goto c3
cL:
	eI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cS = 1
	eJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eI))), base.Ui32(cS)))
	if eJ == cS {
		goto c4
	}
c5:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto cM
c4:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn349(m, eK)
	a = m.M
	b = m.StepsLeft
	goto c5
cN:
	cU = base.B2i32(U <= cT)
	goto cO
bh:
	eN = *(*int32)(unsafe.Add(a, uint32(af)+16))
	m.StepsLeft = b - 1
	Fn349(m, eN)
	a = m.M
	b = m.StepsLeft
	goto bi
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn349(m, eQ)
	a = m.M
	b = m.StepsLeft
	goto bk
bm:
	cX = C + 24
	if cX == 72 {
		goto cr
	}
	C = cX
	goto a3
bn:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto bo
a0:
	eY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	Fn349(m, eY)
	a = m.M
	b = m.StepsLeft
	goto a1
aY:
	e1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn349(m, e1)
	a = m.M
	b = m.StepsLeft
	goto aZ
aW:
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn349(m, e4)
	a = m.M
	b = m.StepsLeft
	goto aX
az:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 14 <= e6 {
		goto g
	}
	goto h
ay:
	if aA != -271821 {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if c2 != 4 {
		goto c6
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if e5 <= 18 {
		goto g
	}
	goto h
c6:
	c4 = base.B2i32(3 < c2)
	goto aA
}
func Fn7893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, ec, c, g, bH, ed, h, bI, ai, s, ee, aU, ef, T, i, t int32
	var bJ, eg, D, bK, aV, eh, aj, aW, bL, bM, bN, ei, ej, aX, ek, el int32
	var em, en, bO, eo, ep, bP, eq, bQ, j, bR, E, er, es, et, eu, bS int32
	var ev, ew, ex, ey, ez, bT, aY, ak, bU, bV, bW, aZ, a0, eA, bX, a1 int32
	var bY, al, eB, eC, eD, bZ, eE, eF, eG, eH, b0, eI, eJ, eK, U, k int32
	var u, b1, eL, F, b2, a2, eM, am, a3, b3, b4, b5, eN, eO, a4, eP int32
	var eQ, eR, eS, b6, eT, eU, b7, eV, b8, l, b9, G, eW, eX, eY, eZ int32
	var ca, e0, e1, e2, e3, e4, cb, a5, an, cc, cd, ce, a6, a7, e5, cf int32
	var a8, cg, ao, e6, e7, e8, ch, e9, fa, fb, fc, ci, fd, fe, ff, V int32
	var n, v, cj, fg, H, ck, a9, fh, ap, ba, cl, cm, cn, fi, fj, bb int32
	var fk, fl, fm, fn, co, fo, fp, cp, fq, cq, o, cr, I, fr, fs, ft int32
	var fu, cs, fv, fw, fx, fy, fz, ct, bc, aq, cu, cv, cw, bd, be, fA int32
	var cx, bf, cy, ar, fB, fC, fD, cz, fE, fF, fG, fH, cA, fI, fJ, fK int32
	var W, p, w, cB, fL, J, cC, bg, fM, as, bh, cD, cE, cF, fN, fO int32
	var bi, fP, fQ, fR, fS, cG, fT, fU, cH, fV, cI, q, cJ, K, fW, fX int32
	var fY, fZ, cK, f0, f1, f2, f3, f4, cL, bj, at, cM, cN, cO, bk, bl int32
	var f5, cP, bm, cQ, au, f6, f7, f8, cR, f9, ga, gb, gc, cS, gd, ge int32
	var gf, av, cT, cU, A, gg, cV, cW, aw, gh, gi, gj, cX, gk, gl, gm int32
	var cY, gn, gp, gq, cZ, bn, c0, ax, gr, gs, gt, c1, gu, gv, gw, gx int32
	var c2, gy, gz, gA, Y, f, x, c3, gB, L, c4, bo, gC, ay, bp, c5 int32
	var c6, c7, gD, gE, bq, gF, gG, gH, gI, c8, gJ, gK, c9, gL, da, r int32
	var db, N, gM, gN, gO, gP, dc, gQ, gR, gS, gT, gU, dd, br, az, de int32
	var df, dg, bs, bt, gV, dh, bu, gW, di, dj, aA, gX, gY, gZ, dk, g0 int32
	var g1, g2, dl, g3, g4, g5, dm, bv, dn, y, g6, do, B, dp, g7, g8 int32
	var g9, dq, dr, aB, ha, hb, hc, ds, hd, he, hf, dt, hg, hh, hi, du int32
	var bw, bx, d, hj, dv, C, dw, hk, hl, dx, aC, dy, aD, hm, hn, ho int32
	var dz, hp, hq, hr, hs, dA, ht, hu, hv, dB, by, aE, Z, dC, dD, dE int32
	var hw, hx, hy, dF, hz, hA, hB, dG, hC, hD, hE, dH, hF, dI, aF, dJ int32
	var aG, hG, hH, hI, dK, hJ, hK, hL, hM, dL, hN, hO, hP, dM, bz, bA int32
	var aH, bB, aa, bC, dN, bD, dO, dP, dQ, hQ, hR, hS, dR, hT, hU, hV int32
	var dS, hW, hX, hY, dT, dU, hZ, dV, dW, dX, h0, dY, dZ, aI, h1, h2 int32
	var h3, d0, h4, h5, h6, d1, h7, h8, h9, d2, bE, d3, d4, ia, ib, ic int32
	var id, ab, ie, d5, d6, ig, d7, ih, ii, ij, e, ik, d8, d9, ea, ac int32
	var z, ad, ae, af, ag, ah, X, aJ, aK, aL, bF, O, P, Q, R, bG float64
	var S float64
	var aM, aN, aO, aP, eb, aQ, aR, aS int64
	aT = 0
	z = float64(0)
	ec = m.G0
	c = ec - 176
	m.G0 = c
	g = 1
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	X = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	bH = base.F64_eq(ad, z) & base.F64_eq(ae, z) & base.F64_eq(af, z) & base.F64_eq(ag, z) & base.F64_eq(ah, z) & base.F64_eq(X, z)
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	aK = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	aL = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	bF = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.B2i32(bH == aT)|base.F64_ne(aJ, z)|(base.F64_ne(aK, z)|base.F64_ne(aL, z))|(base.B2i32(uint32((l2-g)&255) < 254)|base.F64_ne(bF, z)) == aT {
		goto B
	}
	if base.F64_lt(ad, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(ad, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(ae, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(ae, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(af, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(af, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(ag, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(ah, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(ah, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(X, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(X, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(aJ, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(aJ, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(aK, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(aK, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(aL, float64(0)) != 0 {
		h = g
		goto b
	}
	if base.F64_gt(aL, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(bF, float64(0)) != 0 {
		h = g
		goto b
	}
c:
	h = 0
b:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25954168
	bI = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	ai = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 | 1
	s = c + 28
	if h != 0 {
		goto C
	}
	aU = bI
D:
	ef = 80
	*(*uint8)(unsafe.Add(a, uint32(aU+ai))) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aU + 1
	if base.F64_ne(ad, float64(0)) != 0 {
		goto E
	}
F:
	if base.F64_ne(ae, float64(0)) != 0 {
		goto G
	}
H:
	if base.F64_ne(af, float64(0)) != 0 {
		goto I
	}
J:
	if base.F64_ne(ag, float64(0)) != 0 {
		goto K
	}
L:
	bG = float64(0)
	m.StepsLeft = b - 1
	Fn7823(m, c+8, bG, bG, base.F64_abs(aJ), base.F64_abs(aK), base.F64_abs(aL), base.F64_abs(bF))
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cT = 255
	cU = bH | (base.B2i32(av != 0) | base.B2i32(eb != 0)) | base.B2i32(l2&cT != cT)
	if base.F64_eq(ah, bG) != 0 {
		goto M
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if gr == 1 {
		goto N
	}
	if ax == c0 {
		goto O
	}
	c2 = ax
P:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gz = 84
	*(*uint16)(unsafe.Add(a, uint32(gy+c2<<1))) = uint16(gz)
Q:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gA + 1
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aQ
	Y = 0
	f = c + 24
	x = c + 144
	S = base.F64_abs(ah)
	c3 = c + 140
	gB = m.G0
	L = gB - 16
	m.G0 = L
	if base.B2i32(base.F64_ge(S, float64(-2.147483648e+09)) == Y)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(S)&9223372036854775807))|(base.B2i32(base.F64_le(S, float64(2.147483647e+09)) == Y)|base.F64_ne(S, base.F64_trunc(S))) == Y {
		goto R
	}
	gG = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if gG&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	gH = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	gI = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(gI)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
l:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	m.StepsLeft = b - 1
	Fn10886(m, S, L+4)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(c8+gJ))) = uint8(gK)
	c9 = c8
S:
	if c3 != 0 {
		goto T
	}
U:
	m.G0 = L + 16
	gL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	da = x + gL
	r = da - x
	db = c + 28
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if gM == 1 {
		goto V
	}
	gS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(gS-N) < uint32(r) {
		goto W
	}
	dd = N
X:
	br = dd + r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = br
	if uint32(br) < uint32(N) {
		goto Y
	}
	if x != 0 {
		goto Z
	}
	az = 1
aa:
	de = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if de != 0 {
		goto ab
	}
	df = 2
ac:
	dg = N<<1 + df
	if uint32(r) <= 15 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn315(m, az, r, dg, br-N)
	a = m.M
	b = m.StepsLeft
f:
	bu = 1
m:
	if bu == 0 {
		e = Y
		goto a
	}
	gW = 72
	di = c + 28
	dj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if gX == 1 {
		goto ae
	}
	if aA == dj {
		goto af
	}
	dl = aA
ag:
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g4 = 72
	*(*uint16)(unsafe.Add(a, uint32(g3+dl<<1))) = uint16(g4)
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g5 + dm
	bv = dm
n:
	if bv == 0 {
		e = Y
		goto a
	}
ai:
	if base.F64_ne(X, float64(0)) != 0 {
		goto aj
	}
ak:
	if cU == 0 {
		goto o
	}
	bx = 0
	d = c + 24
	hj = m.G0
	dv = 48
	C = hj - dv
	m.G0 = C
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = aS
	m.StepsLeft = b - 1
	dw = Fn1788(m, C+16, base.F64_convert_i64_s(eb), C+12)
	a = m.M
	b = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	hl = Fn1520(m, d, dw, dw+hk)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + dv
	if hl == 0 {
		e = bx
		goto a
	}
	dx = l2 & 255
	if dx == 0 {
		goto g
	}
	if dx == 255 {
		goto al
	}
	aF = c + 28
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if hG == 1 {
		goto am
	}
	if aG == dJ {
		goto an
	}
	dL = aG
ao:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hO = 46
	*(*uint16)(unsafe.Add(a, uint32(hN+dL<<1))) = uint16(hO)
ap:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dM = hP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dM
	bA = av
	bB = 100000000
	bC = dM
	bD = aT
	bz = bA
	aH = bB
	aa = bC
	dN = bD
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = base.I32_div_s(bz, aH)
	dP = dO + 48
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if hQ == 1 {
		goto ar
	}
	if aa == dQ {
		goto as
	}
	dS = aa
at:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hX = dP & 255
	*(*uint16)(unsafe.Add(a, uint32(hW+dS<<1))) = uint16(hX)
au:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = 1
	dU = hY + dT
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dU
	hZ = base.I32_div_s(aH, int32(10))
	dV = dN + dT
	dW = 255
	if uint32(dV&dW) < uint32(l2&dW) {
		bA = bz - aH*dO
		bB = hZ
		bC = dU
		bD = dV
		bz = bA
		aH = bB
		aa = bC
		dN = bD
		goto aq
	}
g:
	dX = 1
av:
	if dX == 0 {
		e = bx
		goto a
	}
	h0 = 83
	dY = c + 28
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if h1 == 1 {
		goto aw
	}
	if aI == dZ {
		goto ax
	}
	d1 = aI
ay:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h8 = 83
	*(*uint16)(unsafe.Add(a, uint32(h7+d1<<1))) = uint16(h8)
az:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h9 + d2
	bE = d2
p:
	if bE == 0 {
		e = bx
		goto a
	}
o:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if d3 == d4 {
		goto aA
	}
	if 1073741823 <= uint32(d3-d4) {
		goto aB
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ih == 1 {
		goto aC
	}
	m.StepsLeft = b - 1
	ij = Fn5138(m, c+24, d7, 0)
	a = m.M
	b = m.StepsLeft
	e = ij
a:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+128))
	switch ik - 1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		ac = e
	}
e:
	m.G0 = c + 176
	m.StepsLeft = b
	return ac
B:
	m.StepsLeft = b - 1
	ed = Fn5977(m, l0, 8548664, 4, 0)
	a = m.M
	b = m.StepsLeft
	ac = ed
	goto e
C:
	ee = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ee)
	aU = 9
	goto D
E:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aM
	T = 0
	i = c + 24
	t = c + 144
	O = base.F64_abs(ad)
	bJ = c + 8
	eg = m.G0
	D = eg - 16
	m.G0 = D
	if base.B2i32(base.F64_ge(O, float64(-2.147483648e+09)) == T)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(O)&9223372036854775807))|(base.B2i32(base.F64_le(O, float64(2.147483647e+09)) == T)|base.F64_ne(O, base.F64_trunc(O))) == T {
		goto aF
	}
	el = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if el&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	em = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	en = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(en)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
q:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	m.StepsLeft = b - 1
	Fn10886(m, O, D+4)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+eo))) = uint8(ep)
	bP = bO
aG:
	if bJ != 0 {
		goto aH
	}
aI:
	m.G0 = D + 16
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = t + eq
	j = bQ - t
	bR = c + 28
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	er = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if er == 1 {
		goto aJ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(ex-E) < uint32(j) {
		goto aK
	}
	bT = E
aL:
	aY = bT + j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aY
	if uint32(aY) < uint32(E) {
		goto aM
	}
	if t != 0 {
		goto aN
	}
	ak = 1
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bU != 0 {
		goto aP
	}
	bV = 2
aQ:
	bW = E<<1 + bV
	if uint32(j) <= 15 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn315(m, ak, j, bW, aY-E)
	a = m.M
	b = m.StepsLeft
h:
	a1 = 1
r:
	if a1 == 0 {
		e = T
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if eB == 1 {
		goto aS
	}
	if al == bY {
		goto aT
	}
	b0 = al
aU:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eJ = 89
	*(*uint16)(unsafe.Add(a, uint32(eI+b0<<1))) = uint16(eJ)
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eK + 1
	goto F
aF:
	bK = c + 175
	aV = base.I32_trunc_sat_f64_s(O)
	if 0 <= aV {
		goto aW
	}
	eh = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eh)
	aj = 0 - aV
	aW = c + 145
aX:
	bL = bK - aW
	if bL <= 9 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	ej = Fn622(m, aW, aj)
	a = m.M
	b = m.StepsLeft
	aX = ej
a0:
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ek)
	bP = aX - t
	goto aG
aW:
	aj = aV
	aW = t
	goto aX
aY:
	bM = 1
	bN = int32(uint32((32-base.I32_clz(aj|bM))*1233) >> 12)
	ei = *(*int32)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[74])))
	if bL < bN-base.B2i32(uint32(aj) < uint32(ei))+bM {
		aX = bK
		goto a0
	}
	goto aZ
aH:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bP
	goto aI
aM:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	es = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(es) < uint32(j+E) {
		goto a1
	}
	bS = E
a2:
	if j != 0 {
		goto a3
	}
a4:
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ew + j
	goto h
a1:
	m.StepsLeft = b - 1
	et = Fn1105(m, bR, j)
	a = m.M
	b = m.StepsLeft
	if et != 0 {
		eu = *(*int32)(unsafe.Add(a, uint32(i)+16))
		bS = eu
		goto a2
	}
	a1 = 0
	goto r
a3:
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, ev+bS, t, j)
	goto a4
aK:
	m.StepsLeft = b - 1
	ey = Fn1106(m, bR, j)
	a = m.M
	b = m.StepsLeft
	if ey != 0 {
		ez = *(*int32)(unsafe.Add(a, uint32(i)+16))
		bT = ez
		goto aL
	}
	a1 = 0
	goto r
aN:
	ak = t
	goto aO
aP:
	bV = bU
	goto aQ
aR:
	if t == bQ {
		goto h
	}
	aZ = bW
	a0 = ak
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(eA)
	bX = a0 + 1
	if uint32(bX) < uint32(j+ak) {
		aZ = aZ + 2
		a0 = bX
		goto a5
	}
	goto h
aS:
	if al == bY {
		goto a6
	}
	bZ = al
a7:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eF = 89
	*(*uint8)(unsafe.Add(a, uint32(bZ+eE))) = uint8(eF)
	goto aV
a6:
	m.StepsLeft = b - 1
	eC = Fn1105(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		e = T
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = eD
	goto a7
aT:
	m.StepsLeft = b - 1
	eG = Fn1106(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		e = T
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = eH
	goto aU
G:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aN
	U = 0
	k = c + 24
	u = c + 144
	P = base.F64_abs(ae)
	b1 = c + 8
	eL = m.G0
	F = eL - 16
	m.G0 = F
	if base.B2i32(base.F64_ge(P, float64(-2.147483648e+09)) == U)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(P)&9223372036854775807))|(base.B2i32(base.F64_le(P, float64(2.147483647e+09)) == U)|base.F64_ne(P, base.F64_trunc(P))) == U {
		goto a8
	}
	eQ = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if eQ&1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	eR = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if eR == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	eS = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(eS)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = u
	m.StepsLeft = b - 1
	Fn10886(m, P, F+4)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(b6+eT))) = uint8(eU)
	b7 = b6
a9:
	if b1 != 0 {
		goto ba
	}
bb:
	m.G0 = F + 16
	eV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = u + eV
	l = b8 - u
	b9 = c + 28
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if eW == 1 {
		goto bc
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(e2-G) < uint32(l) {
		goto bd
	}
	cb = G
be:
	a5 = cb + l
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a5
	if uint32(a5) < uint32(G) {
		goto bf
	}
	if u != 0 {
		goto bg
	}
	an = 1
bh:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cc != 0 {
		goto bi
	}
	cd = 2
bj:
	ce = G<<1 + cd
	if uint32(l) <= 15 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn315(m, an, l, ce, a5-G)
	a = m.M
	b = m.StepsLeft
i:
	a8 = 1
t:
	if a8 == 0 {
		e = U
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if e6 == 1 {
		goto bl
	}
	if ao == cg {
		goto bm
	}
	ci = ao
bn:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fe = 77
	*(*uint16)(unsafe.Add(a, uint32(fd+ci<<1))) = uint16(fe)
bo:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ff + 1
	goto H
a8:
	b2 = c + 175
	a2 = base.I32_trunc_sat_f64_s(P)
	if 0 <= a2 {
		goto bp
	}
	eM = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eM)
	am = 0 - a2
	a3 = c + 145
bq:
	b3 = b2 - a3
	if b3 <= 9 {
		goto br
	}
bs:
	m.StepsLeft = b - 1
	eO = Fn622(m, a3, am)
	a = m.M
	b = m.StepsLeft
	a4 = eO
bt:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(eP)
	b7 = a4 - u
	goto a9
bp:
	am = a2
	a3 = u
	goto bq
br:
	b4 = 1
	b5 = int32(uint32((32-base.I32_clz(am|b4))*1233) >> 12)
	eN = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[74])))
	if b3 < b5-base.B2i32(uint32(am) < uint32(eN))+b4 {
		a4 = b2
		goto bt
	}
	goto bs
ba:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b7
	goto bb
bf:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(eX) < uint32(l+G) {
		goto bu
	}
	ca = G
bv:
	if l != 0 {
		goto bw
	}
bx:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e1 + l
	goto i
bu:
	m.StepsLeft = b - 1
	eY = Fn1105(m, b9, l)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		eZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
		ca = eZ
		goto bv
	}
	a8 = 0
	goto t
bw:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	base.MemoryCopy(m, e0+ca, u, l)
	goto bx
bd:
	m.StepsLeft = b - 1
	e3 = Fn1106(m, b9, l)
	a = m.M
	b = m.StepsLeft
	if e3 != 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
		cb = e4
		goto be
	}
	a8 = 0
	goto t
bg:
	an = u
	goto bh
bi:
	cd = cc
	goto bj
bk:
	if u == b8 {
		goto i
	}
	a6 = ce
	a7 = an
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(e5)
	cf = a7 + 1
	if uint32(cf) < uint32(l+an) {
		a6 = a6 + 2
		a7 = cf
		goto by
	}
	goto i
bl:
	if ao == cg {
		goto bz
	}
	ch = ao
bA:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fa = 77
	*(*uint8)(unsafe.Add(a, uint32(ch+e9))) = uint8(fa)
	goto bo
bz:
	m.StepsLeft = b - 1
	e7 = Fn1105(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if e7 == 0 {
		e = U
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ch = e8
	goto bA
bm:
	m.StepsLeft = b - 1
	fb = Fn1106(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if fb == 0 {
		e = U
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ci = fc
	goto bn
I:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aO
	V = 0
	n = c + 24
	v = c + 144
	Q = base.F64_abs(af)
	cj = c + 8
	fg = m.G0
	H = fg - 16
	m.G0 = H
	if base.B2i32(base.F64_ge(Q, float64(-2.147483648e+09)) == V)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(Q)&9223372036854775807))|(base.B2i32(base.F64_le(Q, float64(2.147483647e+09)) == V)|base.F64_ne(Q, base.F64_trunc(Q))) == V {
		goto bB
	}
	fl = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if fl&1 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	fm = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	fn = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(fn)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
u:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	m.StepsLeft = b - 1
	Fn10886(m, Q, H+4)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(co+fo))) = uint8(fp)
	cp = co
bC:
	if cj != 0 {
		goto bD
	}
bE:
	m.G0 = H + 16
	fq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = v + fq
	o = cq - v
	cr = c + 28
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if fr == 1 {
		goto bF
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(fx-I) < uint32(o) {
		goto bG
	}
	ct = I
bH:
	bc = ct + o
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bc
	if uint32(bc) < uint32(I) {
		goto bI
	}
	if v != 0 {
		goto bJ
	}
	aq = 1
bK:
	cu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bL
	}
	cv = 2
bM:
	cw = I<<1 + cv
	if uint32(o) <= 15 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn315(m, aq, o, cw, bc-I)
	a = m.M
	b = m.StepsLeft
j:
	bf = 1
v:
	if bf == 0 {
		e = V
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fB == 1 {
		goto bO
	}
	if ar == cy {
		goto bP
	}
	cA = ar
bQ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fJ = 87
	*(*uint16)(unsafe.Add(a, uint32(fI+cA<<1))) = uint16(fJ)
bR:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fK + 1
	goto J
bB:
	ck = c + 175
	a9 = base.I32_trunc_sat_f64_s(Q)
	if 0 <= a9 {
		goto bS
	}
	fh = 45
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(fh)
	ap = 0 - a9
	ba = c + 145
bT:
	cl = ck - ba
	if cl <= 9 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	fj = Fn622(m, ba, ap)
	a = m.M
	b = m.StepsLeft
	bb = fj
bW:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(fk)
	cp = bb - v
	goto bC
bS:
	ap = a9
	ba = v
	goto bT
bU:
	cm = 1
	cn = int32(uint32((32-base.I32_clz(ap|cm))*1233) >> 12)
	fi = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[74])))
	if cl < cn-base.B2i32(uint32(ap) < uint32(fi))+cm {
		bb = ck
		goto bW
	}
	goto bV
bD:
	*(*int32)(unsafe.Add(a, uint32(cj))) = cp
	goto bE
bI:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	fs = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(fs) < uint32(o+I) {
		goto bX
	}
	cs = I
bY:
	if o != 0 {
		goto bZ
	}
b0:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = fw + o
	goto j
bX:
	m.StepsLeft = b - 1
	ft = Fn1105(m, cr, o)
	a = m.M
	b = m.StepsLeft
	if ft != 0 {
		fu = *(*int32)(unsafe.Add(a, uint32(n)+16))
		cs = fu
		goto bY
	}
	bf = 0
	goto v
bZ:
	fv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	base.MemoryCopy(m, fv+cs, v, o)
	goto b0
bG:
	m.StepsLeft = b - 1
	fy = Fn1106(m, cr, o)
	a = m.M
	b = m.StepsLeft
	if fy != 0 {
		fz = *(*int32)(unsafe.Add(a, uint32(n)+16))
		ct = fz
		goto bH
	}
	bf = 0
	goto v
bJ:
	aq = v
	goto bK
bL:
	cv = cu
	goto bM
bN:
	if v == cq {
		goto j
	}
	bd = cw
	be = aq
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(fA)
	cx = be + 1
	if uint32(cx) < uint32(o+aq) {
		bd = bd + 2
		be = cx
		goto b1
	}
	goto j
bO:
	if ar == cy {
		goto b2
	}
	cz = ar
b3:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fF = 87
	*(*uint8)(unsafe.Add(a, uint32(cz+fE))) = uint8(fF)
	goto bR
b2:
	m.StepsLeft = b - 1
	fC = Fn1105(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		e = V
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cz = fD
	goto b3
bP:
	m.StepsLeft = b - 1
	fG = Fn1106(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if fG == 0 {
		e = V
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cA = fH
	goto bQ
K:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aP
	W = 0
	p = c + 24
	w = c + 144
	R = base.F64_abs(ag)
	cB = c + 8
	fL = m.G0
	J = fL - 16
	m.G0 = J
	if base.B2i32(base.F64_ge(R, float64(-2.147483648e+09)) == W)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(R)&9223372036854775807))|(base.B2i32(base.F64_le(R, float64(2.147483647e+09)) == W)|base.F64_ne(R, base.F64_trunc(R))) == W {
		goto b4
	}
	fQ = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if fQ&1 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	fR = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 6
	*(*int64)(unsafe.Add(a, _consts[64])) = 94489280506
	fS = 101
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(fS)
	*(*int32)(unsafe.Add(a, _consts[66])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[67])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[68])) = 9
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
w:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = w
	m.StepsLeft = b - 1
	Fn10886(m, R, J+4)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(cG+fT))) = uint8(fU)
	cH = cG
b5:
	if cB != 0 {
		goto b6
	}
b7:
	m.G0 = J + 16
	fV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cI = w + fV
	q = cI - w
	cJ = c + 28
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if fW == 1 {
		goto b8
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(f2-K) < uint32(q) {
		goto b9
	}
	cL = K
ca:
	bj = cL + q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bj
	if uint32(bj) < uint32(K) {
		goto cb
	}
	if w != 0 {
		goto cc
	}
	at = 1
cd:
	cM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if cM != 0 {
		goto ce
	}
	cN = 2
cf:
	cO = K<<1 + cN
	if uint32(q) <= 15 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn315(m, at, q, cO, bj-K)
	a = m.M
	b = m.StepsLeft
k:
	bm = 1
x:
	if bm == 0 {
		e = W
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if f6 == 1 {
		goto ch
	}
	if au == cQ {
		goto ci
	}
	cS = au
cj:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ge = 68
	*(*uint16)(unsafe.Add(a, uint32(gd+cS<<1))) = uint16(ge)
ck:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gf + 1
	goto L
b4:
	cC = c + 175
	bg = base.I32_trunc_sat_f64_s(R)
	if 0 <= bg {
		goto cl
	}
	fM = 45
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fM)
	as = 0 - bg
	bh = c + 145
cm:
	cD = cC - bh
	if cD <= 9 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	fO = Fn622(m, bh, as)
	a = m.M
	b = m.StepsLeft
	bi = fO
cp:
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(fP)
	cH = bi - w
	goto b5
cl:
	as = bg
	bh = w
	goto cm
cn:
	cE = 1
	cF = int32(uint32((32-base.I32_clz(as|cE))*1233) >> 12)
	fN = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[74])))
	if cD < cF-base.B2i32(uint32(as) < uint32(fN))+cE {
		bi = cC
		goto cp
	}
	goto co
b6:
	*(*int32)(unsafe.Add(a, uint32(cB))) = cH
	goto b7
cb:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(fX) < uint32(q+K) {
		goto cq
	}
	cK = K
cr:
	if q != 0 {
		goto cs
	}
ct:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f1 + q
	goto k
cq:
	m.StepsLeft = b - 1
	fY = Fn1105(m, cJ, q)
	a = m.M
	b = m.StepsLeft
	if fY != 0 {
		fZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
		cK = fZ
		goto cr
	}
	bm = 0
	goto x
cs:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, f0+cK, w, q)
	goto ct
b9:
	m.StepsLeft = b - 1
	f3 = Fn1106(m, cJ, q)
	a = m.M
	b = m.StepsLeft
	if f3 != 0 {
		f4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
		cL = f4
		goto ca
	}
	bm = 0
	goto x
cc:
	at = w
	goto cd
ce:
	cN = cM
	goto cf
cg:
	if w == cI {
		goto k
	}
	bk = cO
	bl = at
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(f5)
	cP = bl + 1
	if uint32(cP) < uint32(q+at) {
		bk = bk + 2
		bl = cP
		goto cu
	}
	goto k
ch:
	if au == cQ {
		goto cv
	}
	cR = au
cw:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ga = 68
	*(*uint8)(unsafe.Add(a, uint32(cR+f9))) = uint8(ga)
	goto ck
cv:
	m.StepsLeft = b - 1
	f7 = Fn1105(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		e = W
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = f8
	goto cw
ci:
	m.StepsLeft = b - 1
	gb = Fn1106(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		e = W
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cS = gc
	goto cj
M:
	if base.F64_ne(X, float64(0))|cU == 0 {
		goto o
	}
	A = c + 24
	gg = 84
	cV = c + 28
	cW = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if gh == 1 {
		goto cx
	}
	if aw == cW {
		goto cy
	}
	cY = aw
cz:
	gn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gp = 84
	*(*uint16)(unsafe.Add(a, uint32(gn+cY<<1))) = uint16(gp)
cA:
	gq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gq + cZ
	bn = cZ
y:
	if bn != 0 {
		goto ai
	}
	e = 0
	goto a
cx:
	if aw == cW {
		goto cB
	}
	cX = aw
cC:
	gk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(cX+gk))) = uint8(gg)
	goto cA
cB:
	m.StepsLeft = b - 1
	gi = Fn1105(m, cV, 1)
	a = m.M
	b = m.StepsLeft
	if gi != 0 {
		gj = *(*int32)(unsafe.Add(a, uint32(A)+16))
		cX = gj
		goto cC
	}
	bn = 0
	goto y
cy:
	m.StepsLeft = b - 1
	gl = Fn1106(m, cV, 1)
	a = m.M
	b = m.StepsLeft
	if gl != 0 {
		gm = *(*int32)(unsafe.Add(a, uint32(A)+16))
		cY = gm
		goto cz
	}
	bn = 0
	goto y
N:
	if ax == c0 {
		goto cD
	}
	c1 = ax
cE:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gv = 84
	*(*uint8)(unsafe.Add(a, uint32(c1+gu))) = uint8(gv)
	goto Q
cD:
	m.StepsLeft = b - 1
	gs = Fn1105(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if gs != 0 {
		gt = *(*int32)(unsafe.Add(a, uint32(c)+40))
		c1 = gt
		goto cE
	}
	e = 0
	goto a
O:
	m.StepsLeft = b - 1
	gw = Fn1106(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		gx = *(*int32)(unsafe.Add(a, uint32(c)+40))
		c2 = gx
		goto P
	}
	e = 0
	goto a
R:
	c4 = c + 175
	bo = base.I32_trunc_sat_f64_s(S)
	if 0 <= bo {
		goto cF
	}
	gC = 45
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(gC)
	ay = 0 - bo
	bp = c + 145
cG:
	c5 = c4 - bp
	if c5 <= 9 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	gE = Fn622(m, bp, ay)
	a = m.M
	b = m.StepsLeft
	bq = gE
cJ:
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(gF)
	c9 = bq - x
	goto S
cF:
	ay = bo
	bp = x
	goto cG
cH:
	c6 = 1
	c7 = int32(uint32((32-base.I32_clz(ay|c6))*1233) >> 12)
	gD = *(*int32)(unsafe.Add(a, uint32(c7<<2)+uint32(_consts[74])))
	if c5 < c7-base.B2i32(uint32(ay) < uint32(gD))+c6 {
		bq = c4
		goto cJ
	}
	goto cI
T:
	*(*int32)(unsafe.Add(a, uint32(c3))) = c9
	goto U
Y:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(gN) < uint32(r+N) {
		goto cK
	}
	dc = N
cL:
	if r != 0 {
		goto cM
	}
cN:
	gR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gR + r
	goto f
cK:
	m.StepsLeft = b - 1
	gO = Fn1105(m, db, r)
	a = m.M
	b = m.StepsLeft
	if gO != 0 {
		gP = *(*int32)(unsafe.Add(a, uint32(f)+16))
		dc = gP
		goto cL
	}
	bu = 0
	goto m
cM:
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, gQ+dc, x, r)
	goto cN
W:
	m.StepsLeft = b - 1
	gT = Fn1106(m, db, r)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		gU = *(*int32)(unsafe.Add(a, uint32(f)+16))
		dd = gU
		goto X
	}
	bu = 0
	goto m
Z:
	az = x
	goto aa
ab:
	df = de
	goto ac
ad:
	if x == da {
		goto f
	}
	bs = dg
	bt = az
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(gV)
	dh = bt + 1
	if uint32(dh) < uint32(r+az) {
		bs = bs + 2
		bt = dh
		goto cO
	}
	goto f
ae:
	if aA == dj {
		goto cP
	}
	dk = aA
cQ:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(dk+g0))) = uint8(gW)
	goto ah
cP:
	m.StepsLeft = b - 1
	gY = Fn1105(m, di, 1)
	a = m.M
	b = m.StepsLeft
	if gY != 0 {
		gZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
		dk = gZ
		goto cQ
	}
	bv = 0
	goto n
af:
	m.StepsLeft = b - 1
	g1 = Fn1106(m, di, 1)
	a = m.M
	b = m.StepsLeft
	if g1 != 0 {
		g2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
		dl = g2
		goto ag
	}
	bv = 0
	goto n
aj:
	dn = 0
	y = c + 24
	g6 = m.G0
	do = 48
	B = g6 - do
	m.G0 = B
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aR
	m.StepsLeft = b - 1
	dp = Fn1788(m, B+16, base.F64_abs(X), B+12)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	g8 = Fn1520(m, y, dp, dp+g7)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + do
	if g8 == 0 {
		e = dn
		goto a
	}
	g9 = 77
	dq = c + 28
	dr = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if ha == 1 {
		goto cR
	}
	if aB == dr {
		goto cS
	}
	dt = aB
cT:
	hg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hh = 77
	*(*uint16)(unsafe.Add(a, uint32(hg+dt<<1))) = uint16(hh)
cU:
	hi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = hi + du
	bw = du
z:
	if bw == 0 {
		e = dn
		goto a
	}
	goto ak
cR:
	if aB == dr {
		goto cV
	}
	ds = aB
cW:
	hd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(ds+hd))) = uint8(g9)
	goto cU
cV:
	m.StepsLeft = b - 1
	hb = Fn1105(m, dq, 1)
	a = m.M
	b = m.StepsLeft
	if hb != 0 {
		hc = *(*int32)(unsafe.Add(a, uint32(y)+16))
		ds = hc
		goto cW
	}
	bw = 0
	goto z
cS:
	m.StepsLeft = b - 1
	he = Fn1106(m, dq, 1)
	a = m.M
	b = m.StepsLeft
	if he != 0 {
		hf = *(*int32)(unsafe.Add(a, uint32(y)+16))
		dt = hf
		goto cT
	}
	bw = 0
	goto z
d:
	dX = 0
	goto av
al:
	if av == 0 {
		goto g
	}
	aC = c + 28
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if hm == 1 {
		goto cX
	}
	if aD == dy {
		goto cY
	}
	dA = aD
cZ:
	ht = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hu = 46
	*(*uint16)(unsafe.Add(a, uint32(ht+dA<<1))) = uint16(hu)
c0:
	hv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dB = hv + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dB
	by = av
	aE = 100000000
	Z = dB
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = base.I32_div_s(by, aE)
	dD = dC + 48
	dE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if hw == 1 {
		goto c2
	}
	if Z == dE {
		goto c3
	}
	dG = Z
c4:
	hC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hD = dD & 255
	*(*uint16)(unsafe.Add(a, uint32(hC+dG<<1))) = uint16(hD)
c5:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dH = hE + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dH
	hF = base.I32_div_s(aE, int32(10))
	dI = by - aE*dC
	if dI != 0 {
		by = dI
		aE = hF
		Z = dH
		goto c1
	}
	goto g
cX:
	if aD == dy {
		goto c6
	}
	dz = aD
c7:
	hp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hq = 46
	*(*uint8)(unsafe.Add(a, uint32(dz+hp))) = uint8(hq)
	goto c0
c6:
	m.StepsLeft = b - 1
	hn = Fn1105(m, aC, 1)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dz = ho
	goto c7
cY:
	m.StepsLeft = b - 1
	hr = Fn1106(m, aC, 1)
	a = m.M
	b = m.StepsLeft
	if hr == 0 {
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = hs
	goto cZ
c2:
	if Z == dE {
		goto c8
	}
	dF = Z
c9:
	hz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(dF+hz))) = uint8(dD)
	goto c5
c8:
	m.StepsLeft = b - 1
	hx = Fn1105(m, aC, 1)
	a = m.M
	b = m.StepsLeft
	if hx == 0 {
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dF = hy
	goto c9
c3:
	m.StepsLeft = b - 1
	hA = Fn1106(m, aC, 1)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dG = hB
	goto c4
am:
	if aG == dJ {
		goto da
	}
	dK = aG
db:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hK = 46
	*(*uint8)(unsafe.Add(a, uint32(dK+hJ))) = uint8(hK)
	goto ap
da:
	m.StepsLeft = b - 1
	hH = Fn1105(m, aF, 1)
	a = m.M
	b = m.StepsLeft
	if hH == 0 {
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dK = hI
	goto db
an:
	m.StepsLeft = b - 1
	hL = Fn1106(m, aF, 1)
	a = m.M
	b = m.StepsLeft
	if hL == 0 {
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dL = hM
	goto ao
ar:
	if aa == dQ {
		goto dc
	}
	dR = aa
dd:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(dR+hT))) = uint8(dP)
	goto au
dc:
	m.StepsLeft = b - 1
	hR = Fn1105(m, aF, 1)
	a = m.M
	b = m.StepsLeft
	if hR == 0 {
		goto d
	}
	hS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = hS
	goto dd
as:
	m.StepsLeft = b - 1
	hU = Fn1106(m, aF, 1)
	a = m.M
	b = m.StepsLeft
	if hU == 0 {
		goto d
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dS = hV
	goto at
aw:
	if aI == dZ {
		goto de
	}
	d0 = aI
df:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(d0+h4))) = uint8(h0)
	goto az
de:
	m.StepsLeft = b - 1
	h2 = Fn1105(m, dY, 1)
	a = m.M
	b = m.StepsLeft
	if h2 != 0 {
		h3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		d0 = h3
		goto df
	}
	bE = 0
	goto p
ax:
	m.StepsLeft = b - 1
	h5 = Fn1106(m, dY, 1)
	a = m.M
	b = m.StepsLeft
	if h5 != 0 {
		h6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		d1 = h6
		goto ay
	}
	bE = 0
	goto p
aA:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[32])))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+448))
	e = id
	goto a
aB:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(ab)+160))
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = ie + d5
	d6 = 0
	m.StepsLeft = b - 1
	Fn11038(m, ab, 129, d6, d5)
	a = m.M
	b = m.StepsLeft
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+160))
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = ig - 1
	e = d6
	goto a
aC:
	m.StepsLeft = b - 1
	ii = Fn5137(m, c+24, d7, 0)
	a = m.M
	b = m.StepsLeft
	e = ii
	goto a
A:
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
	ac = e
	goto e
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d9 == ai {
		ac = e
		goto e
	}
	ea = d9
	goto A
aD:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d8 != ai {
		ea = d8
		goto A
	}
	ac = e
	goto e
}
func Fn8205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, bz, b, g, w, bA, bB, bC, bD, ab, j, ac, bE, ad, bF, bG int32
	var bH, bI, bJ, bK, f, J, bL, ae, bM, af, ag, bN, bO, ah, ai, bP int32
	var bQ, k, h, bR, bS, bT, K, L, bU, x, bV, bW, bX, bY, aj, bZ int32
	var ak, al, b0, b1, b2, b3, am, an, y, N, b4, O, z, b5, b6, ao int32
	var b7, i, b8, ap, b9, aq, ar, P, ca, cb, cc, cd, as, ce, at, Q int32
	var R, cf, au, av, aw, cg, d, A, ch, ci, S, ax, ay, r, cj, az int32
	var s, aA, aB, aC, aD, aE, ck, aF, aG, aH, aI, aJ, T, aK, aL, aM int32
	var aN, aO, U, cl, e, V, t, aP, cm, aQ, cn, co, W, aR, cp, aS int32
	var aT, aU, l, aV, cq, aW, cr, cs, X, ct, cu, aX, aY, B, cv, cw int32
	var aZ, a0, a1, cx, u, a2, cy, cz, a3, cA, a4, cB, a5, a6, a7, cC int32
	var cD, cE, cF, a8, C, a9, ba, bb, cG, cH, cI, cJ, Y, cK, bc, Z int32
	var cL, cM, bd, cN, cO, be, bf, cP, cQ, bg, bh, D, cR, cS, bi, cT int32
	var cU, cV, cW, bj, E, cX, cY, bk, cZ, c0, bl, F, c1, c2, bm, c3 int32
	var c4, G int32
	var aa, bn, c5, bo, bp, c6, H, n, bq, br, bs, bt, c7, c8, o, p int64
	var c9, da, bu, bv, bw, bx, by, db, dc, I, q int64
	v = 0
	bz = m.G0
	b = bz - 288
	m.G0 = b
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	bn = aa & -4294967296
	if bn != -489626271744 {
		goto t
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+156)) = uint32(aa)
	R = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 148
	av = b + 136
	aw = b + 132
	cg = m.G0
	d = cg - 208
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(b+156)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ch&16 != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	S = Fn5955(m, A, l0)
	a = m.M
	c = m.StepsLeft
	ax = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 156
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ay
	if S != 0 {
		r = S
		goto j
	}
	aZ = 0
	a0 = ay
	a1 = ax
v:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	m.G0 = d + 208
	if aZ == 0 {
		bi = v
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 96 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25524824
	u = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
	a2 = b + 112
	cy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cy == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	cz = Fn7777(m, l0, aw, a2)
	a = m.M
	c = m.StepsLeft
	if cz != 0 {
		goto k
	}
	D = v
g:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	bi = D
w:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = bi
h:
	m.G0 = b + 288
	m.StepsLeft = c
	return G
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	G = bm
	goto h
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	bm = F
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	F = x
	goto c
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	bm = bk
	goto l
d:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	bk = E
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	E = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	D = 0
	goto g
q:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	D = bf
	goto g
b:
	be = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 760, be, 1)
	a = m.M
	c = m.StepsLeft
	bf = be
	goto q
e:
	Y = b + 72
	db = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(Y))) = db
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cK
	dc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25536196
	bc = 0
	Z = b + 176
	base.MemoryFill(m, Z, bc, int32(112))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	I = -1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	m.StepsLeft = c - 1
	cL = Fn7794(m, l0, b+88, Y, 1, Z)
	a = m.M
	c = m.StepsLeft
	if cL != 0 {
		goto x
	}
	bd = bc
y:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	bf = bd
	goto q
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if 0 < cJ {
		goto b
	}
	goto e
A:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	E = P
	goto d
t:
	if bn == -498216206336 {
		goto B
	}
	at = 0
	m.StepsLeft = c - 1
	Q = Fn6416(m, l0, at, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if Q == at {
		G = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	G = v
	goto h
B:
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	w = base.I32_wrap_i64(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD == 25540536 {
		goto C
	}
	ab = b + 156
	j = w
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if bE&48 != 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bF != 25437567 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+672))
	bI = *(*int32)(unsafe.Add(a, uint32(ac)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bH == bJ {
		goto G
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+9)))
	if bK != 0 {
		k = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if f == 0 {
		k = f
		goto a
	}
	J = f & -1048576
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if bL != 0 {
		k = f
		goto a
	}
	ae = J - -64
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(f)>>6)&16380-256)))))
	af = int32(uint32(f) >> 3)
	if int32(uint32(bM)>>(uint(af)%32))&1 != 0 {
		k = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)+32))
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if bN != 0 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if bO == 1 {
		k = f
		goto a
	}
	ah = 1
	ai = af&131071 + ah
	bP = 0
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(ai)>>3)&32764-256)))))
	if int32(uint32(bQ)>>(uint(ai)%32))&ah == bP {
		k = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	k = f
a:
	h = k
f:
	if h != 0 {
		goto I
	}
J:
	if h == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT != 25540536 {
		goto r
	}
	K = h
K:
	L = *(*int32)(unsafe.Add(a, uint32(K+16)))
	c5 = *(*int64)(unsafe.Add(a, uint32(K+24)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	x = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.StepsLeft = c - 1
	bX = Fn1079(m, bW, l0, b+176)
	a = m.M
	c = m.StepsLeft
	if bX == x {
		F = x
		goto c
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	bp = bo & -4294967296
	if bp != -523986010112 {
		goto L
	}
M:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = L & 255
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = int32(uint32(L)>>8) & 15
	*(*int32)(unsafe.Add(a, uint32(l3))) = L >> 12
	F = 1
	goto c
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + am | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	an = l0 + am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	y = 0
	N = b + 72
	m.StepsLeft = c - 1
	b4 = Fn7780(m, l0, ab, N)
	a = m.M
	c = m.StepsLeft
	if b4 == y {
		bk = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25536196
	O = b + 176
	z = 0
	base.MemoryFill(m, O, z, int32(112))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	H = -1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	m.StepsLeft = c - 1
	b6 = Fn7820(m, l0, N, ab, 8576, z, z, O)
	a = m.M
	c = m.StepsLeft
	if b6 == z {
		E = y
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	br = bq & -4294967296
	if br != -523986010112 {
		goto N
	}
	as = y
O:
	m.StepsLeft = c - 1
	ce = Fn7803(m, l0, N, O, as, l3)
	a = m.M
	c = m.StepsLeft
	E = ce
	goto d
C:
	K = w
	goto K
E:
	h = j
	goto f
F:
	h = j
	goto f
G:
	h = j
	goto f
H:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	h = f
	goto f
I:
	if j != h {
		j = h
		goto D
	}
	goto J
L:
	if bp != -498216206336 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ak = base.I32_wrap_i64(bo)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	if ak == 0 {
		bl = al
		goto m
	}
	m.StepsLeft = c - 1
	b0 = Fn8036(m, l0, b - -64, b+96)
	a = m.M
	c = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	if b0 == 0 {
		F = x
		goto c
	}
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	m.StepsLeft = c - 1
	bY = Fn6542(m, l0, l2, b+96)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if aj != 0 {
		goto Q
	}
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = bZ
	goto m
Q:
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	goto R
N:
	if br != -498216206336 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	aq = base.I32_wrap_i64(bq)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	if aq == 0 {
		bj = ar
		goto o
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	m.StepsLeft = c - 1
	ca = Fn8036(m, l0, b+104, b+136)
	a = m.M
	c = m.StepsLeft
	if ca == P {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	as = cb
	goto O
S:
	ao = 0
	b7 = m.G0
	i = b7 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	m.StepsLeft = c - 1
	b8 = Fn6542(m, l0, l2, i+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(i))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, i)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	if ap != 0 {
		goto T
	}
U:
	m.G0 = i + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = b9
	goto o
T:
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
	goto U
j:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&64 != 0 {
		goto V
	}
	s = cj
W:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if az&1024 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aA
	if s != 0 {
		goto Y
	}
	aC = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = aC
	m.StepsLeft = c - 1
	Fn8257(m, d+56, d+168)
	a = m.M
	c = m.StepsLeft
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if aD != 0 {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+140))
	bs = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = bt
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+196)) = c8
	aF = 1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if uint32(aG) <= uint32(aF) {
		goto ac
	}
	aH = aG
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = aH
	aI = base.I32_wrap_i64(bs)
	if aI == 60 {
		goto ae
	}
	aJ = aI
af:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = aJ
	T = 0
	aK = base.I32_wrap_i64(bt)
	if aK != 2147483647 {
		goto ag
	}
	aL = T
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aL
	aM = 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if uint32(aN) <= uint32(aM) {
		goto ai
	}
	aO = aN
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = aO
	U = d + 168
	cl = m.G0
	e = cl - 96
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if 12 <= uint32(V-1) {
		goto ak
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	cp = base.I32_rem_s(aR, int32(100))
	if cp != 0 {
		goto al
	}
	aS = 15
am:
	if aS&aR != 0 {
		goto an
	}
	aT = 25534637
ao:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V+aT))))
	if base.B2i32(0 < W)&base.B2i32(W <= aU) != 0 {
		X = 1
		goto s
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = l
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = p
	aV = e + 80
	m.StepsLeft = c - 1
	cq = Fn622(m, aV, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = p
	aW = e - -64
	m.StepsLeft = c - 1
	cr = Fn622(m, aW, aU)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	m.StepsLeft = c - 1
	cs = Fn1788(m, e+32, base.F64_convert_i32_s(W), l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(e))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, e)
	a = m.M
	c = m.StepsLeft
	X = l
s:
	m.G0 = e + 96
	if X == 0 {
		B = T
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ct
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = da
	bu = *(*int64)(unsafe.Add(a, uint32(d)+176))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bv
	*(*uint32)(unsafe.Add(a, uint32(av)+8)) = uint32(bu)
	*(*int64)(unsafe.Add(a, uint32(av))) = bv
	if aE != 0 {
		goto ap
	}
aq:
	B = 1
i:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+156))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+160))
	aZ = B
	a0 = cw
	a1 = cv
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = R
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 156
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ci
	r = A
	goto j
V:
	s = r + 8
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aA
	if s != 0 {
		goto ar
	}
	aB = 1
as:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = aB
	m.StepsLeft = c - 1
	Fn8262(m, d+56, d+168)
	a = m.M
	c = m.StepsLeft
	goto aa
ar:
	aB = s
	goto as
Y:
	aC = s
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8488288
	m.StepsLeft = c - 1
	Fn11038(m, l0, aD, d, 1)
	a = m.M
	c = m.StepsLeft
	B = 0
	goto i
ac:
	aH = aF
	goto ad
ae:
	aJ = 59
	goto af
ag:
	aL = aK
	goto ah
ai:
	aO = aM
	goto aj
ak:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = t
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = o
	aP = e + 80
	m.StepsLeft = c - 1
	cm = Fn622(m, aP, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = o
	aQ = e - -64
	m.StepsLeft = c - 1
	cn = Fn622(m, aQ, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	m.StepsLeft = c - 1
	co = Fn1788(m, e+32, base.F64_convert_i32_s(V), t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aP
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, e+16)
	a = m.M
	c = m.StepsLeft
	X = 0
	goto s
al:
	aS = 3
	goto am
an:
	aT = 25534624
	goto ao
ap:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+164))
	aX = 0
	m.StepsLeft = c - 1
	aY = Fn5972(m, l0, cu, ck, aE, aX)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY
	if aY == aX {
		B = T
		goto i
	}
	goto aq
k:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	bx = bw & -4294967296
	if bx == -523986010112 {
		goto at
	}
	if bx != -498216206336 {
		goto au
	}
	a5 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = base.I32_wrap_i64(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7
	if a6 == 0 {
		bg = a5
		bh = a7
		goto p
	}
	m.StepsLeft = c - 1
	cC = Fn8036(m, l0, b+168, b+56)
	a = m.M
	c = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	if cC == 0 {
		D = 0
		goto g
	}
at:
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = b + 56 | 4
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25536156
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(C+271820) < 547580 {
		goto e
	}
	if C < 0 {
		goto av
	}
	if C != 275760 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == 10 {
		goto z
	}
	bb = base.B2i32(ba < 10)
aw:
	if bb != 0 {
		goto e
	}
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a3 = 56
	m.StepsLeft = c - 1
	cA = Fn6542(m, l0, l2, b+a3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, a3, b+32, 2)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if a4 != 0 {
		goto ax
	}
ay:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = l0 + 12
	bh = cB
	goto p
ax:
	m.StepsLeft = c - 1
	Fn1062(m, a4)
	a = m.M
	c = m.StepsLeft
	goto ay
az:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cG <= 0 {
		goto b
	}
	goto e
av:
	if C != -271821 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a9 == 4 {
		goto az
	}
	bb = base.B2i32(3 < a9)
	goto aw
x:
	m.StepsLeft = c - 1
	cM = Fn7803(m, l0, a2, Z, 0, l3)
	a = m.M
	c = m.StepsLeft
	bd = cM
	goto y
}
func Fn8350(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var em, b, en, N, eo, bf, bg, ar, V, ep, eq, bh, bi, bj, er, bk int32
	var es, et, W, eu, ev, ew, bl, ex, bm, ey, as, ez, eA, eB, eC, eD int32
	var eE, X, eF, eG, eH, bn, eI, eJ, bo, bp, eK, eL, eM, j, bq, eN int32
	var O, br, eO, eP, eQ, eR, eS, at, Y, eT, eU, k, bs, bt, bu, bv int32
	var eV, Z, au, bw, bx, by, eW, eX, bz, bA, bB, eY, eZ, e0, aa, bC int32
	var bD, av, e1, bE, p, P, h, bF, B, bG, e2, e3, bH, aw, ax, ay int32
	var bI, e4, e5, e6, e7, e8, e9, fa, C, az, fb, D, i, bJ, bK, aA int32
	var bL, ab, aB, fc, aC, bM, aD, bN, bO, bP, bQ, bR, bS, bT, bU, aE int32
	var fd, fe, bV, bW, ff, q, fg, E, fh, fi, bX, bY, bZ, fj, b0, b1 int32
	var b2, b3, fk, b4, b5, aF, b6, fl, b7, b8, b9, ca, cb, aG, fm, fn int32
	var cc, cd, fo, ce, ac, cf, fp, cg, fq, v, ch, F, ci, o, fr, d int32
	var fs, ft, fu, fv, fw, G, fx, fy, cj, ck, cl, fz, cm, cn, co, cp int32
	var fA, cq, cr, aH, fB, aI, fC, fD, ad, ae, cs, r, fE, e, fF, fG int32
	var fH, fI, fJ, H, fK, fL, ct, cu, cv, fM, cw, cx, cy, cz, fN, cA int32
	var cB, aJ, fO, aK, fP, fQ, af, w, I, cC, cD, ag, aL, fR, cE, aM int32
	var fS, fT, cF, aN, fU, cG, cH, ah, aO, fV, cI, cJ, cK, ai, aP, fW int32
	var cL, aj, cM, ak, cN, fX, cO, cP, cQ, cR, al, aQ, fY, cS, fZ, x int32
	var f0, f1, f2, y, aR, f3, f4, J, f5, f6, cT, cU, cV, f7, cW, cX int32
	var cY, cZ, f8, c0, c1, aS, c2, f9, c3, c4, c5, c6, c7, aT, ga, gb int32
	var c8, c9, gc, gd, K, ge, da, gf, s, gg, z, gh, gi, gj, gk, gl int32
	var gm, l, gn, gp int32
	var gq, gr, gs, db, dc, dd, de, aU, df, gt, gu, gv, gw, aV, gx, gy int64
	var am, gz, gA, dg, dh, di, aW, dj, dk, Q, aX, dl, dm, dn, aY, A int64
	var do, L, dp, dq, dr, ds, dt, du, dv, dw, gB, dx, dy, gC, dz, t int64
	var gD, gE, dA, aZ, gF, u, gG, gH, dB, a0, gI, dC, dD, R, a1, dE int64
	var dF, dG, dH, dI, gJ, dJ, dK, S, a2, dL, dM, dN, dO, dP, T, a3 int64
	var dQ, dR, dS, an, a4, dT, dU, a5, g, ao, a6, dV, dW, a7, f, gK int64
	var gL, gM, dX, gN, a8, ap, a9, aq, gO, dY, dZ, d0, d1, gP, d2, d3 int64
	var d4, d5, ba, bb, d6, d7, d8, d9, ea, eb, gQ, gR, bc, n, ec, ed int64
	var ee, bd, ef, eg, U, be, eh, ei, ej, gS, gT, gU, gV, ek, gW, el int64
	var gX, gY, gZ, g0 int64
	var g1 float64
	_ = eO
	em = m.G0
	b = em - 336
	m.G0 = b
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(en-8)))
	gq = int64(*(*int8)(unsafe.Add(a, uint32(N+40))))
	g1 = *(*float64)(unsafe.Add(a, uint32(N+16)))
	gr = *(*int64)(unsafe.Add(a, uint32(N+24)))
	gs = *(*int64)(unsafe.Add(a, uint32(N+32)))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 280 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = N
	*(*uint32)(unsafe.Add(a, uint32(b)+312)) = uint32(gs)
	*(*uint32)(unsafe.Add(a, uint32(b)+304)) = uint32(gr)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_trunc_sat_f64_s(g1)
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gq&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bg != 0 {
		goto v
	}
	ar = 8637704
w:
	db = *(*int64)(unsafe.Add(a, uint32(ar)))
	dc = db & -4294967296
	if dc == -489626271744 {
		goto x
	}
	if dc != -498216206336 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 12
	bm = base.I32_wrap_i64(db)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ey
	if bm == 0 {
		goto c
	}
	as = b - -64
	m.StepsLeft = c - 1
	ez = Fn8042(m, l0, as, b+268)
	a = m.M
	c = m.StepsLeft
	if ez == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	eA = Fn8050(m, l0, as, b+272)
	a = m.M
	c = m.StepsLeft
	if eA == 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[32])))
	m.StepsLeft = c - 1
	eE = Fn8046(m, l0, as, eD+1688, b+216)
	a = m.M
	c = m.StepsLeft
	if eE != 0 {
		goto z
	}
A:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ
c:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
g:
	l = 0
b:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+284))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	m.G0 = b + 336
	m.StepsLeft = c
	return l
B:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	goto g
m:
	bD = 0
	if base.B2i32(bC == bD)|base.B2i32(aa != 11) == bD {
		goto C
	}
	C = b + 296
	gx = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gy
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = az
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	gz = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gA
	m.StepsLeft = c - 1
	fb = Fn8290(m, l0, C, b+192)
	a = m.M
	c = m.StepsLeft
	if fb == az {
		l = az
		goto b
	}
	D = b + 312
	i = b + 208
	bJ = b + 56
	dg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	dh = 1000000000
	di = base.I64_div_s(dg, dh)
	aW = dg - di*dh
	bK = base.I32_wrap_i64(aW)
	if aW < 0 {
		goto D
	}
	aA = bK
E:
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ab = bL + aA
	if base.B2i32(aA < 0) == base.B2i32(ab < bL) {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ar = bf
	goto w
x:
	if bg == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ep
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if eq&16 == 0 {
		goto G
	}
	bi = V
H:
	bj = 0
	m.StepsLeft = c - 1
	er = Fn8047(m, l0, bi, bj, b+276)
	a = m.M
	c = m.StepsLeft
	if er == bj {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+276))
	switch bk {
	case 0, 5, 6, 7, 8, 9, 10, 11:
		goto I
	case 1:
		W = 8468080
		goto f
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = c - 1
	bh = Fn5955(m, V, l0)
	a = m.M
	c = m.StepsLeft
	if bh == 0 {
		goto l
	}
	bi = bh
	goto H
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	l = 0
	goto b
J:
	W = 8464644
	goto f
I:
	es = *(*int32)(unsafe.Add(a, uint32(b)+208))
	et = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	aa = bk
	bC = 1
	goto m
L:
	W = 8484506
	goto f
K:
	W = 8488334
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	m.StepsLeft = c - 1
	ew = Fn6542(m, l0, ar, b+208)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8522300
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8469305
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+32, 2)
	a = m.M
	c = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	if bl != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 12
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ex
	goto c
M:
	m.StepsLeft = c - 1
	Fn1062(m, bl)
	a = m.M
	c = m.StepsLeft
	goto N
O:
	bq = 0
	eN = m.G0
	O = eN - 16
	m.G0 = O
	br = 1
	if j == bq {
		at = br
		goto n
	}
	eO = 12
	eP = *(*int32)(unsafe.Add(a, _consts[83]))
	if eP <= j {
		goto P
	}
Q:
	if 12 <= uint32(j) {
		goto R
	}
	eR = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = eS
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, O)
	a = m.M
	c = m.StepsLeft
	at = 0
n:
	m.G0 = O + 16
	if at == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(j) < 9 {
		goto S
	}
	dd = 1000
T:
	if j == 6 {
		goto U
	}
	de = dd
V:
	eT = base.B2i32(j < 6)
	if j < 6 {
		goto W
	}
	aU = de
X:
	eU = m.G0
	k = eU - 32
	m.G0 = k
	bs = 1
	df = base.I64_extend_i32_u(Y)
	if df <= aU-base.I64_extend_i32_u(eT^bs) {
		goto Y
	}
Z:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bt
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	bu = k + 27
	bv = k + 16
	if Y < bt {
		goto aa
	}
	Z = Y
	au = bv
ab:
	bw = bu - au
	if bw <= 9 {
		goto ac
	}
ad:
	m.StepsLeft = c - 1
	eX = Fn622(m, au, Z)
	a = m.M
	c = m.StepsLeft
	bz = eX
ae:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(k))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 16
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, k)
	a = m.M
	c = m.StepsLeft
	bB = bA
af:
	m.G0 = k + 32
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if bB == 0 {
		l = bq
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aa = j
	bC = base.B2i32(e0 == 1)
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 726, b+16, 1)
	a = m.M
	c = m.StepsLeft
	goto c
p:
	bp = 0
	m.StepsLeft = c - 1
	eK = Fn8047(m, l0, bo, bp, b+276)
	a = m.M
	c = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	if eK == bp {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if j != 0 {
		goto O
	}
	goto o
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if X == 0 {
		goto ag
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eH&16 != 0 {
		bo = X
		goto p
	}
	m.StepsLeft = c - 1
	bn = Fn5955(m, X, l0)
	a = m.M
	c = m.StepsLeft
	if bn != 0 {
		bo = bn
		goto p
	}
	goto A
ag:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	goto o
R:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eQ = *(*int32)(unsafe.Add(a, _consts[86]))
	if j <= eQ {
		at = br
		goto n
	}
	goto Q
S:
	dd = 60
	goto T
U:
	de = 24
	goto V
W:
	aU = 1
	goto X
Y:
	gt = base.I64_rem_s(aU, df)
	if gt == 0 {
		bB = bs
		goto af
	}
	goto Z
aa:
	eV = 45
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(eV)
	Z = 0 - Y
	au = bv | 1
	goto ab
ac:
	bx = 1
	by = int32(uint32((32-base.I32_clz(Z|bx))*1233) >> 12)
	eW = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[74])))
	if bw < by-base.B2i32(uint32(Z) < uint32(eW))+bx {
		bz = bu
		goto ae
	}
	goto ad
C:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = av
	e1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(e1)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	bE = b + 208
	m.StepsLeft = c - 1
	p = Fn6851(m, l0, 25542440, 8637760, bE)
	a = m.M
	c = m.StepsLeft
	if p == av {
		l = av
		goto b
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*float64)(unsafe.Add(a, uint32(p+16))) = base.F64_convert_i64_s(gu)
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+304)))
	*(*int64)(unsafe.Add(a, uint32(p+24))) = gv | -541165879296
	gw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+312)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gw | -498216206336
	P = 2
	aV = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(p+32))) = aV
	if uint64(aV) < 18446743571198377984 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aV)&-1048576)))
	if h == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bF != p {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(P) < uint32(B) {
		goto ah
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bH = e3 + B
	if uint32(bH) < uint32(P) {
		goto h
	}
	aw = 3
	ax = bH
ai:
	if uint32(P) < uint32(B) {
		goto aj
	}
	ay = B
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = ay
	if uint32(aw) < uint32(ax) {
		goto al
	}
	bI = aw
am:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bI - ay
an:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(b)+320)))
	*(*int64)(unsafe.Add(a, uint32(p+40))) = base.I64_extend_i32_u(e9) | -539018395648
	fa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fa-16))) = base.I64_extend_i32_u(p) | -498216206336
	l = 1
	goto b
ao:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto an
h:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if e4 != 1 {
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if e5 != 0 {
		goto d
	}
	if bF != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = p
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(e7) < uint32(e8) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, h, 21)
	a = m.M
	c = m.StepsLeft
	goto d
ah:
	bG = 3
	if uint32(bG) < uint32(B) {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aw = bG
	ax = e2 + B
	goto ai
aj:
	ay = P
	goto ak
al:
	bI = ax
	goto am
ap:
	m.StepsLeft = c - 1
	e6 = Fn1126(m, h+160, h+188)
	a = m.M
	c = m.StepsLeft
	if e6 == 0 {
		goto ao
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	if aa == 5 {
		goto as
	}
	x = b + 56
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	f2 = m.G0
	y = f2 - 32
	m.G0 = y
	aR = b + 208
	m.StepsLeft = c - 1
	Fn8026(m, y, b+220, f0, aa, f1)
	a = m.M
	c = m.StepsLeft
	gT = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = gV
	f3 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(y)))
	J = *(*int32)(unsafe.Add(a, uint32(aR)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f6 = base.I32_rem_s(J, int32(100))
	if f6 != 0 {
		goto at
	}
	cT = 15
au:
	if cT&J != 0 {
		goto av
	}
	cU = 25534708
aw:
	cV = 4
	f7 = *(*int32)(unsafe.Add(a, uint32(f5<<2+cU-cV)))
	cW = J - 1601
	cX = 400
	cY = base.I32_div_s(cW, cX)
	cZ = J - 1901
	f8 = base.I32_div_s(cZ, int32(-100))
	c0 = J - 1969
	c1 = base.I32_div_s(c0, cV)
	aS = 31
	c2 = 100
	f9 = base.I32_rem_s(cZ, c2)
	c3 = 2
	ek = 86400000
	gW = base.I64_div_u_s(base.I64_extend_i32_s(f3+(f4+J*365+f7+cY+f8+c1)+(cW-cY*cX)>>(uint(aS)%32)+int32(uint32(f9)>>(uint(aS)%32))+(c0-c1<<(uint(c3)%32))>>(uint(aS)%32)-719051)*ek+46387767571200000, ek)
	c4 = 3
	c5 = base.I32_wrap_i64(gW)<<(uint(c3)%32) | c4
	c6 = 146097
	c7 = base.I32_div_u_s(c5, c6)
	el = base.I64_extend_i32_u(c5-c7*c6|c4) * 2939745
	aT = base.I32_wrap_i64(el)
	ga = base.B2i32(3598247879 < uint32(aT))
	*(*int32)(unsafe.Add(a, uint32(x))) = c7*c2 + base.I32_wrap_i64(int64(uint64(el)>>32)) + ga - 1468000
	gb = base.I32_div_u_s(aT, int32(11758980))
	c8 = gb*2141 + 132377
	if 3598247879 < uint32(aT) {
		goto ax
	}
	c9 = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = int32(uint32(c8)>>16) + c9
	gc = base.I32_div_u_s(c8&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = gc + 1
	m.G0 = y + 32
	m.StepsLeft = c - 1
	gd = Fn8290(m, l0, C, b+160)
	a = m.M
	c = m.StepsLeft
	if gd == 0 {
		goto g
	}
	K = 0
	gX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	m.StepsLeft = c - 1
	ge = Fn8306(m, l0, x, K, gX, D, K, K, K, b+192)
	a = m.M
	c = m.StepsLeft
	if ge == K {
		l = K
		goto b
	}
az:
	da = b + 192
	gf = m.G0
	s = gf - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	gg = 45
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(gg)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	m.StepsLeft = c - 1
	z = Fn6851(m, l0, 25542440, 8637760, s)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto aA
	}
aB:
	m.G0 = s + 16
	if z == 0 {
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(gi-16))) = base.I64_extend_i32_u(z) | -498216206336
	l = 1
	goto b
q:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aA = bK + 1000000000
	goto E
F:
	dj = aW>>63 + di
	dk = *(*int64)(unsafe.Add(a, uint32(bJ)))
	Q = dk + dj
	aB = base.B2i32(dj < 0) ^ base.B2i32(Q < dk)
	if 1000000000 <= ab {
		goto aC
	}
	if aB != 0 {
		goto q
	}
	dn = Q
	aC = ab
aD:
	bM = 1000000
	aD = base.I32_div_s(aC, bM)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aD
	bN = aC - aD*bM
	bO = 1000
	bP = base.I32_div_s(bN, bO)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bP
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bN - bP*bO
	aY = 1000
	A = base.I64_extend_i32_s(aD) + dn*aY
	do = base.I64_div_s(A, aY)
	L = 63
	dp = 60
	dq = base.I64_rem_s((A-do*aY)>>(uint(L)%64)+do, dp)
	bQ = 60
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = base.I32_wrap_i64(dq>>(uint(L)%64))&bQ + base.I32_wrap_i64(dq)
	dr = 60000
	ds = base.I64_div_s(A, dr)
	dt = base.I64_rem_s((A-ds*dr)>>(uint(L)%64)+ds, dp)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = base.I32_wrap_i64(dt>>(uint(L)%64))&bQ + base.I32_wrap_i64(dt)
	du = 3600000
	dv = base.I64_div_s(A, du)
	dw = base.I64_rem_s((A-dv*du)>>(uint(L)%64)+dv, int64(24))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = base.I32_wrap_i64(dw>>(uint(L)%64))&24 + base.I32_wrap_i64(dw)
	gB = base.I64_div_u_s(A+46387767571200000, int64(86400000))
	bR = 3
	bS = base.I32_wrap_i64(gB)<<2 | bR
	bT = 146097
	bU = base.I32_div_u_s(bS, bT)
	dx = base.I64_extend_i32_u(bS-bU*bT|bR) * 2939745
	aE = base.I32_wrap_i64(dx)
	fd = base.B2i32(3598247879 < uint32(aE))
	*(*int32)(unsafe.Add(a, uint32(i))) = bU*100 + base.I32_wrap_i64(int64(uint64(dx)>>32)) + fd - 1468000
	fe = base.I32_div_u_s(aE, int32(11758980))
	bV = fe*2141 + 132377
	if 3598247879 < uint32(aE) {
		goto aE
	}
	bW = 1
aF:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32(bV)>>16) + bW
	ff = base.I32_div_u_s(bV&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ff + 1
	goto ar
aC:
	aX = Q + 1
	fc = base.B2i32(aX < Q)
	if aB|fc != 0 {
		goto q
	}
	if aX < Q {
		goto aG
	}
	dl = aX
aH:
	if aB != 0 {
		goto aI
	}
	dm = dl
aJ:
	dn = dm
	aC = ab - 1000000000
	goto aD
aG:
	dl = 0
	goto aH
aI:
	dm = 1
	goto aJ
aE:
	bW = -11
	goto aF
as:
	q = b + 180
	fg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	fh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fi = base.I32_rem_s(E, int32(100))
	if fi != 0 {
		goto aK
	}
	bX = 15
aL:
	if bX&E != 0 {
		goto aM
	}
	bY = 25534708
aN:
	bZ = 4
	fj = *(*int32)(unsafe.Add(a, uint32(fh<<2+bY-bZ)))
	b0 = E - 1601
	b1 = 400
	b2 = base.I32_div_s(b0, b1)
	b3 = E - 1901
	fk = base.I32_div_s(b3, int32(-100))
	b4 = E - 1969
	b5 = base.I32_div_s(b4, bZ)
	aF = 31
	b6 = 100
	fl = base.I32_rem_s(b3, b6)
	b7 = 2
	dy = 86400000
	gC = base.I64_div_u_s(base.I64_extend_i32_s(fg+(E*365+fj+b2+fk+b5)+(b0-b2*b1)>>(uint(aF)%32)+int32(uint32(fl)>>(uint(aF)%32))+(b4-b5<<(uint(b7)%32))>>(uint(aF)%32)-719050)*dy+46387767571200000, dy)
	b8 = 3
	b9 = base.I32_wrap_i64(gC)<<(uint(b7)%32) | b8
	ca = 146097
	cb = base.I32_div_u_s(b9, ca)
	dz = base.I64_extend_i32_u(b9-cb*ca|b8) * 2939745
	aG = base.I32_wrap_i64(dz)
	fm = base.B2i32(3598247879 < uint32(aG))
	*(*int32)(unsafe.Add(a, uint32(q))) = cb*b6 + base.I32_wrap_i64(int64(uint64(dz)>>32)) + fm - 1468000
	fn = base.I32_div_u_s(aG, int32(11758980))
	cc = fn*2141 + 132377
	if 3598247879 < uint32(aG) {
		goto aO
	}
	cd = 1
aP:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(cc)>>16) + cd
	fo = base.I32_div_u_s(cc&65535, int32(2141))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fo + ce
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ac+271820) < 547580 {
		v = ce
		goto e
	}
	if ac < 0 {
		goto aQ
	}
	if ac != 275760 {
		v = 0
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cg != 9 {
		goto aR
	}
	fq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	v = base.B2i32(fq < 14)
e:
	if v == 0 {
		goto aS
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	ci = b + 208
	o = b + 56
	fr = m.G0
	d = fr - 128
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = t
	fs = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fs
	gD = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = gD
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = t
	m.StepsLeft = c - 1
	ft = Fn8284(m, l0, D, d+88, d+48)
	a = m.M
	c = m.StepsLeft
	if ft == F {
		ad = F
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if fu != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(d)+96))
	G = *(*int32)(unsafe.Add(a, uint32(d)+88))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+92))
	fy = base.I32_rem_s(G, int32(100))
	if fy != 0 {
		goto aU
	}
	cj = 15
aV:
	if cj&G != 0 {
		goto aW
	}
	ck = 25534708
aX:
	cl = 4
	fz = *(*int32)(unsafe.Add(a, uint32(fx<<2+ck-cl)))
	cm = G - 1601
	cn = 400
	co = base.I32_div_s(cm, cn)
	cp = G - 1901
	fA = base.I32_div_s(cp, int32(-100))
	cq = G - 1969
	cr = base.I32_div_s(cq, cl)
	aH = 31
	fB = base.I32_rem_s(cp, int32(100))
	dA = 86400
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_s(fw+(G*365+fz+co+fA+cr)+(cm-co*cn)>>(uint(aH)%32)+int32(uint32(fB)>>(uint(aH)%32))+(cq-cr<<2)>>(uint(aH)%32)-719051)*dA - dA
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aZ
	m.StepsLeft = c - 1
	aI = Fn8281(m, l0, D, d+32, d+8)
	a = m.M
	c = m.StepsLeft
	if aI == 0 {
		ad = aI
		goto i
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if fC == 0 {
		goto aY
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fD
	gF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = gF
	ad = aI
i:
	m.G0 = d + 128
	if ad == 0 {
		l = F
		goto b
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	cs = b + 180
	r = b + 160
	fE = m.G0
	e = fE - 128
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = u
	fF = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = fF
	gG = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = gG
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = u
	m.StepsLeft = c - 1
	fG = Fn8284(m, l0, D, e+88, e+48)
	a = m.M
	c = m.StepsLeft
	if fG == ae {
		af = ae
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if fH != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+96))
	H = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+92))
	fL = base.I32_rem_s(H, int32(100))
	if fL != 0 {
		goto a0
	}
	ct = 15
a1:
	if ct&H != 0 {
		goto a2
	}
	cu = 25534708
a3:
	cv = 4
	fM = *(*int32)(unsafe.Add(a, uint32(fK<<2+cu-cv)))
	cw = H - 1601
	cx = 400
	cy = base.I32_div_s(cw, cx)
	cz = H - 1901
	fN = base.I32_div_s(cz, int32(-100))
	cA = H - 1969
	cB = base.I32_div_s(cA, cv)
	aJ = 31
	fO = base.I32_rem_s(cz, int32(100))
	dB = 86400
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_s(fJ+(H*365+fM+cy+fN+cB)+(cw-cy*cx)>>(uint(aJ)%32)+int32(uint32(fO)>>(uint(aJ)%32))+(cA-cB<<2)>>(uint(aJ)%32)-719051)*dB - dB
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a0
	m.StepsLeft = c - 1
	aK = Fn8281(m, l0, D, e+32, e+8)
	a = m.M
	c = m.StepsLeft
	if aK == 0 {
		af = aK
		goto j
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if fP == 0 {
		goto a4
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fQ
	gI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = gI
	af = aK
j:
	m.G0 = e + 128
	if af == 0 {
		l = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	w = b + 144
	I = b + 128
	cC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ag = cD - cC
	if base.B2i32(0 < cC) == base.B2i32(ag < cD) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bX = 3
	goto aL
aM:
	bY = 25534656
	goto aN
aO:
	cd = -11
	goto aP
aQ:
	if ac != -271821 {
		v = 0
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cf == 4 {
		fp = *(*int32)(unsafe.Add(a, uint32(q)+8))
		v = base.B2i32(18 < fp)
		goto e
	}
	v = base.B2i32(3 < cf)
	goto e
aR:
	v = base.B2i32(cg < 10)
	goto e
aS:
	ch = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, ch, 1)
	a = m.M
	c = m.StepsLeft
	l = ch
	goto b
aY:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	fv = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fv
	gE = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = gE
	ad = 1
	goto i
aU:
	cj = 3
	goto aV
aW:
	ck = 25534656
	goto aX
a4:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fI
	gH = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(r))) = gH
	af = 1
	goto j
a0:
	ct = 3
	goto a1
a2:
	cu = 25534656
	goto a3
a6:
	aM = b + 248
	fS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if dH == dI {
		goto a7
	}
	cF = base.B2i32(dH < dI)
a8:
	if cF != 0 {
		goto a9
	}
	aN = aM
ba:
	gJ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gJ
	fU = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fU
	cG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = cH - cG
	if base.B2i32(0 < cG) == base.B2i32(ah < cH) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dC = *(*int64)(unsafe.Add(a, uint32(I)))
	dD = *(*int64)(unsafe.Add(a, uint32(r)))
	R = dD - dC
	aL = base.B2i32(0 < dC) ^ base.B2i32(R < dD)
	if ag < 0 {
		goto bc
	}
	if aL != 0 {
		goto r
	}
	cE = ag
	dG = R
bd:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(w))) = dG
	goto a6
bc:
	a1 = R - 1
	fR = base.B2i32(R <= a1)
	if aL|fR != 0 {
		goto r
	}
	if R <= a1 {
		goto be
	}
	dE = a1
bf:
	if aL != 0 {
		goto bg
	}
	dF = dE
bh:
	cE = ag + 1000000000
	dG = dF
	goto bd
be:
	dE = 0
	goto bf
bg:
	dF = -1
	goto bh
a7:
	cF = base.B2i32(uint32(fS) < uint32(fT))
	goto a8
a9:
	aN = w
	goto ba
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ai = cK - cJ
	if base.B2i32(0 < cJ) == base.B2i32(ai < cK) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	dJ = *(*int64)(unsafe.Add(a, uint32(o)))
	dK = *(*int64)(unsafe.Add(a, uint32(r)))
	S = dK - dJ
	aO = base.B2i32(0 < dJ) ^ base.B2i32(S < dK)
	if ah < 0 {
		goto bk
	}
	if aO != 0 {
		goto s
	}
	cI = ah
	dN = S
bl:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cI
	*(*int64)(unsafe.Add(a, uint32(w))) = dN
	goto bi
bk:
	a2 = S - 1
	fV = base.B2i32(S <= a2)
	if aO|fV != 0 {
		goto s
	}
	if S <= a2 {
		goto bm
	}
	dL = a2
bn:
	if aO != 0 {
		goto bo
	}
	dM = dL
bp:
	cI = ah + 1000000000
	dN = dM
	goto bl
bm:
	dL = 0
	goto bn
bo:
	dM = -1
	goto bp
bq:
	aj = b + 112
	an = *(*int64)(unsafe.Add(a, uint32(I)))
	a4 = 1000000000
	dT = an * a4
	cM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dU = dT + base.I64_extend_i32_s(cM)
	*(*int64)(unsafe.Add(a, uint32(aj))) = dU
	a5 = 32
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(dU) < uint64(dT))) + (base.I64_extend_i32_s(cM>>31) + an>>63&-1000000000 + int64(uint64(int64(uint64(an)>>(uint(a5)%64))*a4+int64(uint64(an&4294967295*a4)>>(uint(a5)%64)))>>(uint(a5)%64)))
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ak = b + 96
	ao = *(*int64)(unsafe.Add(a, uint32(w)))
	a6 = 1000000000
	dV = ao * a6
	cN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dW = dV + base.I64_extend_i32_s(cN)
	*(*int64)(unsafe.Add(a, uint32(ak))) = dW
	a7 = 32
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(dW) < uint64(dV))) + (base.I64_extend_i32_s(cN>>31) + ao>>63&-1000000000 + int64(uint64(int64(uint64(ao)>>(uint(a7)%64))*a6+int64(uint64(ao&4294967295*a6)>>(uint(a7)%64)))>>(uint(a7)%64)))
	f = *(*int64)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	switch fX {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto bt
	case 3:
		goto bu
	case 4:
		goto bv
	case 5:
		goto bw
	case 6:
		goto bx
	case 7:
		goto by
	case 8:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	dO = *(*int64)(unsafe.Add(a, uint32(o)))
	dP = *(*int64)(unsafe.Add(a, uint32(aM)))
	T = dP - dO
	aP = base.B2i32(0 < dO) ^ base.B2i32(T < dP)
	if ai < 0 {
		goto bA
	}
	if aP != 0 {
		goto t
	}
	cL = ai
	dS = T
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cL
	*(*int64)(unsafe.Add(a, uint32(I))) = dS
	goto bq
bA:
	a3 = T - 1
	fW = base.B2i32(T <= a3)
	if aP|fW != 0 {
		goto t
	}
	if T <= a3 {
		goto bC
	}
	dQ = a3
bD:
	if aP != 0 {
		goto bE
	}
	dR = dQ
bF:
	cL = ai + 1000000000
	dS = dR
	goto bB
bC:
	dQ = 0
	goto bD
bE:
	dR = -1
	goto bF
a:
	ec = n * f
	ed = 1000000000
	ee = base.I64_div_s(ec, ed)
	bd = ec - ee*ed
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd>>63 + ee
	cO = base.I32_wrap_i64(bd)
	if bd < 0 {
		goto bG
	}
	cP = cO
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = cR + cQ
	if base.B2i32(cQ < 0) == base.B2i32(al < cR) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = bc
	goto a
br:
	gQ = base.I64_rem_s(g, f)
	gR = base.I64_div_s(g, f)
	bc = base.I64_extend_i32_u(base.B2i32(0 < gQ)) + gR
	goto k
bz:
	if g <= 0 {
		goto bJ
	}
	ba = 1
bK:
	bb = base.I64_div_s(g, f)
	d6 = g - bb*f
	d7 = d6 >> 63
	d8 = (d6 ^ d7 - d7) << 1
	if uint64(f) < uint64(d8) {
		goto bL
	}
	d9 = 0
bM:
	if f == d8 {
		goto bN
	}
	ea = 0
bO:
	if base.I32_wrap_i64(bb)&1 != 0 {
		goto bP
	}
	eb = 0
bQ:
	n = d9 + bb + eb
	goto a
by:
	gP = base.I64_div_s(g, f)
	if g <= 0 {
		goto bR
	}
	d2 = 1
bS:
	d3 = base.I64_rem_s(g, f)
	d4 = d3 >> 63
	if uint64(f) < uint64((d3^d4-d4)<<1) {
		goto bT
	}
	d5 = 0
bU:
	n = gP + d5
	goto a
bx:
	gO = base.I64_div_s(g, f)
	if g <= 0 {
		goto bV
	}
	dY = 1
bW:
	dZ = base.I64_rem_s(g, f)
	d0 = dZ >> 63
	if uint64(f) <= uint64((dZ^d0-d0)<<1) {
		goto bX
	}
	d1 = 0
bY:
	n = gO + d1
	goto a
bw:
	a9 = base.I64_div_s(g, f)
	aq = base.I64_rem_s(g, f)
	if aq < 0 {
		goto bZ
	}
	if aq == 0 {
		bc = a9
		goto k
	}
	n = a9 + base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(aq<<1)))
	goto a
bv:
	a8 = base.I64_div_s(g, f)
	ap = base.I64_rem_s(g, f)
	if 0 < ap {
		goto b0
	}
	if 0 <= ap {
		bc = a8
		goto k
	}
	n = a8 - base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(0-ap<<1)))
	goto a
bu:
	gN = base.I64_div_s(g, f)
	n = gN
	goto a
bt:
	gM = base.I64_div_s(g, f)
	dX = base.I64_rem_s(g, f)
	n = gM + dX>>63 + base.I64_extend_i32_u(base.B2i32(0 < dX))
	goto a
bs:
	gK = base.I64_div_s(g, f)
	gL = base.I64_rem_s(g, f)
	n = gK + gL>>63
	goto a
b0:
	n = a8 + base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(ap<<1)))
	goto a
bZ:
	n = a9 - base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(0-aq<<1)))
	goto a
bV:
	dY = -1
	goto bW
bX:
	d1 = dY
	goto bY
bR:
	d2 = -1
	goto bS
bT:
	d5 = d2
	goto bU
bJ:
	ba = -1
	goto bK
bL:
	d9 = ba
	goto bM
bN:
	ea = ba
	goto bO
bP:
	eb = ea
	goto bQ
bG:
	cP = cO + 1000000000
	goto bH
b1:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fZ
	gS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gS
	goto az
u:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ef = *(*int64)(unsafe.Add(a, uint32(aj)))
	eg = *(*int64)(unsafe.Add(a, uint32(o)))
	U = eg + ef
	aQ = base.B2i32(ef < 0) ^ base.B2i32(U < eg)
	if 1000000000 <= al {
		goto b2
	}
	if aQ != 0 {
		goto u
	}
	cS = al
	ej = U
b3:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(ak))) = ej
	goto b1
b2:
	be = U + 1
	fY = base.B2i32(be < U)
	if aQ|fY != 0 {
		goto u
	}
	if be < U {
		goto b4
	}
	eh = be
b5:
	if aQ != 0 {
		goto b6
	}
	ei = eh
b7:
	cS = al - 1000000000
	ej = ei
	goto b3
b4:
	eh = 0
	goto b5
b6:
	ei = 1
	goto b7
at:
	cT = 3
	goto au
av:
	cU = 25534656
	goto aw
ax:
	c9 = -11
	goto ay
aA:
	gY = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*float64)(unsafe.Add(a, uint32(z+16))) = base.F64_convert_i64_s(gY)
	gZ = int64(*(*uint32)(unsafe.Add(a, uint32(da)+8)))
	*(*int64)(unsafe.Add(a, uint32(z+24))) = gZ | -541165879296
	g0 = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	*(*int64)(unsafe.Add(a, uint32(s))) = g0 | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, z, 2, s)
	a = m.M
	c = m.StepsLeft
	gh = int32(*(*int8)(unsafe.Add(a, uint32(b+320))))
	*(*int64)(unsafe.Add(a, uint32(z+40))) = base.I64_extend_i32_u(gh) | -539018395648
	goto aB
}
func Fn9272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, cT, b, aw, cU, I, d, s, cV, i, t, ax, ay, az, cW, J int32
	var u, aA, cX, aB, aC, aD, f, aE, K, L, N, aF, cY, O, aG, aH int32
	var P, Q, aI, cZ, R, aJ, aK, S, aL, T, c0, U, aM, aN, v, c1 int32
	var V, c2, c3, aO, W, aP, w, X, aQ, aR, aS, Y, x, aT, c4, aU int32
	var aV, y, aW, aX, Z, c5, aY, z, aZ, c6, aa, c7, c8, a0, ab, a1 int32
	var A, ac, a2, a3, a4, ad, B, a5, c9, a6, a7, C, a8, g, a9, h int32
	var ba, da, bb, bc, bd, db, dc, be, dd, bf, de, bg, df, dg, bh, dh int32
	var bi, di, bj, bk, dj, bl, bm, bn, dk, dl, bo, dm, bp, dn, bq, do int32
	var dp, br, dq, bs, dr, bt, bu, ds, bv, bw, bx, dt, du, by, dv, bz int32
	var dw, bA, dx, dy, bB, dz, bC, dA, bD, bE, dB, bF, bG, bH, dC, dD int32
	var bI, dE, bJ, dF, bK, dG, dH, bL, dI, bM, dJ, bN, bO, dK, dL, bP int32
	var bQ, bR, dM, dN, bS, dO, bT, dP, bU, dQ, dR, bV, dS, bW, dT, bX int32
	var bY, dU, dV, bZ, b0, b1, dW, dX, b2, dY, b3, dZ, b4, d0, d1, b5 int32
	var d2, b6, d3, b7, b8, b9, ca, cb, cc, d4, ae, j, af, d5, ag, cd int32
	var D, ce, d6, cf, cg, ch, d7, ci, cj, d8, ck, d9, ah, cl, cm, ea int32
	var cn, eb, ai, aj, ak, al, k, am, ec, co, ed, an, cp, ao, cq, cr int32
	var ee, l, cs, ef, ap, n, eg, aq, ct, E, cu, eh, cv, cw, cx, ei int32
	var cy, cz, ej, cA, ek, ar, cB, cC, el, cD, em, cE, o, p, F, q int32
	var G, as, cF, cG, cH, cI, cJ, e, r, cK, en, cL, at, au, cM, av int32
	var cN, cO, cP, eo, ep, eq, cQ, er, cR, es, cS int32
	_ = cV
	H = 0
	cT = m.G0
	b = cT - 672
	m.G0 = b
	aw = 232
	base.MemoryFill(m, b+432, H, aw)
	base.MemoryFill(m, b+192, H, aw)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25837860
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if I < H {
		goto u
	}
	d = I >> 5
v:
	s = 0
	cV = base.B2i32(s < d)
	if s < d {
		goto w
	}
	i = s
x:
	t = d >> 31 & d
	ax = t << 1
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(ay)
	az = l1 + 6
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I&ay != 0 {
		goto y
	}
	J = cW
z:
	if s < d {
		goto A
	}
B:
	f = b + 136
C:
	if d <= 0 {
		goto p
	}
	aE = 1
	K = ax + J
	L = K
	N = -2 - t<<(uint(aE)%32)
	aF = i << (uint(aE) % 32)
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if cY != 79 {
		goto E
	}
	if N != 0 {
		g = f
		goto a
	}
F:
	aH = 1
	P = K
	Q = -2 - t<<(uint(aH)%32)
	aI = i << (uint(aH) % 32)
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if cZ != 107 {
		goto H
	}
	if Q != 0 {
		g = f
		goto a
	}
I:
	aK = 1
	S = -2 - t<<(uint(aK)%32)
	aL = i << (uint(aK) % 32)
	T = K
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if c0 != 75 {
		goto K
	}
	if S != 0 {
		g = f
		goto a
	}
p:
	aN = 97
	v = 0
	c1 = m.G0
	V = c1 - 16
	m.G0 = V
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(V)+14)) = uint16(aN)
	if aO&2 != 0 {
		goto L
	}
	W = c2
M:
	aP = base.I32_extend16_s(aO)
	if aP < 0 {
		goto N
	}
	w = aP >> 5
O:
	if v < w {
		goto P
	}
	X = w
Q:
	aQ = w - X
	if d < aQ {
		goto R
	}
	aR = aQ
S:
	aS = 0
	if aS <= d {
		goto T
	}
	Y = aS
U:
	if Y <= 0 {
		y = v
		goto q
	}
	x = W + X<<1
	aT = Y << 1
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if aN == c4 {
		goto W
	}
	aU = 2
	aV = aT - aU
	if aV != 0 {
		x = x + aU
		aT = aV
		goto V
	}
	y = v
q:
	m.G0 = V + 16
	if y != 0 {
		goto X
	}
	aW = -1
Y:
	if aW != -1 {
		g = f
		goto a
	}
	aX = 98
	Z = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aY < Z {
		goto Z
	}
	z = aY >> 5
aa:
	aZ = 0
	c6 = m.G0
	aa = c6 - 16
	m.G0 = aa
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(aa)+14)) = uint16(aX)
	if a0&2 != 0 {
		goto ab
	}
	ab = c7
ac:
	a1 = base.I32_extend16_s(a0)
	if a1 < 0 {
		goto ad
	}
	A = a1 >> 5
ae:
	if Z < A {
		goto af
	}
	ac = A
ag:
	a2 = A - ac
	if z < a2 {
		goto ah
	}
	a3 = a2
ai:
	a4 = 0
	if a4 <= z {
		goto aj
	}
	ad = a4
ak:
	if ad <= 0 {
		C = aZ
		goto r
	}
	B = ab + ac<<1
	a5 = ad << 1
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if aX == c9 {
		goto am
	}
	a6 = 2
	a7 = a5 - a6
	if a7 != 0 {
		B = B + a6
		a5 = a7
		goto al
	}
	C = aZ
r:
	m.G0 = aa + 16
	if C != 0 {
		goto an
	}
	a8 = -1
ao:
	if a8 != -1 {
		g = f
		goto a
	}
	b8 = l1 + 16
	b9 = l1 + 8
	ca = az
	cb = 1
	cc = l1 + 4
ap:
	d4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(cc))))
	if ae < 0 {
		goto aq
	}
	j = ae >> 5
ar:
	if j <= 0 {
		goto s
	}
	af = b + 172
	d5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ae&2 != 0 {
		goto as
	}
	ag = d5
at:
	cd = 0
	if j != 1 {
		goto au
	}
	cl = cd
av:
	cm = 1
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(ag+cl<<(uint(cm)%32)))))
	cn = af + ea<<24>>22
	eb = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = eb + cm
s:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ai)
	aj = b - 68
	ak = -1
	al = ai
	k = 56632
	am = ai
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	co = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(co)+28))
	an = ak*12 + 8
	cp = ak
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = cp + 1
	if ed <= ao {
		cN = al
		cO = am
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(co)))
	cr = an + 12
	ee = *(*int32)(unsafe.Add(a, uint32(cq+an+4)))
	if ee < 0 {
		an = cr
		cp = ao
		goto ax
	}
	l = *(*int32)(unsafe.Add(a, uint32(cr+cq)))
	cs = 0
	base.MemoryFill(m, b+192, cs, int32(232))
	ef = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if ap < cs {
		goto az
	}
	n = ap >> 5
aA:
	if n <= 0 {
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ap&2 != 0 {
		goto aB
	}
	aq = eg
aC:
	ct = 0
	if n != 1 {
		goto aD
	}
	cB = ct
aE:
	cC = 1
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aq+cB<<(uint(cC)%32)))))
	cD = aj + el<<24>>22
	em = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = em + cC
t:
	cE = 0
	o = cE
	p = cE
	F = 1
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+432+p)))
	G = *(*int32)(unsafe.Add(a, uint32(b+192+p)))
	if q == G {
		e = o
		r = F
		goto b
	}
	as = 0
	if base.B2i32(q == as)|base.B2i32(G == as) == as {
		goto aG
	}
	e = o + 4096
	r = 255
b:
	cK = p + 4
	if cK != 232 {
		o = e
		p = cK
		F = r
		goto aF
	}
	en = base.B2i32(e < k)
	if e != 0 {
		goto aH
	}
	cL = 1
aI:
	if cL != 0 {
		goto aJ
	}
	au = al
aK:
	if e < k {
		goto aL
	}
	cM = k
aM:
	if e < k {
		goto aN
	}
	av = am
aO:
	if e != 0 {
		ak = ao
		al = au
		k = cM
		am = av
		goto aw
	}
	cN = au
	cO = av
ay:
	cP = 255
	if cb|base.B2i32(cN&cP == cP) == 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25837860
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if ep&4 == 0 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cQ = eq - 4
	er = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = er - 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cR != 0 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cS = es - 4
	if cS == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, cS)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = b + 672
	m.StepsLeft = c
	return cO
u:
	d = cU
	goto v
w:
	i = d
	goto x
y:
	J = az
	goto z
a:
	a9 = 0
	m.StepsLeft = c - 1
	h = Fn8750(m, b+128, l1, a9)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7995426
	ba = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7733282
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	da = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if bb < a9 {
		goto aR
	}
	bc = bb >> 5
aS:
	bd = 1
	m.StepsLeft = c - 1
	Fn8777(m, h, bc, b - -64, bd, b, bd)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if db&4 == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = dc - 4
	dd = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = dd - 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = de - 4
	if bg == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, bg)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25837860
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if df&4 == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = dg - 4
	dh = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dh - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bj = di - 4
	if bj == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, bj)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5177378
	bk = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7733282
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	dj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if bl < 0 {
		goto aT
	}
	bm = bl >> 5
aU:
	bn = 1
	m.StepsLeft = c - 1
	Fn8777(m, h, bm, b - -64, bn, b, bn)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dk&4 == 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = dl - 4
	dm = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dm - 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = dn - 4
	if bq == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, bq)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25837860
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if do&4 == 0 {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	br = dp - 4
	dq = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dq - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs != 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bt = dr - 4
	if bt == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, bt)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7012386
	bu = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4718626
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	ds = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if bv < 0 {
		goto aV
	}
	bw = bv >> 5
aW:
	bx = 1
	m.StepsLeft = c - 1
	Fn8777(m, h, bw, b - -64, bx, b, bx)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dt&4 == 0 {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	by = du - 4
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dv - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = dw - 4
	if bA == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bA)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25837860
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if dx&4 == 0 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bB = dy - 4
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dz - 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bC != 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = dA - 4
	if bD == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, bD)
	a = m.M
	c = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4915234
	bE = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6815778
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	dB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if bF < 0 {
		goto aX
	}
	bG = bF >> 5
aY:
	bH = 1
	m.StepsLeft = c - 1
	Fn8777(m, h, bG, b - -64, bH, b, bH)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dC&4 == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = dD - 4
	dE = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dE - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = dF - 4
	if bK == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, bK)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25837860
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if dG&4 == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = dH - 4
	dI = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dI - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bN = dJ - 4
	if bN == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, bN)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 6357026
	bO = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	dK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dK)
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	dL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if bP < 0 {
		goto aZ
	}
	bQ = bP >> 5
a0:
	bR = 0
	m.StepsLeft = c - 1
	Fn8777(m, h, bQ, b - -64, 1, b, bR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dM&4 == bR {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bS = dN - 4
	dO = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = dO - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = dP - 4
	if bU == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, bU)
	a = m.M
	c = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25837860
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if dQ&4 == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bV = dR - 4
	dS = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = dS - 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW != 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bX = dT - 4
	if bX == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, bX)
	a = m.M
	c = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 6422562
	bY = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	dU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	dV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if bZ < 0 {
		goto a1
	}
	b0 = bZ >> 5
a2:
	b1 = 0
	m.StepsLeft = c - 1
	Fn8777(m, h, b0, b - -64, 1, b, b1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dW&4 == b1 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b2 = dX - 4
	dY = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = dY - 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if b3 != 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = dZ - 4
	if b4 == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, b4)
	a = m.M
	c = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25837860
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if d0&4 == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b5 = d1 - 4
	d2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	if b6 != 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b7 = d3 - 4
	if b7 == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, b7)
	a = m.M
	c = m.StepsLeft
o:
	b8 = b + 144
	b9 = g
	ca = b + 134
	cb = 0
	cc = b + 132
	goto ap
a3:
	aD = b + 136
	if u != -2 {
		g = aD
		goto a
	}
	f = aD
	goto C
A:
	u = ax
	aA = i << 1
a4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(u+J))))
	if cX == 122 {
		goto a3
	}
	aB = 2
	aC = aA - aB
	if aC != 0 {
		u = u + aB
		aA = aC
		goto a4
	}
	goto B
E:
	O = 2
	aG = aF - O
	if aG != 0 {
		L = L + O
		N = N - O
		aF = aG
		goto D
	}
	goto F
H:
	R = 2
	aJ = aI - R
	if aJ != 0 {
		P = P + R
		Q = Q - R
		aI = aJ
		goto G
	}
	goto I
K:
	U = 2
	aM = aL - U
	if aM != 0 {
		S = S - U
		aL = aM
		T = T + U
		goto J
	}
	goto p
L:
	W = l1 + 6
	goto M
N:
	w = c3
	goto O
P:
	X = v
	goto Q
R:
	aR = d
	goto S
T:
	Y = aR
	goto U
W:
	y = x
	goto q
X:
	aW = (y - W) >> 1
	goto Y
Z:
	z = c5
	goto aa
ab:
	ab = l1 + 6
	goto ac
ad:
	A = c8
	goto ae
af:
	ac = Z
	goto ag
ah:
	a3 = z
	goto ai
aj:
	ad = a3
	goto ak
am:
	C = B
	goto r
an:
	a8 = (C - ab) >> 1
	goto ao
aR:
	bc = da
	goto aS
aT:
	bm = dj
	goto aU
aV:
	bw = ds
	goto aW
aX:
	bG = dB
	goto aY
aZ:
	bQ = dL
	goto a0
a1:
	b0 = dV
	goto a2
aq:
	j = d4
	goto ar
as:
	ag = ca
	goto at
au:
	D = ag
	ce = cd
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	cf = 24
	cg = 22
	ch = af + d6<<(uint(cf)%32)>>(uint(cg)%32)
	d7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = d7 + ci
	cj = 2
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(D+cj))))
	ck = af + d8<<(uint(cf)%32)>>(uint(cg)%32)
	d9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = d9 + ci
	ah = ce + cj
	if j&2147483646 != ah {
		D = D + 4
		ce = ah
		goto a5
	}
	if j&1 == 0 {
		goto s
	}
	cl = ah
	goto av
az:
	n = ef
	goto aA
aB:
	aq = l + 6
	goto aC
aD:
	E = aq
	cu = ct
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	cv = 24
	cw = 22
	cx = aj + eh<<(uint(cv)%32)>>(uint(cw)%32)
	ei = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ei + cy
	cz = 2
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(E+cz))))
	cA = aj + ej<<(uint(cv)%32)>>(uint(cw)%32)
	ek = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ek + cy
	ar = cu + cz
	if n&2147483646 != ar {
		E = E + 4
		cu = ar
		goto a6
	}
	if n&1 == 0 {
		goto t
	}
	cB = ar
	goto aE
aG:
	if p != 48 {
		goto a7
	}
	cF = 2
	cG = base.B2i32(cF < G)
	if cG|base.B2i32(q < 3) != 0 {
		goto a8
	}
	cH = 1
a9:
	if cH != 0 {
		e = o + 256
		r = F
		goto b
	}
a7:
	cI = q - G
	cJ = cI >> 31
	e = o + (cI ^ cJ - cJ)
	r = F
	goto b
a8:
	cH = cG & base.B2i32(q <= cF)
	goto a9
aH:
	cL = en
	goto aI
aJ:
	if e != 0 {
		goto ba
	}
	at = 0
bb:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(at)
	au = at
	goto aK
ba:
	at = r
	goto bb
aL:
	cM = e
	goto aM
aN:
	av = l
	goto aO
aP:
	eo = 2
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(eo)
	goto aQ
}
func Fn9273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bV, c, bW, bX, bY, bZ, ax, H, I, ay, az, aA, u, aB, X int32
	var b0, b1, J, b2, Y, b3, b4, v, w, aC, Z, aD, b5, aE, b6, b7 int32
	var aF, aa, aG, ab, ac, ad, K, aH, ae, af, b8, b9, ca, aI, cb, cc int32
	var x, cd, L, ag, aJ, ce, cf, cg, ch, ci, cj, ck, ah, aK, cl, cm int32
	var cn, co, q, aL, y, aM, ai, cp, cq, N, cr, aj, cs, ct, z, l int32
	var aN, ak, aO, cu, aP, cv, cw, aQ, cx, cy, cz, cA, cB, cC, cD, cE int32
	var r, aR, A, aS, al, cF, cG, O, cH, am, cI, cJ, B, C, aT, an int32
	var aU, cK, aV, cL, cM, aW, cN, cO, cP, P, cQ, k, cR, aX, aY, aZ int32
	var cS, e, f, ao, cT, ap, cU, aq, a0, ar, as, a1, cV, a2, a3, a4 int32
	var a5, a6, a7, a8, g, h, a9, cW, ba, cX, bb, cY, bc, cZ, Q, c0 int32
	var c1, c2, c3, bd, be, bf, c4, c5, c6, bg, c7, bh, c8, bi, c9, da int32
	var db, dc, bj, dd, bk, de, df, D, dg, R, at, bl, dh, di, dj, E int32
	var bm, dk, bn, bo, dl, dm, bp, d, i, j, au, dn, do, dp, s, dq int32
	var dr, ds, dt, du, bq, dv, br, dw, bs, dx, dy, bt, dz, bu, dA, bv int32
	var dB, bw, dC, dD, bx, dE, F, by, dF, bz, bA, n, t, dG, o, dH int32
	var bB, dI, av, p, bC, S, dJ, dK, T, U, bD, V, dL, dM, bE, bF int32
	var aw, bG, bH, bI, bJ, bK, bL, W, dN, dO, bM, dP, bN, bO, dQ, dR int32
	var dS, dT, dU, bP, dV, bQ, dW, bR, dX, dY, dZ, bS, d0, bT, d1, bU int32
	_, _, _, _ = dn, dr, ds, dJ
	G = 0
	bV = m.G0
	c = bV - 240
	m.G0 = c
	bW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G < bW {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32, int32, int32))(m, c+52, l2, l4)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bZ {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ax <= 0 {
		goto a
	}
	H = G
	I = G
	ay = ax
	az = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aA != 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(b2+H)))
	if 0 <= Y {
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	v = J
	w = b4 + Y&2147483647
f:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aC != 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+H)))
	aF = b7
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aF
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if base.B2i32(aa == 0)|base.B2i32(aa != aG) != 0 {
		ae = aa
		af = aG
		goto o
	}
	ab = w + 1
	ac = 25868785
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if K == 0 {
		ae = K
		af = ad
		goto o
	}
	aH = 1
	if K == ad {
		ab = ab + aH
		ac = ac + aH
		goto C
	}
	ae = K
	af = ad
o:
	if ae-af == 0 {
		goto D
	}
	ah = ay
E:
	aK = az + 1
	if aK < ah {
		H = H + 4
		I = I + 2
		ay = ah
		az = aK
		goto x
	}
a:
	m.G0 = c + 240
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	dF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dF {
		goto p
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if bz&1 != 0 {
		goto F
	}
	bA = bz & 30
G:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bA)
	n = c + 164
	t = l0 + 8
	dG = m.G0
	o = dG - 32
	m.G0 = o
	dH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dH {
		goto q
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bB&1 != 0 {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = base.I32_extend16_s(bB)
	if av < 0 {
		goto H
	}
	p = av >> 5
I:
	bC = p & (p >> 31)
	S = p - bC
	dJ = base.B2i32(S < 17)
	if S < 17 {
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av&2 != 0 {
		goto J
	}
	T = dK
K:
	U = T + bC<<1
	if U != 25868912 {
		goto L
	}
M:
	bF = 16
	if p <= bF {
		goto N
	}
	aw = p
O:
	bG = 16
	bH = aw - bG
	bI = p - bH
	if bI < bG {
		goto r
	}
	bJ = T + bH<<1
	if bJ != 25868960 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 25868960
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 25868912
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bN < 0 {
		goto R
	}
	bO = bN >> 5
S:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	m.StepsLeft = b - 1
	m.T0[dR].(func(*base.Module, int32, int32, int32, int32))(m, n, 17, bO-16, t)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = o + 32
	dS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dS <= 0 {
		goto p
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dT&4 == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bP = dU - 4
	dV = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = dV - 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bR = dW - 4
	if bR == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
i:
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(dX)
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25837860
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if dY&4 == 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	bS = dZ - 4
	d0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	bU = d1 - 4
	if bU == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	if F <= 1023 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = F
	by = 65512
U:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = x
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = F + 1
	goto g
V:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+44))
	m.StepsLeft = b - 1
	m.T0[cm].(func(*base.Module, int32, int32, int32))(m, c+28, l2, l4)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cn {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if co <= 0 {
		goto a
	}
	q = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aL != 0 {
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(cr+q<<2)))
	if 0 <= aj {
		goto Y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)+12))
	z = N
	l = ct + aj&2147483647
j:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aN != 0 {
		goto Z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+q<<2)))
	aQ = cw
aa:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aQ
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if cz != 2 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cA {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32, int32, int32))(m, c+76, l2, l4)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cD {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if cE <= 0 {
		goto t
	}
	r = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aR != 0 {
		goto ac
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	am = *(*int32)(unsafe.Add(a, uint32(cH+r<<2)))
	if 0 <= am {
		goto ad
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = O
	C = cJ + am&2147483647
k:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aT != 0 {
		goto ae
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+r<<2)))
	aW = cM
af:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aW
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if P == 0 {
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if cQ != 0 {
		goto c
	}
	switch P - 66 {
	case 0, 31:
		goto ag
	default:
	case 5:
		k = 0
		goto b
	case 11:
		goto ah
	case 34:
		goto ai
	case 55:
		goto aj
	}
	if P&223 == 72 {
		goto ak
	}
	if P != 109 {
		goto c
	}
	k = 12
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cR {
		goto a
	}
	aX = int32(base.Ui32(int32(7847))>>(uint(k)%32)) & 1
	if aX == 0 {
		goto al
	}
	aY = 2
	aZ = k << (uint(aY) % 32)
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	e = c + 164
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if l != 0 {
		goto am
	}
l:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+72))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.StepsLeft = b - 1
	bj = Fn8593(m, dc, e)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto an
	}
ao:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = bk
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+16))
	m.StepsLeft = b - 1
	D = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+236, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 25837860
	if D == bk {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if -1 <= R {
		goto aq
	}
ar:
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(dj)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	dk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dk {
		goto d
	}
	if aX == 0 {
		goto as
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.StepsLeft = b - 1
	bp = Fn8593(m, dm, e)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	ds = Fn8750(m, bp+bn<<6, c+100, 0)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 25837860
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if dt&4 == 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bq = du - 4
	dv = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dv - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bs = dw - 4
	if bs == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if dx&4 == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+180))
	bt = dy - 4
	dz = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dz - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	bv = dA - 4
	if bv == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
m:
	dB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dB {
		goto a
	}
c:
	bw = r + 1
	dC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bw < dC {
		r = bw
		goto ab
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dD {
		goto a
	}
t:
	bx = q + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bx < dE {
		q = bx
		goto W
	}
	goto a
y:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(I+aA))))
	if !(X < aB) {
		b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
		v = u
		w = b1 + X - aB
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = u
	w = b0 + X
	goto f
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	v = J
	w = b3 + Y
	goto f
A:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(I+aC))))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if aD <= Z {
		goto au
	}
	aE = Z
av:
	aF = aE | 1610612736
	goto B
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	aE = b5 + (Z - aD)
	goto av
D:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	m.StepsLeft = b - 1
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if ca == 3 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if cj == 2 {
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ah = ck
	goto E
aw:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aI
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	m.StepsLeft = b - 1
	x = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+100, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25837860
	if x == aI {
		goto ax
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if -1 <= L {
		goto ay
	}
az:
	cg = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	goto g
ax:
	cd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(cd)
	goto g
ay:
	if L == -1 {
		goto aA
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(x+L<<1))))
	if cf == 0 {
		F = L
		goto s
	}
	goto az
aA:
	ag = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = ag + 2
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(ag+x))))
	if ce != 0 {
		ag = aJ
		goto aB
	}
	F = (aJ - 2) >> 1
	goto s
X:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aL+q<<1))))
	if !(ai < aM) {
		cq = *(*int32)(unsafe.Add(a, uint32(y)+12))
		z = y
		l = cq + ai - aM
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = y
	l = cp + ai
	goto j
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	z = N
	l = cs + aj
	goto j
Z:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aN+q<<1))))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if aO <= ak {
		goto aC
	}
	aP = ak
aD:
	aQ = aP | 1610612736
	goto aa
aC:
	cu = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aP = cu + (ak - aO)
	goto aD
ac:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+20))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aR+r<<1))))
	if !(al < aS) {
		cG = *(*int32)(unsafe.Add(a, uint32(A)+12))
		B = A
		C = cG + al - aS
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	C = cF + al
	goto k
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	B = O
	C = cI + am
	goto k
ae:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(aT+r<<1))))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if aU <= an {
		goto aE
	}
	aV = an
aF:
	aW = aV | 1610612736
	goto af
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(B)+28))
	aV = cK + (an - aU)
	goto aF
ag:
	k = 9
	goto b
ai:
	k = 5
	goto b
ah:
	k = 2
	goto b
aj:
	k = 1
	goto b
ak:
	k = 10
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
am:
	m.StepsLeft = b - 1
	f = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	ao = 0
	m.StepsLeft = b - 1
	cT = Fn8754(m, e, f, f, ao, ao, ao)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cT != 0 {
		goto aG
	}
	if ap&4 == 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = c6 - 4
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh != 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = c8 - 4
	if bi == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
n:
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c9)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto l
aG:
	if 0 < f {
		goto aH
	}
	bf = ap
aI:
	c4 = bf&31 | f<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c4)
	goto l
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	c5 = be | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c5)
	goto l
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ap&2 != 0 {
		goto aK
	}
	aq = cU
aL:
	a0 = f & 7
	if a0 == 0 {
		goto aM
	}
	ar = l
	as = aq
	a1 = a0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(cV)
	a2 = as + 2
	a3 = 1
	a4 = ar + a3
	a5 = a1 - a3
	if a5 != 0 {
		ar = a4
		as = a2
		a1 = a5
		goto aN
	}
	a6 = a4
	a7 = a2
	a8 = f & -8
aO:
	if 8 <= uint32(f) {
		goto aP
	}
aQ:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(f) {
		goto aJ
	}
	bf = be
	goto aI
aK:
	aq = c + 170
	goto aL
aM:
	a6 = l
	a7 = aq
	a8 = f
	goto aO
aP:
	g = a6
	h = a7
	a9 = a8 + 8
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cW)
	ba = 2
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*uint16)(unsafe.Add(a, uint32(h+ba))) = uint16(cX)
	bb = 4
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g+ba))))
	*(*uint16)(unsafe.Add(a, uint32(h+bb))) = uint16(cY)
	bc = 6
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*uint16)(unsafe.Add(a, uint32(h+bc))) = uint16(cZ)
	Q = 8
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bb))))
	*(*uint16)(unsafe.Add(a, uint32(h+Q))) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bc))))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(c3)
	bd = a9 - Q
	if Q < bd {
		g = g + Q
		h = h + 16
		a9 = bd
		goto aR
	}
	goto aQ
an:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bj+cS<<6)+4)))
	if 31 < uint32(dd) {
		goto e
	}
	goto ao
ap:
	dg = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(dg)
	goto u
v:
	if E <= 1023 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = E
	bm = 65512
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E + 1
	goto u
aq:
	if R == -1 {
		goto aU
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(D+R<<1))))
	if di == 0 {
		E = R
		goto v
	}
	goto ar
aU:
	at = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = at + 2
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(at+D))))
	if dh != 0 {
		at = bl
		goto aV
	}
	E = (bl - 2) >> 1
	goto v
aS:
	bm = E<<5 | 8
	goto aT
as:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto d
at:
	m.StepsLeft = b - 1
	d = Fn1061(m, 580)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 7
		goto d
	}
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+520)) = uint16(i)
	j = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+516)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+456)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+392)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+264)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+200)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 9
	au = d + 4
	m.StepsLeft = b - 1
	dn = Fn8750(m, au+bn<<6, c+100, 0)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	s = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = au
	m.StepsLeft = b - 1
	Fn8594(m, c+236, dp, c+20, c+16, 3, l4)
	a = m.M
	b = m.StepsLeft
	goto d
aW:
	dq = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(dq)
	*(*int32)(unsafe.Add(a, uint32(s))) = 25837860
	m.StepsLeft = b - 1
	dr = Fn8750(m, s, e, 0)
	a = m.M
	b = m.StepsLeft
	goto aX
T:
	by = F<<5 | 8
	goto U
F:
	bA = 2
	goto G
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 25868912
	goto w
H:
	p = dI
	goto I
J:
	T = c + 170
	goto K
L:
	if S < 17 {
		goto aY
	}
	bD = 17
aZ:
	V = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(V+U))))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[89]))))
	if dL != dM {
		goto h
	}
	bE = V + 2
	if uint32(U+bE) < uint32(U+bD<<1) {
		V = bE
		goto a0
	}
	goto M
aY:
	bD = S
	goto aZ
r:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 25868960
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 25868912
	goto w
N:
	aw = bF
	goto O
P:
	bK = 1
	bL = T + aw<<(uint(bK)%32)
	W = -32
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(W+bL))))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[90]))))
	if dN != dO {
		goto r
	}
	bM = W + 2
	if uint32(bL+bM) < uint32(bJ+bI<<(uint(bK)%32)) {
		W = bM
		goto a1
	}
	goto Q
R:
	bO = dP
	goto S
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cn, c, co, cp, az, cq, C, X, cr, aA, p, cs, aB, aC, aD int32
	var e, Y, l, ct, D, Z, cu, aE, aF, q, aG, cv, aH, E, aa, aI int32
	var cw, aJ, aK, F, aL, w, aM, aN, aO, aP, cx, ab, r, aQ, G, aR int32
	var cy, cz, aS, cA, cB, cC, H, ac, aT, aU, ad, cD, aV, aW, aX, ae int32
	var cE, aY, x, y, i, aZ, af, a0, I, ag, a1, cF, ah, s, cG, a2 int32
	var cH, a3, cI, a4, j, cJ, cK, cL, cM, cN, ai, cO, cP, cQ, cR, cS int32
	var a5, cT, cU, f, cV, g, cW, cX, a6, cY, a7, cZ, a8, aj, a9, ba int32
	var c0, c1, c2, c3, c4, c5, bb, c6, bc, c7, bd, J, be, c8, c9, d int32
	var da, bf, db, bg, dc, bh, dd, bi, de, bj, df, bk, dg, bl, dh, bm int32
	var di, bn, dj, bo, dk, bp, dl, bq, dm, br, dn, bs, do, bt, dp, bu int32
	var bv, dq, dr, n, bw, z, bx, by, ds, ak, al, bz, dt, bA, du, bB int32
	var bC, bD, bE, dv, dw, bF, bG, dx, dy, K, dz, A, dA, dB, am, dC int32
	var t, dD, dE, an, bH, dF, dG, ao, ap, dH, dI, bI, dJ, dK, aq, dL int32
	var ar, bJ, dM, L, bK, bL, bM, bN, bO, N, dN, dO, bP, as, bQ, dP int32
	var bR, dQ, k, dR, dS, dT, dU, dV, dW, bS, dX, at, bT, bU, dY, O int32
	var h, bV, o, dZ, au, d0, bW, P, bX, d1, av, d2, Q, d3, d4, R int32
	var aw, bY, S, ax, u, d5, ay, v, d6, bZ, b0, b1, d7, b2, b3, d8 int32
	var T, d9, ea, b4, eb, b5, ec, b6, U, b7, ed, ee, V, ef, eg, b8 int32
	var eh, b9, ei, ca, W, ej, ek, cb, el, cc, em, cd, en, eo, ce, ep int32
	var cf, eq, cg, er, es, ch, et, ci, eu, cj, ev, ew, ck, ex, cl, ey int32
	var cm int32
	var ez, eA, eB, eC, eD int64
	_, _, _, _, _, _, _, _, _ = cy, cA, cD, cE, dG, dJ, dN, d7, d8
	B = 0
	cn = m.G0
	c = cn - 480
	m.G0 = c
	co = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B < co {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if 0 < az {
		goto E
	}
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(C)
	X = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = X
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = X
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = X
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aA < 0 {
		goto F
	}
	p = aA >> 5
G:
	if p <= 0 {
		goto H
	}
	aB = 1
	aC = p - aB
	aD = l2 + 6
	e = 0
	Y = B
	l = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if D < 0 {
		goto J
	}
	Z = D >> 5
K:
	if uint32(Z) <= uint32(e) {
		q = 65535
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if D&2 != 0 {
		goto L
	}
	aE = cu
M:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+aE))))
	if aF != 39 {
		q = aF
		goto r
	}
	x = e
	y = base.B2i32(Y&255 == 0)
	i = l
e:
	aZ = x + 1
	if aZ < p {
		e = aZ
		Y = y
		l = i
		goto I
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+340)))
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	a0 = base.I32_extend16_s(af)
	if af&2 == 0 {
		goto N
	}
	I = a0
	ag = i
O:
	a1 = I >> 5 << 1
	if a1 == 0 {
		ah = I
		s = ag
		goto s
	}
	base.MemoryCopy(m, c+150, c+342, a1)
	ah = I
	s = ag
s:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25837860
	if ah&4 == 0 {
		j = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+352))
	a2 = cG - 4
	cH = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		j = s
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+352))
	a4 = cI - 4
	if a4 == 25542640 {
		j = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	j = s
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cJ {
		goto P
	}
	cL = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(cL)
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25870780
	ai = 0
	base.MemoryFill(m, c+404, ai, int32(65))
	m.StepsLeft = b - 1
	Fn9282(m, cM, c+144, cN, c+336)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ai
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	cQ = Fn9291(m, l1, cO, -1, cP, l4, c+140)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ai < cR {
		goto Q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cT != 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if cU != 0 {
		goto t
	}
	f = c + 336
	cV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn9292(m, f, l1, cQ, cV, j, l3)
	a = m.M
	b = m.StepsLeft
	g = c + 208
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cW&4 == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = cX - 4
	cY = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cY - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a7 != 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = cZ - 4
	if a8 == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
f:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aj)
	a9 = base.I32_extend16_s(aj)
	if aj&2 != 0 {
		goto R
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c1
	if a9 < 0 {
		goto S
	}
T:
	c3 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c4&4 == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bb = c5 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	if bc != 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = c7 - 4
	if bd == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+212)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(J)
	if J&2 != 0 {
		goto U
	}
	eA = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eA
	if J < 0 {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(c9)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if en&4 == 0 {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ce = eo - 4
	ep = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = ep - 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	if cf != 0 {
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+160))
	cg = eq - 4
	if cg == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 25837860
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if er&4 == 0 {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+224))
	ch = es - 4
	et = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = et - 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if ci != 0 {
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+224))
	cj = eu - 4
	if cj == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 25837860
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	if ev&4 == 0 {
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+288))
	ck = ew - 4
	ex = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = ex - 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	if cl != 0 {
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+288))
	cm = ey - 4
	if cm == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 480
	m.StepsLeft = b
	return
D:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto d
E:
	cq = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	goto d
N:
	ez = *(*int64)(unsafe.Add(a, uint32(c)+348))
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = ez
	if 0 <= a0 {
		j = i
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cF
	j = i
	goto c
F:
	p = cr
	goto G
H:
	cs = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	I = C
	ag = B
	goto O
r:
	if Y&255 != 0 {
		x = e
		y = 1
		i = l
		goto e
	}
	switch q - 67 {
	case 0:
		goto X
	case 1, 2, 3, 4, 5, 6:
		goto u
	case 7:
		goto Y
	default:
	}
	if q != 106 {
		goto u
	}
X:
	aG = 1
	if p <= e+aG {
		goto Z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if D&2 != 0 {
		goto aa
	}
	aH = cv
ab:
	E = 0
	aa = e<<1 + aH + 2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = e + E
	if uint32(aI+1) < uint32(Z) {
		goto ad
	}
	aJ = 65535
ae:
	if aJ&65535 != q {
		F = E
		aL = aI
		goto af
	}
	aK = E + 1
	if e+(aB-p)+aK != 0 {
		E = aK
		aa = aa + 2
		goto ac
	}
	F = aC - e
	aL = aC
af:
	w = 1
	if uint32(F) <= uint32(w) {
		goto ag
	}
	aM = int32(uint32(F)>>(uint(w)%32)) + 3
ah:
	aN = aL
	aO = F&w + w
	aP = aM
ai:
	if q == 106 {
		goto aj
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	switch ab + 1 {
	case 0:
		goto ak
	default:
	case 2, 9, 10:
		r = 72
		goto v
	case 3, 7, 8:
		goto al
	case 4:
		G = 107
		goto k
	}
	r = 104
v:
	if 9 < uint32(ab) {
		goto am
	}
	aQ = int32(1) << (uint(ab) % 32)
	if aQ&336 != 0 {
		goto an
	}
	if aQ&672 != 0 {
		H = r
		ac = 66
		goto w
	}
	G = r
k:
	H = G
	ac = 97
w:
	aT = H & 65535
	if base.B2i32(aT == 72)|base.B2i32(aT == 107) == 0 {
		goto ao
	}
ap:
	aW = aO + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(H)
	aX = 0
	ae = 1
	m.StepsLeft = b - 1
	cE = Fn8749(m, c+336, c+144, aX, ae)
	a = m.M
	b = m.StepsLeft
	aY = aW - ae
	if uint32(ae) < uint32(aY) {
		aW = aY
		goto aq
	}
	x = aN
	y = aX
	i = l
	goto e
J:
	Z = ct
	goto K
L:
	aE = aD
	goto M
an:
	H = r
	ac = 98
	goto w
ak:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	cB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+340)))
	ah = cC
	s = l
	goto s
Y:
	cz = 72
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(cz)
	aS = 0
	m.StepsLeft = b - 1
	cA = Fn8749(m, c+336, c+144, aS, 1)
	a = m.M
	b = m.StepsLeft
	x = e
	y = aS
	i = l | 2
	goto e
u:
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(q)
	aR = 0
	m.StepsLeft = b - 1
	cy = Fn8749(m, c+336, c+144, aR, 1)
	a = m.M
	b = m.StepsLeft
	x = e
	y = aR
	i = l
	goto e
Z:
	aN = e
	aO = aG
	aP = 1
	goto ai
aa:
	aH = aD
	goto ab
ad:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aJ = cw
	goto ae
ag:
	aM = w
	goto ah
aj:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[93]))))
	G = cx
	goto k
al:
	r = 75
	goto v
am:
	G = r
	goto k
ao:
	aU = aP + 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(ac)
	ad = 1
	m.StepsLeft = b - 1
	cD = Fn8749(m, c+336, c+144, 0, ad)
	a = m.M
	b = m.StepsLeft
	aV = aU - ad
	if uint32(ad) < uint32(aV) {
		aU = aV
		goto ar
	}
	goto ap
P:
	cK = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto b
Q:
	cS = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto b
t:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = 0
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if db != 0 {
		goto as
	}
	bg = bf
at:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dc != 0 {
		goto au
	}
	bh = 0
av:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dd != 0 {
		goto aw
	}
	bi = 0
ax:
	de = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if de != 0 {
		goto ay
	}
	bj = 0
az:
	df = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if df != 0 {
		goto aA
	}
	bk = 0
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dg != 0 {
		goto aC
	}
	bl = 0
aD:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dh != 0 {
		goto aE
	}
	bm = 0
aF:
	di = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if di != 0 {
		goto aG
	}
	bn = 0
aH:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dj != 0 {
		goto aI
	}
	bo = 0
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if dk != 0 {
		goto aK
	}
	bp = 0
aL:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dl != 0 {
		goto aM
	}
	bq = 0
aN:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if dm != 0 {
		goto aO
	}
	br = 0
aP:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dn != 0 {
		goto aQ
	}
	bs = 0
aR:
	do = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if do != 0 {
		goto aS
	}
	bt = 0
aT:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if dp != 0 {
		goto aU
	}
	bu = 0
aV:
	bv = base.B2i32(da != bf) | bg | bh | bi | bj | bk | bl | bm | bn | bo | bp | bq | br | bs | bt | bu
	m.StepsLeft = b - 1
	Fn9293(m, c+76, l1, bv&1023, j, l4, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9293(m, c+12, l1, bv&64512, j, l4, l3)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dq {
		goto aW
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+80)))
	bx = z >> 5
	if z < 0 {
		goto aX
	}
	by = bx
aY:
	if by != 0 {
		goto aZ
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = n >> 5
	if n < 0 {
		goto a0
	}
	bz = al
a1:
	if bz == 0 {
		goto a2
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if n&2 != 0 {
		goto a3
	}
	eB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eB
	if n < 0 {
		goto a4
	}
a5:
	du = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(du)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
a:
	V = c + 12
	*(*int32)(unsafe.Add(a, uint32(V))) = 25837860
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if ef&4 == 0 {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(V)+16))
	b8 = eg - 4
	eh = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = eh - 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b9 != 0 {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ca = ei - 4
	if ca == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
l:
	W = c + 76
	*(*int32)(unsafe.Add(a, uint32(W))) = 25837860
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if ej&4 == 0 {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(W)+16))
	cb = ek - 4
	el = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = el - 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(W)+16))
	cd = em - 4
	if cd == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
m:
	goto b
R:
	if g == f {
		goto g
	}
	ba = a9 >> 5 << 1
	if ba == 0 {
		goto g
	}
	base.MemoryCopy(m, c+214, c+342, ba)
	goto g
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c2
	goto T
U:
	if l0 == g {
		goto b
	}
	be = J >> 5 << 1
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+6, c+214, be)
	goto b
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c8
	goto W
as:
	bg = 2
	goto at
au:
	bh = 4
	goto av
aw:
	bi = 8
	goto ax
ay:
	bj = 16
	goto az
aA:
	bk = 32
	goto aB
aC:
	bl = 64
	goto aD
aE:
	bm = 128
	goto aF
aG:
	bn = 256
	goto aH
aI:
	bo = 512
	goto aJ
aK:
	bp = 1024
	goto aL
aM:
	bq = 2048
	goto aN
aO:
	br = 4096
	goto aP
aQ:
	bs = 8192
	goto aR
aS:
	bt = 16384
	goto aT
aU:
	bu = 32768
	goto aV
aW:
	dr = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto a
x:
	if n < 0 {
		goto a6
	}
	bD = bC
a7:
	if bD == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	dw = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(dw)
	bF = 3
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+123)))
	switch dx - bF {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
		K = bF
	}
y:
	dz = m.G0
	A = dz - 16
	m.G0 = A
	dA = base.AtomicLoad32_8u(m, int32(25956732), int32(0))
	if dA&1 != 0 {
		goto n
	}
	dB = 25956732
	am = 0
	dC = m.G0
	t = dC - 32
	m.G0 = t
	dD = base.AtomicLoad32_8u(m, dB, am)
	if dD == am {
		goto bb
	}
	bI = am
bc:
	m.G0 = t + 32
	if bI == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 25869282
	dJ = 25956668
	dK = 8
	*(*uint16)(unsafe.Add(a, _consts[94])) = uint16(dK)
	*(*int32)(unsafe.Add(a, _consts[95])) = 25837860
	aq = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if aq == 0 {
		goto bd
	}
	ar = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = ar + 2
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aq+ar))))
	if dM != 0 {
		ar = bJ
		goto be
	}
	L = (bJ - 2) >> 1
	if L <= 1023 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = L
	bK = 65512
bg:
	*(*int32)(unsafe.Add(a, _consts[97])) = aq
	*(*uint16)(unsafe.Add(a, _consts[94])) = uint16(bK)
	*(*int32)(unsafe.Add(a, _consts[98])) = L + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 25869282
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, _consts[99]))
	if bL == 0 {
		goto bi
	}
	bN = bL
bj:
	bO = *(*int32)(unsafe.Add(a, _consts[100]))
	if bO == 32 {
		goto bk
	}
	bP = bN
	as = bO
bl:
	*(*int32)(unsafe.Add(a, _consts[100])) = as + 1
	bQ = bP + as<<2
	*(*int32)(unsafe.Add(a, uint32(bQ+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(bQ+4))) = 5253
bm:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dP = 25956732
	bR = 0
	dQ = m.G0
	k = dQ - 48
	m.G0 = k
	dR = 1
	base.AtomicStore32_8(m, dP, bR, dR)
	m.StepsLeft = b - 1
	dS = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dS == bR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, k+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	by = bw
	goto aY
aZ:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = ds
	bC = n >> 5
	goto x
a0:
	bz = ak
	goto a1
a2:
	dt = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(dt)
	bB = ak
	bC = al
	goto x
a3:
	if l0 == c+12 {
		goto a
	}
	bA = al << 1
	if bA == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, c+18, bA)
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	goto a5
a6:
	bD = bB
	goto a7
a8:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if z&2 != 0 {
		goto bo
	}
	eC = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eC
	if z < 0 {
		goto bp
	}
bq:
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(dv)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	goto a
bo:
	if l0 == c+76 {
		goto a
	}
	bE = bx << 1
	if bE == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, c+82, bE)
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bw
	goto bq
a9:
	K = 2
	goto y
ba:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(bG)+126)))
	K = base.B2i32(dy <= 0)
	goto y
n:
	bS = 25956668
	dX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dX {
		at = bS
		goto z
	}
	if 4 <= uint32(K) {
		goto br
	}
	at = l1 + K<<6 + 4152
z:
	bT = 16
	m.G0 = A + bT
	bU = 0
	m.StepsLeft = b - 1
	dY = Fn8750(m, c+272, at, bU)
	a = m.M
	b = m.StepsLeft
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+344)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 25837860
	h = c + 336
	m.StepsLeft = b - 1
	Fn8545(m, h, dY, O, O, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = c + 12
	bV = c + 472
	o = c + 208
	dZ = m.G0
	au = dZ - bT
	m.G0 = au
	d0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bU < d0 {
		goto o
	}
	if base.B2i32(bV == 0)&1|0 != 0 {
		goto p
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	P = base.I32_extend16_s(bW)
	bX = bW & 17
	if bX != 0 {
		av = 0
		goto A
	}
	if P&2 != 0 {
		av = c + 346
		goto A
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	av = d1
A:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if P < 0 {
		goto bs
	}
	Q = P >> 5
bt:
	if Q != 0 {
		goto bu
	}
bv:
	if bX != 0 {
		R = 0
		goto B
	}
	if P&2 != 0 {
		R = c + 346
		goto B
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = d4
B:
	if Q < 2 {
		goto o
	}
	aw = 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 1
	S = aw + bY
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R+aw<<(uint(bY)%32)))))
	if uint32(ax) <= 255 {
		goto bx
	}
	b2 = R + S<<1
	b3 = ax - 256
	m.StepsLeft = b - 1
	d8 = Fn8749(m, o, b2, 0, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b2
	T = b3 + S
C:
	if T < Q {
		aw = T
		goto bw
	}
o:
	m.G0 = au + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25837860
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if d9&4 == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b4 = ea - 4
	eb = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = eb - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b6 = ec - 4
	if b6 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	U = int32(*(*int16)(unsafe.Add(a, uint32(c)+212)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(U)
	if U&2 != 0 {
		goto by
	}
	eD = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eD
	if U < 0 {
		goto bz
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	ee = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(ee)
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(t))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, t+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	dE = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		goto bC
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if an&2 != 0 {
		goto bD
	}
	ap = an
bE:
	if ap != 1 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	dI = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto bB
	}
	bI = base.B2i32(ap != 1)
	goto bc
bD:
	bH = an
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = bH | 4
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(dF)
	m.StepsLeft = b - 1
	dG = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if ao&2 != 0 {
		bH = ao
		goto bH
	}
	ap = ao
	goto bE
bF:
	dH = 2
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(dH)
	goto bG
bd:
	dL = 2
	*(*uint16)(unsafe.Add(a, _consts[94])) = uint16(dL)
	goto bh
bf:
	bK = L<<5 | 8
	goto bg
bi:
	bM = 25948596
	*(*int32)(unsafe.Add(a, _consts[99])) = bM
	bN = bM
	goto bj
bk:
	m.StepsLeft = b - 1
	N = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto bm
	}
	dN = 25948588
	dO = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	*(*int32)(unsafe.Add(a, _consts[99])) = N
	bP = N
	as = 0
	goto bl
bI:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, k+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	dU = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(dU)
	m.StepsLeft = b - 1
	dV = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		goto bJ
	}
	if dT&4 != 0 {
		goto bK
	}
bL:
	m.G0 = k + 48
	goto n
bK:
	m.StepsLeft = b - 1
	dW = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		goto bI
	}
	goto bL
br:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	at = bS
	goto z
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto o
bs:
	Q = d2
	goto bt
bu:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if uint32(O) < uint32(d3) {
		goto p
	}
	goto bv
bx:
	u = *(*int32)(unsafe.Add(a, uint32(bV+ax<<2)))
	if base.B2i32(u == 0)|base.B2i32(u == o) != 0 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if ay < 0 {
		goto bM
	}
	v = ay >> 5
bN:
	if v == 0 {
		T = S
		goto C
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ay&2 != 0 {
		goto bO
	}
	bZ = d6
bP:
	b0 = 0
	if b0 < v {
		goto bQ
	}
	b1 = b0
bR:
	m.StepsLeft = b - 1
	d7 = Fn8749(m, o, bZ, v>>31&v, b1)
	a = m.M
	b = m.StepsLeft
	T = S
	goto C
bM:
	v = d5
	goto bN
bO:
	bZ = u + 6
	goto bP
bQ:
	b1 = v
	goto bR
by:
	if l0 == o {
		goto a
	}
	b7 = U >> 5 << 1
	if b7 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, c+214, b7)
	goto a
bz:
	ed = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ed
	goto bA
}
func Fn10854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, b5, Q, ai, b6, aj, B, b7, ak, b8, b9, ca, cb, al, cc, cd int32
	var R, ce, I, cf, cg, ch, S, ci, cj, ck, cl, am, T, cm, an, U int32
	var cn, ao, ap, aq, J, ar, as, p, at, co, cp, cq, cr, K, q, au int32
	var v, w, L, av, cs, ct, cu, cv, cw, cx, C, r, aw, ax, cy, s int32
	var cz, ay, az, cA, cB, aA, aB, cC, cD, aC, aD, cE, cF, aE, aF, cG int32
	var cH, aG, aH, cI, cJ, aI, aJ, cK, cL, aK, aL, cM, cN, t, aM, D int32
	var cO, cP, u, x, y, aN, aO, N, z, cQ, cR, cS, aP, A, cT, E int32
	var V, aQ, F, cU, cV, aR, cW, W, aS, cX, cY, aT, cZ, aU, c0, aV int32
	var c1, c2, X, aW, aX, c3, aY, aZ, c4, a0, c5, a1, a2, c6, c7, c8 int32
	var a3, a4, Y, c9, da, db, dc, dd, a5, de, df, Z, dg, dh, di, dj int32
	var dk, dl, a6, aa, dm, a7, ab, dn, a8, do, k, c, a9, ba, bb, dp int32
	var dq, bc, dr, ds, bd, be, dt, du, dv, dw, bf, bg, bh, g, dx, dy int32
	var dz, dA, dB, dC, bi, dD, dE, dF, dG, dH, dI, G, bj, bk, dJ, bl int32
	var bm, dK, bn, dL, bo, dM, dN, dO, dP, ac, dQ, bp, dR, dS, l, d int32
	var bq, br, bs, dT, dU, bt, dV, dW, bu, bv, dX, dY, dZ, d0, bw, bx int32
	var by, h, d1, d2, d3, d4, d5, d6, bz, d7, d8, bA, d9, ea, eb, ad int32
	var ec, ed, ee, ef, eg, H, bB, bC, eh, ae, bD, ei, bE, ej, bF, ek int32
	var el, bG, O, bH, af, em, bI, en, n, e, bJ, bK, bL, eo, ep, bM int32
	var eq, er, bN, bO, es, et, eu, ev, bP, bQ, bR, i, ew, ex, ey, ez int32
	var eA, eB, bS, eC, eD, eE, bT, eF, eG, eH, ag, eI, bU, eJ, o, f int32
	var bV, bW, bX, eK, eL, bY, eM, eN, bZ, b0, eO, eP, eQ, eR, b1, b2 int32
	var b3, j, eS, eT, eU, eV, eW, eX, b4, eY, eZ, e0, ah int32
	P = l0 + 148
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 261 < uint32(b5) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10849(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1|base.B2i32(262 <= uint32(Q)) == 0 {
		goto n
	}
	if Q == 0 {
		goto o
	}
	if 2 < uint32(Q) {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ai
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b6
	aj = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aj
	E = ai
	V = aj
h:
	if base.B2i32(uint32(E) < 3)|base.B2i32(uint32(E) < uint32(V)) == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if dG != 0 {
		goto q
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ad
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ec + ad
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ed - ad
	goto d
o:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ee != 0 {
		goto r
	}
s:
	bG = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bG) <= uint32(O) {
		goto t
	}
	bH = O
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = bH
	if l1 == 4 {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	if eH == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= ag {
		goto w
	}
	bU = 0
x:
	m.StepsLeft = b - 1
	Fn10863(m, l0, bU, O-ag, 0)
	a = m.M
	b = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = eJ
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	if bV == 16 {
		goto y
	}
	if bV < 8 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b0 + 1
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(b0+eO))) = uint8(eP)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = uint16(eQ)
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	b1 = eR - 8
A:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = b1
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(b2) < uint32(b3) {
		goto B
	}
	j = b3
C:
	if j == 0 {
		goto j
	}
	if j != 0 {
		goto D
	}
E:
	eU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eU + j
	eV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eV + j
	eW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eW + j
	eX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eX - j
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b4 - j
	if b4 != j {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eY
j:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	if e0 != 0 {
		goto i
	}
	m.StepsLeft = b
	return 0
g:
	B = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+b8+B))))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = b7 & int32(int64(b9)^int64(ca<<(uint(cb)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = al
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = 1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ce+al<<(uint(R)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(cc+ak&cd<<(uint(R)%32)))) = uint16(I)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*uint16)(unsafe.Add(a, uint32(cf+cg<<(uint(R)%32)))) = uint16(ch)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = S
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B
	if I == 0 {
		E = S
		V = B
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(cj) <= uint32(S) {
		A = B
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(ck-262) < uint32(cl-I) {
		A = B
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(T) < uint32(cm) {
		goto F
	}
	an = int32(uint32(am) >> 2)
G:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ao = U - cn + 262
	if uint32(ao) <= uint32(U) {
		goto H
	}
	ap = 0
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(aq) < uint32(J) {
		goto J
	}
	ar = J
K:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = as + U
	at = T + p
	co = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(at-1))))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = I
	q = T
	au = an
	v = co
	w = cp
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K + as
	av = L + q
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cs != v {
		u = q
		x = v
		y = w
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(av-1))))
	if ct != w {
		u = q
		x = v
		y = w
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cu != cv {
		u = q
		x = v
		y = w
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cw != cx {
		u = q
		x = v
		y = w
		goto c
	}
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = C + p
	aw = 3
	ax = r + aw
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	s = C + L
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s+aw))))
	if cy != cz {
		t = ax
		goto a
	}
	ay = 4
	az = r + ay
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(s+ay))))
	if cA != cB {
		t = az
		goto a
	}
	aA = 5
	aB = r + aA
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(s+aA))))
	if cC != cD {
		t = aB
		goto a
	}
	aC = 6
	aD = r + aC
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(s+aC))))
	if cE != cF {
		t = aD
		goto a
	}
	aE = 7
	aF = r + aE
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(s+aE))))
	if cG != cH {
		t = aF
		goto a
	}
	aG = 8
	aH = r + aG
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+aG))))
	if cI != cJ {
		t = aH
		goto a
	}
	aI = 9
	aJ = r + aI
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(s+aI))))
	if cK != cL {
		t = aJ
		goto a
	}
	aK = C + 8
	aL = 10
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r+aL))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(s+aL))))
	if cM == cN {
		goto N
	}
O:
	t = aK + p + 2
a:
	aM = t - (p + 258)
	D = aM + 258
	if D <= q {
		u = q
		x = v
		y = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = K
	if ar <= D {
		goto P
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(D+p))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aM+(p+257)))))
	u = D
	x = cO
	y = cP
c:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(cr+K&cq<<1))))
	if uint32(aN) <= uint32(ap) {
		N = u
		goto k
	}
	aO = au - 1
	if aO != 0 {
		K = aN
		q = u
		au = aO
		v = x
		w = y
		goto L
	}
	N = u
k:
	if uint32(N) < uint32(J) {
		goto Q
	}
	z = J
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = z
	if 5 < uint32(z) {
		A = z
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if cQ != 1 {
		goto S
	}
T:
	aP = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aP
	A = aP
b:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	E = cT
	V = A
	goto h
n:
	m.StepsLeft = b
	return 0
F:
	an = am
	goto G
H:
	ap = ao
	goto I
J:
	ar = aq
	goto K
N:
	if uint32(C+2) < 250 {
		C = aK
		goto M
	}
	goto O
P:
	N = D
	goto k
Q:
	z = N
	goto R
S:
	if z != 3 {
		A = z
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(cR-cS) < 4097 {
		A = 3
		goto b
	}
	goto T
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = aQ + F
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	W = aR + (cW ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(aQ+cV))) = uint8(W)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = aS + F
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	cY = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aS+cX))) = uint8(cY)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = aT + F
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	aU = E - 3
	*(*uint8)(unsafe.Add(a, uint32(aT+cZ))) = uint8(aU)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU&255)+uint32(_consts[108]))))
	aV = P + c0<<2
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+1028)))
	c2 = c1 + F
	*(*uint16)(unsafe.Add(a, uint32(aV)+1028)) = uint16(c2)
	X = (W - F) & 65535
	aW = 256
	if uint32(X) < uint32(aW) {
		goto U
	}
	aX = int32(uint32(X)>>7) + aW
V:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[109]))))
	aY = 2
	aZ = l0 + 2440 + c3<<(uint(aY)%32)
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	a0 = 1
	c5 = c4 + a0
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(c5)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a2 = a1 - aY
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = a2
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c6 - a1 + a0
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	a3 = a2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Y = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Y
	if uint32(Y) <= uint32(cU+aR-3) {
		goto X
	}
	a6 = a3
Y:
	aa = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aa
	if aa != 0 {
		a3 = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a7 = dm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a7
	if c7 != c8 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= ab {
		goto Z
	}
	a8 = 0
aa:
	m.StepsLeft = b - 1
	Fn10863(m, l0, a8, a7-ab, 0)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = do
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	if a9 == 16 {
		goto ab
	}
	if a9 < 8 {
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be + 1
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(be+dt))) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = uint16(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	bf = dw - 8
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = bf
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bg) < uint32(bh) {
		goto ae
	}
	g = bh
af:
	if g == 0 {
		goto l
	}
	if g != 0 {
		goto ag
	}
ah:
	dz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dz + g
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dA + g
	dB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dB + g
	dC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dC - g
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bi - g
	if bi != g {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dD
l:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	if dF != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
U:
	aX = X
	goto V
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+a4+3))))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = c9 & int32(int64(db)^int64(dc<<(uint(dd)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a5
	de = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Z = 1
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg+a5<<(uint(Z)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(de+df&Y<<(uint(Z)%32)))) = uint16(dh)
	di = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*uint16)(unsafe.Add(a, uint32(di+dj<<(uint(Z)%32)))) = uint16(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a6 = dl
	goto Y
Z:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = dn + ab
	goto aa
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba + bb
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(ba+dp))) = uint8(dq)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bc + bb
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(bc+dr))) = uint8(ds)
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = uint16(bd)
	bf = bd
	goto ad
ae:
	g = bg
	goto af
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dx, dy, g)
	goto ah
q:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	G = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(dH+dI-G))))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = bk + G
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bk+dJ))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = bm + G
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(bm+dK))) = uint8(bl)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = bn + G
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(bn+dL))) = uint8(bj)
	bo = P + bj<<2
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	dN = dM + G
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(dN)
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	if dO != dP {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= ac {
		goto ai
	}
	bp = 0
aj:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	Fn10863(m, l0, bp, dR-ac, 0)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dS
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	if bq == 16 {
		goto ak
	}
	if bq < 8 {
		goto al
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bv + 1
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(bv+dX))) = uint8(dY)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = uint16(dZ)
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	bw = d0 - 8
am:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = bw
al:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(bx) < uint32(by) {
		goto an
	}
	h = by
ao:
	if h == 0 {
		goto e
	}
	if h != 0 {
		goto ap
	}
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d3 + h
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d4 + h
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d5 + h
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d6 - h
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bz - h
	if bz != h {
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d7
e:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d8 + bA
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = d9 - bA
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	if eb != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
ai:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bp = dQ + ac
	goto aj
ak:
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = br + bs
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(br+dT))) = uint8(dU)
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bt + bs
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(bt+dV))) = uint8(dW)
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = uint16(bu)
	bw = bu
	goto am
an:
	h = bx
	goto ao
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, d1, d2, h)
	goto aq
r:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	H = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ef+eg-H))))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = bC + H
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+eh))) = uint8(ae)
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = bD + H
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(bD+ei))) = uint8(ae)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = bE + H
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(bE+ej))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ae
	bF = P + bB<<2
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	el = ek + H
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(el)
	goto s
t:
	bH = bG
	goto u
f:
	m.StepsLeft = b
	return ah
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= af {
		goto ar
	}
	bI = 0
as:
	m.StepsLeft = b - 1
	Fn10863(m, l0, bI, O-af, 1)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = en
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	if bJ == 16 {
		goto at
	}
	if bJ < 8 {
		goto au
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bO + 1
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(bO+es))) = uint8(et)
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	bP = ev - 8
av:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))) = bP
au:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(bQ) < uint32(bR) {
		goto aw
	}
	i = bR
ax:
	if i == 0 {
		goto m
	}
	if i != 0 {
		goto ay
	}
az:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ey + i
	ez = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ez + i
	eA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = eA + i
	eB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = eB - i
	bS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bS - i
	if bS != i {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eC
m:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	if eE == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b
	return 3
ar:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bI = em + af
	goto as
at:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bK + bL
	eo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(bK+eo))) = uint8(ep)
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bM + bL
	eq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(bM+eq))) = uint8(er)
	bN = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = uint16(bN)
	bP = bN
	goto av
aw:
	i = bQ
	goto ax
ay:
	ew = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, ew, ex, i)
	goto az
aA:
	bT = 2
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if eF != 0 {
		ah = bT
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eG != 0 {
		ah = bT
		goto f
	}
	goto aB
i:
	ah = 1
	goto f
w:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bU = eI + ag
	goto x
y:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bW + bX
	eK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(bW+eK))) = uint8(eL)
	bY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bY + bX
	eM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(bY+eM))) = uint8(eN)
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = uint16(bZ)
	b1 = bZ
	goto A
B:
	j = b2
	goto C
D:
	eS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, eS, eT, j)
	goto E
}
func Fn10887(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, a9, am, dD, an, ba, bb, ao, bc, bd, be, bf, bg, J, ap, bh int32
	var bi, aq, ar, bj, as, at, f, dE, au, dF, bk, bl, bm, av, dG, y int32
	var bn, bo, z, aw, ax, bp, ay, bq, dH, dI, br, K, az, L, bs, bt int32
	var aA, bu, N, aB, aC, bv, bw, aD, bx, dJ, O, aE, by, aF, bz, bA int32
	var P, Q, bB, bC, bD, dK, bE, bF, aG, bG, R, dL, bH, dM, bI, bJ int32
	var dN, bK, dO, bL, bM, S, bN, dP, T, bO, dQ, bP, bQ, dR, bR, dS int32
	var U, bS, bT, bU, bV, bW, bX, bY, bZ, dT, aH, dU, b0, b1, b2, b3 int32
	var dV, A, dW, dX, V, q, aI, aJ, aK, b4, b5, dY, dZ, b6, d0, b7 int32
	var b8, d1, d2, b9, B, W, ca, d3, cb, d4, cc, cd, ce, cf, d5, d6 int32
	var X, d7, aL, Y, cg, ch, ci, cj, d8, aM, aN, d9, ea, eb, h int32
	var aO, aP, Z, C, ck, ec, aa, cl, cm, cn, aQ, co, cp, aR, ab, cq int64
	var aS, cr, cs, ct, cu, cv, cw, aT, ac, cx, cy, cz, cA, cB, cC, t int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, D, u, cL, aU, aV, cM, cN, cO int64
	var k, l, cP, cQ, ad, E, cR, cS, cT, cU, aW, cV, cW, aX, cX, cY int64
	var n, v, c, aY, cZ, c0, r, c1, c2, c3, c4, c5, aZ, a0, c6, w int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, ae, a1, dh, di, dj, dk int64
	var a2, dl, dm, dn, do, a3, af, a4, dp, F, i, dq, G, dr, ag, ds int64
	var a5, dt, ah, o, d, du, ai, H, aj, ak, I, dv, j, dw, x, s int64
	var dx, g, dy, al, a6, a7, a8, dz, dA, dB, p, dC int64
	_, _ = dD, d0
	e = 0
	if 2 <= uint32(l1) {
		goto o
	}
	Z = base.I64_reinterpret_f64(l0)
	C = Z & 4503599627370495
	ck = C | 4503599627370496
	a9 = base.I32_wrap_i64(int64(uint64(Z)>>52))&2047 - 1075
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	aa = Z & 9218868437227405312
	if aa == 0 {
		goto p
	}
	am = a9
	cm = ck
q:
	cn = cm << 11
	if l1 == 0 {
		goto r
	}
	J = base.I32_reinterpret_f32(base.F32_demote_f64(l0))
	ap = J & 8388607
	bh = J & 2139095040
	if bh != 0 {
		goto s
	}
	bi = ap
t:
	cu = base.I64_extend_i32_u(bi)
	cv = 1
	cw = cu << (uint(cv) % 64)
	if bh != 0 {
		goto u
	}
	aq = -149
v:
	ar = aq - 1
	bj = ar
	aT = cw | cv
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = bj - 10
	ac = aT << 10
	if uint64(aT) < 17592186044416 {
		bj = as
		aT = ac
		goto w
	}
	if 0 <= ac {
		goto x
	}
	bU = as
	cV = ac
y:
	bV = 0
	bW = base.B2i32(ap == bV) & base.B2i32(J&2130706432 != bV)
	if bW != 0 {
		goto z
	}
	cW = cw
A:
	if bW != 0 {
		goto B
	}
	bX = ar
C:
	aX = cV
	cX = cW
	bY = ar
	bZ = bX - bU
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	dT = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-am), float64(0.30102999566398114))))+347, int32(8))
	aH = dT << 4
	cY = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[111])))
	n = 4294967295
	v = cY & n
	c = 32
	aY = int64(uint64(aX) >> (uint(c) % 64))
	cZ = v * aY
	c0 = int64(uint64(cZ) >> (uint(c) % 64))
	r = int64(uint64(cY) >> (uint(c) % 64))
	c1 = aX & n
	c2 = r * c1
	c3 = int64(uint64(c2) >> (uint(c) % 64))
	c4 = c0 + c3
	c5 = r * aY
	aZ = 2147483648
	a0 = int64(uint64(cZ&n+int64(uint64(c1*v)>>(uint(c)%64))+c2&n+aZ) >> (uint(c) % 64))
	c6 = c4 + c5 + a0
	w = 1
	c7 = (cX - w) << (uint(base.I64_extend_i32_u(bZ)) % 64)
	c8 = int64(uint64(c7) >> (uint(c) % 64))
	c9 = v * c8
	da = c7 & n
	db = r * da
	dc = int64(uint64(c9)>>(uint(c)%64)) + int64(uint64(db)>>(uint(c)%64))
	dd = c8 * r
	de = int64(uint64(c9&n+int64(uint64(da*v)>>(uint(c)%64))+db&n+aZ) >> (uint(c) % 64))
	df = c6 - (dc + dd + de)
	dg = 2
	ae = df + dg
	a1 = c6 + w
	dh = 4294965248
	di = cn & dh
	dj = r * di
	dk = int64(uint64(dj) >> (uint(c) % 64))
	a2 = int64(uint64(cn) >> (uint(c) % 64))
	dl = v * a2
	dm = int64(uint64(dl) >> (uint(c) % 64))
	dn = a2 * r
	do = int64(uint64(dj&dh+int64(uint64(di*v)>>(uint(c)%64))+dl&n+aZ) >> (uint(c) % 64))
	a3 = a1 - (dk + (dm + dn) + do)
	af = a3 + w
	a4 = a3 - w
	dp = dm + dk + do
	dU = int32(*(*int16)(unsafe.Add(a, uint32(aH)+uint32(_consts[112]))))
	b0 = am + dU
	F = base.I64_extend_i32_u(-53 - b0)
	i = w << (uint(F) % 64)
	dq = i - w
	G = a1 & dq
	b1 = (b0*1233 + 145494) >> 12
	b2 = b1 + 1
	b3 = base.I32_wrap_i64(int64(uint64(a1) >> (uint(F) % 64)))
	dV = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[113])))
	if uint32(b3) < uint32(dV) {
		goto E
	}
	A = b2
F:
	dW = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[113])))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(aH)+uint32(_consts[114]))))
	V = base.I32_wrap_i64(ec)
	q = dW
	aI = A
	aJ = bY
	aK = b3
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI <= 0 {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cb = base.I32_div_u_s(aK, q)
	d4 = cb + 48
	*(*uint8)(unsafe.Add(a, uint32(V+d3))) = uint8(d4)
	cc = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cc + 1
	cd = aK - q*cb
	x = base.I64_extend_i32_u(cd) << (uint(F) % 64)
	s = x + G
	if uint64(s) < uint64(ae) {
		goto I
	}
	d7 = base.I32_div_u_s(q, int32(10))
	aL = d7
	Y = aJ
e:
	cg = aI - 1
	if uint64(ae) <= uint64(s) {
		q = aL
		aI = cg
		aJ = Y
		aK = cd
		goto G
	}
	ch = cg
	ci = Y
J:
	cj = 0
	if ci&1 == cj {
		h = cj
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = d8
	aN = ch - dX
f:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aN + d9
	ea = *(*int32)(unsafe.Add(a, uint32(l4)))
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+ea))) = uint8(eb)
	h = 1
a:
	m.StepsLeft = b
	return h
K:
	*(*int32)(unsafe.Add(a, _consts[33])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	dE = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-at), float64(0.30102999566398114))))+347, int32(8))
	au = dE << 4
	cz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[111])))
	cA = 4294967295
	cB = cz & cA
	cC = cy << 11
	t = 32
	cD = int64(uint64(cC) >> (uint(t) % 64))
	cE = cB * cD
	cF = int64(uint64(cz) >> (uint(t) % 64))
	cG = 4294965248
	cH = cC & cG
	cI = cF * cH
	cJ = int64(uint64(cE)>>(uint(t)%64)) + cD*cF + int64(uint64(cI)>>(uint(t)%64)) + int64(uint64(cE&cA+int64(uint64(cH*cB)>>(uint(t)%64))+cI&cG+2147483648)>>(uint(t)%64))
	cK = 1
	dF = int32(*(*int16)(unsafe.Add(a, uint32(au)+uint32(_consts[112]))))
	bk = at + dF
	D = base.I64_extend_i32_u(-53 - bk)
	u = cK << (uint(D) % 64)
	cL = u - cK
	aU = cJ & cL
	bl = (bk*1233 + 145494) >> 12
	bm = bl + 1
	av = base.I32_wrap_i64(int64(uint64(cJ) >> (uint(D) % 64)))
	dG = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[113])))
	if uint32(av) < uint32(dG) {
		goto L
	}
	y = bm
M:
	bn = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[113])))
	bo = int32(*(*int16)(unsafe.Add(a, uint32(au)+uint32(_consts[114]))))
	if 0 < y {
		goto N
	}
	bu = bn
	N = l2
	aB = y
	aC = e
	bv = av
O:
	if N == 0 {
		bA = bu
		P = aB
		Q = aC
		bB = bv
		goto h
	}
	if base.B2i32(N <= 0)|base.B2i32(uint64(aU) < 2) != 0 {
		h = e
		goto a
	}
	bw = 0 - aB
	aD = N
	aV = 1
	cM = aU
	bx = aC
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 10
	cO = cM * cN
	dJ = base.I32_wrap_i64(int64(uint64(cO)>>(uint(D)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(bx+f))) = uint8(dJ)
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	aE = 1
	by = O + aE
	*(*int32)(unsafe.Add(a, uint32(l4))) = by
	aF = bw + aE
	bz = aD - aE
	k = aV * cN
	l = cO & cL
	if uint32(aD) < 2 {
		goto Q
	}
	if uint64(k) < uint64(l) {
		bw = aF
		aD = bz
		aV = k
		cM = l
		bx = by
		goto P
	}
Q:
	if bz|base.B2i32(uint64(u) <= uint64(k))|base.B2i32(uint64(u-k) <= uint64(k)) != 0 {
		h = e
		goto a
	}
	if uint64(u-l) <= uint64(l) {
		goto R
	}
	cP = u - l<<1
	cQ = aV * 20
	if base.B2i32(uint64(cP) < uint64(cQ))&base.B2i32(uint64(k) < uint64(l)) != 0 {
		goto i
	}
	if uint64(cP) < uint64(cQ) {
		h = e
		goto a
	}
	aM = f
	aN = 0 - (aF + bo)
	goto f
S:
	cx = base.I64_clz(aP)
	at = -1063 - base.I32_wrap_i64(cx)
	cy = aP << (uint(52-(cx^63)) % 64)
	goto g
o:
	if l1 != 2 {
		goto K
	}
	aO = base.I64_reinterpret_f64(l0)
	aP = aO & 4503599627370495
	if aO&9218868437227405312 == 0 {
		goto S
	}
	at = base.I32_wrap_i64(int64(uint64(aO)>>52))&2047 - 1075
	cy = aP | 4503599627370496
	goto g
p:
	cl = base.I64_clz(C)
	am = -1063 - base.I32_wrap_i64(cl)
	cm = C << (uint(52-(cl^63)) % 64)
	goto q
r:
	dD = base.B2i32(aa == 0)
	if aa == 0 {
		goto T
	}
	aQ = ck
U:
	co = 1
	cp = aQ << (uint(co) % 64)
	if aa == 0 {
		goto V
	}
	an = a9
W:
	ba = an - 1
	bb = ba
	aR = cp | co
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = bb - 10
	ab = aR << 10
	if uint64(aR) < 17592186044416 {
		bb = ao
		aR = ab
		goto X
	}
	if 0 <= ab {
		goto Y
	}
	be = ao
	cr = ab
Z:
	cs = 0
	bf = base.B2i32(C == cs) & base.B2i32(Z&9214364837600034816 != cs)
	if bf != 0 {
		goto aa
	}
	ct = cp
ab:
	if bf != 0 {
		goto ac
	}
	bg = ba
ad:
	aX = cr
	cX = ct
	bY = e
	bZ = bg - be
	goto D
T:
	aQ = C
	goto U
V:
	an = -1074
	goto W
Y:
	bc = ao
	cq = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = bc - 1
	aS = cq << 1
	if 0 <= aS {
		bc = bd
		cq = aS
		goto ae
	}
	be = bd
	cr = aS
	goto Z
aa:
	ct = aQ << 2
	goto ab
ac:
	bg = an - 2
	goto ad
s:
	bi = ap | 8388608
	goto t
u:
	aq = int32(uint32(J)>>23)&255 - 150
	goto v
L:
	y = bl
	goto M
b:
	aM = f
	aN = U - bo
	goto f
j:
	dS = 49
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dS)
	U = bR + 1
	goto b
i:
	cT = l - k
	if uint64(cT) < uint64(u-cT) {
		h = e
		goto a
	}
	bK = O + f
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = dO + 1
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(bL)
	if O <= 0 {
		goto k
	}
	bM = bL
	S = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM&255 != 58 {
		goto k
	}
	bN = S + f
	dP = 48
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(dP)
	T = 1
	bO = bN - T
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	bP = dQ + T
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(bP)
	if T < S {
		bM = bP
		S = S - T
		goto af
	}
k:
	bQ = 0 - aF
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dR != 58 {
		U = bQ
		goto b
	}
	bR = bQ
	goto j
R:
	if uint64(l) <= uint64(k) {
		h = e
		goto a
	}
	goto i
h:
	ad = base.I64_extend_i32_u(bA) << (uint(D) % 64)
	if uint64(ad) < 3 {
		h = e
		goto a
	}
	E = base.I64_extend_i32_u(bB)<<(uint(D)%64) + aU
	cR = 1
	if base.B2i32(uint64(E) < uint64(ad-E))&base.B2i32(uint64(cR) < uint64(ad-E<<(uint(cR)%64))) != 0 {
		U = P
		goto b
	}
	if uint64(E) < 2 {
		h = e
		goto a
	}
	cS = E - 1
	if uint64(cS) < uint64(ad-cS) {
		h = e
		goto a
	}
	bC = 1
	bD = Q + f - bC
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = dK + bC
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	if Q < 2 {
		goto l
	}
	bF = bE
	aG = Q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF&255 != 58 {
		goto l
	}
	bG = aG + f
	R = 1
	dL = 48
	*(*uint8)(unsafe.Add(a, uint32(bG-R))) = uint8(dL)
	bH = bG - 2
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = dM + R
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(bI)
	bJ = aG - R
	if R < bJ {
		bF = bI
		aG = bJ
		goto ag
	}
l:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dN == 58 {
		bR = P
		goto j
	}
	U = P
	goto b
ah:
	bA = z
	P = ax - 1
	Q = K
	bB = az
	goto h
N:
	z = bn
	aw = l2
	ax = y
	bp = e
	ay = av
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = base.I32_div_u_s(ay, z)
	dH = bq + 48
	*(*uint8)(unsafe.Add(a, uint32(bp+f))) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(l4)))
	br = 1
	K = dI + br
	*(*int32)(unsafe.Add(a, uint32(l4))) = K
	az = ay - z*bq
	if aw == br {
		goto ah
	}
	L = 1
	bs = aw - L
	bt = base.I32_div_u_s(z, int32(10))
	aA = ax - L
	if uint32(L) < uint32(aA+L) {
		z = bt
		aw = bs
		ax = aA
		bp = K
		ay = az
		goto ai
	}
	bu = bt
	N = bs
	aB = aA
	aC = K
	bv = az
	goto O
x:
	bS = as
	cU = ac
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = bS - 1
	aW = cU << 1
	if 0 <= aW {
		bS = bT
		cU = aW
		goto aj
	}
	bU = bT
	cV = aW
	goto y
z:
	cW = cu << 2
	goto A
B:
	bX = aq - 2
	goto C
E:
	A = b1
	goto F
H:
	dr = G
	ag = 1
	ds = ae
	b4 = A >> 31 & A
	b5 = aJ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l4)))
	a5 = 10
	dt = dr * a5
	dZ = base.I32_wrap_i64(int64(uint64(dt)>>(uint(F)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(V+dY))) = uint8(dZ)
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b6 + 1
	ah = ag * a5
	o = ds * a5
	d = dt & dq
	d0 = base.B2i32(uint64(o) <= uint64(d))
	if uint64(o) <= uint64(d) {
		W = b5
		goto m
	}
	du = ah * a3
	ai = du + ah
	b7 = base.B2i32(uint64(o-d) < uint64(i))
	if uint64(o-d) < uint64(i) {
		goto al
	}
	H = du - ah
	if uint64(H) <= uint64(d) {
		B = b7
		j = d
		goto c
	}
	b8 = b6 + V
	aj = d
	ak = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = aj + i
	if base.B2i32(uint64(I) < uint64(H))|base.B2i32(uint64(aj+(i-H)) <= uint64(ak+(H-d))) == 0 {
		goto an
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	d2 = d1 - 1
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(d2)
	dv = ak + (o - (d + i))
	b9 = base.B2i32(uint64(dv) < uint64(i))
	if uint64(H) <= uint64(I) {
		B = b9
		j = I
		goto c
	}
	if uint64(i) <= uint64(dv) {
		aj = I
		ak = ak - i
		goto am
	}
	B = b9
	j = I
c:
	if base.B2i32(uint64(ai) <= uint64(j))|B == 0 {
		goto ao
	}
ap:
	W = base.B2i32(uint64(ag*20) <= uint64(j)) & base.B2i32(uint64(j) <= uint64(ag*-40+o))
m:
	ca = b4 - 1
	if uint64(o) <= uint64(d) {
		dr = d
		ag = ah
		ds = o
		b4 = ca
		b5 = W
		goto ak
	}
	ch = ca
	ci = W
	goto J
al:
	B = b7
	j = d
	goto c
an:
	B = 0
	j = aj
	goto c
ao:
	dw = j + i
	if base.B2i32(uint64(dw) < uint64(ai))|base.B2i32(uint64(dw-ai) < uint64(ai-j)) != 0 {
		W = 0
		goto m
	}
	goto ap
I:
	dx = ae - s
	g = base.I64_extend_i32_u(q) << (uint(F) % 64)
	ce = base.B2i32(uint64(dx) < uint64(g))
	if uint64(a4) <= uint64(s) {
		X = ce
		p = s
		goto d
	}
	if uint64(dx) < uint64(g) {
		X = ce
		p = s
		goto d
	}
	cf = cc + V
	dy = G + g
	al = c4 + a0 + c5
	a6 = dy
	a7 = G
	a8 = g + (dp + G + r*(a2-aY) - c0 - c3 - a0)
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = a6 + x
	if base.B2i32(uint64(al+(0-(dp+dn)-s)) < uint64(x+a8))&base.B2i32(uint64(a4) <= uint64(dz)) != 0 {
		goto ar
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	d6 = d5 - 1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(d6)
	dA = a7 + g
	dB = al + (2 - (de + dc + dd) - (dy + x))
	if uint64(dz) < uint64(a4) {
		goto as
	}
at:
	X = base.B2i32(uint64(dB) < uint64(g))
	p = dA + x
d:
	if base.B2i32(uint64(af) <= uint64(p))|X == 0 {
		goto au
	}
n:
	aL = q
	Y = base.B2i32(uint64(p) <= uint64(df-dg)) & base.B2i32(1 < uint64(p))
	goto e
ar:
	X = 0
	p = a7 + x
	goto d
as:
	if uint64(g) <= uint64(dB) {
		al = al - g
		a6 = a6 + g
		a7 = dA
		a8 = g + a8
		goto aq
	}
	goto at
au:
	dC = p + g
	if base.B2i32(uint64(dC) < uint64(af))|base.B2i32(uint64(dC-af) < uint64(af-p)) != 0 {
		aL = q
		Y = 0
		goto e
	}
	goto n
	goto n
}
