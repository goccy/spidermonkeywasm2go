//go:build !arm64 && !amd64

package p104

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p103"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, c, ar, as, at, s, t, G, bo, R, bp, bq, ab, ac, br int32
	var au, bs, H, bt, q, y, av, aw, ad, bu, bv, z, bw, bx, by, ax int32
	var bz, bA, ay, bB, I, bC, r, A, az, aA, ae, bD, bE, B, bF, bG int32
	var bH, aB, bI, bJ, aC, bK, J, bL, i, bM, bN, bO, bP, bQ, bR, K int32
	var aD, aE, C, D, bS, bT, bU, af, bV, S, bW, ag, bX, T, u, U int32
	var d, bY, bZ, E, aF, aG, b0, aH, V, b1, b2, aI, g, aJ, l, aK int32
	var aL, aM, ah, b3, L, aN, n, aO, aP, aQ, ai, b4, b5, aR, aS, b6 int32
	var W, o, aT, aU, aV, b7, N, aW, b8, X, b9, p, aj, aX, aY, O int32
	var ak, al, aZ, ca, cb, cc, cd, a0, a1, a2, ce, cf, cg, a3, h, ch int32
	var ci, cj, am, a4, Y, a5, ck, j, Z, cl, cm, a6, an, v, cn, co int32
	var f, cp, cq, a7, ao, cr, cs, a8, ap, a9, ba, bb, ct, cu, bc, cv int32
	var cw, cx, cy, bd, cz, cA, cB, cC, cD, cE, be, k, aq, bf, bg, bh int32
	var cF, cG, cH, cI int32
	var w, x, bi, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, F, bj, cT int64
	var aa, cU, cV, cW, cX, bk, cY, P, bl, bm, bn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bu, bC, bD, bL, b2, b5, cz, cA, cB, cC, cD, cR
	Q = 0
	w = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ar = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	as = l0
	at = ar
	s = Q
	t = Q
	x = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(at) <= uint32(as) {
		goto d
	}
	G = e + -48
	bo = m.G0
	R = bo - 16
	m.G0 = R
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(bq) <= uint32(bp) {
		ac = 0
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn33(m, G, R+8)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		ac = ab
		goto e
	}
	bi = *(*int64)(unsafe.Add(a, uint32(R)+8))
	cJ = int64(uint64(bi) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(G)+8)) = uint32(cJ)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = base.I32_wrap_i64(bi) & 7
	ac = ab
e:
	m.G0 = R + 16
	if ac == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch br - 1 {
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
	default:
	}
	i = e + -48
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch bM {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 5:
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = bR
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	aD = K
p:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(aE) < uint32(aD) {
		goto q
	}
r:
	C = s
	D = t
	F = x
a:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = bT
	at = bS
	s = C
	t = D
	x = F
	goto f
s:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	af = e + -16
	bV = int32(*(*int8)(unsafe.Add(a, uint32(c)+59)))
	if bV < 0 {
		goto t
	}
	S = af
u:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ag = e + -32
	bX = int32(*(*int8)(unsafe.Add(a, uint32(c)+43)))
	if bX < 0 {
		goto v
	}
	T = ag
w:
	u = m.G0
	U = u + -64
	m.G0 = U
	d = base.I32_wrap_i64(x)
	if d == 0 {
		P = w
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY == 0 {
		P = w
		goto b
	}
	bZ = m.G0
	E = bZ - 16
	m.G0 = E
	aF = d - -64
	m.StepsLeft = b - 1
	Fn627(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b0
	m.StepsLeft = b - 1
	Fn628(m, aF)
	a = m.M
	b = m.StepsLeft
	V = aG
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aH {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	b2 = Fn1043(m, b1)
	a = m.M
	b = m.StepsLeft
	V = V + 4
	goto x
d:
	goto s
k:
	aC = 16
	bK = m.G0
	J = bK - aC
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	m.StepsLeft = b - 1
	bL = Fn33(m, e+-48, J+8)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + aC
	C = s
	D = base.I32_wrap_i64(cQ)
	F = x
	goto a
j:
	r = e + -60
	A = e + -48
	m.StepsLeft = b - 1
	cO = Fn28(m, A)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = base.I32_wrap_i64(cO)
	if uint32(az) < uint32(aA+ae) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn609(m, r, aA, ae)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bE + ae
A:
	B = e + -32
	bF = int32(*(*int8)(unsafe.Add(a, uint32(B)+11)))
	if bF < 0 {
		goto B
	}
C:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bH
	cP = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(B))) = cP
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aB)
	bI = int32(*(*int8)(unsafe.Add(a, uint32(r)+11)))
	if bI < 0 {
		goto D
	}
E:
	C = s
	D = t
	F = x
	goto a
i:
	ay = 16
	bB = m.G0
	I = bB - ay
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	m.StepsLeft = b - 1
	bC = Fn33(m, e+-48, I+8)
	a = m.M
	b = m.StepsLeft
	cN = *(*int64)(unsafe.Add(a, uint32(I)+8))
	m.G0 = I + ay
	C = base.I32_wrap_i64(cN)
	D = t
	F = x
	goto a
h:
	q = e + -60
	y = e + -48
	m.StepsLeft = b - 1
	cL = Fn28(m, y)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = base.I32_wrap_i64(cL)
	if uint32(av) < uint32(aw+ad) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn609(m, q, aw, ad)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bv + ad
G:
	z = e + -16
	bw = int32(*(*int8)(unsafe.Add(a, uint32(z)+11)))
	if bw < 0 {
		goto H
	}
I:
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = by
	cM = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(z))) = cM
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ax)
	bz = int32(*(*int8)(unsafe.Add(a, uint32(q)+11)))
	if bz < 0 {
		goto J
	}
K:
	C = s
	D = t
	F = x
	goto a
g:
	au = 16
	bs = m.G0
	H = bs - au
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	m.StepsLeft = b - 1
	bt = Fn33(m, e+-48, H+8)
	a = m.M
	b = m.StepsLeft
	cK = *(*int64)(unsafe.Add(a, uint32(H)+8))
	m.G0 = H + au
	C = s
	D = t
	F = cK
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	m.StepsLeft = b - 1
	bu = Fn40(m, q, 8637602)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto I
J:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	m.StepsLeft = b - 1
	bD = Fn40(m, r, 8637602)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto C
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto E
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	K = bQ + 4
	goto c
n:
	m.StepsLeft = b - 1
	cS = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	K = bP + base.I32_wrap_i64(cS)
	goto c
m:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	K = bO + 8
	goto c
l:
	m.StepsLeft = b - 1
	cR = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = bN
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	goto r
t:
	S = bU
	goto u
v:
	T = bW
	goto w
b:
	m.G0 = U - -64
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bl
	k = e + -60
	if base.B2i32(P == bl) == be {
		goto L
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bf == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	bm = base.I64_extend_i32_u(bf) | base.I64_extend_i32_u(aq)<<32
O:
	bn = bm
P:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if bh != 0 {
		goto Q
	}
R:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ag)+11)))
	if cF < 0 {
		goto S
	}
T:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(af)+11)))
	if cH < 0 {
		goto U
	}
V:
	m.G0 = c - -64
	m.StepsLeft = b
	return bn
W:
	bj = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint32(d)+96)), base.Ui64(int64(1))))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = bj
	aI = 40
	m.StepsLeft = b - 1
	g = Fn1061(m, aI)
	a = m.M
	b = m.StepsLeft
	if g|0 == 0 {
		goto X
	}
	if S != 0 {
		goto Y
	}
	aJ = 8637602
Z:
	if S != 0 {
		goto aa
	}
	l = 0
ab:
	if uint32(l) < 2147483639 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn93(m, E+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + 16
	goto W
X:
	m.StepsLeft = b - 1
	Fn10870(m, aI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aJ = S
	goto Z
aa:
	l = s
	goto ab
ad:
	L = g + 12
	if T != 0 {
		goto ae
	}
	aN = 8637602
af:
	if T != 0 {
		goto ag
	}
	n = 0
ah:
	if uint32(n) < 2147483639 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if uint32(l) <= 10 {
		goto aj
	}
	aK = 2147483640
	aL = l & aK
	m.StepsLeft = b - 1
	aM = Fn909(m, aL+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL - aK
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	ah = aM
ak:
	if l != 0 {
		goto al
	}
am:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+l))) = uint8(b3)
	goto ad
aj:
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(l)
	ah = g
	goto ak
al:
	base.MemoryCopy(m, ah, aJ, l)
	goto am
ae:
	aN = T
	goto af
ag:
	n = t
	goto ah
an:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bj
	b5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+92)), base.Ui32(int32(1))))
	aR = d - -64
	m.StepsLeft = b - 1
	aS = Fn1044(m, aR)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto ao
	}
	o = u + -36
	aT = d + 128
	aU = 16
	aV = u + -48
	b7 = m.G0
	N = b7 - aU
	m.G0 = N
	aW = N + 8
	b8 = m.G0
	X = b8 - aU
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aT
	b9 = m.G0
	p = b9 - 32
	m.G0 = p
	aj = *(*int32)(unsafe.Add(a, uint32(X+12)))
	m.StepsLeft = b - 1
	Fn186(m, p+24, aj, aV)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		goto ap
	}
	O = p + 12
	m.StepsLeft = b - 1
	ak = Fn10869(m, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(O))) = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(aZ)
	cT = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = cT
	ca = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn171(m, aj, ca, aX, cb)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	a0 = cc
	a1 = aZ
aq:
	*(*uint8)(unsafe.Add(a, uint32(aW)+4)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(aW))) = a0
	m.G0 = p + 32
	a2 = 16
	m.G0 = X + a2
	ce = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(cf)
	m.G0 = N + a2
	cg = m.G0
	a3 = 48
	h = cg - a3
	m.G0 = h
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aa
	cU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = cU
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa
	cV = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa
	cW = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aa
	cX = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cj
	m.G0 = h + a3
	am = u + -36
	*(*int32)(unsafe.Add(a, uint32(am))) = 2097152
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	m.StepsLeft = b - 1
	a4 = Fn1041(m, u+-52, am, 5, g)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto ar
	}
	bd = u + -48
	m.StepsLeft = b - 1
	cz = Fn127(m, aT, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cA = Fn127(m, d+140, bd)
	a = m.M
	b = m.StepsLeft
as:
	m.StepsLeft = b - 1
	cB = Fn1046(m, aR)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		goto at
	}
	cY = *(*int64)(unsafe.Add(a, uint32(U)+16))
	P = cY
	goto b
ai:
	if uint32(n) <= 10 {
		goto au
	}
	aO = 2147483640
	aP = n & aO
	m.StepsLeft = b - 1
	aQ = Fn909(m, aP+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aP - aO
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	ai = aQ
av:
	if n != 0 {
		goto aw
	}
ax:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+n))) = uint8(b4)
	goto an
au:
	*(*uint8)(unsafe.Add(a, uint32(L)+11)) = uint8(n)
	ai = L
	goto av
aw:
	base.MemoryCopy(m, ai, aN, n)
	goto ax
ao:
	b6 = m.G0
	W = b6 - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	m.StepsLeft = b - 1
	Fn624(m, 8627643, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	a0 = aY
	a1 = 0
	goto aq
ar:
	Y = d + 104
	a5 = u + -52
	ck = m.G0
	j = ck - 32
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = j + 12
	if uint32(Z) < uint32(cl) {
		goto ay
	}
	a6 = 16
	an = j + a6
	v = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	co = m.G0
	f = co - a6
	m.G0 = f
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	a7 = 2
	m.StepsLeft = b - 1
	ao = Fn177(m, v, (cp-cq)>>(uint(a7)%32)+1)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(f))) = bk
	if ao != 0 {
		goto az
	}
	ap = 0
aA:
	a9 = 2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap + ao<<(uint(a9)%32)
	ba = ap + (cr-cs)>>(uint(a7)%32)<<(uint(a9)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ct
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bb + 4
	m.StepsLeft = b - 1
	Fn158(m, v, f)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc - (bc-cv)&-4
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cu
aB:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cy
	m.G0 = j + 32
	goto as
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z + 4
	goto aB
az:
	m.StepsLeft = b - 1
	a8 = Fn178(m, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	ap = a8
	goto aA
at:
	cC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+92)), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	cD = Fn610(m, g+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cE = Fn610(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	P = w
	goto b
L:
	m.StepsLeft = b - 1
	Fn34(m, k, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, k, P)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	if aq == 0 {
		bm = 0
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	bn = 0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto R
S:
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn61(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aI, c, X, Y, Z, n, s, aJ, B, aK, aL, K, L, aM, aN int32
	var aa, t, aO, aP, ab, u, aQ, j, o, ac, ad, N, aR, aS, p, aT int32
	var aU, aV, ae, aW, aX, aY, af, v, aZ, g, a0, a1, a2, a3, a4, a5 int32
	var w, ag, ah, x, a6, a7, e, a8, O, a9, C, ba, d, k, D, ai int32
	var bb, E, bc, aj, bd, q, ak, i, al, am, an, P, be, F, G, bf int32
	var bg, bh, bi, H, bj, bk, Q, bl, bm, bn, bo, ao, ap, bp, bq, br int32
	var aq, R, ar, S, bs, bt, bu, bv, bw, T, U, V, bx, as, by, at int32
	var bz, bA, bB, bC, au, h, f, bD, bE, bF, bG, bH, av, aw, bI, ax int32
	var ay, bJ, I, bK, az, bL, aA, bM, bN, W, aB, aC, aD, bO, bP, bQ int32
	var bR int32
	var J, l, r, aE, bS, bT, bU, bV, bW, bX, bY, bZ, y, z, aF, b0 int64
	var aG, aH int64
	_, _, _, _, _, _, _, _ = aO, aQ, aR, aZ, bs, bt, bK, bY
	A = 0
	J = 0
	aI = m.G0
	c = aI - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	X = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	Y = l0
	Z = X
	n = A
	l = J
	r = J
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z) <= uint32(Y) {
		goto c
	}
	s = c + 48
	aJ = m.G0
	B = aJ - 16
	m.G0 = B
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(aL) <= uint32(aK) {
		L = 0
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn33(m, s, B+8)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		L = K
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bS = int64(uint64(aE) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(s)+8)) = uint32(bS)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = base.I32_wrap_i64(aE) & 7
	L = K
d:
	m.G0 = B + 16
	if L == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch aM - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	g = c + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch a0 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 5:
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = a5
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	ag = w
p:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ah) < uint32(ag) {
		goto q
	}
r:
	x = n
	y = l
	z = r
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Y = a7
	Z = a6
	n = x
	l = y
	r = z
	goto g
s:
	e = c + 36
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	O = c - -64
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if a9 < 0 {
		goto t
	}
	C = O
u:
	ba = m.G0
	d = ba - 48
	m.G0 = d
	k = base.I32_wrap_i64(r)
	if k != 0 {
		goto v
	}
w:
	ai = 8393788
	m.StepsLeft = b - 1
	bb = Fn1018(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, e, ai, bb)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = d + 48
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	h = c + 24
	f = c + 12
	bD = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if au <= bD {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn618(m, f, bF, bG)
	a = m.M
	b = m.StepsLeft
z:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if av < 0 {
		goto A
	}
	aw = av
B:
	if aw != 0 {
		goto C
	}
D:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bM < 0 {
		goto E
	}
F:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aB == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aG = base.I64_extend_i32_u(aB) | base.I64_extend_i32_u(W)<<32
H:
	aH = aG
I:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD != 0 {
		goto J
	}
K:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bO < 0 {
		goto L
	}
M:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(O)+11)))
	if bQ < 0 {
		goto N
	}
O:
	m.G0 = c + 80
	m.StepsLeft = b
	return aH
c:
	goto s
k:
	aY = m.G0
	af = 16
	v = aY - af
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	m.StepsLeft = b - 1
	aZ = Fn33(m, c+48, v+8)
	a = m.M
	b = m.StepsLeft
	bX = *(*int64)(unsafe.Add(a, uint32(v)+8))
	m.G0 = v + af
	x = base.I32_wrap_i64(bX)
	y = l
	z = r
	goto a
j:
	j = c + 36
	o = c + 48
	m.StepsLeft = b - 1
	bV = Fn28(m, o)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	N = base.I32_wrap_i64(bV)
	if uint32(ac) < uint32(ad+N) {
		goto P
	}
	m.StepsLeft = b - 1
	Fn609(m, j, ad, N)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aS + N
Q:
	p = c - -64
	aT = int32(*(*int8)(unsafe.Add(a, uint32(p)+11)))
	if aT < 0 {
		goto R
	}
S:
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aV
	bW = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bW
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	aW = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if aW < 0 {
		goto T
	}
U:
	x = n
	y = l
	z = r
	goto a
i:
	aP = m.G0
	ab = 16
	u = aP - ab
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	m.StepsLeft = b - 1
	aQ = Fn33(m, c+48, u+8)
	a = m.M
	b = m.StepsLeft
	bU = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + ab
	x = n
	y = bU
	z = r
	goto a
h:
	aN = m.G0
	aa = 16
	t = aN - aa
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	m.StepsLeft = b - 1
	aO = Fn33(m, c+48, t+8)
	a = m.M
	b = m.StepsLeft
	bT = *(*int64)(unsafe.Add(a, uint32(t)+8))
	m.G0 = t + aa
	x = n
	y = l
	z = bT
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	m.StepsLeft = b - 1
	aR = Fn40(m, j, 8637602)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto S
T:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto U
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	w = a4 + 4
	goto b
n:
	m.StepsLeft = b - 1
	bZ = Fn28(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	w = a3 + base.I32_wrap_i64(bZ)
	goto b
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	w = a2 + 8
	goto b
l:
	m.StepsLeft = b - 1
	bY = Fn28(m, g)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = a1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	goto r
t:
	C = a8
	goto u
V:
	if l == 0 {
		E = A
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))+16))
	if aF&-4294967296 != -498216206336 {
		E = A
		goto e
	}
	E = base.I32_wrap_i64(aF)
e:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = D + 12
	bc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bc
	if E == 0 {
		goto W
	}
	q = d + 24
	if C != 0 {
		goto X
	}
	ak = 8637602
Y:
	if C != 0 {
		goto Z
	}
	i = 0
aa:
	if uint32(i) < 2147483639 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D != 0 {
		goto V
	}
	goto w
f:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	goto x
W:
	aj = 8393788
	m.StepsLeft = b - 1
	bd = Fn1018(m, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, e, aj, bd)
	a = m.M
	b = m.StepsLeft
	goto f
X:
	ak = C
	goto Y
Z:
	i = n
	goto aa
ac:
	F = d + 16
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	bg = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(bf)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	H = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+792))
	*(*int32)(unsafe.Add(a, uint32(H)+792)) = bj + 1
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = H
	bk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = bk
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 52
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(d)+35)))
	if bo < 0 {
		goto ad
	}
	ao = q
ae:
	ap = d + 8
	m.StepsLeft = b - 1
	bp = Fn5493(m, bm, d+44, ao, ap)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn90(m, bu, ap, e)
	a = m.M
	b = m.StepsLeft
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+88))
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = V
	if V != 0 {
		goto ah
	}
	as = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(T)+84)) = as
	if U != 0 {
		goto aj
	}
ak:
	at = d + 24
	bz = int32(*(*int8)(unsafe.Add(a, uint32(at)+11)))
	if bz < 0 {
		goto al
	}
am:
	goto f
ab:
	if uint32(i) <= 10 {
		goto an
	}
	al = 2147483640
	am = i & al
	m.StepsLeft = b - 1
	an = Fn909(m, am+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am - al
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	P = an
ao:
	if i != 0 {
		goto ap
	}
aq:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(be)
	goto ac
an:
	*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(i)
	P = q
	goto ao
ap:
	base.MemoryCopy(m, P, ak, i)
	goto aq
ad:
	ao = bn
	goto ae
af:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = m.G0
	aq = 16
	R = br - aq
	m.G0 = R
	m.StepsLeft = b - 1
	ar = Fn40(m, e, 8627935)
	a = m.M
	b = m.StepsLeft
	S = R + 4
	m.StepsLeft = b - 1
	Fn84(m, S, bq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, S, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bs = Fn610(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bt = Fn612(m, ar, 8393828)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + aq
	goto ag
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	as = bx
	goto ai
aj:
	by = *(*int32)(unsafe.Add(a, uint32(U)+792))
	*(*int32)(unsafe.Add(a, uint32(U)+792)) = by - 1
	goto ak
al:
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto am
y:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bE
	b0 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b0
	goto z
A:
	aw = bH
	goto B
C:
	m.StepsLeft = b - 1
	Fn34(m, h, 1, 2)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if ax < 0 {
		goto ar
	}
	ay = ax
as:
	m.StepsLeft = b - 1
	Fn35(m, h, base.I64_extend_i32_u(ay))
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	bK = base.B2i32(I < 0)
	if I < 0 {
		goto at
	}
	az = f
au:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I < 0 {
		goto av
	}
	aA = I
aw:
	m.StepsLeft = b - 1
	Fn46(m, h, az, aA)
	a = m.M
	b = m.StepsLeft
	goto D
ar:
	ay = bI
	goto as
at:
	az = bJ
	goto au
av:
	aA = bL
	goto aw
E:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	if W == 0 {
		aG = 0
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	aH = 0
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto K
L:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn67(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f, d, aw, ax, ay, q, r, s, J, bi, R, bj, bk, ac, ad int32
	var bl, az, bm, K, bn, t, D, aA, aB, ae, bo, bp, E, bq, br, bs int32
	var aC, bt, bu, aD, bv, L, bw, u, F, aE, aF, af, bx, by, G, bz int32
	var bA, bB, aG, bC, bD, aH, bE, N, bF, aI, bG, O, bH, j, bI, bJ int32
	var bK, bL, bM, bN, P, aJ, aK, y, z, A, bO, bP, bQ, ag, bR, S int32
	var bS, ah, bT, T, v, g, B, U, bU, bV, aL, V, W, bW, bX, bY int32
	var X, bZ, b0, w, aM, l, aN, aO, aP, ai, b1, n, aQ, o, aR, aS int32
	var aT, aj, b2, h, Y, b3, e, b4, b5, Z, b6, i, b7, b8, aU, ak int32
	var aV, b9, al, ca, cb, cc, cd, aa, ce, aW, cf, aX, am, aY, aZ, cg int32
	var ch, ci, cj, a0, a1, a2, ck, cl, Q, an, cm, c, ao, cn, ap, a3 int32
	var aq, co, ar, a4, cp, p, cq, cr, cs, ct, cu, a5, cv, cw, a6, cx int32
	var cy, as, at, au, cz, a7, cA, cB, cC, a8, k, av, a9, ba, bb, cD int32
	var cE, cF, cG int32
	var H, x, bc, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, C, cS int64
	var bd, be, ab, bf, bg, bh int64
	_, _, _, _, _, _, _, _ = bn, bo, bw, bx, bF, bH, ce, cQ
	I = 0
	H = 0
	f = m.G0
	d = f + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	aw = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	ax = l0
	ay = aw
	q = I
	r = I
	s = I
	x = H
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay) <= uint32(ax) {
		goto d
	}
	J = f + -48
	bi = m.G0
	R = bi - 16
	m.G0 = R
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(bk) <= uint32(bj) {
		ad = 0
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn33(m, J, R+8)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		ad = ac
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(R)+8))
	cH = int64(uint64(bc) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(J)+8)) = uint32(cH)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = base.I32_wrap_i64(bc) & 7
	ad = ac
e:
	m.G0 = R + 16
	if ad == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	switch bl - 1 {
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
	}
	j = f + -48
	bI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch bI {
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
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = bN
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	aJ = P
q:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aK) < uint32(aJ) {
		goto r
	}
s:
	y = q
	z = r
	A = s
	C = x
a:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = bP
	ay = bO
	q = y
	r = z
	s = A
	x = C
	goto f
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ag = f + -16
	bR = int32(*(*int8)(unsafe.Add(a, uint32(d)+59)))
	if bR < 0 {
		goto u
	}
	S = ag
v:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = f + -32
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+43)))
	if bT < 0 {
		goto w
	}
	T = ah
x:
	v = m.G0
	g = v + -64
	m.G0 = g
	B = base.I32_wrap_i64(x)
	if B == 0 {
		ab = H
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U == 0 {
		ab = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = U + 12
	bU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bV
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = v + -12
	V = v + -20
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	bW = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aL)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	X = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+792))
	*(*int32)(unsafe.Add(a, uint32(X)+792)) = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = X
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+84)) = b0
	w = v + -32
	if S != 0 {
		goto y
	}
	aM = 8637602
z:
	if S != 0 {
		goto A
	}
	l = 0
B:
	if uint32(l) < 2147483639 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto t
l:
	aI = 16
	bG = m.G0
	O = bG - aI
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	m.StepsLeft = b - 1
	bH = Fn33(m, f+-48, O+8)
	a = m.M
	b = m.StepsLeft
	cP = *(*int64)(unsafe.Add(a, uint32(O)+8))
	m.G0 = O + aI
	y = q
	z = r
	A = base.I32_wrap_i64(cP)
	C = x
	goto a
k:
	aH = 16
	bE = m.G0
	N = bE - aH
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	m.StepsLeft = b - 1
	bF = Fn33(m, f+-48, N+8)
	a = m.M
	b = m.StepsLeft
	cO = *(*int64)(unsafe.Add(a, uint32(N)+8))
	m.G0 = N + aH
	y = q
	z = base.I32_wrap_i64(cO)
	A = s
	C = x
	goto a
j:
	u = f + -60
	F = f + -48
	m.StepsLeft = b - 1
	cM = Fn28(m, F)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	af = base.I32_wrap_i64(cM)
	if uint32(aE) < uint32(aF+af) {
		goto D
	}
	m.StepsLeft = b - 1
	Fn609(m, u, aF, af)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = by + af
E:
	G = f + -32
	bz = int32(*(*int8)(unsafe.Add(a, uint32(G)+11)))
	if bz < 0 {
		goto F
	}
G:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bB
	cN = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(G))) = cN
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+11)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aG)
	bC = int32(*(*int8)(unsafe.Add(a, uint32(u)+11)))
	if bC < 0 {
		goto H
	}
I:
	y = q
	z = r
	A = s
	C = x
	goto a
i:
	aD = 16
	bv = m.G0
	L = bv - aD
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	m.StepsLeft = b - 1
	bw = Fn33(m, f+-48, L+8)
	a = m.M
	b = m.StepsLeft
	cL = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + aD
	y = base.I32_wrap_i64(cL)
	z = r
	A = s
	C = x
	goto a
h:
	t = f + -60
	D = f + -48
	m.StepsLeft = b - 1
	cJ = Fn28(m, D)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = base.I32_wrap_i64(cJ)
	if uint32(aA) < uint32(aB+ae) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn609(m, t, aB, ae)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bp + ae
K:
	E = f + -16
	bq = int32(*(*int8)(unsafe.Add(a, uint32(E)+11)))
	if bq < 0 {
		goto L
	}
M:
	bs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bs
	cK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cK
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+11)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aC)
	bt = int32(*(*int8)(unsafe.Add(a, uint32(t)+11)))
	if bt < 0 {
		goto N
	}
O:
	y = q
	z = r
	A = s
	C = x
	goto a
g:
	az = 16
	bm = m.G0
	K = bm - az
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	m.StepsLeft = b - 1
	bn = Fn33(m, f+-48, K+8)
	a = m.M
	b = m.StepsLeft
	cI = *(*int64)(unsafe.Add(a, uint32(K)+8))
	m.G0 = K + az
	y = q
	z = r
	A = s
	C = cI
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	m.StepsLeft = b - 1
	bo = Fn40(m, t, 8637602)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	goto M
N:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	goto O
D:
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	m.StepsLeft = b - 1
	bx = Fn40(m, u, 8637602)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	goto G
H:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto I
p:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	P = bM + 4
	goto b
o:
	m.StepsLeft = b - 1
	cR = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	P = bL + base.I32_wrap_i64(cR)
	goto b
n:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	P = bK + 8
	goto b
m:
	m.StepsLeft = b - 1
	cQ = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = bJ
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	goto s
u:
	S = bQ
	goto v
w:
	T = bS
	goto x
c:
	m.G0 = g - -64
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bf
	k = f + -60
	if base.B2i32(ab == bf) == a8 {
		goto P
	}
Q:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	bg = base.I64_extend_i32_u(a9) | base.I64_extend_i32_u(av)<<32
S:
	bh = bg
T:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb != 0 {
		goto U
	}
V:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(ah)+11)))
	if cD < 0 {
		goto W
	}
X:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ag)+11)))
	if cF < 0 {
		goto Y
	}
Z:
	m.G0 = d - -64
	m.StepsLeft = b
	return bh
y:
	aM = S
	goto z
A:
	l = q
	goto B
aa:
	n = v + -44
	if T != 0 {
		goto ab
	}
	aQ = 8637602
ac:
	if T != 0 {
		goto ad
	}
	o = 0
ae:
	if uint32(o) < 2147483639 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if uint32(l) <= 10 {
		goto ag
	}
	aN = 2147483640
	aO = l & aN
	m.StepsLeft = b - 1
	aP = Fn909(m, aO+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aO - aN
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	ai = aP
ah:
	if l != 0 {
		goto ai
	}
aj:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+l))) = uint8(b1)
	goto aa
ag:
	*(*uint8)(unsafe.Add(a, uint32(w)+11)) = uint8(l)
	ai = w
	goto ah
ai:
	base.MemoryCopy(m, ai, aM, l)
	goto aj
ab:
	aQ = T
	goto ac
ad:
	o = r
	goto ae
ak:
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = 0
	b3 = m.G0
	e = b3 - 32
	m.G0 = e
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(w)+11)))
	if b5 < Y {
		goto al
	}
	Z = w
am:
	b6 = m.G0
	i = b6 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i + 20
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b7
	if Z != 0 {
		goto an
	}
ao:
	ak = 1
	aV = 8637760
	m.StepsLeft = b - 1
	b9 = Fn6769(m, h, ak, s, 0, aV, i+28, aV, ak, ak)
	a = m.M
	b = m.StepsLeft
	al = b9
ap:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	m.G0 = i + 32
	if al != 0 {
		goto aq
	}
	Q = Y
ar:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an + 12
	cm = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = v + -56
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cm
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if Q == 0 {
		goto as
	}
	cp = m.G0
	p = cp - 16
	m.G0 = p
	if Q != 0 {
		goto at
	}
	bd = 0
au:
	m.G0 = p + 16
	be = bd
av:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	a5 = v + -44
	cv = int32(*(*int8)(unsafe.Add(a, uint32(a5)+11)))
	if cv < 0 {
		goto aw
	}
ax:
	a6 = v + -32
	cx = int32(*(*int8)(unsafe.Add(a, uint32(a6)+11)))
	if cx < 0 {
		goto ay
	}
az:
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+88))
	au = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = au
	if au != 0 {
		goto aA
	}
	a7 = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(as)+84)) = a7
	if at != 0 {
		goto aC
	}
aD:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	ab = be
	goto c
af:
	if uint32(o) <= 10 {
		goto aE
	}
	aR = 2147483640
	aS = o & aR
	m.StepsLeft = b - 1
	aT = Fn909(m, aS+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aS - aR
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	aj = aT
aF:
	if o != 0 {
		goto aG
	}
aH:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+o))) = uint8(b2)
	goto ak
aE:
	*(*uint8)(unsafe.Add(a, uint32(n)+11)) = uint8(o)
	aj = n
	goto aF
aG:
	base.MemoryCopy(m, aj, aQ, o)
	goto aH
al:
	Z = b4
	goto am
an:
	m.StepsLeft = b - 1
	b8 = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	aU = Fn6707(m, h, Z, b8, i+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aU
	if aU == 0 {
		al = Y
		goto ap
	}
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	cc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(n)+11)))
	ce = base.B2i32(aa < 0)
	if aa < 0 {
		goto aI
	}
	aW = n
aJ:
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aa < 0 {
		goto aK
	}
	aX = aa
aL:
	m.StepsLeft = b - 1
	am = Fn1102(m, h, aW, aX)
	a = m.M
	b = m.StepsLeft
	aY = h + 24
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ
	if am != 0 {
		goto aM
	}
	a0 = aZ
	a1 = aY
	a2 = Y
aN:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	ck = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	Q = a2
	goto ar
aI:
	aW = cd
	goto aJ
aK:
	aX = cf
	goto aL
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(am) | -489626271744
	m.StepsLeft = b - 1
	Fn1121(m, cg, 4, e)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = cj
	a1 = ch
	a2 = ci
	goto aN
as:
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = 0
	ao = c + 1104
	cn = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if ao == cn {
		goto aO
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	aq = c + 1128
	co = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if aq == co {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	be = 0
	goto av
aO:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	ap = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = ap + 3936
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+3940)) = ao
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = ar + 3816
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = a4
	*(*int32)(unsafe.Add(a, uint32(a4))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+3820)) = aq
	goto aR
at:
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 52
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cq
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(Q) | -498216206336
	m.StepsLeft = b - 1
	cS = Fn81(m, c, p+8)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	bd = cS
	goto au
aw:
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	a7 = cz
	goto aB
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(at)+792))
	*(*int32)(unsafe.Add(a, uint32(at)+792)) = cA - 1
	goto aD
P:
	m.StepsLeft = b - 1
	Fn34(m, k, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, k, ab)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	if av == 0 {
		bg = 0
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	bh = 0
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto V
W:
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto Z
}
func Fn91(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, c, x, aD, y, f, l, aE, n, z, o, N, aF, aG, O, P int32
	var Q, p, aH, R, S, g, aI, i, j, e, A, q, T, aJ, aK, aL int32
	var U, V, B, C, W, X, r, Y, D, Z, E, s, aM, t, k, aa int32
	var ab, ac, ad, ae, af, aN, F, ag, aO, ah, aP, u, ai, aQ, aR, aS int32
	var aj, aT, aU, ak, al, am, an, G, aV, d, aW, H, h, ao, I, aX int32
	var aY, aZ, ap, aq, ar, as, J, at, au, a0, a1, v, K, a2, a3, a4 int32
	var av, a5, L, a6, a7, aw, a8, a9, ax, ba, bb, bc, bd, w, be, bf int32
	var bg, bh, bi, bj, ay, az, aA int32
	var aB, bk, bl int64
	aC = m.G0
	c = aC - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + l2
	x = c + 16
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = aD - y
	if y != 0 {
		goto f
	}
	l = 1
g:
	aE = m.G0
	n = aE - 16
	m.G0 = n
	z = f & 2147483632
	if z != 0 {
		goto h
	}
i:
	P = f & 15
	if P == 0 {
		g = f
		goto b
	}
	Q = P
	p = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(l+p))))
	if aH < 0 {
		goto k
	}
	R = 1
	S = Q - R
	if S != 0 {
		Q = S
		p = p + R
		goto j
	}
	g = f
b:
	m.G0 = n + 16
	if f != g {
		goto l
	}
	ab = 0
m:
	m.StepsLeft = b - 1
	ac = Fn5985(m, l0, x, ab)
	a = m.M
	b = m.StepsLeft
	ad = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ae
	if ac == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if af == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(af)+72))
	F = aN
p:
	ag = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aO
	ah = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = -523986010112
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aP
	u = 0
	if F == u {
		w = u
		goto c
	}
	ai = c + 80
	m.StepsLeft = b - 1
	aQ = Fn5493(m, l0, c+96, 8554443, ai)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		w = u
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if aB&-4294967296 != -498216206336 {
		w = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	*(*uint32)(unsafe.Add(a, uint32(c)+68)) = uint32(aB)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -523986010112
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aS
	aj = c + 48
	m.StepsLeft = b - 1
	aT = Fn5493(m, l0, c+68, 8504591, aj)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto q
	}
	ax = 0
r:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	w = ax
c:
	be = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ay = bj
	az = w
	aA = bi
s:
	*(*int32)(unsafe.Add(a, uint32(aA))) = ay
	m.G0 = c + 112
	m.StepsLeft = b
	return az
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = y
	goto g
h:
	o = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = l + o
	m.StepsLeft = b - 1
	aF = Fn311(m, N)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto v
	}
	O = o + 16
	if z != O {
		o = O
		goto u
	}
	goto i
v:
	m.StepsLeft = b - 1
	Fn312(m, n+8, N)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = aG + o
	goto b
k:
	g = p
	goto b
l:
	if uint32(f) < uint32(g) {
		goto t
	}
	aI = m.G0
	i = aI - 16
	m.G0 = i
	j = g + l
	e = f - g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = e & -16
	if A != 0 {
		goto x
	}
y:
	V = e & 15
	if V != 0 {
		goto z
	}
	k = 1
a:
	m.G0 = i + 16
	if k != 0 {
		goto A
	}
	aa = 2
B:
	ab = aa
	goto m
C:
	m.StepsLeft = b - 1
	Fn237(m, s, e, 21522108)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn226(m, t, e, e, 21522124)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = 0
	if Z&254 != 194 {
		k = E
		goto a
	}
	s = D + 1
	if s == e {
		k = E
		goto a
	}
	if uint32(e) <= uint32(s) {
		goto C
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(j+s))))
	if -64 <= aM {
		k = E
		goto a
	}
	t = D + 2
	if uint32(t) <= uint32(e) {
		goto E
	}
	goto D
x:
	q = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = j + q
	m.StepsLeft = b - 1
	aJ = Fn311(m, T)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto G
	}
	U = q + 16
	if A != U {
		q = U
		goto F
	}
	goto y
G:
	m.StepsLeft = b - 1
	Fn312(m, i+8, T)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	D = aK + q
	Z = aL
	goto d
z:
	B = j + e&2147483632
	C = A
	W = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if X < 0 {
		D = C
		Z = X
		goto d
	}
	r = 1
	Y = W - r
	if Y != 0 {
		B = B + r
		C = C + r
		W = Y
		goto H
	}
	k = r
	goto a
E:
	j = j + t
	e = e - t
	goto w
A:
	aa = 1
	goto B
n:
	ay = ae
	az = 0
	aA = ad
	goto s
o:
	F = 0
	goto p
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637692
	ak = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+108)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bk | -489626271744
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	al = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	am = 8
	an = c + am
	G = 0
	aV = m.G0
	d = aV - 128
	m.G0 = d
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 28
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0 | al
	H = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aW
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	if 500001 <= uint32(h) {
		goto I
	}
	I = h + 2
	if 7 <= uint32(h) {
		goto J
	}
	ap = H
	aq = G
K:
	ar = 3
	as = ap + aq<<(uint(ar)%32)
	J = as
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = -523986010112
	at = J + 8
	if uint32(at) < uint32(as+I<<(uint(ar)%32)) {
		J = at
		goto L
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a0 + I
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1 + 16
	if h != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	a5 = Fn5157(m, l0, aj, ai, d+8, l3, 0)
	a = m.M
	b = m.StepsLeft
	L = a5
e:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8637672
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	aw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if H != aw {
		goto O
	}
P:
	m.G0 = d + 128
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ax = L
	goto r
Q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ao = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 118, ao)
	a = m.M
	b = m.StepsLeft
	L = ao
	goto e
J:
	m.StepsLeft = b - 1
	aX = Fn162(m, d+40, I)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(d)+48))
		aZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
		ap = aZ
		aq = aY
		goto K
	}
	L = 0
	goto e
M:
	v = au
	K = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(a2) <= uint32(K) {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bl = *(*int64)(unsafe.Add(a, uint32(a4+v)))
	*(*int64)(unsafe.Add(a, uint32(a3+v))) = bl
	av = K + 1
	if h != av {
		v = v + 8
		K = av
		goto R
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, x, S, o, T, U, y, V, W, g, X, h, p, Y, q int32
	var d, z, i, Z, aa, ab, A, ac, ad, ae, af, B, ag, C, ah, r int32
	var s, D, E, f, t, ai, aj, u, j, F, ak, k, G, l, H, n int32
	var v, I, al, am, w, an, J, ao, ap, K, L, aq, ar, as, at, N int32
	var au, av, aw, ax, ay, O, az, P, aA, aB, aC, aD, aE int32
	var Q, R, aF, aG, aH int64
	e = m.G0
	c = e + -64
	m.G0 = c
	if l3 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -523986010112
	o = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	m.StepsLeft = b - 1
	U = Fn91(m, l1, l2, l3, e+-8)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto f
	}
g:
	y = 8393415
	m.StepsLeft = b - 1
	V = Fn1018(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, y, V)
	a = m.M
	b = m.StepsLeft
h:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
i:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	x = 8637602
	m.StepsLeft = b - 1
	S = Fn1018(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, x, S)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + 12
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e + -28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	X = m.G0
	h = X - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	p = e + -20
	m.StepsLeft = b - 1
	Y = Fn1138(m, l1, p, h+8)
	a = m.M
	b = m.StepsLeft
	if Y == g {
		q = g
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if 4294967296 <= uint64(R) {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(e+-32))) = uint32(R)
	q = 1
b:
	m.G0 = h + 16
	if q != 0 {
		goto l
	}
	P = 8393415
	m.StepsLeft = b - 1
	aA = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, P, aA)
	a = m.M
	b = m.StepsLeft
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	goto h
f:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if Q&-4294967296 == -498216206336 {
		goto j
	}
	goto g
k:
	m.StepsLeft = b - 1
	Fn11038(m, l1, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	q = g
	goto b
l:
	d = l4 + 16
	z = e + -40
	i = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if !(uint32(i) < uint32(Z)) {
		O = 8637602
		m.StepsLeft = b - 1
		az = Fn1018(m, O)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn609(m, l0, O, az)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	m.StepsLeft = b - 1
	ab = Fn5492(m, l1, p, i, p, z)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	af = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	m.StepsLeft = b - 1
	Fn92(m, l1, z, e+-56)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B == ag {
		goto o
	}
	J = B
p:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(ao+J<<3))) = aH
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap + K
	L = K
q:
	if L != 0 {
		goto r
	}
	N = 8393381
	m.StepsLeft = b - 1
	au = Fn1018(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, N, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	goto a
n:
	A = 8393415
	m.StepsLeft = b - 1
	ac = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, A, ac)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	goto a
o:
	C = l4 + 40
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah == C {
		u = 16
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto t
	}
	if 134217727 < uint32(r) {
		f = 0
		goto c
	}
	s = 1
	D = r << (uint(s) % 32)
	E = D << 3
	f = base.B2i32(7 < uint32(s<<(uint(0-base.I32_clz(E-s))%32)-E)) | D
c:
	if f == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != C {
		goto v
	}
	u = f
s:
	m.StepsLeft = b - 1
	j = Fn163(m, d, u)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto w
	}
x:
	w = base.B2i32(j != 0)
d:
	if w == 0 {
		L = 0
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = an
	goto p
v:
	m.StepsLeft = b - 1
	l = Fn163(m, d, f)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto y
	}
z:
	w = base.B2i32(l != 0)
	goto d
t:
	f = 1
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t&1 != 0 {
		goto A
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+74)) = uint8(ai)
B:
	w = 0
	goto d
A:
	m.StepsLeft = b - 1
	Fn6732(m, t&-2)
	a = m.M
	b = m.StepsLeft
	goto B
w:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = k + F
	if !(uint32(G) < uint32(F+ak<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
		goto x
	}
	aF = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(k+j))) = aF
	k = k + 8
	goto C
y:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = 0
	v = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = n + H
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(I) < uint32(v+al<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, v)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		goto z
	}
	aG = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(n+l))) = aG
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = n + 8
	v = am
	goto D
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	i = i + 1
	goto m
}
func Fn233(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	d := m.StepsLeft
	a := m.M
	var dv, kx, e, b, c, g, ky, ai, aj, ak, h, al, V, dw, am, dx int32
	var bP, bQ, an, dy, i, ao, kz, j, dz, kA, ap, aq, ar, k, as, W int32
	var dA, at, dB, bR, bS, au, dC, l, av, kB, n, dD, kC, aw, ax, ay int32
	var o, az, X, dE, aA, dF, bT, bU, aB, dG, p, aC, kD, q, dH, kE int32
	var aD, aE, aF, r, aG, Y, dI, aH, dJ, bV, bW, aI, dK, s, aJ, t int32
	var dL, kF, aK, aL, aM, u, aN, Z, dM, aO, dN, bX, bY, aP, dO, v int32
	var aQ, kG, w, dP, kH, aR, aS, aT, x, aU, aa, dQ, aV, dR, bZ, b0 int32
	var aW, dS, y, aX, kI, z, dT, kJ, aY, aZ, a0, A, a1, ab, dU, a2 int32
	var dV, b1, b2, a3, dW, B, a4, kK, C, dX, kL, a5, a6, a7, D, a8 int32
	var ac, dY, a9, dZ, b3, b4, ba, d0, E, bb, kM, F, d1, kN, bc, bd int32
	var be, G, bf, ad, d2, bg, d3, b5, b6, bh, d4, H, bi, kO, I, d5 int32
	var kP, bj, bk, bl, J, bm, ae, d6, bn, d7, b7, b8, bo, d8, K, bp int32
	var kQ, L, d9, kR, bq, br, bs, N, bt, af, ea, bu, eb, b9, ca, bv int32
	var ec, O, bw, kS, P, ed, kT, bx, by, bz, Q, bA, ag, ee, bB, ef int32
	var cb, cc, bC, eg, R, bD, kU, S, eh, kV, bE, bF, bG, T, bH, ah int32
	var ei, bI, ej, cd, ce, bJ, ek, U, bK int32
	var el, kW, cf, kX, cg, kY, kZ, em, ch, k0, en, k1, eo, ep, k2, eq int64
	var er, es, et, eu, ev, k3, k4, k5, k6, ci, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, k7, cj, k8, ck, k9, eM int64
	var la, cl, lb, cm, lc, ld, eN, cn, le, eO, lf, eP, eQ, lg, eR, eS int64
	var eT, eU, eV, eW, lh, li, lj, lk, co, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, ll, cp, lm, cq, ln, fd, lo int64
	var cr, lp, cs, lq, lr, fe, ct, ls, ff, lt, fg, fh, lu, fi, fj, fk int64
	var fl, fm, fn, lv, lw, lx, ly, cu, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, lz, cv, lA, cw, lB, fE, lC, cx int64
	var lD, cy, lE, lF, fF, cz, lG, fG, lH, fH, fI, lI, fJ, fK, fL, fM int64
	var fN, fO, lJ, lK, lL, lM, cA, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, lN, cB, lO, cC, lP, f5, lQ, cD, lR int64
	var cE, lS, lT, f6, cF, lU, f7, lV, f8, f9, lW, ga, gb, gc, gd, ge int64
	var gf, lX, lY, lZ, l3, cG, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, l4, cH, l5, cI, l6, gx, l7, cJ, l8, cK int64
	var l9, ma, gy, cL, mb, gz, mc, gA, gB, md, gC, gD, gE, gF, gG, gH int64
	var me, mf, mg, mh, cM, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, mi, cN, mj, cO, mk, gY, ml, cP, mm, cQ, mn int64
	var mo, gZ, cR, mp, g0, mq, g1, g2, mr, g3, g4, g5, g6, g7, g8, ms int64
	var mt, mu, mv, cS, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, mw, cT, mx, cU, my, hp, mz, cV, mA, cW, mB, mC int64
	var hq, cX, mD, hr, mE, hs, ht, mF, hu, hv, hw, hx, hy, hz, mG, mH int64
	var mI, mJ, cY, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, mK, cZ, mL, c0, mM, hQ, mN, c1, mO, c2, mP, mQ, hR int64
	var c3, mR, hS, mS, hT, hU, mT, hV, hW, hX, hY, hZ, h0, mU, mV, mW int64
	var mX, c4, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, mY, c5, mZ, c6, m0, ii, m1, c7, m2, c8, m3, m4, ij, c9 int64
	var m5, ik, m6, il, im, m7, in, io, ip, iq, ir, is, m8, m9, na, nb int64
	var da, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, nc, db, nd, dc, ne, iJ, nf, dd, ng, de, nh, ni, iK, df, nj int64
	var iL, nk, iM, iN, nl, iO, iP, iQ, iR, iS, iT, nm, nn, no, np, dg int64
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var nq, dh, nr, di, ns, ja, nt, dj, nu, dk, nv, nw, jb, dl, nx, jc int64
	var ny, jd, je, nz, jf, jg, jh, ji, jj, jk, nA, nB, nC, nD, dm, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, nE int64
	var dn, nF, do, nG, jB, nH, dp, nI, dq, nJ, nK, jC, dr, nL, jD, nM int64
	var jE, jF, nN, jG, jH, jI, jJ, jK, jL, nO, nP, nQ, nR, ds, jM, jN int64
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, nS, dt int64
	var nT, du, nU, j2, nV, j3, nW, nX, nY, nZ, j4, j5, bL, j6, j7, bM int64
	var j8, f, j9, ka, bN, kb, kc, kd, ke, bO, kf, kg, kh, ki, kj, kk int64
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int64
	dv = 0
	el = 0
	kx = m.G0
	e = kx - 80
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = el
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = el
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l0 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 3
	b = e + 8
	c = e + 76
	g = 4
	ky = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky + g
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == dv {
		V = dv
		goto a
	}
	aj = 8 - ai
	if uint32(aj) < uint32(g) {
		goto n
	}
	ak = g
o:
	if uint32(ak) < 4 {
		goto p
	}
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	h = 4
	cf = kW
q:
	if uint32(h|1) < uint32(ak) {
		goto r
	}
	cg = cf
	al = h
s:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(al) < uint32(ak) {
		goto t
	}
	em = cg
u:
	ch = kY | em<<(uint(base.I64_extend_i32_u(ai<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	if uint32(aj) <= uint32(g) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + ai
w:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kz)
	j = 1
	dz = 0
	kA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kA + j
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == dz {
		W = dz
		goto b
	}
	aq = 8 - ap
	if uint32(aq) < uint32(j) {
		goto x
	}
	ar = j
y:
	if uint32(ar) < 4 {
		goto z
	}
	la = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	k = 4
	cl = la
A:
	if uint32(k|1) < uint32(ar) {
		goto B
	}
	cm = cl
	as = k
C:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(as) < uint32(ar) {
		goto D
	}
	eN = cm
E:
	cn = lc | eN<<(uint(base.I64_extend_i32_u(ap<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	if uint32(aq) <= uint32(j) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + ap
G:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kB)
	n = 1
	dD = 0
	kC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC + n
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == dD {
		X = dD
		goto c
	}
	ax = 8 - aw
	if uint32(ax) < uint32(n) {
		goto H
	}
	ay = n
I:
	if uint32(ay) < 4 {
		goto J
	}
	lo = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	o = 4
	cr = lo
K:
	if uint32(o|1) < uint32(ay) {
		goto L
	}
	cs = cr
	az = o
M:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(az) < uint32(ay) {
		goto N
	}
	fe = cs
O:
	ct = lq | fe<<(uint(base.I64_extend_i32_u(aw<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	if uint32(ax) <= uint32(n) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + aw
Q:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kD)
	q = 1
	dH = 0
	kE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kE + q
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == dH {
		Y = dH
		goto d
	}
	aE = 8 - aD
	if uint32(aE) < uint32(q) {
		goto R
	}
	aF = q
S:
	if uint32(aF) < 4 {
		goto T
	}
	lC = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	r = 4
	cx = lC
U:
	if uint32(r|1) < uint32(aF) {
		goto V
	}
	cy = cx
	aG = r
W:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aG) < uint32(aF) {
		goto X
	}
	fF = cy
Y:
	cz = lE | fF<<(uint(base.I64_extend_i32_u(aD<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	if uint32(aE) <= uint32(q) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + aD
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 8
	t = 4
	dL = 0
	kF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kF + t
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK == dL {
		Z = dL
		goto e
	}
	aL = 8 - aK
	if uint32(aL) < uint32(t) {
		goto ab
	}
	aM = t
ac:
	if uint32(aM) < 4 {
		goto ad
	}
	lQ = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	u = 4
	cD = lQ
ae:
	if uint32(u|1) < uint32(aM) {
		goto af
	}
	cE = cD
	aN = u
ag:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aN) < uint32(aM) {
		goto ah
	}
	f6 = cE
ai:
	cF = lS | f6<<(uint(base.I64_extend_i32_u(aK<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF
	if uint32(aL) <= uint32(t) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + aK
ak:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kG)
	w = 1
	dP = 0
	kH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kH + w
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == dP {
		aa = dP
		goto f
	}
	aS = 8 - aR
	if uint32(aS) < uint32(w) {
		goto al
	}
	aT = w
am:
	if uint32(aT) < 4 {
		goto an
	}
	l7 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	x = 4
	cJ = l7
ao:
	if uint32(x|1) < uint32(aT) {
		goto ap
	}
	cK = cJ
	aU = x
aq:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aU) < uint32(aT) {
		goto ar
	}
	gy = cK
as:
	cL = l9 | gy<<(uint(base.I64_extend_i32_u(aR<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	if uint32(aS) <= uint32(w) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + aR
au:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kI)
	z = 1
	dT = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kJ + z
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == dT {
		ab = dT
		goto g
	}
	aZ = 8 - aY
	if uint32(aZ) < uint32(z) {
		goto av
	}
	a0 = z
aw:
	if uint32(a0) < 4 {
		goto ax
	}
	ml = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	A = 4
	cP = ml
ay:
	if uint32(A|1) < uint32(a0) {
		goto az
	}
	cQ = cP
	a1 = A
aA:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(a1) < uint32(a0) {
		goto aB
	}
	gZ = cQ
aC:
	cR = mn | gZ<<(uint(base.I64_extend_i32_u(aY<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	if uint32(aZ) <= uint32(z) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + aY
aE:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kK)
	C = 1
	dX = 0
	kL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kL + C
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 == dX {
		ac = dX
		goto h
	}
	a6 = 8 - a5
	if uint32(a6) < uint32(C) {
		goto aF
	}
	a7 = C
aG:
	if uint32(a7) < 4 {
		goto aH
	}
	mz = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	D = 4
	cV = mz
aI:
	if uint32(D|1) < uint32(a7) {
		goto aJ
	}
	cW = cV
	a8 = D
aK:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(a8) < uint32(a7) {
		goto aL
	}
	hq = cW
aM:
	cX = mB | hq<<(uint(base.I64_extend_i32_u(a5<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cX
	if uint32(a6) <= uint32(C) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + a5
aO:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kM)
	F = 1
	d1 = 0
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kN + F
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc == d1 {
		ad = d1
		goto i
	}
	bd = 8 - bc
	if uint32(bd) < uint32(F) {
		goto aP
	}
	be = F
aQ:
	if uint32(be) < 4 {
		goto aR
	}
	mN = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	G = 4
	c1 = mN
aS:
	if uint32(G|1) < uint32(be) {
		goto aT
	}
	c2 = c1
	bf = G
aU:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(bf) < uint32(be) {
		goto aV
	}
	hR = c2
aW:
	c3 = mP | hR<<(uint(base.I64_extend_i32_u(bc<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	if uint32(bd) <= uint32(F) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + bc
aY:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kO)
	I = 1
	d5 = 0
	kP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kP + I
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bj == d5 {
		ae = d5
		goto j
	}
	bk = 8 - bj
	if uint32(bk) < uint32(I) {
		goto aZ
	}
	bl = I
a0:
	if uint32(bl) < 4 {
		goto a1
	}
	m1 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	J = 4
	c7 = m1
a2:
	if uint32(J|1) < uint32(bl) {
		goto a3
	}
	c8 = c7
	bm = J
a4:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(bm) < uint32(bl) {
		goto a5
	}
	ij = c8
a6:
	c9 = m3 | ij<<(uint(base.I64_extend_i32_u(bj<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	if uint32(bk) <= uint32(I) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + bj
a8:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kQ)
	L = 1
	d9 = 0
	kR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kR + L
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq == d9 {
		af = d9
		goto k
	}
	br = 8 - bq
	if uint32(br) < uint32(L) {
		goto a9
	}
	bs = L
ba:
	if uint32(bs) < 4 {
		goto bb
	}
	nf = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	N = 4
	dd = nf
bc:
	if uint32(N|1) < uint32(bs) {
		goto bd
	}
	de = dd
	bt = N
be:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(bt) < uint32(bs) {
		goto bf
	}
	iK = de
bg:
	df = nh | iK<<(uint(base.I64_extend_i32_u(bq<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	if uint32(br) <= uint32(L) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + bq
bi:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kS)
	P = 1
	ed = 0
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kT + P
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bx == ed {
		ag = ed
		goto l
	}
	by = 8 - bx
	if uint32(by) < uint32(P) {
		goto bj
	}
	bz = P
bk:
	if uint32(bz) < 4 {
		goto bl
	}
	nt = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	Q = 4
	dj = nt
bm:
	if uint32(Q|1) < uint32(bz) {
		goto bn
	}
	dk = dj
	bA = Q
bo:
	nv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(bA) < uint32(bz) {
		goto bp
	}
	jb = dk
bq:
	dl = nv | jb<<(uint(base.I64_extend_i32_u(bx<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
	if uint32(by) <= uint32(P) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + bx
bs:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(kU)
	S = 1
	eh = 0
	kV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kV + S
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bE == eh {
		ah = eh
		goto m
	}
	bF = 8 - bE
	if uint32(bF) < uint32(S) {
		goto bt
	}
	bG = S
bu:
	if uint32(bG) < 4 {
		goto bv
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	T = 4
	dp = nH
bw:
	if uint32(T|1) < uint32(bG) {
		goto bx
	}
	dq = dp
	bH = T
by:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(bH) < uint32(bG) {
		goto bz
	}
	jC = dq
bA:
	dr = nJ | jC<<(uint(base.I64_extend_i32_u(bE<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	if uint32(bF) <= uint32(S) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + bE
bC:
	nV = *(*int64)(unsafe.Add(a, uint32(e)+8))
	j3 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	nW = int64(*(*uint32)(unsafe.Add(a, uint32(e)+64)))
	nX = *(*int64)(unsafe.Add(a, uint32(e)+56))
	nY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	nZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	m.G0 = e + 80
	j4 = nX | nW<<56
	j5 = nY ^ j4
	bL = 16
	j6 = j5 + nZ
	j7 = base.I64_rotl(j5, bL) ^ j6
	bM = 21
	j8 = j3 + nV
	f = 32
	j9 = j7 + base.I64_rotl(j8, f)
	ka = base.I64_rotl(j7, bM) ^ j9
	bN = 13
	kb = base.I64_rotl(j3, bN) ^ j8
	kc = j6 + kb
	kd = ka + (base.I64_rotl(kc, f) ^ 255)
	ke = base.I64_rotl(ka, bL) ^ kd
	bO = 17
	kf = kc ^ base.I64_rotl(kb, bO)
	kg = kf + (j9 ^ j4)
	kh = ke + base.I64_rotl(kg, f)
	ki = base.I64_rotl(ke, bM) ^ kh
	kj = kg ^ base.I64_rotl(kf, bN)
	kk = kj + kd
	kl = ki + base.I64_rotl(kk, f)
	km = base.I64_rotl(ki, bL) ^ kl
	kn = kk ^ base.I64_rotl(kj, bO)
	ko = kn + kh
	kp = km + base.I64_rotl(ko, f)
	kq = base.I64_rotl(km, bM) ^ kp
	kr = base.I64_rotl(kn, bN) ^ ko
	ks = kr + kl
	kt = kq + base.I64_rotl(ks, f)
	ku = base.I64_rotl(kr, bO) ^ ks
	kv = base.I64_rotl(ku, bN) ^ (ku + kp)
	kw = kv + kt
	m.StepsLeft = d
	return base.I64_rotl(base.I64_rotl(kq, bL)^kt, bM) ^ base.I64_rotl(kv, bO) ^ base.I64_rotl(kw, f) ^ kw
a:
	dw = g - V
	am = dw & 7
	dx = dw & -8
	if uint32(V) < uint32(dx) {
		goto bD
	}
	an = V
bE:
	dy = 4
	if uint32(am) < uint32(dy) {
		goto bF
	}
	k7 = int64(*(*uint32)(unsafe.Add(a, uint32(c+an))))
	i = dy
	cj = k7
bG:
	if uint32(i|1) < uint32(am) {
		goto bH
	}
	ao = i
	ck = cj
bI:
	if uint32(ao) < uint32(am) {
		goto bJ
	}
	eM = ck
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto w
n:
	ak = aj
	goto o
p:
	h = 0
	cf = 0
	goto q
r:
	kX = int64(*(*uint16)(unsafe.Add(a, uint32(c+h))))
	cg = kX<<(uint(base.I64_extend_i32_u(h<<3))%64) | cf
	al = h | 2
	goto s
t:
	kZ = int64(*(*uint8)(unsafe.Add(a, uint32(c+al))))
	em = kZ<<(uint(base.I64_extend_i32_u(al<<3))%64) | cg
	goto u
v:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	en = k0 ^ ch
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eo = en + k1
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k2 = *(*int64)(unsafe.Add(a, uint32(b)))
	eq = ep + k2
	er = base.I64_rotl(ep, int64(13)) ^ eq
	es = eo + er
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es ^ base.I64_rotl(er, int64(17))
	et = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(es, et)
	eu = eo ^ base.I64_rotl(en, int64(16))
	ev = eu + base.I64_rotl(eq, et)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(eu, int64(21)) ^ ev
	*(*int64)(unsafe.Add(a, uint32(b))) = ch ^ ev
	V = aj
	goto a
bD:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	k6 = *(*int64)(unsafe.Add(a, uint32(b)))
	ci = k4
	ew = k3
	ex = k6
	ey = k5
	bP = V
bL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ez = *(*int64)(unsafe.Add(a, uint32(c+bP)))
	eA = ez ^ ey
	eB = ew + eA
	eC = ci + ex
	eD = eC ^ base.I64_rotl(ci, int64(13))
	eE = eB + eD
	eF = eE ^ base.I64_rotl(eD, int64(17))
	eG = eB ^ base.I64_rotl(eA, int64(16))
	eH = 32
	eI = eG + base.I64_rotl(eC, eH)
	eJ = base.I64_rotl(eG, int64(21)) ^ eI
	eK = base.I64_rotl(eE, eH)
	eL = eI ^ ez
	bQ = bP + 8
	if uint32(bQ) < uint32(dx) {
		ci = eF
		ew = eK
		ex = eL
		ey = eJ
		bP = bQ
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(b))) = eL
	an = bQ
	goto bE
bF:
	i = 0
	cj = 0
	goto bG
bH:
	k8 = int64(*(*uint16)(unsafe.Add(a, uint32(c+an+i))))
	ao = i | 2
	ck = k8<<(uint(base.I64_extend_i32_u(i<<3))%64) | cj
	goto bI
bJ:
	k9 = int64(*(*uint8)(unsafe.Add(a, uint32(c+(ao+an)))))
	eM = k9<<(uint(base.I64_extend_i32_u(ao<<3))%64) | ck
	goto bK
b:
	dA = j - W
	at = dA & 7
	dB = dA & -8
	if uint32(W) < uint32(dB) {
		goto bM
	}
	au = W
bN:
	dC = 4
	if uint32(at) < uint32(dC) {
		goto bO
	}
	ll = int64(*(*uint32)(unsafe.Add(a, uint32(c+au))))
	l = dC
	cp = ll
bP:
	if uint32(l|1) < uint32(at) {
		goto bQ
	}
	av = l
	cq = cp
bR:
	if uint32(av) < uint32(at) {
		goto bS
	}
	fd = cq
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto G
x:
	ar = aq
	goto y
z:
	k = 0
	cl = 0
	goto A
B:
	lb = int64(*(*uint16)(unsafe.Add(a, uint32(c+k))))
	cm = lb<<(uint(base.I64_extend_i32_u(k<<3))%64) | cl
	as = k | 2
	goto C
D:
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	eN = ld<<(uint(base.I64_extend_i32_u(as<<3))%64) | cm
	goto E
F:
	le = *(*int64)(unsafe.Add(a, uint32(b)+24))
	eO = le ^ cn
	lf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eP = eO + lf
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lg = *(*int64)(unsafe.Add(a, uint32(b)))
	eR = eQ + lg
	eS = base.I64_rotl(eQ, int64(13)) ^ eR
	eT = eP + eS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT ^ base.I64_rotl(eS, int64(17))
	eU = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(eT, eU)
	eV = eP ^ base.I64_rotl(eO, int64(16))
	eW = eV + base.I64_rotl(eR, eU)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(eV, int64(21)) ^ eW
	*(*int64)(unsafe.Add(a, uint32(b))) = cn ^ eW
	W = aq
	goto b
bM:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	li = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	lk = *(*int64)(unsafe.Add(a, uint32(b)))
	co = li
	eX = lh
	eY = lk
	eZ = lj
	bR = W
bU:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(c+bR)))
	e1 = e0 ^ eZ
	e2 = eX + e1
	e3 = co + eY
	e4 = e3 ^ base.I64_rotl(co, int64(13))
	e5 = e2 + e4
	e6 = e5 ^ base.I64_rotl(e4, int64(17))
	e7 = e2 ^ base.I64_rotl(e1, int64(16))
	e8 = 32
	e9 = e7 + base.I64_rotl(e3, e8)
	fa = base.I64_rotl(e7, int64(21)) ^ e9
	fb = base.I64_rotl(e5, e8)
	fc = e9 ^ e0
	bS = bR + 8
	if uint32(bS) < uint32(dB) {
		co = e6
		eX = fb
		eY = fc
		eZ = fa
		bR = bS
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fb
	*(*int64)(unsafe.Add(a, uint32(b))) = fc
	au = bS
	goto bN
bO:
	l = 0
	cp = 0
	goto bP
bQ:
	lm = int64(*(*uint16)(unsafe.Add(a, uint32(c+au+l))))
	av = l | 2
	cq = lm<<(uint(base.I64_extend_i32_u(l<<3))%64) | cp
	goto bR
bS:
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(c+(av+au)))))
	fd = ln<<(uint(base.I64_extend_i32_u(av<<3))%64) | cq
	goto bT
c:
	dE = n - X
	aA = dE & 7
	dF = dE & -8
	if uint32(X) < uint32(dF) {
		goto bV
	}
	aB = X
bW:
	dG = 4
	if uint32(aA) < uint32(dG) {
		goto bX
	}
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(c+aB))))
	p = dG
	cv = lz
bY:
	if uint32(p|1) < uint32(aA) {
		goto bZ
	}
	aC = p
	cw = cv
b0:
	if uint32(aC) < uint32(aA) {
		goto b1
	}
	fE = cw
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto Q
H:
	ay = ax
	goto I
J:
	o = 0
	cr = 0
	goto K
L:
	lp = int64(*(*uint16)(unsafe.Add(a, uint32(c+o))))
	cs = lp<<(uint(base.I64_extend_i32_u(o<<3))%64) | cr
	az = o | 2
	goto M
N:
	lr = int64(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	fe = lr<<(uint(base.I64_extend_i32_u(az<<3))%64) | cs
	goto O
P:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ff = ls ^ ct
	lt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fg = ff + lt
	fh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lu = *(*int64)(unsafe.Add(a, uint32(b)))
	fi = fh + lu
	fj = base.I64_rotl(fh, int64(13)) ^ fi
	fk = fg + fj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk ^ base.I64_rotl(fj, int64(17))
	fl = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(fk, fl)
	fm = fg ^ base.I64_rotl(ff, int64(16))
	fn = fm + base.I64_rotl(fi, fl)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(fm, int64(21)) ^ fn
	*(*int64)(unsafe.Add(a, uint32(b))) = ct ^ fn
	X = ax
	goto c
bV:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ly = *(*int64)(unsafe.Add(a, uint32(b)))
	cu = lw
	fo = lv
	fp = ly
	fq = lx
	bT = X
b3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fr = *(*int64)(unsafe.Add(a, uint32(c+bT)))
	fs = fr ^ fq
	ft = fo + fs
	fu = cu + fp
	fv = fu ^ base.I64_rotl(cu, int64(13))
	fw = ft + fv
	fx = fw ^ base.I64_rotl(fv, int64(17))
	fy = ft ^ base.I64_rotl(fs, int64(16))
	fz = 32
	fA = fy + base.I64_rotl(fu, fz)
	fB = base.I64_rotl(fy, int64(21)) ^ fA
	fC = base.I64_rotl(fw, fz)
	fD = fA ^ fr
	bU = bT + 8
	if uint32(bU) < uint32(dF) {
		cu = fx
		fo = fC
		fp = fD
		fq = fB
		bT = bU
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fC
	*(*int64)(unsafe.Add(a, uint32(b))) = fD
	aB = bU
	goto bW
bX:
	p = 0
	cv = 0
	goto bY
bZ:
	lA = int64(*(*uint16)(unsafe.Add(a, uint32(c+aB+p))))
	aC = p | 2
	cw = lA<<(uint(base.I64_extend_i32_u(p<<3))%64) | cv
	goto b0
b1:
	lB = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aC+aB)))))
	fE = lB<<(uint(base.I64_extend_i32_u(aC<<3))%64) | cw
	goto b2
d:
	dI = q - Y
	aH = dI & 7
	dJ = dI & -8
	if uint32(Y) < uint32(dJ) {
		goto b4
	}
	aI = Y
b5:
	dK = 4
	if uint32(aH) < uint32(dK) {
		goto b6
	}
	lN = int64(*(*uint32)(unsafe.Add(a, uint32(c+aI))))
	s = dK
	cB = lN
b7:
	if uint32(s|1) < uint32(aH) {
		goto b8
	}
	aJ = s
	cC = cB
b9:
	if uint32(aJ) < uint32(aH) {
		goto ca
	}
	f5 = cC
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto aa
R:
	aF = aE
	goto S
T:
	r = 0
	cx = 0
	goto U
V:
	lD = int64(*(*uint16)(unsafe.Add(a, uint32(c+r))))
	cy = lD<<(uint(base.I64_extend_i32_u(r<<3))%64) | cx
	aG = r | 2
	goto W
X:
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(c+aG))))
	fF = lF<<(uint(base.I64_extend_i32_u(aG<<3))%64) | cy
	goto Y
Z:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = lG ^ cz
	lH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fH = fG + lH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lI = *(*int64)(unsafe.Add(a, uint32(b)))
	fJ = fI + lI
	fK = base.I64_rotl(fI, int64(13)) ^ fJ
	fL = fH + fK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fL ^ base.I64_rotl(fK, int64(17))
	fM = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(fL, fM)
	fN = fH ^ base.I64_rotl(fG, int64(16))
	fO = fN + base.I64_rotl(fJ, fM)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(fN, int64(21)) ^ fO
	*(*int64)(unsafe.Add(a, uint32(b))) = cz ^ fO
	Y = aE
	goto d
b4:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	lM = *(*int64)(unsafe.Add(a, uint32(b)))
	cA = lK
	fP = lJ
	fQ = lM
	fR = lL
	bV = Y
cc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fS = *(*int64)(unsafe.Add(a, uint32(c+bV)))
	fT = fS ^ fR
	fU = fP + fT
	fV = cA + fQ
	fW = fV ^ base.I64_rotl(cA, int64(13))
	fX = fU + fW
	fY = fX ^ base.I64_rotl(fW, int64(17))
	fZ = fU ^ base.I64_rotl(fT, int64(16))
	f0 = 32
	f1 = fZ + base.I64_rotl(fV, f0)
	f2 = base.I64_rotl(fZ, int64(21)) ^ f1
	f3 = base.I64_rotl(fX, f0)
	f4 = f1 ^ fS
	bW = bV + 8
	if uint32(bW) < uint32(dJ) {
		cA = fY
		fP = f3
		fQ = f4
		fR = f2
		bV = bW
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f3
	*(*int64)(unsafe.Add(a, uint32(b))) = f4
	aI = bW
	goto b5
b6:
	s = 0
	cB = 0
	goto b7
b8:
	lO = int64(*(*uint16)(unsafe.Add(a, uint32(c+aI+s))))
	aJ = s | 2
	cC = lO<<(uint(base.I64_extend_i32_u(s<<3))%64) | cB
	goto b9
ca:
	lP = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aJ+aI)))))
	f5 = lP<<(uint(base.I64_extend_i32_u(aJ<<3))%64) | cC
	goto cb
e:
	dM = t - Z
	aO = dM & 7
	dN = dM & -8
	if uint32(Z) < uint32(dN) {
		goto cd
	}
	aP = Z
ce:
	dO = 4
	if uint32(aO) < uint32(dO) {
		goto cf
	}
	l4 = int64(*(*uint32)(unsafe.Add(a, uint32(c+aP))))
	v = dO
	cH = l4
cg:
	if uint32(v|1) < uint32(aO) {
		goto ch
	}
	aQ = v
	cI = cH
ci:
	if uint32(aQ) < uint32(aO) {
		goto cj
	}
	gx = cI
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto ak
ab:
	aM = aL
	goto ac
ad:
	u = 0
	cD = 0
	goto ae
af:
	lR = int64(*(*uint16)(unsafe.Add(a, uint32(c+u))))
	cE = lR<<(uint(base.I64_extend_i32_u(u<<3))%64) | cD
	aN = u | 2
	goto ag
ah:
	lT = int64(*(*uint8)(unsafe.Add(a, uint32(c+aN))))
	f6 = lT<<(uint(base.I64_extend_i32_u(aN<<3))%64) | cE
	goto ai
aj:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	f7 = lU ^ cF
	lV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	f8 = f7 + lV
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lW = *(*int64)(unsafe.Add(a, uint32(b)))
	ga = f9 + lW
	gb = base.I64_rotl(f9, int64(13)) ^ ga
	gc = f8 + gb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gc ^ base.I64_rotl(gb, int64(17))
	gd = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(gc, gd)
	ge = f8 ^ base.I64_rotl(f7, int64(16))
	gf = ge + base.I64_rotl(ga, gd)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ge, int64(21)) ^ gf
	*(*int64)(unsafe.Add(a, uint32(b))) = cF ^ gf
	Z = aL
	goto e
cd:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	l3 = *(*int64)(unsafe.Add(a, uint32(b)))
	cG = lY
	gg = lX
	gh = l3
	gi = lZ
	bX = Z
cl:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gj = *(*int64)(unsafe.Add(a, uint32(c+bX)))
	gk = gj ^ gi
	gl = gg + gk
	gm = cG + gh
	gn = gm ^ base.I64_rotl(cG, int64(13))
	gp = gl + gn
	gq = gp ^ base.I64_rotl(gn, int64(17))
	gr = gl ^ base.I64_rotl(gk, int64(16))
	gs = 32
	gt = gr + base.I64_rotl(gm, gs)
	gu = base.I64_rotl(gr, int64(21)) ^ gt
	gv = base.I64_rotl(gp, gs)
	gw = gt ^ gj
	bY = bX + 8
	if uint32(bY) < uint32(dN) {
		cG = gq
		gg = gv
		gh = gw
		gi = gu
		bX = bY
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gv
	*(*int64)(unsafe.Add(a, uint32(b))) = gw
	aP = bY
	goto ce
cf:
	v = 0
	cH = 0
	goto cg
ch:
	l5 = int64(*(*uint16)(unsafe.Add(a, uint32(c+aP+v))))
	aQ = v | 2
	cI = l5<<(uint(base.I64_extend_i32_u(v<<3))%64) | cH
	goto ci
cj:
	l6 = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aQ+aP)))))
	gx = l6<<(uint(base.I64_extend_i32_u(aQ<<3))%64) | cI
	goto ck
f:
	dQ = w - aa
	aV = dQ & 7
	dR = dQ & -8
	if uint32(aa) < uint32(dR) {
		goto cm
	}
	aW = aa
cn:
	dS = 4
	if uint32(aV) < uint32(dS) {
		goto co
	}
	mi = int64(*(*uint32)(unsafe.Add(a, uint32(c+aW))))
	y = dS
	cN = mi
cp:
	if uint32(y|1) < uint32(aV) {
		goto cq
	}
	aX = y
	cO = cN
cr:
	if uint32(aX) < uint32(aV) {
		goto cs
	}
	gY = cO
ct:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto au
al:
	aT = aS
	goto am
an:
	x = 0
	cJ = 0
	goto ao
ap:
	l8 = int64(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	cK = l8<<(uint(base.I64_extend_i32_u(x<<3))%64) | cJ
	aU = x | 2
	goto aq
ar:
	ma = int64(*(*uint8)(unsafe.Add(a, uint32(c+aU))))
	gy = ma<<(uint(base.I64_extend_i32_u(aU<<3))%64) | cK
	goto as
at:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gz = mb ^ cL
	mc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gA = gz + mc
	gB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	md = *(*int64)(unsafe.Add(a, uint32(b)))
	gC = gB + md
	gD = base.I64_rotl(gB, int64(13)) ^ gC
	gE = gA + gD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gE ^ base.I64_rotl(gD, int64(17))
	gF = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(gE, gF)
	gG = gA ^ base.I64_rotl(gz, int64(16))
	gH = gG + base.I64_rotl(gC, gF)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(gG, int64(21)) ^ gH
	*(*int64)(unsafe.Add(a, uint32(b))) = cL ^ gH
	aa = aS
	goto f
cm:
	me = *(*int64)(unsafe.Add(a, uint32(b)+8))
	mf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	mh = *(*int64)(unsafe.Add(a, uint32(b)))
	cM = mf
	gI = me
	gJ = mh
	gK = mg
	bZ = aa
cu:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gL = *(*int64)(unsafe.Add(a, uint32(c+bZ)))
	gM = gL ^ gK
	gN = gI + gM
	gO = cM + gJ
	gP = gO ^ base.I64_rotl(cM, int64(13))
	gQ = gN + gP
	gR = gQ ^ base.I64_rotl(gP, int64(17))
	gS = gN ^ base.I64_rotl(gM, int64(16))
	gT = 32
	gU = gS + base.I64_rotl(gO, gT)
	gV = base.I64_rotl(gS, int64(21)) ^ gU
	gW = base.I64_rotl(gQ, gT)
	gX = gU ^ gL
	b0 = bZ + 8
	if uint32(b0) < uint32(dR) {
		cM = gR
		gI = gW
		gJ = gX
		gK = gV
		bZ = b0
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gW
	*(*int64)(unsafe.Add(a, uint32(b))) = gX
	aW = b0
	goto cn
co:
	y = 0
	cN = 0
	goto cp
cq:
	mj = int64(*(*uint16)(unsafe.Add(a, uint32(c+aW+y))))
	aX = y | 2
	cO = mj<<(uint(base.I64_extend_i32_u(y<<3))%64) | cN
	goto cr
cs:
	mk = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aX+aW)))))
	gY = mk<<(uint(base.I64_extend_i32_u(aX<<3))%64) | cO
	goto ct
g:
	dU = z - ab
	a2 = dU & 7
	dV = dU & -8
	if uint32(ab) < uint32(dV) {
		goto cv
	}
	a3 = ab
cw:
	dW = 4
	if uint32(a2) < uint32(dW) {
		goto cx
	}
	mw = int64(*(*uint32)(unsafe.Add(a, uint32(c+a3))))
	B = dW
	cT = mw
cy:
	if uint32(B|1) < uint32(a2) {
		goto cz
	}
	a4 = B
	cU = cT
cA:
	if uint32(a4) < uint32(a2) {
		goto cB
	}
	hp = cU
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto aE
av:
	a0 = aZ
	goto aw
ax:
	A = 0
	cP = 0
	goto ay
az:
	mm = int64(*(*uint16)(unsafe.Add(a, uint32(c+A))))
	cQ = mm<<(uint(base.I64_extend_i32_u(A<<3))%64) | cP
	a1 = A | 2
	goto aA
aB:
	mo = int64(*(*uint8)(unsafe.Add(a, uint32(c+a1))))
	gZ = mo<<(uint(base.I64_extend_i32_u(a1<<3))%64) | cQ
	goto aC
aD:
	mp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g0 = mp ^ cR
	mq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g1 = g0 + mq
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mr = *(*int64)(unsafe.Add(a, uint32(b)))
	g3 = g2 + mr
	g4 = base.I64_rotl(g2, int64(13)) ^ g3
	g5 = g1 + g4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g5 ^ base.I64_rotl(g4, int64(17))
	g6 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(g5, g6)
	g7 = g1 ^ base.I64_rotl(g0, int64(16))
	g8 = g7 + base.I64_rotl(g3, g6)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(g7, int64(21)) ^ g8
	*(*int64)(unsafe.Add(a, uint32(b))) = cR ^ g8
	ab = aZ
	goto g
cv:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+8))
	mt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	mv = *(*int64)(unsafe.Add(a, uint32(b)))
	cS = mt
	g9 = ms
	ha = mv
	hb = mu
	b1 = ab
cD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hc = *(*int64)(unsafe.Add(a, uint32(c+b1)))
	hd = hc ^ hb
	he = g9 + hd
	hf = cS + ha
	hg = hf ^ base.I64_rotl(cS, int64(13))
	hh = he + hg
	hi = hh ^ base.I64_rotl(hg, int64(17))
	hj = he ^ base.I64_rotl(hd, int64(16))
	hk = 32
	hl = hj + base.I64_rotl(hf, hk)
	hm = base.I64_rotl(hj, int64(21)) ^ hl
	hn = base.I64_rotl(hh, hk)
	ho = hl ^ hc
	b2 = b1 + 8
	if uint32(b2) < uint32(dV) {
		cS = hi
		g9 = hn
		ha = ho
		hb = hm
		b1 = b2
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hn
	*(*int64)(unsafe.Add(a, uint32(b))) = ho
	a3 = b2
	goto cw
cx:
	B = 0
	cT = 0
	goto cy
cz:
	mx = int64(*(*uint16)(unsafe.Add(a, uint32(c+a3+B))))
	a4 = B | 2
	cU = mx<<(uint(base.I64_extend_i32_u(B<<3))%64) | cT
	goto cA
cB:
	my = int64(*(*uint8)(unsafe.Add(a, uint32(c+(a4+a3)))))
	hp = my<<(uint(base.I64_extend_i32_u(a4<<3))%64) | cU
	goto cC
h:
	dY = C - ac
	a9 = dY & 7
	dZ = dY & -8
	if uint32(ac) < uint32(dZ) {
		goto cE
	}
	ba = ac
cF:
	d0 = 4
	if uint32(a9) < uint32(d0) {
		goto cG
	}
	mK = int64(*(*uint32)(unsafe.Add(a, uint32(c+ba))))
	E = d0
	cZ = mK
cH:
	if uint32(E|1) < uint32(a9) {
		goto cI
	}
	bb = E
	c0 = cZ
cJ:
	if uint32(bb) < uint32(a9) {
		goto cK
	}
	hQ = c0
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	goto aO
aF:
	a7 = a6
	goto aG
aH:
	D = 0
	cV = 0
	goto aI
aJ:
	mA = int64(*(*uint16)(unsafe.Add(a, uint32(c+D))))
	cW = mA<<(uint(base.I64_extend_i32_u(D<<3))%64) | cV
	a8 = D | 2
	goto aK
aL:
	mC = int64(*(*uint8)(unsafe.Add(a, uint32(c+a8))))
	hq = mC<<(uint(base.I64_extend_i32_u(a8<<3))%64) | cW
	goto aM
aN:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	hr = mD ^ cX
	mE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	hs = hr + mE
	ht = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mF = *(*int64)(unsafe.Add(a, uint32(b)))
	hu = ht + mF
	hv = base.I64_rotl(ht, int64(13)) ^ hu
	hw = hs + hv
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hw ^ base.I64_rotl(hv, int64(17))
	hx = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(hw, hx)
	hy = hs ^ base.I64_rotl(hr, int64(16))
	hz = hy + base.I64_rotl(hu, hx)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(hy, int64(21)) ^ hz
	*(*int64)(unsafe.Add(a, uint32(b))) = cX ^ hz
	ac = a6
	goto h
cE:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	mH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	mJ = *(*int64)(unsafe.Add(a, uint32(b)))
	cY = mH
	hA = mG
	hB = mJ
	hC = mI
	b3 = ac
cM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hD = *(*int64)(unsafe.Add(a, uint32(c+b3)))
	hE = hD ^ hC
	hF = hA + hE
	hG = cY + hB
	hH = hG ^ base.I64_rotl(cY, int64(13))
	hI = hF + hH
	hJ = hI ^ base.I64_rotl(hH, int64(17))
	hK = hF ^ base.I64_rotl(hE, int64(16))
	hL = 32
	hM = hK + base.I64_rotl(hG, hL)
	hN = base.I64_rotl(hK, int64(21)) ^ hM
	hO = base.I64_rotl(hI, hL)
	hP = hM ^ hD
	b4 = b3 + 8
	if uint32(b4) < uint32(dZ) {
		cY = hJ
		hA = hO
		hB = hP
		hC = hN
		b3 = b4
		goto cM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hO
	*(*int64)(unsafe.Add(a, uint32(b))) = hP
	ba = b4
	goto cF
cG:
	E = 0
	cZ = 0
	goto cH
cI:
	mL = int64(*(*uint16)(unsafe.Add(a, uint32(c+ba+E))))
	bb = E | 2
	c0 = mL<<(uint(base.I64_extend_i32_u(E<<3))%64) | cZ
	goto cJ
cK:
	mM = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bb+ba)))))
	hQ = mM<<(uint(base.I64_extend_i32_u(bb<<3))%64) | c0
	goto cL
i:
	d2 = F - ad
	bg = d2 & 7
	d3 = d2 & -8
	if uint32(ad) < uint32(d3) {
		goto cN
	}
	bh = ad
cO:
	d4 = 4
	if uint32(bg) < uint32(d4) {
		goto cP
	}
	mY = int64(*(*uint32)(unsafe.Add(a, uint32(c+bh))))
	H = d4
	c5 = mY
cQ:
	if uint32(H|1) < uint32(bg) {
		goto cR
	}
	bi = H
	c6 = c5
cS:
	if uint32(bi) < uint32(bg) {
		goto cT
	}
	ii = c6
cU:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	goto aY
aP:
	be = bd
	goto aQ
aR:
	G = 0
	c1 = 0
	goto aS
aT:
	mO = int64(*(*uint16)(unsafe.Add(a, uint32(c+G))))
	c2 = mO<<(uint(base.I64_extend_i32_u(G<<3))%64) | c1
	bf = G | 2
	goto aU
aV:
	mQ = int64(*(*uint8)(unsafe.Add(a, uint32(c+bf))))
	hR = mQ<<(uint(base.I64_extend_i32_u(bf<<3))%64) | c2
	goto aW
aX:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	hS = mR ^ c3
	mS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	hT = hS + mS
	hU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mT = *(*int64)(unsafe.Add(a, uint32(b)))
	hV = hU + mT
	hW = base.I64_rotl(hU, int64(13)) ^ hV
	hX = hT + hW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hX ^ base.I64_rotl(hW, int64(17))
	hY = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(hX, hY)
	hZ = hT ^ base.I64_rotl(hS, int64(16))
	h0 = hZ + base.I64_rotl(hV, hY)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(hZ, int64(21)) ^ h0
	*(*int64)(unsafe.Add(a, uint32(b))) = c3 ^ h0
	ad = bd
	goto i
cN:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	mV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	mX = *(*int64)(unsafe.Add(a, uint32(b)))
	c4 = mV
	h1 = mU
	h2 = mX
	h3 = mW
	b5 = ad
cV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(c+b5)))
	h5 = h4 ^ h3
	h6 = h1 + h5
	h7 = c4 + h2
	h8 = h7 ^ base.I64_rotl(c4, int64(13))
	h9 = h6 + h8
	ia = h9 ^ base.I64_rotl(h8, int64(17))
	ib = h6 ^ base.I64_rotl(h5, int64(16))
	ic = 32
	id = ib + base.I64_rotl(h7, ic)
	ie = base.I64_rotl(ib, int64(21)) ^ id
	ig = base.I64_rotl(h9, ic)
	ih = id ^ h4
	b6 = b5 + 8
	if uint32(b6) < uint32(d3) {
		c4 = ia
		h1 = ig
		h2 = ih
		h3 = ie
		b5 = b6
		goto cV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ig
	*(*int64)(unsafe.Add(a, uint32(b))) = ih
	bh = b6
	goto cO
cP:
	H = 0
	c5 = 0
	goto cQ
cR:
	mZ = int64(*(*uint16)(unsafe.Add(a, uint32(c+bh+H))))
	bi = H | 2
	c6 = mZ<<(uint(base.I64_extend_i32_u(H<<3))%64) | c5
	goto cS
cT:
	m0 = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bi+bh)))))
	ii = m0<<(uint(base.I64_extend_i32_u(bi<<3))%64) | c6
	goto cU
j:
	d6 = I - ae
	bn = d6 & 7
	d7 = d6 & -8
	if uint32(ae) < uint32(d7) {
		goto cW
	}
	bo = ae
cX:
	d8 = 4
	if uint32(bn) < uint32(d8) {
		goto cY
	}
	nc = int64(*(*uint32)(unsafe.Add(a, uint32(c+bo))))
	K = d8
	db = nc
cZ:
	if uint32(K|1) < uint32(bn) {
		goto c0
	}
	bp = K
	dc = db
c1:
	if uint32(bp) < uint32(bn) {
		goto c2
	}
	iJ = dc
c3:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	goto a8
aZ:
	bl = bk
	goto a0
a1:
	J = 0
	c7 = 0
	goto a2
a3:
	m2 = int64(*(*uint16)(unsafe.Add(a, uint32(c+J))))
	c8 = m2<<(uint(base.I64_extend_i32_u(J<<3))%64) | c7
	bm = J | 2
	goto a4
a5:
	m4 = int64(*(*uint8)(unsafe.Add(a, uint32(c+bm))))
	ij = m4<<(uint(base.I64_extend_i32_u(bm<<3))%64) | c8
	goto a6
a7:
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ik = m5 ^ c9
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	il = ik + m6
	im = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m7 = *(*int64)(unsafe.Add(a, uint32(b)))
	in = im + m7
	io = base.I64_rotl(im, int64(13)) ^ in
	ip = il + io
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ip ^ base.I64_rotl(io, int64(17))
	iq = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ip, iq)
	ir = il ^ base.I64_rotl(ik, int64(16))
	is = ir + base.I64_rotl(in, iq)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ir, int64(21)) ^ is
	*(*int64)(unsafe.Add(a, uint32(b))) = c9 ^ is
	ae = bk
	goto j
cW:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	na = *(*int64)(unsafe.Add(a, uint32(b)+24))
	nb = *(*int64)(unsafe.Add(a, uint32(b)))
	da = m9
	it = m8
	iu = nb
	iv = na
	b7 = ae
c4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	iw = *(*int64)(unsafe.Add(a, uint32(c+b7)))
	ix = iw ^ iv
	iy = it + ix
	iz = da + iu
	iA = iz ^ base.I64_rotl(da, int64(13))
	iB = iy + iA
	iC = iB ^ base.I64_rotl(iA, int64(17))
	iD = iy ^ base.I64_rotl(ix, int64(16))
	iE = 32
	iF = iD + base.I64_rotl(iz, iE)
	iG = base.I64_rotl(iD, int64(21)) ^ iF
	iH = base.I64_rotl(iB, iE)
	iI = iF ^ iw
	b8 = b7 + 8
	if uint32(b8) < uint32(d7) {
		da = iC
		it = iH
		iu = iI
		iv = iG
		b7 = b8
		goto c4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iH
	*(*int64)(unsafe.Add(a, uint32(b))) = iI
	bo = b8
	goto cX
cY:
	K = 0
	db = 0
	goto cZ
c0:
	nd = int64(*(*uint16)(unsafe.Add(a, uint32(c+bo+K))))
	bp = K | 2
	dc = nd<<(uint(base.I64_extend_i32_u(K<<3))%64) | db
	goto c1
c2:
	ne = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bp+bo)))))
	iJ = ne<<(uint(base.I64_extend_i32_u(bp<<3))%64) | dc
	goto c3
k:
	ea = L - af
	bu = ea & 7
	eb = ea & -8
	if uint32(af) < uint32(eb) {
		goto c5
	}
	bv = af
c6:
	ec = 4
	if uint32(bu) < uint32(ec) {
		goto c7
	}
	nq = int64(*(*uint32)(unsafe.Add(a, uint32(c+bv))))
	O = ec
	dh = nq
c8:
	if uint32(O|1) < uint32(bu) {
		goto c9
	}
	bw = O
	di = dh
da:
	if uint32(bw) < uint32(bu) {
		goto db
	}
	ja = di
dc:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto bi
a9:
	bs = br
	goto ba
bb:
	N = 0
	dd = 0
	goto bc
bd:
	ng = int64(*(*uint16)(unsafe.Add(a, uint32(c+N))))
	de = ng<<(uint(base.I64_extend_i32_u(N<<3))%64) | dd
	bt = N | 2
	goto be
bf:
	ni = int64(*(*uint8)(unsafe.Add(a, uint32(c+bt))))
	iK = ni<<(uint(base.I64_extend_i32_u(bt<<3))%64) | de
	goto bg
bh:
	nj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	iL = nj ^ df
	nk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	iM = iL + nk
	iN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	nl = *(*int64)(unsafe.Add(a, uint32(b)))
	iO = iN + nl
	iP = base.I64_rotl(iN, int64(13)) ^ iO
	iQ = iM + iP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iQ ^ base.I64_rotl(iP, int64(17))
	iR = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(iQ, iR)
	iS = iM ^ base.I64_rotl(iL, int64(16))
	iT = iS + base.I64_rotl(iO, iR)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(iS, int64(21)) ^ iT
	*(*int64)(unsafe.Add(a, uint32(b))) = df ^ iT
	af = br
	goto k
c5:
	nm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	nn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	no = *(*int64)(unsafe.Add(a, uint32(b)+24))
	np = *(*int64)(unsafe.Add(a, uint32(b)))
	dg = nn
	iU = nm
	iV = np
	iW = no
	b9 = af
dd:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	iX = *(*int64)(unsafe.Add(a, uint32(c+b9)))
	iY = iX ^ iW
	iZ = iU + iY
	i0 = dg + iV
	i1 = i0 ^ base.I64_rotl(dg, int64(13))
	i2 = iZ + i1
	i3 = i2 ^ base.I64_rotl(i1, int64(17))
	i4 = iZ ^ base.I64_rotl(iY, int64(16))
	i5 = 32
	i6 = i4 + base.I64_rotl(i0, i5)
	i7 = base.I64_rotl(i4, int64(21)) ^ i6
	i8 = base.I64_rotl(i2, i5)
	i9 = i6 ^ iX
	ca = b9 + 8
	if uint32(ca) < uint32(eb) {
		dg = i3
		iU = i8
		iV = i9
		iW = i7
		b9 = ca
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i8
	*(*int64)(unsafe.Add(a, uint32(b))) = i9
	bv = ca
	goto c6
c7:
	O = 0
	dh = 0
	goto c8
c9:
	nr = int64(*(*uint16)(unsafe.Add(a, uint32(c+bv+O))))
	bw = O | 2
	di = nr<<(uint(base.I64_extend_i32_u(O<<3))%64) | dh
	goto da
db:
	ns = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bw+bv)))))
	ja = ns<<(uint(base.I64_extend_i32_u(bw<<3))%64) | di
	goto dc
l:
	ee = P - ag
	bB = ee & 7
	ef = ee & -8
	if uint32(ag) < uint32(ef) {
		goto de
	}
	bC = ag
df:
	eg = 4
	if uint32(bB) < uint32(eg) {
		goto dg
	}
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(c+bC))))
	R = eg
	dn = nE
dh:
	if uint32(R|1) < uint32(bB) {
		goto di
	}
	bD = R
	do = dn
dj:
	if uint32(bD) < uint32(bB) {
		goto dk
	}
	jB = do
dl:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	goto bs
bj:
	bz = by
	goto bk
bl:
	Q = 0
	dj = 0
	goto bm
bn:
	nu = int64(*(*uint16)(unsafe.Add(a, uint32(c+Q))))
	dk = nu<<(uint(base.I64_extend_i32_u(Q<<3))%64) | dj
	bA = Q | 2
	goto bo
bp:
	nw = int64(*(*uint8)(unsafe.Add(a, uint32(c+bA))))
	jb = nw<<(uint(base.I64_extend_i32_u(bA<<3))%64) | dk
	goto bq
br:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jc = nx ^ dl
	ny = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jd = jc + ny
	je = *(*int64)(unsafe.Add(a, uint32(b)+16))
	nz = *(*int64)(unsafe.Add(a, uint32(b)))
	jf = je + nz
	jg = base.I64_rotl(je, int64(13)) ^ jf
	jh = jd + jg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jh ^ base.I64_rotl(jg, int64(17))
	ji = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(jh, ji)
	jj = jd ^ base.I64_rotl(jc, int64(16))
	jk = jj + base.I64_rotl(jf, ji)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(jj, int64(21)) ^ jk
	*(*int64)(unsafe.Add(a, uint32(b))) = dl ^ jk
	ag = by
	goto l
de:
	nA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	nB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	nC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	nD = *(*int64)(unsafe.Add(a, uint32(b)))
	dm = nB
	jl = nA
	jm = nD
	jn = nC
	cb = ag
dm:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	jo = *(*int64)(unsafe.Add(a, uint32(c+cb)))
	jp = jo ^ jn
	jq = jl + jp
	jr = dm + jm
	js = jr ^ base.I64_rotl(dm, int64(13))
	jt = jq + js
	ju = jt ^ base.I64_rotl(js, int64(17))
	jv = jq ^ base.I64_rotl(jp, int64(16))
	jw = 32
	jx = jv + base.I64_rotl(jr, jw)
	jy = base.I64_rotl(jv, int64(21)) ^ jx
	jz = base.I64_rotl(jt, jw)
	jA = jx ^ jo
	cc = cb + 8
	if uint32(cc) < uint32(ef) {
		dm = ju
		jl = jz
		jm = jA
		jn = jy
		cb = cc
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jz
	*(*int64)(unsafe.Add(a, uint32(b))) = jA
	bC = cc
	goto df
dg:
	R = 0
	dn = 0
	goto dh
di:
	nF = int64(*(*uint16)(unsafe.Add(a, uint32(c+bC+R))))
	bD = R | 2
	do = nF<<(uint(base.I64_extend_i32_u(R<<3))%64) | dn
	goto dj
dk:
	nG = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bD+bC)))))
	jB = nG<<(uint(base.I64_extend_i32_u(bD<<3))%64) | do
	goto dl
m:
	ei = S - ah
	bI = ei & 7
	ej = ei & -8
	if uint32(ah) < uint32(ej) {
		goto dn
	}
	bJ = ah
do:
	ek = 4
	if uint32(bI) < uint32(ek) {
		goto dp
	}
	nS = int64(*(*uint32)(unsafe.Add(a, uint32(c+bJ))))
	U = ek
	dt = nS
dq:
	if uint32(U|1) < uint32(bI) {
		goto dr
	}
	bK = U
	du = dt
ds:
	if uint32(bK) < uint32(bI) {
		goto dt
	}
	j2 = du
du:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	goto bC
bt:
	bG = bF
	goto bu
bv:
	T = 0
	dp = 0
	goto bw
bx:
	nI = int64(*(*uint16)(unsafe.Add(a, uint32(c+T))))
	dq = nI<<(uint(base.I64_extend_i32_u(T<<3))%64) | dp
	bH = T | 2
	goto by
bz:
	nK = int64(*(*uint8)(unsafe.Add(a, uint32(c+bH))))
	jC = nK<<(uint(base.I64_extend_i32_u(bH<<3))%64) | dq
	goto bA
bB:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jD = nL ^ dr
	nM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jE = jD + nM
	jF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	nN = *(*int64)(unsafe.Add(a, uint32(b)))
	jG = jF + nN
	jH = base.I64_rotl(jF, int64(13)) ^ jG
	jI = jE + jH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jI ^ base.I64_rotl(jH, int64(17))
	jJ = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(jI, jJ)
	jK = jE ^ base.I64_rotl(jD, int64(16))
	jL = jK + base.I64_rotl(jG, jJ)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(jK, int64(21)) ^ jL
	*(*int64)(unsafe.Add(a, uint32(b))) = dr ^ jL
	ah = bF
	goto m
dn:
	nO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	nP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	nR = *(*int64)(unsafe.Add(a, uint32(b)))
	ds = nP
	jM = nO
	jN = nR
	jO = nQ
	cd = ah
dv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	jP = *(*int64)(unsafe.Add(a, uint32(c+cd)))
	jQ = jP ^ jO
	jR = jM + jQ
	jS = ds + jN
	jT = jS ^ base.I64_rotl(ds, int64(13))
	jU = jR + jT
	jV = jU ^ base.I64_rotl(jT, int64(17))
	jW = jR ^ base.I64_rotl(jQ, int64(16))
	jX = 32
	jY = jW + base.I64_rotl(jS, jX)
	jZ = base.I64_rotl(jW, int64(21)) ^ jY
	j0 = base.I64_rotl(jU, jX)
	j1 = jY ^ jP
	ce = cd + 8
	if uint32(ce) < uint32(ej) {
		ds = jV
		jM = j0
		jN = j1
		jO = jZ
		cd = ce
		goto dv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j0
	*(*int64)(unsafe.Add(a, uint32(b))) = j1
	bJ = ce
	goto do
dp:
	U = 0
	dt = 0
	goto dq
dr:
	nT = int64(*(*uint16)(unsafe.Add(a, uint32(c+bJ+U))))
	bK = U | 2
	du = nT<<(uint(base.I64_extend_i32_u(U<<3))%64) | dt
	goto ds
dt:
	nU = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bK+bJ)))))
	j2 = nU<<(uint(base.I64_extend_i32_u(bK<<3))%64) | du
	goto du
}
func Fn281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, u, v, w, x, y, z, A, B, C, D, E, F, e int32
	var k, h, G, H, l, I, J, p, i, K, n, L, N, q, O, P int32
	var Q, f, g, o, j, R, S, T, U, V, W, X, Y, Z, aa, r int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, c int32
	s = m.G0
	d = s - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch t - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 25124625, 14)
	a = m.M
	b = m.StepsLeft
	c = x
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 25124706, 6)
	a = m.M
	b = m.StepsLeft
	c = al
	goto a
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 25124695, 11)
	a = m.M
	b = m.StepsLeft
	c = ah
	goto a
e:
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	R = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 25124687, 8)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		c = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if S&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	X = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 21519896, 2)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 24
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = d + 12
	m.StepsLeft = b - 1
	ab = Fn285(m, Z, aa, r, 21519904)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn286(m, r, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		c = f
		goto a
	}
i:
	m.StepsLeft = b - 1
	ad = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 21519900, 1)
	a = m.M
	b = m.StepsLeft
	c = ad
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	G = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 25124671, 16)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if H&128 == 0 {
		goto k
	}
	n = 1
	m.StepsLeft = b - 1
	L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 21519896, 2)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 11
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(l0+4) | 201863462912
	q = d + 12
	m.StepsLeft = b - 1
	O = Fn201(m, q, 21519904, 8389316, d+24)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		c = n
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn286(m, q, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		c = n
		goto a
	}
l:
	m.StepsLeft = b - 1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 21519900, 1)
	a = m.M
	b = m.StepsLeft
	c = Q
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 25124657, 14)
	a = m.M
	b = m.StepsLeft
	c = F
	goto a
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 25124639, 18)
	a = m.M
	b = m.StepsLeft
	c = B
	goto a
j:
	c = 1
	goto a
k:
	l = 1
	m.StepsLeft = b - 1
	I = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 21519895, l)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		c = l
		goto a
	}
	J = m.G0
	p = 16
	i = J - p
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(l0+4) | 201863462912
	m.StepsLeft = b - 1
	K = Fn201(m, e, k, 8389316, i+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + p
	if K == 0 {
		goto l
	}
	c = l
	goto a
h:
	m.StepsLeft = b - 1
	T = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 21519895, 1)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		c = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	W = Fn285(m, U, V, g, o)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto i
	}
	c = f
	goto a
}
func Fn344(m *base.Module, l0 int32, l1 int32, l2 int64) {
	c := m.StepsLeft
	j := m.M
	var k, w, an, l, n, b, x, y, z, d, A, B, C, o, ao, D int64
	var ap, E, F, p, G, H, I, e, J, K, L, N, aq, O, P, ar int64
	var Q, R, q, S, T int64
	var U, f, V, W, as, g, X, Y, Z, aa, ab, ac, r, ad, ae, a int32
	var s, t, u, v, h, af, ag, ah, ai, aj, i, ak, al, am, at int32
	_ = as
	if l1&1 != 0 {
		goto a
	}
	k = 227014
b:
	w = -2147483648
	an = base.I64_div_s(l2*30-6810450, int64(10631))
	l = base.I64_extend_i32_u(base.B2i32(227014 < l2)) + an
	if l <= w {
		goto c
	}
	n = l
d:
	if 2147483647 <= n {
		goto e
	}
	b = n
f:
	x = 11
	y = b * x
	z = y + 3
	d = 30
	A = base.I64_div_s(z, d)
	B = 63
	C = 10631
	o = b*C - C
	ao = base.I64_div_s(o, int64(-30))
	U = base.I32_wrap_i64(k+b*354+A+(z-A*d)>>(uint(B)%64)+ao) - 297
	f = base.I32_extend8_s(U)
	V = f >> 7
	W = U ^ V - V
	as = base.B2i32(0 <= f)
	D = base.I64_rem_s(y+14, d)
	if uint64(D>>(uint(B)%64)&d+D) < uint64(x) {
		goto g
	}
	g = 1365
h:
	ap = base.I64_div_s(o, int64(30))
	X = base.I32_wrap_i64(b)
	if l <= 2147483646 {
		goto i
	}
j:
	if 0 <= f {
		goto k
	}
	Y = g | 4096
l:
	P = o
	ae = X
	a = W&255<<13 | Y
m:
	s = a & 65535
	ar = base.I64_div_s(P, int64(30))
	Q = base.I64_extend_i32_u(int32(uint32(s) >> 13))
	if a&4096 != 0 {
		goto n
	}
	R = Q
o:
	q = ar + R + 227015
	S = q + base.I64_extend_i32_u(base.I32_popcnt(a&4095)+348)
	if l2 < S {
		goto p
	}
	T = S
q:
	if q <= l2 {
		goto r
	}
	t = 0
s:
	u = t & 65535
	v = base.I32_div_u_s(u, int32(30))
	h = v + 1
	af = base.I32_popcnt(s&int32(int64(int32(-1)<<(uint(h&15)%32))^int64(int32(-1)))) + h&255*29
	if uint32(u) < uint32(af) {
		goto t
	}
	ah = h
	ai = af
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = -1
	i = ah + 1
	ak = base.I32_popcnt(a&int32(int64(aj<<(uint(i&15)%32))^int64(aj))) + i&255*29
	if uint32(ak) <= uint32(u) {
		ah = i
		ai = ak
		goto u
	}
	al = i
	am = ai
v:
	*(*uint8)(unsafe.Add(j, uint32(l0)+8)) = uint8(al)
	*(*uint16)(unsafe.Add(j, uint32(l0)+4)) = uint16(a)
	*(*int32)(unsafe.Add(j, uint32(l0))) = ae
	at = t - am + 1
	*(*uint8)(unsafe.Add(j, uint32(l0)+9)) = uint8(at)
	m.StepsLeft = c
	return
a:
	k = 227015
	goto b
c:
	n = w
	goto d
e:
	b = 2147483647
	goto f
g:
	g = 3413
	goto h
w:
	Z = X + 1
	p = base.I64_extend_i32_s(Z)
	G = 11
	H = p * G
	I = H + 3
	e = 30
	J = base.I64_div_s(I, e)
	K = 63
	L = 10631
	N = p*L - L
	aq = base.I64_div_s(N, int64(-30))
	aa = base.I32_wrap_i64(p*354+k+J+(I-J*e)>>(uint(K)%64)+aq) - 41
	ab = base.I32_extend8_s(aa)
	ac = ab >> 7
	O = base.I64_rem_s(H+14, e)
	if uint64(O>>(uint(K)%64)&e+O) < uint64(G) {
		goto x
	}
	r = 1365
y:
	if ab < 0 {
		goto z
	}
	ad = r
A:
	P = N
	ae = Z
	a = (aa^ac-ac)<<13 | ad
	goto m
i:
	E = base.I64_extend_i32_u(W & 7)
	if 0 <= f {
		goto B
	}
	F = 0 - E
C:
	if ap+base.I64_extend_i32_u(base.I32_popcnt(g)+348)+F+227015 <= l2 {
		goto w
	}
	goto j
B:
	F = E
	goto C
k:
	Y = g
	goto l
x:
	r = 3413
	goto y
z:
	ad = r | 4096
	goto A
n:
	R = 0 - Q
	goto o
p:
	T = l2
	goto q
r:
	t = base.I32_wrap_i64(T - q)
	goto s
t:
	ag = -1
	al = h
	am = base.I32_popcnt(s&int32(int64(ag<<(uint(v&15)%32))^int64(ag))) + v*29
	goto v
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var P, k, x, y, z, A, i, j, p, B, C, q, r, D, l, n int32
	var Q, E, s, t, e, f, g, h, F, G, c, u, v, R, H, I int32
	var J, K, S, T int32
	var L, d, N, o, w, U, O int64
	P = m.G0
	k = P - 16
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto h
	}
	i = x
	j = y
	p = z
	B = A
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(i) {
		goto j
	}
	q = i + 1
	r = p + q
	D = 0
	if j == q {
		goto k
	}
	l = j - q
	n = D
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n+r))))
	if Q == 45 {
		s = l
		t = n
		goto c
	}
	E = n + 1
	if l != E {
		n = E
		goto l
	}
	s = l
	t = l
c:
	e = s
	f = t
	g = r
	h = r
m:
	L = 640
	if uint32(i-9) < 4294967288 {
		w = L
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	F = i - 1
	G = 0
	c = G
	u = G
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(c+B))))
	if v != 0 {
		goto n
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(k+8+c))) = uint8(R)
	if c == F {
		goto e
	}
	H = 1
	c = c + H
	u = H
	goto d
a:
	T = 128
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(S)
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if O == 128 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto a
h:
	I = y
	J = x
	K = z
	goto f
p:
	I = e
	J = f
	K = h
	goto f
j:
	C = 0
	e = j
	f = C
	g = C
	h = p
	goto m
k:
	s = 0
	t = D
	goto c
g:
	if g != 0 {
		i = f
		j = e
		p = h
		B = g
		goto i
	}
	goto p
q:
	O = o & 255
	if O != 129 {
		goto o
	}
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	U = int64(uint64(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(U)
	goto a
r:
	d = *(*int64)(unsafe.Add(a, uint32(k)+8))
	N = d | 2314885530818453536
	if (d+9187201950435737471)&(d+5063812098665367110|(-5787213827046133841-d))&(-2242545357980376864-N|(N+361700864190383365))&-9187201950435737472 != 0 {
		w = L
		goto b
	}
	o = int64(uint64((d+4557430888798830399)&(-2676586395008836902-d))>>2)&2314885530818453536 | d
	switch base.I32_wrap_i64(o)&255 - 128 {
	case 0:
		w = o
		goto b
	case 1:
		goto g
	default:
		goto q
	}
s:
	goto r
n:
	if base.B2i32(v < 0)|u != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(k+8+c))) = uint8(v)
	if c == F {
		goto s
	}
	c = c + 1
	u = 0
	goto d
}
func Fn494(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, h, p, x, f, i, T, U, aE, y, aF, j, V, aG, aH, aI int32
	var aJ, W, X, z, aK, Y, aL, Z, aM, aa, aN, aO, aP, aQ, ab, ac int32
	var aR, aS, A, ad, q, k, ae, aT, r, aU, d, e, aV, B, af, g int32
	var ag, C, aW, aX, s, D, t, aY, aZ, a0, E, ah, ai, a1, F, aj int32
	var G, H, u, I, J, l, K, L, ak, al, am, an, v, ao, ap, aq int32
	var ar, as, N, at, n, a2, O, au, av, a3, aw, a4, o, a5, ax, w int32
	var P, Q, a6, a7, a8, R, ay, az, a9, S, ba, c int32
	var aA, aB, aC int64
	_, _ = aU, a2
	aD = m.G0
	h = aD - 16
	m.G0 = h
	p = l0 + 56
	x = l0 + 60
	f = l0 + 52
	i = l0 + 8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	if T != U {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == aF {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32((j - -8192)&65535) <= 63487 {
		goto h
	}
	W = h + 8
	X = j & 65535
	if 56319 < uint32(X) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == aK {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if Y&64512 != 56320 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 2
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = X<<10 + Y - 56613888
	m.StepsLeft = b - 1
	aM = Fn256(m, aL, Z)
	a = m.M
	b = m.StepsLeft
	ab = Z
	ac = aM
i:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(W))) = ab
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = aR
	ad = aS
j:
	if A == 1114112 {
		goto c
	}
	q = A
	k = ad
k:
	if k&1073741312 == 55296 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
c:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = base.B2i32(2 < uint32(r))
	if 2 < uint32(r) {
		goto m
	}
	d = r
n:
	if uint32(d) < uint32(l1) {
		goto o
	}
	e = d - l1
	if uint32(e) < 2 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(r) {
		goto p
	}
	B = f
q:
	af = 2
	g = B + l1<<(uint(af)%32)
	ag = B + d<<(uint(af)%32)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != ag {
		goto r
	}
s:
	if 21 <= uint32(e) {
		goto t
	}
	l = g
	K = g + 4
	L = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	al = 24
	am = int32(uint32(ak) >> (uint(al) % 32))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(am) < uint32(int32(uint32(an)>>(uint(al)%32))) {
		goto v
	}
w:
	N = 4
	at = K + N
	if at != g+e<<2 {
		l = l + N
		K = at
		L = L - N
		goto u
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return
x:
	S = 25204144
	ba = m.G0
	c = ba - 32
	m.G0 = c
	if uint32(l1) <= uint32(d) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aB = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aB
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aB
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto x
z:
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = base.B2i32(2 < uint32(n))
	if 2 < uint32(n) {
		goto A
	}
	O = x
B:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 2 < uint32(n) {
		goto C
	}
	av = 2
D:
	if au != av {
		goto E
	}
	a4 = m.G0
	o = a4 - 16
	m.G0 = o
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 2 < uint32(ax) {
		goto F
	}
	w = ax
G:
	if w == -1 {
		goto e
	}
	if w != 0 {
		goto H
	}
	P = 0
I:
	if P == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn493(m, o+8, f, P+1)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Q != -2147483647 {
		goto J
	}
	m.G0 = o + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = p
	ay = a7
	az = a8
K:
	*(*int32)(unsafe.Add(a, uint32(az+ay<<2))) = k<<24 | q
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a9 + 1
	goto b
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = T
	k = aE
	goto k
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+int32(uint32(j)>>5)&2046))))
	aJ = *(*int32)(unsafe.Add(a, uint32(aG+(aI+j&63)<<2)))
	A = j
	ad = aJ
	goto j
a:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2046)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO<<2+aP+244)))
	ab = 65533
	ac = aQ
	goto i
l:
	ae = 55552
	if k&ae != ae {
		goto z
	}
	m.StepsLeft = b - 1
	Fn415(m, f, q)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	d = aT
	goto n
p:
	B = aV
	goto q
r:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	s = g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 4278190080 <= uint32(D) {
		goto M
	}
N:
	ai = s + 4
	if ai != ag {
		s = ai
		goto L
	}
	goto s
M:
	t = D & 16777215
	if uint32(t) <= 65535 {
		goto O
	}
	m.StepsLeft = b - 1
	a0 = Fn256(m, C, t)
	a = m.M
	b = m.StepsLeft
	E = a0
P:
	if E&1073741312 == 55296 {
		goto Q
	}
	ah = 0
R:
	*(*int32)(unsafe.Add(a, uint32(s))) = ah | t
	goto N
O:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+int32(uint32(t)>>5)&524286))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aW+(aY+D&63)<<2)))
	E = aZ
	goto P
Q:
	ah = E << 24
	goto R
t:
	a1 = m.G0
	F = a1 - 4096
	m.G0 = F
	aj = 2000000
	if uint32(aj) <= uint32(e) {
		goto S
	}
	G = e
T:
	H = e - int32(uint32(e)>>1)
	if uint32(H) < uint32(G) {
		goto U
	}
	u = H
V:
	if 1025 <= uint32(u) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn498(m, g, e, F, 1024, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
X:
	m.G0 = F + 4096
	goto d
Y:
	m.StepsLeft = b - 1
	Fn191(m, 4, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	G = aj
	goto T
U:
	u = G
	goto V
W:
	if 1073741823 < uint32(H) {
		goto f
	}
	I = u << 2
	if 2147483645 <= uint32(I) {
		goto f
	}
	m.StepsLeft = b - 1
	J = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn498(m, g, e, J, u, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto X
v:
	v = 0
	ao = an
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l+v+4))) = ao
	if v == L {
		as = g
		goto aa
	}
	ap = v - 4
	aq = ap + l
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(am) < uint32(int32(uint32(ar)>>24)) {
		v = ap
		ao = ar
		goto Z
	}
	as = aq + 4
aa:
	*(*int32)(unsafe.Add(a, uint32(as))) = ak
	goto w
A:
	O = p
	goto B
C:
	av = n
	goto D
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(n) {
		goto ab
	}
	aw = f
ac:
	R = O
	ay = au
	az = aw
	goto K
ab:
	aw = a3
	goto ac
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn193(m, Q, a6)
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
F:
	w = a5
	goto G
H:
	P = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(w)) % 32))
	goto I
J:
	if Q != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aC = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aC
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aC
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.B2i32(uint32(l1) <= uint32(d))|base.B2i32(uint32(d) < uint32(d)) != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aA = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aA
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aA
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn515(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var p, W, b, X, Y, q, Z, aa, g, r, s, ab, t, ac, G, c int32
	var j, h, ad, H, k, u, I, ae, J, K, af, ag, ah, f, l, L int32
	var n, v, e, ai, w, N, aj, O, x, y, z, A, B, P, Q, R int32
	var C, S, o, D, T, E, F, ak, i, U, V int32
	p = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(p)
	if X != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == Z {
		U = p
		V = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q + 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	g = aa
g:
	if g&63488 != 55296 {
		goto h
	}
	r = 65533
	if 56319 < uint32(g&65535) {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == ab {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32((t - -8192)&65535) <= 64511 {
		goto i
	}
	G = 1023
	c = t&G | g&G<<10 + 65536
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if 128 <= uint32(c) {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	f = 1
c:
	if H == 0 {
		i = h
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if l == 0 {
		i = h
		goto b
	}
	L = l << 1
	n = 0
	v = l
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(uint32(v-n)>>1) + n
	if e != 0 {
		goto l
	}
	w = 0
m:
	N = e + 1
	if l != N {
		goto n
	}
	O = H - L
o:
	x = O - w
	if uint32(x) < uint32(f) {
		goto p
	}
	y = f
q:
	z = 0
	if y == z {
		o = z
		goto d
	}
	A = w + (k + L)
	B = b + 12
	P = y
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Q == R {
		goto s
	}
	o = Q - R
d:
	if o != 0 {
		goto t
	}
	D = x - f
u:
	T = 0
	switch (base.B2i32(T < D) - base.B2i32(D < T)) & 255 {
	case 0:
		goto v
	case 1:
		E = e
		F = n
		goto w
	default:
	}
	E = v
	F = N
w:
	if uint32(F) < uint32(E) {
		n = F
		v = E
		goto k
	}
	i = h
b:
	U = 1
	V = i
f:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(U)
	m.G0 = b + 16
	m.StepsLeft = d
	return
e:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	g = Y
	goto g
h:
	c = g & 65535
	goto a
i:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(t)
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(ac)
	c = r
	goto a
j:
	u = c&63 | -128
	I = int32(uint32(c) >> 6)
	if uint32(c) < 2048 {
		goto x
	}
	J = int32(uint32(c) >> 12)
	K = I&63 | -128
	if uint32(c) <= 65535 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(K)
	ag = J&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ag)
	ah = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ah)
	f = 4
	goto c
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(u)
	ae = I | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ae)
	f = 2
	goto c
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(K)
	af = J | 224
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(af)
	f = 3
	goto c
v:
	if uint32(h) <= uint32(e) {
		i = h
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ad+e<<1))))
	i = ak
	goto b
l:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(k+e<<1))))
	w = ai
	goto m
n:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(k+2+e<<1))))
	O = aj
	goto o
p:
	y = x
	goto q
s:
	C = 1
	S = P - C
	if S != 0 {
		A = A + C
		B = B + C
		P = S
		goto r
	}
	o = z
	goto d
t:
	D = o
	goto u
}
func Fn525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, h, p, x, f, i, T, U, aE, y, aF, j, V, aG, aH, aI int32
	var aJ, W, X, z, aK, Y, aL, Z, aM, aa, aN, aO, aP, aQ, ab, ac int32
	var aR, aS, A, ad, q, k, ae, aT, r, aU, d, e, aV, B, af, g int32
	var ag, C, aW, aX, s, D, t, aY, aZ, a0, E, ah, ai, a1, F, aj int32
	var G, H, u, I, J, l, K, L, ak, al, am, an, v, ao, ap, aq int32
	var ar, as, N, at, n, a2, O, au, av, a3, aw, a4, o, a5, ax, w int32
	var P, Q, a6, a7, a8, R, ay, az, a9, S, ba, c int32
	var aA, aB, aC int64
	_, _ = aU, a2
	aD = m.G0
	h = aD - 16
	m.G0 = h
	p = l0 + 56
	x = l0 + 60
	f = l0 + 52
	i = l0 + 8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	if T != U {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == aF {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32((j - -8192)&65535) <= 63487 {
		goto h
	}
	W = h + 8
	X = j & 65535
	if 56319 < uint32(X) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == aK {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if Y&64512 != 56320 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 2
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = X<<10 + Y - 56613888
	m.StepsLeft = b - 1
	aM = Fn256(m, aL, Z)
	a = m.M
	b = m.StepsLeft
	ab = Z
	ac = aM
i:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(W))) = ab
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = aR
	ad = aS
j:
	if A == 1114112 {
		goto c
	}
	q = A
	k = ad
k:
	if k&1073741312 == 55296 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
c:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = base.B2i32(2 < uint32(r))
	if 2 < uint32(r) {
		goto m
	}
	d = r
n:
	if uint32(d) < uint32(l1) {
		goto o
	}
	e = d - l1
	if uint32(e) < 2 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(r) {
		goto p
	}
	B = f
q:
	af = 2
	g = B + l1<<(uint(af)%32)
	ag = B + d<<(uint(af)%32)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != ag {
		goto r
	}
s:
	if 21 <= uint32(e) {
		goto t
	}
	l = g
	K = g + 4
	L = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	al = 24
	am = int32(uint32(ak) >> (uint(al) % 32))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(am) < uint32(int32(uint32(an)>>(uint(al)%32))) {
		goto v
	}
w:
	N = 4
	at = K + N
	if at != g+e<<2 {
		l = l + N
		K = at
		L = L - N
		goto u
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return
x:
	S = 25204144
	ba = m.G0
	c = ba - 32
	m.G0 = c
	if uint32(l1) <= uint32(d) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aB = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aB
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aB
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto x
z:
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = base.B2i32(2 < uint32(n))
	if 2 < uint32(n) {
		goto A
	}
	O = x
B:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 2 < uint32(n) {
		goto C
	}
	av = 2
D:
	if au != av {
		goto E
	}
	a4 = m.G0
	o = a4 - 16
	m.G0 = o
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 2 < uint32(ax) {
		goto F
	}
	w = ax
G:
	if w == -1 {
		goto e
	}
	if w != 0 {
		goto H
	}
	P = 0
I:
	if P == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn530(m, o+8, f, P+1)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Q != -2147483647 {
		goto J
	}
	m.G0 = o + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = p
	ay = a7
	az = a8
K:
	*(*int32)(unsafe.Add(a, uint32(az+ay<<2))) = k<<24 | q
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a9 + 1
	goto b
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = T
	k = aE
	goto k
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+int32(uint32(j)>>5)&2046))))
	aJ = *(*int32)(unsafe.Add(a, uint32(aG+(aI+j&63)<<2)))
	A = j
	ad = aJ
	goto j
a:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2046)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO<<2+aP+244)))
	ab = 65533
	ac = aQ
	goto i
l:
	ae = 55552
	if k&ae != ae {
		goto z
	}
	m.StepsLeft = b - 1
	Fn415(m, f, q)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	d = aT
	goto n
p:
	B = aV
	goto q
r:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	s = g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 4278190080 <= uint32(D) {
		goto M
	}
N:
	ai = s + 4
	if ai != ag {
		s = ai
		goto L
	}
	goto s
M:
	t = D & 16777215
	if uint32(t) <= 65535 {
		goto O
	}
	m.StepsLeft = b - 1
	a0 = Fn256(m, C, t)
	a = m.M
	b = m.StepsLeft
	E = a0
P:
	if E&1073741312 == 55296 {
		goto Q
	}
	ah = 0
R:
	*(*int32)(unsafe.Add(a, uint32(s))) = ah | t
	goto N
O:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+int32(uint32(t)>>5)&524286))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aW+(aY+D&63)<<2)))
	E = aZ
	goto P
Q:
	ah = E << 24
	goto R
t:
	a1 = m.G0
	F = a1 - 4096
	m.G0 = F
	aj = 2000000
	if uint32(aj) <= uint32(e) {
		goto S
	}
	G = e
T:
	H = e - int32(uint32(e)>>1)
	if uint32(H) < uint32(G) {
		goto U
	}
	u = H
V:
	if 1025 <= uint32(u) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn498(m, g, e, F, 1024, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
X:
	m.G0 = F + 4096
	goto d
Y:
	m.StepsLeft = b - 1
	Fn191(m, 4, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	G = aj
	goto T
U:
	u = G
	goto V
W:
	if 1073741823 < uint32(H) {
		goto f
	}
	I = u << 2
	if 2147483645 <= uint32(I) {
		goto f
	}
	m.StepsLeft = b - 1
	J = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn498(m, g, e, J, u, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto X
v:
	v = 0
	ao = an
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l+v+4))) = ao
	if v == L {
		as = g
		goto aa
	}
	ap = v - 4
	aq = ap + l
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(am) < uint32(int32(uint32(ar)>>24)) {
		v = ap
		ao = ar
		goto Z
	}
	as = aq + 4
aa:
	*(*int32)(unsafe.Add(a, uint32(as))) = ak
	goto w
A:
	O = p
	goto B
C:
	av = n
	goto D
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(n) {
		goto ab
	}
	aw = f
ac:
	R = O
	ay = au
	az = aw
	goto K
ab:
	aw = a3
	goto ac
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn193(m, Q, a6)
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
F:
	w = a5
	goto G
H:
	P = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(w)) % 32))
	goto I
J:
	if Q != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aC = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aC
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aC
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.B2i32(uint32(l1) <= uint32(d))|base.B2i32(uint32(d) < uint32(d)) != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aA = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aA
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aA
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, f, v, w, l, h, d, c, e, x, y, z, A, B, C int32
	var D, i, E, F, n, o, G, H, I, J, K, L, j, p, N, O int32
	var P, Q, R, S, T, U, k, V, W, X, q, Y, Z, aa, r, ab int32
	var ac, ad, s, ae, ak, af, ag, al, ah, ai, t int32
	var aj int64
	u = 2
	if 536870911 < uint32(l1) {
		t = u
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = Fn1061(m, l1<<3)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		t = u
		goto a
	}
	if l1 == 0 {
		goto b
	}
	v = l1 & 7
	w = l1 << 2
	l = f + w
	if uint32(l1) < 8 {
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
	e = l + h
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
	E = l + i
	F = f + i
e:
	n = F
	o = E
	G = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	I = 4
	J = G - 1
	if J != 0 {
		n = n + I
		o = o + I
		G = J
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	K = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(K) | aj&-256 + 256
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
	E = l
	F = f
	goto e
g:
	K = 32
	goto h
i:
	L = int32(1) << (uint(32-base.I32_wrap_i64(aj)&255) % 32)
	j = g
	p = g + L<<2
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
	if L != ai {
		j = j + ah
		p = p + ah
		N = ai
		goto k
	}
	goto j
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Q = 32 - P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = O & -2
	T = int32(uint32(S) >> (uint(P) % 32))
	U = 2
	k = R + T<<(uint(U)%32)
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(V) < uint32(U) {
		goto n
	}
	X = -1
	q = 1
	Y = k
	Z = T
	aa = V
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa | r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = (q + Z) & int32(int64(X<<(uint(Q)%32))^int64(X))
	ad = ac << 2
	s = ab + ad
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(r) < uint32(ae) {
		q = q + r
		Y = s
		Z = ac
		aa = ae
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	af = s
	ag = ab + int32(1)<<(uint(32-ak)%32)<<2 + ad
p:
	*(*int32)(unsafe.Add(a, uint32(af))) = S
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = al
	goto m
n:
	if R != 0 {
		goto q
	}
	W = 0
r:
	af = k
	ag = k + W<<2
	goto p
q:
	W = int32(1) << (uint(Q) % 32)
	goto r
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aQ, b, f, z, aR, A, aS, aT, B, aU, C, D, aV, E, F, G int32
	var j, h, H, I, J, aW, aX, K, L, aY, p, aZ, a0, N, a1, k int32
	var a2, a3, O, c, a4, a5, P, q, a6, a7, a8, Q, a9, ba, r, bb int32
	var R, S, T, U, bc, bd, s, be, V, W, X, Y, bf, bg, t, bh int32
	var Z, aa, ab, u, bi, ac, ad, ae, af, bj, bk, l, bl, ag, ah, ai int32
	var bm, aj, ak, al, am, bn, bo, v, bp, an, ao, ap, n, bq, aq, ar int32
	var as, br, at, au, av, aw, bs, bt, i, bu, ax, ay, az, bv, aA, aB int32
	var aC, bw, aD, aE, aF, aG, bx, by, e, aH, o, bz, bA, bB, bC, aI int32
	var aJ, bD, bE, bF, bG, aK, bH, bI, bJ, bK, aL, aM, bL, bM, bN, bO int32
	var bP, bQ, bR, aN, bS, bT, g, bU, bV, w int32
	var x, aO, y, aP, bW, bX int64
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if aR&16 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if uint32(l3) < uint32(aS) {
		goto j
	}
	B = z
k:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(C != 25454128)&base.B2i32(C != 25454104) != 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(f+16)))
	D = base.B2i32(y&4 == 0) & base.B2i32(uint32(l3) < uint32(int32(uint32(base.I32_wrap_i64(y))>>5)))
	if D != 0 {
		goto l
	}
m:
	if D == 0 {
		goto c
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(a2)
	w = 1
e:
	m.G0 = b + 48
	m.StepsLeft = d
	return w
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	w = g
	goto e
n:
	g = 0
	goto b
o:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bT)
	w = 1
	goto e
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	if 0 <= l3 {
		goto q
	}
	c = b + 24
	if uint32(l3) <= 999999 {
		goto r
	}
	if uint32(l3) <= 99999999 {
		goto s
	}
	v = base.I32_div_u_s(l3, int32(100000000))
	if uint32(l3) <= 999999999 {
		goto t
	}
	i = 1
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(v<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bu)
	ax = l3 - v*100000000
	ay = 1000000
	az = base.I32_div_u_s(ax, ay)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(az<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bv)
	aA = ax - az*ay
	aB = 10000
	aC = base.I32_div_u_s(aA, aB)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bw)
	aD = aA - aC*aB
	aE = 65535
	aF = 100
	aG = base.I32_div_u_s(aD&aE, aF)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32((aD-aG*aF)&aE<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(by)
	e = b + 34
a:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	m.StepsLeft = d - 1
	aH = Fn6707(m, l0, c, e-c, b+40)
	a = m.M
	d = m.StepsLeft
	if aH == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
u:
	o = b + 20
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if aI != 0 {
		goto v
	}
w:
	m.StepsLeft = d - 1
	bD = Fn7006(m, l0, l1, o, b+40)
	a = m.M
	d = m.StepsLeft
	if bD != 0 {
		goto f
	}
	g = 0
	goto b
j:
	x = *(*int64)(unsafe.Add(a, uint32(A+l3<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = x
	aO = x & -4294967296
	if base.B2i32(base.I32_wrap_i64(x) != 1)&base.B2i32(aO == -506806140928) != 0 {
		goto p
	}
	if aO != -506806140928 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	B = aT
	goto k
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(f+24)))
	E = aV + l3<<3
	F = E + 16
	aP = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aP&-4294967296 != -506806140928 {
		k = F
		goto d
	}
	G = base.I32_wrap_i64(aP)
	if uint32(G) < 15 {
		k = F
		goto d
	}
	if y&16 == 0 {
		goto y
	}
	j = G - 14
	h = *(*int32)(unsafe.Add(a, uint32(f+32)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = 48
	if I&J == J {
		goto z
	}
	K = 1023
	L = int32(uint32(I)>>11) & K
	if L != K {
		p = L
		goto g
	}
	m.StepsLeft = d - 1
	aY = Fn1125(m, H)
	a = m.M
	d = m.StepsLeft
	p = aY
g:
	if uint32(p) <= uint32(j) {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	N = int32(uint32(a0)>>6) & 31
	if uint32(j) < uint32(N) {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = a1 + (j-N)<<3
d:
	bW = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bW
	goto m
z:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aW-12)))
	p = aX
	goto g
A:
	k = h + j<<3 + 16
	goto d
q:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3<<(uint(O)%32) | O
	goto u
r:
	if uint32(l3) <= 9999 {
		goto B
	}
	r = base.I32_div_u_s(l3, int32(10000))
	if uint32(l3) <= 99999 {
		goto C
	}
	s = 1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(r<<(uint(s)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(be)
	V = l3 - r*10000
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(s)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bf)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<(uint(s)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bg)
	e = b + 30
	goto a
B:
	if uint32(l3) <= 99 {
		goto D
	}
	P = l3 & 65535
	q = base.I32_div_u_s(P, int32(100))
	if uint32(l3) <= 999 {
		goto E
	}
	Q = 1
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(Q)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32((l3-q*100)&65535<<(uint(Q)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ba)
	e = b + 28
	goto a
D:
	if !(uint32(l3) <= 9) {
		a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l3<<1)+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a5)
		e = b + 26
		goto a
	}
	a4 = l3 | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a4)
	e = b + 25
	goto a
E:
	a6 = q | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a6)
	a7 = base.I32_rem_u_s(P, int32(100))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(a8)
	e = b + 27
	goto a
C:
	bb = r | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bb)
	R = base.I32_rem_u_s(l3, int32(10000))
	S = 100
	T = base.I32_div_u_s(R, S)
	U = 1
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32((R-T*S)&65535<<(uint(U)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bd)
	e = b + 29
	goto a
s:
	t = base.I32_div_u_s(l3, int32(1000000))
	if !(uint32(l3) <= 9999999) {
		l = 1
		bl = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(l)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bl)
		ag = l3 - t*1000000
		ah = 10000
		ai = base.I32_div_u_s(ag, ah)
		bm = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(l)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bm)
		aj = ag - ai*ah
		ak = 65535
		al = 100
		am = base.I32_div_u_s(aj&ak, al)
		bn = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(l)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bn)
		bo = int32(*(*uint16)(unsafe.Add(a, uint32((aj-am*al)&ak<<(uint(l)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bo)
		e = b + 32
		goto a
	}
	bh = t + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
	Z = base.I32_rem_u_s(l3, int32(1000000))
	aa = 10000
	ab = base.I32_div_u_s(Z, aa)
	u = 1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(u)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bi)
	ac = Z - ab*aa
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(ac&ad, ae)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(u)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((ac-af*ae)&ad<<(uint(u)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(bk)
	e = b + 31
	goto a
t:
	bp = v | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bp)
	an = base.I32_rem_u_s(l3, int32(100000000))
	ao = 1000000
	ap = base.I32_div_u_s(an, ao)
	n = 1
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(n)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bq)
	aq = an - ap*ao
	ar = 10000
	as = base.I32_div_u_s(aq, ar)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(n)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(br)
	at = aq - as*ar
	au = 65535
	av = 100
	aw = base.I32_div_u_s(at&au, av)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<(uint(n)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(bs)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32((at-aw*av)&au<<(uint(n)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(bt)
	e = b + 33
	goto a
f:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bF == 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
h:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	aN = 1
	bS = bR ^ aN
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bS)
	g = aN
	goto b
G:
	m.StepsLeft = d - 1
	bE = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, o, b+40)
	a = m.M
	d = m.StepsLeft
	if bE != 0 {
		goto f
	}
	g = 0
	goto b
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if aJ != 0 {
		goto G
	}
	goto w
F:
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX | -498216206336
	aK = b + 32
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if aL != 0 {
		goto H
	}
i:
	m.StepsLeft = d - 1
	bL = Fn6978(m, l0, l1, aK, o, l5)
	a = m.M
	d = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bL != 0 {
		goto h
	}
	g = 0
	goto b
I:
	m.StepsLeft = d - 1
	bO = m.T0[aM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aK, o, l5)
	a = m.M
	d = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bO != 0 {
		goto h
	}
	g = 0
	goto b
H:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if aM != 0 {
		goto I
	}
	goto i
	goto i
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, e, k, f, l, n, o, p, q, g, h, i int32
	var r int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	e = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	switch k {
	case 0:
		f = 1384
		goto a
	case 1:
		goto b
	case 2:
		g = d
		h = e
		i = 1
		goto c
	default:
	}
d:
	m.StepsLeft = c - 1
	o = Fn1963(m, l1, l2, b+8)
	a = m.M
	c = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = q
	h = p
	i = o
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	m.G0 = b + 16
	m.StepsLeft = c
	return i
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(n+f))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r | -489626271744
	goto d
b:
	f = 1788
	goto a
}
func Fn1437(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, e, x, T, a9, g, f, q, U, y, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, V, z, W, k, bj, bk, c, bl, l, X, A, Y, r int32
	var Z, aa, ab, ac, B, ad, ae, af, bm, ag, ah, ai, aj, ak, C, D int32
	var E, al, bn, am, an, ao, F, G, ap, bo, bp, aq, ar, bq, br, s int32
	var bs, as, bt, t, at, H, bu, au, av, bv, bw, bx, by, bz, bA, bB int32
	var bC, aw, ax, ay, az, h, n, I, aA, o, bD, bE, d, bF, p, aB int32
	var J, aC, u, aD, aE, aF, aG, K, aH, aI, aJ, bG, aK, aL, aM, aN int32
	var aO, L, N, O, aP, bH, aQ, aR, aS, P, Q, aT, bI, bJ, aU, aV int32
	var bK, bL, v, bM, i, j, aW, bN, aX, w, aY, bO, R, aZ, bP, a0 int32
	var a1, a2, bQ, S, a3, bR, a4, a5, bS, bT, bU, bV, bW, a6, a7 int32
	_, _, _, _ = bs, by, bz, bM
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto j
	}
	t = x
k:
	at = 0
	H = l0 + 16
	if base.B2i32(t == at)|base.B2i32(t == H) == at {
		goto l
	}
m:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = l1 + 16
	if aw == ax {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4294967296
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
j:
	a9 = m.G1
	g = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto a
	}
	q = f & -1048576
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U == 0 {
		goto p
	}
	k = U
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bj != 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if bk == g {
		goto r
	}
	c = k + 128
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = -2
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Y = A * -480352335
	if uint32(Y) <= 1 {
		goto s
	}
	r = Y & X
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = int32(uint32(r) >> (uint(Z) % 32))
	ab = aa << 2
	ac = l + ab
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	if B == 0 {
		goto a
	}
	ad = 32 - Z
	if l != 0 {
		goto u
	}
	ae = 0
v:
	af = l + ae<<2
	if r == B&-2 {
		goto w
	}
x:
	ag = -1
	ah = int32(int64(ag<<(uint(ad)%32)) ^ int64(ag))
	ai = ah & (aa + 1)
	aj = l + ai<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto a
	}
	C = 2
	D = ak
	E = ai
	al = aj
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == D&-2 {
		goto z
	}
A:
	am = (C + E) & ah
	an = l + am<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		C = C + 1
		D = ao
		E = am
		al = an
		goto y
	}
a:
	as = g + 4
	if uint32(as) < uint32(x+T<<2) {
		g = as
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = bt
	goto k
p:
	y = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if ba == 0 {
		goto a
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bb)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		z = f
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if bc == 1 {
		goto B
	}
C:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bg, f, bi)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == 0 {
		goto a
	}
	z = V
e:
	W = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if W == 0 {
		goto a
	}
	k = W
	goto q
B:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = *(*int32)(unsafe.Add(a, uint32(a9+172)))
	if be != bf {
		z = f
		goto e
	}
	goto C
r:
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = 0
	goto a
s:
	r = X
	goto t
u:
	ae = int32(1) << (uint(ad) % 32)
	goto v
f:
	if uint32(F) < 2 {
		goto a
	}
	if F&1 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
E:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = 1
	ar = bp - aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br != 0 {
		goto F
	}
	s = 0
G:
	if base.B2i32(uint32(s) < 5)|base.B2i32(uint32(int32(uint32(s)>>2)) < uint32(ar)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bs = Fn1135(m, c, int32(uint32(s)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bm = *(*int32)(unsafe.Add(a, uint32(ab+af)))
	if bm == A {
		F = B
		G = ac
		goto f
	}
	goto x
z:
	bn = *(*int32)(unsafe.Add(a, uint32(af+E<<2)))
	if bn == A {
		F = D
		G = al
		goto f
	}
	goto A
D:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo + ap
	goto E
F:
	s = aq << (uint(32-bq) % 32)
	goto G
l:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = bu << 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+160)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if bx == 5 {
		goto H
	}
I:
	bz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(av)+48)), base.Ui32(au)))
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto m
H:
	by = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(av)+56)), base.Ui32(au)))
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = az
	n = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if I != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
g:
	a6 = 4
	a7 = h + a6
	if uint32(a7) < uint32(az+ay<<2) {
		h = a7
		n = n + a6
		goto J
	}
	goto d
K:
	aA = I & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(aA)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if bD != 1 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if bE == h {
		goto L
	}
	d = o + 128
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bF == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = -2
	J = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aC = J * -480352335
	if uint32(aC) <= 1 {
		goto M
	}
	u = aC & aB
N:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aE = int32(uint32(u) >> (uint(aD) % 32))
	aF = aE << 2
	aG = p + aF
	K = *(*int32)(unsafe.Add(a, uint32(aG)))
	if K == 0 {
		goto b
	}
	aH = 32 - aD
	if p != 0 {
		goto O
	}
	aI = 0
P:
	aJ = p + aI<<2
	if u == K&-2 {
		goto Q
	}
R:
	aK = -1
	aL = int32(int64(aK<<(uint(aH)%32)) ^ int64(aK))
	aM = aL & (aE + 1)
	aN = p + aM<<2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto b
	}
	L = 2
	N = aO
	O = aM
	aP = aN
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == N&-2 {
		goto T
	}
U:
	aQ = (L + O) & aL
	aR = p + aQ<<2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != 0 {
		L = L + 1
		N = aS
		O = aQ
		aP = aR
		goto S
	}
b:
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	j = i + 128
	aW = e + 12
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if bN != 1 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+256))
	aY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aY != 0 {
		goto V
	}
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if a2 != 0 {
		goto X
	}
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bS != 0 {
		goto Z
	}
h:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(bV) < uint32(bW) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 20)
	a = m.M
	b = m.StepsLeft
c:
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = 0
	goto b
M:
	u = aB
	goto N
O:
	aI = int32(1) << (uint(aH) % 32)
	goto P
i:
	if uint32(P) < 2 {
		goto b
	}
	if P&1 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = 1
	aV = bJ - aU
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 0 {
		goto ac
	}
	v = 0
ad:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(aV)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bM = Fn1135(m, d, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(aF+aJ)))
	if bG == J {
		P = K
		Q = aG
		goto i
	}
	goto R
T:
	bH = *(*int32)(unsafe.Add(a, uint32(aJ+O<<2)))
	if bH == J {
		P = N
		Q = aP
		goto i
	}
	goto U
aa:
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bI + aT
	goto ab
ac:
	v = aU << (uint(32-bK) % 32)
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	R = bO
	aZ = aY << 2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aX-bP) <= 1048575 {
		goto c
	}
	a0 = 4
	a1 = aZ - a0
	if a1 != 0 {
		R = R + a0
		aZ = a1
		goto af
	}
	goto W
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+80))
	S = bQ
	a3 = a2 << 2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aX-bR) <= 1048575 {
		goto c
	}
	a4 = 4
	a5 = a3 - a4
	if a5 != 0 {
		S = S + a4
		a3 = a5
		goto ag
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	bT = Fn1535(m, j, i+156)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto ae
	}
	goto h
	goto h
}
func Fn1529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, E, F, l, n, g, o, h, p, G, i, q, H, I int32
	var r, s, e, t, J, K, u, j, L, N, O, P, v, w, Q, R int32
	var S, T, x, k, y, z, A int32
	var U, B, V, W, C, X, Y, D, Z int64
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500900
	f = l0 + 16
	U = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if F == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if B == V {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = B
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if l != 0 {
		goto g
	}
h:
	m.G0 = b - -64
	m.StepsLeft = c
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+136))
	g = n
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		goto j
	}
	if h == 0 {
		goto a
	}
	e = p
	t = h << 4
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500586
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if K == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if D == Z {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = D
c:
	u = e + 8
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	switch j & 7 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
d:
	y = 16
	z = t - y
	if z != 0 {
		e = e + y
		t = z
		goto k
	}
a:
	A = g + 8
	if A != n+l<<3 {
		g = A
		goto i
	}
	goto h
j:
	if h == 0 {
		goto a
	}
	i = p
	q = h << 3
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8413418
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if I == 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if C == X {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = C
e:
	r = 8
	s = q - r
	if s != 0 {
		i = i + r
		q = s
		goto n
	}
	goto a
f:
	if k == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	goto d
m:
	w = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j ^ w
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8525215)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		goto o
	}
	x = 2
p:
	k = x
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.StepsLeft = c - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8525215)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		goto q
	}
	v = 2
r:
	k = v
	goto f
q:
	v = P
	goto r
o:
	x = T | w
	goto p
}
func Fn1763(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, l, af, h, n, H, o, i, I, p, ag, q, g, ah int32
	var J, ai, aj, r, s, ak, t, al, am, an, ao, ap, aq, ar, j, u int32
	var as, v, w, K, c, d, at, L, au, N, av, O, aw, P, ax, Q int32
	var ay, R, az, S, T, U, x, y, aA, aB, aC, aD, aE, aF, aG, aH int32
	var k, z, aI, aJ, V, A, B, e, f, aK, W, aL, X, aM, Y, aN int32
	var Z, aO, aa, aP, ab, aQ, C, ac, ad, aR, ae, D int32
	E = 28
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == E {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto k
	}
	o = 1
l:
	i = o * 28
	m.StepsLeft = b - 1
	I = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		V = h
		A = F
		B = I
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto m
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(ag)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return D
f:
	if V == 0 {
		goto n
	}
	e = B
	f = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	W = 4
	aL = *(*int32)(unsafe.Add(a, uint32(f+W)))
	*(*int32)(unsafe.Add(a, uint32(e+W))) = aL
	X = 8
	aM = *(*int32)(unsafe.Add(a, uint32(f+X)))
	*(*int32)(unsafe.Add(a, uint32(e+X))) = aM
	Y = 12
	aN = *(*int32)(unsafe.Add(a, uint32(f+Y)))
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = aN
	Z = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f+Z))))
	*(*uint8)(unsafe.Add(a, uint32(e+Z))) = uint8(aO)
	aa = 20
	aP = *(*int32)(unsafe.Add(a, uint32(f+aa)))
	*(*int32)(unsafe.Add(a, uint32(e+aa))) = aP
	ab = 24
	aQ = *(*int32)(unsafe.Add(a, uint32(f+ab)))
	*(*int32)(unsafe.Add(a, uint32(e+ab))) = aQ
	C = 28
	ac = f + C
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ac) < uint32(ad+aR*C) {
		e = e + C
		f = ac
		goto o
	}
	ae = ad
p:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	D = 1
	goto a
m:
	x = 0
	y = p & -2
	aA = *(*int32)(unsafe.Add(a, uint32(y)+112))
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+968))
	if aE != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, aA+832)
	a = m.M
	b = m.StepsLeft
	switch x {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 0 {
		goto t
	}
u:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	m.StepsLeft = b
	return U
v:
	r = 0
	s = l & -2
	ak = *(*int32)(unsafe.Add(a, uint32(s)+112))
	t = 28
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+172)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+968))
	if ao != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ak+832)
	a = m.M
	b = m.StepsLeft
	switch r {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	G = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		v = E
		w = G
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto v
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(af)
	m.StepsLeft = b
	return 0
z:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 != 0 {
		goto A
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+74)) = uint8(aj)
	m.StepsLeft = b
	return 0
k:
	if 38347922 < uint32(h) {
		goto z
	}
	n = 1
	H = h * 56
	o = h<<(uint(n)%32) | base.B2i32(27 < uint32(n<<(uint(0-base.I32_clz(H-n))%32)-H))
	goto l
A:
	g = q & -2
	if g != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return 0
B:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+160))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = ah + J
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = ai - J
	goto C
D:
	if u == 0 {
		D = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = as
	w = u
	goto g
h:
	goto D
c:
	u = 0
	goto h
d:
	if j != 0 {
		u = j
		goto h
	}
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	m.StepsLeft = b - 1
	ar = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	j = ar
	goto d
y:
	m.StepsLeft = b - 1
	aq = Fn1064(m, r, t)
	a = m.M
	b = m.StepsLeft
	j = aq
	goto d
x:
	m.StepsLeft = b - 1
	ap = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	j = ap
	goto d
t:
	c = v
	d = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	L = 4
	au = *(*int32)(unsafe.Add(a, uint32(c+L)))
	*(*int32)(unsafe.Add(a, uint32(d+L))) = au
	N = 8
	av = *(*int32)(unsafe.Add(a, uint32(c+N)))
	*(*int32)(unsafe.Add(a, uint32(d+N))) = av
	O = 12
	aw = *(*int32)(unsafe.Add(a, uint32(c+O)))
	*(*int32)(unsafe.Add(a, uint32(d+O))) = aw
	P = 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+P))))
	*(*uint8)(unsafe.Add(a, uint32(d+P))) = uint8(ax)
	Q = 20
	ay = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = ay
	R = 24
	az = *(*int32)(unsafe.Add(a, uint32(c+R)))
	*(*int32)(unsafe.Add(a, uint32(d+R))) = az
	S = 28
	T = c + S
	if uint32(T) < uint32(v+K*28) {
		c = T
		d = d + S
		goto E
	}
	goto u
F:
	if z == 0 {
		D = x
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = aI
	A = aJ
	B = z
	goto f
i:
	goto F
b:
	z = 0
	goto i
e:
	if k != 0 {
		z = k
		goto i
	}
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, y)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	m.StepsLeft = b - 1
	aH = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	k = aH
	goto e
s:
	m.StepsLeft = b - 1
	aG = Fn1064(m, x, i)
	a = m.M
	b = m.StepsLeft
	k = aG
	goto e
r:
	m.StepsLeft = b - 1
	aF = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	k = aF
	goto e
n:
	ae = A
	goto p
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.StepsLeft
	a := m.M
	var aG, i, k, d, t, f, A, B, C, j, n, D, u, E, F, G int32
	var H, I, h, v, o, w, J, p, K, x, L, N, g, e, O, P int32
	var Q, aH, R, S, aI, T, U, aJ, V, W, aK, X, Y, aL, Z, aa int32
	var aM, ab, ac, aN, ad, ae, aO, af, ag, aP, ah, ai, aQ, aj, ak, aR int32
	var al, am, aS, an, ao, aT, ap, aq, aU, ar, as, at, au, av, aw, ax int32
	var q, b, c, ay, r, az, aA, y, aV, aW, aX, aB, aC, aD, aE, z int32
	var s, aF int32
	aG = m.G0
	i = aG - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		s = l2
		goto i
	}
	k = l2
l:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1+k<<1))))
	if d&64512 != 55296 {
		goto g
	}
	t = k + 1
	if uint32(l3) <= uint32(t) {
		goto g
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+t<<1))))
	if f&64512 != 56320 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	B = l0 + A<<1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(d)
	C = f - 40
	j = base.B2i32(d != 55297)
	if j|base.B2i32(39 < uint32((f+9176)&65535)) == 0 {
		h = C
		goto c
	}
	if j|base.B2i32(35 < uint32((f+9000)&65535)) == 0 {
		h = C
		goto c
	}
	n = f - 39
	if j|base.B2i32(10 < uint32((f+8809)&65535)) == 0 {
		h = n
		goto c
	}
	if j|base.B2i32(14 < uint32((f+8797)&65535)) == 0 {
		h = n
		goto c
	}
	if j|base.B2i32(6 < uint32((f+8781)&65535)) == 0 {
		h = n
		goto c
	}
	if j|base.B2i32(1 < uint32((f+8773)&65535)) == 0 {
		h = n
		goto c
	}
	D = base.B2i32(d != 55299)
	if D|base.B2i32(50 < uint32((f+9024)&65535)) == 0 {
		h = f + -64
		goto c
	}
	u = f - 32
	if D|base.B2i32(21 < uint32((f+8848)&65535)) == 0 {
		h = u
		goto c
	}
	E = f & 57312
	if base.B2i32(d != 55302)|base.B2i32(E != 56512) == 0 {
		h = u
		goto c
	}
	F = base.B2i32(d != 55323)
	if F|base.B2i32(E != 56928) == 0 {
		h = u
		goto c
	}
	if F|base.B2i32(24 < uint32((f+8517)&65535)) == 0 {
		h = f - 27
		goto c
	}
	G = 34
	if uint32((f+8926)&65535) < uint32(G) {
		goto m
	}
	H = f
n:
	if d == 55354 {
		goto o
	}
	I = f
p:
	h = I
c:
	*(*uint16)(unsafe.Add(a, uint32(B+2))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A + 2
	aE = t
q:
	z = aE + 1
	if uint32(z) < uint32(l3) {
		k = z
		goto l
	}
	s = z
i:
	m.G0 = i + 16
	if uint32(s) < uint32(l3) {
		goto r
	}
	aF = l3
s:
	m.StepsLeft = l
	return aF
g:
	if 128 <= uint32(d) {
		goto t
	}
	if uint32((d-97)&65535) < 26 {
		goto u
	}
	aA = d
v:
	aB = aA
w:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+aC<<(uint(aD)%32)))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC + aD
x:
	aE = k
	goto q
m:
	H = f - G
	goto n
o:
	I = H
	goto p
y:
	y = 6
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(y)%32)))+uint32(_consts[6]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d&63|aV<<(uint(y)%32))+uint32(_consts[7]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW*y)+uint32(_consts[8]))))
	aB = aX + d
	goto w
t:
	v = 0
	if uint32((d+1256)&65535) < 1479 {
		g = v
		goto b
	}
	if uint32(d) <= 1415 {
		goto z
	}
	if uint32(d) <= 8188 {
		goto A
	}
	if uint32(d) < 64256 {
		g = v
		goto b
	}
	g = base.B2i32(uint32((d+1261)&65535) < 65524)
b:
	if g == 0 {
		goto y
	}
	if l3 == l4 {
		s = k
		goto i
	}
	e = i + 12
	O = 83
	if d <= 1414 {
		goto B
	}
	switch d - 7830 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 187, 189, 191, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 282, 283, 287, 290, 291, 292, 293, 295, 296, 297, 298, 299, 303, 306, 307, 308, 309, 311, 312, 313, 314, 315, 318, 319, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 335, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 351, 354, 355, 356, 357:
		goto d
	case 186:
		goto H
	case 188:
		goto I
	case 190:
		goto J
	case 192:
		goto K
	case 234, 242:
		goto L
	case 235, 243:
		goto M
	case 236, 244:
		goto N
	case 237, 245:
		goto O
	case 238, 246:
		goto P
	case 239, 247:
		goto Q
	case 240, 248:
		goto R
	case 241, 249:
		goto S
	case 250, 258:
		goto T
	case 251, 259:
		goto U
	case 252, 260:
		goto V
	case 253, 261:
		goto W
	case 254, 262:
		goto X
	case 255, 263:
		goto Y
	case 256, 264:
		goto Z
	case 257, 265:
		goto aa
	case 266, 274:
		goto ab
	case 267, 275:
		goto ac
	case 268, 276:
		goto ad
	case 269, 277:
		goto ae
	case 270, 278:
		goto af
	case 271, 279:
		goto ag
	case 272, 280:
		goto ah
	case 273, 281:
		goto ai
	case 284:
		goto aj
	case 285, 294:
		goto ak
	case 286:
		goto al
	case 288:
		goto am
	case 289:
		goto an
	case 300:
		goto ao
	case 301, 310:
		goto ap
	case 302:
		goto aq
	case 304:
		goto ar
	case 305:
		goto as
	case 316:
		goto at
	case 317:
		goto au
	case 320:
		goto av
	case 321:
		goto aw
	case 332:
		goto ax
	case 333:
		goto ay
	case 334:
		goto az
	case 336:
		goto aA
	case 337:
		goto aB
	case 348:
		goto aC
	case 349, 358:
		goto aD
	case 350:
		goto aE
	case 352:
		goto aF
	case 353:
		goto aG
	default:
	}
	switch d - 64256 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5, 6:
		goto aM
	case 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto d
	case 19:
		goto aN
	case 20:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	default:
	}
	if d != 1415 {
		goto d
	}
	b = 1362
	c = 1333
a:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + r
	*(*uint16)(unsafe.Add(a, uint32(l0+ay<<(uint(r)%32)))) = uint16(c)
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = az + r
	*(*uint16)(unsafe.Add(a, uint32(l0+az<<(uint(r)%32)))) = uint16(b)
d:
	goto x
z:
	o = 1
	if d&2015 == 912 {
		g = o
		goto b
	}
	if d <= 495 {
		goto aS
	}
	if base.B2i32(d == 496)|base.B2i32(d == 1415) != 0 {
		g = o
		goto b
	}
aT:
	g = 0
	goto b
aS:
	if d == 223 {
		g = o
		goto b
	}
	if d != 329 {
		goto aT
	}
	g = o
	goto b
A:
	if uint32(d) <= 7834 {
		goto aU
	}
	if uint32(d) < 8016 {
		g = v
		goto b
	}
	w = 1
	J = 65535
	if base.B2i32(d&8185 == 8016)|base.B2i32(uint32((d-8064)&J) < 48)|base.B2i32(uint32((d-8114)&J) < 3) != 0 {
		g = w
		goto b
	}
	p = d & 8190
	if p == 8118 {
		g = w
		goto b
	}
	K = (d - 8124) & 65535
	if base.B2i32(uint32(K) <= 8)&(int32(base.Ui32(int32(449))>>(uint(K)%32))&1) != 0 {
		g = w
		goto b
	}
	x = 65535
	L = d & x
	N = 3
	g = base.B2i32(L == 8188) | (base.B2i32(L == 8140) | base.B2i32(p == 8134) | base.B2i32(d&8186 == 8146) | base.B2i32(uint32((d-8162)&x) < uint32(N)) | base.B2i32(p == 8166) | base.B2i32(uint32((d-8178)&x) < uint32(N)) | base.B2i32(p == 8182))
	goto b
aU:
	g = base.B2i32(7829 < uint32(d))
	goto b
e:
	b = 769
	c = 776
	goto a
h:
	b = 921
	c = 834
	goto a
j:
	b = 768
	c = 776
	goto a
k:
	b = 834
	c = 776
	goto a
f:
	b = q
	c = 1348
	goto a
aR:
	q = 1341
	goto f
aQ:
	b = 1350
	c = 1358
	goto a
aP:
	q = 1339
	goto f
aO:
	q = 1333
	goto f
aN:
	q = 1350
	goto f
aM:
	b = 84
	c = O
	goto a
aL:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av + aw
	ax = 70
	*(*uint16)(unsafe.Add(a, uint32(l0+av<<(uint(aw)%32)))) = uint16(ax)
	b = 76
	c = ax
	goto a
aK:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = as + at
	au = 70
	*(*uint16)(unsafe.Add(a, uint32(l0+as<<(uint(at)%32)))) = uint16(au)
	b = 73
	c = au
	goto a
aJ:
	b = 76
	c = 70
	goto a
aI:
	b = 73
	c = 70
	goto a
aH:
	ar = 70
	b = ar
	c = ar
	goto a
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + aq
	aU = 937
	*(*uint16)(unsafe.Add(a, uint32(l0+ap<<(uint(aq)%32)))) = uint16(aU)
	goto h
aF:
	b = 834
	c = 937
	goto a
aE:
	b = 921
	c = 911
	goto a
aD:
	b = 921
	c = 937
	goto a
aC:
	b = 921
	c = 8186
	goto a
aB:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an + ao
	aT = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+an<<(uint(ao)%32)))) = uint16(aT)
	goto k
aA:
	b = 834
	c = 933
	goto a
az:
	b = 787
	c = 929
	goto a
ay:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al + am
	aS = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+al<<(uint(am)%32)))) = uint16(aS)
	goto e
ax:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + ak
	aR = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+aj<<(uint(ak)%32)))) = uint16(aR)
	goto j
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + ai
	aQ = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+ah<<(uint(ai)%32)))) = uint16(aQ)
	goto k
av:
	b = 834
	c = 921
	goto a
au:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af + ag
	aP = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+af<<(uint(ag)%32)))) = uint16(aP)
	goto e
at:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + ae
	aO = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+ad<<(uint(ae)%32)))) = uint16(aO)
	goto j
as:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + ac
	aN = 919
	*(*uint16)(unsafe.Add(a, uint32(l0+ab<<(uint(ac)%32)))) = uint16(aN)
	goto h
ar:
	b = 834
	c = 919
	goto a
aq:
	b = 921
	c = 905
	goto a
ap:
	b = 921
	c = 919
	goto a
ao:
	b = 921
	c = 8138
	goto a
an:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + aa
	aM = 913
	*(*uint16)(unsafe.Add(a, uint32(l0+Z<<(uint(aa)%32)))) = uint16(aM)
	goto h
am:
	b = 834
	c = 913
	goto a
al:
	b = 921
	c = 902
	goto a
ak:
	b = 921
	c = 913
	goto a
aj:
	b = 921
	c = 8122
	goto a
ai:
	b = 921
	c = 8047
	goto a
ah:
	b = 921
	c = 8046
	goto a
ag:
	b = 921
	c = 8045
	goto a
af:
	b = 921
	c = 8044
	goto a
ae:
	b = 921
	c = 8043
	goto a
ad:
	b = 921
	c = 8042
	goto a
ac:
	b = 921
	c = 8041
	goto a
ab:
	b = 921
	c = 8040
	goto a
aa:
	b = 921
	c = 7983
	goto a
Z:
	b = 921
	c = 7982
	goto a
Y:
	b = 921
	c = 7981
	goto a
X:
	b = 921
	c = 7980
	goto a
W:
	b = 921
	c = 7979
	goto a
V:
	b = 921
	c = 7978
	goto a
U:
	b = 921
	c = 7977
	goto a
T:
	b = 921
	c = 7976
	goto a
S:
	b = 921
	c = 7951
	goto a
R:
	b = 921
	c = 7950
	goto a
Q:
	b = 921
	c = 7949
	goto a
P:
	b = 921
	c = 7948
	goto a
O:
	b = 921
	c = 7947
	goto a
N:
	b = 921
	c = 7946
	goto a
M:
	b = 921
	c = 7945
	goto a
L:
	b = 921
	c = 7944
	goto a
K:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	aL = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+X<<(uint(Y)%32)))) = uint16(aL)
	b = 834
	c = 787
	goto a
J:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V + W
	aK = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+V<<(uint(W)%32)))) = uint16(aK)
	b = 769
	c = 787
	goto a
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = T + U
	aJ = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+T<<(uint(U)%32)))) = uint16(aJ)
	b = 768
	c = 787
	goto a
H:
	b = 787
	c = 933
	goto a
G:
	b = 702
	c = 65
	goto a
F:
	b = 778
	c = 89
	goto a
E:
	b = 778
	c = 87
	goto a
D:
	b = 776
	c = 84
	goto a
C:
	b = 817
	c = 72
	goto a
aV:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R + S
	aI = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+R<<(uint(S)%32)))) = uint16(aI)
	goto e
aW:
	b = 780
	c = 74
	goto a
B:
	if d <= 495 {
		goto aX
	}
	if d == 496 {
		goto aW
	}
	if d == 912 {
		goto aV
	}
	if d != 944 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P + Q
	aH = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+P<<(uint(Q)%32)))) = uint16(aH)
	goto e
aX:
	if d == 223 {
		b = 83
		c = O
		goto a
	}
	if d != 329 {
		goto d
	}
	b = 78
	c = 700
	goto a
u:
	aA = d - 32
	goto v
r:
	aF = s
	goto s
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ad, d, ae, H, af, ag, I, J, ah, ai, aj, K, L, ak, N int32
	var al, am, O, an, ao, ap, aq, g, x, ar, as, at, P, au, k, Q int32
	var av, y, R, e, p, l, u, aw, z, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, v, A, aH, S, T, aI, aJ, aK, U, B, aL, c, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, V, aU, W, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, h, q, X, Y, r, a7, n, f, w, a8 int32
	var C, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, D, E, bj, s, bk int32
	var bl, bm, bn, Z, aa, o int32
	var bo, F, ab, ac, G, bp, i, j, bq int64
	t = 0
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ae != 1 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = *(*int32)(unsafe.Add(a, uint32(H)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(af+56)))
	I = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if I == 0 {
		goto l
	}
	L = I
m:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ak)
	N = l2 + 8
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	if bo<<32 != -498216206336 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(L) | -498216206336
	m.StepsLeft = b - 1
	al = Fn6525(m, l0, N, d+16, d+28)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if am != 0 {
		goto g
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18446743528248705024 <= uint64(F) {
		goto n
	}
	O = 0
o:
	switch O {
	case 0, 2:
		g = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return o
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(x)+72))
	as = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+920))
	if at != 0 {
		goto i
	}
	P = 0
	au = m.G0
	k = au - 16
	m.G0 = k
	m.StepsLeft = b - 1
	Q = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if Q == P {
		goto x
	}
	e = Q
y:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+124)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 42949672960
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = ab
	*(*int64)(unsafe.Add(a, uint32(e))) = ab
	*(*uint8)(unsafe.Add(a, uint32(e)+108)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	m.StepsLeft = b - 1
	Fn2303(m, e+100, k+12)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if l == p {
		goto e
	}
	u = l & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if ax == 0 {
		goto e
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(ay)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if az == 1 {
		goto z
	}
A:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aE, l, aG)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+108)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	m.StepsLeft = b - 1
	Fn2303(m, e+116, k+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = v
	A = e
B:
	m.G0 = k + 16
	if A == 0 {
		o = t
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+72))
	S = *(*int32)(unsafe.Add(a, uint32(aH+56)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+920))
	*(*int32)(unsafe.Add(a, uint32(S)+920)) = A
	if T == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aI = Fn6637(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+56)))
	U = *(*int32)(unsafe.Add(a, uint32(aK)+920))
	if U == 0 {
		goto C
	}
	if l1 != 0 {
		goto D
	}
	B = 8637704
E:
	ac = *(*int64)(unsafe.Add(a, uint32(B)))
	if ac&-4294967296 == -489626271744 {
		goto F
	}
	aL = m.G0
	c = aL - 16
	m.G0 = c
	G = *(*int64)(unsafe.Add(a, uint32(B)))
	if G&-4294967296 == -498216206336 {
		goto G
	}
	i = G
H:
	j = i & -4294967296
	if j != -541165879296 {
		goto I
	}
	m.StepsLeft = b - 1
	aQ = Fn1778(m, l0, base.I32_wrap_i64(i), 0)
	a = m.M
	b = m.StepsLeft
	h = aQ
b:
	m.G0 = c + 16
	q = h
J:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	X = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	if q != 0 {
		goto K
	}
	Z = Y
	aa = X
L:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	o = base.B2i32(q != 0)
	goto c
l:
	J = H + 72
	m.StepsLeft = b - 1
	ah = Fn6632(m, l0, J, 11, 1)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		o = t
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+56)))
	K = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if K == 0 {
		o = t
		goto c
	}
	L = K
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	Fn11038(m, l0, 590, d, 1)
	a = m.M
	b = m.StepsLeft
	o = t
	goto c
r:
	g = 8477382
	goto a
s:
	g = 8534366
	goto a
t:
	an = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = aq
	goto a
u:
	g = 8411591
	goto a
w:
	g = 8479425
	goto a
v:
	g = 8493787
	goto a
p:
	g = 8480040
	goto a
q:
	g = 8529440
	goto a
n:
	O = base.I32_wrap_i64(int64(uint64(F)>>32)) & 15
	goto o
x:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = 0
	m.StepsLeft = b - 1
	R = Fn5610(m, av, y, 128, y, l0)
	a = m.M
	b = m.StepsLeft
	if R == y {
		A = P
		goto B
	}
	e = R
	goto y
z:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC+172)))
	if aB != aD {
		goto e
	}
	goto A
C:
	o = 0
	goto c
D:
	B = l2 + 16
	goto E
F:
	q = base.I32_wrap_i64(ac)
	goto J
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+1300))
	h = a6
	goto b
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	h = 0
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	m.StepsLeft = b - 1
	aN = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto N
	}
	bp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	i = bp
	goto H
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
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	m.StepsLeft = b - 1
	aW = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	h = aW
	goto b
I:
	if j != -489626271744 {
		goto O
	}
	h = base.I32_wrap_i64(i)
	goto b
P:
	m.StepsLeft = b - 1
	aR = Fn1790(m, l0, base.F64_reinterpret_i64(i), 10)
	a = m.M
	b = m.StepsLeft
	h = aR
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+2112))
	h = a1
	goto b
Q:
	if j == -532575944704 {
		goto M
	}
	if j != -515396075520 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	if base.I32_wrap_i64(i) != 0 {
		goto S
	}
	V = 544
T:
	aU = *(*int32)(unsafe.Add(a, uint32(aT+V)))
	h = aU
	goto b
S:
	V = 1876
	goto T
R:
	if j != -485331304448 {
		goto j
	}
	W = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, W)
	a = m.M
	b = m.StepsLeft
	h = W
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	r = U + 116
	a7 = m.G0
	n = a7 - 16
	m.G0 = n
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
		goto f
	}
	w = f & -1048576
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a8 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)+32))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if a9 == 0 {
		goto f
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ba)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if bb == 1 {
		goto U
	}
V:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bg, f, bi)
	a = m.M
	b = m.StepsLeft
f:
	D = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if E == 0 {
		goto k
	}
	if f != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	m.StepsLeft = b - 1
	Fn1422(m, E, E+32, n+8, 28)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = n + 16
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bq | -489626271744
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = bn
	aa = bm
	goto L
U:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be+172)))
	if bd != bf {
		goto f
	}
	goto V
k:
	if f == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if bk != 1 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if r == bl {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1413(m, s+32, n+12)
	a = m.M
	b = m.StepsLeft
	goto d
W:
	bj = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if bj != 0 {
		goto d
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = 0
	goto d
}
func Fn2547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, o, e, i, w, l, x, y, z, A, B, C, D, E, F int32
	var G, c, g, H, I, p, J, K, L, q, N, O, P, Q, R, S int32
	var T, U, V, r, s, f, j, W, n, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, d, h, ah, ai, t, aj, ak, al, u, am, an, ao, ap int32
	var aq, ar, as, at, au int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v&1 != 0 {
		goto f
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if f == r {
		goto a
	}
	j = f & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if X == 0 {
		goto a
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if Z == 1 {
		goto g
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ae, f, ag)
	a = m.M
	b = m.StepsLeft
a:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		goto b
	}
	h = d & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d-8)))
	t = ai & -4
j:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if ak == 0 {
		goto b
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(al)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if am == 1 {
		goto k
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ar, d, at)
	a = m.M
	b = m.StepsLeft
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au - 1
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e == 0 {
		goto c
	}
	i = e & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if x == 0 {
		goto c
	}
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(y)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if z == 1 {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, E, e, G)
	a = m.M
	b = m.StepsLeft
c:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto d
	}
	g = c & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c-8)))
	p = I & -4
o:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if K == 0 {
		goto d
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+32))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if N == 1 {
		goto p
	}
q:
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, S, c, U)
	a = m.M
	b = m.StepsLeft
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V + 1
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if B != D {
		goto c
	}
	goto m
n:
	p = g + 32
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if P != R {
		goto d
	}
	goto q
g:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ab != ad {
		goto a
	}
	goto h
i:
	t = h + 32
	goto j
k:
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+68))
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	if ao != aq {
		goto b
	}
	goto e
	goto e
}
func Fn2594(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, c, d, e, S, r, at, s, T, g, U, h, t, i, u, v int32
	var V, W, au, X, Y, Z, aa, w, ab, x, y, ac, ad, ae, z, af int32
	var A, B, j, k, l, C, ag, ah, ai, av, aj, D, ak, al, am, E int32
	var F, G, H, I, n, o, an, ao, ap, J, K, L, N, O, p, q int32
	var aq, ar, as, P, Q, R int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f&16 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f&7 == 0 {
		goto e
	}
	T = f & 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&2 == 0 {
		goto f
	}
	af = f & 8
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if T != 0 {
		goto g
	}
	if af != 0 {
		goto h
	}
	N = c
	O = e + c<<2
	p = A
	q = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 3 < uint32(aq) {
		goto a
	}
	if aq&1 != 0 {
		goto j
	}
	if uint32(N) < uint32(h) {
		P = p
		Q = q
		goto b
	}
	as = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = as
	P = as
	Q = q
b:
	R = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	if R != d {
		N = R
		O = O + 4
		p = P
		q = Q
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	S = c
	r = e + c<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 3 < uint32(at) {
		goto a
	}
	s = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	if s != d {
		S = s
		r = r + 4
		goto k
	}
	goto a
f:
	if T != 0 {
		goto l
	}
	ab = c
	x = e + c<<2
	y = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 3 < uint32(ac) {
		goto a
	}
	if ac&1 != 0 {
		goto n
	}
	ae = y
o:
	z = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	if z != d {
		ab = z
		x = x + 4
		y = ae
		goto m
	}
	goto a
l:
	t = c
	i = e + c<<2
	u = g
	v = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 3 < uint32(V) {
		goto a
	}
	if uint32(t) < uint32(h) {
		goto q
	}
	X = v
	Y = V
r:
	if Y&1 != 0 {
		goto s
	}
	aa = u
t:
	w = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	if w != d {
		t = w
		i = i + 4
		u = aa
		v = X
		goto p
	}
	goto a
q:
	W = v + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(W)
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	X = W
	Y = au
	goto r
s:
	Z = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Z
	aa = Z
	goto t
n:
	ad = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	ae = ad
	goto o
g:
	B = c
	j = e + c<<2
	k = A
	l = g
	C = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 3 < uint32(ag) {
		goto a
	}
	ah = base.B2i32(uint32(h) <= uint32(B))
	if ah == 0 {
		goto v
	}
	aj = C
	D = ag
w:
	if D&1 != 0 {
		goto x
	}
	al = 0
	if base.B2i32(ah == al)&(base.B2i32(af == al)|base.B2i32(uint32(D) < 4)) != 0 {
		E = k
		F = l
		goto c
	}
	am = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = am
	E = am
	F = l
c:
	G = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	if G != d {
		B = G
		j = j + 4
		k = E
		l = F
		C = aj
		goto u
	}
	goto a
v:
	ai = C + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(ai)
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = ai
	D = av
	goto w
x:
	ak = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ak
	E = k
	F = ak
	goto c
h:
	H = c
	I = e + c<<2
	n = A
	o = g
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 3 < uint32(an) {
		goto a
	}
	if an&1 != 0 {
		goto z
	}
	if uint32(H) < uint32(h) {
		J = n
		K = o
		goto d
	}
	ap = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ap
	J = ap
	K = o
d:
	L = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	if L != d {
		H = L
		I = I + 4
		n = J
		o = K
		goto y
	}
	goto a
z:
	ao = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao
	J = n
	K = ao
	goto d
j:
	ar = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ar
	P = p
	Q = ar
	goto b
}
func Fn2608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, h, g, x, y, c, d, z, e, l, A, B, C, D, E, F int32
	var G, H, n, o, I, J, K, L, i, p, N, O, P, Q, q, R int32
	var r, S, s, T, U, V, t, W, X, Y, u, Z, v, w, aa, ag int32
	var ab, ac, ad, j int32
	var ae, af, f, ah int64
	k = 2
	if 1073741824 < uint32(l1) {
		j = k
		goto a
	}
	ae = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(ae)>>32)) != 0 {
		j = k
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = Fn1061(m, base.I32_wrap_i64(ae))
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		j = k
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = l1 & 7
	y = g + l1<<2
	if uint32(l1) < 8 {
		goto c
	}
	c = y
	d = g
	z = l1 & 2147483640
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c+l))) = f
	*(*int32)(unsafe.Add(a, uint32(d+l))) = e
	A = 16
	*(*int64)(unsafe.Add(a, uint32(c+A))) = f
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e
	B = 24
	*(*int64)(unsafe.Add(a, uint32(c+B))) = f
	*(*int32)(unsafe.Add(a, uint32(d+A))) = e
	C = 32
	*(*int64)(unsafe.Add(a, uint32(c+C))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = e
	*(*int64)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(d+B))) = e
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	*(*int32)(unsafe.Add(a, uint32(d+28))) = e
	*(*int64)(unsafe.Add(a, uint32(c+56))) = f
	D = d + C
	E = c - -64
	F = z - l
	if F != 0 {
		c = E
		d = D
		z = F
		goto d
	}
	if x == 0 {
		goto b
	}
	G = E
	H = D
e:
	n = G
	o = H
	I = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	J = I - 1
	if J != 0 {
		n = n + 8
		o = o + 4
		I = J
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	K = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(K) | af&-256 + 256
	if h != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	j = 1
a:
	m.StepsLeft = b
	return j
c:
	G = y
	H = g
	goto e
g:
	K = 32
	goto h
i:
	L = int32(1) << (uint(32-base.I32_wrap_i64(af)&255) % 32)
	i = h
	p = h + L<<2
	N = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(O) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ad = N + 1
	if L != ad {
		i = i + 4
		p = p + 8
		N = ad
		goto k
	}
	goto j
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Q = 32 - P
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = O & -2
	r = int32(uint32(R) >> (uint(P) % 32))
	S = 2
	s = q + r<<(uint(S)%32)
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(T) < uint32(S) {
		goto n
	}
	V = -1
	t = 1
	W = s
	X = r
	Y = T
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = Y | u
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = (t + X) & int32(int64(V<<(uint(Q)%32))^int64(V))
	w = Z + v<<2
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(u) < uint32(aa) {
		t = t + u
		W = w
		X = v
		Y = aa
		goto o
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ab = w
	ac = Z + int32(1)<<(uint(32-ag)%32)<<2 + v<<3
p:
	*(*int32)(unsafe.Add(a, uint32(ab))) = R
	ah = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = ah
	goto m
n:
	if q != 0 {
		goto q
	}
	U = 0
r:
	ab = s
	ac = q + U<<2 + r<<3
	goto p
q:
	U = int32(1) << (uint(Q) % 32)
	goto r
}
func Fn2828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, ab, d, ac, ad, ae, af, A, B, C, ag, D, ah, ai, E int32
	var aj, n, f, o, ak, F, al, p, q, r, am, an, h, G, ao, H int32
	var ap, I, aq, e, J, K, s, ar, t, as, u, L, N, at, i, au int32
	var c, j, O, v, k, w, av, l, P, aw, ax, ay, Q, az, R, aA int32
	var aB, aC, aD, S, T, U, aE, aF, aG, aH, aI, V, aJ, x, aK, W int32
	var X, aL, Y, Z, aM, aN, aa, aO, g int32
	y = l1
	z = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+20)))
	A = 1
	if base.B2i32(A<<(uint(l2)%32)&88080384 == z)|base.B2i32(26 < uint32(l2)) != 0 {
		goto g
	}
	B = z
h:
	if base.B2i32(af != A)|B == 0 {
		goto i
	}
	if y == 15 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aq | 8192
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(y)
	e = l0 + 944
	J = l0 + 624
	K = l0 + 936
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	t = J + ar<<5
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	L = s + (as - u) + 1
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if at == 22 {
		goto l
	}
	i = s + N + (u ^ -1)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = 0
	au = m.G0
	c = au - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if uint32(L) < uint32(i) {
		goto n
	}
o:
	U = 1
p:
	m.G0 = c + 16
	if U == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	m.StepsLeft = b - 1
	aI = Fn3179(m, aE, aF, aG, aH)
	a = m.M
	b = m.StepsLeft
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = V
	if aI == V {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if aJ != 22 {
		goto q
	}
	x = 0
	m.StepsLeft = b - 1
	aK = Fn2780(m, l0, x, l3, 1, x)
	a = m.M
	b = m.StepsLeft
	if aK == x {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if W != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aM = Fn3341(m, K, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	aa = aN
s:
	if aa&255 != 14 {
		goto t
	}
	m.StepsLeft = b - 1
	aO = Fn3343(m, K, 96, d+14)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto k
	}
a:
	g = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
g:
	B = (l2 - 21) & -7
	goto h
i:
	C = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 279, C, 1)
	a = m.M
	b = m.StepsLeft
	g = C
	goto b
j:
	switch l2 - 18 {
	case 0:
		goto u
	case 1:
		h = l4
		goto c
	default:
	}
	h = 0
c:
	G = 13
	m.StepsLeft = b - 1
	ao = Fn2827(m, l0, l3, d+G, h)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto v
	}
	H = 0
w:
	g = H
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ah | 4096
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aj | 2048
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(o&4 == 0)|o&256 != 0 {
		p = n
		q = f
		goto e
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	if ak&64 != 0 {
		p = n
		q = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o | 65536
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(F)+8))
	p = F
	q = al
e:
	r = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+33)))
	if am&2 == r {
		h = r
		goto c
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(an)
	h = r
	goto c
v:
	H = G
	goto w
q:
	g = 1
	goto b
l:
	i = s + (N - u) - 2
	goto m
n:
	j = L
	O = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = j + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= k {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3266(m, c, k, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB == 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aD = Fn3267(m, e, aC)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto f
	}
A:
	U = 0
	goto p
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(S) < uint32(T) {
		j = S
		O = T
		goto x
	}
	goto o
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if k != 13 {
		l = k
		goto d
	}
	w = 10
	if uint32(O) <= uint32(v) {
		l = w
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av != 10 {
		l = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 2
	l = w
d:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P == aw {
		goto B
	}
	Q = P
C:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(az+Q<<(uint(R)%32)))) = uint16(l)
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA + R
	goto f
B:
	m.StepsLeft = b - 1
	ax = Fn2167(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = ay
	goto C
r:
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = W - X
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Y = (aL + X) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(J+Y<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(Z)
	aa = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 288, 0, 1)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
}
func Fn2949(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aC, k, x, aD, aE, aF, aG, O, l, y, aH, c, aI, z, P int32
	var n, aJ, Q, R, S, f, aK, aL, A, T, aM, B, U, V, aN, aO int32
	var aP, W, aQ, o, aR, X, aS, Y, Z, aa, aT, aU, p, q, aV, C int32
	var aW, d, aX, D, ab, r, aY, ac, ad, ae, g, aZ, a0, E, af, a1 int32
	var F, ag, ah, a2, a3, a4, ai, a5, s, a6, aj, a7, ak, al, am, a8 int32
	var a9, t, ba, bb, bc, bd, G, be, an, bf, ao, bg, h, bh, bi, bj int32
	var bk, ap, H, bl, bm, bn, I, bo, e, bp, J, aq, u, bq, ar, as int32
	var at, i, br, bs, K, au, bt, L, av, aw, bu, bv, bw, ax, bx, v int32
	var by, ay, bz, az, aA, aB, bA, bB, w, j int32
	_, _, _ = aR, a6, by
	N = 0
	aC = m.G0
	k = aC - 16
	m.G0 = k
	x = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+29)))
	if aG&x == N {
		j = x
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	if O == 0 {
		j = x
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	if l == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = m.G0
	c = aH - 16
	m.G0 = c
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aI == 0 {
		goto h
	}
	z = l + 2
	P = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = P + 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aJ != 0 {
		z = z + 2
		P = n
		goto i
	}
	Q = 0
	if n < Q {
		goto j
	}
	R = n
	S = n - 1
k:
	m.StepsLeft = b - 1
	f = Fn1061(m, R<<1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto l
	}
	A = S << 1
	if A != 0 {
		goto m
	}
n:
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(f+A))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aM == T {
		goto o
	}
	B = f + 2
	U = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if aN != 0 {
		B = B + 2
		U = V
		goto p
	}
	m.StepsLeft = b - 1
	Fn5932(m, c+12, c+8, V)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	W = Fn5928(m, O+72)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	m.StepsLeft = b - 1
	aR = Fn5928(m, c+12)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = base.B2i32(aS != o)
	if X == o {
		p = Y
		goto b
	}
	Z = X
	aa = Y
s:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	p = aa
b:
	m.G0 = c + 16
	if p != 0 {
		goto e
	}
	j = 0
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if q == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = m.G0
	d = aW - 16
	m.G0 = d
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if aX == 0 {
		goto t
	}
	D = q + 2
	ab = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ab + 1
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aY != 0 {
		D = D + 2
		ab = r
		goto u
	}
	ac = 0
	if r < ac {
		goto v
	}
	ad = r
	ae = r - 1
w:
	m.StepsLeft = b - 1
	g = Fn1061(m, ad<<1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto x
	}
	E = ae << 1
	if E != 0 {
		goto y
	}
z:
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(g+E))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if a1 == af {
		goto A
	}
	F = g + 2
	ag = 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = ag + 1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if a2 != 0 {
		F = F + 2
		ag = ah
		goto B
	}
	m.StepsLeft = b - 1
	Fn5932(m, d+12, d+8, ah)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a3 == 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ai = Fn5928(m, aV+76)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	m.StepsLeft = b - 1
	a6 = Fn5928(m, d+12)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = base.B2i32(a7 != s)
	if aj == s {
		t = ak
		goto c
	}
	al = aj
	am = ak
E:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	t = am
c:
	m.G0 = d + 16
	if t != 0 {
		goto f
	}
	j = 0
	goto a
j:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+74)) = uint8(aU)
	p = Q
	goto b
h:
	R = 1
	S = 0
	goto k
l:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+73)) = uint8(aL)
	p = 0
	goto b
m:
	base.MemoryCopy(m, f, l, A)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Z = f
	aa = 1
	goto s
q:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+73)) = uint8(aP)
	goto r
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if bd == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	be = *(*int32)(unsafe.Add(a, uint32(G)+76))
	if be != 0 {
		goto F
	}
	ap = G
G:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = m.G0
	e = bo - 16
	m.G0 = e
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if bp == 0 {
		goto H
	}
	J = I + 2
	aq = 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aq + 1
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bq != 0 {
		J = J + 2
		aq = u
		goto I
	}
	ar = 0
	if u < ar {
		goto J
	}
	as = u
	at = u - 1
K:
	m.StepsLeft = b - 1
	i = Fn1061(m, as<<1)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto L
	}
	K = at << 1
	if K != 0 {
		goto M
	}
N:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(i+K))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bt == au {
		goto O
	}
	L = i + 2
	av = 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = av + 1
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bu != 0 {
		L = L + 2
		av = aw
		goto P
	}
	m.StepsLeft = b - 1
	Fn5932(m, e+12, e+8, aw)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bv == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	ax = Fn5928(m, ap+76)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	m.StepsLeft = b - 1
	by = Fn5928(m, e+12)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = base.B2i32(bz != v)
	if ay == v {
		w = az
		goto d
	}
	aA = ay
	aB = az
S:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	w = aB
d:
	m.G0 = e + 16
	if w != 0 {
		goto g
	}
	j = 0
	goto a
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+74)) = uint8(a9)
	t = ac
	goto c
t:
	ad = 1
	ae = 0
	goto w
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ)+73)) = uint8(a0)
	t = 0
	goto c
y:
	base.MemoryCopy(m, g, q, E)
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	al = g
	am = 1
	goto E
C:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+73)) = uint8(a4)
	goto D
g:
	j = 1
	goto a
F:
	an = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if an != 0 {
		goto T
	}
	ao = N
U:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8556374
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	bg = m.G0
	h = bg - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	bh = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bh)
	m.StepsLeft = b - 1
	bi = Fn2743(m, l0, h+4, 71, h+12)
	a = m.M
	b = m.StepsLeft
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if 3 <= uint32(bj) {
		goto V
	}
	m.G0 = h + 16
	if bi == 0 {
		j = 0
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	ap = bk
	goto G
T:
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bf
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+74)) = uint8(bB)
	w = ar
	goto d
H:
	as = 1
	at = 0
	goto K
L:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+73)) = uint8(bs)
	w = 0
	goto d
M:
	base.MemoryCopy(m, i, I, K)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	aA = i
	aB = 1
	goto S
Q:
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+73)) = uint8(bw)
	goto R
}
func Fn2993(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aO, d, b, aP, I, aQ, aR, W, q, aS, aT, aU, aV, aW, aX int32
	var X, Y, aY, aZ, k, a0, Z, a1, a2, a3, a4, a5, a6, r, a7, aa int32
	var a8, l, a9, ba, ab, s, bb, bc, bd, be, bf, bg, bh, bi, J, t int32
	var bj, u, ac, ad, bk, v, ae, af, K, w, ag, ah, bl, ai, bm, aj int32
	var bn, bo, x, bp, bq, br, bs, y, L, ak, bt, bu, N, bv, bw, bx int32
	var al, by, bz, am, bA, O, an, bB, bC, bD, bE, bF, ao, bG, bH, bI int32
	var P, bJ, Q, ap, bK, bL, bM, bN, bO, aq, bP, ar, bQ, bR, bS, R int32
	var bT, bU, bV, as, z, bW, bX, bY, bZ, b0, b1, n, e, i, A, at int32
	var au, b2, b3, b4, b5, b6, b7, av, b8, b9, aw, ca, cb, o, ax, ay int32
	var cc, B, az, aA, S, C, aB, aC, T, f, D, j, E, aD, aE, cd int32
	var ce, cf, cg, ch, ci, aF, cj, ck, aG, cl, cm, p, aH, aI, cn, F int32
	var aJ, aK, U, G, aL, aM, V, h, co, aN, H, cp, cq, cr, cs, ct int32
	g = 0
	aO = m.G0
	d = aO - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	b = d + 8
	aP = m.G0
	I = aP - 16
	m.G0 = I
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aQ != 0 {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aR == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W != 0 {
		goto m
	}
n:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aX)
h:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	aY = Fn2990(m, Y, 154, d+12)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		r = X
		goto b
	}
	m.StepsLeft = c - 1
	aZ = Fn2991(m, Y, I+12)
	a = m.M
	c = m.StepsLeft
	if aZ == 0 {
		r = X
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	Z = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a1 != 0 {
		r = Z
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if a2 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 424
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(k)+424)) = d + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+80))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	r = Z
b:
	m.G0 = I + 16
	if r == 0 {
		h = g
		goto a
	}
	m.StepsLeft = c - 1
	a7 = Fn2994(m, l0, 2)
	a = m.M
	c = m.StepsLeft
	if a7 == 0 {
		h = g
		goto a
	}
	aa = 0
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != 0 {
		goto i
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if ba == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ab != 0 {
		goto p
	}
q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bg)
i:
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	bi = Fn2990(m, bh, 153, d+16)
	a = m.M
	c = m.StepsLeft
	if bi == 0 {
		y = aa
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != -1 {
		goto r
	}
	ai = J
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ai)+184)) = bm
	aj = 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bn != 0 {
		y = aj
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if bo != 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 424
	bp = *(*int32)(unsafe.Add(a, uint32(x)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(x)+424)) = d + 28
	bq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+80))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	y = aj
c:
	m.G0 = l + 16
	if y == 0 {
		h = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = L + 1
	if ak < 0 {
		goto u
	}
	N = l0 + 12
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == bv {
		goto v
	}
	al = ak
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = 231
	*(*uint8)(unsafe.Add(a, uint32(by+L))) = uint8(bz)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bA) < uint32(am) {
		goto x
	}
y:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = O + 1
	if an < 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O == bD {
		goto A
	}
	ao = an
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = 226
	*(*uint8)(unsafe.Add(a, uint32(bG+O))) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	P = bI - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = P
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bJ) < uint32(P) {
		goto C
	}
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = Q + 2
	if ap < 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bM-Q) <= 1 {
		goto F
	}
	aq = ap
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = bP + ar
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = 100
	*(*uint16)(unsafe.Add(a, uint32(bQ+Q))) = uint16(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	R = bS - ar
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = R
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bT) < uint32(R) {
		goto H
	}
I:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bU != 0 {
		goto j
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if bV == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if as != 0 {
		goto J
	}
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(b1)
j:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != -1 {
		goto L
	}
M:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D == -1 {
		goto N
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+20))
	E = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if E != -1 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = j
	aE = j + 5
	if aE < 0 {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+300))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(cg-j) <= 4 {
		goto R
	}
	aF = aE
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aF
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = 151
	*(*uint8)(unsafe.Add(a, uint32(cj+j))) = uint8(ck)
	aG = *(*int32)(unsafe.Add(a, uint32(f)+184))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(cl) < uint32(aG) {
		goto T
	}
U:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(cm+j)+1)) = cf
	p = j
V:
	aH = p - D
	aI = 0
	if base.B2i32(aH < p)^base.B2i32(aI < D) == aI {
		goto W
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if co != 0 {
		goto X
	}
Y:
	m.G0 = d + 48
	m.StepsLeft = c
	return h
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+140))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(aS+aT<<2))) = W
	aU = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+140))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(bb+bc<<2))) = ab
	bd = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(s)+144)) = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto q
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = -1
	m.StepsLeft = c - 1
	bj = Fn2991(m, J, l+12)
	a = m.M
	c = m.StepsLeft
	if bj == 0 {
		y = aa
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ac = u - t
	ad = 0
	if base.B2i32(ac < u)^base.B2i32(ad < t) == ad {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = bl
	goto s
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+16))
	v = t
	ae = ac
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = v + (bk + 1)
	K = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	if K == 0 {
		goto ac
	}
	w = v + K
	if base.B2i32(K < 0) != base.B2i32(w < v) {
		goto Z
	}
	ag = u - w
	ah = 0
	if base.B2i32(ag < u)^base.B2i32(ah < w) == ah {
		v = w
		ae = ag
		goto ad
	}
	goto ab
u:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+74)) = uint8(bu)
	h = g
	goto a
v:
	m.StepsLeft = c - 1
	bw = Fn11124(m, N, 1, 128)
	a = m.M
	c = m.StepsLeft
	if bw == 0 {
		h = g
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = bx + 1
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = am
	goto y
z:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+74)) = uint8(bC)
	h = g
	goto a
A:
	m.StepsLeft = c - 1
	bE = Fn11124(m, N, 1, 128)
	a = m.M
	c = m.StepsLeft
	if bE == 0 {
		h = g
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = bF + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = P
	goto D
E:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+74)) = uint8(bL)
	h = g
	goto a
F:
	m.StepsLeft = c - 1
	bN = Fn11124(m, N, 2, 128)
	a = m.M
	c = m.StepsLeft
	if bN == 0 {
		h = g
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = bO + 2
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = R
	goto I
J:
	z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+140))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+144))
	*(*int32)(unsafe.Add(a, uint32(bW+bX<<2))) = as
	bY = *(*int32)(unsafe.Add(a, uint32(z)+144))
	*(*int32)(unsafe.Add(a, uint32(z)+144)) = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto K
L:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n == -1 {
		goto ae
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if A != -1 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = i
	au = i + 5
	if au < 0 {
		goto ah
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+300))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(b5-i) <= 4 {
		goto ai
	}
	av = au
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = av
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b9 = 151
	*(*uint8)(unsafe.Add(a, uint32(b8+i))) = uint8(b9)
	aw = *(*int32)(unsafe.Add(a, uint32(e)+184))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(ca) < uint32(aw) {
		goto ak
	}
al:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cb+i)+1)) = b4
	o = i
am:
	ax = o - n
	ay = 0
	if base.B2i32(ax < o)^base.B2i32(ay < n) == ay {
		goto an
	}
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if T == 0 {
		h = g
		goto a
	}
	goto M
ae:
	T = 1
	goto f
k:
	T = 0
	goto f
af:
	at = A + 5
	if at < A {
		goto e
	}
	if i == at {
		o = A
		goto am
	}
	goto ag
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b2)+74)) = uint8(b3)
	goto k
ai:
	m.StepsLeft = c - 1
	b6 = Fn2959(m, e+12, 5)
	a = m.M
	c = m.StepsLeft
	if b6 == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = b7 + 5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = aw
	goto al
an:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = n
	az = ax
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = B + (cc + 1)
	S = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	if S == 0 {
		goto ap
	}
	C = B + S
	if base.B2i32(S < 0) != base.B2i32(C < B) {
		goto e
	}
	aB = o - C
	aC = 0
	if base.B2i32(aB < o)^base.B2i32(aC < C) == aC {
		B = C
		az = aB
		goto ao
	}
	goto e
ap:
	T = 1
	goto f
g:
	h = V
	goto a
N:
	V = 1
	goto g
l:
	V = 0
	goto g
O:
	aD = E + 5
	if aD < E {
		goto d
	}
	if j == aD {
		p = E
		goto V
	}
	goto P
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+74)) = uint8(ce)
	goto l
R:
	m.StepsLeft = c - 1
	ch = Fn2959(m, f+12, 5)
	a = m.M
	c = m.StepsLeft
	if ch == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = ci + 5
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = aG
	goto U
W:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	F = D
	aJ = aH
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = F + (cn + 1)
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	if U == 0 {
		goto ar
	}
	G = F + U
	if base.B2i32(U < 0) != base.B2i32(G < F) {
		goto d
	}
	aL = p - G
	aM = 0
	if base.B2i32(aL < p)^base.B2i32(aM < G) == aM {
		F = G
		aJ = aL
		goto aq
	}
	goto d
ar:
	V = 1
	goto g
X:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aN != 0 {
		goto as
	}
at:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	goto Y
as:
	H = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+140))
	cq = *(*int32)(unsafe.Add(a, uint32(H)+144))
	*(*int32)(unsafe.Add(a, uint32(cp+cq<<2))) = aN
	cr = *(*int32)(unsafe.Add(a, uint32(H)+144))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = cr + 1
	goto at
}
func Fn3002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, q, N, aj, i, r, s, t, u, f, ak, O, al, am, g, c int32
	var j, v, an, w, x, ao, ap, aq, ar, as, at, au, av, k, y, aw int32
	var l, h, n, P, z, A, Q, ax, B, R, S, T, U, V, d, e int32
	var ay, W, az, X, aA, Y, aB, Z, aC, aa, aD, ab, aE, ac, aF, ad int32
	var ae, C, aG, D, E, aH, aI, aJ, aK, aL, aM, aN, aO, o, F, aP int32
	var G, H, aQ, I, J, aR, af, ag, ah, aS, ai, p, K int32
	if l1 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == l0+16 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto m
	}
	if 1073741823 < uint32(r) {
		goto g
	}
	s = 1
	t = r << (uint(s) % 32)
	g = i
	c = t | base.B2i32(t != s<<(uint(0-base.I32_clz(t-s))%32))
a:
	m.StepsLeft = b - 1
	j = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if l0+16 == g {
		goto n
	}
	if j == 0 {
		goto o
	}
	G = g
	H = j
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == 0 {
		goto q
	}
	I = H
	J = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aR)
	af = 1
	ag = J + af
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ag) < uint32(ah+aS) {
		I = I + af
		J = ag
		goto r
	}
	ai = ah
s:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	p = H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	K = 1
h:
	m.StepsLeft = b
	return K
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u&1 != 0 {
		goto t
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+74)) = uint8(am)
	m.StepsLeft = b
	return 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = L + l1
	if base.B2i32(uint32(q) < uint32(L))|base.B2i32(1073741823 < uint32(q)) != 0 {
		goto g
	}
	N = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = aj
	c = N << (uint(0-base.I32_clz(q-N)) % 32)
	goto a
l:
	g = i
	c = 128
	goto a
m:
	g = i
	c = 1
	goto a
t:
	f = u & -2
	if f != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return 0
u:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+160))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = ak + O
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = al - O
	goto v
n:
	if j == 0 {
		goto w
	}
	l = g
	h = j
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		p = h
		goto b
	}
	P = n & 7
	if P != 0 {
		goto y
	}
	U = h
	V = l
z:
	if uint32(n) < 8 {
		p = h
		goto b
	}
	d = U
	e = V
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ay)
	W = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+W))))
	*(*uint8)(unsafe.Add(a, uint32(d+W))) = uint8(az)
	X = 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+X))))
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(aA)
	Y = 3
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e+Y))))
	*(*uint8)(unsafe.Add(a, uint32(d+Y))) = uint8(aB)
	Z = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e+Z))))
	*(*uint8)(unsafe.Add(a, uint32(d+Z))) = uint8(aC)
	aa = 5
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+aa))))
	*(*uint8)(unsafe.Add(a, uint32(d+aa))) = uint8(aD)
	ab = 6
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+ab))))
	*(*uint8)(unsafe.Add(a, uint32(d+ab))) = uint8(aE)
	ac = 7
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e+ac))))
	*(*uint8)(unsafe.Add(a, uint32(d+ac))) = uint8(aF)
	ad = 8
	ae = e + ad
	if ae != l+n {
		d = d + ad
		e = ae
		goto A
	}
	p = h
	goto b
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 == 0 {
		goto B
	}
	w = 0
	x = v & -2
	ao = *(*int32)(unsafe.Add(a, uint32(x)+112))
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+968))
	if as != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ao+832)
	a = m.M
	b = m.StepsLeft
	switch w {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
B:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(an)
	m.StepsLeft = b
	return 0
F:
	if y == 0 {
		K = w
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = aw
	h = y
	goto x
i:
	goto F
c:
	y = 0
	goto i
d:
	if k != 0 {
		y = k
		goto i
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, x)
	a = m.M
	b = m.StepsLeft
	goto c
C:
	m.StepsLeft = b - 1
	av = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	k = av
	goto d
E:
	m.StepsLeft = b - 1
	au = Fn1064(m, w, c)
	a = m.M
	b = m.StepsLeft
	k = au
	goto d
D:
	m.StepsLeft = b - 1
	at = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	k = at
	goto d
y:
	z = h
	A = l
	Q = P
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ax)
	B = 1
	R = z + B
	S = A + B
	T = Q - B
	if T != 0 {
		z = R
		A = S
		Q = T
		goto G
	}
	U = R
	V = S
	goto z
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C&1 == 0 {
		goto H
	}
	D = 0
	E = C & -2
	aH = *(*int32)(unsafe.Add(a, uint32(E)+112))
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+968))
	if aL != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, aH+832)
	a = m.M
	b = m.StepsLeft
	switch D {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+73)) = uint8(aG)
	m.StepsLeft = b
	return 0
L:
	if F == 0 {
		K = D
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = aP
	H = F
	goto p
j:
	goto L
e:
	F = 0
	goto j
f:
	if o != 0 {
		F = o
		goto j
	}
	if E == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, E)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	m.StepsLeft = b - 1
	aO = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	o = aO
	goto f
K:
	m.StepsLeft = b - 1
	aN = Fn1064(m, D, c)
	a = m.M
	b = m.StepsLeft
	o = aN
	goto f
J:
	m.StepsLeft = b - 1
	aM = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	o = aM
	goto f
q:
	ai = G
	goto s
}
func Fn3203(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, T, U, V, q, D, W, X, r, s, Y, Z, t, aa int32
	var c, e, f, ab, ac, u, ad, E, v, g, ae, F, G, H, I, af int32
	var w, J, ag, ah, x, ai, aj, y, d, z, A, K, ak, B, L, al int32
	var h, am, C, N, an, O, ao, P, Q, R, ap, aq, ar, as, at, au int32
	var av, aw, ax, i, ay, az, j, aA, aB, k, aC, aD, l, aE int32
	var S int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if uint32(n) < uint32(T) {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G0
	l = aD - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	m.StepsLeft = b - 1
	aE = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aE
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G0
	k = aB - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	m.StepsLeft = b - 1
	aC = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aC
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G0
	j = az - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	m.StepsLeft = b - 1
	aA = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aA
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G0
	i = ax - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	m.StepsLeft = b - 1
	ay = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ay
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(p)+80))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+n*20)+18)))
	if V&4 == 0 {
		goto i
	}
	r = p
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+100))
	if uint32(Y) <= uint32(s) {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)+104))
	t = Z + s*20
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if aa&1 != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+76))
	if uint32(A) <= uint32(y) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)+80))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K+y*20)+18)))
	if ak&4 == 0 {
		goto l
	}
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if au == 14 {
		goto m
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aw)
	m.StepsLeft = b
	return
i:
	q = n - 1
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(D) <= uint32(q) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+q<<2)))))
	r = X
	goto j
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if uint32(ab) <= uint32(c) {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+80))
	u = ac + c*20
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	if ad&4 == 0 {
		x = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+92))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(E) < uint32(v) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ae = base.B2i32(g == -1)
	F = E - v
	if base.B2i32(ae == 0)&base.B2i32(uint32(F) < uint32(g)) != 0 {
		goto b
	}
	if g == -1 {
		goto n
	}
	G = g
o:
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if H != 0 {
		goto p
	}
	I = 4
q:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af&268435455 != s {
		x = c
		goto c
	}
	w = c - 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(J) <= uint32(w) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+w<<3)))
	x = ah
c:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	m.StepsLeft = b
	return
n:
	G = F
	goto o
p:
	I = H + v<<2
	goto q
l:
	B = y - 1
	L = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(L) <= uint32(B) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+68))
	S = *(*int64)(unsafe.Add(a, uint32(al+B<<3)))
	h = base.I32_wrap_i64(S)
	if uint32(A) <= uint32(h) {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(K+h*20)+18)))
	if am&4 == 0 {
		goto r
	}
	P = z
	Q = A
s:
	R = base.I32_wrap_i64(int64(uint64(S) >> 32))
	if uint32(Q) <= uint32(R) {
		goto a
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(P)+80))
	as = *(*int32)(unsafe.Add(a, uint32(ar+R*20)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as & 268435455
	m.StepsLeft = b
	return
r:
	C = h - 1
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(N) <= uint32(C) {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+C<<2)))))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+76))
	P = O
	Q = ao
	goto s
m:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(av)
	m.StepsLeft = b
	return
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var bz uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, d, ai, aj, ak, bB, c, F, bC, bD, al, bE, bF, bG, am, h int32
	var bH, bI, k, bJ, an, bK, ao, ap, aq, bL, ar, as, at, au, av, bM int32
	var bN, bO, bP, bQ, l, aw, bR, bS, ax, bT, n, ay, bU, az, bV, aA int32
	var aB, bW, o, bX, G, bY, bZ, i, b0, g, aC, b1, b2, b3, b4, b5 int32
	var aD, p, b6, H, b7, s, b8, b9, aE, aF, ca, aG, cb, cc, aH, j int32
	var cd, q, ce, aI, cf, aJ, aK, aL, cg, aM, aN, aO, aP, ch, aQ, ci int32
	var cj, ck, e, aR, I, J, cl, K, cm, aS, cn, co, cp, cq, cr, r int32
	var cs, L, ct, t, cu, cv, cw, aT, aU, aV, cx, cy, cz, cA, cB, aW int32
	var f, N, u, aX, cC, aY, aZ, v, cD, a0, a1, a2, a3, O, P, Q int32
	var R, S, cE, T, w, cF, U, V, cG, a4, W, a5, cH, cI, cJ, cK int32
	var a6, cL, a7, cM, a8, a9, cN, cO, ba, cP, cQ, bb, cR, cS, cT, cU int32
	var X, cV, cW, bc, cX, cY, bd, be, cZ, c0, bf, c1, c2, bg, c3, c4 int32
	var c5, c6, Y, c7, c8, bh, c9 int32
	var da, db, bi, Z, x, dc, aa, bj, y, bk, bl, ab, dd, de, df, dg int64
	var dh, di, ac, bm, z, dj, ad, bn, dk, dl, bo, ae, A, dm, af, bp int64
	var B, bq, br, ag, dn, do, bs, dp, bt, dq, dr, bu, C, bv, bw, bx int64
	var ds, dt, du, dv, ah, by, D, E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJ, b1, b5, ca, ce, cm, cn, cr, cA, cB, cF, cV, cX, c7, c9
	bA = m.G0
	d = bA - 96
	m.G0 = d
	ai = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 4294967296
	aj = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aj
	m.StepsLeft = b - 1
	ak = Fn1044(m, ai)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto p
	}
	cM = m.G1
	a8 = 40
	*(*int32)(unsafe.Add(a, uint32(cM+a8))) = ak
	a9 = 8530256
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN+a8)))
	m.StepsLeft = b - 1
	ba = Fn927(m, cO)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, _consts[10]))
	if cP < 0 {
		goto q
	}
	m.StepsLeft = b - 1
	cQ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bb = cQ
r:
	cR = *(*int32)(unsafe.Add(a, _consts[11]))
	cS = *(*int32)(unsafe.Add(a, _consts[12]))
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if cT == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	cU = Fn1018(m, a9)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	cV = Fn985(m, a9, cU, 1, X)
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
s:
	m.StepsLeft = b - 1
	cW = Fn1018(m, ba)
	a = m.M
	b = m.StepsLeft
	bc = 25925896
	m.StepsLeft = b - 1
	cX = Fn985(m, ba, cW, 1, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cS
	*(*int32)(unsafe.Add(a, _consts[11])) = cR
	if base.B2i32(bb == 0) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cY = m.G1
	bd = 40
	*(*int32)(unsafe.Add(a, uint32(cY+bd))) = V
	be = 8530192
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+bd)))
	m.StepsLeft = b - 1
	bf = Fn927(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if c1 < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	c2 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bg = c2
x:
	c3 = *(*int32)(unsafe.Add(a, _consts[11]))
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if c5 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	c6 = Fn1018(m, be)
	a = m.M
	b = m.StepsLeft
	Y = 25925896
	m.StepsLeft = b - 1
	c7 = Fn985(m, be, c6, 1, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, Y)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	c8 = Fn1018(m, bf)
	a = m.M
	b = m.StepsLeft
	bh = 25925896
	m.StepsLeft = b - 1
	c9 = Fn985(m, bf, c8, 1, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = c4
	*(*int32)(unsafe.Add(a, _consts[11])) = c3
	if base.B2i32(bg == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l3 == 0 {
		goto B
	}
C:
	c = l0 + 144
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if F == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+F-1))))
	if bD != 0 {
		goto b
	}
	al = F
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	am = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(bG+al-am))))
	*(*uint8)(unsafe.Add(a, uint32(bE+bF))) = uint8(h)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = bH + am
	bI = m.G0
	k = bI - 16
	m.G0 = k
	m.StepsLeft = b - 1
	bJ = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	if uint32(h) < 127 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+92))
	N = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = u & 128
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = u & 15
	if aY == N {
		P = N
		Q = N
		goto c
	}
	aZ = m.G1
	v = aZ + 52
	cD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cD != a0&1073741823 {
		U = 63
		goto d
	}
	if u&3 != 1 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a1 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a1 - 1
	V = 0
F:
	if V != 0 {
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if cG != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aj != a7 {
		goto I
	}
J:
	m.G0 = d + 96
	m.StepsLeft = b
	return aW
j:
	cB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+3196)), base.Ui32(int32(15)), base.Ui32(int32(99))))
	aW = 1
	goto h
k:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cy&-2 == 2 {
		goto K
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	m.StepsLeft = b - 1
	cA = Fn3478(m, l1, d+76, d+8)
	a = m.M
	b = m.StepsLeft
	goto j
B:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if bB != 2 {
		goto k
	}
	goto C
b:
	bQ = m.G0
	l = bQ - 16
	m.G0 = l
	switch int32(-64) {
	case 0:
		goto L
	case 1:
		i = 128
		goto e
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aw != 0 {
		goto M
	}
	ax = 127
N:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	n = bT
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(n) {
		goto P
	}
	ay = n << 4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[16]))))
	if bU == ax {
		i = n
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[17]))))
	if az != 127 {
		n = az
		goto O
	}
	m.StepsLeft = b - 1
	bV = Fn3719(m, 2)
	a = m.M
	b = m.StepsLeft
	aA = 66
	aB = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aB == 0 {
		G = aA
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(bW+aB-1))))
	if base.B2i32(o == 0)|base.B2i32(o == 127) != 0 {
		G = aA
		goto l
	}
	if 127 <= uint32(o) {
		goto Q
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(o<<4)+uint32(_consts[18]))))
	G = bX
l:
	m.StepsLeft = b - 1
	bY = Fn3719(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	m.StepsLeft = b - 1
	bZ = Fn10873(m, 8451942, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bZ
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	bO = 128
	*(*uint8)(unsafe.Add(a, uint32(bM+bN))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = bP + 1
	goto b
S:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if av != 0 {
		al = av
		goto D
	}
	goto R
T:
	au = 0
	m.StepsLeft = b - 1
	Fn10874(m, au, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	at = 0
	m.StepsLeft = b - 1
	Fn10874(m, at, at)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	da = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	db = *(*int64)(unsafe.Add(a, uint32(k)))
	bi = da + db*1000000000
	an = c - -64 + h<<3
	Z = *(*int64)(unsafe.Add(a, uint32(an)))
	if uint64(bi) < uint64(Z) {
		goto V
	}
	x = bi
W:
	if h != 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = x
	ap = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ap == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ap - 1
	dc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = dc
Y:
	bj = 9223372036854775807
	y = x - aa
	if uint64(bj) <= uint64(y) {
		goto Z
	}
	bk = y
aa:
	if 0 < y {
		goto ab
	}
	bl = y
ac:
	if uint64(aa) < uint64(x) {
		goto ad
	}
	ab = bl
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aq != 0 {
		goto af
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	as = c + h<<3
	de = *(*int64)(unsafe.Add(a, uint32(as)+1104))
	*(*int64)(unsafe.Add(a, uint32(as)+1104)) = de + ab
	m.G0 = k + 16
	goto S
V:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bK)
	x = Z
	goto W
X:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ao == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ao - 1
	aa = Z
	goto Y
Z:
	bk = bj
	goto aa
ab:
	bl = int64(-9223372036854775807 - 1)
	goto ac
ad:
	ab = bk
	goto ae
af:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = bL + aq*2176 + h<<3 - 2072
	dd = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = dd + ab
	goto ag
ah:
	b0 = m.G0
	g = b0 - 16
	m.G0 = g
	aC = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aC == 0 {
		goto ai
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aC-1))))
	m.StepsLeft = b - 1
	b5 = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	dh = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	di = *(*int64)(unsafe.Add(a, uint32(g)))
	ac = dh + di*1000000000
	aD = 127
	p = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b4 == aD {
		goto aj
	}
	if p == 0 {
		aE = aD
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b6+p-1))))
	if 127 <= uint32(H) {
		aE = H
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(c - -64 + H<<3)))
	if uint64(bm) <= uint64(ac) {
		goto ak
	}
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(b7)
	s = p
	z = bm
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(b8+s))) = uint8(i)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b9 + 1
	if 127 <= uint32(i) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c+i<<3)+64)) = z
	m.G0 = g + 16
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if aF != 0 {
		goto am
	}
	ad = dj
an:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad
	bn = base.I64_extend_i32_u(base.B2i32(aF == 0))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bn
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bn
	m.StepsLeft = b - 1
	ca = Fn3478(m, l1, d+76, d+24)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aG != 0 {
		goto ao
	}
	aH = 127
ap:
	j = aH & 255
	cd = m.G0
	q = cd - 16
	m.G0 = q
	m.StepsLeft = b - 1
	ce = Fn914(m, 25349928, q)
	a = m.M
	b = m.StepsLeft
	if uint32(j) < 127 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn10874(m, j, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = l + 16
	goto ah
L:
	i = 127
	goto e
M:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+aw-1))))
	ax = bS
	goto N
Q:
	m.StepsLeft = b - 1
	Fn10874(m, o, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn10874(m, i, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn10874(m, aE, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	b1 = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	df = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	dg = *(*int64)(unsafe.Add(a, uint32(g)))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	s = b2
	z = df + dg*1000000000
	goto f
aj:
	s = p
	z = ac
	goto f
ak:
	s = p
	z = ac
	goto f
am:
	ad = 0
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+aG-1))))
	aH = cc
	goto ap
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ch != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if aQ == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+aQ-1))))
	if cj != 128 {
		goto a
	}
	ck = m.G0
	e = ck - 16
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aR != 0 {
		goto as
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn10874(m, aU, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aP = 0
	m.StepsLeft = b - 1
	Fn10874(m, aP, aP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aO = 0
	m.StepsLeft = b - 1
	Fn10874(m, aO, aO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dk = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	dl = *(*int64)(unsafe.Add(a, uint32(q)))
	bo = dk + dl*1000000000
	aI = c - -64 + j<<3
	ae = *(*int64)(unsafe.Add(a, uint32(aI)))
	if uint64(bo) < uint64(ae) {
		goto av
	}
	A = bo
aw:
	if j != 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = A
	aK = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aK == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aK - 1
	dm = *(*int64)(unsafe.Add(a, uint32(c)+64))
	af = dm
ay:
	bp = 9223372036854775807
	B = A - af
	if uint64(bp) <= uint64(B) {
		goto az
	}
	bq = B
aA:
	if 0 < B {
		goto aB
	}
	br = B
aC:
	if uint64(af) < uint64(A) {
		goto aD
	}
	ag = br
aE:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aL != 0 {
		goto aF
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(aI))) = 0
	aN = c + j<<3
	do = *(*int64)(unsafe.Add(a, uint32(aN)+1104))
	*(*int64)(unsafe.Add(a, uint32(aN)+1104)) = do + ag
	m.G0 = q + 16
	goto ar
av:
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(cf)
	A = ae
	goto aw
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aJ == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aJ - 1
	af = ae
	goto ay
az:
	bq = bp
	goto aA
aB:
	br = int64(-9223372036854775807 - 1)
	goto aC
aD:
	ag = bq
	goto aE
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = cg + aL*2176 + j<<3 - 2072
	dn = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = dn + ag
	goto aG
a:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if cx == 2 {
		goto j
	}
	goto k
n:
	m.StepsLeft = b - 1
	Fn10874(m, aV, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	I = aR - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = I
	if I == 0 {
		goto o
	}
	J = I
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(cl+J-1))))
	if uint32((K-127)&255) < 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = J - 1
	if K != 0 {
		goto aI
	}
	bs = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	cm = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	dp = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	bt = 9223372036854775807
	dq = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	dr = *(*int64)(unsafe.Add(a, uint32(e)))
	bu = dq + dr*1000000000
	C = bu - bs
	if uint64(bt) <= uint64(C) {
		goto aJ
	}
	bv = C
aK:
	if 0 < C {
		goto aL
	}
	bw = C
aM:
	if uint64(bs) < uint64(bu) {
		goto aN
	}
	bx = bw
aO:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = dp + bx
	aS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aS == 0 {
		goto aP
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp+aS-1))))
	m.StepsLeft = b - 1
	cr = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	du = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	dv = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = du + dv*1000000000
	r = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cq == 127 {
		goto aQ
	}
	if r == 0 {
		goto aR
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(cs+r-1))))
	if 127 <= uint32(L) {
		aV = L
		goto n
	}
	by = *(*int64)(unsafe.Add(a, uint32(c - -64 + L<<3)))
	if uint64(by) <= uint64(ah) {
		goto aS
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(ct)
	t = r
	D = by
g:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(cu+t))) = uint8(cv)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
	cw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cw + 1
aT:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aT != 0 {
		J = aT
		goto aH
	}
o:
	m.G0 = e + 16
	goto a
aI:
	m.StepsLeft = b - 1
	Fn3730(m, c, K)
	a = m.M
	b = m.StepsLeft
	goto aT
aJ:
	bv = bt
	goto aK
aL:
	bw = int64(-9223372036854775807 - 1)
	goto aM
aN:
	bx = bv
	goto aO
aP:
	m.StepsLeft = b - 1
	cn = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	ds = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	dt = *(*int64)(unsafe.Add(a, uint32(e)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	t = co
	D = ds + dt*1000000000
	goto g
aQ:
	t = r
	D = ah
	goto g
aR:
	aV = 127
	goto n
aS:
	t = r
	D = ah
	goto g
K:
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+3292)) = uint8(cz)
	aW = 0
	goto h
d:
	V = U
	goto F
c:
	R = f + 4
aU:
	bz++
	if bz&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	cE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(S), base.Ui32(P)))
	if S != cE {
		goto aU
	}
	T = 0
	if base.B2i32(aY == T)|base.B2i32(aX == T) == T {
		goto aV
	}
aW:
	w = 0
	if base.B2i32(cC == w)&base.B2i32(w <= S) != 0 {
		U = w
		goto d
	}
	cF = base.AtomicNotify(m, R, int32(0), int32(1))
	U = w
	goto d
i:
	if aX != 0 {
		goto aX
	}
aY:
	a2 = a0 << 1 & (u << 29) >> 31 & 2147483647
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a3))) = O
	if O == aZ+124 {
		P = a2
		Q = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O-4))) = a3
	P = a2
	Q = v
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = f + 16
	goto aY
aV:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = 0
	goto aW
G:
	a4 = 0
	W = a4
	a5 = a4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+W)))
	cJ = *(*int32)(unsafe.Add(a, _consts[19]))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+324))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32))(m, cI)
	a = m.M
	b = m.StepsLeft
	a6 = a5 + 1
	cL = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if uint32(a6) < uint32(cL) {
		W = W + 4
		a5 = a6
		goto aZ
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto J
q:
	bb = 0
	goto r
t:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto u
w:
	bg = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cQ, l, u, aI, cR, I, aJ, cS, aK, aL, aM, cT, J, aN, cU, aO int32
	var aP, e, cV, v, aQ, K, aR, w, aS, aT, aU, aV, L, aW, aX, aY int32
	var cW, aZ, a0, a1, a2, a3, N, O, P, a4, cX, a5, a6, a7, Q, R int32
	var a8, cY, cZ, a9, ba, c0, c1, x, c2, bb, c3, t, h, c4, c5, c6 int32
	var c7, bc, bd, c8, be, bf, S, i, c9, da, T, db, dc, dd, bg, bh int32
	var de, U, df, dg, dh, bi, y, di, bj, V, bk, W, bl, X, bm, dj int32
	var bn, bo, bp, bq, f, dk, n, dl, dm, dn, do, dp, dq, dr, br, ds int32
	var dt, du, dv, dw, Y, dx, dy, c, bs, bt, dz, bu, dA, bv, Z, aa int32
	var bw, ab, bx, by, dB, dC, bz, bA, bB, bC, bD, ac, bE, bF, z, bG int32
	var bH, A, ad, bI, bJ, ae, bK, bL, bM, af, bN, ag, ah, ai, dD, bO int32
	var bP, bQ, bR, bS, dE, bT, bU, dF, dG, bV, dH, bW, dI, bX, dJ, dK int32
	var dL, dM, dN, aj, bY, dO, dP, dQ, ak, dR, dS, dT, o, al, dU, B int32
	var dV, dW, bZ, dX, b0, C, dY, b1, b2, dZ, d0, d1, d2, d3, d4, am int32
	var D, E, d5, j, d6, d7, d8, d9, b3, b4, ea, b5, b6, an, k, eb int32
	var ec, ao, ed, ee, ef, b7, b8, eg, ap, eh, ei, ej, b9, F, ek, ca int32
	var aq, cb, ar, cc, as, cd, el, ce, cf, cg, ch, g, em, p, en, eo int32
	var ep, eq, er, es, et, ci, eu, ev, ew, ex, ey, at, ez, eA, d, cj int32
	var ck, eB, cl, eC, cm, au, av, cn, aw, co, cp, eD, eE, cq, cr, cs int32
	var ct, cu, ax, cv, cw, G, cx, cy, H, ay, cz, cA, az, cB, cC, cD int32
	var aA, cE, aB, aC, aD, eF, cF, cG, cH, cI, cJ, eG, cK, cL, eH, eI int32
	var cM, eJ, cN, eK, cO, eL, eM, eN, eO, eP, aE, cP, eQ, eR, eS, aF int32
	var eT, eU, s, eV, q, aG, eW, eX, r, aH, eY int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c2, c4, c5, c6, di, ds, dx, dR, d6, d7, d8, ek, eu, ez, eT
	cQ = m.G0
	l = cQ - 16
	m.G0 = l
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aI != 0 {
		goto o
	}
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aM != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	e = l0 + 112
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cV == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = -2
	K = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aR = K * -480352335
	if uint32(aR) <= 1 {
		goto s
	}
	w = aR & aQ
t:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aT = int32(uint32(w) >> (uint(aS) % 32))
	aU = aT << 2
	aV = v + aU
	L = *(*int32)(unsafe.Add(a, uint32(aV)))
	if L == 0 {
		goto c
	}
	aW = 32 - aS
	if v != 0 {
		goto u
	}
	aX = 0
v:
	aY = v + aX<<2
	if w == L&-2 {
		goto w
	}
x:
	aZ = -1
	a0 = int32(int64(aZ<<(uint(aW)%32)) ^ int64(aZ))
	a1 = a0 & (aT + 1)
	a2 = v + a1<<2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto c
	}
	N = 2
	O = a3
	P = a1
	a4 = a2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == O&-2 {
		goto z
	}
A:
	a5 = (N + P) & a0
	a6 = v + a5<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		N = N + 1
		O = a7
		P = a5
		a4 = a6
		goto y
	}
c:
	bb = l2 & -1048576
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c3 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	c = l0 + 40
	bs = l + 8
	bt = 0
	dz = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = 32 - bv
	aa = int32(1) << (uint(Z) % 32)
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bw != 0 {
		goto C
	}
	ab = bt
D:
	if uint32(int32(uint32(ab*3)>>2)) <= uint32(bu+dA) {
		goto E
	}
	bB = bv
	bC = Z
	bD = aa
	ac = bw
F:
	bE = -2
	bF = dz * -480352335
	if uint32(bF) <= 1 {
		goto G
	}
	z = bF & bE
H:
	bG = int32(uint32(z) >> (uint(bB) % 32))
	bH = 2
	A = ac + bG<<(uint(bH)%32)
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(ad) < uint32(bH) {
		goto I
	}
	bJ = -1
	ae = 1
	bK = A
	bL = bG
	bM = ad
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM | af
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = (ae + bL) & int32(int64(bJ<<(uint(bC)%32))^int64(bJ))
	ah = bN + ag<<2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(af) < uint32(ai) {
		ae = ae + af
		bK = ah
		bL = ag
		bM = ai
		goto J
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bO = 2
	bP = ah
	bQ = ai
	bR = bN + int32(1)<<(uint(32-dD)%32)<<(uint(bO)%32) + ag<<(uint(bO)%32)
K:
	bS = 1
	if bQ == bS {
		goto L
	}
	bU = z
M:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bU
	dF = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dG + 1
	bV = bS
N:
	if bV != 0 {
		goto O
	}
	dT = m.G0
	o = dT - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8470436
	al = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, al, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	dU = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, dU, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = al
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eX = m.G0
	r = eX - 1056
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8470436
	aH = r + 32
	m.StepsLeft = b - 1
	Fn3720(m, aH, 8452071, r+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	eY = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, eY, 8631474, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aH
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eV = m.G0
	q = eV - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8470476
	aG = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, aG, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	eW = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, eW, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aG
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return s
h:
	B = l2 & -1048576
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if dV == 0 {
		goto R
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2-8)))
	bZ = dW & -4
S:
	dX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.StepsLeft = b - 1
	b0 = Fn1061(m, l4)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto T
	}
	E = b0
U:
	if l3 != 0 {
		goto V
	}
W:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d5 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	d = l0 + 40
	cj = l + 12
	ck = 0
	eB = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = 32 - cm
	av = int32(1) << (uint(au) % 32)
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != 0 {
		goto Y
	}
	aw = ck
Z:
	if uint32(int32(uint32(aw*3)>>2)) <= uint32(cl+eC) {
		goto aa
	}
	cs = cm
	ct = au
	cu = av
	ax = cn
ab:
	cv = -2
	cw = eB * -480352335
	if uint32(cw) <= 1 {
		goto ac
	}
	G = cw & cv
ad:
	cx = int32(uint32(G) >> (uint(cs) % 32))
	cy = 2
	H = ax + cx<<(uint(cy)%32)
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(ay) < uint32(cy) {
		goto ae
	}
	cA = -1
	az = 1
	cB = H
	cC = cx
	cD = ay
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD | aA
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = (az + cC) & int32(int64(cA<<(uint(ct)%32))^int64(cA))
	aC = cE + aB<<2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(aA) < uint32(aD) {
		az = az + aA
		cB = aC
		cC = aB
		cD = aD
		goto af
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cF = 2
	cG = aC
	cH = aD
	cI = cE + int32(1)<<(uint(32-eF)%32)<<(uint(cF)%32) + aB<<(uint(cF)%32)
ag:
	cJ = 1
	if cH == cJ {
		goto ah
	}
	cL = G
ai:
	*(*int32)(unsafe.Add(a, uint32(cG))) = cL
	eH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eI + 1
	cM = cJ
aj:
	if cM == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cN = eJ + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cN
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(cN) <= uint32(eK<<3) {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	eL = *(*int32)(unsafe.Add(a, uint32(cO)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+968))
	if eM == 3 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if eN != 99 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = eP - 1
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(cP) <= uint32(aE) {
		goto ak
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+aE<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = eR - -1048576
	eS = *(*int32)(unsafe.Add(a, uint32(cO)))
	aF = *(*int32)(unsafe.Add(a, uint32(eS)+68))
	eT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aF)+1260)), base.Ui32(int32(1))))
	eU = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aF)+1276)), uint32(eU))
	m.StepsLeft = b - 1
	Fn7353(m, aF)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	s = 1
	goto b
o:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = cR
	aJ = aI << 2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(u-cS) <= 1048575 {
		goto h
	}
	aK = 4
	aL = aJ - aK
	if aL != 0 {
		I = I + aK
		aJ = aL
		goto al
	}
	goto p
q:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = cT
	aN = aM << 2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(u-cU) <= 1048575 {
		goto h
	}
	aO = 4
	aP = aN - aO
	if aP != 0 {
		J = J + aO
		aN = aP
		goto am
	}
	goto r
s:
	w = aQ
	goto t
u:
	aX = int32(1) << (uint(aW) % 32)
	goto v
i:
	if uint32(Q) < 2 {
		goto c
	}
	if Q&1 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
ao:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = 1
	ba = cZ - a9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1 != 0 {
		goto ap
	}
	x = 0
aq:
	if base.B2i32(uint32(x) < 5)|base.B2i32(uint32(int32(uint32(x)>>2)) < uint32(ba)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c2 = Fn1135(m, e, int32(uint32(x)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
w:
	cW = *(*int32)(unsafe.Add(a, uint32(aU+aY)))
	if cW == K {
		Q = L
		R = aV
		goto i
	}
	goto x
z:
	cX = *(*int32)(unsafe.Add(a, uint32(aY+P<<2)))
	if cX == K {
		Q = O
		R = a4
		goto i
	}
	goto A
an:
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	cY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cY + a8
	goto ao
ap:
	x = a9 << (uint(32-c0) % 32)
	goto aq
B:
	t = 0
	if l4 == t {
		s = t
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	c4 = 48
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	c6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(l4)))
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(c7) < uint32(bc) {
		s = t
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+968))
	if c8 != 0 {
		s = t
		goto b
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if bf == -1 {
		goto ar
	}
	S = bf
as:
	if uint32(be) < uint32(S) {
		s = t
		goto b
	}
	i = bd + 832
	c9 = 5
	da = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(da+172)))
	db = *(*int32)(unsafe.Add(a, uint32(T)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+968))
	if dc != 0 {
		goto d
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2349)) = uint16(bg)
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2348)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(i)+2351)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(i)+2340)) = base.I64_extend_i32_u(be) | base.I64_extend_i32_u(S)<<32
	if dd == bh {
		goto at
	}
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2316)) = uint8(du)
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if dv != 99 {
		goto d
	}
au:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+3196)), uint32(c9))
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(dw)+68))
	dx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Y)+1260)), base.Ui32(int32(2))))
	dy = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y)+1276)), uint32(dy))
	m.StepsLeft = b - 1
	Fn7353(m, Y)
	a = m.M
	b = m.StepsLeft
d:
	s = t
	goto b
ar:
	S = bc
	goto as
at:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(de)+68))
	if U != T {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)+112))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+968))
	if dg&-2 == 2 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(U)+112))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(dh)+3668)) = uint8(bi)
	y = *(*int32)(unsafe.Add(a, uint32(U)+112))
	di = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+944))
	if bj == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+940))
	bk = bj << 2
	W = bk - 4
	bl = 28
	if W&bl != bl {
		goto av
	}
	bq = V
aw:
	if uint32(W) < 28 {
		goto k
	}
	f = bq
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(dk)+2316)) = uint8(n)
	dl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(dl)+2316)) = uint8(n)
	dm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(dm)+2316)) = uint8(n)
	dn = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(dn)+2316)) = uint8(n)
	do = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(do)+2316)) = uint8(n)
	dp = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(dp)+2316)) = uint8(n)
	dq = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(dq)+2316)) = uint8(n)
	dr = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(dr)+2316)) = uint8(n)
	br = f + 32
	if br != V+bk {
		f = br
		goto ax
	}
k:
	ds = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(int32(1))))
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if dt == 99 {
		goto au
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
av:
	X = V
	bm = 0 - (int32(uint32(W)>>2)+1)&7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(dj)+2316)) = uint8(bn)
	bo = X + 4
	bp = bm + bn
	if bp != 0 {
		X = bo
		bm = bp
		goto ay
	}
	bq = bo
	goto aw
C:
	ab = aa
	goto D
E:
	bx = 2
	if uint32(bu) < uint32(int32(uint32(ab)>>(uint(bx)%32))) {
		goto az
	}
	by = aa
aA:
	m.StepsLeft = b - 1
	dB = Fn1135(m, c, by)
	a = m.M
	b = m.StepsLeft
	if dB == 2 {
		bV = bt
		goto N
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bA = 32 - bz
	bB = bz
	bC = bA
	bD = int32(1) << (uint(bA) % 32)
	ac = dC
	goto F
az:
	by = bx << (uint(Z) % 32)
	goto aA
G:
	z = bE
	goto H
I:
	if ac != 0 {
		goto aB
	}
	bI = 0
aC:
	bP = A
	bQ = ad
	bR = A + bI<<2
	goto K
aB:
	bI = bD
	goto aC
L:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dE - bT
	bU = z | bT
	goto M
O:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bW = dH + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bW
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(dI<<3) < uint32(bW) {
		goto aD
	}
aE:
	s = 0
	goto b
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	dJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+968))
	if dK == 3 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if dL != 99 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = dN - 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bY) <= uint32(aj) {
		goto aF
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+aj<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = dP - -1048576
	dQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	ak = *(*int32)(unsafe.Add(a, uint32(dQ)+68))
	dR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ak)+1260)), base.Ui32(int32(1))))
	dS = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak)+1276)), uint32(dS))
	m.StepsLeft = b - 1
	Fn7353(m, ak)
	a = m.M
	b = m.StepsLeft
l:
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn10874(m, aj, bY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bZ = B + 32
	goto S
T:
	C = 0
	dY = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dY+172)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	if b1 != dZ {
		am = C
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)+112))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+968))
	if d1 != 0 {
		am = C
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, b2+832)
	a = m.M
	b = m.StepsLeft
	switch C {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if D == 0 {
		goto Q
	}
	E = D
	goto U
e:
	D = am
	goto f
aG:
	m.StepsLeft = b - 1
	d4 = Fn1061(m, l4)
	a = m.M
	b = m.StepsLeft
	am = d4
	goto e
aI:
	m.StepsLeft = b - 1
	d3 = Fn1064(m, C, l4)
	a = m.M
	b = m.StepsLeft
	D = d3
	goto f
aH:
	m.StepsLeft = b - 1
	d2 = Fn1063(m, l4, 1)
	a = m.M
	b = m.StepsLeft
	D = d2
	goto f
V:
	base.MemoryCopy(m, E, u, l3)
	goto W
X:
	if l4 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)+32))
	d6 = 48
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	d8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(l4)))
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(d9) < uint32(b3) {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	ea = *(*int32)(unsafe.Add(a, uint32(b4)+968))
	if ea != 0 {
		goto a
	}
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if b6 == -1 {
		goto aJ
	}
	an = b6
aK:
	if uint32(b5) < uint32(an) {
		goto a
	}
	k = b4 + 832
	eb = 5
	ec = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ec+172)))
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+968))
	if ee != 0 {
		goto g
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	b7 = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(b7)
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(b5) | base.I64_extend_i32_u(an)<<32
	if ef == b8 {
		goto aL
	}
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(ew)
	ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if ex != 99 {
		goto g
	}
aM:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(eb))
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(ey)+68))
	ez = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(at)+1260)), base.Ui32(int32(2))))
	eA = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(at)+1276)), uint32(eA))
	m.StepsLeft = b - 1
	Fn7353(m, at)
	a = m.M
	b = m.StepsLeft
g:
	goto a
aJ:
	an = b3
	goto aK
aL:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(eg)+68))
	if ap != ao {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+968))
	if ei&-2 == 2 {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(ej)+3668)) = uint8(b9)
	F = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	ek = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(F)+4020)), base.Ui32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+944))
	if ca == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+940))
	cb = ca << 2
	ar = cb - 4
	cc = 28
	if ar&cc != cc {
		goto aN
	}
	ch = aq
aO:
	if uint32(ar) < 28 {
		goto n
	}
	g = ch
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(em)+2316)) = uint8(p)
	en = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(en)+2316)) = uint8(p)
	eo = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(eo)+2316)) = uint8(p)
	ep = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(ep)+2316)) = uint8(p)
	eq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(eq)+2316)) = uint8(p)
	er = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(er)+2316)) = uint8(p)
	es = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(es)+2316)) = uint8(p)
	et = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(et)+2316)) = uint8(p)
	ci = g + 32
	if ci != aq+cb {
		g = ci
		goto aP
	}
n:
	eu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F)+4020)), base.Ui32(int32(1))))
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if ev == 99 {
		goto aM
	}
	goto g
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	as = aq
	cd = 0 - (int32(uint32(ar)>>2)+1)&7
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(el)+2316)) = uint8(ce)
	cf = as + 4
	cg = cd + ce
	if cg != 0 {
		as = cf
		cd = cg
		goto aQ
	}
	ch = cf
	goto aO
Y:
	aw = av
	goto Z
aa:
	co = 2
	if uint32(cl) < uint32(int32(uint32(aw)>>(uint(co)%32))) {
		goto aR
	}
	cp = av
aS:
	m.StepsLeft = b - 1
	eD = Fn1135(m, d, cp)
	a = m.M
	b = m.StepsLeft
	if eD == 2 {
		cM = ck
		goto aj
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cr = 32 - cq
	cs = cq
	ct = cr
	cu = int32(1) << (uint(cr) % 32)
	ax = eE
	goto ab
aR:
	cp = co << (uint(au) % 32)
	goto aS
ac:
	G = cv
	goto ad
ae:
	if ax != 0 {
		goto aT
	}
	cz = 0
aU:
	cG = H
	cH = ay
	cI = H + cz<<2
	goto ag
aT:
	cz = cu
	goto aU
ah:
	eG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eG - cK
	cL = G | cK
	goto ai
ak:
	m.StepsLeft = b - 1
	Fn10874(m, aE, cP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var aN uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aO, d, w, U, i, x, y, n, z, V, b, aP, f, W, X int32
	var A, Y, B, Z, aa, aQ, ab, ac, C, j, o, p, D, E, ad, q int32
	var ae, aR, aS, af, ag, ah, aT, aU, F, ai, aj, G, H, I, J, ak int32
	var al, am, an, aV, K, ao, r, L, e, ap, aq, s, aW, aX, aY, ar int32
	var as, at, t, aZ, au, N, av, O, aw, a0, a1, P, k, ax, a2, a3 int32
	var a4, ay, a5, az, aA, a6, aB, Q, a7, aC, R, a8, u, g, a9, aD int32
	var aE, ba, bb, bc, bd, be, v, bf, aF, bg, bh, aG, bi, aH, S, bj int32
	var aI, T, bk, h, bl int32
	var bm, aJ, aK, aL, aM, bn, bo, bp, bq int64
	_ = bl
	l = 0
	aO = m.G0
	d = aO - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == l {
		h = l
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[21]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[22]))))
	y = l2 + 4
	n = U
	z = l
	V = l
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if n == b {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aP
i:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[23]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[21]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[23]))))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == B&65535 {
		goto j
	}
	ab = Y
	ac = B
k:
	C = ab
	j = b
	o = ac
	p = W
	D = f
	E = f
l:
	aN++
	if aN&2047 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = C & 65535
	q = b + ad
	ae = q&-1048576 | 64
	aR = 0
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(q)>>6)&16380-256)))))
	af = int32(uint32(q) >> 3)
	if int32(uint32(aS)>>(uint(af)%32))&1 == aR {
		goto m
	}
n:
	F = ad & 4095
	if F != p&65535 {
		goto o
	}
	aj = j
p:
	G = aj
	H = i + F
	I = D + 1
	J = E
q:
	ak = C + A
	al = 65535
	am = ak & al
	if base.B2i32(4095 < uint32(am))|base.B2i32(am != o&al) == 0 {
		goto r
	}
	K = ak
	ao = o
s:
	if K&65535 != 4096 {
		C = K
		j = G
		o = ao
		p = H
		D = I
		E = J
		goto l
	}
	r = G
	L = H
	e = I
	ap = J
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aq&1 != 0 {
		goto u
	}
	ar = aq
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar & -2
	if L&65535 != 4096 {
		goto w
	}
	at = r
x:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	if x == e {
		P = f
		goto b
	}
	t = x - e
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == aZ {
		goto y
	}
	N = 1
	av = int32(uint32(t+N) >> (uint(N) % 32))
	if t&N == 0 {
		P = av
		goto b
	}
	O = y + av<<2
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = b
c:
	if e != 0 {
		u = z
		goto d
	}
	az = z + 1
	if az != 32 {
		u = az
		goto d
	}
	aA = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = y + a6<<1&-4
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if Q != 0 {
		goto A
	}
	R = aA
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(R&-1048576)+32))
	m.StepsLeft = c - 1
	Fn3732(m, w, a8, R)
	a = m.M
	c = m.StepsLeft
	u = aA
d:
	g = e + V
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	aJ = bm - base.I64_extend_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(l4))) = aJ
	if 0 < aJ {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if a9&1 != 0 {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if aD == 1 {
		h = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aE == 0 {
		goto f
	}
	ba = 0
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	if bb == ba {
		goto f
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(bc)
f:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if bd != 0 {
		h = g
		goto a
	}
	if aD == 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != 0 {
		n = aG
		z = u
		V = g
		goto g
	}
	if u == 0 {
		h = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = l2 + bi<<1&-4
	S = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if S == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aI
	T = bj
F:
	bk = *(*int32)(unsafe.Add(a, uint32(T&-1048576)+32))
	m.StepsLeft = c - 1
	Fn3732(m, w, bk, T)
	a = m.M
	c = m.StepsLeft
	h = g
a:
	bl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+2292)), base.Ui32(h)))
	m.G0 = d + 16
	m.StepsLeft = c
	return
G:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto i
b:
	k = y + P<<2
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if ax == 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = b
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = a4
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	goto c
j:
	Z = int32(uint32(B) >> 16)
	aa = A + Z
	if aa&65535 != 4096 {
		aQ = *(*int32)(unsafe.Add(a, uint32(b+Z)))
		ab = aa
		ac = aQ
		goto k
	}
	r = b
	L = W
	e = f
	ap = f
	goto t
J:
	if i != 0 {
		goto K
	}
L:
	G = j
	H = p
	I = D
	J = E + 1
	goto q
m:
	ag = 1
	ah = af&131071 + ag
	aT = 0
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(ah)>>3)&32764-256)))))
	if int32(uint32(aU)>>(uint(ah)%32))&ag == aT {
		goto J
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	ai = F - i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ai)
	aj = ai&65535 + b
	goto p
K:
	base.MemoryFill(m, q, int32(75), i)
	goto L
r:
	an = int32(uint32(o) >> 16)
	aV = *(*int32)(unsafe.Add(a, uint32(b+an)))
	K = A + an
	ao = aV
	goto s
u:
	s = *(*int32)(unsafe.Add(a, uint32(b&-1048576)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+1640))
	*(*int32)(unsafe.Add(a, uint32(s)+1640)) = aW + (e + ap)
	aX = *(*int32)(unsafe.Add(a, uint32(s)+1644))
	*(*int32)(unsafe.Add(a, uint32(s)+1644)) = aX + e
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = aY
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(L)
	as = 4096 - i
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(as)
	at = b + as
	goto x
y:
	au = 1
	P = int32(uint32(t)>>(uint(au)%32)) + au
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	ay = b
	goto I
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aC
	R = a7
	goto B
C:
	be = m.G0
	v = be - 16
	m.G0 = v
	bf = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = c - 1
	aF = Fn918(m, bf, 1, v+8)
	a = m.M
	c = m.StepsLeft
	if aF != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aK = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aL = 1000000000
	aM = base.I64_div_u_s(aK, aL)
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	bn = aK - aM*aL
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(bn)
N:
	m.G0 = v + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if bh != 0 {
		goto G
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	bp = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(bo) <= uint64(bp+bq*1000000000) {
		h = g
		goto a
	}
	goto D
M:
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(bg+40))) = aF
	goto N
E:
	T = 0
	goto F
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, C, p, D, q, E, F, ab, G, H, e, h, i, j, r, s int32
	var I, c, f, ac, t, J, K, k, L, ad, d, u, v, N, ae, af int32
	var ag, O, ah, ai, aj, ak, P, al, am, an, w, x, y, z, Q, R int32
	var S, T, ao, A, U, l, B, n, V, W, o, ap, aq, ar, X, Y int32
	var Z int32
	var aa int64
	_, _, _, _, _ = af, ai, aj, am, an
	g = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[23]))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == q&65535 {
		goto c
	}
	G = D
	H = q
d:
	e = l0
	h = G
	i = H
	j = 32
	r = g
	s = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = h & 65535
	c = l0 + I
	f = c & -1048576
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f|int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&112 != 16 {
		goto a
	}
	if k&920 == 144 {
		goto g
	}
	L = 4
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c+L)))
	d = ad << (uint(int32(uint32(k^-1)>>10)&1) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&4096 != 0 {
		goto i
	}
	if u == 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+32))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if al == 5 {
		goto j
	}
k:
	an = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P)+48)), base.Ui32(d)))
b:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
a:
	aa = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	w = e
	x = j
	y = r
	z = s + 1
l:
	Q = h + p
	R = 65535
	S = Q & R
	if base.B2i32(4095 < uint32(S))|base.B2i32(S != i&R) == 0 {
		goto m
	}
	A = Q
	U = i
n:
	if A&65535 != 4096 {
		e = w
		h = A
		i = U
		j = x
		r = y
		s = z
		goto e
	}
	l = w
	B = x
	n = y
	V = z
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W&1 != 0 {
		goto p
	}
	X = W
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X & -2
	if B&65535 != 4096 {
		goto r
	}
	Z = l
s:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	m.StepsLeft = b
	return n
t:
	l = l0
	B = 32
	n = g
	V = g
	goto o
c:
	E = int32(uint32(q) >> 16)
	F = p + E
	if F&65535 == 4096 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	G = F
	H = ab
	goto d
f:
	t = I & 4095
	if t != j&65535 {
		goto u
	}
	K = e
v:
	w = K
	x = t + 16
	y = r + 1
	z = s
	goto l
u:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(j)
	J = t - 16
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(J)
	K = J&65535 + l0
	goto v
g:
	L = 12
	goto h
i:
	v = u - 8
	N = 1
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v))), base.Ui32(N)))
	if ae == N {
		goto w
	}
x:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ah == 5 {
		goto y
	}
z:
	aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O)+48)), base.Ui32(d)))
	goto a
w:
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O)+56)), base.Ui32(d)))
	goto z
j:
	am = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P)+56)), base.Ui32(d)))
	goto k
m:
	T = int32(uint32(i) >> 16)
	ao = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	A = p + T
	U = ao
	goto n
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+1656))
	*(*int32)(unsafe.Add(a, uint32(o)+1656)) = ap + (n + V)
	aq = *(*int32)(unsafe.Add(a, uint32(o)+1660))
	*(*int32)(unsafe.Add(a, uint32(o)+1660)) = aq + n
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = ar
	goto q
r:
	Y = 4080
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(Y)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(B)
	Z = l0 | Y
	goto s
}
func Fn3762(m *base.Module, l0 int32) {
	var Q uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, c, p, S, d, T, q, y, r, k, U, e, f, V, l int32
	var g, z, h, s, n, t, A, W, B, X, C, D, E, Y, Z, F int32
	var aa, ab, G, i, o, j, ac, H, I, J, ad, K, L, N, ae, u int32
	var af, ag, ah, ai, O, P, aj, v, ak, al, am, w, an, ao int32
	var ap int64
	_, _ = ah, am
	x = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if x == 0 {
		goto e
	}
	R = m.G1
	c = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(R+160)))
	S = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	if d != 0 {
		goto g
	}
	q = 0
h:
	y = q << 2
	r = d + y
	k = r + q<<4
	if d == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(U) {
		l = d
		g = r
		goto a
	}
	e = d + y + 16
	f = d + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(e) {
		l = f
		g = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(V) < 2 {
		e = e + 16
		f = f + 4
		goto j
	}
	l = f
	g = e
a:
	z = 0
	if g != k {
		goto k
	}
	H = z
l:
	I = c + 1712
	J = *(*int32)(unsafe.Add(a, uint32(c)+1724))
	if J == 0 {
		goto m
	}
	L = J << 2
	if 12 <= uint32(L) {
		goto n
	}
	u = 4
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	if af == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	if int32(uint32(u)>>(uint(32-ag)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn2954(m, I, u)
	a = m.M
	b = m.StepsLeft
b:
	if H == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+1724))
	O = ai << 2
	if 12 <= uint32(O) {
		goto p
	}
	v = 4
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	if ak == 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	if int32(uint32(v)>>(uint(32-al)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn2954(m, I, v)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	w = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if w == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+196))
	if an == ao {
		c = w
		goto f
	}
e:
	m.StepsLeft = b
	return
g:
	q = int32(1) << (uint(32-T) % 32)
	goto h
i:
	l = 0
	g = r
	goto a
k:
	h = l
	s = g
	n = z
r:
	Q++
	if Q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	A = t & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if W != 0 {
		i = n
		goto d
	}
	B = A - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(t)>>6)&16380-256)))))
	C = int32(uint32(t) >> 3)
	if int32(uint32(X)>>(uint(C)%32))&1 != 0 {
		i = n
		goto d
	}
	D = 1
	E = C&131071 + D
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(E)>>3)&32764-256)))))
	if int32(uint32(Y)>>(uint(E)%32))&D != 0 {
		i = n
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Z&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+1724))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1724)) = ab - G
	i = G
d:
	o = h + 4
	j = s + 16
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(j) {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ac) < 2 {
		o = o + 4
		j = j + 16
		goto u
	}
v:
	if j != k {
		h = o
		s = j
		n = i
		goto r
	}
	H = i
	goto l
s:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	aa = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	*(*int32)(unsafe.Add(a, uint32(c)+1728)) = aa + F
	goto t
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1728)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+1720)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(c)+1712))
	*(*int64)(unsafe.Add(a, uint32(c)+1712)) = ap&-256 + 286
	goto b
n:
	N = 1
	ae = base.I32_div_u_s(L|2, int32(3))
	u = N << (uint(0-base.I32_clz(ae-N)) % 32)
	goto o
p:
	P = 1
	aj = base.I32_div_u_s(O|2, int32(3))
	v = P << (uint(0-base.I32_clz(aj-P)) % 32)
	goto q
}
func Fn3768(m *base.Module, l0 int32, l1 int32) int32 {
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
	if 536870911 < uint32(l1) {
		t = u
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = Fn1061(m, l1<<3)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		t = u
		goto a
	}
	if l1 == 0 {
		goto b
	}
	v = l1 & 7
	w = l1 << 2
	n = f + w
	if uint32(l1) < 8 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	K = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(K) | aj&-256 + 256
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
	if L != ai {
		j = j + ah
		k = k + ah
		N = ai
		goto k
	}
	goto j
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Q = 32 - P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	af = s
	ag = ab + int32(1)<<(uint(32-ak)%32)<<2 + ad
p:
	*(*int32)(unsafe.Add(a, uint32(af))) = S
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = al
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
func Fn3783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, l, ag, ah, ai, n, D, q, f, aj, ak, j, al, am, an, e int32
	var E, t, F, G, ao, ap, H, aq, ar, as, u, k, at, I, v, J int32
	var au, av, K, aw, o, h, r, L, ax, ay, N, az, aA, O, P, Q int32
	var c, aB, aC, w, aD, aE, R, aF, x, S, T, aG, aH, U, aI, y int32
	var aJ, aK, d, i, p, aL, V, W, z, X, s, aM, aN, aO, aP, aQ int32
	var Y, Z, aR, aa, aS, aT, ab, aU, ac, aV, aW, A, aX, ad, aY, aZ int32
	var ae, a0, B, a1, a2, a3, a4, g, C, a5 int32
	var a6 int64
	af = m.G0
	l = af - 16
	m.G0 = l
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	n = ai & -4
	D = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = (D+1)&16777215 | D&-16777216
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>6)&31)+uint32(_consts[25]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if aj != 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1307)))
	if ak != 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	al = *(*int32)(unsafe.Add(a, uint32(j)+152))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-1048576)+9)))
	if uint32(l1&1048575|am<<20) <= uint32(al) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if an&-536870912 == 1073741824 {
		goto h
	}
	e = q + 1544
i:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	t = E + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	G = t + F
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(G) <= uint32(ao) {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	u = 0
	k = *(*int32)(unsafe.Add(a, uint32(as)+80))
	m.StepsLeft = b - 1
	at = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if at != 99 {
		o = u
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	v = I + 8
	J = F + v
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(au) < uint32(J) {
		o = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(I))) = u | e
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = av + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	if K != 200 {
		o = v
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = e
	o = v
d:
	if o != 0 {
		c = o
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(q+f<<2)+392))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if uint32(r) < uint32(L) {
		goto k
	}
	if r == 0 {
		goto l
	}
	N = h + L
	az = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aA)
m:
	O = h + r
	if O != 0 {
		c = O
		goto a
	}
l:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn3394(m, q+208, f, P)
	a = m.M
	b = m.StepsLeft
	if Q == P {
		goto n
	}
	c = Q
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if aB != 0 {
		goto o
	}
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w + aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE + 1
	if w != 0 {
		goto q
	}
r:
	R = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = aF - 16
	a6 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if a6 == 1 {
		y = R
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	T = S<<3 + 16
	m.StepsLeft = b - 1
	aG = Fn3700(m, l+12, c, T)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		y = R
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	U = aH + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	if S != 0 {
		goto s
	}
t:
	y = T
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aJ + y
	aK = m.G0
	d = aK - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(i == 25516576)|base.B2i32(i == 25516600) != 0 {
		B = 0
		goto e
	}
	p = i - 16
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	W = p - int32(uint32(V)>>18)&16376
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	z = int32(uint32(V) >> 21)
	X = aL + z + 2
	s = X << 3
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 25358736 {
		goto g
	}
	if base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(f)%32))&1 == 0)|base.B2i32(28 <= uint32(f)) != 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[26])))
	if uint32(aP) < uint32(X) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	if s != 0 {
		goto v
	}
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = aQ + z<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	Z = Y - 16
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR | 1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aS != 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	ab = d + 12
	m.StepsLeft = b - 1
	aU = Fn3688(m, aT+776, ab, ab, d+8)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8458847)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a4 = m.G0
	g = a4 - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8572203
	C = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, C, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	a5 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, a5, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = C
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = n
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	if H != 200 {
		c = t
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = e
	c = t
	goto a
k:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	ay = r + ax
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ay)
	goto m
o:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(aC)
	goto p
q:
	base.MemoryCopy(m, c, l1, w)
	goto r
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = U
	goto t
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + a1
	a2 = c | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(a2))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	m.G0 = l + 16
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn6691(m, 8458847)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 16
	goto y
b:
	B = s
	goto e
g:
	ac = 0
	m.StepsLeft = b - 1
	aV = Fn3700(m, d+4, c, s)
	a = m.M
	b = m.StepsLeft
	if aV == ac {
		B = ac
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = aW + z<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 16
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aX & -2
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aY != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	ae = d + 12
	m.StepsLeft = b - 1
	a0 = Fn3688(m, aZ+776, ae, ae, d+8)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto z
	}
	goto b
v:
	base.MemoryCopy(m, c+16, W, s)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	goto b
}
func Fn4048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, j, w, x, y, z, A, c, B, k, C, e, D, i int32
	var f, E, F, l, G, H, I, J, K, L, N, O, n, P, Q, o int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, p, af int32
	var ag, ah, ai, q, r, aj, ak, al, g, am, an, s, ao, ap, aq, t int32
	var h, ar, as, at, au, av, aw, ax, ay int64
	u = m.G0
	d = u - 96
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(j&3 != 2)|j&4 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if z == 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	A = Fn3985(m, l2, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = A
d:
	m.G0 = d + 96
	m.StepsLeft = b
	return t
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	k = 0
	C = m.G0
	e = C - 32
	m.G0 = e
	if base.B2i32(B&144 != k) == k {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 2 {
		goto b
	}
	h = -2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	i = 0
	f = 1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+204))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, i, i, f, f, i)
	a = m.M
	b = m.StepsLeft
	l = e + 24
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+80))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, c, 55296, 56319, l)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+188))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	n = e + 16
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+204))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, f, n, f, f, f)
	a = m.M
	b = m.StepsLeft
	o = e + 8
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+80))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32, int32, int32))(m, c, 56320, 57343, o)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+188))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
e:
	q = 32
	m.G0 = e + q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ak)
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	al = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	g = l2 + q
	as = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ay
	am = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an & -4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, s, l1, d)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(aq == 1)
	goto d
b:
	p = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+172))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, c, p, p)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, c, 1)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn4064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, G, c, h, j, s, H, t, u, I, v, J, k, K, w int32
	var L, N, O, P, Q, R, l, n, S, x, T, y, U, V, W, X int32
	var Y, Z, aa, g, ab, d, i, o, z, ac, A, B, ad, C, ae, p int32
	var af, D, ag, ah, ai, aj, ak, al, q, r, am, E, an, F, ao, ap int32
	e = m.G0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(G)+24))
	h = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(s) <= uint32(j) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(e) <= uint32(H) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if w&3 != 0 {
		goto c
	}
	L = w | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, f, l0)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	Q = P&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(Q)
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	x = l | S&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(x)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	y = (l|T)&8 | x&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(y)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	V = y&239 | (l|U)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	i = *(*int32)(unsafe.Add(a, uint32(d)+104))
	o = i + 1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	z = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if uint32(z) <= uint32(o) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if uint32(e) <= uint32(ac) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if D&3 == 0 {
		goto k
	}
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	E = q | am&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(E)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	F = (q|an)&8 | E&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(F)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	ap = F&239 | (q|ao)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(ap)
	m.G0 = e
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if t != 0 {
		goto m
	}
n:
	k = 1
e:
	if uint32(s) <= uint32(j) {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+92+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	if uint32(K) < uint32(e) {
		goto g
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto c
m:
	u = 2
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	v = *(*int32)(unsafe.Add(a, uint32(I)+568))
	if v == 0 {
		k = u
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)+296))
	if J != v {
		k = u
		goto e
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	goto p
a:
	m.G0 = e
	m.StepsLeft = b
	return
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+19)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(aa)
	goto i
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if A != 0 {
		goto q
	}
r:
	p = 1
f:
	if uint32(z) <= uint32(o) {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+92+p<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	if uint32(af) < uint32(e) {
		goto j
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto a
q:
	B = 2
	ad = *(*int32)(unsafe.Add(a, uint32(d)+112))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+568))
	if C == 0 {
		p = B
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+296))
	if ae != C {
		p = B
		goto f
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	goto t
k:
	ag = D | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, g, l0)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	ak = aj&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ak)
	goto l
}
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, g, bB, af, r, bC, bD, s, A, B, C, bE, bF, D, c, bG int32
	var E, F, bH, ag, G, ah, bI, bJ, ai, aj, H, I, ak, bK, bL, J int32
	var bM, al, K, L, bN, t, bO, bP, am, an, ao, bQ, ap, aq, j, bR int32
	var bS, ar, as, bT, bU, at, N, au, av, aw, bV, bW, O, ax, bX, bY int32
	var ay, az, P, Q, aA, bZ, b0, R, u, aB, b1, aC, S, k, aD, e int32
	var T, l, n, o, d, p, f, U, aE, aF, aG, h, V, W, aH, X int32
	var b2, aI, aJ, aK, Y, aL, aM, i, b3, aN, aO, aP, b4, aQ, aR, b5 int32
	var aS, aT, b6, aU, aV, aW, b7, aX, aY, Z, aa, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, q, a7, a8, a9, ba, ab, bb, bc, bd, v, w, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, x, y, bp, bq, br, bs, ac int32
	var bt, ad, bu, bv, b8, z, bw int32
	var b9, ca, cb, bx, ae, by, cc, cd, ce, cf, cg, bz, ch, ci, cj, ck int64
	var cl, cm int64
	bA = m.G0
	g = bA - 16
	m.G0 = g
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bB&1 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O < ax {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = 1
	az = ax<<(uint(ay)%32) | ay
	m.StepsLeft = b - 1
	P = Fn11164(m, bY, az, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < Q {
		goto j
	}
	R = Q
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R + 1
	*(*int64)(unsafe.Add(a, uint32(P+R<<3))) = l2
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u < 2 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = b1
	S = aB + 8
	k = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int64)(unsafe.Add(a, uint32(S)))
	if uint32(aC+1) < uint32(base.I32_wrap_i64(bx)) {
		goto m
	}
	if k == u {
		goto b
	}
	e = k
	T = k
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l+T<<3)))
	n = base.I32_wrap_i64(int64(uint64(ae) >> 32))
	o = base.I32_wrap_i64(ae)
	d = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = d << 3
	f = d
	U = l - 8 + p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 0
	if f <= aE {
		h = aE
		goto q
	}
	by = *(*int64)(unsafe.Add(a, uint32(U)))
	if uint32(n+1) < uint32(base.I32_wrap_i64(by)) {
		goto r
	}
	aF = 1
	aG = f - aF
	if uint32(o) <= uint32(base.I32_wrap_i64(int64(uint64(by)>>32))+aF) {
		f = aG
		U = U - 8
		goto p
	}
	h = aG + 1
q:
	if d == h {
		goto s
	}
	aY = h << 3
	Z = l + aY
	aa = h + 1
	if d == aa {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p+l-4)))
	if uint32(n) < uint32(a3) {
		goto u
	}
	a4 = n
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(o) < uint32(a5) {
		goto w
	}
	a6 = a5
x:
	if e <= d {
		goto a
	}
	q = e - d
	if d <= h {
		goto y
	}
	bl = 0
	if d+1 != e {
		goto z
	}
	bt = bl
A:
	ad = 3
	bu = bt << (uint(ad) % 32)
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(bv+d<<(uint(ad)%32)+bu)))
	*(*int64)(unsafe.Add(a, uint32(bu+(bv+aa<<(uint(ad)%32))))) = cm
a:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b8+aY))) = base.I64_extend_i32_u(a6) | base.I64_extend_i32_u(a4)<<32
	z = e - d + h + 1
d:
	bw = T + 1
	if bw < u {
		e = z
		T = bw
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(bC) <= 11 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)+4))
	B = (0-A)&7 + A
	C = B + 12
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(bE) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	if B != 0 {
		c = B
		goto C
	}
e:
	m.StepsLeft = b - 1
	bF = Fn2611(m, r, 12)
	a = m.M
	b = m.StepsLeft
	D = bF
D:
	if D == 0 {
		goto E
	}
	c = D
C:
	bG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	E = *(*int32)(unsafe.Add(a, uint32(g+12)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F < E {
		goto F
	}
	ag = 0
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G < ah {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = 1
	aj = ah<<(uint(ai)%32) | ai
	m.StepsLeft = b - 1
	H = Fn11164(m, bJ, aj, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < I {
		goto I
	}
	J = I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	*(*int64)(unsafe.Add(a, uint32(H+J<<3))) = l2
K:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn4080(m, c, bM)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = K & 536870911
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = L + bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bO < t {
		goto L
	}
M:
	if L == 0 {
		goto f
	}
	ap = 0
	if L != 1 {
		goto N
	}
	au = ap
O:
	av = 3
	aw = au << (uint(av) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(aw+al)))
	*(*int64)(unsafe.Add(a, uint32(aw+(bV+bW<<(uint(av)%32))))) = cb
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto c
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	bD = Fn2612(m, r, 12)
	a = m.M
	b = m.StepsLeft
	D = bD
	goto D
F:
	m.StepsLeft = b - 1
	bH = Fn4037(m, bG, E)
	a = m.M
	b = m.StepsLeft
	ag = bH
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(bI+G<<3))) = l2
	goto K
I:
	ak = I << 3
	if ak != 0 {
		goto P
	}
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = bL
	goto J
P:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, H, bK, ak)
	goto Q
L:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	am = Fn11164(m, bP, t, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an <= 0 {
		goto g
	}
	ao = an << 3
	if ao == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, am, bQ, ao)
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto M
N:
	aq = ap
	j = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = 3
	as = j + al
	b9 = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(bR+bS<<(uint(ar)%32)+j))) = b9
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = 8
	ca = *(*int64)(unsafe.Add(a, uint32(as+at)))
	*(*int64)(unsafe.Add(a, uint32(bT+bU<<(uint(ar)%32)+j+at))) = ca
	N = aq + 2
	if K&536870910 != N {
		aq = N
		j = j + 16
		goto R
	}
	if K&1 == 0 {
		goto f
	}
	au = N
	goto O
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + 1
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bX+O<<3))) = l2
	goto c
j:
	aA = Q << 3
	if aA != 0 {
		goto S
	}
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = b0
	goto k
S:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, P, bZ, aA)
	goto T
m:
	aD = k + 1
	if u != aD {
		aC = base.I32_wrap_i64(int64(uint64(bx) >> 32))
		S = S + 8
		k = aD
		goto l
	}
	goto b
r:
	d = f - 1
	goto o
s:
	if d < e {
		goto U
	}
	aX = l
V:
	*(*int64)(unsafe.Add(a, uint32(aX+d<<3))) = ae
	z = e + 1
	goto d
U:
	V = e - d
	W = V & 3
	if W != 0 {
		goto W
	}
	Y = V
X:
	if uint32(d-e) <= 4294967292 {
		goto Y
	}
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = b7
	goto V
W:
	aH = W
	X = e << 3
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = b2 + X
	aJ = 8
	cc = *(*int64)(unsafe.Add(a, uint32(aI-aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = cc
	aK = aH - 1
	if aK != 0 {
		aH = aK
		X = X - aJ
		goto aa
	}
	Y = V - W
	goto X
Y:
	aL = 3
	aM = Y + 4
	i = Y<<(uint(aL)%32) + d<<(uint(aL)%32) - 32
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = b3 + i
	aO = 32
	aP = 24
	cd = *(*int64)(unsafe.Add(a, uint32(aN+aP)))
	*(*int64)(unsafe.Add(a, uint32(aN+aO))) = cd
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = b4 + i
	aR = 16
	ce = *(*int64)(unsafe.Add(a, uint32(aQ+aR)))
	*(*int64)(unsafe.Add(a, uint32(aQ+aP))) = ce
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = b5 + i
	aT = 8
	cf = *(*int64)(unsafe.Add(a, uint32(aS+aT)))
	*(*int64)(unsafe.Add(a, uint32(aS+aR))) = cf
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = b6 + i
	cg = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU+aT))) = cg
	aV = 4
	aW = aM - aV
	if aV < aW {
		aM = aW
		i = i - aO
		goto ab
	}
	goto Z
t:
	bz = *(*int64)(unsafe.Add(a, uint32(Z)))
	aZ = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	if uint32(aZ) < uint32(n) {
		goto ac
	}
	a0 = aZ
ad:
	a1 = base.I32_wrap_i64(bz)
	if uint32(o) < uint32(a1) {
		goto ae
	}
	a2 = a1
af:
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(a0)<<32 | base.I64_extend_i32_u(a2)
	z = e
	goto d
ac:
	a0 = n
	goto ad
ae:
	a2 = o
	goto af
u:
	a4 = a3
	goto v
w:
	a6 = o
	goto x
y:
	if q&1 != 0 {
		goto ag
	}
	ab = q
ah:
	if e == d+1 {
		goto a
	}
	bb = ab << 3
	bc = 0
	if bc < f {
		goto ai
	}
	bd = bc
aj:
	v = bb + bd<<3
	w = bb + p - 8
	be = ab + 2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int64)(unsafe.Add(a, uint32(w+bf)))
	*(*int64)(unsafe.Add(a, uint32(bf+v))) = ci
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = 8
	cj = *(*int64)(unsafe.Add(a, uint32(w+bg-bh)))
	*(*int64)(unsafe.Add(a, uint32(bg+v-bh))) = cj
	bi = 16
	bj = 2
	bk = be - bj
	if bj < bk {
		v = v - bi
		w = w - bi
		be = bk
		goto ak
	}
	goto a
ag:
	a7 = q - 1
	a8 = 3
	a9 = a7 << (uint(a8) % 32)
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(ba+p+a9)))
	*(*int64)(unsafe.Add(a, uint32(a9+(ba+aa<<(uint(a8)%32))))) = ch
	ab = a7
	goto ah
ai:
	bd = f
	goto aj
z:
	bm = 0
	if bm < f {
		goto al
	}
	bn = bm
am:
	bo = bl
	x = bn<<3 + 16
	y = p
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = 8
	ck = *(*int64)(unsafe.Add(a, uint32(bp+y)))
	*(*int64)(unsafe.Add(a, uint32(bp+x-bq))) = ck
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int64)(unsafe.Add(a, uint32(br+y+bq)))
	*(*int64)(unsafe.Add(a, uint32(br+x))) = cl
	bs = 16
	ac = bo + 2
	if q&-2 != ac {
		bo = ac
		x = x + bs
		y = y + bs
		goto an
	}
	if q&1 == 0 {
		goto a
	}
	bt = ac
	goto A
al:
	bn = f
	goto am
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aD, y, aE, aF, z, I, J, K, aG, aH, L, d, aI, r, X int32
	var n, Y, e, Z, N, O, aa, ab, ac, ad, ae, P, af, Q, ag, ah int32
	var ai, aj, ak, al, am, aJ, j, R, aK, k, an, ao, ap, A, s, o int32
	var aL, aq, aM, t, B, aN, C, c, aO, f, D, S, aP, aQ, l, T int32
	var aR, u, aS, aT, ar, g, aU, aV, p, U, E, aW, aX, as, at, h int32
	var V, aY, v, aZ, a0, au, i, a1, a2, q, W, F, a3, av, a4, w int32
	var x int32
	var aw, ax, G, ay, az, a5, aA, aB, a6, aC int64
	H = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(aE) <= 27 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(z)+4))
	J = (0-I)&7 + I
	K = J + 28
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(aG) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = K
	if J != 0 {
		d = J
		goto l
	}
d:
	m.StepsLeft = b - 1
	aH = Fn2611(m, y, 28)
	a = m.M
	b = m.StepsLeft
	L = aH
m:
	if L == 0 {
		goto n
	}
	d = L
l:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(aw)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(int64(uint64(aw)>>32)) & 1073741823
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aI
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto o
	}
	ax = *(*int64)(unsafe.Add(a, uint32(d)+16))
	G = int64(uint64(ax) >> 32)
	n = base.I32_wrap_i64(G)
	if n <= 0 {
		goto p
	}
	Y = base.I32_wrap_i64(ax)
	e = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)+16))
	az = int64(uint64(ay) >> 32)
	if az == G {
		goto q
	}
	ak = base.I32_wrap_i64(az)
	if ak < n {
		goto f
	}
	if n < ak {
		goto g
	}
h:
	w = e
	x = 0
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aq != 0 {
		goto r
	}
	t = d
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = base.B2i32(B == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(aN)
	if B == t {
		goto c
	}
	C = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aO != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D == c {
		goto u
	}
	if D == 0 {
		goto i
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if aX != 0 {
		goto i
	}
	as = D
v:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(B == f))
	*(*uint8)(unsafe.Add(a, uint32(as)+12)) = uint8(at)
	if f != B {
		C = f
		goto t
	}
c:
	av = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a4 + av
	w = d
	x = av
	goto b
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	aA = int64(uint64(a5) >> 32)
	if aA == G {
		goto w
	}
	k = r
	aB = aA
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = base.I32_wrap_i64(aB)
	if n <= an {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if ao != 0 {
		A = ao
		goto j
	}
	s = k
	o = k
	goto a
n:
	aJ = m.G0
	j = aJ - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8398187
	R = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, R, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, aK, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = R
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	aF = Fn2612(m, y, 28)
	a = m.M
	b = m.StepsLeft
	L = aF
	goto m
o:
	X = l1 + 4
	s = X
	o = X
	goto a
z:
	s = e
	o = e
	goto a
f:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am != 0 {
		e = am
		goto e
	}
	goto z
g:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al != 0 {
		e = al
		goto e
	}
	s = e
	o = e + 4
	goto a
q:
	Z = base.I32_wrap_i64(ay)
	N = Y
	O = Z
	aa = n
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if ab != ac {
		goto B
	}
	ad = 4
	ae = aa - 1
	if ae != 0 {
		N = N + ad
		O = O + ad
		aa = ae
		goto A
	}
C:
	P = Y
	af = n
	Q = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if ag != ah {
		goto E
	}
	ai = 4
	aj = af - 1
	if aj != 0 {
		P = P + ai
		af = aj
		Q = Q + ai
		goto D
	}
	goto h
B:
	if uint32(ac) <= uint32(ab) {
		goto C
	}
	goto f
E:
	if uint32(ah) <= uint32(ag) {
		goto h
	}
	goto g
w:
	w = r
	x = H
	goto b
F:
	s = k
	o = k + 4
	goto a
G:
	w = A
	x = H
	goto b
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	aC = int64(uint64(a6) >> 32)
	if G != aC {
		k = A
		aB = aC
		goto x
	}
	goto G
H:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ap == 0 {
		goto F
	}
	A = ap
	goto j
y:
	if n < an {
		goto H
	}
	w = k
	x = H
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	t = aM
	goto s
I:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != C {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto K
	}
	v = f
L:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aZ == c {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
N:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = h
	i = a0
O:
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(a1)
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(a2)
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	if W != 0 {
		goto P
	}
Q:
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == i {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q
S:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	goto c
i:
	goto I
u:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S == 0 {
		goto T
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if aP == 0 {
		as = S
		goto v
	}
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ == C {
		goto U
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if T != 0 {
		goto V
	}
	u = f
W:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if aS == c {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = l
	g = aT
Z:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+12)) = uint8(aU)
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(aV)
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto aa
	}
ab:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if aW == g {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	goto c
U:
	ar = c
	g = f
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aR
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = g
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	goto ad
J:
	au = c
	i = f
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aY
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = i
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	goto S
}
func Fn4443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aZ, c, a0, ad, h, d, ae, a1, s, af, G, ag, ah, H, ai int32
	var aj, I, i, J, a2, a3, K, t, ak, a4, u, al, v, am, w, L int32
	var an, a5, a6, N, a7, ao, a8, ap, a9, ba, aq, bb, bc, O, bd, ar int32
	var as, at, be, au, bf, bg, P, Q, av, bh, f, aw, x, bi, bj, y int32
	var ax, ay, az, bk, aA, aB, aC, aD, R, S, T, aE, aF, bl, l, bm int32
	var U, bn, aG, aH, bo, n, bp, j, o, z, bq, V, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, W, bB, p, bC, bD, bE, bF, aI, bG, bH int32
	var aJ, bI, A, bJ int32
	var bK, bL, B, aK, aL, aM, aN, bM, C, D, E, k, X int64
	var e, aO, aP, aQ, g, q, aR, bN, F, r, aS, aT, Y, Z, aa, ab float64
	var aU, aV, aW, aX, bO, aY, bP, bQ float64
	ac = 0
	aZ = m.G0
	c = aZ - 144
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 40 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 | 1
	ad = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 9 <= uint32(h) {
		goto l
	}
	ao = h
m:
	if ao == 0 {
		goto n
	}
	ap = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) < uint32(ba) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bI = m.G0
	A = bI - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	m.StepsLeft = b - 1
	bJ = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bJ
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8637672
	bG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ad != aJ {
		goto r
	}
s:
	m.G0 = c + 144
	m.StepsLeft = b
	return aI
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	bf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 24
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bg
	bM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bM
	P = c + 8
	Q = c + 32
	aP = float64(0)
	av = 0
	bh = m.G0
	f = bh - 16
	m.G0 = f
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	switch aw {
	case 0:
		aW = aP
		goto t
	default:
	case 2:
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = bj
	g = aP
	q = float64(1)
	ax = av
	ay = av
	az = aw
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(D) <= 18446743536838639615 {
		goto w
	}
	m.StepsLeft = b - 1
	bk = Fn1672(m, l1, y, f+8)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto x
	}
	bN = *(*float64)(unsafe.Add(a, uint32(f)+8))
	F = bN
y:
	r = base.F64_abs(F)
	aA = ax | base.F64_eq(r, math.Float64frombits(uint64(0x7ff0000000000000)))
	aB = 1
	aC = ay | base.F64_ne(F, F)
	if aA&aB|aC&aB == 0 {
		goto z
	}
	aa = g
	ab = q
	S = aA
	T = aC
A:
	aE = az - 1
	if aE != 0 {
		y = y + 8
		g = aa
		q = ab
		ax = S
		ay = T
		az = aE
		goto v
	}
	if T&1 != 0 {
		goto B
	}
	aU = base.F64_mul(aa, base.F64_sqrt(ab))
C:
	if S&1 != 0 {
		goto D
	}
	aV = aU
E:
	aW = aV
t:
	*(*float64)(unsafe.Add(a, uint32(Q))) = aW
F:
	l = 1
c:
	m.G0 = f + 16
	if l != 0 {
		goto G
	}
H:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	aI = l
	goto d
l:
	d = c + 56
	ae = c + 80
	if h == 1 {
		goto I
	}
J:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = 1
	if h == af {
		goto K
	}
	H = h + s
	if base.B2i32(uint32(H) < uint32(h))|base.B2i32(134217727 < uint32(H)) != 0 {
		I = 0
		goto f
	}
	ai = 1
	aj = 3
	I = int32(uint32(ai<<(uint(0-base.I32_clz(H<<(uint(aj)%32)-ai))%32)) >> (uint(aj) % 32))
f:
	i = I
g:
	if i == 0 {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a3 != ae {
		goto M
	}
	K = i
N:
	m.StepsLeft = b - 1
	t = Fn163(m, d, K)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto O
	}
P:
	N = base.B2i32(t != 0)
h:
	if N == 0 {
		aI = ac
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = a7
	goto m
M:
	m.StepsLeft = b - 1
	v = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto Q
	}
R:
	N = base.B2i32(v != 0)
	goto h
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 == ae {
		K = 16
		goto N
	}
	goto J
K:
	if s == 0 {
		I = af
		goto f
	}
	if 134217727 < uint32(s) {
		i = 0
		goto g
	}
	G = 1
	ag = s << (uint(G) % 32)
	ah = ag << 3
	i = base.B2i32(7 < uint32(G<<(uint(0-base.I32_clz(ah-G))%32)-ah)) | ag
	goto g
L:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&1 != 0 {
		goto S
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+74)) = uint8(a2)
T:
	N = 0
	goto h
S:
	m.StepsLeft = b - 1
	Fn6732(m, J&-2)
	a = m.M
	b = m.StepsLeft
	goto T
O:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = u + ak
	if !(uint32(al) < uint32(ak+a4<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
		goto P
	}
	bK = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(u+t))) = bK
	u = u + 8
	goto U
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = 0
	L = am
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = w + am
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(an) < uint32(L+a5<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, L)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
		goto R
	}
	bL = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(w+v))) = bL
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = w + 8
	L = a6
	goto V
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	au = a8
	goto e
W:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aq = c + 24
	m.StepsLeft = b - 1
	Fn4698(m, aq, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn4943(m, l2, aq, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(B) {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if uint64(B) < 18446743528248705024 {
		goto X
	}
	e = base.F64_convert_i32_s(base.I32_wrap_i64(B))
Y:
	aK = base.I64_reinterpret_f64(e)
	aL = aK & 9223372036854775807
	aM = 9218868437227405312
	O = 0
	if base.B2i32(aK == int64(-9223372036854775807-1))|base.B2i32(aL == aM)|base.B2i32(uint64(aM) < uint64(aL))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == O)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == O)|base.F64_ne(e, base.F64_trunc(e))) == O {
		goto Z
	}
	if base.F64_ne(e, e) != 0 {
		goto aa
	}
	aO = e
ab:
	aN = base.I64_reinterpret_f64(aO)
ac:
	*(*int64)(unsafe.Add(a, uint32(bb+bc<<3))) = aN
	bd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ar = 1
	as = bd + ar
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = as
	at = ap + ar
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(be) {
		ap = at
		goto o
	}
	au = as
	goto e
X:
	e = base.F64_reinterpret_i64(B)
	goto Y
Z:
	aN = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto ac
aa:
	aO = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ab
i:
	E = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if uint64(E) <= 18446743536838639615 {
		goto ad
	}
	aF = 0
	m.StepsLeft = b - 1
	bl = Fn1672(m, l1, x+8, f)
	a = m.M
	b = m.StepsLeft
	if bl == aF {
		l = aF
		goto c
	}
	bO = *(*float64)(unsafe.Add(a, uint32(f)))
	aY = bO
ae:
	bP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	bQ = Fn10833(m, bP, aY)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(Q))) = bQ
	goto F
x:
	l = 0
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(P)+4))
	C = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(C) <= 18446743536838639615 {
		goto af
	}
	m.StepsLeft = b - 1
	bi = Fn1672(m, l1, x, f+8)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto i
	}
	l = 0
	goto c
af:
	if uint64(C) < 18446743528248705024 {
		goto ag
	}
	aQ = base.F64_convert_i32_s(base.I32_wrap_i64(C))
ah:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aQ
	goto i
ag:
	aQ = base.F64_reinterpret_i64(C)
	goto ah
w:
	if uint64(D) < 18446743528248705024 {
		goto ai
	}
	aR = base.F64_convert_i32_s(base.I32_wrap_i64(D))
aj:
	F = aR
	goto y
ai:
	aR = base.F64_reinterpret_i64(D)
	goto aj
z:
	if base.F64_lt(g, r) != 0 {
		goto ak
	}
	aD = 0
	if base.F64_eq(g, float64(0)) != 0 {
		Y = g
		Z = q
		R = aD
		goto j
	}
	aT = base.F64_div(r, g)
	Y = g
	Z = base.F64_add(q, base.F64_mul(aT, aT))
	R = aD
j:
	aa = Y
	ab = Z
	S = R
	T = 0
	goto A
ak:
	aS = base.F64_div(g, r)
	Y = r
	Z = base.F64_add(base.F64_mul(aS, base.F64_mul(q, aS)), float64(1))
	R = 0
	goto j
B:
	aU = math.Float64frombits(uint64(0x7ff8000000000000))
	goto C
D:
	aV = math.Float64frombits(uint64(0x7ff0000000000000))
	goto E
ad:
	if uint64(E) < 18446743528248705024 {
		goto al
	}
	aX = base.F64_convert_i32_s(base.I32_wrap_i64(E))
am:
	aY = aX
	goto ae
al:
	aX = base.F64_reinterpret_i64(E)
	goto am
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	U = bm - 1
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(bn)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if uint32(aH) <= uint32(U) {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	n = bo + U<<3
	bp = m.G0
	j = bp - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	o = base.I32_wrap_i64(k)
	z = o & -1048576
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if bq != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+32))
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if br == 0 {
		goto b
	}
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(bs)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if bt == 1 {
		goto an
	}
ao:
	by = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, by, o, bA)
	a = m.M
	b = m.StepsLeft
b:
	X = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(n))) = X
	if uint64(X) < 18446743571198377984 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X)&-1048576)))
	if W == 0 {
		goto k
	}
	if 18446743571198377984 <= uint64(k) {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	m.StepsLeft = b - 1
	Fn1422(m, W, W, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	goto H
an:
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+68))
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw+172)))
	if bv != bx {
		goto b
	}
	goto ao
k:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if bC != 1 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if n == bD {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1413(m, p, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bB != 0 {
		goto a
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	goto a
r:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn4784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, y, ah, z, i, ai, aj, ak, al, j, am, A, an, B int32
	var h, ao, e, ap, k, aq, ar, C, D, E, l, F, p, G, n, as int32
	var H, q, I, r, at, au, av, aw, J, K, L, f, o, N, ax, ay int32
	var az, O, P, Q, aA, s, aB, g, d, R, S, aC, aD, aE, T, aF int32
	var aG, aH, U, aI, aJ, t, aK, aL, aM, V, aN, aO, aP, aQ, aR, c int32
	var u, W, aS, aT, aU, X, aV, aW, aX, Y, aY, aZ, v, a0, a1, a2 int32
	var Z, a3, a4, a5, a6, a7, aa, a8, a9, ba, ab, bb, bc, bd, be int32
	var ac, bf, bg, w, x, ad int64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ae == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	y = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(y-4)))
	if ah == 1 {
		z = y
		goto d
	}
	m.StepsLeft = b
	return 0
d:
	bf = *(*int64)(unsafe.Add(a, uint32(z)))
	if 18446743536838639615 < uint64(bf) {
		goto h
	}
	switch l1 {
	case 0:
		goto i
	default:
		i = l1
	case 2:
		goto j
	case 4:
		goto k
	}
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+296))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[27]))))
	if al&16 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	B = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	h = 3
	ao = m.G0
	e = ao - 32
	m.G0 = e
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if D == h {
		goto n
	}
	if C != 25455664 {
		goto e
	}
	E = k + 16
	l = 0
o:
	w = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if w&4294967294 == 0 {
		f = h
		o = l
		goto c
	}
	if l != 0 {
		goto p
	}
	F = -3
q:
	p = F + h
	G = base.I32_wrap_i64(w) >> 1
	if uint32(p) < uint32(G) {
		r = p
		ad = w
		goto f
	}
	J = p
	K = G
	L = l
r:
	f = J - K + 3
	o = L
c:
	switch D - 1 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
u:
	z = base.I32_wrap_i64(int64(uint64(ac) >> 32))
	goto d
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if base.I32_wrap_i64(ac) == 1 {
		goto u
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
k:
	i = 5
	goto b
j:
	i = 3
	goto b
i:
	i = 1
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+64))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = am + A
	an = *(*int32)(unsafe.Add(a, uint32(j)+72))
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = an + A
	goto m
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = d + 16
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if S == aC {
		goto w
	}
	T = S
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = 10
	*(*uint8)(unsafe.Add(a, uint32(T+aF))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	t = U
y:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK == t {
		goto z
	}
	V = t
A:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(V+aN))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP + 1
B:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aR + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, g)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = c + 16
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if W == aS {
		goto C
	}
	X = W
D:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = 218
	*(*uint8)(unsafe.Add(a, uint32(X+aV))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = aX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	v = Y
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a0 == v {
		goto F
	}
	Z = v
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+a3))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5 + 1
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a7 + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, g)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa == a8 {
		goto I
	}
	ab = aa
J:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(ab+bb))) = uint8(i)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bc + 1
K:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(be)+308)) = 8471322
	m.StepsLeft = b
	return 1
a:
	m.G0 = e + 32
	goto v
f:
	if ad&4294967288 == 0 {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aw = Fn4829(m, av, B, r)
	a = m.M
	b = m.StepsLeft
	g = aw
	goto a
e:
	n = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	if H == n {
		f = h
		o = n
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(H+24)))
	if x&4294967294 == 0 {
		f = h
		o = n
		goto c
	}
	q = 0
	I = base.I32_wrap_i64(x) >> 1
	if uint32(I) <= uint32(q) {
		J = q
		K = I
		L = n
		goto r
	}
	r = q
	ad = x
	goto f
n:
	if C != 25455664 {
		goto e
	}
	bg = *(*int64)(unsafe.Add(a, uint32(k+24)))
	E = k + 16
	l = base.B2i32(bg&4294967294 != 0)
	goto o
p:
	F = -2
	goto q
L:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	au = Fn4759(m, at, B, r<<3+40)
	a = m.M
	b = m.StepsLeft
	g = au
	goto a
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto M
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	m.StepsLeft = b - 1
	aB = Fn4830(m, P, f&255, O-s, e+16)
	a = m.M
	b = m.StepsLeft
	g = aB
	goto a
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	m.StepsLeft = b - 1
	az = Fn4830(m, ay, f&255, ax, e+8)
	a = m.M
	b = m.StepsLeft
	g = az
	goto a
M:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	m.StepsLeft = b - 1
	aA = Fn4830(m, P, f&255, O, e+12)
	a = m.M
	b = m.StepsLeft
	g = aA
	goto a
N:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = aJ
	goto y
w:
	m.StepsLeft = b - 1
	aD = Fn11088(m, R, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = aE
	goto x
O:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aQ)
	goto B
z:
	m.StepsLeft = b - 1
	aL = Fn11088(m, R, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = aM
	goto A
P:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = aZ
	goto E
C:
	m.StepsLeft = b - 1
	aT = Fn11088(m, u, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto P
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = aU
	goto D
Q:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(a6)
	goto H
F:
	m.StepsLeft = b - 1
	a1 = Fn11088(m, u, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = a2
	goto G
R:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bd)
	goto K
I:
	m.StepsLeft = b - 1
	a9 = Fn11088(m, u, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = ba
	goto J
}
func Fn4793(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ac, ad, ae, t, u, af, ag, ah, ai, aj, ak, v, al, am, an int32
	var ao, h, ap, w, aq, ar, i, d, x, y, as, at, au, z, av, aw int32
	var ax, A, ay, az, j, aA, aB, aC, B, aD, aE, aF, aG, aH, C, k int32
	var aI, aJ, aK, aL, e, b, D, aM, aN, aO, E, aP, aQ, aR, F, aS int32
	var aT, l, aU, aV, aW, G, aX, H, aY, aZ, I, a0, a1, J, a2, a3 int32
	var a4, K, a5, a6, L, a7, a8, n, a9, ba, bb, N, bc, bd, be, O int32
	var bf, bg, o, bh, bi, bj, P, bk, bl, bm, Q, bn, bo, p, bp, bq int32
	var br, R, bs, bt, bu, bv, bw, S, bx, by, bz, T, bA, bB, U, bC int32
	var bD, q, bE, bF, bG, V, bH, bI, bJ, W, bK, bL, r, bM, bN, bO int32
	var X, bP, bQ, bR, Y, bS, bT, s, bU, bV, bW, Z, bX, bY, bZ, b0 int32
	var b1, aa, f int32
	var ab int64
	g = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int64)(unsafe.Add(a, uint32(ac)))
	if ab&-4294967296 != -498216206336 {
		f = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab))))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	if l1&1 == 0 {
		goto b
	}
	if t != 25542440 {
		f = g
		goto a
	}
	u = 22
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if af == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	v = ak
e:
	if v != 0 {
		f = g
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al)+296))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an<<3)+uint32(_consts[27]))))
	if ao&16 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	ar = Fn4823(m, l0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	i = Fn4832(m, l0, ar)
	a = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y == as {
		goto h
	}
	z = y
i:
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(z+av))) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	j = A
j:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aA == j {
		goto k
	}
	B = j
l:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aD))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aF + 1
m:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+68))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aH + C
	m.StepsLeft = c - 1
	Fn4706(m, d, i)
	a = m.M
	c = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+306)))
	if aI == C {
		goto n
	}
	m.StepsLeft = c - 1
	Fn11171(m, k, i, u, 25)
	a = m.M
	c = m.StepsLeft
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = e + 16
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if D == aM {
		goto p
	}
	E = D
q:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = 198
	*(*uint8)(unsafe.Add(a, uint32(E+aP))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	l = F
r:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aU == l {
		goto s
	}
	G = l
t:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G+aX))) = uint8(H)
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aY + H
u:
	I = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = a0 + I
	m.StepsLeft = c - 1
	Fn4706(m, e, i)
	a = m.M
	c = m.StepsLeft
	a1 = 16
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == a2 {
		goto v
	}
	K = J
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(K+a5))) = uint8(a1)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	n = L
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 == n {
		goto y
	}
	N = n
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(N+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = be + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	o = O
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh == o {
		goto B
	}
	P = o
C:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(P+bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = bm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	p = Q
D:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp == p {
		goto E
	}
	R = p
F:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(R+bs))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu + 1
G:
	bw = 24
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == bx {
		goto H
	}
	T = S
I:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(T+bA))) = uint8(bw)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = bB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	q = U
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bE == q {
		goto K
	}
	V = q
L:
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(V+bH))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	r = W
M:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM == r {
		goto N
	}
	X = r
O:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(X+bP))) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	s = Y
P:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bU == s {
		goto Q
	}
	Z = s
R:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bX))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ + 1
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1&1 != 0 {
		goto T
	}
	aa = 8448773
U:
	*(*int32)(unsafe.Add(a, uint32(b1)+308)) = aa
	f = I
a:
	m.StepsLeft = c
	return f
b:
	if t != 25536296 {
		f = g
		goto a
	}
	u = 21
	goto c
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = ag
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+64))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ap + w
	aq = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aq + w
	goto g
V:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = az
	goto j
h:
	m.StepsLeft = c - 1
	at = Fn11088(m, x, 1, 64)
	a = m.M
	c = m.StepsLeft
	if at == 0 {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = au
	goto i
W:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aG)
	goto m
k:
	m.StepsLeft = c - 1
	aB = Fn11088(m, x, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aB == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = aC
	goto l
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = c - 1
	Fn11169(m, k, i, aL, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	goto o
X:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = aT
	goto r
p:
	m.StepsLeft = c - 1
	aN = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		goto X
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = aO
	goto q
Y:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aZ)
	goto u
s:
	m.StepsLeft = c - 1
	aV = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		goto Y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = aW
	goto t
Z:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = a8
	goto x
v:
	m.StepsLeft = c - 1
	a3 = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if a3 == 0 {
		goto Z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = a4
	goto w
aa:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = bg
	goto A
y:
	m.StepsLeft = c - 1
	ba = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ba == 0 {
		goto aa
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = bb
	goto z
ab:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = bo
	goto D
B:
	m.StepsLeft = c - 1
	bi = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bi == 0 {
		goto ab
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = bj
	goto C
ac:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bv)
	goto G
E:
	m.StepsLeft = c - 1
	bq = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bq == 0 {
		goto ac
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = br
	goto F
ad:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = bD
	goto J
H:
	m.StepsLeft = c - 1
	by = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if by == 0 {
		goto ad
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = bz
	goto I
ae:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = bL
	goto M
K:
	m.StepsLeft = c - 1
	bF = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bF == 0 {
		goto ae
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = bG
	goto L
af:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = bT
	goto P
N:
	m.StepsLeft = c - 1
	bN = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bN == 0 {
		goto af
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = bO
	goto O
ag:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b0)
	goto S
Q:
	m.StepsLeft = c - 1
	bV = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bV == 0 {
		goto ag
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = bW
	goto R
T:
	aa = 8448820
	goto U
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var aV uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, aW, af, ag, ah, z, ai, aj, ak, al, am, an, s, aX, aY int32
	var t, A, B, C, aZ, a0, h, a1, a2, a3, ao, a4, D, ap, aq, E int32
	var c, o, ar, u, e, a5, i, F, G, H, as, at, au, a6, a7, a8 int32
	var p, I, J, av, K, L, a9, aw, ba, j, N, bb, bc, ax, ay, bd int32
	var be, az, bf, bg, aA, bh, bi, bj, bk, O, bl, bm, aB, bn, P, d int32
	var q, aC, v, bo, r, Q, R, aD, f, bp, k, S, T, U, bq, br int32
	var aE, aF, bs, aG, V, w, aH, bt, aI, aJ, x, bu, aK, aL, aM, aN int32
	var W, X, Y, aO, Z, bv, aa, y, bw, ab, ac, bx, aP, aQ, by, bz int32
	var aR, bA, bB, aS, bC, bD, bE, bF, ad, bG, bH, aT, bI int32
	var aU, bJ, bK, l, n int64
	_, _, _, _, _ = bl, bn, bw, bG, bI
	ae = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	af = g + 8
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af+ag))))
	if ah != 17 {
		goto l
	}
	an = ae
m:
	s = aW + an
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(aX) < uint32(s) {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = (0-A)&7 + A
	C = B + s
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(aZ) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	if B != 0 {
		h = B
		goto i
	}
h:
	m.StepsLeft = b - 1
	a0 = Fn2611(m, l2, s)
	a = m.M
	b = m.StepsLeft
	h = a0
i:
	if h != 0 {
		goto o
	}
	ba = m.G0
	j = ba - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8509390
	N = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, N, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	bb = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, bb, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = N
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = ag + g + 9
	ai = ah
	aj = ae
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai&255) < 13 {
		goto q
	}
	ak = 8
r:
	al = ak + aj
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am != 17 {
		z = z + 1
		ai = am
		aj = al
		goto p
	}
	an = al
	goto m
q:
	ak = 4
	goto r
n:
	m.StepsLeft = b - 1
	aY = Fn2612(m, l2, s)
	a = m.M
	b = m.StepsLeft
	h = aY
	goto i
e:
	V = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[28])))
	aH = w & 128
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[29])))
	aI = w & 15
	if aI == V {
		X = V
		Y = V
		goto f
	}
	aJ = m.G1
	x = aJ + 52
	bu = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[30])))
	if bu != aK&1073741823 {
		ab = 63
		goto g
	}
	if w&3 != 1 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[31])))
	if aL == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[31]))) = aL - 1
	ac = 0
s:
	if ac == 0 {
		goto t
	}
	bx = m.G1
	aP = 40
	*(*int32)(unsafe.Add(a, uint32(bx+aP))) = ac
	aQ = 8530192
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by+aP)))
	m.StepsLeft = b - 1
	aR = Fn927(m, bz)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	if bA < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bB = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aS = bB
v:
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if bE == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bF = Fn1018(m, aQ)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	bG = Fn985(m, aQ, bF, 1, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ad)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	bH = Fn1018(m, aR)
	a = m.M
	b = m.StepsLeft
	aT = 25925896
	m.StepsLeft = b - 1
	bI = Fn985(m, aR, bH, 1, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bD
	*(*int32)(unsafe.Add(a, _consts[11])) = bC
	if base.B2i32(aS == 0) == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
z:
	P = g + 9
	d = ap
	q = aq
	aC = D
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = aC & 255
	if 13 <= uint32(v) {
		goto B
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = m.G0
	k = bp - 16
	m.G0 = k
	switch v {
	case 0, 1, 2, 3, 4, 7, 9, 10, 11, 12:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 8:
		goto F
	case 13, 14, 15, 16, 17:
		goto G
	default:
	}
a:
	m.G0 = k + 16
	if v == 2 {
		goto H
	}
I:
	aE = d + 4
	aF = q + 4
J:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P+bs))))
	if aG != 17 {
		P = P + 1
		d = aE
		q = aF
		aC = aG
		goto A
	}
	goto e
K:
	bc = m.G1
	ax = 40
	*(*int32)(unsafe.Add(a, uint32(bc+ax))) = ao
	ay = 8530256
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd+ax)))
	m.StepsLeft = b - 1
	az = Fn927(m, be)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	if bf < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	bg = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aA = bg
M:
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	bi = *(*int32)(unsafe.Add(a, _consts[12]))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if bj == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bk = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	bl = Fn985(m, ay, bk, 1, O)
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
N:
	m.StepsLeft = b - 1
	bm = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	aB = 25925896
	m.StepsLeft = b - 1
	bn = Fn985(m, az, bm, 1, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bi
	*(*int32)(unsafe.Add(a, _consts[11])) = bh
	if base.B2i32(aA == 0) == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aU
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bK
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aU))+6)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+6)))
	m.StepsLeft = b - 1
	ao = Fn1044(m, l1+5328)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(af+a4))))
	if D == 17 {
		goto e
	}
	ap = a1 + h
	aq = l0 + a3
	if l3 == 0 {
		goto z
	}
	E = g + 9
	c = ap
	o = aq
	ar = D
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = ar & 255
	if uint32(u) <= 12 {
		goto R
	}
	l = *(*int64)(unsafe.Add(a, uint32(o)))
	a8 = m.G0
	p = a8 - 16
	m.G0 = p
	switch u {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 17:
		goto S
	case 13, 16:
		goto T
	case 14:
		goto U
	case 15:
		goto V
	default:
	}
c:
	m.G0 = p + 16
	av = 8
	K = c + av
	L = o + av
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E+a9))))
	if aw != 17 {
		E = E + 1
		c = K
		o = L
		ar = aw
		goto Q
	}
	goto e
R:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = m.G0
	i = a5 - 16
	m.G0 = i
	switch u {
	case 0, 1, 2, 3, 4, 7, 9, 10, 11, 12:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 8:
		goto Z
	case 13, 14, 15, 16, 17:
		goto aa
	default:
	}
b:
	m.G0 = i + 16
	as = 4
	at = c + as
	au = o + as
	if u != 2 {
		K = at
		L = au
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+104)))
	if a7 != 0 {
		K = at
		L = au
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619369
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto b
aa:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	m.StepsLeft = b - 1
	Fn1422(m, H, H+32, i+12, 28)
	a = m.M
	b = m.StepsLeft
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	m.StepsLeft = b - 1
	Fn1422(m, G, G+128, i+8, 20)
	a = m.M
	b = m.StepsLeft
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	m.StepsLeft = b - 1
	Fn1422(m, F, F+128, i+4, 20)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	goto c
S:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	if uint64(l) < 18446743571198377984 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if J == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	m.StepsLeft = b - 1
	Fn1422(m, J, J, p+12, 19)
	a = m.M
	b = m.StepsLeft
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	if uint64(l) < 18446743571198377984 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	m.StepsLeft = b - 1
	Fn1422(m, I, I, p+8, 19)
	a = m.M
	b = m.StepsLeft
	goto c
L:
	aA = 0
	goto M
O:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto P
B:
	n = *(*int64)(unsafe.Add(a, uint32(q)))
	bo = m.G0
	r = bo - 16
	m.G0 = r
	switch v {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 17:
		goto ab
	case 13, 16:
		goto ac
	case 14:
		goto ad
	case 15:
		goto ae
	default:
	}
d:
	m.G0 = r + 16
	aD = 8
	aE = d + aD
	aF = q + aD
	goto J
ac:
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	goto d
ab:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	if uint64(n) < 18446743571198377984 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)&-1048576)))
	if R == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	m.StepsLeft = b - 1
	Fn1422(m, R, R, r+12, 19)
	a = m.M
	b = m.StepsLeft
	goto d
ad:
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	if uint64(n) < 18446743571198377984 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)&-1048576)))
	if Q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, Q, Q, r+8, 19)
	a = m.M
	b = m.StepsLeft
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if U == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	m.StepsLeft = b - 1
	Fn1422(m, U, U+32, k+12, 28)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if T == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, T, T+128, k+8, 20)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if S == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	m.StepsLeft = b - 1
	Fn1422(m, S, S+128, k+4, 20)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+104)) = uint8(br)
	goto I
g:
	ac = ab
	goto s
f:
	aO = l1 + 5332
af:
	aV++
	if aV&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[30])))
	bv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aO))), base.Ui32(Z), base.Ui32(X)))
	if Z != bv {
		goto af
	}
	aa = 0
	if base.B2i32(aI == aa)|base.B2i32(aH == aa) == aa {
		goto ag
	}
ah:
	y = 0
	if base.B2i32(bt == y)&base.B2i32(y <= Z) != 0 {
		ab = y
		goto g
	}
	bw = base.AtomicNotify(m, aO, int32(0), int32(1))
	ab = y
	goto g
j:
	if aH != 0 {
		goto ai
	}
aj:
	aM = aK << 1 & (w << 29) >> 31 & 2147483647
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[32])))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(aN))) = W
	if W == aJ+124 {
		X = aM
		Y = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(W-4))) = aN
	X = aM
	Y = x
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = l1 + 5344
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = 0
	goto ah
t:
	m.StepsLeft = b
	return h
u:
	aS = 0
	goto v
x:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn5191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, an, e, w, ao, d, ap, K, aq, x, L, y, ar, i, j int32
	var as, g, q, at, N, O, z, au, P, Q, av, R, S, A, aw, T int32
	var U, B, r, V, C, W, D, ax, k, ay, az, E, X, F, aA, l int32
	var n, aB, h, s, aC, Y, Z, G, aD, aa, ab, aE, ac, ad, H, aF int32
	var ae, af, I, t, ag, ah, ai, aG, o, aH, aI, aJ, aK, aj, ak, aL int32
	var aM, al, aN, aO, f, aP, aQ int32
	var u, p, aR, v, J int64
	am = m.G0
	c = am - 16
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	e = c + 8
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = u & -4294967296
	if p <= -489626271745 {
		goto l
	}
	if p == -485331304448 {
		goto m
	}
	if p != -489626271744 {
		goto d
	}
	E = base.I32_wrap_i64(u)
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if X&8 == 0 {
		goto n
	}
	l = X
	n = E
o:
	if l&512 == 0 {
		o = n
		goto c
	}
	if l&2048 != 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l&64 != 0 {
		goto q
	}
	h = aB
r:
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if l&1024 != 0 {
		goto s
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ac = (aE + 208) & 255
	if uint32(s) < 2 {
		t = ac
		goto e
	}
	ad = ac
	H = h + 2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	ae = ad*10 + (aF+208)&255
	af = H + 2
	if uint32(af) < uint32(h+s<<1) {
		ad = ae
		H = af
		goto t
	}
	I = ae
u:
	if I < 0 {
		o = n
		goto c
	}
	t = I
e:
	ag = 1
	o = t<<(uint(ag)%32) | ag
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if aj == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ak == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aL = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, e, l3, l4, c+12)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto i
	}
	f = 0
a:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	m.G0 = c + 16
	m.StepsLeft = b
	return f
m:
	o = base.I32_wrap_i64(u) | 4
	goto c
d:
	m.StepsLeft = b - 1
	aG = Fn6727(m, l0, l2, e)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto g
	}
	f = 0
	goto a
v:
	ah = base.I32_wrap_i64(u)
	if ah < 0 {
		goto d
	}
	ai = 1
	o = ah<<(uint(ai)%32) | ai
	goto c
l:
	if p == -541165879296 {
		goto v
	}
	if p != -498216206336 {
		goto d
	}
	w = 0
	ao = m.G0
	d = ao - 16
	m.G0 = d
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	K = d + 8
	m.StepsLeft = b - 1
	aq = Fn6869(m, l0, 3, K)
	a = m.M
	b = m.StepsLeft
	if aq == w {
		k = w
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = v & -4294967296
	if J != -541165879296 {
		goto w
	}
	W = base.I32_wrap_i64(v)
	if W < 0 {
		goto j
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = W<<(uint(D)%32) | D
	k = D
b:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	m.G0 = d + 16
	if k != 0 {
		goto g
	}
	f = 0
	goto a
j:
	m.StepsLeft = b - 1
	ax = Fn6727(m, l0, K, e)
	a = m.M
	b = m.StepsLeft
	k = ax
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_wrap_i64(v) | 4
	k = 1
	goto b
w:
	if J == -485331304448 {
		goto x
	}
	if J != -489626271744 {
		goto j
	}
	x = base.I32_wrap_i64(v)
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L&8 == 0 {
		goto y
	}
	i = L
	j = x
z:
	if i&512 == 0 {
		C = j
		goto k
	}
	if i&2048 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i&64 != 0 {
		goto B
	}
	g = as
C:
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i&1024 != 0 {
		goto D
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	R = (av + 208) & 255
	if uint32(q) < 2 {
		r = R
		goto f
	}
	S = R
	A = g + 2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	T = S*10 + (aw+208)&255
	U = A + 2
	if uint32(U) < uint32(g+q<<1) {
		S = T
		A = U
		goto E
	}
	B = T
F:
	if B < 0 {
		C = j
		goto k
	}
	r = B
f:
	V = 1
	C = r<<(uint(V)%32) | V
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	k = 1
	goto b
y:
	m.StepsLeft = b - 1
	y = Fn6706(m, l0, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		k = w
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	i = ar
	j = y
	goto z
A:
	r = int32(uint32(i) >> 16)
	goto f
B:
	g = j + 8
	goto C
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	N = (at - 48) & 255
	if uint32(q) < 2 {
		r = N
		goto f
	}
	O = N
	z = g + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	P = O*10 + (au-48)&255
	Q = z + 1
	if uint32(Q) < uint32(g+q) {
		O = P
		z = Q
		goto G
	}
	B = P
	goto F
n:
	m.StepsLeft = b - 1
	F = Fn6706(m, l0, E)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(F)))
		l = aA
		n = F
		goto o
	}
	f = 0
	goto a
p:
	t = int32(uint32(l) >> 16)
	goto e
q:
	h = n + 8
	goto r
s:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Y = (aC - 48) & 255
	if uint32(s) < 2 {
		t = Y
		goto e
	}
	Z = Y
	G = h + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aa = Z*10 + (aD-48)&255
	ab = G + 1
	if uint32(ab) < uint32(h+s) {
		Z = aa
		G = ab
		goto H
	}
	I = aa
	goto u
i:
	al = 1
	if l5 == 0 {
		f = al
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN == 0 {
		f = al
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn1070(m, c+12, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	f = aO
	goto a
h:
	m.StepsLeft = b - 1
	aM = Fn7013(m, l0, l1, e, l3, l4, c+12)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto i
	}
	f = 0
	goto a
}
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var y, z, b, A, B, k, C, D, E, g, l, e, n, o, p, F int32
	var f, G, q, H, I, J, K, r, L, c, s, t, h, i int32
	var j, u, v, w, N, x, O, P, Q, R, S, T, U, V, W int64
	_, _, _, _ = F, G, O, R
	y = l0
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l1 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8597219
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8590102
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619148
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619217
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614647
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8597160
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B != l1 {
		goto j
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if k != 0 {
		goto k
	}
l:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	u = base.I64_extend_i32_u(int32(1)<<(uint(l1)%32)) * (j & 4294967295)
	if base.I32_wrap_i64(int64(uint64(u)>>32))|base.B2i32(4294967296 <= uint64(j)) != 0 {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if D != 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
	g = l2
o:
	v = *(*int64)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = v & 4294967295 * base.I64_extend_i32_u(int32(1)<<(uint(l)%32))
	if base.I32_wrap_i64(int64(uint64(w)>>32))|base.B2i32(4294967296 <= uint64(v)) != 0 {
		goto g
	}
	if l != 16 {
		goto f
	}
	e = base.I32_wrap_i64(w) + 65536
p:
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	o = n ^ -1
	if uint32(o) < uint32(e) {
		goto e
	}
	p = base.I32_wrap_i64(u)
	if uint32(o) < uint32(p) {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(N) < uint64(j) {
		goto c
	}
	F = 0
	f = n + e
	x = base.I64_extend_i32_u(f)
	G = 25954184
	O = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[35])), base.Ui64(x)))
	P = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[35]))))
	if 2147483648 <= uint64(P) {
		goto q
	}
r:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	H = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = d - 1
	I = Fn1066(m, b+12, H, f)
	a = m.M
	d = m.StepsLeft
	if I == q {
		goto s
	}
t:
	J = 0
	R = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[35])), base.Ui64(x)))
	i = J
a:
	m.G0 = b + 16
	m.StepsLeft = d
	return i
k:
	C = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l1 != C {
		goto i
	}
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	e = E
	goto p
n:
	g = l3
	goto o
s:
	if f != 0 {
		goto u
	}
v:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		i = 0
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	c = r + L
	*(*int32)(unsafe.Add(a, uint32(c-52))) = l1
	s = c - 56
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(y)
	t = c - 48
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(t))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c-4))) = p
	*(*int32)(unsafe.Add(a, uint32(c-8))) = e
	h = c - 32
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = U
	i = s
	goto a
q:
	Q = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[35]))))
	if 2147483647 < uint64(Q) {
		goto t
	}
	goto r
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, K, int32(0), f)
	goto v
}
func Fn5321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, y, aq, ar, i, B, z, j, L, as, N, at, au, av, aw, ax int32
	var ay, d, C, az, O, aA, P, Q, aB, aC, R, S, aD, aE, q, e int32
	var aF, aG, k, D, n, o, p, T, U, V, aH, aI, u, l, W, aJ int32
	var X, aK, aL, aM, aN, aO, aP, f, E, aQ, Y, aR, Z, aa, aS, aT int32
	var ab, ac, aU, aV, r, g, ad, aW, aX, v, h, aY, aZ, ae, af, ag int32
	var w, ah, x, A, a0, F, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var c, ai, t, aj, bb, bc, ak, G, H, I, al, bd, be, bf, bg, bh int32
	var s int32
	var am, J, an, ao, K int64
	ap = m.G0
	y = ap - 16
	m.G0 = y
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = base.B2i32(i == 25454032) | base.B2i32(i == 25454056)
	if i == 25454080 {
		goto m
	}
	if B != 0 {
		goto n
	}
	z = 0
	if i == 25489032 {
		goto o
	}
	if i == 25489056 {
		goto p
	}
	j = l0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if as&48 != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if at != 25437567 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+672))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if av == ax {
		goto t
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if ay != 0 {
		q = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if d == 0 {
		q = d
		goto b
	}
	C = d & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if az != 0 {
		q = d
		goto b
	}
	O = C - -64
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(d)>>6)&16380-256)))))
	P = int32(uint32(d) >> 3)
	if int32(uint32(aA)>>(uint(P)%32))&1 != 0 {
		q = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if aB != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if aC == 1 {
		q = d
		goto b
	}
	R = 1
	S = P&131071 + R
	aD = 0
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(S)>>3)&32764-256)))))
	if int32(uint32(aE)>>(uint(S)%32))&R == aD {
		q = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	q = d
b:
	e = q
h:
	if e != 0 {
		goto v
	}
w:
	if e == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	D = base.B2i32(k == 25454032) | base.B2i32(k == 25454056)
	if k == 25454080 {
		goto x
	}
	if D != 0 {
		goto y
	}
	if k == 25489032 {
		n = e
		o = k
		p = z
		goto a
	}
	if k != 25489056 {
		goto k
	}
	n = e
	o = k
	p = z
a:
	T = 0
	if p|base.B2i32(o == 25454080) == T {
		s = T
		goto c
	}
	U = n + 40
	am = *(*int64)(unsafe.Add(a, uint32(U)))
	V = l1 ^ base.B2i32(am&64 == 0)
	if V == 0 {
		goto z
	}
A:
	s = V ^ 1
c:
	m.G0 = y + 16
	m.StepsLeft = b
	return s
B:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 25358440 {
		goto C
	}
	if u == 25358528 {
		goto D
	}
	if u == 25358416 {
		goto E
	}
	if base.B2i32(uint32(u) < 25493792)|base.B2i32(25494656 <= uint32(u)) == 0 {
		goto F
	}
	l = l0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if aJ&48 != 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aK != 25437567 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+672))
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aM == aO {
		goto J
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+9)))
	if aP != 0 {
		r = 0
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if f == 0 {
		r = f
		goto d
	}
	E = f & -1048576
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ != 0 {
		r = f
		goto d
	}
	Y = E - -64
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(f)>>6)&16380-256)))))
	Z = int32(uint32(f) >> 3)
	if int32(uint32(aR)>>(uint(Z)%32))&1 != 0 {
		r = f
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+32))
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if aS != 0 {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aT == 1 {
		r = f
		goto d
	}
	ab = 1
	ac = Z&131071 + ab
	aU = 0
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(ac)>>3)&32764-256)))))
	if int32(uint32(aV)>>(uint(ac)%32))&ab == aU {
		r = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
	r = f
d:
	g = r
i:
	if g != 0 {
		goto L
	}
M:
	ad = 0
	if g == ad {
		s = ad
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(v == 25358440)|base.B2i32(v == 25358528)|base.B2i32(v == 25358416) != 0 {
		h = g
		goto f
	}
	if base.B2i32(uint32(v) < 25493792)|base.B2i32(25494656 <= uint32(v)) != 0 {
		goto B
	}
	h = g
f:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY-16))))
	if aZ&8 != 0 {
		s = 0
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if J&-4294967296 == -498216206336 {
		goto N
	}
	ag = 0
	if l1 == base.B2i32(base.I32_wrap_i64(J) != ag) {
		s = ag
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(l1) | -515396075520
	w = 0
	ah = h + 16
	ao = *(*int64)(unsafe.Add(a, uint32(ah)))
	if uint64(ao) < 18446743571198377984 {
		goto g
	}
	x = base.I32_wrap_i64(ao)
	A = x & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a0 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(A)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if a1 == 0 {
		goto g
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if a3 == 1 {
		goto O
	}
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, a8, x, ba)
	a = m.M
	b = m.StepsLeft
g:
	K = *(*int64)(unsafe.Add(a, uint32(y+8)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = K
	if uint64(K) < 18446743571198377984 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if c == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ai != h {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(w) < uint32(t) {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ak = bc + t
	if uint32(ak) < uint32(w) {
		goto j
	}
	G = 1
	H = ak
R:
	if uint32(w) < uint32(t) {
		goto S
	}
	I = t
T:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = I
	if uint32(G) < uint32(H) {
		goto U
	}
	al = G
V:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = al - I
W:
	s = 1
	goto c
m:
	n = l0
	o = i
	p = B
	goto a
n:
	n = l0
	o = i
	p = B
	goto a
o:
	n = l0
	o = i
	p = z
	goto a
p:
	n = l0
	o = i
	p = z
	goto a
r:
	e = j
	goto h
s:
	e = j
	goto h
t:
	e = j
	goto h
u:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto h
v:
	if e != j {
		j = e
		goto q
	}
	goto w
x:
	n = e
	o = k
	p = D
	goto a
y:
	n = e
	o = k
	p = D
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(U))) = am&4294967295 ^ -541165879232
	goto A
C:
	h = l0
	goto f
D:
	h = l0
	goto f
E:
	h = l0
	goto f
F:
	h = l0
	goto f
H:
	g = l
	goto i
I:
	g = l
	goto i
J:
	g = l
	goto i
K:
	m.StepsLeft = b - 1
	Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	g = f
	goto i
L:
	if l != g {
		l = g
		goto G
	}
	goto M
N:
	ae = base.I32_wrap_i64(J) + 40
	an = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = l1 ^ base.B2i32(an&64 == 0)
	if af == 0 {
		goto X
	}
Y:
	s = af ^ 1
	goto c
X:
	*(*int64)(unsafe.Add(a, uint32(ae))) = an&4294967295 ^ -541165879232
	goto Y
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto g
	}
	goto P
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto W
j:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bd != 1 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if be != 0 {
		goto e
	}
	if ai != 0 {
		goto aa
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = h
	bg = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bg) < uint32(bh) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto e
Q:
	aj = 1
	if uint32(aj) < uint32(t) {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+196))
	G = aj
	H = bb + t
	goto R
S:
	I = w
	goto T
U:
	al = H
	goto V
aa:
	m.StepsLeft = b - 1
	bf = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto Z
	}
	goto l
	goto l
}
func Fn5444(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, D, b, E, F, r, s, G, g, h, H, I, J, K, t, L int32
	var N, u, i, O, j, d, P, v, e, w, x, Q, R, y, S, T int32
	var k, U, l, z, V, n, o, W, X, Y, Z, A, aa, ab, B, p int32
	var ac, ad, ae, q, af, ag, ah, ai, aj, ak, C int32
	var al, am int64
	f = 0
	D = m.G0
	b = D - 144
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 44
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 132
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25380868
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 | 1
	r = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	s = b + 52
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if G&16 == f {
		goto c
	}
	j = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	d = j
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&64 != 0 {
		goto f
	}
	e = P
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&1024 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if e != 0 {
		goto i
	}
	y = 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	m.StepsLeft = c - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, l0, b+8)
	a = m.M
	c = m.StepsLeft
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25380868
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r != C {
		goto m
	}
n:
	m.G0 = b + 144
	m.StepsLeft = c
	return
o:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+44))
	m.StepsLeft = c - 1
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	goto a
c:
	g = l2
	h = f
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == h {
		goto q
	}
	t = h
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(L+t<<2))) = H
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O&16 == 0 {
		g = i
		h = u
		goto p
	}
	j = i
	goto d
q:
	m.StepsLeft = c - 1
	J = Fn11093(m, s, 32)
	a = m.M
	c = m.StepsLeft
	if J == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = K
	goto r
f:
	e = d + 8
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if e != 0 {
		goto s
	}
	x = 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	m.StepsLeft = c - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, l0, b+16)
	a = m.M
	c = m.StepsLeft
	goto k
s:
	x = e
	goto t
i:
	y = e
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	d = q
	goto e
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(U+k<<2-4)))
	z = k - 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if V&16 != 0 {
		q = l
		goto b
	}
	n = l
	o = z
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == o {
		goto v
	}
	A = o
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aa+A<<2))) = W
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac&16 == 0 {
		n = p
		o = B
		goto u
	}
	q = p
	goto b
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	m.StepsLeft = c - 1
	m.T0[ae].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	goto a
v:
	m.StepsLeft = c - 1
	Y = Fn11093(m, s, 32)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = Z
	goto w
m:
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
	goto n
}
func Fn5670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bG, bH, ap, bI, aq, O, ar, bJ, bK, p, as, at, au, c, av int32
	var bL, f, k, bM, bN, aw, P, Q, ax, bO, ay, bP, v, az, bQ, bR int32
	var bS, aA, bT, aB, bU, aC, bV, w, bW, R, aD, aE, S, aF, T, aG int32
	var U, aH, bX, aI, bY, aJ, aK, aL, aM, d, aN, bZ, g, l, b0, b1 int32
	var aO, V, W, aP, b2, aQ, b3, x, aR, b4, b5, b6, aS, b7, aT, b8 int32
	var aU, b9, y, aV, ca, aW, i, aX, cb, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, X, a6, n, a7, Y, q, z, Z, a8, aa, a9, ba, r, ab, A int32
	var s, cc, B, C, cd, ce, ac, cf, cg, bb, D, ad, ae, af, t, ag int32
	var u, ch, E, F, ci, cj, bc, ck, ah, ai, G, aj, cl, cm, bd, cn int32
	var be, ak, bf, co, bg, bh, j, al, bi, H, bj, bk, bl, bm, I, bn int32
	var bo, bp, bq, cp, cq, J, br, bs, bt, cr, cs, bu, bv, bw, e, bx int32
	var ct, h, o, cu, cv, by, am, an, bz, cw, bA, cx, K, bB, cy, cz int32
	var cA, bC, cB, bD, cC, bE, cD, L, bF, ao int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if N == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bI) <= uint32(ap) {
		goto n
	}
	aq = N + 8
	if aq != 0 {
		goto x
	}
	O = 4
y:
	if O != 0 {
		goto z
	}
	ar = 4
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap<<2+ar)))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(uint32(bK) >> 8)
	as = 0
	at = m.G0
	au = at + -64
	m.G0 = au
	m.StepsLeft = b - 1
	c = Fn5667(m, at+-56, bJ&-8)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if av == bL {
		w = as
		goto o
	}
	f = av
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if k&7 == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(f) < uint32(bM) {
		goto C
	}
	aw = 1
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = 2
	bO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(bO+f<<(uint(ax)%32))))
	if base.B2i32(base.B2i32(k&aw == P)|base.B2i32(uint32(Q) <= uint32(f)) == P)|(base.B2i32(k&ax == P)|ay&aw) != 0 {
		v = Q
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bP != p {
		v = Q
		goto g
	}
	w = ay & -4
o:
	m.G0 = au - -64
	if w != 0 {
		ao = w
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if bW&1 != 0 {
		goto D
	}
E:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aV == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	i = aW
	aX = aW + 33
G:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = cb + i
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	a0 = 2
	a1 = int32(uint32(aZ)>>(uint(a0)%32)) & 3
	if a1 != 0 {
		goto H
	}
	a2 = i
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = aZ & 3
	if a4 != 0 {
		goto J
	}
	a5 = i
K:
	X = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a3 == X {
		goto L
	}
	a6 = 4
	n = (a3 - X) >> (uint(a6) % 32)
	a7 = i + X
	if a7 != 0 {
		goto M
	}
	Y = a6
N:
	if Y != 0 {
		goto O
	}
	q = 4
P:
	z = l1 - aX
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Z != 0 {
		goto Q
	}
	t = 0
	ag = n
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(uint32(ag-t)>>1) + t
	if uint32(n) <= uint32(u) {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q+u<<4)+4))
	if uint32(z) < uint32(ch) {
		goto S
	}
	E = u
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) < uint32(t) {
		goto p
	}
	if uint32(n) <= uint32(E) {
		goto a
	}
	F = q + E<<4
	ci = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(ci+cj) <= uint32(z) {
		goto U
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if ck != -1 {
		goto a
	}
p:
	ah = u + 1
	ai = ag
V:
	if uint32(ah) < uint32(ai) {
		t = ah
		ag = ai
		goto R
	}
	G = 0
q:
	if G == 0 {
		goto W
	}
	bh = G
X:
	j = bh
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if 6 <= uint32((al-2)&255) {
		goto Z
	}
	if uint32((al-5)&255) < 2 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bm != 0 {
		goto aa
	}
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b
	return ao
x:
	O = aq
	goto y
z:
	ar = O
	goto A
ab:
	w = as
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f + 1
	m.StepsLeft = b - 1
	Fn2594(m, c)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aC != bV {
		f = aC
		goto B
	}
	goto ab
g:
	az = 0
	if base.B2i32(k&1 == az)|base.B2i32(uint32(v) <= uint32(f)) == az {
		goto ac
	}
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(bS+f<<2)))
	if aA&1 != 0 {
		goto ae
	}
	aB = 0
	if base.B2i32(k&2 == aB)|(base.B2i32(k&8 == aB)|base.B2i32(uint32(aA) < 4))&base.B2i32(uint32(f) < uint32(v)) != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bU + 1
	goto b
C:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = bN
	goto g
ac:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	bR = bQ + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(bR)
	goto ad
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bT + 1
	goto b
D:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD == 0 {
		goto s
	}
	aE = R + 8
	if aE != 0 {
		goto af
	}
	S = 4
ag:
	if S != 0 {
		goto ah
	}
	aF = 4
ai:
	T = aF
	aG = aD
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aH = 7
	if U&aH != aH {
		goto t
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(U&-4096)+4)))
	if bX != 40 {
		goto t
	}
	aI = U & -8
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if bY == 1 {
		goto ak
	}
t:
	aJ = aG - 1
	if aJ != 0 {
		T = T + 4
		aG = aJ
		goto aj
	}
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8603849
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aK = 0
	aL = m.G0
	aM = aL + -64
	m.G0 = aM
	m.StepsLeft = b - 1
	d = Fn5667(m, aL+-56, aI)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aN == bZ {
		y = aK
		goto u
	}
	g = aN
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if l&7 == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(g) < uint32(b0) {
		goto am
	}
	aO = 1
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2+g<<(uint(aP)%32))))
	if base.B2i32(base.B2i32(l&aO == V)|base.B2i32(uint32(W) <= uint32(g)) == V)|(base.B2i32(l&aP == V)|aQ&aO) != 0 {
		x = W
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if b3 != p {
		x = W
		goto j
	}
	y = aQ & -4
u:
	m.G0 = aM - -64
	if y != 0 {
		ao = y
		goto h
	}
	goto E
af:
	S = aE
	goto ag
ah:
	aF = S
	goto ai
an:
	y = aK
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g + 1
	m.StepsLeft = b - 1
	Fn2594(m, d)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aU != b9 {
		g = aU
		goto al
	}
	goto an
j:
	aR = 0
	if base.B2i32(l&1 == aR)|base.B2i32(uint32(x) <= uint32(g)) == aR {
		goto ao
	}
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(b6+g<<2)))
	if aS&1 != 0 {
		goto aq
	}
	aT = 0
	if base.B2i32(l&2 == aT)|(base.B2i32(l&8 == aT)|base.B2i32(uint32(aS) < 4))&base.B2i32(uint32(g) < uint32(x)) != 0 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b8 + 1
	goto d
am:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = b1
	goto j
ao:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	b5 = b4 + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(b5)
	goto ap
aq:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b7 + 1
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8603817
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ca = *(*int32)(unsafe.Add(a, 8))
	i = ca
	aX = 0
	goto G
H:
	a2 = aY - a1<<(uint(a0)%32)
	goto I
J:
	a5 = aY - a4<<2
	goto K
L:
	G = 0
	goto q
M:
	Y = a7
	goto N
O:
	q = Y
	goto P
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a8 = Z + 8
	if a8 != 0 {
		goto ar
	}
	aa = 4
as:
	if aa != 0 {
		goto at
	}
	a9 = 4
au:
	ba = 0
	r = ba
	ab = n
	A = ba
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(ab-r)>>1) + r
	if uint32(n) <= uint32(s) {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q+s<<4)+4))
	if uint32(z) < uint32(cc) {
		goto aw
	}
	B = s
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) < uint32(r) {
		D = A
		goto k
	}
	if uint32(n) <= uint32(B) {
		goto a
	}
	C = q + B<<4
	cd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(z) < uint32(cd+ce) {
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bb != -1 {
		B = bb
		goto ax
	}
	D = A
k:
	ad = s + 1
	ae = ab
	af = D
az:
	if uint32(ad) < uint32(ae) {
		r = ad
		ab = ae
		A = af
		goto av
	}
	G = af
	goto q
ar:
	aa = a8
	goto as
at:
	a9 = aa
	goto au
aw:
	ad = r
	ae = s
	af = A
	goto az
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac == -1 {
		goto aA
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(cf) <= uint32(ac) {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a9+ac<<2)))
	D = cg & -8
	goto k
aA:
	D = 0
	goto k
S:
	ah = t
	ai = u
	goto V
U:
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bc != -1 {
		E = bc
		goto T
	}
	goto p
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aj == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cn) <= uint32(bd) {
		goto r
	}
	be = aj + 8
	if be != 0 {
		goto aB
	}
	ak = 4
aC:
	if ak != 0 {
		goto aD
	}
	bf = 4
aE:
	co = *(*int32)(unsafe.Add(a, uint32(bd<<2+bf)))
	bg = co & -8
	if bg == 0 {
		goto e
	}
	bh = bg
	goto X
aB:
	ak = be
	goto aC
aD:
	bf = ak
	goto aE
c:
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bF != 0 {
		j = bF
		goto Y
	}
	goto e
l:
	J = j
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if uint32(br) <= 14 {
		goto aG
	}
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bt != 0 {
		J = bt
		goto aF
	}
	goto i
v:
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if uint32(p) < uint32(cq) {
		goto c
	}
	goto l
Z:
	if al != 8 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bi != 0 {
		goto aI
	}
aJ:
	goto i
aI:
	H = bi
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if uint32(bj) <= 14 {
		goto aL
	}
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bl != 0 {
		H = bl
		goto aK
	}
	goto aJ
aL:
	bk = int32(1) << (uint(bj) % 32)
	if bk&19871 != 0 {
		bq = H
		goto v
	}
	if bk&12384 != 0 {
		goto l
	}
	goto aM
aa:
	I = bm
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if uint32(bn) <= 14 {
		goto aO
	}
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bp != 0 {
		I = bp
		goto aN
	}
	goto i
aO:
	bo = int32(1) << (uint(bn) % 32)
	if bo&19871 != 0 {
		bq = I
		goto v
	}
	if bo&12384 != 0 {
		goto l
	}
	goto aP
aQ:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if uint32(cs) <= uint32(p) {
		goto e
	}
	bu = 0
	bv = m.G0
	bw = bv + -64
	m.G0 = bw
	m.StepsLeft = b - 1
	e = Fn5667(m, bv+-56, j)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bx == ct {
		L = bu
		goto w
	}
	h = bx
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if o&7 == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(h) < uint32(cu) {
		goto aS
	}
	by = 1
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = 2
	cw = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bA = *(*int32)(unsafe.Add(a, uint32(cw+h<<(uint(bz)%32))))
	if base.B2i32(base.B2i32(o&by == am)|base.B2i32(uint32(an) <= uint32(h)) == am)|(base.B2i32(o&bz == am)|bA&by) != 0 {
		K = an
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if cx != p {
		K = an
		goto m
	}
	L = bA & -4
w:
	m.G0 = bw - -64
	if L != 0 {
		ao = L
		goto h
	}
	goto c
aG:
	bs = int32(1) << (uint(br) % 32)
	if bs&19871 != 0 {
		goto aQ
	}
	if bs&12384 != 0 {
		goto e
	}
	goto aH
aT:
	L = bu
	goto w
f:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = h + 1
	m.StepsLeft = b - 1
	Fn2594(m, e)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bE != cD {
		h = bE
		goto aR
	}
	goto aT
m:
	bB = 0
	if base.B2i32(o&1 == bB)|base.B2i32(uint32(K) <= uint32(h)) == bB {
		goto aU
	}
aV:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(cA+h<<2)))
	if bC&1 != 0 {
		goto aW
	}
	bD = 0
	if base.B2i32(o&2 == bD)|(base.B2i32(o&8 == bD)|base.B2i32(uint32(bC) < 4))&base.B2i32(uint32(h) < uint32(K)) != 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cC + 1
	goto f
aS:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = cv
	goto m
aU:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	cz = cy + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(cz)
	goto aV
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cB + 1
	goto f
}
func Fn5761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b, ac, z, A, ad, e, ae, B, o, C, f, d, D, af, h int32
	var E, p, F, G, q, H, I, r, g, s, ag, ah, t, i, J, ai int32
	var j, K, k, L, l, u, N, aj, ak, v, al, am, O, P, Q, R int32
	var w, S, an, ao, T, U, V, n, x, ap, aq, ar, as, W, at, X int32
	var au, Y, av, aw, Z, ax, ay, az, y, aA, aB, aa, aC, aD int32
	var aE, aF, aG, aH, aI, aJ int64
	ab = m.G0
	b = ab - 160
	m.G0 = b
	if 2 < uint32(l1) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	A = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 | 1
	o = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	if 500001 <= uint32(e) {
		goto g
	}
	f = e + 3
	if 6 <= uint32(e) {
		goto h
	}
	O = o
	P = 0
i:
	Q = 3
	R = O + P<<(uint(Q)%32)
	w = R
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = -523986010112
	S = w + 8
	if uint32(S) < uint32(R+f<<(uint(Q)%32)) {
		w = S
		goto j
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao + f
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = -506806140923
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	U = T + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	if e != 0 {
		goto k
	}
	X = U
l:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(X-16))) = aH
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(av+aw<<3))) = aI
	m.StepsLeft = c - 1
	Z = Fn5158(m, l0, b+24, Y)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		goto m
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	y = Z
a:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8637672
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != aa {
		goto o
	}
p:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	m.G0 = b + 160
	m.StepsLeft = c
	return y
g:
	C = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 118, C, 1)
	a = m.M
	c = m.StepsLeft
	y = C
	goto a
h:
	d = b + 56
	D = b + 80
	if f == 1 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = 1
	if f == E {
		goto s
	}
	q = f + h
	if base.B2i32(uint32(q) < uint32(f))|base.B2i32(134217727 < uint32(q)) != 0 {
		r = 0
		goto b
	}
	H = 1
	I = 3
	r = int32(uint32(H<<(uint(0-base.I32_clz(q<<(uint(I)%32)-H))%32)) >> (uint(I) % 32))
b:
	g = r
c:
	if g == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah != D {
		goto u
	}
	t = g
v:
	m.StepsLeft = c - 1
	i = Fn163(m, d, t)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto w
	}
x:
	v = base.B2i32(i != 0)
d:
	if v == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O = am
	P = al
	goto i
u:
	m.StepsLeft = c - 1
	k = Fn163(m, d, g)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto z
	}
A:
	v = base.B2i32(k != 0)
	goto d
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af == D {
		t = 16
		goto v
	}
	goto r
s:
	if h == 0 {
		r = E
		goto b
	}
	if 134217727 < uint32(h) {
		g = 0
		goto c
	}
	p = 1
	F = h << (uint(p) % 32)
	G = F << 3
	g = base.B2i32(7 < uint32(p<<(uint(0-base.I32_clz(G-p))%32)-G)) | F
	goto c
t:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&1 != 0 {
		goto B
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(ag)
C:
	v = 0
	goto d
B:
	m.StepsLeft = c - 1
	Fn6732(m, s&-2)
	a = m.M
	c = m.StepsLeft
	goto C
w:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = j + J
	if !(uint32(K) < uint32(J+ai<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
		goto x
	}
	aE = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(j+i))) = aE
	j = j + 8
	goto D
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = 0
	u = L
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = l + L
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(N) < uint32(u+aj<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, u)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
		goto A
	}
	aF = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l+k))) = aF
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = l + 8
	u = ak
	goto E
y:
	y = 0
	goto a
k:
	V = 0
	n = V
	x = V
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ap) <= uint32(x) {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aG = *(*int64)(unsafe.Add(a, uint32(as+n)))
	*(*int64)(unsafe.Add(a, uint32(aq+n))) = aG
	W = x + 1
	if e != W {
		n = n + 8
		x = W
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = at
	goto l
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(ax-16))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aJ | -498216206336
	goto n
o:
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto p
}
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, P, d, Q, n, R, o, S, T, U, V, W, X, z, A, p int32
	var Y, Z, B, q, aa, ab, ac, ad, i, ae, af, j, r, s, t, ag int32
	var ah, u, g, ai, v, C, c, D, E, aj, F, ak, al, am, an, ao int32
	var ap, aq, ar, k, G, H, e, I, J, w, K, x, L, N, h int32
	var O, l, as, at, f int64
	y = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto f
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	V = *(*int32)(unsafe.Add(a, uint32(U)+296))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+568))
	if V == X {
		goto h
	}
	z = 50000
i:
	if uint32(z) <= uint32(T) {
		goto j
	}
	if l5 != 0 {
		goto k
	}
	q = 0
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	i = (q+ad)<<3 - -64
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ae) < uint32(i) {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = (0-r)&7 + r
	t = s + i
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(ag) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	if s != 0 {
		g = s
		goto c
	}
b:
	m.StepsLeft = b - 1
	ah = Fn2611(m, l0, i)
	a = m.M
	b = m.StepsLeft
	u = ah
n:
	if u != 0 {
		g = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	h = y
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	goto g
h:
	z = 51000
	goto i
j:
	A = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1304)))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+1304)) = uint8(Z)
	m.StepsLeft = b - 1
	Fn1069(m, l1, 135, A)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if base.B2i32(B < 2)|base.B2i32(B == 3) == A {
		goto o
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(p)+1304)) = uint8(Y)
	h = y
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 4
	goto p
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ai + 1
	if l5 != 0 {
		goto q
	}
r:
	v = 3
	C = q << (uint(v) % 32)
	c = g + C
	as = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = at
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+832))
	if ao&v != v {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
u:
	aq = *(*int32)(unsafe.Add(a, uint32(E)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	k = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if k == 0 {
		h = c
		goto a
	}
	G = k & 7
	H = 0
	if 8 <= uint32(k) {
		goto v
	}
	K = H
w:
	x = C + K<<3 + g - -64
	L = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = -523986010112
	N = L - 1
	if N != 0 {
		x = x + 8
		L = N
		goto x
	}
	h = c
	goto a
k:
	q = 4
	goto l
m:
	m.StepsLeft = b - 1
	af = Fn2612(m, l0, i)
	a = m.M
	b = m.StepsLeft
	u = af
	goto n
q:
	l = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(g))) = l
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if ap&2048 == 0 {
		goto u
	}
	goto t
v:
	e = c
	I = H
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e+120))) = f
	*(*int64)(unsafe.Add(a, uint32(e+112))) = f
	*(*int64)(unsafe.Add(a, uint32(e+104))) = f
	*(*int64)(unsafe.Add(a, uint32(e+96))) = f
	*(*int64)(unsafe.Add(a, uint32(e+88))) = f
	*(*int64)(unsafe.Add(a, uint32(e+80))) = f
	*(*int64)(unsafe.Add(a, uint32(e+72))) = f
	J = e - -64
	*(*int64)(unsafe.Add(a, uint32(J))) = f
	w = I + 8
	if k&-8 != w {
		e = J
		I = w
		goto y
	}
	if G == 0 {
		h = c
		goto a
	}
	K = w
	goto w
}
func Fn6193(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, c, h, g, n, o, B, R, aW, aX, S, T, U, p, aY, q int32
	var aZ, d, V, W, a0, a1, a2, a3, a4, C, X, D, E, a5, a6, Y int32
	var Z, aa, ab, a7, ac, a8, F, r, s, a9, e, ad, ae, ba, bb, bc int32
	var bd, be, G, af, H, I, bf, bg, ag, ah, ai, aj, bh, ak, bi, al int32
	var t, bj, f, am, an, bk, bl, bm, bn, bo, J, ao, K, L, bp, bq int32
	var ap, aq, ar, as, br, at, bs, u, bt, au, bu, av, i, aw, ax, bv int32
	var bw, bx, by, bz, bA, bB, ay, bC int32
	var az, aA, v, aB, w, aC, aD, aE, aF, aG, aH, x, aI, y, aJ, aK int64
	var aL, N, aM, z, aN, A, aO, aP, aQ, aR int64
	var j, O, aS, k, P, aT, l, Q, aU float64
	aV = m.G0
	c = aV - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if n == 45 {
		goto l
	}
	if uint32((n-48)&65535) < 10 {
		S = g
		T = n
		goto f
	}
	R = h - g
	if base.B2i32(n != 78)|base.B2i32(R&-2 != 6) != 0 {
		i = g
		aw = n
		ax = R
		goto g
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if aW != 97 {
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if aX != 78 {
		goto a
	}
m:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = ay
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto b
g:
	if base.B2i32(ax&-2 != 16)|base.B2i32(aw&65535 != 73) != 0 {
		goto a
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if bv != 110 {
		goto a
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bw != 102 {
		goto a
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if bx != 105 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if by != 110 {
		goto a
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	if bz != 105 {
		goto a
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	if bA != 116 {
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	if bB == 121 {
		goto m
	}
	goto a
f:
	U = T - 48
	p = S + 2
	if U&255|base.B2i32(h == p) == 0 {
		goto n
	}
	aF = base.I64_extend_i32_u(U) & 255
	if uint32(h) <= uint32(p) {
		aQ = aF
		goto h
	}
	F = p
	aG = aF
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if 10 <= uint32((r-48)&65535) {
		goto p
	}
	N = aG*10 + base.I64_extend_i32_u(r)&15
	if uint64(N) < 9007199254740992 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	t = c + 8
	bj = m.G0
	f = bj - 48
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	l = Fn1804(m, am, an, f+44)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bk != an {
		goto r
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	m.StepsLeft = b - 1
	bl = Fn1788(m, f+8, l, f+4)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	J = bn - bo
	if bm != int32(uint32(J)>>1) {
		goto i
	}
	if 2 <= uint32(J) {
		goto s
	}
t:
	aN = base.I64_reinterpret_f64(l)
	A = aN & 9223372036854775807
	ar = base.B2i32(aN < 0)
	aO = 9218868437227405312
	Q = float64(0)
	if base.F64_eq(l, Q) != 0 {
		goto u
	}
	aU = base.F64_add(base.F64_trunc(l), Q)
v:
	if base.B2i32(base.B2i32(uint64(A-1) < 4503599627370495)&ar|base.B2i32(A == aO)|base.B2i32(uint64(aO) < uint64(A))|base.B2i32(uint64(A-4503599627370496) < 9214364837600034816)&ar == 0)&base.F64_eq(aU, l) == 0 {
		goto w
	}
	if base.F64_ge(l, float64(9.007199254740992e+15)) != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(l)
c:
	m.G0 = f + 48
	goto b
l:
	o = g + 2
	if h == o {
		goto y
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32((B-48)&65535) < 10 {
		S = o
		T = B
		goto f
	}
	i = o
	aw = B
	ax = h - o
	goto g
y:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto b
n:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aY != 46 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
		*(*int64)(unsafe.Add(a, uint32(l0))) = aE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	q = c + 24
	aZ = m.G0
	d = aZ - 48
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	j = Fn1804(m, V, W, d+44)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a0 != W {
		goto z
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	m.StepsLeft = b - 1
	a1 = Fn1788(m, d+8, j, d+4)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	C = a3 - a4
	if a2 != int32(uint32(C)>>1) {
		goto j
	}
	if 2 <= uint32(C) {
		goto A
	}
B:
	aB = base.I64_reinterpret_f64(j)
	w = aB & 9223372036854775807
	aa = base.B2i32(aB < 0)
	aC = 9218868437227405312
	O = float64(0)
	if base.F64_eq(j, O) != 0 {
		goto C
	}
	aS = base.F64_add(base.F64_trunc(j), O)
D:
	if base.B2i32(base.B2i32(uint64(w-1) < 4503599627370495)&aa|base.B2i32(w == aC)|base.B2i32(uint64(aC) < uint64(w))|base.B2i32(uint64(w-4503599627370496) < 9214364837600034816)&aa == 0)&base.F64_eq(aS, j) == 0 {
		goto E
	}
	if base.F64_ge(j, float64(9.007199254740992e+15)) != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(j)
d:
	m.G0 = d + 48
	goto b
z:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto d
j:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto d
A:
	X = C & -2
	D = a1
	E = V
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if a5 != a6 {
		goto j
	}
	Y = 2
	Z = X - Y
	if Z != 0 {
		X = Z
		D = D + 1
		E = E + Y
		goto G
	}
	goto B
C:
	aS = O
	goto D
E:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = ab
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	goto d
F:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = ac
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	goto d
h:
	u = l0 + 9
	if n == 45 {
		goto H
	}
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	av = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	*(*int32)(unsafe.Add(a, uint32(u)+3)) = av
	goto b
p:
	if base.B2i32(r != 101)&base.B2i32(r != 46) != 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
		*(*int64)(unsafe.Add(a, uint32(l0))) = aL
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	s = c + 16
	a9 = m.G0
	e = a9 - 48
	m.G0 = e
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	k = Fn1804(m, ad, ae, e+44)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ba != ae {
		goto I
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	m.StepsLeft = b - 1
	bb = Fn1788(m, e+8, k, e+4)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	G = bd - be
	if bc != int32(uint32(G)>>1) {
		goto k
	}
	if 2 <= uint32(G) {
		goto J
	}
K:
	aI = base.I64_reinterpret_f64(k)
	y = aI & 9223372036854775807
	ai = base.B2i32(aI < 0)
	aJ = 9218868437227405312
	P = float64(0)
	if base.F64_eq(k, P) != 0 {
		goto L
	}
	aT = base.F64_add(base.F64_trunc(k), P)
M:
	if base.B2i32(base.B2i32(uint64(y-1) < 4503599627370495)&ai|base.B2i32(y == aJ)|base.B2i32(uint64(aJ) < uint64(y))|base.B2i32(uint64(y-4503599627370496) < 9214364837600034816)&ai == 0)&base.F64_eq(aT, k) == 0 {
		goto N
	}
	if base.F64_ge(k, float64(9.007199254740992e+15)) != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(k)
e:
	m.G0 = e + 48
	goto b
I:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto e
k:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto e
J:
	af = G & -2
	H = bb
	I = ad
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if bf != bg {
		goto k
	}
	ag = 2
	ah = af - ag
	if ah != 0 {
		af = ah
		H = H + 1
		I = I + ag
		goto P
	}
	goto K
L:
	aT = P
	goto M
N:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = aj
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	goto e
O:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = ak
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	goto e
q:
	al = F + 2
	if uint32(h) <= uint32(al) {
		aQ = N
		goto h
	}
	F = al
	aG = N
	goto o
r:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
i:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto c
s:
	ao = J & -2
	K = bl
	L = am
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if bp != bq {
		goto i
	}
	ap = 2
	aq = ao - ap
	if aq != 0 {
		ao = aq
		K = K + 1
		L = L + ap
		goto Q
	}
	goto t
u:
	aU = Q
	goto v
w:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = as
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	goto c
x:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = at
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	goto c
H:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	au = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	*(*int32)(unsafe.Add(a, uint32(u)+3)) = au
	goto b
}
func Fn6305(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var ad, h, i, q, w, x, y, z, r, A, j, ae, af, B, b, ag int32
	var ah, C, ai, aj, ak, al, d, D, am, an, E, ao, ap, aq, ar, as int32
	var at, au, av, aw, k, F, G, H, s, ax, I, ay, f, J, K, t int32
	var o, p, u, L, c, az, aA, N, aB, aC, aD, aE, e, O, aF, aG int32
	var P, aH, aI, aJ, aK, aL, aM, aN, aO, aP, l, Q, R, S, v, aQ int32
	var T, aR, g, U, V int32
	var n, W, X, Y, Z, aa, ab, ac int64
	ad = m.G0
	h = ad - 1024
	m.G0 = h
	if uint64(l1) < 18446743528248705024 {
		goto g
	}
	n = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(l1)))
h:
	i = base.I32_wrap_i64(int64(uint64(n)>>52)) & 2047
	if base.B2i32(uint32(i) < 1023)|base.B2i32(1082 < uint32(i)) == 0 {
		goto i
	}
	j = 0
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae-16))))
	if af&8 != 0 {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if L != 0 {
		g = L
		goto c
	}
	c = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az-16))))
	if aA&8 != 0 {
		e = c
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aa&-4294967296 == -515396075520 {
		e = c
		goto a
	}
	N = base.I32_wrap_i64(aa)
	if N == 0 {
		e = c
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(N+40)))
	if base.B2i32(ab&8 == 0) == 0 {
		goto m
	}
	if ab&16 == 0 {
		e = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aB != 0 {
		e = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aC != 0 {
		e = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aD != 0 {
		e = 1
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	e = base.B2i32(aE != 0)
a:
	O = e
n:
	if O != 0 {
		g = c
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF-16))))
	if aG&8 == 0 {
		g = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 25489056 {
		g = c
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aK == 0 {
		g = c
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto o
	}
	Q = 25494368
	if uint32(l) < uint32(Q) {
		goto p
	}
	R = Q
q:
	if uint32(l) < 25494080 {
		goto r
	}
	S = R
s:
	v = base.I32_div_s(l-S, int32(24))
	if base.B2i32(14 < uint32(v))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(v)%32))&1 == 0) != 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[36])))
	T = aQ
u:
	aR = base.I32_div_u_s(aM-aN, T)
	g = aR
c:
	if uint32(g) < uint32(l3) {
		goto v
	}
	U = l3 - l2
	if U == 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if ac&-4294967296 != -523986010112 {
		goto w
	}
	V = 0
x:
	base.MemoryFill(m, V+l2, j, U)
e:
	m.G0 = h + 1024
	return
g:
	n = l1
	goto h
i:
	q = (i - 1023) & 65535
	w = 52
	if 1076 <= uint32(i) {
		goto y
	}
	W = int64(uint64(n) >> (uint(base.I64_extend_i32_u(w-q)) % 64))
z:
	x = base.I32_wrap_i64(W)
	y = 1
	z = y << (uint(q) % 32)
	if uint32(i) < 1031 {
		goto A
	}
	r = x
B:
	if n < 0 {
		goto C
	}
	A = r
D:
	j = A
	goto j
y:
	W = n << (uint(base.I64_extend_i32_u(q-w)) % 64)
	goto z
A:
	r = int32(int64(x&(z-y)) + int64(z))
	goto B
C:
	A = 0 - r
	goto D
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(l3) < uint32(l2) {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if B != 0 {
		f = B
		goto d
	}
	b = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag-16))))
	if ah&8 != 0 {
		d = b
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if X&-4294967296 == -515396075520 {
		d = b
		goto b
	}
	C = base.I32_wrap_i64(X)
	if C == 0 {
		d = b
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(Y&8 == 0) == 0 {
		goto G
	}
	if Y&16 == 0 {
		d = b
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ai != 0 {
		d = b
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aj != 0 {
		d = b
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ak != 0 {
		d = 1
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(al != 0)
b:
	D = d
H:
	if D != 0 {
		f = b
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am-16))))
	if an&8 == 0 {
		f = b
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != 25489056 {
		f = b
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ar == 0 {
		f = b
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(E+16)))
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto I
	}
	F = 25494368
	if uint32(k) < uint32(F) {
		goto J
	}
	G = F
K:
	if uint32(k) < 25494080 {
		goto L
	}
	H = G
M:
	s = base.I32_div_s(k-H, int32(24))
	if base.B2i32(14 < uint32(s))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(s)%32))&1 == 0) != 0 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[36])))
	I = ax
O:
	ay = base.I32_div_u_s(at-au, I)
	f = ay
d:
	if uint32(f) < uint32(l3) {
		goto E
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if Z&-4294967296 != -523986010112 {
		goto P
	}
	J = 0
Q:
	K = J + l2
	t = l3 - l2
	o = t & 1023
	if 1024 <= uint32(t) {
		goto R
	}
	if o != 0 {
		goto S
	}
T:
	u = 0
f:
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, u+K, h, o)
	goto e
G:
	D = 1
	goto H
N:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
I:
	I = 1
	goto O
J:
	G = 25494080
	goto K
L:
	H = 25493792
	goto M
P:
	J = base.I32_wrap_i64(Z)
	goto Q
R:
	base.MemoryFill(m, h, j, int32(1024))
	p = t & -1024
	if p == 0 {
		u = p
		goto f
	}
	base.MemoryFill(m, K, j, p)
	u = p
	goto f
S:
	base.MemoryFill(m, h, j, o)
	goto T
m:
	O = 1
	goto n
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
o:
	T = 1
	goto u
p:
	R = 25494080
	goto q
r:
	S = 25493792
	goto s
w:
	V = base.I32_wrap_i64(ac)
	goto x
}
func Fn6310(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var W, i, n, f, X, Y, u, b, Z, aa, v, ab, ac, ad, ae, d int32
	var w, af, ag, x, ah, ai, aj, ak, al, am, an, ao, ap, j, y, z int32
	var A, q, aq, B, ar, g, C, D, r, o, p, s, E, c, as, at int32
	var F, au, av, aw, ax, e, G, ay, az, H, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, k, I, J, K, t, aJ, L, aK, h, N, O int32
	var l, P float64
	var Q, R, S, T, U, V int64
	W = m.G0
	i = W - 1024
	m.G0 = i
	if uint64(l1) < 18446743528248705024 {
		goto h
	}
	l = base.F64_convert_i32_s(base.I32_wrap_i64(l1))
i:
	if base.F64_gt(l, float64(0)) == 0 {
		f = 0
		goto e
	}
	if base.F64_ge(l, float64(255)) != 0 {
		f = 255
		goto e
	}
	n = base.I32_trunc_sat_f64_u(l)
	P = base.F64_sub(l, base.F64_convert_i32_u(n))
	if base.F64_eq(P, float64(0.5)) != 0 {
		goto j
	}
	f = base.F64_gt(P, float64(0.5)) + n
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X-16))))
	if Y&8 != 0 {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if E != 0 {
		h = E
		goto c
	}
	c = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as-16))))
	if at&8 != 0 {
		e = c
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if T&-4294967296 == -515396075520 {
		e = c
		goto a
	}
	F = base.I32_wrap_i64(T)
	if F == 0 {
		e = c
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(F+40)))
	if base.B2i32(U&8 == 0) == 0 {
		goto m
	}
	if U&16 == 0 {
		e = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if au != 0 {
		e = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if av != 0 {
		e = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aw != 0 {
		e = 1
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	e = base.B2i32(ax != 0)
a:
	G = e
n:
	if G != 0 {
		h = c
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay-16))))
	if az&8 == 0 {
		h = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 25489056 {
		h = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aD == 0 {
		h = c
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H+16)))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto o
	}
	I = 25494368
	if uint32(k) < uint32(I) {
		goto p
	}
	J = I
q:
	if uint32(k) < 25494080 {
		goto r
	}
	K = J
s:
	t = base.I32_div_s(k-K, int32(24))
	if base.B2i32(14 < uint32(t))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(t)%32))&1 == 0) != 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[36])))
	L = aJ
u:
	aK = base.I32_div_u_s(aF-aG, L)
	h = aK
c:
	if uint32(h) < uint32(l3) {
		goto v
	}
	N = l3 - l2
	if N == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if V&-4294967296 != -523986010112 {
		goto w
	}
	O = 0
x:
	base.MemoryFill(m, O+l2, f, N)
f:
	m.G0 = i + 1024
	return
h:
	l = base.F64_reinterpret_i64(l1)
	goto i
j:
	f = n&1 + n
	goto e
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(l3) < uint32(l2) {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u != 0 {
		g = u
		goto d
	}
	b = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z-16))))
	if aa&8 != 0 {
		d = b
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if Q&-4294967296 == -515396075520 {
		d = b
		goto b
	}
	v = base.I32_wrap_i64(Q)
	if v == 0 {
		d = b
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(v+40)))
	if base.B2i32(R&8 == 0) == 0 {
		goto A
	}
	if R&16 == 0 {
		d = b
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ab != 0 {
		d = b
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ac != 0 {
		d = b
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ad != 0 {
		d = 1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(ae != 0)
b:
	w = d
B:
	if w != 0 {
		g = b
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af-16))))
	if ag&8 == 0 {
		g = b
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 25489056 {
		g = b
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		g = b
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(x+16)))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(uint32(j) < 25493792)|base.B2i32(25494656 <= uint32(j)) != 0 {
		goto C
	}
	y = 25494368
	if uint32(j) < uint32(y) {
		goto D
	}
	z = y
E:
	if uint32(j) < 25494080 {
		goto F
	}
	A = z
G:
	q = base.I32_div_s(j-A, int32(24))
	if base.B2i32(14 < uint32(q))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(q)%32))&1 == 0) != 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[36])))
	B = aq
I:
	ar = base.I32_div_u_s(am-an, B)
	g = ar
d:
	if uint32(g) < uint32(l3) {
		goto y
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if S&-4294967296 != -523986010112 {
		goto J
	}
	C = 0
K:
	D = C + l2
	r = l3 - l2
	o = r & 1023
	if 1024 <= uint32(r) {
		goto L
	}
	if o != 0 {
		goto M
	}
N:
	s = 0
g:
	if o == 0 {
		goto f
	}
	base.MemoryCopy(m, s+D, i, o)
	goto f
A:
	w = 1
	goto B
H:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
C:
	B = 1
	goto I
D:
	z = 25494080
	goto E
F:
	A = 25493792
	goto G
J:
	C = base.I32_wrap_i64(S)
	goto K
L:
	base.MemoryFill(m, i, f, int32(1024))
	p = r & -1024
	if p == 0 {
		s = p
		goto g
	}
	base.MemoryFill(m, D, f, p)
	s = p
	goto g
M:
	base.MemoryFill(m, i, f, o)
	goto N
m:
	G = 1
	goto n
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
o:
	L = 1
	goto u
p:
	J = 25494080
	goto q
r:
	K = 25493792
	goto s
w:
	O = base.I32_wrap_i64(V)
	goto x
}
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, n, N, O, P, Q, o, d, e, R, S, g, p, q, r int32
	var T, U, s, c, t, h, i, V, W, j, u, v, w, X, Y, k int32
	var Z, z, l, A, aa, B, ab, ac, f, C, x, ad, D, E, F, ae int32
	var af, G, y, ag, ah, H, ai, aj, ak, I, al, am int32
	var J, an, ao int64
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K+52)))
	n = *(*int32)(unsafe.Add(a, uint32(L+8)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(l1) < uint32(N) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618158
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617898
	base.Wasm_trap_unreachable()
	for {
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(n+16)))
	P = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if uint32(O-P) < uint32(l3) {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = Q + l1<<2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac == 0 {
		goto l
	}
	f = 5
	C = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = f + l2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ad == 1 {
		goto c
	}
	D = x - 5
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = E + f
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae == 1 {
		goto n
	}
	G = E
o:
	y = G + f
	ag = *(*int32)(unsafe.Add(a, uint32(y-5)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if ag == ah {
		goto p
	}
d:
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ak)
c:
	I = C + 1
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(I) < uint32(al) {
		f = f + 8
		C = I
		goto m
	}
b:
	m.StepsLeft = b
	return 1
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(R) <= 35 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = (0-p)&7 + p
	r = q + 36
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(T) < uint32(r))|base.B2i32(uint32(r) < uint32(p)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	if q != 0 {
		c = q
		goto f
	}
e:
	m.StepsLeft = b - 1
	U = Fn2611(m, e, 36)
	a = m.M
	b = m.StepsLeft
	s = U
r:
	if s != 0 {
		c = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto a
f:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = J
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 8
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	if l3 == t {
		goto b
	}
	if 536870912 <= uint32(l3) {
		goto s
	}
	i = l3 << 3
	V = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(V) < uint32(i) {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if j == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = (0-u)&7 + u
	w = v + i
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(X) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	if v != 0 {
		k = v
		goto h
	}
g:
	m.StepsLeft = b - 1
	Y = Fn2611(m, h, i)
	a = m.M
	b = m.StepsLeft
	k = Y
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if k == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Z == 0 {
		goto b
	}
	z = 0
	l = z
	A = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l+l2)))
	*(*int64)(unsafe.Add(a, uint32(aa+l))) = an
	B = A + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(B) < uint32(ab) {
		l = l + 8
		A = B
		goto u
	}
	goto b
q:
	m.StepsLeft = b - 1
	S = Fn2612(m, e, 36)
	a = m.M
	b = m.StepsLeft
	s = S
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
t:
	m.StepsLeft = b - 1
	W = Fn2612(m, h, i)
	a = m.M
	b = m.StepsLeft
	k = W
	goto h
l:
	m.StepsLeft = b
	return 1
n:
	ao = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(F-5))) = ao
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = af
	goto o
p:
	H = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y-H))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x-H))))
	if ai == aj {
		goto c
	}
	goto d
	goto d
}
func Fn6459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, af, B, C, ag, D, ah, ai, E, aj, ak, c, F, al, d, e int32
	var G, u, H, v, i, j, am, I, J, K, L, w, N, O, P, x int32
	var k, Q, R, an, S, T, U, V, f, ao, W, l, y, ap, X, Y int32
	var Z, n, z, o, aa, ab, A, ac, ad, g, aq, h, ar, as, at, p int32
	var ae, au, q, av, aw, r, ax, ay, s, az int32
	var aA, aB, aC, aD, aE int64
	t = 0
	af = m.G0
	B = af - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if uint32(C) < uint32(ah) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = m.G0
	s = ay - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	m.StepsLeft = b - 1
	az = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = az
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G0
	r = aw - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	m.StepsLeft = b - 1
	ax = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ax
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = 0
	au = m.G0
	q = au - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	m.StepsLeft = b - 1
	av = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = av
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(D)+88))
	E = ai + C*36
	aj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = l0 + 4
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == al {
		goto j
	}
	W = F
k:
	l = 1
	y = W + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	if y == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = 12
	Y = ap + y*X
	*(*int32)(unsafe.Add(a, uint32(Y-X))) = ak - aj
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Y-8))) = aC
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Z) < 2 {
		p = l
		goto b
	}
	n = Z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = n - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(o) <= uint32(z) {
		goto h
	}
	aa = 1
	ab = int32(uint32(n) >> (uint(aa) % 32))
	A = ab - aa
	if uint32(o) <= uint32(A) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = 12
	g = ac + z*ad
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ac + A*ad
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aq) <= uint32(ar) {
		p = l
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	aD = *(*int64)(unsafe.Add(a, uint32(g)))
	aE = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aE
	*(*int64)(unsafe.Add(a, uint32(h))) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as
	if 3 < uint32(n) {
		n = ab
		goto l
	}
	p = l
b:
	m.G0 = B + 16
	m.StepsLeft = b
	return p
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 12 {
		goto m
	}
	G = 0
	m.StepsLeft = b - 1
	u = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if u == G {
		f = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 0 {
		goto n
	}
c:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	f = K
a:
	if f == 0 {
		p = t
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = ao
	goto k
d:
	f = V
	goto a
e:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	V = 1
	goto d
o:
	w = 1
	N = 0
	O = e * 24
	P = e<<(uint(w)%32) | base.B2i32(11 < uint32(w<<(uint(N-base.I32_clz(O-w))%32)-O))
	m.StepsLeft = b - 1
	x = Fn1061(m, P*12)
	a = m.M
	b = m.StepsLeft
	if x == N {
		V = t
		goto d
	}
	k = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = k + x
	R = d + k
	an = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = an
	aB = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = aB
	S = k + 12
	if uint32(d+S) < uint32(d+e*12) {
		k = S
		goto p
	}
	T = x
	U = P
	goto e
q:
	m.StepsLeft = b - 1
	L = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		T = L
		U = 1
		goto e
	}
	f = 0
	goto a
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto q
	}
	if uint32(e) < 89478486 {
		goto o
	}
	f = 0
	goto a
n:
	v = 12
	i = u
	j = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = am
	aA = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aA
	I = 12
	J = j + I
	if uint32(J) < uint32(H*v+v) {
		i = i + I
		j = J
		goto r
	}
	goto c
	goto c
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var du uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bO, P, bP, dv, bQ, g, bR, dw, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, aF, b0, k, b1, aG, v, Q, aH, b2, aI, b3, b4, w, aJ, R int32
	var x, dx, S, T, dy, dz, aK, dA, dB, b5, U, aL, aM, aN, y, aO int32
	var z, dC, V, W, dD, dE, b6, dF, aP, aQ, X, aR, dG, dH, b7, dI int32
	var b8, aS, b9, dJ, ca, dK, aT, cb, aU, dL, dM, dN, aV, dO, dP, Y int32
	var dQ, dR, cc, dS, l, cd, dT, ce, h, cf, dU, cg, ch, ci, cj, ck int32
	var cl, cm, cn, aW, co, n, cp, aX, A, Z, aY, cq, aZ, cr, cs, B int32
	var a0, aa, C, dV, ab, ac, dW, dX, a1, dY, dZ, ct, ad, a2, a3, a4 int32
	var D, a5, E, d0, ae, af, d1, d2, cu, d3, a6, a7, ag, a8, d4, d5 int32
	var cv, d6, cw, a9, cx, d7, cy, d8, ah, cz, d9, cA, i, cB, ea, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, ba, cK, o, cL, bb, F, ai, bc, cM int32
	var bd, cN, cO, G, be, aj, H, eb, ak, al, ec, ed, bf, ee, ef, cP int32
	var am, bg, bh, bi, I, bj, J, eg, an, ao, eh, ei, cQ, ej, bk, bl int32
	var ap, bm, ek, el, cR, em, cS, bn, cT, en, cU, eo, cV, ep, cW, c int32
	var cX, cY, cZ, p, K, aq, eq, er, es, c0, ar, et, as, bo, L, j int32
	var at, eu, ev, bp, bq, ew, ex, au, ey, av, ez, aw, br, q, ax, eA int32
	var bs, bt, c1, c2, bu, c3, c4, ay, eB, eC, eD, eE, eF, eG, eH, az int32
	var eI, eJ, aA, c5, N, d, eK, bv, c6, bw, eL, eM, eN, bx, eO, eP int32
	var aB, eQ, eR, c7, eS, eT, r, by, eU, eV, c8, eW, c9, bz, bA, eX int32
	var bB, da, eY, eZ, bC, e0, db, e1, e2, e3, e4, dc, e5, e6, O, e7 int32
	var bD, dd, bE, e8, e9, fa, bF, fb, fc, aC, fd, fe, de, ff, fg, s int32
	var df, bG, fh, dg, bH, dh, fi, fj, di, t, dj, fk, fl, fm, dk, fn int32
	var dl, aD, fo, fp, fq, e, dm, dn, bI, fr, bJ, do, bK, fs, ft, fu int32
	var bL, fv, fw, aE, fx, fy, dp, fz, fA, u, dq, bM, fB, dr, bN, ds int32
	var fC, fD, dt int32
	_, _, _, _ = es, ew, ex, eA
	f = l2 & -4
	bO = l2 & 3
	switch bO {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if cz == 0 {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	i = cA
	cB = cA + 33
F:
	ea = *(*int32)(unsafe.Add(a, uint32(i)))
	cC = ea + i
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	cE = 2
	cF = int32(uint32(cD)>>(uint(cE)%32)) & 3
	if cF != 0 {
		goto G
	}
	cG = i
H:
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = cD & 3
	if cI != 0 {
		goto I
	}
	cJ = i
J:
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cH == ba {
		goto K
	}
	cK = 4
	o = (cH - ba) >> (uint(cK) % 32)
	cL = i + ba
	if cL != 0 {
		goto L
	}
	bb = cK
M:
	if bb != 0 {
		goto N
	}
	F = 4
O:
	ai = l3 - cB
	bc = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if bc != 0 {
		goto P
	}
	I = 0
	bj = o
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(uint32(bj-I)>>1) + I
	if uint32(o) <= uint32(J) {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(F+J<<4)+4))
	if uint32(ai) < uint32(eg) {
		goto R
	}
	an = J
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an) < uint32(I) {
		goto u
	}
	if uint32(o) <= uint32(an) {
		goto b
	}
	ao = F + an<<4
	eh = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uint32(eh+ei) <= uint32(ai) {
		goto T
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ej != -1 {
		goto b
	}
u:
	bk = J + 1
	bl = bj
U:
	if uint32(bk) < uint32(bl) {
		I = bk
		bj = bl
		goto Q
	}
	ap = 0
v:
	if ap != 0 {
		goto V
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if bm == 0 {
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(el)+20))
	em = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(em) <= uint32(cR) {
		goto c
	}
	cS = bm + 8
	if cS != 0 {
		goto W
	}
	bn = 4
X:
	if bn != 0 {
		goto Y
	}
	cT = 4
Z:
	en = *(*int32)(unsafe.Add(a, uint32(cR<<2+cT)))
	cU = en & -8
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25412632
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + 56
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = l0 + 4
	if bO != 2 {
		goto ab
	}
	az = f + 28
k:
	eI = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aA == 0 {
		goto l
	}
	c5 = 3
	N = aA & c5
	if N != c5 {
		goto ac
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dc == 0 {
		goto m
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+4)))
	if e5 == 16 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
l:
	m.StepsLeft = b
	return l0
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cb = aT & 3
	if 2 <= uint32(cb) {
		goto ae
	}
	aV = aT & -4
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	if dO&1 != 0 {
		goto af
	}
	Y = aV
ag:
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if dQ&1 != 0 {
		goto ah
	}
	cc = Y
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(cc+32)))
	l = dS
w:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if cd == 0 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	h = ce
	cf = ce + 33
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	cg = dU + h
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	ci = 2
	cj = int32(uint32(ch)>>(uint(ci)%32)) & 3
	if cj != 0 {
		goto al
	}
	ck = h
am:
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = ch & 3
	if cm != 0 {
		goto an
	}
	cn = h
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if cl == aW {
		goto ap
	}
	co = 4
	n = (cl - aW) >> (uint(co) % 32)
	cp = h + aW
	if cp != 0 {
		goto aq
	}
	aX = co
ar:
	if aX != 0 {
		goto as
	}
	A = 4
at:
	Z = l3 - cf
	aY = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if aY != 0 {
		goto au
	}
	D = 0
	a5 = n
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(uint32(a5-D)>>1) + D
	if uint32(n) <= uint32(E) {
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A+E<<4)+4))
	if uint32(Z) < uint32(d0) {
		goto aw
	}
	ae = E
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) < uint32(D) {
		goto x
	}
	if uint32(n) <= uint32(ae) {
		goto d
	}
	af = A + ae<<4
	d1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if uint32(d1+d2) <= uint32(Z) {
		goto ay
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if d3 != -1 {
		goto d
	}
x:
	a6 = E + 1
	a7 = a5
az:
	if uint32(a6) < uint32(a7) {
		D = a6
		a5 = a7
		goto av
	}
	ag = 0
y:
	if ag != 0 {
		goto aA
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if a8 == 0 {
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(d5)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(d6) <= uint32(cv) {
		goto c
	}
	cw = a8 + 8
	if cw != 0 {
		goto aB
	}
	a9 = 4
aC:
	if a9 != 0 {
		goto aD
	}
	cx = 4
aE:
	d7 = *(*int32)(unsafe.Add(a, uint32(cv<<2+cx)))
	cy = d7 & -8
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25412632
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + 56
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = l0 + 4
	az = f + 12
	goto k
C:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if bP == 0 {
		goto aG
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	g = bQ
	bR = bQ + 33
aH:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = dw + g
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+32))))
	bU = 2
	bV = int32(uint32(bT)>>(uint(bU)%32)) & 3
	if bV != 0 {
		goto aI
	}
	bW = g
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = bT & 3
	if bY != 0 {
		goto aK
	}
	bZ = g
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if bX == aF {
		goto aM
	}
	b0 = 4
	k = (bX - aF) >> (uint(b0) % 32)
	b1 = g + aF
	if b1 != 0 {
		goto aN
	}
	aG = b0
aO:
	if aG != 0 {
		goto aP
	}
	v = 4
aQ:
	Q = l3 - bR
	aH = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if aH != 0 {
		goto aR
	}
	y = 0
	aO = k
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(uint32(aO-y)>>1) + y
	if uint32(k) <= uint32(z) {
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(v+z<<4)+4))
	if uint32(Q) < uint32(dC) {
		goto aT
	}
	V = z
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) < uint32(y) {
		goto z
	}
	if uint32(k) <= uint32(V) {
		goto e
	}
	W = v + V<<4
	dD = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(dD+dE) <= uint32(Q) {
		goto aV
	}
	dF = *(*int32)(unsafe.Add(a, uint32(W)))
	if dF != -1 {
		goto e
	}
z:
	aP = z + 1
	aQ = aO
aW:
	if uint32(aP) < uint32(aQ) {
		y = aP
		aO = aQ
		goto aS
	}
	X = 0
A:
	if X != 0 {
		goto aX
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if aR == 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(P)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(dI) <= uint32(b7) {
		goto c
	}
	b8 = aR + 8
	if b8 != 0 {
		goto aY
	}
	aS = 4
aZ:
	if aS != 0 {
		goto a0
	}
	b9 = 4
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(b7<<2+b9)))
	ca = dJ & -8
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25412632
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + 56
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = l0 + 4
	az = f + 12
	goto k
aG:
	dv = *(*int32)(unsafe.Add(a, 8))
	g = dv
	bR = 0
	goto aH
aI:
	bW = bS - bV<<(uint(bU)%32)
	goto aJ
aK:
	bZ = bS - bY<<2
	goto aL
aM:
	X = 0
	goto A
aN:
	aG = b1
	goto aO
aP:
	v = aG
	goto aQ
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	b2 = aH + 8
	if b2 != 0 {
		goto a3
	}
	aI = 4
a4:
	if aI != 0 {
		goto a5
	}
	b3 = 4
a6:
	b4 = 0
	w = b4
	aJ = k
	R = b4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(aJ-w)>>1) + w
	if uint32(k) <= uint32(x) {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(v+x<<4)+4))
	if uint32(Q) < uint32(dx) {
		goto a8
	}
	S = x
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(w) {
		U = R
		goto n
	}
	if uint32(k) <= uint32(S) {
		goto e
	}
	T = v + S<<4
	dy = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(Q) < uint32(dy+dz) {
		goto ba
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if b5 != -1 {
		S = b5
		goto a9
	}
	U = R
n:
	aL = x + 1
	aM = aJ
	aN = U
bb:
	if uint32(aL) < uint32(aM) {
		w = aL
		aJ = aM
		R = aN
		goto a7
	}
	X = aN
	goto A
a3:
	aI = b2
	goto a4
a5:
	b3 = aI
	goto a6
a8:
	aL = w
	aM = x
	aN = R
	goto bb
ba:
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if aK == -1 {
		goto bc
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(dA) <= uint32(aK) {
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b3+aK<<2)))
	U = dB & -8
	goto n
bc:
	U = 0
	goto n
aT:
	aP = y
	aQ = z
	goto aW
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if b6 != -1 {
		V = b6
		goto aU
	}
	goto z
aX:
	ca = X
	goto a2
aY:
	aS = b8
	goto aZ
a0:
	b9 = aS
	goto a1
ae:
	if cb == 3 {
		goto ad
	}
	aU = aT & -4
	dL = 0
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	if dM&1 == dL {
		l = aU
		goto w
	}
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	l = dN & -8
	goto w
af:
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	Y = dP & -8
	goto ag
ah:
	dR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	cc = dR & -8
	goto ai
aj:
	dT = *(*int32)(unsafe.Add(a, 8))
	h = dT
	cf = 0
	goto ak
al:
	ck = cg - cj<<(uint(ci)%32)
	goto am
an:
	cn = cg - cm<<2
	goto ao
ap:
	ag = 0
	goto y
aq:
	aX = cp
	goto ar
as:
	A = aX
	goto at
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cq = aY + 8
	if cq != 0 {
		goto bd
	}
	aZ = 4
be:
	if aZ != 0 {
		goto bf
	}
	cr = 4
bg:
	cs = 0
	B = cs
	a0 = n
	aa = cs
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(uint32(a0-B)>>1) + B
	if uint32(n) <= uint32(C) {
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(A+C<<4)+4))
	if uint32(Z) < uint32(dV) {
		goto bi
	}
	ab = C
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) < uint32(B) {
		ad = aa
		goto o
	}
	if uint32(n) <= uint32(ab) {
		goto d
	}
	ac = A + ab<<4
	dW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(Z) < uint32(dW+dX) {
		goto bk
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ct != -1 {
		ab = ct
		goto bj
	}
	ad = aa
o:
	a2 = C + 1
	a3 = a0
	a4 = ad
bl:
	if uint32(a2) < uint32(a3) {
		B = a2
		a0 = a3
		aa = a4
		goto bh
	}
	ag = a4
	goto y
bd:
	aZ = cq
	goto be
bf:
	cr = aZ
	goto bg
bi:
	a2 = B
	a3 = C
	a4 = aa
	goto bl
bk:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a1 == -1 {
		goto bm
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(dY) <= uint32(a1) {
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(cr+a1<<2)))
	ad = dZ & -8
	goto o
bm:
	ad = 0
	goto o
aw:
	a6 = D
	a7 = E
	goto az
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if cu != -1 {
		ae = cu
		goto ax
	}
	goto x
aA:
	cy = ag
	goto aF
aB:
	a9 = cw
	goto aC
aD:
	cx = a9
	goto aE
E:
	d9 = *(*int32)(unsafe.Add(a, 8))
	i = d9
	cB = 0
	goto F
G:
	cG = cC - cF<<(uint(cE)%32)
	goto H
I:
	cJ = cC - cI<<2
	goto J
K:
	ap = 0
	goto v
L:
	bb = cL
	goto M
N:
	F = bb
	goto O
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cM = bc + 8
	if cM != 0 {
		goto bn
	}
	bd = 4
bo:
	if bd != 0 {
		goto bp
	}
	cN = 4
bq:
	cO = 0
	G = cO
	be = o
	aj = cO
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(uint32(be-G)>>1) + G
	if uint32(o) <= uint32(H) {
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(F+H<<4)+4))
	if uint32(ai) < uint32(eb) {
		goto bs
	}
	ak = H
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ak) < uint32(G) {
		am = aj
		goto p
	}
	if uint32(o) <= uint32(ak) {
		goto b
	}
	al = F + ak<<4
	ec = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(ai) < uint32(ec+ed) {
		goto bu
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if cP != -1 {
		ak = cP
		goto bt
	}
	am = aj
p:
	bg = H + 1
	bh = be
	bi = am
bv:
	if uint32(bg) < uint32(bh) {
		G = bg
		be = bh
		aj = bi
		goto br
	}
	ap = bi
	goto v
bn:
	bd = cM
	goto bo
bp:
	cN = bd
	goto bq
bs:
	bg = G
	bh = H
	bi = aj
	goto bv
bu:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if bf == -1 {
		goto bw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(ee) <= uint32(bf) {
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(cN+bf<<2)))
	am = ef & -8
	goto p
bw:
	am = 0
	goto p
R:
	bk = I
	bl = J
	goto U
T:
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cQ != -1 {
		an = cQ
		goto S
	}
	goto u
V:
	cU = ap
	goto aa
W:
	bn = cS
	goto X
Y:
	cT = bn
	goto Z
ab:
	cV = 0
	ep = m.G0
	cW = 32
	c = ep - cW
	m.G0 = c
	cX = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cV
	cY = f + cW
	m.StepsLeft = b - 1
	cZ = Fn7352(m, cX, c+8)
	a = m.M
	b = m.StepsLeft
	if cZ == cV {
		ay = cY
		goto q
	}
	p = cX
	K = cZ
	aq = cY
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+24)))
	if uint32((er-1)&255) < 2 {
		ay = aq
		goto q
	}
	es = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(K)+280)), base.Ui32(int32(1))))
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+276))))
	ar = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if ar != 0 {
		goto by
	}
bz:
	ew = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+280)), base.Ui32(int32(1))))
g:
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	c4 = Fn7352(m, c3, c+8)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		p = c3
		K = c4
		aq = bu
		goto bx
	}
	ay = bu
q:
	eB = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	eC = Fn7170(m, eB)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	m.G0 = c + 32
	eH = *(*int32)(unsafe.Add(a, uint32(eG+56)))
	az = eH + 836
	goto k
bA:
	m.StepsLeft = b - 1
	Fn10874(m, q, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn10874(m, L, ar)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ex = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+280)), base.Ui32(int32(1))))
	au = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if au == 0 {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = p - ey
	ez = *(*int32)(unsafe.Add(a, uint32(j)+128))
	aw = 0
	br = au
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(uint32(br-aw)>>1) + aw
	if uint32(au) <= uint32(q) {
		goto bA
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ez+q<<2)))
	if ax != av {
		goto bE
	}
	c1 = 12
	m.StepsLeft = b - 1
	Fn7090(m, c+c1, j+104, q, j+84)
	a = m.M
	b = m.StepsLeft
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if uint32(c1) < uint32(c2) {
		goto g
	}
	if int32(1)<<(uint(c2)%32)&4246 != 0 {
		ay = aq
		goto q
	}
	goto g
by:
	et = *(*int32)(unsafe.Add(a, uint32(c0)))
	as = 0
	bo = ar
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(uint32(bo-as)>>1) + as
	if uint32(ar) <= uint32(L) {
		goto bB
	}
	j = *(*int32)(unsafe.Add(a, uint32(et+L<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eu = base.B2i32(uint32(p) < uint32(at))
	if eu == 0 {
		goto bG
	}
bH:
	if uint32(p) < uint32(at) {
		goto bI
	}
	bp = bo
bJ:
	if uint32(p) < uint32(at) {
		goto bK
	}
	bq = L + 1
bL:
	if bp != bq {
		as = bq
		bo = bp
		goto bF
	}
	goto bz
bG:
	ev = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(p) < uint32(at+ev) {
		goto bC
	}
	goto bH
bI:
	bp = L
	goto bJ
bK:
	bq = as
	goto bL
bE:
	eA = base.B2i32(uint32(av) < uint32(ax))
	if uint32(av) < uint32(ax) {
		goto bM
	}
	bs = br
bN:
	if uint32(av) < uint32(ax) {
		goto bO
	}
	bt = q + 1
bP:
	if bs != bt {
		aw = bt
		br = bs
		goto bD
	}
	goto g
bM:
	bs = q
	goto bN
bO:
	bt = aw
	goto bP
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dn == 0 {
		goto m
	}
	bI = aA & -4
	switch N {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bI)+24))
	u = fA
h:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dq&3 == 2 {
		goto bS
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if bM == 0 {
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fB == 0 {
		goto f
	}
	dr = bM + 8
	if dr != 0 {
		goto bT
	}
	bN = 4
bU:
	if bN != 0 {
		goto bV
	}
	ds = 4
bW:
	fC = *(*int32)(unsafe.Add(a, uint32(ds)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC&-8)+12))
	dt = fD
bX:
	if dt != dn {
		goto l
	}
	goto m
s:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = e6
B:
	du++
	if du&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch N {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = fg
i:
	df = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if df&3 == 2 {
		goto b0
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if bG == 0 {
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if fh == 0 {
		goto f
	}
	dg = bG + 8
	if dg != 0 {
		goto b1
	}
	bH = 4
b2:
	if bH != 0 {
		goto b3
	}
	dh = 4
b4:
	fi = *(*int32)(unsafe.Add(a, uint32(dh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi&-8)+12))
	di = fj
b5:
	if di == O {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	fk = *(*int32)(unsafe.Add(a, uint32(dj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl != 25511608 {
		aD = t
		goto t
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+8)))
	if fm&2 == 0 {
		aD = t
		goto t
	}
	dk = *(*int32)(unsafe.Add(a, uint32(t+32)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+4)))
	if base.B2i32(fn == 8)|base.B2i32(O != dk) != 0 {
		aD = t
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dl
	aD = dl
t:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if fo&254 == 12 {
		goto b6
	}
b7:
	dm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dm
	O = dm
	goto B
ac:
	d = aA & -4
	switch N {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	r = eT
j:
	by = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if by == 0 {
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(r)+52))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(eV)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(eW) <= uint32(c8) {
		goto f
	}
	c9 = by + 8
	if c9 != 0 {
		goto ca
	}
	bz = 4
cb:
	if bz != 0 {
		goto cc
	}
	bA = 4
cd:
	eX = *(*int32)(unsafe.Add(a, uint32(bA+c8<<2)))
	bB = eX & -8
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if da == 0 {
		goto ce
	}
	if da&254 != 10 {
		goto a
	}
	db = bB
cf:
	e1 = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if e1 == 0 {
		goto a
	}
cg:
	switch N {
	case 0:
		goto ch
	case 1:
		goto ci
	default:
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if e3 != 0 {
		goto a
	}
	goto s
b9:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c6 = bv & 3
	if 2 <= uint32(c6) {
		goto cj
	}
	bx = bv & -4
	eO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	if eO&1 != 0 {
		goto ck
	}
	aB = bx
cl:
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)))))
	if eQ&1 != 0 {
		goto cm
	}
	c7 = aB
cn:
	eS = *(*int32)(unsafe.Add(a, uint32(c7+32)))
	r = eS
	goto j
b8:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = eK
	goto j
cj:
	if c6 == 3 {
		goto r
	}
	bw = bv & -4
	eL = 0
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)))))
	if eM&1 == eL {
		r = bw
		goto j
	}
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)))))
	r = eN & -8
	goto j
ck:
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	aB = eP & -8
	goto cl
cm:
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)))))
	c7 = eR & -8
	goto cn
ca:
	bz = c9
	goto cb
cc:
	bA = bz
	goto cd
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if eY != 0 {
		goto cg
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = eZ & -8
	if bC == 0 {
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+4)))
	if 254 <= uint32((e0-7)&255) {
		db = bC
		goto cf
	}
	goto a
ch:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e4&4 == 0 {
		goto s
	}
	goto a
ci:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if e2&4 == 0 {
		goto s
	}
	goto a
bZ:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dd = bD & 3
	if 2 <= uint32(dd) {
		goto co
	}
	bF = bD & -4
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)))))
	if fb&1 != 0 {
		goto cp
	}
	aC = bF
cq:
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	if fd&1 != 0 {
		goto cr
	}
	de = aC
cs:
	ff = *(*int32)(unsafe.Add(a, uint32(de+32)))
	s = ff
	goto i
bY:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = e7
	goto i
co:
	if dd == 3 {
		goto r
	}
	bE = bD & -4
	e8 = 0
	e9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)))))
	if e9&1 == e8 {
		s = bE
		goto i
	}
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)))))
	s = fa & -8
	goto i
cp:
	fc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)))))
	aC = fc & -8
	goto cq
cr:
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	de = fe & -8
	goto cs
b0:
	di = df & -4
	goto b5
b1:
	bH = dg
	goto b2
b3:
	dh = bH
	goto b4
b6:
	fp = *(*int32)(unsafe.Add(a, uint32(aD)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	e = *(*int32)(unsafe.Add(a, uint32(fq)))
	if base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584)))|base.B2i32(e == 25511464) != 0 {
		goto B
	}
	goto b7
bR:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+60))
	do = bJ & 3
	if 2 <= uint32(do) {
		goto ct
	}
	bL = bJ & -4
	fv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)))))
	if fv&1 != 0 {
		goto cu
	}
	aE = bL
cv:
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	if fx&1 != 0 {
		goto cw
	}
	dp = aE
cx:
	fz = *(*int32)(unsafe.Add(a, uint32(dp+32)))
	u = fz
	goto h
bQ:
	fr = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	u = fr
	goto h
ct:
	if do == 3 {
		goto r
	}
	bK = bJ & -4
	fs = 0
	ft = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	if ft&1 == fs {
		u = bK
		goto h
	}
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	u = fu & -8
	goto h
cu:
	fw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)))))
	aE = fw & -8
	goto cv
cw:
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	dp = fy & -8
	goto cx
bS:
	dt = dq & -4
	goto bX
bT:
	bN = dr
	goto bU
bV:
	ds = bN
	goto bW
}
func Fn6569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, d, B, C, D, bv, k, bw, at, bx, by, bz, bA, au, bB, bC int32
	var bD, bE, bF, av, aw, bG, ax, bH, bI, bJ, ay, az, bK, bL, bM, h int32
	var aA, bN, i, bO, aB, E, bP, bQ, aC, bR, aD, F, aE, bS, aF, bT int32
	var G, H, bU, bV, aG, bW, aH, I, aI, bX, bY, bZ, aJ, b0, b1, b2 int32
	var b3, b4, b5, J, b6, f, aK, aL, K, aM, p, aN, aO, aP, aQ, q int32
	var aR, aS, aT, aU, b7, aV, b8, L, b9, ca, cb, c, aW, cc, l, cd int32
	var aX, N, ce, cf, r, aY, aZ, cg, ch, ci, O, cj, a0, ck, n, e int32
	var g, j, a1, P, cl, Q, a2, o, a3, s, R, t, S, T, a4, a5 int32
	var cm, a6, a7, a8, a9, U, ba, V, W, bb, bc, bd, X, be, Y, Z int32
	var u, v, w, aa, bf, bg, bh, cn, bi, ab, bj, bk, bl, ac, ad, ae int32
	var af, ag, x, y, bm, bn, bo, ah, ai, aj, ak, al, z, A, bp, bq int32
	var br, am, an, ao, bs, co, cp, ap, cq, cr, cs, ct, aq, ar, as int32
	var cu, bt int64
	bu = m.G0
	d = bu - 96
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = B
	C = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = D
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	bx = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if B != bx {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA != 25511584 {
		goto h
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(au)
	aq = au
	ar = D
	as = C
i:
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	m.G0 = d + 96
	m.StepsLeft = b
	return aq
h:
	bB = *(*int32)(unsafe.Add(a, uint32(at+436)))
	if bB == B {
		goto r
	}
	aw = d + 92
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l1 + 12
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bG
	ax = d + 76
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = k
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if ay != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	bK = Fn7006(m, l1, ax, aw, d+83)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto j
	}
	ap = 0
k:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aq = ap
	ar = ct
	as = cs
	goto i
r:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == 25511584 {
		goto u
	}
	av = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(av)
	aq = 1
	ar = D
	as = C
	goto i
u:
	bF = *(*int32)(unsafe.Add(a, uint32(k+24)))
	cu = *(*int64)(unsafe.Add(a, uint32(bF+16)))
	av = base.B2i32(cu&7 != 1)
	goto v
j:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if bM != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	i = *(*int32)(unsafe.Add(a, uint32(bN)))
	if i == 25511584 {
		goto w
	}
	if i == 25511488 {
		goto x
	}
	if i == 25511608 {
		goto y
	}
	if base.B2i32(i == 25511464)|base.B2i32(i == 25511512) != 0 {
		goto z
	}
	if i != 25511536 {
		goto A
	}
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	f = b6
b:
	if f == 0 {
		goto c
	}
	aK = d + 12
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch K - 1 {
	case 0:
		goto B
	case 1, 2, 3, 6:
		goto C
	case 4, 5:
		aV = 16777216
		goto D
	case 7:
		goto E
	default:
	}
d:
	aV = 0
D:
	m.StepsLeft = b - 1
	b8 = Fn5666(m, aK, K, aL, aV)
	a = m.M
	b = m.StepsLeft
	c = b8
F:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aW == cc {
		goto c
	}
	l = aW
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aX = cd + l<<2
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	if N&1 != 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if ce != N&-4 {
		goto l
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cf)
c:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cp)
	ap = 1
	goto k
H:
	m.StepsLeft = b - 1
	bL = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, ax, aw, d+83)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto j
	}
	ap = 0
	goto k
s:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az != 0 {
		goto H
	}
	goto t
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bO = *(*int32)(unsafe.Add(a, uint32(h+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(bO+32)))
	E = *(*int32)(unsafe.Add(a, uint32(aB)+48))
	if E == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bR) <= uint32(aC) {
		goto n
	}
	aD = E + 8
	if aD != 0 {
		goto I
	}
	F = 4
J:
	if F != 0 {
		goto K
	}
	aE = 4
L:
	bS = *(*int32)(unsafe.Add(a, uint32(aC<<2+aE)))
	f = bS & -8
	goto b
I:
	F = aD
	goto J
K:
	aE = F
	goto L
e:
	f = J
	goto b
x:
	aF = 0
	bT = *(*int32)(unsafe.Add(a, uint32(h+32)))
	bt = *(*int64)(unsafe.Add(a, uint32(bT+16)))
	if bt&-4294967296 == -523986010112 {
		J = aF
		goto e
	}
	G = base.I32_wrap_i64(bt)
	if G == 0 {
		J = aF
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if H == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(G)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bW) <= uint32(aG) {
		goto m
	}
	aH = H + 8
	if aH != 0 {
		goto M
	}
	I = 4
N:
	if I != 0 {
		goto O
	}
	aI = 4
P:
	bX = *(*int32)(unsafe.Add(a, uint32(aG<<2+aI)))
	f = bX & -8
	goto b
M:
	I = aH
	goto N
O:
	aI = I
	goto P
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+6)))
	if b3&2 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ+56)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+832))
	J = b5
	goto e
y:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if bY&2 == 0 {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h+32)))
	f = bZ
	goto b
A:
	f = 0
	goto b
R:
	f = 0
	goto b
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	cb = Fn5666(m, aK, K, aL, ca)
	a = m.M
	b = m.StepsLeft
	c = cb
	goto F
B:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if b7 != 0 {
		goto d
	}
	L = aU
	goto f
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aQ != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aM != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
W:
	L = p
	goto f
U:
	p = aM
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if uint32(aN) <= 14 {
		goto Y
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aP != 0 {
		p = aP
		goto X
	}
	goto V
Y:
	aO = int32(1) << (uint(aN) % 32)
	if aO&19871 != 0 {
		goto W
	}
	if aO&12384 != 0 {
		goto d
	}
	goto Z
aa:
	L = q
	goto f
S:
	q = aQ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if uint32(aR) <= 14 {
		goto ac
	}
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aT != 0 {
		q = aT
		goto ab
	}
	goto T
ac:
	aS = int32(1) << (uint(aR) % 32)
	if aS&19871 != 0 {
		goto aa
	}
	if aS&12384 != 0 {
		goto d
	}
	goto ad
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if r&7 == 0 {
		goto g
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(r&1 == aY)|base.B2i32(uint32(aZ) <= uint32(l)) == aY {
		goto ae
	}
	O = N
af:
	if O&1 != 0 {
		goto ag
	}
	a0 = 0
	if base.B2i32(r&2 == a0)|(base.B2i32(r&8 == a0)|base.B2i32(uint32(O) < 4))&base.B2i32(uint32(l) < uint32(aZ)) != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ck + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if n&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e == g {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n&7 == 0 {
		goto ah
	}
	a2 = n & 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&2 == 0 {
		goto ai
	}
	be = n & 8
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a2 != 0 {
		goto aj
	}
	if be != 0 {
		goto ak
	}
	ak = e
	al = j + e<<2
	z = Y
	A = o
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 3 < uint32(bp) {
		goto a
	}
	if bp&1 != 0 {
		goto am
	}
	if uint32(ak) < uint32(s) {
		am = z
		an = A
		goto o
	}
	br = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br
	am = br
	an = A
o:
	ao = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ao
	if ao != g {
		ak = ao
		al = al + 4
		z = am
		A = an
		goto al
	}
a:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bs != co {
		l = bs
		goto G
	}
	goto c
ae:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	ch = cg + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	O = ci
	goto af
ag:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cj + 1
	goto g
ah:
	a1 = e
	P = j + e<<2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 3 < uint32(cl) {
		goto a
	}
	Q = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
	if Q != g {
		a1 = Q
		P = P + 4
		goto an
	}
	goto a
ai:
	if a2 != 0 {
		goto ao
	}
	ba = e
	V = j + e<<2
	W = o
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 3 < uint32(bb) {
		goto a
	}
	if bb&1 != 0 {
		goto aq
	}
	bd = W
ar:
	X = ba + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	if X != g {
		ba = X
		V = V + 4
		W = bd
		goto ap
	}
	goto a
ao:
	R = e
	t = j + e<<2
	S = o
	T = a3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 3 < uint32(a4) {
		goto a
	}
	if uint32(R) < uint32(s) {
		goto at
	}
	a6 = T
	a7 = a4
au:
	if a7&1 != 0 {
		goto av
	}
	a9 = S
aw:
	U = R + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	if U != g {
		R = U
		t = t + 4
		S = a9
		T = a6
		goto as
	}
	goto a
at:
	a5 = T + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(a5)
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	a6 = a5
	a7 = cm
	goto au
av:
	a8 = S + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8
	a9 = a8
	goto aw
aq:
	bc = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bc
	bd = bc
	goto ar
aj:
	Z = e
	u = j + e<<2
	v = Y
	w = o
	aa = a3
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 3 < uint32(bf) {
		goto a
	}
	bg = base.B2i32(uint32(s) <= uint32(Z))
	if bg == 0 {
		goto ay
	}
	bi = aa
	ab = bf
az:
	if ab&1 != 0 {
		goto aA
	}
	bk = 0
	if base.B2i32(bg == bk)&(base.B2i32(be == bk)|base.B2i32(uint32(ab) < 4)) != 0 {
		ac = v
		ad = w
		goto p
	}
	bl = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bl
	ac = bl
	ad = w
p:
	ae = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	if ae != g {
		Z = ae
		u = u + 4
		v = ac
		w = ad
		aa = bi
		goto ax
	}
	goto a
ay:
	bh = aa + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(bh)
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	bi = bh
	ab = cn
	goto az
aA:
	bj = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bj
	ac = v
	ad = bj
	goto p
ak:
	af = e
	ag = j + e<<2
	x = Y
	y = o
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 3 < uint32(bm) {
		goto a
	}
	if bm&1 != 0 {
		goto aC
	}
	if uint32(af) < uint32(s) {
		ah = x
		ai = y
		goto q
	}
	bo = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bo
	ah = bo
	ai = y
q:
	aj = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj
	if aj != g {
		af = aj
		ag = ag + 4
		x = ah
		y = ai
		goto aB
	}
	goto a
aC:
	bn = y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bn
	ah = x
	ai = bn
	goto q
am:
	bq = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bq
	am = z
	an = bq
	goto o
}
func Fn6592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, q, r, s, g, k, t, u, v, l, w, x, y, z, A, B int32
	var h, n, i, C, D, E, j, F, G, f, H, I, o, J, e, K int32
	var L, N, O, p, P, Q, R, S int32
	var b int64
	_ = S
	c = 0
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+132)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = l0 + 124
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+280)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+288)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+388)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 256
	*(*int64)(unsafe.Add(a, uint32(l0)+352)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+360)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+336)) = -4294967296
	m.StepsLeft = d - 1
	Fn6591(m, l0)
	a = m.M
	d = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == c {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+340))
	l = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if l == 0 {
		goto a
	}
	if g == 2 {
		goto c
	}
d:
	if g == 1 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = h & 3
	if 2 <= uint32(n) {
		goto g
	}
	j = h & -4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if F&1 != 0 {
		goto h
	}
	f = j
i:
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if H&1 != 0 {
		goto j
	}
	o = f
k:
	J = *(*int32)(unsafe.Add(a, uint32(o+32)))
	e = J
b:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N + 4
l:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+296))
	m.StepsLeft = d - 1
	R = m.T0[l].(func(*base.Module, int32, int32) int32)(m, k, Q)
	a = m.M
	d = m.StepsLeft
	if R != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	S = Fn6593(m, l0)
	a = m.M
	d = m.StepsLeft
a:
	m.StepsLeft = d
	return l0
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p = O + 12
	goto l
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if w == 2 {
		goto n
	}
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e = y
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = A
	goto b
g:
	if n == 3 {
		goto m
	}
	i = h & -4
	C = 0
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if D&1 == C {
		e = i
		goto b
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	e = E & -8
	goto b
h:
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	f = G & -8
	goto i
j:
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	o = I & -8
	goto k
}
func Fn6606(m *base.Module, l0 int32, l1 int32) int32 {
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
	if 536870911 < uint32(l1) {
		t = u
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = Fn1061(m, l1<<3)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		t = u
		goto a
	}
	if l1 == 0 {
		goto b
	}
	v = l1 & 7
	w = l1 << 2
	n = f + w
	if uint32(l1) < 8 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	K = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(K) | aj&-256 + 256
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
	if L != ai {
		j = j + ah
		k = k + ah
		N = ai
		goto k
	}
	goto j
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Q = 32 - P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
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
func Fn6676(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, J, j, K, L, N, O, P, f, Q, k, l int32
	var g, n, o, p, d, R, q, S, e, r, h, s, i, T, U, V int32
	var W, X, t, Y, Z, aa, u, ab, v, ac, w, x, y, z, A, B int32
	var C, ad int32
	var D, E int64
	_, _ = Q, ad
	F = m.G0
	c = F - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		goto d
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2056
	H = *(*int32)(unsafe.Add(a, _consts[37]))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[38]))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	if J == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[40]))
	if j == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if L < 5 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, j, 5, 8452279, c+32)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	Q = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	k = *(*int32)(unsafe.Add(a, uint32(f)+944))
	if k != 0 {
		goto f
	}
g:
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+940))
	g = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+2392))
	if o != 0 {
		goto i
	}
j:
	C = g + 4
	if C != l+k<<2 {
		g = C
		goto h
	}
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(n)+2388))
	d = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != l0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = S
	r = q * 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s&3 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if i == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+4)))
	D = *(*int64)(unsafe.Add(a, uint32(i)+88))
	if T != base.I32_wrap_i64(D) {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if U != base.I32_wrap_i64(int64(uint64(D)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8503668
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, _consts[37]))
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[38]))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[39]))
	if X == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if t == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if Z < 4 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int64)(unsafe.Add(a, uint32(aa+24)))
	if E&-4294967296 == -523986010112 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))+60))
	if u != 0 {
		goto o
	}
	v = 0
p:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8503668
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, t, 4, 8451795, c)
	a = m.M
	b = m.StepsLeft
a:
	w = 12
	x = r - w
	if x != 0 {
		e = e + w
		r = x
		goto m
	}
l:
	y = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, d+20, y, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = d + 32
	if z == A {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
c:
	B = d + 48
	if B != p+o*48 {
		d = B
		goto k
	}
	goto j
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto q
o:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ab
	goto p
}
func Fn6757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, c, N, u, O, aF, v, aG, P, aH, aI, aJ, Q, aK, aL, e int32
	var R, S, T, aM, aN, U, w, V, aO, W, aP, aQ, aR, aS, f, X int32
	var Y, aT, k, x, i, Z, g, d, aa, aU, l, ab, y, ac, ad, z int32
	var ae, af, A, h, B, aV, aW, C, n, ag, aX, o, ah, p, ai, q int32
	var D, aj, aY, aZ, E, a0, a1, ak, al, am, an, F, ao, ap, a2, a3 int32
	var r, s, a4, a5, aq, ar, as, at, j, a6, a7, G, a8, a9, ba, bb int32
	var H, bc, bd, au, av, be, bf, bg, aw, ax, ay, bh, t, bi, bj, az int32
	var I int32
	var J, aA, K, bk, bl, bm, bn, L, aB, aC, aD, bo int64
	aE = m.G0
	c = aE - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l1
	N = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = N
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(base.B2i32(J == -506806140923))
	if J&-4294967296 != -498216206336 {
		goto c
	}
	u = base.I32_wrap_i64(J)
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	v = *(*int32)(unsafe.Add(a, uint32(aF)))
	if base.B2i32(v == 25515568)|base.B2i32(v == 25515592) != 0 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if aG&48 == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Q == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if aK != 0 {
		goto d
	}
c:
	aL = m.G0
	e = aL - 32
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, uint32(c+132)))
	S = R - 16
	aA = *(*int64)(unsafe.Add(a, uint32(S)))
	if aA&-4294967296 == -498216206336 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	w = Fn6416(m, l0, 1, S, 25355324)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = e + 32
	I = 0
g:
	m.G0 = c + 144
	m.StepsLeft = b
	return I
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 28
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	x = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aT
	i = l1 - base.B2i32(l1 != k)
	if 500001 <= uint32(i) {
		goto q
	}
	g = i + 2
	if 7 <= uint32(i) {
		goto r
	}
	ak = x
	al = k
s:
	am = 3
	an = ak + al<<(uint(am)%32)
	F = an
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = -523986010112
	ao = F + 8
	if uint32(ao) < uint32(an+g<<(uint(am)%32)) {
		F = ao
		goto t
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2 + g
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3 + 16
	if 2 <= uint32(l1) {
		goto u
	}
v:
	ar = l2 + 8
	if l1 != 0 {
		goto w
	}
	as = 8637704
x:
	at = 8
	j = c + at
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	bn = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(a6-16))) = bn
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(a7-at))) = L
	if L&-4294967296 != -498216206336 {
		goto f
	}
	G = base.I32_wrap_i64(L)
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+6)))
	if bb&2 == 0 {
		goto f
	}
	aB = *(*int64)(unsafe.Add(a, uint32(ar)))
	if aB&-4294967296 != -498216206336 {
		goto b
	}
	H = base.I32_wrap_i64(aB)
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	au = *(*int32)(unsafe.Add(a, uint32(bd)))
	if base.B2i32(au != 25515568)&base.B2i32(au != 25515592) != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(H+16)))
	if aC&96 != 0 {
		goto b
	}
	av = base.I32_wrap_i64(aC)
	if av&128|base.B2i32(av&7 == 6) != 0 {
		goto b
	}
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(H+32))))
	if aD == 0 {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aD))+8)))
	if be&14 == 0 {
		goto f
	}
b:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(G+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+840))
	if aw != 0 {
		goto y
	}
	ax = G
z:
	*(*int64)(unsafe.Add(a, uint32(bf-8))) = base.I64_extend_i32_u(ax) | -498216206336
f:
	m.StepsLeft = b - 1
	ay = Fn5155(m, l0, j, 0, 2)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto A
	}
B:
	t = ay
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if az == x {
		I = t
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	I = t
	goto g
l:
	P = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, P, u)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto c
	}
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	V = Fn5683(m, l0, T, e+28)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto D
	}
E:
	X = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	if X == Y {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto e
m:
	T = base.I32_wrap_i64(aA)
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	U = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(U == 25515568)|base.B2i32(U == 25515592) != 0 {
		goto C
	}
	goto n
D:
	aO = *(*int32)(unsafe.Add(a, _consts[42]))
	K = *(*int64)(unsafe.Add(a, uint32(R-8)))
	if 18446743528248705024 <= uint64(K) {
		goto F
	}
	W = 0
G:
	switch W {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	m.StepsLeft = b - 1
	Fn1071(m, l0, 3, e)
	a = m.M
	b = m.StepsLeft
	goto E
J:
	f = 8477382
	goto a
K:
	f = 8534366
	goto a
L:
	aP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K))))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto a
M:
	f = 8411591
	goto a
O:
	f = 8479425
	goto a
N:
	f = 8493787
	goto a
H:
	f = 8480040
	goto a
I:
	f = 8529440
	goto a
F:
	W = base.I32_wrap_i64(int64(uint64(K)>>32)) & 15
	goto G
q:
	Z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 118, Z, 1)
	a = m.M
	b = m.StepsLeft
	t = Z
	goto h
r:
	d = c + 40
	aa = c + 64
	if g == 1 {
		goto P
	}
Q:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = 1
	if g == ab {
		goto R
	}
	z = g + l
	if base.B2i32(uint32(z) < uint32(g))|base.B2i32(134217727 < uint32(z)) != 0 {
		A = 0
		goto i
	}
	ae = 1
	af = 3
	A = int32(uint32(ae<<(uint(0-base.I32_clz(z<<(uint(af)%32)-ae))%32)) >> (uint(af) % 32))
i:
	h = A
j:
	if h == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aW != aa {
		goto T
	}
	C = h
U:
	m.StepsLeft = b - 1
	n = Fn163(m, d, C)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto V
	}
W:
	E = base.B2i32(n != 0)
k:
	if E == 0 {
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ak = a1
	al = a0
	goto s
T:
	m.StepsLeft = b - 1
	p = Fn163(m, d, h)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto Y
	}
Z:
	E = base.B2i32(p != 0)
	goto k
P:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU == aa {
		C = 16
		goto U
	}
	goto Q
R:
	if l == 0 {
		A = ab
		goto i
	}
	if 134217727 < uint32(l) {
		h = 0
		goto j
	}
	y = 1
	ac = l << (uint(y) % 32)
	ad = ac << 3
	h = base.B2i32(7 < uint32(y<<(uint(0-base.I32_clz(ad-y))%32)-ad)) | ac
	goto j
S:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&1 != 0 {
		goto aa
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+74)) = uint8(aV)
ab:
	E = 0
	goto k
aa:
	m.StepsLeft = b - 1
	Fn6732(m, B&-2)
	a = m.M
	b = m.StepsLeft
	goto ab
V:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = o + ag
	if !(uint32(ah) < uint32(ag+aX<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
		goto W
	}
	bk = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(o+n))) = bk
	o = o + 8
	goto ac
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	D = ai
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = q + ai
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(aj) < uint32(D+aY<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, D)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
		goto Z
	}
	bl = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(q+p))) = bl
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = q + 8
	D = aZ
	goto ad
X:
	t = 0
	goto h
u:
	r = ap
	s = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(a4) <= uint32(s) {
		goto p
	}
	if s == l1-1 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(r+(l2+24))))
	*(*int64)(unsafe.Add(a, uint32(a5+r))) = bm
	aq = s + 1
	if uint32(aq) < uint32(i) {
		r = r + 8
		s = aq
		goto ae
	}
	goto v
w:
	as = N
	goto x
y:
	ax = aw
	goto z
A:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = *(*int64)(unsafe.Add(a, uint32(bh-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bo
	goto B
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aT, c, aU, aV, aW, S, d, aX, aY, aZ, a0, I, T, h, a1 int32
	var U, r, a2, a3, a4, a5, V, a6, a7, a8, a9, ba, bb, W, X, Y int32
	var Z, w, bc, bd, be, bf, x, i, bg, aa, s, bh, bi, bj, bk, ab int32
	var bl, bm, bn, bo, bp, bq, ac, ad, ae, af, y, br, bs, bt, bu, z int32
	var bv, e, J, bw, ag, bx, by, ah, t, bz, bA, ai, bB, aj, bC, bD int32
	var bE, ak, A, p, j, bF, bG, bH, al, K, B, am, an, ao, L, N int32
	var bI, ap, bJ, bK, bL, aq, ar, bM, bN, n, C, as, D, bO, bP, bQ int32
	var at, bR, bS, bT, bU, au, bV, bW, bX, av, f, O, bY, aw, bZ, b0 int32
	var ax, u, b1, b2, ay, b3, az, b4, b5, b6, aA, E, q, k, b7, b8 int32
	var b9, aB, P, F, aC, aD, aE, Q, R, ca, aF, cb, cc, cd, aG, aH int32
	var ce, cf, o, aI, G, cg, ch, ci, aJ, cj, ck, cl, cm, aK, cn, co int32
	var cp, aL, H, cq, cr, cs, ct, aM, aN, aO, cu, cv, cw, aP, cx, g int32
	var cy, aQ, aR, aS, v int32
	_, _ = a1, bg
	l = 0
	aT = m.G0
	c = aT - 128
	m.G0 = c
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+32))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	if aW == 1 {
		goto l
	}
	S = aU
m:
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	if d|l2 == 0 {
		goto n
	}
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954156
	I = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | T
	switch l2 - T {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
g:
	if d == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bv == -3 {
		goto q
	}
	C = c + 16
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bO == 1 {
		goto r
	}
	if D == as {
		goto s
	}
	au = D
t:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bW = 91
	*(*uint16)(unsafe.Add(a, uint32(bV+au<<1))) = uint16(bW)
u:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bX + av
	f = c + 12
	O = c + 16
	bY = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bY != av {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw&1024 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	b5 = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto i
	}
	o = 0
b:
	if o == 0 {
		g = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if cg == 1 {
		goto w
	}
	if G == aI {
		goto x
	}
	aK = G
y:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	co = 93
	*(*uint16)(unsafe.Add(a, uint32(cn+aK<<1))) = uint16(co)
z:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cp + 1
h:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if aL == H {
		goto A
	}
	aM = aL - H
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if cu == 1 {
		goto B
	}
	m.StepsLeft = b - 1
	cw = Fn6721(m, aO, aN+H<<1, aM)
	a = m.M
	b = m.StepsLeft
	aP = cw
C:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cx
	g = aP
a:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch cy - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		v = g
	}
d:
	m.G0 = c + 128
	m.StepsLeft = b
	return v
l:
	S = l1
	goto m
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+448))
	v = aZ
	goto d
p:
	i = c + 12
	bg = 8628268
	aa = c + 16
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if bh == 1 {
		goto F
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bo-s) <= 3 {
		goto G
	}
	ac = s
H:
	ad = ac + 4
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	if uint32(s) <= uint32(ad) {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = c + 12
	a1 = 8628273
	U = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if a2 == 1 {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(a9-r) <= 3 {
		goto K
	}
	W = r
L:
	X = W + 4
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	if uint32(r) <= uint32(X) {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if x != 0 {
		goto g
	}
	g = l
	goto a
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(a3) < uint32(r+4) {
		goto N
	}
	V = r
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(V+a6))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a8 + 4
	x = 1
	goto e
N:
	m.StepsLeft = b - 1
	a4 = Fn1105(m, U, 4)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
		V = a5
		goto O
	}
	x = 0
	goto e
K:
	m.StepsLeft = b - 1
	ba = Fn1106(m, U, 4)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
		W = bb
		goto L
	}
	x = 0
	goto e
M:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Y != 0 {
		goto P
	}
	Z = 2
Q:
	w = r<<1 + Z
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bd)
	be = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(be)
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(bf)
	x = 1
	goto e
P:
	Z = Y
	goto Q
f:
	if z == 0 {
		g = l
		goto a
	}
	goto g
F:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bi) < uint32(s+4) {
		goto R
	}
	ab = s
S:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ab+bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bn + 4
	z = 1
	goto f
R:
	m.StepsLeft = b - 1
	bj = Fn1105(m, aa, 4)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(i)+16))
		ab = bk
		goto S
	}
	z = 0
	goto f
G:
	m.StepsLeft = b - 1
	bp = Fn1106(m, aa, 4)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
		ac = bq
		goto H
	}
	z = 0
	goto f
I:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ae != 0 {
		goto T
	}
	af = 2
U:
	y = s<<1 + af
	br = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(bu)
	z = 1
	goto f
T:
	af = ae
	goto U
q:
	e = c + 12
	J = c + 16
	bw = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if bw != 1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag&1024 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bD = Fn5134(m, e)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto j
	}
	n = 0
c:
	if n != 0 {
		goto h
	}
	g = l
	goto a
j:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&64 != 0 {
		goto W
	}
	A = bE
X:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak&1024 != 0 {
		goto Y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bJ) < uint32(j+p) {
		goto Z
	}
	aq = p
aa:
	ar = j << 1
	if ar != 0 {
		goto ab
	}
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bN + j
ad:
	n = 1
	goto c
V:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(by) < uint32(ah+t) {
		goto ae
	}
	ai = ah
af:
	if t != 0 {
		goto ag
	}
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bC + t
	n = 1
	goto c
ae:
	m.StepsLeft = b - 1
	bz = Fn1105(m, J, t)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
		ai = bA
		goto af
	}
	n = 0
	goto c
ag:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ag&64 != 0 {
		goto ai
	}
	aj = bx
aj:
	base.MemoryCopy(m, bB+ai, aj, t)
	goto ah
ai:
	aj = d + 8
	goto aj
W:
	A = d + 8
	goto X
ak:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bF-p) < uint32(j) {
		goto al
	}
	al = p
am:
	K = al + j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	if uint32(K) < uint32(p) {
		goto ak
	}
	if A != 0 {
		goto an
	}
	B = 1
ao:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if am != 0 {
		goto ap
	}
	an = 2
aq:
	ao = p<<1 + an
	if uint32(j) <= 15 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn315(m, B, j, ao, K-p)
	a = m.M
	b = m.StepsLeft
	n = 1
	goto c
al:
	m.StepsLeft = b - 1
	bG = Fn1106(m, J, j)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
		al = bH
		goto am
	}
	n = 0
	goto c
an:
	B = A
	goto ao
ap:
	an = am
	goto aq
ar:
	if j == 0 {
		goto as
	}
	L = ao
	N = B
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(bI)
	ap = N + 1
	if uint32(ap) < uint32(B+j) {
		L = L + 2
		N = ap
		goto at
	}
	goto ad
as:
	n = 1
	goto c
Z:
	m.StepsLeft = b - 1
	bK = Fn1106(m, J, j)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
		aq = bL
		goto aa
	}
	n = 0
	goto c
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, bM+aq<<1, A, ar)
	goto ac
r:
	if D == as {
		goto au
	}
	at = D
av:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = 91
	*(*uint8)(unsafe.Add(a, uint32(at+bR))) = uint8(bS)
	goto u
au:
	m.StepsLeft = b - 1
	bP = Fn1105(m, C, 1)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		g = l
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = bQ
	goto av
s:
	m.StepsLeft = b - 1
	bT = Fn1106(m, C, 1)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		g = l
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = bU
	goto t
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&64 != 0 {
		goto aw
	}
	E = b6
ax:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA&1024 != 0 {
		goto ay
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(cb) < uint32(k+q) {
		goto az
	}
	aG = q
aA:
	aH = k << 1
	if aH != 0 {
		goto aB
	}
aC:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cf + k
aD:
	o = 1
	goto b
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(b0) < uint32(ax+u) {
		goto aE
	}
	ay = ax
aF:
	if u != 0 {
		goto aG
	}
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b4 + u
	o = 1
	goto b
aE:
	m.StepsLeft = b - 1
	b1 = Fn1105(m, O, u)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
		ay = b2
		goto aF
	}
	o = 0
	goto b
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aw&64 != 0 {
		goto aI
	}
	az = bZ
aJ:
	base.MemoryCopy(m, b3+ay, az, u)
	goto aH
aI:
	az = d + 8
	goto aJ
aw:
	E = d + 8
	goto ax
aK:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(b7-q) < uint32(k) {
		goto aL
	}
	aB = q
aM:
	P = aB + k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	if uint32(P) < uint32(q) {
		goto aK
	}
	if E != 0 {
		goto aN
	}
	F = 1
aO:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aC != 0 {
		goto aP
	}
	aD = 2
aQ:
	aE = q<<1 + aD
	if uint32(k) <= 15 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn315(m, F, k, aE, P-q)
	a = m.M
	b = m.StepsLeft
	o = 1
	goto b
aL:
	m.StepsLeft = b - 1
	b8 = Fn1106(m, O, k)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
		aB = b9
		goto aM
	}
	o = 0
	goto b
aN:
	F = E
	goto aO
aP:
	aD = aC
	goto aQ
aR:
	if k == 0 {
		goto aS
	}
	Q = aE
	R = F
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(ca)
	aF = R + 1
	if uint32(aF) < uint32(F+k) {
		Q = Q + 2
		R = aF
		goto aT
	}
	goto aD
aS:
	o = 1
	goto b
az:
	m.StepsLeft = b - 1
	cc = Fn1106(m, O, k)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		cd = *(*int32)(unsafe.Add(a, uint32(f)+16))
		aG = cd
		goto aA
	}
	o = 0
	goto b
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ce+aG<<1, E, aH)
	goto aC
w:
	if G == aI {
		goto aU
	}
	aJ = G
aV:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = 93
	*(*uint8)(unsafe.Add(a, uint32(aJ+cj))) = uint8(ck)
	goto z
aU:
	m.StepsLeft = b - 1
	ch = Fn1105(m, C, 1)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		g = l
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = ci
	goto aV
x:
	m.StepsLeft = b - 1
	cl = Fn1106(m, C, 1)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		g = l
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = cm
	goto y
A:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+112))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+448))
	g = ct
	goto a
B:
	m.StepsLeft = b - 1
	cv = Fn6720(m, aO, H+aN, aM)
	a = m.M
	b = m.StepsLeft
	aP = cv
	goto C
k:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	v = g
	goto d
E:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aR == I {
		v = g
		goto d
	}
	aS = aR
	goto k
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aQ != I {
		aS = aQ
		goto k
	}
	v = g
	goto d
}
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, b, aj, ak, f, q, x, y, al, d, z, g, h, A, B, C int32
	var am, an, D, r, ao, ap, aq, E, F, G, H, ar, I, as, at, au int32
	var k, av, aw, ax, J, K, L, N, O, P, l, ay, s, az, Q, R int32
	var aA, aB, aC, aD, S, t, aE, u, T, U, aF, e, V, i, j, v int32
	var W, X, aG, aH, Y, w, aI, aJ, Z, aa, ab, ac, ad, aK, ae, aL int32
	var aM, aN, n, aO, aP, aQ, af, ag, ah, aR, aS, o, aT, p, aU int32
	ai = m.G0
	b = ai - 32
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj != 0 {
		goto l
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(uint32(O) >> 25)
	if uint32(P) <= uint32(N) {
		goto m
	}
	l = P
n:
	if 3254779904 <= uint32(O) {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s = ay + 72
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(az+56)))
	R = l << 3
	aA = *(*int32)(unsafe.Add(a, uint32(Q+R)))
	if aA != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	aB = Fn6632(m, l0, s, l, 1)
	a = m.M
	c = m.StepsLeft
	if aB == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	S = aD
r:
	t = *(*int32)(unsafe.Add(a, uint32(S+R)+4))
	if t == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	u = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if T == 45 {
		goto t
	}
	e = T
u:
	switch e {
	case 0, 9, 10, 11:
		goto v
	case 1:
		goto w
	case 2, 3, 4:
		i = 0
		j = e
		goto a
	case 5, 6, 7:
		goto x
	default:
	case 13, 14, 15:
		goto y
	case 17, 18, 19:
		goto z
	case 21, 22, 23:
		goto A
	case 25, 26, 27:
		V = e
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aT = m.G0
	p = aT - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	m.StepsLeft = c - 1
	aU = Fn10873(m, 8584077, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aU
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return o
l:
	ak = m.G0
	f = ak - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if x == 45 {
		goto B
	}
	d = x
C:
	switch d {
	case 0, 9, 10, 11:
		goto D
	case 1:
		goto E
	case 2, 3, 4:
		g = 0
		h = d
		goto b
	case 5, 6, 7:
		goto F
	default:
	case 13, 14, 15:
		goto G
	case 17, 18, 19:
		goto H
	case 21, 22, 23:
		goto I
	case 25, 26, 27:
		z = d
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o = L
	goto c
b:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == A {
		r = A
		goto h
	}
	C = 0
	am = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if am == C {
		r = C
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if an&128 != 0 {
		goto K
	}
	D = 1
L:
	r = D
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = c - 1
	E = Fn5881(m, l0, l1, ao, ap, g, aq)
	a = m.M
	c = m.StepsLeft
	F = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if E != 0 {
		goto M
	}
	J = G
	K = F
	L = 0
N:
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	m.G0 = f + 16
	goto J
F:
	g = 2
	h = d
	goto b
g:
	g = 16
	h = z
	goto b
B:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if 16 < uint32(y) {
		z = 25
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))))
	d = al
	goto C
I:
	g = 12
	h = d
	goto b
H:
	g = 8
	h = d
	goto b
E:
	g = 7
	h = d
	goto b
G:
	g = 6
	h = d
	goto b
D:
	g = 4
	h = d
	goto b
K:
	D = 2
	goto L
M:
	H = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar != 0 {
		k = H
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if as == 0 {
		goto i
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if at&16 == 0 {
		k = H
		goto d
	}
i:
	if q == 0 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = au & 1
d:
	m.StepsLeft = c - 1
	av = Fn1633(m, l0, (h+r)&255, k, f+12, q)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = ax
	K = aw
	L = av
	goto N
O:
	k = 0
	goto d
m:
	l = N
	goto n
p:
	S = Q
	goto r
q:
	o = 0
	goto c
s:
	o = 0
	goto c
a:
	v = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == v {
		w = v
		goto j
	}
	X = 0
	aG = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if aG == X {
		w = X
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if aH&128 != 0 {
		goto P
	}
	Y = 1
Q:
	w = Y
j:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = c - 1
	Z = Fn5881(m, l0, l1, aI, t, i, aJ)
	a = m.M
	c = m.StepsLeft
	aa = 20
	ab = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	if Z != 0 {
		goto R
	}
	af = v
	ag = ac
	ah = ab
S:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	o = af
	goto c
x:
	i = 2
	j = e
	goto a
f:
	i = 16
	j = V
	goto a
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if 16 < uint32(U) {
		V = 25
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[25]))))
	e = aF
	goto u
A:
	i = 12
	j = e
	goto a
z:
	i = 8
	j = e
	goto a
w:
	i = 7
	j = e
	goto a
y:
	i = 6
	j = e
	goto a
v:
	i = 4
	j = e
	goto a
P:
	Y = 2
	goto Q
R:
	ad = 1
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aK != 0 {
		n = ad
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if aL == 0 {
		goto k
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if aM&16 == 0 {
		n = ad
		goto e
	}
k:
	if u == 0 {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = aN & 1
e:
	m.StepsLeft = c - 1
	aO = Fn1633(m, l0, (j+w)&255, n, b+28, u)
	a = m.M
	c = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = aO
	ag = aQ
	ah = aP
	goto S
T:
	n = 0
	goto e
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, A, f, B, l, C, n, D, o, p, E, q, F, g, G int32
	var h, H, r, s, t, I, u, J, K, L, v, N, O, e, P, i int32
	var j, w, x, y, Q, R, S, T int64
	var b, z float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if A&48 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	if e == 25358648 {
		goto e
	}
	if e == 25377272 {
		goto f
	}
	if e == 25380952 {
		goto g
	}
	if e == 25361976 {
		goto h
	}
	if e == 25394840 {
		goto i
	}
	if e == 25358672 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	m.StepsLeft = c
	return 1
d:
	f = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = base.B2i32(uint32(C) <= uint32(l))
	if n == 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if o != 0 {
		goto m
	}
n:
	g = 1
b:
	if n == 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1304)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1304)) = uint8(r)
	s = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, s, r)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(t < 2)|base.B2i32(t == 3) == 0 {
		goto q
	}
r:
	*(*uint8)(unsafe.Add(a, uint32(h)+1304)) = uint8(H)
	v = s
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = N - 1
	m.G0 = f
	m.StepsLeft = c
	return v
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+116))
	m.StepsLeft = c - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	v = L
	goto s
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(D) < uint32(f) {
		goto c
	}
	goto l
m:
	p = 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(E)+568))
	if q == 0 {
		g = p
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+296))
	if F != q {
		g = p
		goto b
	}
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0+92+g<<2)))
	if uint32(G) < uint32(f) {
		goto c
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto r
a:
	m.StepsLeft = c
	return 1
e:
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(P != 0)) | -515396075520
	goto a
f:
	j = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if uint64(j) < 18446743528248705024 {
		goto t
	}
	b = base.F64_convert_i32_s(base.I32_wrap_i64(j))
u:
	w = base.I64_reinterpret_f64(b)
	x = w & 9223372036854775807
	y = 9218868437227405312
	i = 0
	if base.B2i32(w == int64(-9223372036854775807-1))|base.B2i32(x == y)|base.B2i32(uint64(y) < uint64(x))|base.B2i32(base.F64_ge(b, float64(-2.147483648e+09)) == i)|(base.B2i32(base.F64_le(b, float64(2.147483647e+09)) == i)|base.F64_ne(b, base.F64_trunc(b))) == i {
		goto v
	}
	if base.F64_ne(b, b) != 0 {
		goto w
	}
	z = b
x:
	*(*float64)(unsafe.Add(a, uint32(l2))) = z
	goto a
t:
	b = base.F64_reinterpret_i64(j)
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(b)) | -541165879296
	goto a
w:
	z = math.Float64frombits(uint64(0x7ff8000000000000))
	goto x
g:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(d+16))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q | -489626271744
	goto a
h:
	R = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R
	goto a
i:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(d+16))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S | -485331304448
	goto a
j:
	T = int64(*(*uint32)(unsafe.Add(a, uint32(d+16))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = T | -493921239040
	goto a
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, p, q, S, T, r, s, g, t, h, u, j, v, w, d int32
	var k, l, n, x, y, z, A, B, i, f, o, C, D, E, F, G int32
	var H, I, J, K, L, N, e int32
	var O, P, Q int64
	R = m.G0
	c = R - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch p {
	case 0, 2:
		goto d
	case 1:
		goto c
	default:
	}
	q = p - 3
	if 8 <= uint32(q&255) {
		goto e
	}
	switch q {
	case 0:
		goto f
	default:
	case 5:
		goto g
	case 7:
		goto h
	}
d:
	g = l3 & 65535
	t = 16
	h = int32(uint32(l3) >> (uint(t) % 32))
	u = l3 + l4 - 1
	j = int32(uint32(u) >> (uint(t) % 32))
	if h == j {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, l4)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto j
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	m.StepsLeft = b - 1
	l = Fn6902(m, l0, l1, c, h)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto k
	}
	x = g
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != 0 {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if z != 0 {
		goto o
	}
p:
	if l == 0 {
		goto b
	}
	A = 1
	B = u&65535 + A
	i = h + A
	f = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(j) {
		goto r
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	G = Fn6902(m, l0, l1, c, j)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto t
	}
u:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	if L == N {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8603167
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8602913
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(T)))
	if r != 0 {
		goto v
	}
	s = 0
w:
	e = s
	goto a
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch S - 2 {
	case 0, 2, 3, 4, 5, 6, 7, 8:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto c
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto z
v:
	s = r + l3
	goto w
i:
	m.StepsLeft = b - 1
	v = Fn6902(m, l0, l1, l2, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto A
	}
	w = 0
B:
	e = w
	goto a
A:
	w = v + g
	goto B
j:
	k = 0
	if l1 == k {
		e = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	e = k
	goto a
k:
	n = 65536 - g
	if n != 0 {
		goto C
	}
D:
	x = d + n
	goto l
C:
	base.MemoryCopy(m, d, l+g, n)
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto p
r:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	o = Fn6902(m, l0, l1, c, i)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto E
	}
	D = f
F:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto G
	}
H:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if F != 0 {
		goto I
	}
J:
	if o != 0 {
		i = i + 1
		f = D
		goto q
	}
	goto b
E:
	C = 65536
	base.MemoryCopy(m, f, o, C)
	D = f + C
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto J
s:
	if B != 0 {
		goto K
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto M
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if I != 0 {
		goto O
	}
P:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
	if J == 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
K:
	base.MemoryCopy(m, f, G, B)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto P
t:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	goto u
}
func Fn6986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	a := m.M
	var ar, o, D, as, e, b, at, d, au, av, E, F, q, aw, k, G int32
	var H, I, r, J, ax, ay, K, L, az, s, N, p, O, P, t, u int32
	var Q, R, aA, S, T, U, V, W, v, X, w, x, Y, Z, aa, ab int32
	var aB, ac, ad, ae, y, af, l, n, z, ag, aC, aD, ah, aE, aF, A int32
	var B, ai, aj, aG, aH, aI, aJ, aK, aL, aM, aN, C, aO, c, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, ak, al, am, g, h, an, i, j, aX, aY int32
	var aZ, ao, ap, a0 int32
	var a1, aq int64
	ar = m.G0
	o = ar - 16
	m.G0 = o
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = as & 15
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(D)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at&64 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if l2 != au {
		goto m
	}
	E = d
n:
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 0 {
		A = F
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
o:
	m.G0 = o + 16
	m.StepsLeft = f
	return
d:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aX&8 != 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+j<<2)+44))
	ao = aZ
q:
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(ap)
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ap)
	goto o
f:
	aj = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG == l2 {
		g = b
		h = aj
		goto a
	}
	if e == 1 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == l2 {
		an = b
		goto h
	}
	if uint32(e) < 3 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aI == l2 {
		am = b
		goto i
	}
	if e == 3 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l2 == aJ {
		goto r
	}
	if uint32(e) < 5 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == l2 {
		al = b
		goto j
	}
	if e == 5 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l2 == aL {
		goto s
	}
	if uint32(e) < 7 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM == l2 {
		ak = b
		goto k
	}
	if e == 7 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aN != l2 {
		goto b
	}
	i = b
	j = 7
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto c
g:
	B = A & -8
	if B == 0 {
		goto c
	}
	ai = A & 7
	if base.B2i32(b == B)&base.B2i32(uint32(e) <= uint32(ai)) != 0 {
		goto c
	}
	i = B
	j = ai
	goto d
u:
	q = o + 8
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw == 0 {
		goto v
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	H = 32 - G
	if k != 0 {
		goto w
	}
	I = 0
x:
	r = k + I<<2
	J = l2 & 7
	if J != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 192
	if ay&K == K {
		goto z
	}
	L = 20
A:
	az = *(*int32)(unsafe.Add(a, uint32(l2+L)))
	s = az
l:
	N = s * -1640531527
	if uint32(N) <= 1 {
		goto B
	}
	p = N & -2
C:
	O = int32(uint32(p) >> (uint(G) % 32))
	P = O << 2
	t = r + P
	u = P + k
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q == 0 {
		l = t
		n = u
		goto e
	}
	if p == Q&-2 {
		goto D
	}
E:
	S = -1
	T = int32(int64(S<<(uint(H)%32)) ^ int64(S))
	U = T & (O + 1)
	V = U << 2
	W = r + V
	v = V + k
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if X == 0 {
		l = W
		n = v
		goto e
	}
	w = 2
	x = W
	Y = X
	Z = v
	aa = U
F:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if p == Y&-2 {
		goto G
	}
H:
	ac = (w + aa) & T
	ad = ac << 2
	ae = r + ad
	y = ad + k
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if af != 0 {
		w = w + 1
		x = ae
		Y = af
		Z = y
		aa = ac
		goto F
	}
	l = ae
	n = y
e:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q))) = l
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a1
	aq = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	z = base.I32_wrap_i64(aq)
	if z == 0 {
		goto t
	}
	ag = base.I32_wrap_i64(int64(uint64(aq) >> 32))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 2 <= uint32(aC) {
		goto J
	}
	ah = 0
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(aE) < 2 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aF
	goto g
m:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av != l2 {
		goto u
	}
	E = d + 8
	goto n
v:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto I
w:
	I = int32(1) << (uint(H) % 32)
	goto x
y:
	if J != 4 {
		s = l2 * -1640531527
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2^4)+8))
	s = ax
	goto l
z:
	L = 28
	goto A
B:
	p = -2
	goto C
D:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(R&-8+R&7<<2)+4))
	if aA == l2 {
		l = t
		n = u
		goto e
	}
	goto E
G:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab&-8+ab&7<<2)+4))
	if aB == l2 {
		l = x
		n = Z
		goto e
	}
	goto H
J:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = aD
	goto K
h:
	i = an
	j = 1
	goto d
a:
	i = g
	j = h
	goto d
i:
	g = am
	h = 2
	goto a
j:
	g = al
	h = 4
	goto a
k:
	g = ak
	h = 6
	goto a
b:
	C = b
L:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aO&16 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == l2 {
		g = c
		h = aj
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ == l2 {
		an = c
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aR == l2 {
		am = c
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l2 == aS {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aT == l2 {
		al = c
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l2 == aU {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aV == l2 {
		ak = c
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aW != l2 {
		C = c
		goto L
	}
	g = c
	h = 7
	goto a
r:
	i = b
	j = 3
	goto d
s:
	i = b
	j = 5
	goto d
M:
	g = c
	h = 3
	goto a
N:
	g = c
	h = 5
	goto a
p:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1)+36)))
	ao = aY
	goto q
}
func Fn7046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var aF uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, aG, e, aH, o, C, S, T, aI, p, q, aJ, U, aK, V int32
	var D, r, aL, aM, aN, aO, aP, aQ, W, X, E, aR, i, aS, s, f int32
	var t, aT, Y, u, F, Z, aU, aa, ab, ac, ad, j, aV, aW, aX, ae int32
	var k, aY, v, g, w, aZ, af, x, G, ag, a0, ah, ai, aj, ak, l int32
	var a1, a2, a3, al, a4, a5, h, y, a6, d, am, H, z, an, a7, ao int32
	var ap, A, a8, aq, ar, as, at, I, J, K, au, L, a9, N, B, ba int32
	var O, P, bb, av, aw, bc, bd, ax, be, bf, ay, bg, bh, bi, bj, Q int32
	var bk, bl, az, bm, bn, aA, aB, bo, bp, aC, bq, br, aD, bs, bt, bu int32
	var bv, R, bw, bx, aE, by int32
	var bz, bA int64
	_, _, _, _, _ = ba, bk, bm, bw, by
	n = m.G0
	c = n + -64
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e != 0 {
		goto j
	}
	o = 0
k:
	C = e + o<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	S = C + o<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	T = l0 + 16
	if e == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aI) {
		goto e
	}
	p = e + 4
	q = o<<2 + e + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) <= uint32(q) {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aJ) < 2 {
		p = p + 4
		q = q + 8
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	bz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bA
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(U)
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aK)
	m.StepsLeft = b - 1
	Fn7047(m, n+-56)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if V != D {
		goto n
	}
o:
	if l2 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7047(m, n+-32)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = c - -64
	m.StepsLeft = b
	return aG
j:
	o = int32(1) << (uint(32-aH) % 32)
	goto k
n:
	r = V
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aM)
	if aL == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, 8487296)
	a = m.M
	b = m.StepsLeft
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(W)
	if aQ == W {
		goto t
	}
u:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if X == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7025(m, X+16, l1)
	a = m.M
	b = m.StepsLeft
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = a4 + 8
	y = a5 + 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(h) {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(a6) < 2 {
		h = h + 8
		y = y + 4
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	if h != D {
		r = h
		goto r
	}
	goto o
t:
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aR&1 != 0 {
		goto x
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = m.G0
	v = aY - 16
	m.G0 = v
	g = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	if g != 0 {
		goto y
	}
z:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(ak&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if a1 != 1 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if k == a2 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1413(m, l+128, v+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = v + 16
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a3 - al
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(al)
	goto f
s:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aN)
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = m.G0
	s = aS - 16
	m.G0 = s
	f = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	if f != 0 {
		goto C
	}
D:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if aV != 1 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if i == aW {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1413(m, j+128, s+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = s + 16
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aX + 1
	goto B
C:
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t != 0 {
		goto F
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if ac != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto D
F:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	Y = int32(1) << (uint(32-aT) % 32)
	u = Y<<2 + t + 16
	F = t
	Z = Y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(aU) < 2 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if u == aa {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
g:
	ab = Z - 1
	if ab != 0 {
		u = u + 32
		F = F + 4
		Z = ab
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto I
E:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto b
y:
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if w != 0 {
		goto K
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if aj != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto z
K:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	af = int32(1) << (uint(32-aZ) % 32)
	x = af<<2 + w + 16
	G = w
	ag = af
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(a0) < 2 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if x == ah {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
h:
	ai = ag - 1
	if ai != 0 {
		x = x + 32
		G = G + 4
		ag = ai
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto N
A:
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = 0
	goto a
P:
	bn = m.G1
	aA = 40
	*(*int32)(unsafe.Add(a, uint32(bn+aA))) = am
	aB = 8530256
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+aA)))
	m.StepsLeft = b - 1
	aC = Fn927(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	if bq < 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	br = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aD = br
R:
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	bt = *(*int32)(unsafe.Add(a, _consts[12]))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if bu == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bv = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	R = 25925896
	m.StepsLeft = b - 1
	bw = Fn985(m, aB, bv, 1, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, R)
	a = m.M
	b = m.StepsLeft
S:
	m.StepsLeft = b - 1
	bx = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = 25925896
	m.StepsLeft = b - 1
	by = Fn985(m, aC, bx, 1, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bt
	*(*int32)(unsafe.Add(a, _consts[11])) = bs
	if base.B2i32(aD == 0) == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	am = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn7047(m, n+-32)
	a = m.M
	b = m.StepsLeft
	H = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	an = z & 128
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	ao = z & 15
	if ao == H {
		J = H
		K = H
		goto c
	}
	ap = m.G1
	A = ap + 52
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if a8 != aq&1073741823 {
		O = 63
		goto d
	}
	if z&3 != 1 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if ar == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = ar - 1
	P = 0
V:
	if P == 0 {
		goto q
	}
	bb = m.G1
	av = 40
	*(*int32)(unsafe.Add(a, uint32(bb+av))) = P
	aw = 8530192
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc+av)))
	m.StepsLeft = b - 1
	ax = Fn927(m, bd)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	if be < 0 {
		goto W
	}
	m.StepsLeft = b - 1
	bf = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ay = bf
X:
	bg = *(*int32)(unsafe.Add(a, _consts[11]))
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if bi == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bj = Fn1018(m, aw)
	a = m.M
	b = m.StepsLeft
	Q = 25925896
	m.StepsLeft = b - 1
	bk = Fn985(m, aw, bj, 1, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, Q)
	a = m.M
	b = m.StepsLeft
Y:
	m.StepsLeft = b - 1
	bl = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	az = 25925896
	m.StepsLeft = b - 1
	bm = Fn985(m, ax, bl, 1, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bh
	*(*int32)(unsafe.Add(a, _consts[11])) = bg
	if base.B2i32(ay == 0) == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = O
	goto V
c:
	au = d + 5332
ab:
	aF++
	if aF&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	a9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(au))), base.Ui32(L), base.Ui32(J)))
	if L != a9 {
		goto ab
	}
	N = 0
	if base.B2i32(ao == N)|base.B2i32(an == N) == N {
		goto ac
	}
ad:
	B = 0
	if base.B2i32(a7 == B)&base.B2i32(B <= L) != 0 {
		O = B
		goto d
	}
	ba = base.AtomicNotify(m, au, int32(0), int32(1))
	O = B
	goto d
i:
	if an != 0 {
		goto ae
	}
af:
	as = aq << 1 & (z << 29) >> 31 & 2147483647
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	if I == ap+124 {
		J = as
		K = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I-4))) = at
	J = as
	K = A
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = d + 5344
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = 0
	goto ad
W:
	ay = 0
	goto X
Z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aa
Q:
	aD = 0
	goto R
T:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto U
}
func Fn7152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, d, e, c, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, h, ac, ad, q, ae, K, r, L, N, O int32
	var j, k, l, i, P, af, n, Q, ag, ah, ai, R, aj, S, ak, T int32
	var al, am, o, U, an, ao, ap, V, aq, W, X, ar, as, at, Y, Z int32
	var s, au, f, aa, av, p, aw int32
	var ax int64
	ab = m.G0
	g = ab - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == c {
		h = e
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	u = c + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = t & 255
	if 0 <= t {
		goto e
	}
	if u == e {
		h = e
		goto a
	}
	w = v & 127
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	y = c + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	z = x & 255
	if 0 <= x {
		goto f
	}
	if y == e {
		h = e
		goto a
	}
	A = z<<7&16256 | w
	B = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	C = c + 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	D = B & 255
	if 0 <= B {
		goto g
	}
	if C == e {
		h = e
		goto a
	}
	E = D<<14&2080768 | A
	F = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	G = c + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	H = F & 255
	if 0 <= F {
		goto h
	}
	if G == e {
		h = e
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	J = c + 5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if 15 < uint32(I) {
		h = J
		goto a
	}
	i = H<<21&266338304 | I<<28 | E
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(P)+144))
	if uint32(af) <= uint32(i) {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(P)+140))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 1 {
		goto d
	}
	T = S + i*72
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if al == 1 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(T)+60)))
	if am&1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if U != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	V = an + ao - ap
l:
	m.StepsLeft = b - 1
	aq = Fn7050(m, o, V, 8483443)
	a = m.M
	b = m.StepsLeft
	f = aq
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
m:
	aa = 0
	av = m.G0
	p = av - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	m.StepsLeft = b - 1
	aw = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aw
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = int32(int64(k<<(uint(j)%32)) | int64(l))
	goto i
a:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8400361
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + h - ac
	q = 0
	ae = m.G0
	K = 16
	r = ae - K
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	m.StepsLeft = b - 1
	L = Fn5133(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + K
	if L == 0 {
		f = q
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if O == 0 {
		f = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	f = q
	goto b
e:
	j = 0
	k = v
	l = 0
	goto c
f:
	j = 7
	k = z
	l = w
	goto c
g:
	j = 14
	k = D
	l = A
	goto c
h:
	j = 21
	k = H
	l = E
	goto c
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if Q != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	R = ag + ah - ai
o:
	m.StepsLeft = b - 1
	aj = Fn7050(m, n, R, 8516967)
	a = m.M
	b = m.StepsLeft
	f = aj
	goto b
n:
	R = Q
	goto o
d:
	W = l0 + 16
	ax = *(*int64)(unsafe.Add(a, uint32(S+i*72)+48))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == ar {
		goto p
	}
	Y = X
q:
	Z = 1
	s = Y + Z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if s == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(au+s<<3-8))) = ax
	f = Z
	goto b
k:
	V = U
	goto l
p:
	m.StepsLeft = b - 1
	as = Fn11044(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Y = at
		goto q
	}
	f = 0
	goto b
}
func Fn7336(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, w, c, x, as, at, y, z, au, j, A, B, av, C, k, D int32
	var E, d, F, aw, f, G, H, ax, I, ay, J, az, K, g, L, aA int32
	var N, O, P, Q, R, S, e, T, h, U, V, l, n, W, X, Y int32
	var o, Z, aa, ab, p, ac, ad, q, ae, af, ag, r, ah, ai, aB, aC int32
	var aD, s, t, aj, ak, al, aE, i, aF, am, an, aG, u, aH, aI, aJ int32
	var aK, ao, ap, aq, aL, v int64
	_ = aJ
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ar != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aK + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = 32 - at
	z = int32(1) << (uint(y) % 32)
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au != 0 {
		goto c
	}
	j = 0
d:
	if uint32(x+as) < uint32(int32(uint32(j*3)>>2)) {
		goto a
	}
	A = 2
	if uint32(x) < uint32(int32(uint32(j)>>(uint(A)%32))) {
		goto e
	}
	B = z
f:
	m.StepsLeft = b - 1
	av = Fn7202(m, c, B, 0)
	a = m.M
	b = m.StepsLeft
	if av != 2 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao + 256
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == C {
		goto a
	}
	D = 32 - base.I32_wrap_i64(ao)&255
	E = int32(1) << (uint(D) % 32)
	if 2 <= uint32(D) {
		goto g
	}
	g = k
	L = E
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA & -2
	N = L - 1
	if N != 0 {
		g = g + 4
		L = N
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O == 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	P = base.I32_wrap_i64(ap) & 255
	Q = 32 - P
	R = Q
	S = P
	e = O
	T = int32(1) << (uint(Q) % 32)
	h = 0
	aq = ap
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 2
	V = h << (uint(U) % 32)
	l = e + V
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	W = 0
	if base.B2i32(uint32(U) <= uint32(n))&base.B2i32(n&1 == W) == W {
		goto k
	}
	X = 2
	Y = e + T<<(uint(X)%32)
	o = int32(uint32(n) >> (uint(S) % 32))
	Z = e + o<<(uint(X)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&1 != 0 {
		goto l
	}
	ag = o
	r = Z
	ah = aa
m:
	ai = 1
	m.StepsLeft = b - 1
	Fn7337(m, V+Y, Y+ag<<2, base.B2i32(uint32(ai) < uint32(ah)))
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	*(*int32)(unsafe.Add(a, uint32(r))) = aB | ai
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = aD
	t = h
	v = aL
n:
	if s == 0 {
		goto a
	}
	aj = base.I32_wrap_i64(v) & 255
	ak = 32 - aj
	al = int32(1) << (uint(ak) % 32)
	if uint32(t) < uint32(al) {
		R = ak
		S = aj
		e = s
		T = al
		h = t
		aq = v
		goto j
	}
a:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aE != 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	am = aF << 2
	if 12 <= uint32(am) {
		goto o
	}
	u = 4
p:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aH == 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(uint32(u)>>(uint(32-aI)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aJ = Fn7202(m, i, u, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	j = z
	goto d
e:
	B = A << (uint(y) % 32)
	goto f
g:
	d = k
	F = E & -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	f = -2
	*(*int32)(unsafe.Add(a, uint32(d))) = aw & f
	G = 4
	H = d + G
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ax & f
	I = d + 8
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ay & f
	J = d + 12
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = az & f
	K = F - G
	if K != 0 {
		d = d + 16
		F = K
		goto q
	}
	goto i
k:
	s = e
	t = h + 1
	v = aq
	goto n
l:
	ab = -1
	p = 1
	ac = o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	q = (p + ac) & int32(int64(ab<<(uint(R)%32))^int64(ab))
	ae = e + q<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af&ad != 0 {
		p = p + ad
		ac = q
		goto r
	}
	ag = q
	r = ae
	ah = af
	goto m
o:
	an = 1
	aG = base.I32_div_u_s(am|2, int32(3))
	u = an << (uint(0-base.I32_clz(aG-an)) % 32)
	goto p
}
func Fn7382(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, w, c, x, as, at, y, z, au, j, A, B, av, C, k, D int32
	var E, d, F, aw, f, G, H, ax, I, ay, J, az, K, g, L, aA int32
	var N, O, P, Q, R, S, e, T, h, U, V, l, n, W, X, Y int32
	var o, Z, aa, ab, p, ac, ad, q, ae, af, ag, r, ah, ai, aB, aC int32
	var aD, s, t, aj, ak, al, aE, i, aF, am, an, aG, u, aH, aI, aJ int32
	var aK, ao, ap, aq, aL, v int64
	_ = aJ
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ar != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aK + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = 32 - at
	z = int32(1) << (uint(y) % 32)
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != 0 {
		goto c
	}
	j = 0
d:
	if uint32(x+as) < uint32(int32(uint32(j*3)>>2)) {
		goto a
	}
	A = 2
	if uint32(x) < uint32(int32(uint32(j)>>(uint(A)%32))) {
		goto e
	}
	B = z
f:
	m.StepsLeft = b - 1
	av = Fn5655(m, c, B)
	a = m.M
	b = m.StepsLeft
	if av != 2 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao + 256
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == C {
		goto a
	}
	D = 32 - base.I32_wrap_i64(ao)&255
	E = int32(1) << (uint(D) % 32)
	if 2 <= uint32(D) {
		goto g
	}
	g = k
	L = E
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA & -2
	N = L - 1
	if N != 0 {
		g = g + 4
		L = N
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	P = base.I32_wrap_i64(ap) & 255
	Q = 32 - P
	R = Q
	S = P
	e = O
	T = int32(1) << (uint(Q) % 32)
	h = 0
	aq = ap
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 2
	V = h << (uint(U) % 32)
	l = e + V
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	W = 0
	if base.B2i32(uint32(U) <= uint32(n))&base.B2i32(n&1 == W) == W {
		goto k
	}
	X = 2
	Y = e + T<<(uint(X)%32)
	o = int32(uint32(n) >> (uint(S) % 32))
	Z = e + o<<(uint(X)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&1 != 0 {
		goto l
	}
	ag = o
	r = Z
	ah = aa
m:
	ai = 1
	m.StepsLeft = b - 1
	Fn7337(m, V+Y, Y+ag<<2, base.B2i32(uint32(ai) < uint32(ah)))
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	*(*int32)(unsafe.Add(a, uint32(r))) = aB | ai
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = aD
	t = h
	v = aL
n:
	if s == 0 {
		goto a
	}
	aj = base.I32_wrap_i64(v) & 255
	ak = 32 - aj
	al = int32(1) << (uint(ak) % 32)
	if uint32(t) < uint32(al) {
		R = ak
		S = aj
		e = s
		T = al
		h = t
		aq = v
		goto j
	}
a:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aE != 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = aF << 2
	if 12 <= uint32(am) {
		goto o
	}
	u = 4
p:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aH == 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if int32(uint32(u)>>(uint(32-aI)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aJ = Fn5655(m, i, u)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	j = z
	goto d
e:
	B = A << (uint(y) % 32)
	goto f
g:
	d = k
	F = E & -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	f = -2
	*(*int32)(unsafe.Add(a, uint32(d))) = aw & f
	G = 4
	H = d + G
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ax & f
	I = d + 8
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ay & f
	J = d + 12
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = az & f
	K = F - G
	if K != 0 {
		d = d + 16
		F = K
		goto q
	}
	goto i
k:
	s = e
	t = h + 1
	v = aq
	goto n
l:
	ab = -1
	p = 1
	ac = o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	q = (p + ac) & int32(int64(ab<<(uint(R)%32))^int64(ab))
	ae = e + q<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af&ad != 0 {
		p = p + ad
		ac = q
		goto r
	}
	ag = q
	r = ae
	ah = af
	goto m
o:
	an = 1
	aG = base.I32_div_u_s(am|2, int32(3))
	u = an << (uint(0-base.I32_clz(aG-an)) % 32)
	goto p
}
func Fn7430(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, q, y, aa, ab, j, d, ac, r, a3, z, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, ad, e, ae, be, bf, bg, k, A, bh, c, af int32
	var ag, ah, i, B, ai, aj, ak, s, al, am, C, bi, an, ao, ap, D int32
	var E, F, aq, ar, as, bj, G, l, H, at, t, au, av, I, bk, bl int32
	var aw, ax, bm, bn, ay, bo, bp, bq, az, br, bs, g, aA, bt, bu, bv int32
	var bw, bx, J, aB, by, bz, bA, K, bB, bC, aC, n, bD, bE, f, bF int32
	var o, aD, L, aE, u, aF, aG, aH, aI, N, aJ, aK, aL, bG, aM, aN int32
	var aO, aP, aQ, O, P, Q, aR, bH, aS, aT, aU, R, S, aV, bI, bJ int32
	var aW, aX, bK, bL, v, bM, T, aY, U, bN, V, bO, h, W, bP int32
	var aZ, a0, X, a1, bQ, bR, bS, Y, Z, bT, bU, w, x, bV, p int64
	_, _, _ = bs, bB, bM
	a2 = m.G0
	q = a2 - 16
	m.G0 = q
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	a0 = 510
	X = aZ & a0
	if X == a0 {
		T = 255
		goto e
	}
	y = base.I32_wrap_i64(int64(uint64(aZ) >> 1))
	aa = y & 255
	if 12 <= uint32(aa-105) {
		goto n
	}
o:
	if 237 < uint64(X) {
		T = y
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto b
	}
	ac = 1
	switch d&(d<<(uint(ac)%32)^-1)&3 - ac {
	case 0:
		goto b
	default:
	case 2:
		goto d
	}
	r = d & -1048576
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a3 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if a4 == 0 {
		goto b
	}
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(a5)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if a6 == 1 {
		goto p
	}
q:
	bb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bb, d&-4, bd)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if j == 0 {
		goto f
	}
	ad = 1
	switch j&(j<<(uint(ad)%32)^-1)&3 - ad {
	case 0:
		goto f
	default:
	case 2:
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if e == 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	ae = 1
	switch d&(d<<(uint(ae)%32)^-1)&3 - ae {
	case 0:
		goto g
	default:
	case 2:
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if be != 0 {
		goto a
	}
g:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bf != 1 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+228))
	if bg != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = l1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+212))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(bo) < uint32(bp) {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if bq == 0 {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+144))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+968))
	if bu == 3 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if bv != 99 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = bx - 1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aB) <= uint32(J) {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 27
	*(*int32)(unsafe.Add(a, uint32(g))) = bz - -1048576
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = *(*int32)(unsafe.Add(a, uint32(bA)+68))
	bB = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(K)+1260)), base.Ui32(int32(1))))
	bC = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+1276)), uint32(bC))
	m.StepsLeft = b - 1
	Fn7353(m, K)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = q + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bO = m.G0
	h = bO - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8579281
	W = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, W, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, bP, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = W
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 0
	if 238 <= uint64(X) {
		goto x
	}
	U = aY
y:
	if uint32(U&255) <= 16 {
		goto z
	}
	V = aY
A:
	if V == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, l0+8, V)
	goto a
n:
	ab = aa - 100
	if base.B2i32(27 < uint32(ab))|base.B2i32(int32(1)<<(uint(ab)%32)&251658241 == 0) != 0 {
		T = y
		goto e
	}
	goto o
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+68))
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9+172)))
	if a8 != ba {
		goto b
	}
	goto q
f:
	if d == 0 {
		goto a
	}
	aC = 1
	switch d&(d<<(uint(aC)%32)^-1)&3 - aC {
	case 0:
		goto a
	default:
	case 2:
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if bD != 1 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if l1 == bE {
		goto B
	}
	f = n + 200
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bF == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = -2
	L = *(*int32)(unsafe.Add(a, uint32(q+12)))
	aE = L * -480352335
	if uint32(aE) <= 1 {
		goto C
	}
	u = aE & aD
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aG = int32(uint32(u) >> (uint(aF) % 32))
	aH = aG << 2
	aI = o + aH
	N = *(*int32)(unsafe.Add(a, uint32(aI)))
	if N == 0 {
		goto c
	}
	aJ = 32 - aF
	if o != 0 {
		goto E
	}
	aK = 0
F:
	aL = o + aK<<2
	if u == N&-2 {
		goto G
	}
H:
	aM = -1
	aN = int32(int64(aM<<(uint(aJ)%32)) ^ int64(aM))
	aO = aN & (aG + 1)
	aP = o + aO<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto c
	}
	O = 2
	P = aQ
	Q = aO
	aR = aP
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == P&-2 {
		goto J
	}
K:
	aS = (O + Q) & aN
	aT = o + aS<<2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		O = O + 1
		P = aU
		Q = aS
		aR = aT
		goto I
	}
c:
	goto a
r:
	k = e + 200
	A = e + 228
	bh = m.G0
	c = bh - 32
	m.G0 = c
	af = -2
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = ag * -480352335
	if uint32(ah) <= 1 {
		goto L
	}
	i = ah & af
M:
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if B == 0 {
		goto N
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(k)))
	ai = base.I32_wrap_i64(a1) & 255
	aj = int32(uint32(i) >> (uint(ai) % 32))
	ak = 2
	s = B + aj<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	al = 32 - ai
	am = s + int32(1)<<(uint(al)%32)<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if C == 0 {
		goto O
	}
	if C&-2 != i {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if bi != ag {
		goto h
	}
	bR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	p = bR
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	if base.I32_wrap_i64(p) == 0 {
		goto j
	}
	ax = 1
	bm = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>32)))))
	if uint32(ax) < uint32(bm) {
		ay = ax
		goto P
	}
j:
	m.StepsLeft = b - 1
	bn = Fn1536(m, k, c+8, A)
	a = m.M
	b = m.StepsLeft
	ay = bn
P:
	m.G0 = c + 32
	if ay == 0 {
		goto w
	}
	goto s
L:
	i = af
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto j
O:
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	p = bQ
	goto i
h:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(an)
	ao = -1
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ap = s
	D = C
	E = 1
	F = B
	aq = an
	ar = aj
	Y = a1
	Z = bS
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = c + 8
	if aq != 0 {
		G = as
		l = F
		w = Y
		x = Z
		H = 1
		goto k
	}
	if D == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = D | 1
	bU = *(*int64)(unsafe.Add(a, uint32(k)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = c + 24
	l = bj
	w = bU
	x = Z
	H = 0
k:
	at = (E + ar) & int32(int64(ao<<(uint(al)%32))^int64(ao))
	t = l + at<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if l != 0 {
		goto S
	}
	au = 0
T:
	av = t + au<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 0 {
		goto U
	}
	aw = G
V:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	bV = *(*int64)(unsafe.Add(a, uint32(aw)))
	p = bV
	goto i
R:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	G = as
	l = F
	w = Y
	x = bT
	H = 1
	goto k
S:
	au = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto T
l:
	ap = t
	D = I
	E = E + 1
	F = l
	aq = H
	ar = at
	Y = w
	Z = x
	goto Q
U:
	if I&-2 != i {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if bk != bl {
		goto l
	}
	aw = c + 24
	goto V
t:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(az)
	br = *(*int32)(unsafe.Add(a, uint32(e)+252))
	bs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(br)+2284)), base.Ui32(az)))
	goto u
v:
	m.StepsLeft = b - 1
	Fn10874(m, J, aB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(n)+228)) = 0
	goto a
C:
	u = aD
	goto D
E:
	aK = int32(1) << (uint(aJ) % 32)
	goto F
m:
	if uint32(R) < 2 {
		goto c
	}
	if R&1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = 1
	aX = bJ - aW
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bL != 0 {
		goto Y
	}
	v = 0
Z:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(aX)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bM = Fn1135(m, f, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
G:
	bG = *(*int32)(unsafe.Add(a, uint32(aH+aL)))
	if bG == L {
		R = N
		S = aI
		goto m
	}
	goto H
J:
	bH = *(*int32)(unsafe.Add(a, uint32(aL+Q<<2)))
	if bH == L {
		R = P
		S = aR
		goto m
	}
	goto K
W:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aV
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI + aV
	goto X
Y:
	v = aW << (uint(32-bK) % 32)
	goto Z
x:
	U = T - 111
	goto y
z:
	bN = *(*int32)(unsafe.Add(a, uint32(U&255<<2)+uint32(_consts[51])))
	V = bN
	goto A
}
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, b, Q, R, t, i, S, T, U, u, l, V, j, f, v, g int32
	var k, W, n, X, Y, Z, aa, ab, ac, ad, ae, af, ag, d, w, e int32
	var x, ah, ai, y, o, p, q, z, aj, ak, al, am, an, ao, A, B int32
	var C, ap, aq, ar, as, at, au, av, D, aw, ax, ay, az, aA, E, r int32
	var F, G, aB, aC, H, I, h int32
	var J, K, L, N, s, aD, O int64
	P = m.G0
	b = P - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(Q - -64)))
	if J&-4294967296 != -523986010112 {
		goto f
	}
	m.StepsLeft = c - 1
	R = Fn7515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(t+32)))
	if K&-4294967296 != -523986010112 {
		goto h
	}
	i = 0
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+316))
	if i == U {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	A = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if i == 0 {
		H = B
		I = A
		goto e
	}
	C = b + 44
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	m.StepsLeft = c - 1
	aq = Fn7777(m, l0, C, b+24)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = -64
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(av-D))) = aD
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(aA-D)))
	if O&-4294967296 != -523986010112 {
		goto m
	}
	E = 0
n:
	r = E
o:
	if l2&255 == r&255 {
		goto p
	}
	if uint32(l2) < 16 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return h
e:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	h = 0
	goto b
f:
	r = base.I32_wrap_i64(J)
	goto o
g:
	h = 0
	goto b
h:
	i = base.I32_wrap_i64(K)
	goto i
j:
	L = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if L&-4294967296 != -523986010112 {
		goto r
	}
	u = 0
s:
	m.StepsLeft = c - 1
	l = Fn7589(m, l0, u)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l) | -489626271744
	f = 2
	v = j + 32
	N = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(N) < 18446743571198377984 {
		goto c
	}
	g = base.I32_wrap_i64(N)
	k = g & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if X == 0 {
		goto c
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if Z == 1 {
		goto u
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, ae, g, ag)
	a = m.M
	c = m.StepsLeft
c:
	s = *(*int64)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(v))) = s
	if uint64(s) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if w != j {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(f) < uint32(e) {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+196))
	y = ai + e
	if uint32(y) < uint32(f) {
		goto d
	}
	o = 3
	p = y
x:
	if uint32(f) < uint32(e) {
		goto y
	}
	q = e
z:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	if uint32(o) < uint32(p) {
		goto A
	}
	z = o
B:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = z - q
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 24
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	C = b + 44
	goto k
r:
	u = base.I32_wrap_i64(L)
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = V
	I = l0 + 24
	goto e
u:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ab != ad {
		goto c
	}
	goto v
D:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto C
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if ak != 0 {
		goto a
	}
	if w != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	am = *(*int32)(unsafe.Add(a, uint32(d)+172))
	an = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(am) < uint32(an) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
w:
	x = 3
	if uint32(x) < uint32(e) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+196))
	o = x
	p = ah + e
	goto x
y:
	q = f
	goto z
A:
	z = p
	goto B
E:
	m.StepsLeft = c - 1
	al = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if al == 0 {
		goto D
	}
	goto F
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	h = 0
	goto b
m:
	E = base.I32_wrap_i64(O)
	goto n
p:
	h = 1
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
q:
	F = r & 255
	if 16 <= uint32(F) {
		goto G
	}
	G = 2
	aB = *(*int32)(unsafe.Add(a, uint32(l2<<(uint(G)%32))+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(F<<(uint(G)%32))+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	m.StepsLeft = c - 1
	Fn11038(m, l0, 749, b, 1)
	a = m.M
	c = m.StepsLeft
	h = 0
	goto b
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, v, p, U, k, V, w, W, X, Y, x, Z, aa, y, z int32
	var e, A, ab, B, ac, ad, ae, af, ag, ah, c, q, ai, C, aj, D int32
	var E, ak, al, F, G, am, an, g, f, ao, ap, h, i, aq, ar, r int32
	var as, j int32
	var H, I, J, K, L, at, au, N, s, O, l int64
	var av, t, P, Q, n, R, aw, o, u, S float64
	T = m.G0
	d = T - 32
	m.G0 = d
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	I = H & -4294967296
	if I != -498216206336 {
		goto h
	}
	e = base.I32_wrap_i64(H)
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ab&48 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ac != 25437567 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+672))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ae == ag {
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if ah != 0 {
		g = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto a
	}
	q = c & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai != 0 {
		g = c
		goto a
	}
	C = q - -64
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(c)>>6)&16380-256)))))
	D = int32(uint32(c) >> 3)
	if int32(uint32(aj)>>(uint(D)%32))&1 != 0 {
		g = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if ak != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if al == 1 {
		g = c
		goto a
	}
	F = 1
	G = D&131071 + F
	am = 0
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(G)>>3)&32764-256)))))
	if int32(uint32(an)>>(uint(G)%32))&F == am {
		g = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
a:
	f = g
c:
	if f != 0 {
		goto n
	}
o:
	if f == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if h == 25536320 {
		i = 1
		goto b
	}
	if h == 25540488 {
		i = 3
		goto b
	}
	if h == 25540560 {
		i = 2
		goto b
	}
	if h == 25540536 {
		i = 4
		goto b
	}
	if h == 25540512 {
		i = 5
		goto b
	}
	if h == 25542440 {
		i = 6
		goto b
	}
	if h != 25536296 {
		goto e
	}
	i = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = i
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	ar = Fn7464(m, l0, l2, aq, l4)
	a = m.M
	b = m.StepsLeft
	j = ar
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = r
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(l) <= 18446743536838639615 {
		goto q
	}
	m.StepsLeft = b - 1
	as = Fn1672(m, l0, l3, d+16)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		j = r
		goto d
	}
	aw = *(*float64)(unsafe.Add(a, uint32(d)+16))
	o = aw
r:
	if base.F64_le(base.F64_abs(o), float64(8.64e+15)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8430293
	m.StepsLeft = b - 1
	Fn11038(m, l0, 530, d, 1)
	a = m.M
	b = m.StepsLeft
	j = r
	goto d
h:
	if I != -523986010112 {
		goto e
	}
	v = 16
	p = d + v
	U = m.G0
	k = U - v
	m.G0 = k
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	w = Fn918(m, V, 1, k+8)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	J = *(*int64)(unsafe.Add(a, uint32(k)+8))
	K = 1000000000
	L = base.I64_div_u_s(J, K)
	*(*int64)(unsafe.Add(a, uint32(p))) = L
	at = J - L*K
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(at)
u:
	m.G0 = k + 16
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = base.I32_div_s(X, int32(1000))
	au = *(*int64)(unsafe.Add(a, uint32(d)+16))
	N = base.I64_extend_i32_s(Y) + au*1000000
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+67)))
	if Z != 1 {
		goto g
	}
	aa = 0
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if y == aa {
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x)+64)))
	if uint32(z) <= 255 {
		goto p
	}
	m.StepsLeft = b - 1
	av = m.T0[y].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(N), z, l0)
	a = m.M
	b = m.StepsLeft
	t = base.F64_div(av, float64(1000))
	if base.F64_le(base.F64_abs(t), float64(8.64e+15)) == 0 {
		n = math.Float64frombits(uint64(0xffffffffffffffff))
		goto f
	}
	P = float64(0)
	if base.F64_eq(t, P) != 0 {
		n = P
		goto f
	}
	n = base.F64_add(base.F64_trunc(t), float64(0))
f:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(l4))) = n
	j = 1
	goto d
t:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W+40))) = w
	goto u
g:
	s = base.I64_div_s(N, int64(1000))
	O = s >> 63
	if 8640000000000000 < uint64(s^O-O) {
		goto v
	}
	Q = base.F64_convert_i64_s(s)
w:
	n = Q
	goto f
v:
	Q = math.Float64frombits(uint64(0xffffffffffffffff))
	goto w
j:
	f = e
	goto c
k:
	f = e
	goto c
l:
	f = e
	goto c
m:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	f = c
	goto c
n:
	if f != e {
		e = f
		goto i
	}
	goto o
q:
	if uint64(l) < 18446743528248705024 {
		goto x
	}
	R = base.F64_convert_i32_s(base.I32_wrap_i64(l))
y:
	o = R
	goto r
x:
	R = base.F64_reinterpret_i64(l)
	goto y
s:
	u = float64(0)
	if base.F64_eq(o, u) != 0 {
		goto z
	}
	S = base.F64_add(base.F64_trunc(o), u)
A:
	*(*float64)(unsafe.Add(a, uint32(l4))) = S
	j = 1
	goto d
z:
	S = u
	goto A
}
func Fn7544(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, b, S, z, T, aB, A, aC, U, V, W, aD, X, Y, t, B int32
	var aE, Z, aF, aa, u, o, ab, ac, p, v, aG, C, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, d, ad, i, ae, aR, aS, af, D, E, F int32
	var ag, aT, aU, aV, aW, aX, g, ah, j, ai, q, w, aY, G, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, e, aj, k, ak, a9, ba, al, H int32
	var I, J, am, bb, bc, bd, be, bf, bg, bh, l, an, r, x, bi, K int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f, ao, n, ap, bt, bu int32
	var aq, L, N, O, ar, bv, bw, bx, by, bz, s, bA, bB, bC, bD, bE int32
	var bF, as int32
	var at, au, av, y, aw, h, bG, ax, P, ay, Q, bH, az, R int64
	aA = m.G0
	b = aA - 128
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(S+16)))
	au = at & -4294967296
	if au != -489626271744 {
		goto m
	}
	as = 1
n:
	m.G0 = b + 128
	m.StepsLeft = c
	return as
m:
	av = *(*int64)(unsafe.Add(a, uint32(S+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	z = 0
	if au != -523986010112 {
		goto o
	}
	T = z
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25524844
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = y
	A = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	U = b + 68
	V = 0
	W = base.I32_wrap_i64(int64(uint64(av&256)>>8)) & base.B2i32(av&-4294967296 != -523986010112)
	if W == V {
		t = V
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(aD+24)))
	if aw&-4294967296 == -523986010112 {
		t = 1
		goto h
	}
	X = base.I32_wrap_i64(aw)
	if X == 0 {
		t = 1
		goto h
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	t = Y
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 12
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25524864
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	bG = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bG
	aE = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aE)
	Z = b + 20
	m.StepsLeft = c - 1
	aF = Fn7593(m, l0, 2, b+116, b+76, t, B, Z)
	a = m.M
	c = m.StepsLeft
	if aF == B {
		s = z
		goto g
	}
	m.StepsLeft = c - 1
	aa = Fn7588(m, Z, l0)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		s = z
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(aa) | -489626271744
	o = 0
	ab = b + 120
	ac = u + 16
	ax = *(*int64)(unsafe.Add(a, uint32(ac)))
	if uint64(ax) < 18446743571198377984 {
		goto d
	}
	p = base.I32_wrap_i64(ax)
	v = p & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if aG != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+32))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if aH == 0 {
		goto d
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aJ == 1 {
		goto q
	}
r:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, aO, p, aQ)
	a = m.M
	c = m.StepsLeft
d:
	P = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = P
	if uint64(P) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if d == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ad != u {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(o) < uint32(i) {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+196))
	af = aS + i
	if uint32(af) < uint32(o) {
		goto i
	}
	D = 1
	E = af
t:
	if uint32(o) < uint32(i) {
		goto u
	}
	F = i
v:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = F
	if uint32(D) < uint32(E) {
		goto w
	}
	ag = D
x:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ag - F
y:
	if W == 0 {
		s = 1
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ah != 0 {
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(bh)+316)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH | -489626271744
	l = 1
	an = g + 24
	az = *(*int64)(unsafe.Add(a, uint32(an)))
	if uint64(az) < 18446743571198377984 {
		goto e
	}
	r = base.I32_wrap_i64(az)
	x = r & -1048576
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if bi != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bj == 0 {
		goto e
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(bk)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bl == 1 {
		goto A
	}
B:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, bq, r, bs)
	a = m.M
	c = m.StepsLeft
e:
	R = *(*int64)(unsafe.Add(a, uint32(b+120)))
	*(*int64)(unsafe.Add(a, uint32(an))) = R
	if uint64(R) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)&-1048576)))
	if f == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if ao != g {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(l) < uint32(n) {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aq = bu + n
	if uint32(aq) < uint32(l) {
		goto j
	}
	L = 2
	N = aq
D:
	if uint32(l) < uint32(n) {
		goto E
	}
	O = n
F:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = O
	if uint32(L) < uint32(N) {
		goto G
	}
	ar = L
H:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ar - O
I:
	s = l
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	as = s
	goto n
o:
	T = base.I32_wrap_i64(at)
	goto p
q:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if aL != aN {
		goto d
	}
	goto r
J:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto y
i:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aT != 1 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if aU != 0 {
		goto a
	}
	if ad != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = u
	aW = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aW) < uint32(aX) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
s:
	ae = 1
	if uint32(ae) < uint32(i) {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+196))
	D = ae
	E = aR + i
	goto t
u:
	F = o
	goto v
w:
	ag = E
	goto x
K:
	m.StepsLeft = c - 1
	aV = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		goto J
	}
	goto L
z:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(ah) | -489626271744
	j = 1
	ai = g + 24
	ay = *(*int64)(unsafe.Add(a, uint32(ai)))
	if uint64(ay) < 18446743571198377984 {
		goto f
	}
	q = base.I32_wrap_i64(ay)
	w = q & -1048576
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if aY != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(w)+32))
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aZ == 0 {
		goto f
	}
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(a0)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if a1 == 1 {
		goto M
	}
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, a6, q, a8)
	a = m.M
	c = m.StepsLeft
f:
	Q = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = Q
	if uint64(Q) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)&-1048576)))
	if e == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aj != g {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(j) < uint32(k) {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+196))
	al = ba + k
	if uint32(al) < uint32(j) {
		goto k
	}
	H = 2
	I = al
P:
	if uint32(j) < uint32(k) {
		goto Q
	}
	J = k
R:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = J
	if uint32(H) < uint32(I) {
		goto S
	}
	am = H
T:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = am - J
U:
	s = j
	goto g
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+68))
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+172)))
	if a3 != a5 {
		goto f
	}
	goto N
V:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto U
k:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bb != 1 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bc != 0 {
		goto c
	}
	if aj != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	be = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(be) < uint32(bf) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto c
O:
	ak = 2
	if uint32(ak) < uint32(k) {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	H = ak
	I = a9 + k
	goto P
Q:
	J = j
	goto R
S:
	am = I
	goto T
W:
	m.StepsLeft = c - 1
	bd = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto V
	}
	goto X
A:
	bm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+172)))
	if bn != bp {
		goto e
	}
	goto B
Y:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto I
j:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bv != 1 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bw != 0 {
		goto b
	}
	if ao != 0 {
		goto Z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = g
	by = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(by) < uint32(bz) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto b
C:
	ap = 2
	if uint32(ap) < uint32(n) {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+196))
	L = ap
	N = bt + n
	goto D
E:
	O = l
	goto F
G:
	ar = N
	goto H
Z:
	m.StepsLeft = c - 1
	bx = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if bx == 0 {
		goto Y
	}
	goto l
	goto l
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2 int64
	var c3, c4, c5, bb, c6, l, n, ah, bc, ai, c7, o, aj, p, ak, c8 int32
	var q, bd, c9, be, da, al, r, bf, s, t, bg, bh, am, db, u, bi int32
	var dc, bj, dd, an, ao, de, v, w, bk, bl, bm, df, bn, ap, aq, e int32
	var dg, bo, ar, dh, bp, bq, f, br, bs, as, g, bt, bu, at, bv, bw int32
	var bx, by, bz, di, bA, bB, dj, bC, dk, au, av, dl, dm, dn, bD, do int32
	var x, y, aw, bE, ax, dp, z, ay, A, az, dq, B, bF, dr, bG, ds int32
	var aA, C, bH, D, E, bI, bJ, aB, dt, F, bK, du, bL, dv, aC, aD int32
	var dw, G, H, bM, bN, bO, dx, bP, aE, aF, h, dy, bQ, aG, dz, bR int32
	var bS, bT, bU, aH, i, bV, bW, aI, bX, bY, bZ, b0, b1, dA, b2, b3 int32
	var dB, b4, dC, aJ, aK, dD, dE, dF, b5, dG, I, J, aL, b6, aM, dH int32
	var K, aN, L, aO, dI, N, b7, dJ, b8, dK, aP, O, b9, P, Q, ca int32
	var cb, aQ, dL, R, cc, dM, cd, dN, aR, aS, dO, S, T, ce, cf, cg int32
	var dP, ch, aT, aU, j, dQ, ci, aV, cj, dR, ck, dS, d, U, aW, cl int32
	var cm, aX, cn, co, cp, cq, cr, dT, cs, ct, dU, cu, dV, aY, aZ, dW int32
	var dX, dY, cv, dZ, V, W, a0, cw, a1, d0, X, a2, Y, a3, d1, Z int32
	var cx, d2, cy, d3, a4, aa, cz, ab, ac, cA, cB, a5, d4, ad, cC, d5 int32
	var cD, d6, a6, a7, d7, ae, af, cE, cF, cG, d8, cH, a8, a9, k, d9 int32
	var cI, cJ, ba, ea, cK, c, cL, eb, ag, ec int32
	cM = int64(*(*int16)(unsafe.Add(a, uint32(l1))))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[4])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+1592))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bb == c6 {
		goto z
	}
	bo = bb
A:
	ar = bo + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ar
	if ar != 0 {
		goto B
	}
i:
	cL = 0
	eb = m.G0
	ag = eb - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	m.StepsLeft = b - 1
	ec = Fn10873(m, 8584077, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ec
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == l2+24 {
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto D
	}
	if uint32(n) <= 67108863 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai&1 != 0 {
		goto F
	}
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+74)) = uint8(c7)
	e = 0
e:
	if e == 0 {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bo = dg
	goto A
j:
	aj = o << 4
	m.StepsLeft = b - 1
	p = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	if l2+24 == l {
		goto H
	}
	if p == 0 {
		goto I
	}
	an = l
	ao = p
J:
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if de == 0 {
		goto K
	}
	v = ao
	w = an
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = cQ
	bk = 16
	bl = w + bk
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(bl) < uint32(bm+df<<4) {
		v = v + bk
		w = bl
		goto L
	}
	bn = bm
M:
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	ap = ao
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ap
	aq = 1
r:
	e = aq
	goto e
C:
	o = 16
	goto j
D:
	o = 1
	goto j
E:
	ah = 1
	bc = n << 5
	o = n<<(uint(ah)%32) | base.B2i32(15 < uint32(ah<<(uint(0-base.I32_clz(bc-ah))%32)-bc))
	goto j
F:
	m.StepsLeft = b - 1
	Fn6732(m, ai&-2)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto e
H:
	if p == 0 {
		goto N
	}
	al = l
	r = p
O:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf == 0 {
		ap = r
		goto q
	}
	s = r
	t = al
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cO
	bg = 16
	bh = t + bg
	if uint32(bh) < uint32(al+bf<<4) {
		s = s + bg
		t = bh
		goto P
	}
	ap = r
	goto q
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak&1 == 0 {
		goto Q
	}
	q = 0
	bd = ak & -2
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	m.StepsLeft = b - 1
	be = Fn5610(m, c9, q, aj, q, bd)
	a = m.M
	b = m.StepsLeft
	if be == q {
		aq = q
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = da
	r = be
	goto O
Q:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+73)) = uint8(c8)
	e = 0
	goto e
I:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am&1 == 0 {
		goto R
	}
	u = 0
	bi = am & -2
	dc = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	m.StepsLeft = b - 1
	bj = Fn5610(m, dc, u, aj, u, bi)
	a = m.M
	b = m.StepsLeft
	if bj == u {
		aq = u
		goto r
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = dd
	ao = bj
	goto J
R:
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+73)) = uint8(db)
	e = 0
	goto e
K:
	bn = an
	goto M
G:
	m.StepsLeft = b
	return 0
S:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8582984
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8602326
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bp = dh + ar<<4
	*(*int32)(unsafe.Add(a, uint32(bp-8))) = c5
	*(*int64)(unsafe.Add(a, uint32(bp-16))) = cM&4294967295 | -541165879296
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 9 <= uint32(bq) {
		goto T
	}
	f = 0
	br = 2
	bs = bq << (uint(br) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[57])))
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[58])))
	if uint32(g) <= uint32(br) {
		goto U
	}
	if uint32(g) < 1073741823 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = di + bA
	bB = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bB)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dj - bA
	av = bB
V:
	if av == 0 {
		c = f
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[4])))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+1596))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	do = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bD == do {
		goto W
	}
	bQ = bD
X:
	aG = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aG
	if aG == 0 {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = dz + aG<<4
	*(*int32)(unsafe.Add(a, uint32(bR-8))) = dn
	*(*int64)(unsafe.Add(a, uint32(bR-16))) = base.I64_extend_i32_u(av) | -489626271744
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 3 <= uint32(bS) {
		goto S
	}
	bT = 2
	bU = bS << (uint(bT) % 32)
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[59])))
	i = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	if uint32(i) <= uint32(bT) {
		goto Y
	}
	if uint32(i) < 1073741823 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dA + b2
	b3 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, b3)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dB - b2
	aK = b3
Z:
	if aK == 0 {
		c = f
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[4])))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+1600))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if b5 == dG {
		goto aa
	}
	ci = b5
ab:
	aV = ci + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aV
	if aV == 0 {
		goto i
	}
	cj = 4
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ck = dR + aV<<(uint(cj)%32)
	*(*int32)(unsafe.Add(a, uint32(ck-8))) = dF
	*(*int64)(unsafe.Add(a, uint32(ck-16))) = base.I64_extend_i32_u(aK) | -489626271744
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch dS {
	case 0:
		d = cj
		U = 8468080
		goto s
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583720
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return c
k:
	av = au
	goto V
a:
	m.StepsLeft = b - 1
	dk = Fn5977(m, l0, as, g, f)
	a = m.M
	b = m.StepsLeft
	au = dk
	goto k
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[61])))
	if bC != 0 {
		au = bC
		goto k
	}
	goto a
U:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g == 0 {
		goto ad
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[62])))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if g == 1 {
		goto ae
	}
	if base.I32_extend8_s(at) < 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[63]))))
	if bv == 255 {
		goto a
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	if bw < 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[63]))))
	if bx == 255 {
		goto a
	}
	by = bu + bv<<8 + bx<<2
af:
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz == 0 {
		goto a
	}
	au = bz
	goto k
ae:
	by = bu + at<<2 + 16384
	goto af
W:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x == l2+24 {
		goto ag
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto ah
	}
	if uint32(y) <= 67108863 {
		goto ai
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax&1 != 0 {
		goto aj
	}
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+74)) = uint8(dp)
	h = 0
f:
	if h == 0 {
		c = f
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bQ = dy
	goto X
l:
	ay = z << 4
	m.StepsLeft = b - 1
	A = Fn1061(m, ay)
	a = m.M
	b = m.StepsLeft
	if l2+24 == x {
		goto ak
	}
	if A == 0 {
		goto al
	}
	aC = x
	aD = A
am:
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dw == 0 {
		goto an
	}
	G = aD
	H = aC
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = cU
	bM = 16
	bN = H + bM
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(bN) < uint32(bO+dx<<4) {
		G = G + bM
		H = bN
		goto ao
	}
	bP = bO
ap:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	aE = aD
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aE
	aF = 1
u:
	h = aF
	goto f
ag:
	z = 16
	goto l
ah:
	z = 1
	goto l
ai:
	aw = 1
	bE = y << 5
	z = y<<(uint(aw)%32) | base.B2i32(15 < uint32(aw<<(uint(0-base.I32_clz(bE-aw))%32)-bE))
	goto l
aj:
	m.StepsLeft = b - 1
	Fn6732(m, ax&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto f
ak:
	if A == 0 {
		goto aq
	}
	aA = x
	C = A
ar:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		aE = C
		goto t
	}
	D = C
	E = aA
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D))) = cS
	bI = 16
	bJ = E + bI
	if uint32(bJ) < uint32(aA+bH<<4) {
		D = D + bI
		E = bJ
		goto as
	}
	aE = C
	goto t
aq:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az&1 == 0 {
		goto at
	}
	B = 0
	bF = az & -2
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	m.StepsLeft = b - 1
	bG = Fn5610(m, dr, B, ay, B, bF)
	a = m.M
	b = m.StepsLeft
	if bG == B {
		aF = B
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = ds
	C = bG
	goto ar
at:
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+73)) = uint8(dq)
	h = 0
	goto f
al:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB&1 == 0 {
		goto au
	}
	F = 0
	bK = aB & -2
	du = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	m.StepsLeft = b - 1
	bL = Fn5610(m, du, F, ay, F, bK)
	a = m.M
	b = m.StepsLeft
	if bL == F {
		aF = F
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = dv
	aD = bL
	goto am
au:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+73)) = uint8(dt)
	h = 0
	goto f
an:
	bP = aC
	goto ap
m:
	aK = aJ
	goto Z
c:
	m.StepsLeft = b - 1
	dC = Fn5977(m, l0, aH, i, 0)
	a = m.M
	b = m.StepsLeft
	aJ = dC
	goto m
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[61])))
	if b4 != 0 {
		aJ = b4
		goto m
	}
	goto c
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[62])))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if i == 1 {
		goto aw
	}
	if base.I32_extend8_s(aI) < 0 {
		goto c
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[63]))))
	if bX == 255 {
		goto c
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aH)+1)))
	if bY < 0 {
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[63]))))
	if bZ == 255 {
		goto c
	}
	b0 = bW + bX<<8 + bZ<<2
ax:
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b1 == 0 {
		goto c
	}
	aJ = b1
	goto m
aw:
	b0 = bW + aI<<2 + 16384
	goto ax
aa:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I == l2+24 {
		goto ay
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto az
	}
	if uint32(J) <= 67108863 {
		goto aA
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aM&1 != 0 {
		goto aB
	}
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+74)) = uint8(dH)
	j = 0
g:
	if j == 0 {
		c = f
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ci = dQ
	goto ab
n:
	aN = K << 4
	m.StepsLeft = b - 1
	L = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	if l2+24 == I {
		goto aC
	}
	if L == 0 {
		goto aD
	}
	aR = I
	aS = L
aE:
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dO == 0 {
		goto aF
	}
	S = aS
	T = aR
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S))) = cY
	ce = 16
	cf = T + ce
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(cf) < uint32(cg+dP<<4) {
		S = S + ce
		T = cf
		goto aG
	}
	ch = cg
aH:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	aT = aS
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aT
	aU = 1
w:
	j = aU
	goto g
ay:
	K = 16
	goto n
az:
	K = 1
	goto n
aA:
	aL = 1
	b6 = J << 5
	K = J<<(uint(aL)%32) | base.B2i32(15 < uint32(aL<<(uint(0-base.I32_clz(b6-aL))%32)-b6))
	goto n
aB:
	m.StepsLeft = b - 1
	Fn6732(m, aM&-2)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto g
aC:
	if L == 0 {
		goto aI
	}
	aP = I
	O = L
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 0 {
		aT = O
		goto v
	}
	P = O
	Q = aP
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = cW
	ca = 16
	cb = Q + ca
	if uint32(cb) < uint32(aP+b9<<4) {
		P = P + ca
		Q = cb
		goto aK
	}
	aT = O
	goto v
aI:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO&1 == 0 {
		goto aL
	}
	N = 0
	b7 = aO & -2
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	m.StepsLeft = b - 1
	b8 = Fn5610(m, dJ, N, aN, N, b7)
	a = m.M
	b = m.StepsLeft
	if b8 == N {
		aU = N
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = dK
	O = b8
	goto aJ
aL:
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+73)) = uint8(dI)
	j = 0
	goto g
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ&1 == 0 {
		goto aM
	}
	R = 0
	cc = aQ & -2
	dM = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	m.StepsLeft = b - 1
	cd = Fn5610(m, dM, R, aN, R, cc)
	a = m.M
	b = m.StepsLeft
	if cd == R {
		aU = R
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aR = dN
	aS = cd
	goto aE
aM:
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+73)) = uint8(dL)
	j = 0
	goto g
aF:
	ch = aR
	goto aH
s:
	aW = 0
	if uint32(d) <= 2 {
		goto aN
	}
	if uint32(d) < 1073741823 {
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dT + cs
	ct = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ct)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dU - cs
	aZ = ct
aO:
	if aZ == 0 {
		c = aW
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[4])))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+1852))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cv == dZ {
		goto aP
	}
	cI = cv
aQ:
	cJ = 1
	ba = cI + cJ
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ba
	if ba == 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cK = ea + ba<<4
	*(*int32)(unsafe.Add(a, uint32(cK-8))) = dY
	*(*int64)(unsafe.Add(a, uint32(cK-16))) = base.I64_extend_i32_u(aZ) | -489626271744
	c = cJ
	goto b
ac:
	d = 14
	U = 8461867
	goto s
o:
	aZ = aY
	goto aO
d:
	m.StepsLeft = b - 1
	dV = Fn5977(m, l0, U, d, aW)
	a = m.M
	b = m.StepsLeft
	aY = dV
	goto o
aR:
	cu = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[61])))
	if cu != 0 {
		aY = cu
		goto o
	}
	goto d
aN:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto aR
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[62])))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if d == 1 {
		goto aS
	}
	if base.I32_extend8_s(aX) < 0 {
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[63]))))
	if cn == 255 {
		goto d
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(U)+1)))
	if co < 0 {
		goto d
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[63]))))
	if cp == 255 {
		goto d
	}
	cq = cm + cn<<8 + cp<<2
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr == 0 {
		goto d
	}
	aY = cr
	goto o
aS:
	cq = cm + aX<<2 + 16384
	goto aT
aP:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V == l2+24 {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto aV
	}
	if uint32(W) <= 67108863 {
		goto aW
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a1&1 != 0 {
		goto aX
	}
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+74)) = uint8(d0)
	k = 0
h:
	if k == 0 {
		c = aW
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cI = d9
	goto aQ
p:
	a2 = X << 4
	m.StepsLeft = b - 1
	Y = Fn1061(m, a2)
	a = m.M
	b = m.StepsLeft
	if l2+24 == V {
		goto aY
	}
	if Y == 0 {
		goto aZ
	}
	a6 = V
	a7 = Y
a0:
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 0 {
		goto a1
	}
	ae = a7
	af = a6
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = c2
	cE = 16
	cF = af + cE
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(cF) < uint32(cG+d8<<4) {
		ae = ae + cE
		af = cF
		goto a2
	}
	cH = cG
a3:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	a8 = a7
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8
	a9 = 1
y:
	k = a9
	goto h
aU:
	X = 16
	goto p
aV:
	X = 1
	goto p
aW:
	a0 = 1
	cw = W << 5
	X = W<<(uint(a0)%32) | base.B2i32(15 < uint32(a0<<(uint(0-base.I32_clz(cw-a0))%32)-cw))
	goto p
aX:
	m.StepsLeft = b - 1
	Fn6732(m, a1&-2)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto h
aY:
	if Y == 0 {
		goto a4
	}
	a4 = V
	aa = Y
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cz == 0 {
		a8 = aa
		goto x
	}
	ab = aa
	ac = a4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = c0
	cA = 16
	cB = ac + cA
	if uint32(cB) < uint32(a4+cz<<4) {
		ab = ab + cA
		ac = cB
		goto a6
	}
	a8 = aa
	goto x
a4:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a3&1 == 0 {
		goto a7
	}
	Z = 0
	cx = a3 & -2
	d2 = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	m.StepsLeft = b - 1
	cy = Fn5610(m, d2, Z, a2, Z, cx)
	a = m.M
	b = m.StepsLeft
	if cy == Z {
		a9 = Z
		goto y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a4 = d3
	aa = cy
	goto a5
a7:
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+73)) = uint8(d1)
	k = 0
	goto h
aZ:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a5&1 == 0 {
		goto a8
	}
	ad = 0
	cC = a5 & -2
	d5 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	m.StepsLeft = b - 1
	cD = Fn5610(m, d5, ad, a2, ad, cC)
	a = m.M
	b = m.StepsLeft
	if cD == ad {
		a9 = ad
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = d6
	a7 = cD
	goto a0
a8:
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5)+73)) = uint8(d4)
	k = 0
	goto h
a1:
	cH = a6
	goto a3
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, g, t, u, Q, R, v, w, x, j, S, y, z, ak, T, A int32
	var U, B, C, D, k, V, E, F, G, d, e, al, h, W, am, X int32
	var an, Y, Z, H, ao, ap, aq, l, n, ar, aa, ab, I, as, at, au int32
	var f, av, i, J, ac, K, ad, c, ae, L, o, p, af, aw, ag, ax int32
	var ay, az, aA, aB, aC, aD, q, N, r, aE, O, P, aF, aG, ah, aH int32
	var ai, aI, aJ, s int32
	aj = m.G0
	g = aj - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if t == 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(u == 0)|base.B2i32(u != Q) != 0 {
		y = u
		z = Q
		goto g
	}
	R = 1
	v = t + R
	w = l2 + R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if j == 0 {
		y = j
		z = x
		goto g
	}
	S = 1
	if j == x {
		v = v + S
		w = w + S
		goto k
	}
	y = j
	z = x
g:
	if y-z != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	s = ak
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return s
f:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if base.B2i32(A == T)|base.B2i32(A != U) != 0 {
		E = A
		F = U
		goto h
	}
	B = l2 + 1
	C = 8522473
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if k == 0 {
		E = k
		F = D
		goto h
	}
	V = 1
	if k == D {
		B = B + V
		C = C + V
		goto l
	}
	E = k
	F = D
h:
	if E-F != 0 {
		goto m
	}
	G = 8637602
n:
	d = g + 12
	e = 0
	al = m.G0
	h = al - 48
	m.G0 = h
	if G == e {
		goto o
	}
	l = 0
	m.StepsLeft = b - 1
	n = Fn8485(m, h+12, G, l, l, l)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if l < ar {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	aa = Fn1061(m, 4580)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto p
	}
	ab = 0
	m.StepsLeft = b - 1
	I = Fn9275(m, aa, n, d, ab)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= ab {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25543456
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if av != 2 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if i == 0 {
		c = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = 0
	if base.B2i32(J == ac)|base.B2i32(J == 25542640) == ac {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = 0
	if base.B2i32(K == ad)|base.B2i32(K == 25542640) == ad {
		goto t
	}
u:
	if i == 25542640 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	c = f
a:
	m.G0 = h + 48
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ae <= 0 {
		goto v
	}
	if ae == 7 {
		goto w
	}
	ai = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 532, ai, 1)
	a = m.M
	b = m.StepsLeft
	s = ai
	goto b
m:
	G = l2
	goto n
o:
	W = *(*int32)(unsafe.Add(a, _consts[65]))
	if W == 0 {
		goto x
	}
	X = W
y:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < an {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, 4580)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto z
	}
	Z = 0
	m.StepsLeft = b - 1
	H = Fn9275(m, Y, X, d, Z)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= Z {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	c = e
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	am = Fn8475(m, h+12)
	a = m.M
	b = m.StepsLeft
	X = am
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	c = e
	goto a
A:
	c = H
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	f = e
	goto c
q:
	f = I
	goto c
r:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto u
i:
	s = 0
	goto b
B:
	if c != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto i
v:
	m.StepsLeft = b - 1
	L = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	m.StepsLeft = b - 1
	o = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	p = o + 1
	m.StepsLeft = b - 1
	af = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto E
	}
	r = af
F:
	if o != 0 {
		goto G
	}
H:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(r+o))) = uint8(aE)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = L
	if O != 0 {
		goto I
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = r
	if ah != 0 {
		goto K
	}
L:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	s = aH
	goto b
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ag = 0
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax+172)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+968))
	if aA != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, aw+832)
	a = m.M
	b = m.StepsLeft
	switch ag {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if N == 0 {
		goto B
	}
	r = N
	goto F
j:
	goto P
d:
	N = 0
	goto j
e:
	if q != 0 {
		N = q
		goto j
	}
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto d
M:
	m.StepsLeft = b - 1
	aD = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	q = aD
	goto e
O:
	m.StepsLeft = b - 1
	aC = Fn1064(m, ag, p)
	a = m.M
	b = m.StepsLeft
	q = aC
	goto e
N:
	m.StepsLeft = b - 1
	aB = Fn1063(m, p, 1)
	a = m.M
	b = m.StepsLeft
	q = aB
	goto e
G:
	base.MemoryCopy(m, r, l2, o)
	goto H
I:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto J
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	goto R
K:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto L
w:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto i
C:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn8251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, h, e, f, b, g, s, L, l, N, n, d, t, u, v, w int32
	var x, y, i, O, j, o, P, c, p, k, z, A, B, C, D, E int32
	var q, F, G, Q, r, H, I, J int32
	_ = O
	K = m.G0
	h = K - 16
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	n = 769
	d = e + 3
	if uint32(b) < uint32(d) {
		j = n
		goto b
	}
	if uint32(b) <= uint32(f) {
		goto a
	}
	t = g + f<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if 9 < uint32((u-48)&65535) {
		j = n
		goto b
	}
	v = b - f
	if uint32(v) <= uint32(b) {
		goto j
	}
	w = 0
k:
	if w == 1 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	if 9 < uint32((x-48)&65535) {
		j = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	y = 15
	i = u&y*10 + x&y
	O = base.B2i32(uint32(i) < 24)
	if uint32(i) < 24 {
		goto l
	}
	j = 775
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	return
g:
	if uint32(b) <= uint32(e) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = g + e<<1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	switch L - 43 {
	case 0:
		l = h + 14
		goto e
	default:
	case 2:
		goto m
	}
	l = h + 16
e:
	if l-(h+14) != 2 {
		goto i
	}
	goto h
m:
	l = h + 15
	goto e
l:
	o = e + 4
	if uint32(b) < uint32(o) {
		c = d
		p = 0
		goto f
	}
	if uint32(b) <= uint32(d) {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if P != 58 {
		c = d
		p = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	c = o
	p = 1
f:
	k = c + 2
	if uint32(b) < uint32(k) {
		goto c
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	z = g + c<<1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if 9 < uint32((A-48)&65535) {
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	if 9 < uint32((D-48)&65535) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	E = 15
	q = A&E*10 + D&E
	if uint32(q) < 60 {
		goto p
	}
	G = 776
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	return
j:
	w = v
	goto k
d:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	if uint32(i) < 24 {
		goto r
	}
	I = H
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	if N == 43 {
		goto t
	}
	J = -1
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	return
p:
	if uint32(b) < uint32(c+3) {
		r = q
		goto d
	}
	if uint32(b) <= uint32(k) {
		goto a
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g+k<<1))))
	if Q != 58 {
		r = q
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 3448858738688
	return
c:
	F = 0
	if p == F {
		r = F
		goto d
	}
	G = 770
	goto q
n:
	C = B
	goto o
r:
	I = i
	goto s
t:
	J = 1
	goto u
}
func Fn8316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, h, c, p, b, G, i, H, q, r, j, I, s, J, t, K int32
	var u, k, f, v, l, n, w, d, L, x, y, e, N, z, O, A int32
	var P, B, Q, C, R, D, g, E, o int32
	F = m.G0
	h = F - 16
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = c + 4
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(p) {
		goto c
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = G + c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = H - 48
	if 9 < uint32(q&255) {
		goto c
	}
	r = b - c
	if uint32(r) <= uint32(b) {
		goto f
	}
	j = 0
g:
	if j == 1 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	s = I - 48
	if 9 < uint32(s&255) {
		goto c
	}
	if j == 2 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	t = (J - 48) & 255
	if 9 < uint32(t) {
		goto c
	}
	if j == 3 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	u = (K - 48) & 255
	if 9 < uint32(u) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	k = 10
	*(*int32)(unsafe.Add(a, uint32(l0))) = ((s+q*k)&255*k+t)*k + u
	return
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c + 1
	if uint32(b) < uint32(f) {
		goto d
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	switch l - 43 {
	case 0:
		n = h + 14
		goto e
	default:
	case 2:
		goto h
	}
	n = h + 16
e:
	if n-(h+14) == 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	w = c + 7
	if uint32(b) < uint32(w) {
		goto b
	}
	if uint32(b) <= uint32(f) {
		goto a
	}
	d = f + v
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	x = L - 48
	if 9 < uint32(x&255) {
		goto b
	}
	y = b - f
	if uint32(y) <= uint32(b) {
		goto i
	}
	e = 0
j:
	if e == 1 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	z = N - 48
	if 9 < uint32(z&255) {
		goto b
	}
	if e == 2 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	A = (O - 48) & 255
	if 9 < uint32(A) {
		goto b
	}
	if e == 3 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	B = (P - 48) & 255
	if 9 < uint32(B) {
		goto b
	}
	if e == 4 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	C = (Q - 48) & 255
	if 9 < uint32(C) {
		goto b
	}
	if e == 5 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	D = (R - 48) & 255
	if 9 < uint32(D) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	g = 10
	E = ((((z+x*g)&255*g+A)*g+B)*g+C)*g + D
	if l != 43 {
		goto k
	}
	o = E
l:
	if o|base.B2i32(l == 43) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	return
f:
	j = r
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3289944948736
	return
h:
	n = h + 15
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3285649981440
	return
i:
	e = y
	goto j
k:
	o = 0 - E
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3281355014144
	return
}
func Fn8560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c <= 0 {
		m.StepsLeft = b - 1
		Fn8924(m, 25625176, 4773, l0)
		a = m.M
		b = m.StepsLeft
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[e].(func(*base.Module, int32, int32))(m, d, 9)
		a = m.M
		b = m.StepsLeft
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[g].(func(*base.Module, int32, int32))(m, f, 10)
		a = m.M
		b = m.StepsLeft
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[i].(func(*base.Module, int32, int32))(m, h, 14)
		a = m.M
		b = m.StepsLeft
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32, int32))(m, j, 28)
		a = m.M
		b = m.StepsLeft
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[n].(func(*base.Module, int32, int32))(m, l, 32)
		a = m.M
		b = m.StepsLeft
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32, int32))(m, o, 133)
		a = m.M
		b = m.StepsLeft
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32, int32))(m, q, 134)
		a = m.M
		b = m.StepsLeft
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[t].(func(*base.Module, int32, int32))(m, s, 127)
		a = m.M
		b = m.StepsLeft
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[v].(func(*base.Module, int32, int32))(m, u, 8202)
		a = m.M
		b = m.StepsLeft
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[x].(func(*base.Module, int32, int32))(m, w, 8208)
		a = m.M
		b = m.StepsLeft
		y = *(*int32)(unsafe.Add(a, uint32(l0)))
		z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[z].(func(*base.Module, int32, int32))(m, y, 8298)
		a = m.M
		b = m.StepsLeft
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[B].(func(*base.Module, int32, int32))(m, A, 8304)
		a = m.M
		b = m.StepsLeft
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[D].(func(*base.Module, int32, int32))(m, C, 65279)
		a = m.M
		b = m.StepsLeft
		E = *(*int32)(unsafe.Add(a, uint32(l0)))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[F].(func(*base.Module, int32, int32))(m, E, 65280)
		a = m.M
		b = m.StepsLeft
		G = *(*int32)(unsafe.Add(a, uint32(l0)))
		H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[H].(func(*base.Module, int32, int32))(m, G, 160)
		a = m.M
		b = m.StepsLeft
		I = *(*int32)(unsafe.Add(a, uint32(l0)))
		J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[J].(func(*base.Module, int32, int32))(m, I, 161)
		a = m.M
		b = m.StepsLeft
		K = *(*int32)(unsafe.Add(a, uint32(l0)))
		L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[L].(func(*base.Module, int32, int32))(m, K, 8199)
		a = m.M
		b = m.StepsLeft
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[O].(func(*base.Module, int32, int32))(m, N, 8200)
		a = m.M
		b = m.StepsLeft
		P = *(*int32)(unsafe.Add(a, uint32(l0)))
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[Q].(func(*base.Module, int32, int32))(m, P, 8239)
		a = m.M
		b = m.StepsLeft
		R = *(*int32)(unsafe.Add(a, uint32(l0)))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[S].(func(*base.Module, int32, int32))(m, R, 8240)
		a = m.M
		b = m.StepsLeft
		T = *(*int32)(unsafe.Add(a, uint32(l0)))
		U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[U].(func(*base.Module, int32, int32))(m, T, 97)
		a = m.M
		b = m.StepsLeft
		V = *(*int32)(unsafe.Add(a, uint32(l0)))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[W].(func(*base.Module, int32, int32))(m, V, 123)
		a = m.M
		b = m.StepsLeft
		X = *(*int32)(unsafe.Add(a, uint32(l0)))
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[Y].(func(*base.Module, int32, int32))(m, X, 65)
		a = m.M
		b = m.StepsLeft
		Z = *(*int32)(unsafe.Add(a, uint32(l0)))
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[aa].(func(*base.Module, int32, int32))(m, Z, 91)
		a = m.M
		b = m.StepsLeft
		ab = *(*int32)(unsafe.Add(a, uint32(l0)))
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[ac].(func(*base.Module, int32, int32))(m, ab, 65345)
		a = m.M
		b = m.StepsLeft
		ad = *(*int32)(unsafe.Add(a, uint32(l0)))
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[ae].(func(*base.Module, int32, int32))(m, ad, 65371)
		a = m.M
		b = m.StepsLeft
		af = *(*int32)(unsafe.Add(a, uint32(l0)))
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[ag].(func(*base.Module, int32, int32))(m, af, 65313)
		a = m.M
		b = m.StepsLeft
		ah = *(*int32)(unsafe.Add(a, uint32(l0)))
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[ai].(func(*base.Module, int32, int32))(m, ah, 65339)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(l0)))
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[ak].(func(*base.Module, int32, int32))(m, aj, 103)
		a = m.M
		b = m.StepsLeft
		al = *(*int32)(unsafe.Add(a, uint32(l0)))
		am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[am].(func(*base.Module, int32, int32))(m, al, 71)
		a = m.M
		b = m.StepsLeft
		an = *(*int32)(unsafe.Add(a, uint32(l0)))
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[ao].(func(*base.Module, int32, int32))(m, an, 65351)
		a = m.M
		b = m.StepsLeft
		ap = *(*int32)(unsafe.Add(a, uint32(l0)))
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[aq].(func(*base.Module, int32, int32))(m, ap, 65319)
		a = m.M
		b = m.StepsLeft
		ar = *(*int32)(unsafe.Add(a, uint32(l0)))
		as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[as].(func(*base.Module, int32, int32))(m, ar, 8288)
		a = m.M
		b = m.StepsLeft
		at = *(*int32)(unsafe.Add(a, uint32(l0)))
		au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[au].(func(*base.Module, int32, int32))(m, at, 65520)
		a = m.M
		b = m.StepsLeft
		av = *(*int32)(unsafe.Add(a, uint32(l0)))
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[aw].(func(*base.Module, int32, int32))(m, av, 65532)
		a = m.M
		b = m.StepsLeft
		ax = *(*int32)(unsafe.Add(a, uint32(l0)))
		ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[ay].(func(*base.Module, int32, int32))(m, ax, 917504)
		a = m.M
		b = m.StepsLeft
		az = *(*int32)(unsafe.Add(a, uint32(l0)))
		aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[aA].(func(*base.Module, int32, int32))(m, az, 921600)
		a = m.M
		b = m.StepsLeft
		aB = *(*int32)(unsafe.Add(a, uint32(l0)))
		aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[aC].(func(*base.Module, int32, int32))(m, aB, 847)
		a = m.M
		b = m.StepsLeft
		aD = *(*int32)(unsafe.Add(a, uint32(l0)))
		aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		m.T0[aE].(func(*base.Module, int32, int32))(m, aD, 848)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var j, S, h, i, f, k, c, x, y, g, T, ao, ap, U, o, z int32
	var p, V, aq, ar, A, as, W, X, B, q, d, C, r, s, Y, at int32
	var au, D, av, Z, aa, t, E, F, ab, aw, ax, ay, u, ac, l, ad int32
	var G, H, n, I, e, az, aA, ae, J, K, L, af, ag, ah, N, ai int32
	var O, aj, ak, P, v, al, aB, aC, aD, am, w, an, Q, R int32
	_, _ = as, av
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	if j < l3 {
		goto g
	}
	S = j
h:
	h = j
	i = l1 - 1
	f = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(f == S)|base.B2i32(i < h) != 0 {
		goto a
	}
	k = f << 1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l2+k))))
	x = h
	y = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.I32_div_s(x+y, int32(2))
	T = l0 + g<<4
	ao = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ao <= f {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(ap+k))))
	if uint32(U) < uint32(c) {
		goto d
	}
	if uint32(c) < uint32(U) {
		goto k
	}
	if h < g {
		goto l
	}
	d = h
m:
	if g < i {
		goto n
	}
	F = i
o:
	if d == -1 {
		goto a
	}
	ab = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l0+d<<(uint(ab)%32))+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+F<<(uint(ab)%32))+4))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+k))))
	u = F - base.B2i32(uint32(c) < uint32(ay))
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = f + 1
	if l < ac {
		goto p
	}
	ad = l
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad
	if aw != l {
		goto r
	}
	G = d
s:
	if G != -1 {
		goto t
	}
u:
	if 9 < u-d {
		h = d
		i = u
		f = l
		goto i
	}
	if u < d {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = l0 + n<<4
	e = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if l3 < e {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l5)))
	if e <= az {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = e << 1
	J = 0
	if ae == J {
		O = J
		goto e
	}
	K = aA
	L = l2
	af = ae
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ag == ah {
		goto x
	}
	O = ag - ah
e:
	if O != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < aj {
		goto y
	}
	ak = e
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ak
	*(*int32)(unsafe.Add(a, uint32(l6))) = n
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
c:
	if u != n {
		n = n + 1
		goto v
	}
a:
	m.StepsLeft = b
	return
g:
	S = l3
	goto h
f:
	if Q <= R {
		x = Q
		y = R
		goto j
	}
	goto a
d:
	Q = g + 1
	R = y
	goto f
k:
	Q = x
	R = g - 1
	goto f
l:
	o = g
	z = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = base.I32_div_s(o+z, int32(2))
	V = l0 + p<<4
	aq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aq <= f {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(V)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ar+k))))
	as = base.B2i32(uint32(A) < uint32(c))
	if uint32(A) < uint32(c) {
		goto C
	}
	W = p
D:
	if uint32(A) < uint32(c) {
		goto E
	}
	X = z
F:
	B = W
	q = X
G:
	if q < B {
		o = B
		z = q
		goto A
	}
	d = q
	goto m
B:
	B = o
	q = p + 1
	goto G
C:
	W = o
	goto D
E:
	X = p + 1
	goto F
n:
	C = g
	r = i
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = base.I32_div_s(C+r, int32(2))
	Y = l0 + s<<4
	at = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if at < f {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(au+k))))
	av = base.B2i32(uint32(c) < uint32(D))
	if uint32(c) < uint32(D) {
		goto J
	}
	Z = r
K:
	if uint32(c) < uint32(D) {
		goto L
	}
	aa = s + 1
M:
	t = Z
	E = aa
N:
	if E < t {
		C = E
		r = t
		goto H
	}
	F = t
	goto o
I:
	t = r
	E = s + 1
	goto N
J:
	Z = s
	goto K
L:
	aa = C
	goto M
p:
	ad = ac
	goto q
r:
	G = -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	goto u
b:
	if e < l3 {
		goto O
	}
	P = l3
P:
	if P <= H {
		goto c
	}
	v = H << 1
	al = H
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB+v))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(v+l2))))
	if aC != aD {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	w = al + 1
	if w < am {
		goto R
	}
	an = w
S:
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	if w != P {
		v = v + 2
		al = w
		goto Q
	}
	goto c
x:
	N = 1
	ai = af - N
	if ai != 0 {
		K = K + N
		L = L + N
		af = ai
		goto w
	}
	O = J
	goto e
y:
	ak = aj
	goto z
O:
	P = e
	goto P
R:
	an = am
	goto S
}
func Fn8592(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, h, p, i, D, R, S, q, T, r, s, E, t, u, j int32
	var F, G, U, v, H, d, k, I, J, K, w, x, e, l, y, z int32
	var n, V, L, W, X, A, f, g, N, Y, B, O, C, o, Z, aa int32
	var ab, ac int32
	var ad, P, ae float32
	Q = m.G0
	c = Q - 16
	m.G0 = c
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if R < D {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(h <= 0)|base.B2i32(S <= D) != 0 {
		goto a
	}
	q = h - 1
g:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < T {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	s = r * 12
	if s == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	t = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if t != 0 {
		u = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	if 27 < h {
		goto a
	}
	q = h + 1
	goto g
c:
	j = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 0
	F = j + 12
	if uint32(F) < uint32(u+s) {
		j = F
		goto i
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	ad = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	P = base.F32_convert_i32_s(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(ad, P))
	ae = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(ae, P))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < U {
		goto b
	}
	if 0 < p {
		goto j
	}
k:
	if i == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	E = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	u = E
	goto c
l:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = v - 1
	d = i + H*12
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= k {
		goto n
	}
o:
	if 1 < v {
		v = H
		goto m
	}
	goto k
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = base.I32_rem_s(k^67108864, K)
	x = K
	e = -1
	l = w
	y = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = J + l*12
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if k == n {
		goto q
	}
	if 0 <= n {
		f = x
		g = e
		goto d
	}
	if e < 0 {
		goto r
	}
	A = e
s:
	if n == -2147483647 {
		C = A
		goto e
	}
	f = x
	g = A
d:
	if y == 0 {
		goto t
	}
	B = y
u:
	O = base.I32_rem_s(l+B, f)
	if O != w {
		x = f
		e = g
		l = O
		y = B
		goto p
	}
	if 0 <= g {
		C = g
		goto e
	}
	if n != -2147483647 {
		goto l
	}
	C = w
e:
	o = J + C*12
v:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + 1
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		o = z
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = X
	g = e
	goto d
r:
	A = l
	goto s
t:
	N = 1
	Y = base.I32_rem_s(k, f-N)
	B = Y + N
	goto u
}
func Fn8615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, d, c, n, o, ab, z, A, j, ac, ad, B, C, D, ae int32
	var p, h, E, af, F, ag, ah, ai, aj, ak, al, am, G, i, an, H int32
	var ao, I, ap, aq, k, J, K, ar, as, l, at, au, av, aw, L, q int32
	var N, ax, r, ay, s, O, P, Q, az, aA, t, aB, aC, R, u, S int32
	var aD, v, aE, w, T, U, f, aF, aG, g, aH, V, aI, W, aJ, X int32
	var Y, x, y, Z, aK int64
	_, _ = am, ao
	e = 0
	aa = m.G0
	d = aa - 240
	m.G0 = d
	c = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	n = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 45
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d + 101
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = d + 157
	if l1 != 0 {
		h = l1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	ab = *(*int32)(unsafe.Add(a, _consts[68]))
	if ab != 0 {
		h = o
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 1
	if o != 0 {
		h = o
		goto b
	}
	z = 8637602
	m.StepsLeft = b - 1
	A = Fn926(m, 8572509)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto l
	}
	j = z
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac != 0 {
		goto n
	}
	p = z
o:
	*(*int32)(unsafe.Add(a, _consts[69])) = 3712
	*(*int32)(unsafe.Add(a, _consts[67])) = p
	h = p
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if l0 != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	G = Fn1022(m, l3, 47)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto r
	}
	i = l3
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	an = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	if i != l3 {
		goto t
	}
	I = c
u:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	if l2 != 0 {
		goto v
	}
	Y = 8637602
w:
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = Y
	m.StepsLeft = b - 1
	k = Fn8610(m, c, l9)
	a = m.M
	b = m.StepsLeft
	if l6 != 0 {
		goto x
	}
	if k == 0 {
		g = e
		goto a
	}
	P = k
	Q = e
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	az = Fn8664(m, d+208, P, l9)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto z
	}
	w = Q
A:
	m.StepsLeft = b - 1
	T = Fn8610(m, c, l9)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		P = T
		Q = w
		goto y
	}
	g = w
a:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if aH == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if V == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
e:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if aI == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if W == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
f:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aJ == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = d + 240
	m.StepsLeft = b
	return g
l:
	j = A
	goto m
n:
	m.StepsLeft = b - 1
	ad = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	B = ad + 2
	if B == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		D = C
		goto h
	}
	h = 0
	goto b
h:
	m.StepsLeft = b - 1
	ae = Fn1016(m, D, j)
	a = m.M
	b = m.StepsLeft
	p = ae
	goto o
B:
	D = 25542640
	goto h
p:
	E = d + 148
	m.StepsLeft = b - 1
	af = Fn8438(m, E, 2, 0, l9)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	al = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn8440(m, E, l0, al, l9)
	a = m.M
	b = m.StepsLeft
	goto q
C:
	F = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = F + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ah = 47
	*(*uint8)(unsafe.Add(a, uint32(F+ag))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+aj))) = uint8(ak)
	goto D
r:
	i = G + 1
	goto s
t:
	H = d + 36
	m.StepsLeft = b - 1
	ao = Fn8440(m, H, l3, i-l3, l9)
	a = m.M
	b = m.StepsLeft
	I = H
	goto u
v:
	m.StepsLeft = b - 1
	aq = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	Y = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(aq)<<32
	goto w
i:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(f))) = Z
	aF = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	aK = *(*int64)(unsafe.Add(a, uint32(d)+224))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aK
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	g = f
	goto a
x:
	if k == 0 {
		g = e
		goto a
	}
	J = k
	K = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn8664(m, d+208, J, l9)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto F
	}
	s = K
G:
	m.StepsLeft = b - 1
	O = Fn8610(m, c, l9)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		J = O
		K = s
		goto E
	}
	g = s
	goto a
F:
	as = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < as {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+212))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if at != 218 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if au != 39 {
		goto d
	}
	m.StepsLeft = b - 1
	av = m.T0[l6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l7, l4, l5, l+4)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < aw {
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		U = l
		f = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = 7
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+228))
	N = 0
	if base.B2i32(q == N)|base.B2i32(q == 25542640) == N {
		goto H
	}
I:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+220)))
	if ax != 0 {
		goto J
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = -1
K:
	r = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l9)))
	if r < ay {
		g = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	s = r
	goto G
d:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto c
H:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, d+208)
	a = m.M
	b = m.StepsLeft
	goto K
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < aA {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+212))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if aB != 218 {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if aC != 39 {
		goto k
	}
	m.StepsLeft = b - 1
	R = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		U = t
		f = R
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = 7
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)+228))
	S = 0
	if base.B2i32(u == S)|base.B2i32(u == 25542640) == S {
		goto L
	}
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+220)))
	if aD != 0 {
		goto N
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = -1
O:
	v = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l9)))
	if v < aE {
		g = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	w = v
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto j
L:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, d+208)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn8690(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, u, v, R, l, c, S, w, n, x, y, T, z, U, V int32
	var o, A, W, X, Y, B, C, Z, D, i, E, F, G, aa, ab, ac int32
	var ad, ae, H, af, ag, ah, p, q, I, e, r, J, f, j, g, h int32
	var k, ai, aj, K, L, ak, al, am, s, N, O, P, an, ao, t int32
	var ap, aq int64
	Q = m.G0
	d = Q - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u|v != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c != 0 {
		goto h
	}
i:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = X
	C = Y
j:
	if C|B != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if Z&1 != 0 {
		goto b
	}
	D = 0
	if D < l1 {
		goto k
	}
	i = D
l:
	if 0 <= uint32(i) {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t == 0 {
		goto b
	}
	if t != 25542640 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	B = v
	C = u
	goto j
f:
	if l != 25542640 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto g
q:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w <= 0 {
		goto c
	}
	n = 0
	x = w
	y = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(T+n)))
	if z != 0 {
		goto t
	}
	o = x
u:
	A = y + 1
	if A < o {
		n = n + 4
		x = o
		y = A
		goto s
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto i
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = V
	goto u
k:
	i = l1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	E = 1114111
	if uint32(E) <= uint32(i) {
		goto v
	}
	F = i
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	G = d + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aa|ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ac&1 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ae = Fn8692(m, l0, ad+2)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto a
	}
	H = 1
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = 0
	q = H
	I = af
	e = ah
	r = H
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 2
	f = p
	j = q
	g = I
	h = p << (uint(J) % 32)
	k = G + q<<(uint(J)%32)
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < g {
		goto z
	}
	if g < e {
		goto A
	}
	if e != 1114112 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(am+h))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + 1
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ap
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s == 0 {
		goto a
	}
	if s != 25542640 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	goto n
v:
	F = E
	goto w
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an+r<<2)))
	p = N
	q = O
	I = P
	e = ao
	r = r + 1
	goto x
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ai+h))) = e
	N = f + 1
	O = j
	P = g
	goto d
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aj+h))) = g
	K = 4
	L = 1
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	f = f + L
	j = j + L
	g = ak
	h = h + K
	k = k + K
	goto y
B:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	N = f
	O = j + 1
	P = al
	goto d
C:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto D
o:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn8718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, e, o, J, p, K, L, q, r, N, c, h, O, s, P int32
	var t, u, Q, i, j, R, v, w, x, g, k, y, S, l, z, A int32
	var B, T, U, V, W, X, C, Y, Z, D, aa, ab, E, ac, F, d int32
	var ad, G, H, ae int32
	var n int64
	_, _ = P, S
	f = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I <= f {
		goto c
	}
	G = 0
d:
	m.StepsLeft = b
	return G
e:
	H = *(*int32)(unsafe.Add(a, uint32(o-48904)))
	if 0 < H {
		goto f
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	m.StepsLeft = b
	return ae
c:
	if uint32(l0-4096) <= 26 {
		goto h
	}
	if l0 < 0 {
		d = f
		goto a
	}
	if uint32(l0) <= 75 {
		goto i
	}
	if uint32(l0) < 4096 {
		d = f
		goto a
	}
	if uint32(l0) <= 4122 {
		goto j
	}
	if uint32(l0) <= 16383 {
		goto k
	}
	if uint32(l0) <= 16397 {
		goto l
	}
	if l0&2147483646 == 28672 {
		goto m
	}
	F = 0
n:
	d = F
a:
	m.StepsLeft = b - 1
	ad = Fn8719(m, d, l1)
	a = m.M
	b = m.StepsLeft
	G = ad
	goto d
h:
	e = l0 * 12
	o = e + 25955584
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = 1
	p = l0 * 20
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	if K != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	q = L
p:
	m.StepsLeft = b - 1
	r = Fn8719(m, q, l1)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < N {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto q
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	O = m.G0
	s = O - 16
	m.G0 = s
	m.StepsLeft = b - 1
	P = Fn8669(m, c, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + 16
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	u = 2
	Q = base.I32_div_s(t, u)
	if u <= t {
		goto r
	}
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if T&1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	V = Fn8674(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(o-48904))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	m.StepsLeft = b
	return X
o:
	q = 2
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
r:
	i = h
	j = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	v = R + j<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if w < x {
		goto v
	}
	A = i
w:
	B = j + 1
	if B != Q {
		i = A
		j = B
		goto u
	}
	goto s
v:
	g = w
	k = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn8796(m, g, l0)
	a = m.M
	b = m.StepsLeft
	if k != y {
		goto y
	}
	l = k
z:
	z = g + 1
	if x != z {
		g = z
		k = l
		goto x
	}
	A = l
	goto w
y:
	m.StepsLeft = b - 1
	S = Fn8669(m, c, g)
	a = m.M
	b = m.StepsLeft
	l = y
	goto z
t:
	m.StepsLeft = b - 1
	U = Fn8699(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[74])) = 4832
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = U
	goto b
i:
	C = l0 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
		d = Z
		goto a
	}
	d = 2
	goto a
j:
	D = l0 * 20
	aa = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	if aa == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
		d = ab
		goto a
	}
	d = 2
	goto a
k:
	d = base.B2i32(l0&12287 == 8192)
	goto a
l:
	E = l0 - 16384
	if 13 <= uint32(E) {
		d = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[77])))
	d = ac
	goto a
m:
	F = 2
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto g
}
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, W, n, X, Y, t, E, u, F, Z, G, aa, ab, ac, ad int32
	var ae, H, af, ag, ah, ai, aj, ak, c, al, p, o, v, I, am, an int32
	var e, h, J, w, ao, K, ap, aq, ar, as, x, at, i, g, L, y int32
	var N, q, au, O, z, P, r, Q, R, av, aw, s, A, S, ax, ay int32
	var f, j, T, B, az, U, aA, aB, aC, V, aD, C, aE, k, l int32
	D = l1 & -268435456
	if D == 805306368 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 1610612736 {
		goto h
	}
	V = 0
	if 268435455 < uint32(l1) {
		k = V
		l = V
		goto b
	}
	if l1 != 0 {
		goto i
	}
	C = 25856192
j:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aE
	l = C + 4
b:
	if l3 != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return l
g:
	d = 0
	W = m.G0
	n = W - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	if l4 == d {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < X {
		c = d
		goto a
	}
	if l0 == 0 {
		goto m
	}
	if l2 < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if Y <= l2 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = int32(uint32(t) >> 28)
	if 14 < uint32(E) {
		c = d
		goto a
	}
	u = int32(1) << (uint(E) % 32)
	if u&16579 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ad = Fn8839(m, d, l0, l4)
	a = m.M
	b = m.StepsLeft
	c = ad
a:
	m.G0 = n + 16
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < al {
		y = d
		goto f
	}
	if c != 0 {
		goto o
	}
	L = 1
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	y = 0
f:
	if c == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 0 {
		goto q
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 0
	if base.B2i32(z == P)|base.B2i32(z == 25542640) == P {
		goto s
	}
t:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = 0
	if base.B2i32(r == 25542640)|base.B2i32(r == Q)|base.B2i32(r == c+20) == Q {
		goto u
	}
v:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	av = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(av != 19700503) != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aw != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b
	return y
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	c = d
	goto a
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 12
	m.StepsLeft = b - 1
	af = Fn8892(m, ae+20, t, l2, n+H)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	ak = Fn8846(m, ag, af, ah, l2, ai, aj, 0, d, l4)
	a = m.M
	b = m.StepsLeft
	c = ak
	goto a
n:
	if u&52 != 0 {
		goto w
	}
	if u&768 == 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Z = Fn8894(m, F+20, t, l2)
	a = m.M
	b = m.StepsLeft
	G = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	ac = Fn8846(m, F, Z, G, l2, aa, ab, G, d, l4)
	a = m.M
	b = m.StepsLeft
	c = ac
	goto a
o:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if o&-268435456 == 1610612736 {
		goto x
	}
	if 268435455 < uint32(o) {
		i = 0
		g = d
		goto c
	}
	if o != 0 {
		goto y
	}
	x = 25856192
z:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	i = at
	g = x + 4
c:
	if l3 != 0 {
		goto A
	}
B:
	if g != 0 {
		y = g
		goto f
	}
	L = 17
	goto p
x:
	v = o & 268435455
	I = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if v < I {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+28))
	e = an + (v-I)<<1
D:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if h&64512 != 56320 {
		goto E
	}
	if uint32(h) <= 57326 {
		goto F
	}
	if uint32(h) <= 57342 {
		goto G
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	i = aq | ar<<16
	g = e + 6
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(p)+44))
	e = am + v<<1
	goto D
E:
	if h != 0 {
		goto H
	}
	K = e
I:
	i = (K - e) >> 1
	g = e
	goto c
H:
	J = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = J + 2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ao != 0 {
		J = w
		goto J
	}
	K = w
	goto I
F:
	i = h & 1023
	g = e + 2
	goto c
G:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	i = ap | h<<16 + 537985024
	g = e + 4
	goto c
y:
	as = *(*int32)(unsafe.Add(a, uint32(p)+24))
	x = as + o<<2
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto B
q:
	q = N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = au - 1
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if O != 0 {
		q = O
		goto K
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto v
h:
	A = l1 & 268435455
	S = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if A < S {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+28))
	f = ay + (A-S)<<1
M:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if j&64512 != 56320 {
		goto N
	}
	if uint32(j) <= 57326 {
		goto O
	}
	if uint32(j) <= 57342 {
		goto P
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	k = aB | aC<<16
	l = f + 6
	goto b
L:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+44))
	f = ax + A<<1
	goto M
N:
	if j != 0 {
		goto Q
	}
	U = f
R:
	k = (U - f) >> 1
	l = f
	goto b
Q:
	T = f
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = T + 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if az != 0 {
		T = B
		goto S
	}
	U = B
	goto R
O:
	k = j & 1023
	l = f + 2
	goto b
P:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	k = aA | j<<16 + 537985024
	l = f + 4
	goto b
i:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+24))
	C = aD + l1<<2
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	goto l
}
func Fn8960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, B, l, C, n, D, o, E, p, F, q, G, H, I, J int32
	var K, f, L, N, g, O, P, Q, R, S, r, T, U, s, V, W int32
	var X, Y, Z, t, aa, c, h, u, i, v, ab, w, x, ac, d, j int32
	var y, k, z, ad int32
	var ae, af, ag int64
	var ah float64
	if l0 != l1 {
		e = 4
		base.MemoryCopy(m, l0+e, l1+e, int32(96))
		ae = *(*int64)(unsafe.Add(a, uint32(l1)+116))
		*(*int64)(unsafe.Add(a, uint32(l0)+116)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(l1)+108))
		*(*int64)(unsafe.Add(a, uint32(l0)+108)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(l1)+100))
		*(*int64)(unsafe.Add(a, uint32(l0)+100)) = ag
		ah = *(*float64)(unsafe.Add(a, uint32(l1)+128))
		*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ah
		A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
		l = A&-2 | B&1
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(l)
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
		n = l&-5 | C&e
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(n)
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
		o = n&-3 | D&2
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(o)
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
		p = o&-9 | E&8
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(p)
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
		q = p&-17 | F&16
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(q)
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
		H = q&31 | G&224
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(H)
		I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
		J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
		K = I&65528 | J&7
		*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(K)
		f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		if f != 0 {
			L = *(*int32)(unsafe.Add(a, uint32(f)))
			N = *(*int32)(unsafe.Add(a, uint32(L)+4))
			m.StepsLeft = b - 1
			m.T0[N].(func(*base.Module, int32))(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
		g = *(*int32)(unsafe.Add(a, uint32(l1)+136))
		if g != 0 {
			O = *(*int32)(unsafe.Add(a, uint32(g)))
			P = *(*int32)(unsafe.Add(a, uint32(O)+48))
			m.StepsLeft = b - 1
			Q = m.T0[P].(func(*base.Module, int32) int32)(m, g)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+136)) = Q
		} else {
		}
		R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
		S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
		r = R&-121 | S&120
		*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(r)
		T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+143)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+143)) = uint8(T)
		U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
		s = U&1920 | r&-1921
		*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(s)
		V = *(*int32)(unsafe.Add(a, uint32(l1)+144))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = V
		W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
		X = W&30720 | s&34815
		*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(X)
		Y = *(*int32)(unsafe.Add(a, uint32(l1)+148))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = Y
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(Z)
		t = 164
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
		if aa != 2 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+188))
			if c == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(c)+8))
				u = 0
				if base.B2i32(h == u)|base.B2i32(h == 25542640) == u {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				i = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = 0
				if base.B2i32(i == v)|base.B2i32(i == 25542640) == v {
					m.StepsLeft = b - 1
					Fn1062(m, i)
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
		ab = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(ab)
		m.StepsLeft = b - 1
		Fn8478(m, l0+t, l1+t)
		a = m.M
		b = m.StepsLeft
		w = 200
		x = l0 + w
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
		if ac != 2 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
			if d == 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(d)+8))
				y = 0
				if base.B2i32(j == y)|base.B2i32(j == 25542640) == y {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				k = *(*int32)(unsafe.Add(a, uint32(d)+4))
				z = 0
				if base.B2i32(k == z)|base.B2i32(k == 25542640) == z {
					m.StepsLeft = b - 1
					Fn1062(m, k)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if d == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, d)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		ad = 0
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ad)
		m.StepsLeft = b - 1
		Fn8478(m, x, l1+w)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn9226(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, f, x, R, S, y, T, z, U, i, A, V, k, l, W int32
	var g, n, B, o, C, X, Y, D, Z, j, E, aa, p, q, ab, h int32
	var r, F, s, G, ac, d, ad, ae, af, ag, H, I, ah, t, ai, aj int32
	var ak, al, am, an, ao, e, J, K, ap, u, aq, ar, as, at, au, av int32
	var aw int32
	var ax, L, N, v, O, P, w float64
	_, _, _ = am, an, au
	Q = m.G0
	c = Q - 256
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(x-4)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S == 25873916 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	e = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	O = float64(1.838821689216e+17)
	if base.F64_gt(l1, O) != 0 {
		goto i
	}
	P = float64(-1.84303902528e+17)
	if base.F64_lt(l1, P) != 0 {
		goto j
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	u = ap
	w = l1
f:
	*(*float64)(unsafe.Add(a, uint32(e)+128)) = w
	aq = u&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(aq)
	base.MemoryFill(m, e+4, int32(0), int32(120))
	ar = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+124)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+32))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, l2, l3)
	a = m.M
	b = m.StepsLeft
a:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
h:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857564
	z = c + 160
	U = m.G0
	i = U - 32
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, _consts[65]))
	if A == 0 {
		goto k
	}
	k = A
l:
	if z == k {
		goto m
	}
	l = c + 164
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W != 2 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = 0
	if base.B2i32(n == B)|base.B2i32(n == 25542640) == B {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = 0
	if base.B2i32(o == C)|base.B2i32(o == 25542640) == C {
		goto p
	}
q:
	if g == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
c:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(X)
	m.StepsLeft = b - 1
	Fn8478(m, l, k+4)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = i + 32
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25543456
	D = c + 196
	Z = m.G0
	j = Z - 32
	m.G0 = j
	E = *(*int32)(unsafe.Add(a, _consts[65]))
	if E == 0 {
		goto r
	}
	p = E
s:
	if D == p {
		goto t
	}
	q = c + 200
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 2 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = 0
	if base.B2i32(r == F)|base.B2i32(r == 25542640) == F {
		goto u
	}
v:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = 0
	if base.B2i32(s == G)|base.B2i32(s == 25542640) == G {
		goto w
	}
x:
	if h == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
d:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ac)
	m.StepsLeft = b - 1
	Fn8478(m, q, p+4)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = j + 32
	m.StepsLeft = b - 1
	d = Fn8960(m, c, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25873188
	ax = *(*float64)(unsafe.Add(a, uint32(f)+232))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+240))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+244))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+248)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+249)))
	*(*uint8)(unsafe.Add(a, uint32(d)+249)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+248)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = ad
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = ax
	L = float64(1.838821689216e+17)
	if base.F64_gt(l1, L) != 0 {
		goto y
	}
	N = float64(-1.84303902528e+17)
	if base.F64_lt(l1, N) != 0 {
		goto z
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	t = ah
	v = l1
g:
	ai = t&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = v
	base.MemoryFill(m, d+4, int32(0), int32(120))
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	an = Fn8959(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	m.StepsLeft = b - 1
	V = Fn8475(m, i+28)
	a = m.M
	b = m.StepsLeft
	k = V
	goto l
n:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	m.StepsLeft = b - 1
	aa = Fn8475(m, j+28)
	a = m.M
	b = m.StepsLeft
	p = aa
	goto s
u:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if H&16 != 0 {
		t = H
		v = L
		goto g
	}
	goto e
z:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if I&16 != 0 {
		t = I
		v = N
		goto g
	}
	goto e
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if J&16 != 0 {
		u = J
		w = O
		goto f
	}
	goto a
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if K&16 != 0 {
		u = K
		w = P
		goto f
	}
	goto a
	goto a
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, bO, c, A, a6, B, C, D, j, a7, E, F, G, a8, H, I int32
	var J, k, a9, K, L, N, ba, O, P, Q, l, bb, R, S, T, bc int32
	var U, V, W, n, bd, X, Y, Z, be, aa, ab, ac, o, bf, ad, ae int32
	var bg, bP, bh, af, bi, ag, ah, ai, p, bj, aj, ak, al, bk, am, an int32
	var ao, q, bl, ap, aq, ar, bm, as, at, au, r, bn, av, aw, ax, bo int32
	var ay, az, aA, s, bp, aB, aC, aD, bq, aE, aF, aG, t, br, aH, aI int32
	var aJ, bs, aK, aL, aM, u, bt, aN, aO, aP, bu, aQ, aR, aS, v, bv int32
	var aT, aU, aV, bw, aW, aX, aY, w, bx, aZ, a0, d, by, bQ, bR, g int32
	var bz, x, a1, bA, bS, bT, bB, h, a2, y, bU, bC, bV, e, bD, bE int32
	var bW, i, f, bX, bF, bG, bH, z, bY, bZ, a3, bI, b0, b1, b2, bJ int32
	var a4, b3, b4, bK, b5, bL, b6, bM, b7, bN int32
	a5 = 0
	bO = m.G0
	c = bO - 80
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(A == a5)|base.B2i32(A != a6) != 0 {
		E = A
		F = a6
		goto d
	}
	B = 8537035
	C = l1 + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if j == 0 {
		E = j
		F = D
		goto d
	}
	a7 = 1
	if j == D {
		B = B + a7
		C = C + a7
		goto u
	}
	E = j
	F = D
d:
	if E-F == 0 {
		d = a5
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(G == 0)|base.B2i32(G != a8) != 0 {
		K = G
		L = a8
		goto e
	}
	H = 8464924
	I = l1 + 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if k == 0 {
		K = k
		L = J
		goto e
	}
	a9 = 1
	if k == J {
		H = H + a9
		I = I + a9
		goto v
	}
	K = k
	L = J
e:
	if K-L == 0 {
		goto w
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(N == 0)|base.B2i32(N != ba) != 0 {
		R = N
		S = ba
		goto f
	}
	O = 8458735
	P = l1 + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if l == 0 {
		R = l
		S = Q
		goto f
	}
	bb = 1
	if l == Q {
		O = O + bb
		P = P + bb
		goto x
	}
	R = l
	S = Q
f:
	if R-S == 0 {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(T == 0)|base.B2i32(T != bc) != 0 {
		X = T
		Y = bc
		goto g
	}
	U = 8488443
	V = l1 + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if n == 0 {
		X = n
		Y = W
		goto g
	}
	bd = 1
	if n == W {
		U = U + bd
		V = V + bd
		goto z
	}
	X = n
	Y = W
g:
	if X-Y == 0 {
		goto A
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(Z == 0)|base.B2i32(Z != be) != 0 {
		ad = Z
		ae = be
		goto h
	}
	aa = 8484566
	ab = l1 + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if o == 0 {
		ad = o
		ae = ac
		goto h
	}
	bf = 1
	if o == ac {
		aa = aa + bf
		ab = ab + bf
		goto B
	}
	ad = o
	ae = ac
h:
	if ad-ae == 0 {
		goto C
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bg != 42 {
		goto D
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bh = 0 - bP
E:
	if bh == 0 {
		goto F
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(af == 0)|base.B2i32(af != bi) != 0 {
		aj = af
		ak = bi
		goto i
	}
	ag = 8484559
	ah = l1 + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if p == 0 {
		aj = p
		ak = ai
		goto i
	}
	bj = 1
	if p == ai {
		ag = ag + bj
		ah = ah + bj
		goto G
	}
	aj = p
	ak = ai
i:
	if aj-ak == 0 {
		goto H
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(al == 0)|base.B2i32(al != bk) != 0 {
		ap = al
		aq = bk
		goto j
	}
	am = 8399409
	an = l1 + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if q == 0 {
		ap = q
		aq = ao
		goto j
	}
	bl = 1
	if q == ao {
		am = am + bl
		an = an + bl
		goto I
	}
	ap = q
	aq = ao
j:
	if ap-aq == 0 {
		goto J
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(ar == 0)|base.B2i32(ar != bm) != 0 {
		av = ar
		aw = bm
		goto k
	}
	as = 8521926
	at = l1 + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if r == 0 {
		av = r
		aw = au
		goto k
	}
	bn = 1
	if r == au {
		as = as + bn
		at = at + bn
		goto K
	}
	av = r
	aw = au
k:
	if av-aw == 0 {
		goto L
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(ax == 0)|base.B2i32(ax != bo) != 0 {
		aB = ax
		aC = bo
		goto l
	}
	ay = 8452647
	az = l1 + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if s == 0 {
		aB = s
		aC = aA
		goto l
	}
	bp = 1
	if s == aA {
		ay = ay + bp
		az = az + bp
		goto M
	}
	aB = s
	aC = aA
l:
	if aB-aC == 0 {
		goto N
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aD == 0)|base.B2i32(aD != bq) != 0 {
		aH = aD
		aI = bq
		goto m
	}
	aE = 8502167
	aF = l1 + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if t == 0 {
		aH = t
		aI = aG
		goto m
	}
	br = 1
	if t == aG {
		aE = aE + br
		aF = aF + br
		goto O
	}
	aH = t
	aI = aG
m:
	if aH-aI == 0 {
		goto P
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aJ == 0)|base.B2i32(aJ != bs) != 0 {
		aN = aJ
		aO = bs
		goto n
	}
	aK = 8522842
	aL = l1 + 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if u == 0 {
		aN = u
		aO = aM
		goto n
	}
	bt = 1
	if u == aM {
		aK = aK + bt
		aL = aL + bt
		goto Q
	}
	aN = u
	aO = aM
n:
	if aN-aO == 0 {
		goto R
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aP == 0)|base.B2i32(aP != bu) != 0 {
		aT = aP
		aU = bu
		goto o
	}
	aQ = 8522796
	aR = l1 + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if v == 0 {
		aT = v
		aU = aS
		goto o
	}
	bv = 1
	if v == aS {
		aQ = aQ + bv
		aR = aR + bv
		goto S
	}
	aT = v
	aU = aS
o:
	if aT-aU == 0 {
		goto T
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aV == 0)|base.B2i32(aV != bw) != 0 {
		aZ = aV
		a0 = bw
		goto p
	}
	aW = 8509191
	aX = l1 + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if w == 0 {
		aZ = w
		a0 = aY
		goto p
	}
	bx = 1
	if w == aY {
		aW = aW + bx
		aX = aX + bx
		goto U
	}
	aZ = w
	a0 = aY
p:
	if aZ-a0 != 0 {
		goto b
	}
	d = 15
a:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = by
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	m.StepsLeft = b - 1
	g = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	if g == by {
		goto V
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if -1 <= x {
		goto W
	}
X:
	bB = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bB)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	y = bB
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = bU + d<<6
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+60)))
	if base.B2i32(uint32(y&65535) < 32)|base.B2i32(31 < uint32(bV)) == 0 {
		goto Y
	}
	bK = y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	if bK&4 == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bL = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bN = b7 - 4
	if bN == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
w:
	d = 1
	goto a
y:
	d = 2
	goto a
A:
	d = 3
	goto a
C:
	d = 4
	goto a
D:
	bh = 42 - bg
	goto E
F:
	d = 5
	goto a
H:
	d = 6
	goto a
J:
	d = 9
	goto a
L:
	d = 10
	goto a
N:
	d = 11
	goto a
P:
	d = 12
	goto a
R:
	d = 13
	goto a
T:
	d = 14
	goto a
V:
	bz = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bz)
	y = bz
	goto q
r:
	if h <= 1023 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	a2 = 65512
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h + 1
	y = a2
	goto q
W:
	if x == -1 {
		goto ac
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(g+x<<1))))
	if bT == 0 {
		h = x
		goto r
	}
	goto X
ac:
	a1 = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = a1 + 2
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(a1+g))))
	if bS != 0 {
		a1 = bA
		goto ad
	}
	h = (bA - 2) >> 1
	goto r
aa:
	a2 = h<<5 | 8
	goto ab
Y:
	m.StepsLeft = b - 1
	e = Fn8750(m, bC+56, c+12, 0)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bD&17 != 0 {
		goto c
	}
	bE = e + 6
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = base.I32_extend16_s(bD)
	if i < 0 {
		goto ae
	}
	f = i >> 5
af:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = i & 2
	if bF != 0 {
		goto ag
	}
	bG = bX
ah:
	if f < bG {
		goto ai
	}
	if f == 2147483647 {
		goto c
	}
s:
	a3 = 0
	bI = 1
	m.StepsLeft = b - 1
	b0 = Fn8754(m, e, f+bI, -1, bI, a3, a3)
	a = m.M
	b = m.StepsLeft
	if b0 == a3 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b2&2 != 0 {
		goto aj
	}
	bJ = b1
ak:
	a4 = bJ
t:
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(a4+f<<1))) = uint16(b3)
c:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bK = b4
	goto Z
ae:
	f = bW
	goto af
ag:
	bG = 29
	goto ah
ai:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bF != 0 {
		goto al
	}
	z = bH
am:
	if i&8 != 0 {
		goto an
	}
	if i&4 == 0 {
		a4 = z
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bH-4)))
	if bZ != 1 {
		goto s
	}
	a4 = z
	goto t
al:
	z = bE
	goto am
an:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(z+f<<1))))
	if bY != 0 {
		goto s
	}
	goto c
aj:
	bJ = bE
	goto ak
}
func Fn9363(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, d, D, k, E, l, F, n, b, G, H, e, I, J, K, o int32
	var p, L, g, N, h, i, q, O, P, Q, R, S, T, U, r, V int32
	var s, W, X, Y, t, u, v, w, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah int32
	var x, y, z, ai, aj, ak int64
	var A, f, B, j float64
	_ = I
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < D {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+232)) = float64(-8.64e+15)
	m.StepsLeft = c - 1
	k = Fn1061(m, 256)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	l = *(*int32)(unsafe.Add(a, _consts[65]))
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = c - 1
	F = Fn8475(m, d)
	a = m.M
	c = m.StepsLeft
	n = F
f:
	m.StepsLeft = c - 1
	b = Fn8958(m, k, E, n, l1)
	a = m.M
	c = m.StepsLeft
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 25873188
	H = m.G0
	e = H - 16
	m.G0 = e
	if d != 0 {
		goto g
	}
h:
	m.G0 = e + 16
	ai = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aj = base.I64_div_s(ai, int64(1000))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < K {
		goto a
	}
	A = float64(1.838821689216e+17)
	ak = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.F64_convert_i64_s(aj + ak*1000)
	if base.F64_gt(f, A) != 0 {
		goto i
	}
	B = float64(-1.84303902528e+17)
	if base.F64_lt(f, B) != 0 {
		goto j
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	g = L
	j = f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	N = g&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(N)
	h = b + 4
	i = 0
	q = 120
	base.MemoryFill(m, h, i, q)
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = float64(-8.64e+15)
	base.MemoryFill(m, h, i, q)
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+128))
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R <= i {
		goto l
	}
	r = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = r
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < V {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if s&1 == 0 {
		goto n
	}
	w = s
o:
	if w&2 == 0 {
		goto p
	}
q:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae != 0 {
		goto r
	}
b:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 1 - af
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = -100000000
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = c - 1
	m.T0[ah].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto a
e:
	n = l
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = c - 1
	I = Fn918(m, 0, 1000, e+8)
	a = m.M
	c = m.StepsLeft
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	y = 1000000000
	z = base.I64_div_u_s(x, y)
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	J = base.I32_div_u_s(base.I32_wrap_i64(x-z*y), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(J)
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if o&16 != 0 {
		g = o
		j = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		g = p
		j = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	T = S | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = U
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+124))
	m.StepsLeft = c - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Y {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if t&20 == 4 {
		goto s
	}
	u = -12
t:
	v = u&t | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(v)
	w = v
	goto o
s:
	u = -10
	goto t
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	m.StepsLeft = c - 1
	m.T0[aa].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ab {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	ad = ac | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ad)
	goto q
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, o, h, i, p, j, k, Z, q, A, r, B, C, aa, e int32
	var s, ab, f, t, u, D, E, F, G, H, v, I, J, K, L, N int32
	var O, P, Q, ac, R, S, w, ad, x, T, l, y, U, V, ae, n int32
	var W, af, z, X, Y, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	c = d + l2
	if base.B2i32(l2 < 0) != base.B2i32(c < d) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 0 {
		goto d
	}
	i = l0 + 84
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto f
	}
	j = l0 + 4
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto h
	}
	q = 40
i:
	if q < c {
		goto j
	}
	R = q - c
	S = j + R&-2
	w = d << 1
	if w != 0 {
		goto k
	}
	x = d
l:
	T = 1
	l = int32(uint32(R) >> (uint(T) % 32))
	y = (x - l1) << (uint(T) % 32)
	if y != 0 {
		goto m
	}
	n = x
n:
	W = l + i
	if n != 0 {
		goto o
	}
	z = 0
p:
	if z == l1 {
		g = l
		goto a
	}
	X = z - l1
	if X == 0 {
		g = l
		goto a
	}
	Y = l1 + W
	base.MemoryCopy(m, l2+Y, Y, X)
	g = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	m.StepsLeft = b
	return l1 + g
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	m.StepsLeft = b
	return -1
d:
	i = o
	goto e
f:
	j = p
	goto g
h:
	q = Z
	goto i
j:
	if 1073741824 <= c {
		goto q
	}
	A = 2
	r = base.I32_div_s(c, A)
	B = 25542640
	C = c << (uint(A) % 32)
	if C != 0 {
		goto r
	}
	e = B
s:
	s = c << 1
	if c != 0 {
		goto t
	}
	f = B
u:
	t = 0
	if base.B2i32(e == t)|base.B2i32(f == t) == t {
		goto v
	}
	if e != 25542640 {
		goto w
	}
x:
	if f != 25542640 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return -1
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	m.StepsLeft = b
	return -1
r:
	m.StepsLeft = b - 1
	aa = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto s
t:
	m.StepsLeft = b - 1
	ab = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	f = ab
	goto u
v:
	u = 1
	D = j + k<<(uint(u)%32)
	E = e + r<<(uint(u)%32)
	F = l1 << (uint(u) % 32)
	G = 0
	H = base.B2i32(F == G)
	if H|H == G {
		goto A
	}
B:
	v = d - l1
	I = v << 1
	J = 0
	K = base.B2i32(I == J)
	if K|K == J {
		goto C
	}
D:
	O = k + i
	P = r + f
	if l1 != 0 {
		goto E
	}
F:
	Q = 0
	if base.B2i32(v == Q)|base.B2i32(l1 == d) == Q {
		goto G
	}
H:
	if h == 0 {
		goto b
	}
	if p != 25542640 {
		goto I
	}
J:
	if o == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ac)
	g = r
	goto a
A:
	base.MemoryCopy(m, E, D, F)
	goto B
C:
	L = 1
	N = l1 << (uint(L) % 32)
	base.MemoryCopy(m, E+N+l2<<(uint(L)%32), D+N, I)
	goto D
E:
	base.MemoryCopy(m, P, O, l1)
	goto F
G:
	base.MemoryCopy(m, l1+P+l2, l1+O, v)
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto J
w:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto z
k:
	if w != 0 {
		goto K
	}
L:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	x = ad
	goto l
K:
	base.MemoryCopy(m, S, j+k<<1, w)
	goto L
m:
	if y != 0 {
		goto M
	}
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n = ae
	goto n
M:
	U = 1
	V = S + l1<<(uint(U)%32)
	base.MemoryCopy(m, V+l2<<(uint(U)%32), V, y)
	goto N
o:
	if n != 0 {
		goto O
	}
P:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = af
	goto p
O:
	base.MemoryCopy(m, W, k+i, n)
	goto P
}
func Fn9640(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, a4, a5, aj, ak, K, L, f, a6, a7, N, g, y, v, O int32
	var i, a8, P, z, al, a9, am, ba, bb, Q, bc, bd, be, bf, bg, an int32
	var ao, bh, bi, bj, bk, ap, bl, bm, bn, s, A, h, R, j, bo, aq int32
	var ar, bp, k, S, B, as, bq, at, br, bs, T, bt, bu, bv, bw, bx int32
	var au, av, by, bz, bA, bB, aw, bC, bD, c, C, w, U, l, bE, V int32
	var D, ax, bF, ay, bG, bH, W, bI, bJ, bK, bL, bM, az, aA, bN, bO int32
	var bP, bQ, aB, bR, bS, e, t, X, n, bT, aC, aD, bU, o, Y, E int32
	var aE, bV, aF, bW, bX, Z, bY, bZ, b0, b1, b2, aG, aH, b3, b4, b5 int32
	var b6, aI, b7, b8, b9, aJ, ca, cb, aa, cc, ab, cd, F, x, ac, p int32
	var ce, ad, G, aK, cf, aL, cg, ch, ae, ci, cj, ck, cl, cm, aM, aN int32
	var cn, co, cp, cq, aO, cr, cs, af, q, ct, aP, aQ, cu, r, ag, H int32
	var aR, cv, aS, cw, cx, ah, cy, cz, cA, cB, cC, aT, aU, cD, cE, cF int32
	var cG, aV, cH, cI, cJ, cK, cL, aW, aX, cM, cN, cO, cP, cQ, aY, aZ int32
	var I, cR, a0, ai, a1, J, a2, a3, cS, cT int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bf, bt, bw, bI, bL, bY, b1, ci, cl, cy, cB, cP
	u = m.G0
	d = u + -64
	m.G0 = d
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch a4 {
	case 0:
		K = 8637602
		goto g
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 0
	m.StepsLeft = b - 1
	f = Fn8848(m, L, 8422077, K, L, l4)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if L < a6 {
		goto t
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + -47
	g = u + -56
	y = 8433777
	v = 5
	O = m.G0
	i = O + -64
	m.G0 = i
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if N < a8 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+52))
	al = P + z
	if al == y {
		goto u
	}
	if base.B2i32(uint32(y) < uint32(P))|base.B2i32(uint32(al) <= uint32(y)) != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v < bb-z {
		goto j
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O + -47
	m.StepsLeft = b - 1
	bc = Fn8440(m, O+-56, y, v, l4)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	bf = Fn8440(m, g, bd, be, l4)
	a = m.M
	b = m.StepsLeft
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bg == Q {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if an == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = i - -64
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch bn {
	case 0:
		s = 8401862
		A = 6
		goto k
	case 1:
		goto v
	default:
	}
w:
	c = u + -56
	C = 8579103
	w = 10
	U = m.G0
	l = U + -64
	m.G0 = l
	bE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bE {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ax = V + D
	if ax == C {
		goto x
	}
	if base.B2i32(uint32(C) < uint32(V))|base.B2i32(uint32(ax) <= uint32(C)) != 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w < bH-D {
		goto l
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U + -47
	m.StepsLeft = b - 1
	bI = Fn8440(m, U+-56, C, w, l4)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+60))
	m.StepsLeft = b - 1
	bL = Fn8440(m, c, bJ, bK, l4)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bM == W {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if az == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = l - -64
	e = base.I32_wrap_i64(l1)
	t = base.I32_wrap_i64(int64(uint64(l1) >> 32))
	X = m.G0
	n = X + -64
	m.G0 = n
	bT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bT {
		goto a
	}
	aC = 0
	if e|base.B2i32(t == aC) != 0 {
		goto y
	}
	aD = aC
z:
	if aD == 0 {
		goto A
	}
	if t < 0 {
		goto B
	}
	o = t
C:
	if o <= 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aE = Y + E
	if aE == e {
		goto D
	}
	if base.B2i32(uint32(e) < uint32(Y))|base.B2i32(uint32(aE) <= uint32(e)) != 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < bX-E {
		goto m
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X + -47
	m.StepsLeft = b - 1
	bY = Fn8440(m, X+-56, e, o, l4)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	m.StepsLeft = b - 1
	b1 = Fn8440(m, c, bZ, b0, l4)
	a = m.M
	b = m.StepsLeft
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if b2 == Z {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aG == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = n - -64
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b9
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cb = Fn8849(m, f, ca, d, u+-60)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa <= aJ {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cc == 1 {
		goto n
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ab
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(ab)
	F = 8579093
	x = 20
	ac = m.G0
	p = ac + -64
	m.G0 = p
	ce = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab < ce {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aK = ad + G
	if aK == F {
		goto E
	}
	if base.B2i32(uint32(F) < uint32(ad))|base.B2i32(uint32(aK) <= uint32(F)) != 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x < ch-G {
		goto o
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ac + -47
	m.StepsLeft = b - 1
	ci = Fn8440(m, ac+-56, F, x, l4)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+60))
	m.StepsLeft = b - 1
	cl = Fn8440(m, c, cj, ck, l4)
	a = m.M
	b = m.StepsLeft
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cm == ae {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aM == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = p - -64
	af = m.G0
	q = af + -64
	m.G0 = q
	ct = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ct {
		goto b
	}
	aP = 0
	if e|base.B2i32(t == aP) != 0 {
		goto F
	}
	aQ = aP
G:
	if aQ == 0 {
		goto H
	}
	if t < 0 {
		goto I
	}
	r = t
J:
	if r <= 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aR = ag + H
	if aR == e {
		goto K
	}
	if base.B2i32(uint32(e) < uint32(ag))|base.B2i32(uint32(aR) <= uint32(e)) != 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r < cx-H {
		goto p
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = af + -47
	m.StepsLeft = b - 1
	cy = Fn8440(m, af+-56, e, r, l4)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+60))
	m.StepsLeft = b - 1
	cB = Fn8440(m, c, cz, cA, l4)
	a = m.M
	b = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if cC == ah {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aT == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = q - -64
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cK = Fn8849(m, f, cJ, d, l4)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(l4)))
	aW = cL
	aX = cK
L:
	if 0 < aW {
		goto M
	}
	cN = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cP = Fn8749(m, l0, aX, 0, cO)
	a = m.M
	b = m.StepsLeft
N:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cQ == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
h:
	if f == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aZ != 0 {
		goto O
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = 0
	if base.B2i32(ai == a1)|base.B2i32(ai == 25542640) == a1 {
		goto Q
	}
R:
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = 0
	if base.B2i32(J == 25542640)|base.B2i32(J == a2)|base.B2i32(J == f+20) == a2 {
		goto S
	}
T:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a3
	cS = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(cS != 19700503) != 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if cT != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = d - -64
	m.StepsLeft = b
	return
r:
	K = l2 + 19
	goto g
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if aj != 0 {
		goto U
	}
	ak = 8637602
V:
	K = ak
	goto g
U:
	ak = aj
	goto V
t:
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto h
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(a9-z <= v) {
		am = v + z
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = am
		ba = 0
		*(*uint8)(unsafe.Add(a, uint32(am+P))) = uint8(ba)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto d
j:
	ao = 0
	m.StepsLeft = b - 1
	bh = Fn8438(m, g, z+6, ao, l4)
	a = m.M
	b = m.StepsLeft
	if bh == ao {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, bi+bj, y, v)
	bk = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ap = bk + v
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ap
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+ap))) = uint8(bm)
	goto d
k:
	h = u + -56
	R = m.G0
	j = R + -64
	m.G0 = j
	bo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bo {
		goto c
	}
	aq = 0
	if s|base.B2i32(A == aq) != 0 {
		goto W
	}
	ar = aq
X:
	if ar == 0 {
		goto Y
	}
	if A < 0 {
		goto Z
	}
	k = A
aa:
	if k <= 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+52))
	as = S + B
	if as == s {
		goto ab
	}
	if base.B2i32(uint32(s) < uint32(S))|base.B2i32(uint32(as) <= uint32(s)) != 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k < bs-B {
		goto q
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R + -47
	m.StepsLeft = b - 1
	bt = Fn8440(m, R+-56, s, k, l4)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	bw = Fn8440(m, h, bu, bv, l4)
	a = m.M
	b = m.StepsLeft
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bx == T {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if au == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = j - -64
	goto w
v:
	s = 8408984
	A = 5
	goto k
W:
	ar = base.B2i32(-1 <= A)
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
Z:
	m.StepsLeft = b - 1
	bp = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	k = bp
	goto aa
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(bq-B <= k) {
		at = k + B
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = at
		br = 0
		*(*uint8)(unsafe.Add(a, uint32(at+S))) = uint8(br)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto c
q:
	av = 0
	m.StepsLeft = b - 1
	by = Fn8438(m, h, k+B+1, av, l4)
	a = m.M
	b = m.StepsLeft
	if by == av {
		goto c
	}
	if k != 0 {
		goto ac
	}
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aw = bB + k
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = aw
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+aw))) = uint8(bD)
	goto c
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, bz+bA, s, k)
	goto ad
x:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(bF-D <= w) {
		ay = w + D
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
		bG = 0
		*(*uint8)(unsafe.Add(a, uint32(ay+V))) = uint8(bG)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto e
l:
	aA = 0
	m.StepsLeft = b - 1
	bN = Fn8438(m, c, D+11, aA, l4)
	a = m.M
	b = m.StepsLeft
	if bN == aA {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bO+bP, C, w)
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aB = bQ + w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+aB))) = uint8(bS)
	goto e
y:
	aD = base.B2i32(-1 <= t)
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
B:
	m.StepsLeft = b - 1
	bU = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	o = bU
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(bV-E <= o) {
		aF = o + E
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
		bW = 0
		*(*uint8)(unsafe.Add(a, uint32(aF+Y))) = uint8(bW)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto a
m:
	aH = 0
	m.StepsLeft = b - 1
	b3 = Fn8438(m, c, o+E+1, aH, l4)
	a = m.M
	b = m.StepsLeft
	if b3 == aH {
		goto a
	}
	if o != 0 {
		goto ae
	}
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = b6 + o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b7+aI))) = uint8(b8)
	goto a
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, b4+b5, e, o)
	goto af
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aa
	aW = aa
	aX = cb
	goto L
E:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(cf-G <= x) {
		aL = x + G
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
		cg = 0
		*(*uint8)(unsafe.Add(a, uint32(aL+ad))) = uint8(cg)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto f
o:
	aN = 0
	m.StepsLeft = b - 1
	cn = Fn8438(m, c, G+21, aN, l4)
	a = m.M
	b = m.StepsLeft
	if cn == aN {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, co+cp, F, x)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = cq + x
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(cr+aO))) = uint8(cs)
	goto f
F:
	aQ = base.B2i32(-1 <= t)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
I:
	m.StepsLeft = b - 1
	cu = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	r = cu
	goto J
K:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(cv-H <= r) {
		aS = r + H
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
		cw = 0
		*(*uint8)(unsafe.Add(a, uint32(aS+ag))) = uint8(cw)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto b
p:
	aU = 0
	m.StepsLeft = b - 1
	cD = Fn8438(m, c, r+H+1, aU, l4)
	a = m.M
	b = m.StepsLeft
	if cD == aU {
		goto b
	}
	if r != 0 {
		goto ag
	}
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aV = cG + r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aV
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(cH+aV))) = uint8(cI)
	goto b
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, cE+cF, e, r)
	goto ah
M:
	cM = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto N
O:
	I = aZ
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)+64))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cR - 1
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if a0 != 0 {
		I = a0
		goto ai
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, C, i, j, D, f, d, E, k, e, F, G, H, I int32
	var J, K, L, l, N, n, O, P, o, Q, p, R, q, S, r, T int32
	var U, V, s, W, t, X, u, g, h, v, Y, w, Z, x, aa, y int32
	var ab, z, ac int32
	var ad int64
	_, _ = T, ac
	A = m.G0
	b = A - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = c - 1
	i = Fn8593(m, C, l1)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		z = i
		goto f
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if j&1 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_extend16_s(j)
	if f < 0 {
		goto h
	}
	d = f >> 5
i:
	if d <= 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto j
	}
	k = E
k:
	e = d>>31&d<<1 + k
	if e == 25886292 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if F != 111 {
		goto c
	}
	if uint32(d) < 2 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if G != 116 {
		goto c
	}
	if d == 2 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if H != 104 {
		goto c
	}
	if uint32(d) < 4 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if I != 101 {
		goto c
	}
	if d == 4 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if J == 114 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25886292
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25886292
	L = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(L)
	l = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = c - 1
	n = Fn8593(m, N, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if O&4 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = P - 4
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = R - 4
	if q == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25886292
	if n != 0 {
		z = n
		goto f
	}
m:
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	r = 0
	m.StepsLeft = c - 1
	T = Fn8749(m, b+16, 25886304, r, 8)
	a = m.M
	c = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if U&4 == r {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	s = V - 4
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = W - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	u = X - 4
	if u == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
e:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(g)
	h = base.I32_extend16_s(g)
	if g&2 != 0 {
		goto n
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = ad
	if 0 <= h {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ab
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return l2
f:
	m.StepsLeft = c - 1
	ac = Fn8750(m, l2, z, 0)
	a = m.M
	c = m.StepsLeft
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25886292
	if d == 5 {
		goto m
	}
	goto l
h:
	d = D
	goto i
j:
	k = l1 + 6
	goto k
n:
	if l2 == b+16 {
		goto g
	}
	v = h >> 5 << 1
	if v == 0 {
		goto g
	}
	base.MemoryCopy(m, l2+6, b+22, v)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if h&4 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = Y - 4
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = aa - 4
	if y == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
	goto b
}
func Fn9829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, h, af, e, p, q, ag, r, s, ah, t, ai, d, i, u int32
	var v, aj, w, ak, x, g, y, z, al, A, B, am, C, D, an, ao int32
	var E, F, ap, G, f, H, I, aq, ar, j, as, at, k, J, K, L int32
	var l, N, n, O, au, P, Q, R, S, av, T, U, aw, V, W, X int32
	var ax, o, Y, Z, ay, aa, az, ab, aA, ac, ad int32
	_, _, _, _, _, _, _, _ = ah, ak, an, aq, as, av, aw, az
	ae = m.G0
	c = ae - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	e = base.I32_extend16_s(af)
	p = e >> 5
	if e < 0 {
		goto e
	}
	q = p
f:
	if q == 0 {
		goto g
	}
	d = e
	i = h
	u = p
h:
	v = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	ak = base.B2i32(d < 0)
	if d < 0 {
		goto i
	}
	x = u
j:
	if x == 1 {
		goto k
	}
	ar = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(ar)
	j = 0
	m.StepsLeft = b - 1
	as = Fn8759(m, l1, l2, j, c+30, j, 1)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < j {
		goto l
	}
	J = k >> 5
m:
	if 0 < J {
		goto n
	}
	Z = v
o:
	ay = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(ay)
	aa = 0
	m.StepsLeft = b - 1
	az = Fn8759(m, l1, l2+Z, aa, c+30, aa, 1)
	a = m.M
	b = m.StepsLeft
a:
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.G0 = c + 32
	if ab < 0 {
		goto p
	}
	ac = ab >> 5
q:
	if w < 0 {
		goto r
	}
	ad = w >> 5
s:
	m.StepsLeft = b
	return ac - ad
e:
	q = h
	goto f
g:
	if e&1 != 0 {
		goto t
	}
	if e < 0 {
		goto u
	}
	r = e >> 5
v:
	s = r
w:
	m.StepsLeft = b - 1
	ah = Fn8759(m, l0, 0, s, 25888112, 0, -1)
	a = m.M
	b = m.StepsLeft
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = t
	i = ai
	u = t >> 5
	goto h
t:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ag)
	s = 0
	goto w
u:
	r = h
	goto v
i:
	x = i
	goto j
k:
	if d&1 != 0 {
		goto b
	}
	if d < 0 {
		goto x
	}
	g = d >> 5
y:
	y = g & (g >> 31)
	z = g - y
	if z <= 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d&2 != 0 {
		goto z
	}
	A = al
A:
	B = y<<1 + A
	if B == 25888108 {
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if am != 39 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25888108
B:
	C = 0
	D = 25888116
	m.StepsLeft = b - 1
	an = Fn8759(m, l1, l2, C, D, C, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	goto a
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if E&2 != 0 {
		goto C
	}
	F = ao
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = base.I32_extend16_s(E)
	if G < 0 {
		goto E
	}
	f = G >> 5
F:
	H = 0
	if H < f {
		goto G
	}
	I = H
H:
	m.StepsLeft = b - 1
	aq = Fn8759(m, l1, l2, 0, F, f>>31&f, I)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25888108
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25888108
	if z <= 0 {
		goto d
	}
	goto B
x:
	g = i
	goto y
z:
	A = l0 + 6
	goto A
C:
	F = l0 + 6
	goto D
E:
	f = ap
	goto F
G:
	I = f
	goto H
l:
	J = at
	goto m
n:
	K = 0
	L = k
	l = K
	N = K
	n = v
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = l2 + n
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L&2 != 0 {
		goto J
	}
	P = au
K:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P+l))))
	if Q == 39 {
		goto L
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(Q)
	T = 1
	U = 0
	m.StepsLeft = b - 1
	aw = Fn8759(m, l1, O, U, c+30, U, T)
	a = m.M
	b = m.StepsLeft
	V = T
M:
	W = V + n
	X = N + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if o < 0 {
		goto N
	}
	Y = o >> 5
O:
	if X < Y {
		L = o
		l = l + 2
		N = X
		n = W
		goto I
	}
	Z = W
	goto o
J:
	P = l0 + 6
	goto K
L:
	R = 0
	S = 25888116
	m.StepsLeft = b - 1
	av = Fn8759(m, l1, O, R, S, R, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	V = 2
	goto M
N:
	Y = ax
	goto O
p:
	ac = aA
	goto q
r:
	ad = aj
	goto s
}
func Fn10078(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, t, at, au, E, av, F, aw, G, ax, ay, az, H, aA, f int32
	var aB, aC, I, aD, J, K, u, aE, L, N, O, v, i, P, w, x int32
	var Q, R, y, z, A, aF, aG, aH, aI, aJ, S, T, aK, j, aL, e int32
	var aM, aN, U, aO, V, h, W, aP, X, aQ, o, aR, g, p, Y, aS int32
	var aT, aU, aV, k, Z, B, aa, ab, aW, aX, ac, ad, q, C, ae, af int32
	var D, ag, r, aY, ah, ai, l, s, aj, aZ, ak, a0, a1, a2, a3, al int32
	var a4, a5, a6, d, a7, a8, am, an, a9, ao, ba, ap, aq int32
	var n, ar, bb int64
	_, _, _, _ = aD, aL, a6, a7
	as = m.G0
	b = as - 384
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(ay != -1)|base.B2i32(4294967294 < uint64(l1+2147483647)) != 0 {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))))
	if az&1 == 0 {
		goto d
	}
	H = base.I32_wrap_i64(l1)
	aA = m.G0
	f = aA - 48
	m.G0 = f
	if base.I32_wrap_i64(int64(uint64(l1)>>63)) != 0 {
		goto m
	}
	J = H
n:
	K = f + 42
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))))
	if aE <= 0 {
		j = K
		goto e
	}
	L = 1
	N = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))))
	if N <= L {
		goto o
	}
	O = N
p:
	v = J
	i = K
	P = u
	w = 0
	x = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(v == 0)&base.B2i32(uint32(O&255) <= uint32(x&255)) != 0 {
		j = i
		goto e
	}
	if w&255 != 3 {
		y = i
		z = w + 1
		goto f
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[94]))))
	if Q == 0 {
		y = i
		z = 4
		goto f
	}
	R = i - 2
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(Q)
	y = R
	z = 1
f:
	m.StepsLeft = c - 1
	Fn1000(m, f+8, v)
	a = m.M
	c = m.StepsLeft
	A = y - 2
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+uint32(_consts[95]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	aI = aG + aH
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = base.I32_extend8_s(x + 1)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))))
	if S < aK {
		v = aJ
		i = A
		P = T
		w = z
		x = S
		goto q
	}
	j = A
e:
	m.StepsLeft = c - 1
	aL = Fn8749(m, l2, j, 0, 13-(j-(f+16))>>1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	m.G0 = f + 48
g:
	m.G0 = b + 384
	m.StepsLeft = c
	return l2
l:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if at&4 == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	E = au - 4
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = aw - 4
	if G == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
c:
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto g
d:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8637602
	aM = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(aM)
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(e)
	if 9223372036854775809 <= uint64(l1) {
		goto r
	}
	if l1 == 0 {
		V = t
		goto s
	}
	ar = l1
t:
	U = b + 296
	m.StepsLeft = c - 1
	Fn9518(m, U, ar)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, U)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = aO
s:
	h = b + 8
	W = b + 380
	m.StepsLeft = c - 1
	Fn9548(m, V+752, h, W)
	a = m.M
	c = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if 0 < aP {
		goto a
	}
	X = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	o = 0
	aR = m.G0
	g = aR - 32
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p == -1 {
		l = o
		goto b
	}
	if 14 <= uint32(p) {
		goto u
	}
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bb
	m.StepsLeft = c - 1
	aS = Fn9495(m, h, g, 0)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		goto v
	}
	if p != 1 {
		l = o
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aV != 0 {
		l = o
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+128))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if Z <= 0 {
		r = k
		goto h
	}
	B = Z + k
	aa = k + 1
	if aa < B {
		goto w
	}
	ab = aa
x:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aX != 0 {
		goto y
	}
	ac = b + 96
z:
	ad = 0
	q = k
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q+ac))))
	switch C - 32 {
	case 0, 6:
		D = 1
		goto i
	default:
	}
	ae = base.B2i32(C == 34)
	if C == 34 {
		D = ae
		goto i
	}
	af = 1
	if (ad^af)&af == 0 {
		r = q
		goto h
	}
	D = ae
i:
	ag = q + 1
	if ag < B {
		ad = D
		q = ag
		goto A
	}
	r = ab
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = r - k
	aY = *(*int32)(unsafe.Add(a, uint32(h)+128))
	ah = r - aY
	ai = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ah
	l = ai
b:
	m.G0 = g + 32
	if X < 0 {
		goto C
	}
	s = X >> 5
D:
	aj = 0
	if base.B2i32(s == aj)|base.B2i32(l == aj) != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aZ == -1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s + ak
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = a0 + s
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837912
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a3 != 0 {
		goto E
	}
	al = b + 16
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	a6 = Fn8749(m, a5, a1<<1+al, 0, a4)
	a = m.M
	c = m.StepsLeft
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 25887292
	m.StepsLeft = c - 1
	a7 = Fn9506(m, b+360)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25882208
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if a8 == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879664
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if a9 == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if ao == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
j:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ba != 1 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != 25542640 {
		goto I
	}
J:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aq == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
k:
	goto g
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aC)
	I = 0
	m.StepsLeft = c - 1
	aD = Fn8749(m, l2, f+16, I, 1)
	a = m.M
	c = m.StepsLeft
	J = I - H
	goto n
o:
	O = L
	goto p
r:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aN)
	ar = 0 - l1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	l = o
	goto b
v:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = aU
	ai = 1
	goto B
w:
	ab = B
	goto x
y:
	ac = aW
	goto z
C:
	s = aQ
	goto D
E:
	al = a2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if am != 25542640 {
		goto K
	}
L:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = an
	goto H
K:
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
	goto L
I:
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
	goto J
}
func Fn10079(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, b, as, t, at, au, E, av, F, aw, G, ax, ay, az, H, aA int32
	var e, aB, aC, I, aD, J, K, u, aE, L, N, O, v, i, P, w int32
	var x, Q, R, y, z, A, aF, aG, aH, aI, aJ, S, T, aK, j, aL int32
	var f, aM, aN, U, aO, V, h, aP, W, aQ, o, aR, g, p, X, aS int32
	var aT, aU, aV, k, Y, B, Z, aa, aW, aX, ab, ac, q, C, ad, ae int32
	var D, af, r, aY, ag, ah, l, s, ai, aZ, aj, a0, a1, a2, a3, ak int32
	var a4, a5, a6, d, a7, a8, al, am, a9, an, ba, ao, ap int32
	var n, aq, bb int64
	_, _, _, _ = aD, aL, a6, a7
	ar = m.G0
	b = ar - 384
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < as {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(ay != -1)|base.B2i32(4294967294 < uint64(l1+2147483647)) != 0 {
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))))
	if az&1 == 0 {
		goto e
	}
	H = base.I32_wrap_i64(l1)
	aA = m.G0
	e = aA - 48
	m.G0 = e
	if base.I32_wrap_i64(int64(uint64(l1)>>63)) != 0 {
		goto m
	}
	J = H
n:
	K = e + 42
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))))
	if aE <= 0 {
		j = K
		goto f
	}
	L = 1
	N = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))))
	if N <= L {
		goto o
	}
	O = N
p:
	v = J
	i = K
	P = u
	w = 0
	x = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(v == 0)&base.B2i32(uint32(O&255) <= uint32(x&255)) != 0 {
		j = i
		goto f
	}
	if w&255 != 3 {
		y = i
		z = w + 1
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[94]))))
	if Q == 0 {
		y = i
		z = 4
		goto g
	}
	R = i - 2
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(Q)
	y = R
	z = 1
g:
	m.StepsLeft = c - 1
	Fn1000(m, e+8, v)
	a = m.M
	c = m.StepsLeft
	A = y - 2
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+uint32(_consts[95]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	aI = aG + aH
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = base.I32_extend8_s(x + 1)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))))
	if S < aK {
		v = aJ
		i = A
		P = T
		w = z
		x = S
		goto q
	}
	j = A
f:
	m.StepsLeft = c - 1
	aL = Fn8749(m, l2, j, 0, 13-(j-(e+16))>>1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	m.G0 = e + 48
c:
	m.G0 = b + 384
	m.StepsLeft = c
	return l2
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if at&4 == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	E = au - 4
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = aw - 4
	if G == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
d:
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto c
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+360)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 8637602
	aM = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+378)) = uint8(aM)
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(f)
	if 9223372036854775809 <= uint64(l1) {
		goto r
	}
	if l1 == 0 {
		V = t
		goto s
	}
	aq = l1
t:
	U = b + 304
	m.StepsLeft = c - 1
	Fn9518(m, U, aq)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, U)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = aO
s:
	h = b + 16
	m.StepsLeft = c - 1
	Fn9548(m, V+752, h, l4)
	a = m.M
	c = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aP {
		goto a
	}
	W = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	o = 0
	aR = m.G0
	g = aR - 32
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p == -1 {
		l = o
		goto b
	}
	if 14 <= uint32(p) {
		goto u
	}
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bb
	m.StepsLeft = c - 1
	aS = Fn9495(m, h, g, 0)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		goto v
	}
	if p != 1 {
		l = o
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aV != 0 {
		l = o
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+128))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if Y <= 0 {
		r = k
		goto h
	}
	B = Y + k
	Z = k + 1
	if Z < B {
		goto w
	}
	aa = Z
x:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aX != 0 {
		goto y
	}
	ab = b + 104
z:
	ac = 0
	q = k
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q+ab))))
	switch C - 32 {
	case 0, 6:
		D = 1
		goto i
	default:
	}
	ad = base.B2i32(C == 34)
	if C == 34 {
		D = ad
		goto i
	}
	ae = 1
	if (ac^ae)&ae == 0 {
		r = q
		goto h
	}
	D = ad
i:
	af = q + 1
	if af < B {
		ac = D
		q = af
		goto A
	}
	r = aa
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = r - k
	aY = *(*int32)(unsafe.Add(a, uint32(h)+128))
	ag = r - aY
	ah = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ag
	l = ah
b:
	m.G0 = g + 32
	if W < 0 {
		goto C
	}
	s = W >> 5
D:
	ai = 0
	if base.B2i32(s == ai)|base.B2i32(l == ai) != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aZ == -1 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s + aj
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = a0 + s
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25837912
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a3 != 0 {
		goto E
	}
	ak = b + 24
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+8)+4))
	m.StepsLeft = c - 1
	a6 = Fn8749(m, a5, a1<<1+ak, 0, a4)
	a = m.M
	c = m.StepsLeft
	d = b + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = 25887292
	m.StepsLeft = c - 1
	a7 = Fn9506(m, b+368)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25882208
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if a8 == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879664
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if a9 == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if an == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, an)
	a = m.M
	c = m.StepsLeft
j:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ba != 1 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao != 25542640 {
		goto I
	}
J:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ap == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
k:
	goto c
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aC)
	I = 0
	m.StepsLeft = c - 1
	aD = Fn8749(m, l2, e+16, I, 1)
	a = m.M
	c = m.StepsLeft
	J = I - H
	goto n
o:
	O = L
	goto p
r:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aN)
	aq = 0 - l1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = o
	goto b
v:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = aU
	ah = 1
	goto B
w:
	aa = B
	goto x
y:
	ab = aW
	goto z
C:
	s = aQ
	goto D
E:
	ak = a2
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if al != 25542640 {
		goto K
	}
L:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = am
	goto H
K:
	m.StepsLeft = c - 1
	Fn1062(m, al)
	a = m.M
	c = m.StepsLeft
	goto L
I:
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	goto J
}
func Fn10176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, J, l, K, n, L, N, o, e, O, g, f, P, p int32
	var q, r, Q, R, s, S, t, T, u, U, v, c, V, W, w, x int32
	var X, Y, j, h, Z, aa, ab, y, i, ac, ad, k, ae, af, z, ag int32
	var ah, A, ai, B, aj, C, ak, al, D, am, E, an, F int32
	var G int64
	_ = Q
	H = m.G0
	d = H - 144
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < I {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		if J != 0 {
		} else {
			l = 25896488
			*(*int32)(unsafe.Add(a, uint32(d)+96)) = l
			K = 168
			*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(K)
			n = 25837860
			*(*int32)(unsafe.Add(a, uint32(d)+80)) = n
			*(*int32)(unsafe.Add(a, uint32(d)+92)) = 6
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
			L = 2
			*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(L)
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
			N = *(*int32)(unsafe.Add(a, uint32(l0)+168))
			o = 0
			m.StepsLeft = b - 1
			e = Fn8750(m, d+16, N+900, o)
			a = m.M
			b = m.StepsLeft
			O = *(*int32)(unsafe.Add(a, uint32(e)+8))
			g = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
			if g < o {
				f = O
			} else {
				f = g >> 5
			}
			if f != 0 {
				P = *(*int32)(unsafe.Add(a, uint32(e)+16))
				if g&2 != 0 {
					p = e + 6
				} else {
					p = P
				}
				q = 0
				if q < f {
					r = f
				} else {
					r = q
				}
				m.StepsLeft = b - 1
				Q = Fn8749(m, d+80, p, f>>31&f, r)
				a = m.M
				b = m.StepsLeft
				R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
				s = R
			} else {
				s = g
			}
			*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
			if s&4 == 0 {
			} else {
				S = *(*int32)(unsafe.Add(a, uint32(e)+16))
				t = S - 4
				T = *(*int32)(unsafe.Add(a, uint32(t)))
				u = T - 1
				*(*int32)(unsafe.Add(a, uint32(t))) = u
				if u != 0 {
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(e)+16))
					v = U - 4
					if v == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, v)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			m.StepsLeft = b - 1
			c = Fn1061(m, 96)
			a = m.M
			b = m.StepsLeft
			if c == 0 {
				V = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 0 < V {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = 7
				}
			} else {
				W = 2
				*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(W)
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = 10
				G = 0
				*(*int64)(unsafe.Add(a, uint32(c))) = G
				w = 0
				m.StepsLeft = b - 1
				x = Fn8750(m, c+16, d+80, w)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
				*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0
				*(*int64)(unsafe.Add(a, uint32(c)+80)) = G
				X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
				if 32 <= uint32(X) {
					m.StepsLeft = b - 1
					Fn10215(m, c, x, l1)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				Y = *(*int32)(unsafe.Add(a, uint32(l1)))
				if Y <= 0 {
					*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(c)+80))
					h = *(*int32)(unsafe.Add(a, uint32(c)+84))
					if j != h {
						if h != 0 {
							Z = *(*int32)(unsafe.Add(a, uint32(h)))
							aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
							m.StepsLeft = b - 1
							m.T0[aa].(func(*base.Module, int32))(m, h)
							a = m.M
							b = m.StepsLeft
							ab = *(*int32)(unsafe.Add(a, uint32(c)+80))
							y = ab
						} else {
							y = j
						}
						*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
						i = y
					} else {
						i = j
					}
					if i != 0 {
						ac = *(*int32)(unsafe.Add(a, uint32(i)))
						ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
						m.StepsLeft = b - 1
						m.T0[ad].(func(*base.Module, int32))(m, i)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
					k = *(*int32)(unsafe.Add(a, uint32(c)+92))
					if k != 0 {
						ae = *(*int32)(unsafe.Add(a, uint32(k)))
						af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
						m.StepsLeft = b - 1
						m.T0[af].(func(*base.Module, int32))(m, k)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(x))) = 25837860
					z = 0
					*(*int32)(unsafe.Add(a, uint32(c)+92)) = z
					ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
					if ag&4 == z {
					} else {
						ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
						A = ah - 4
						ai = *(*int32)(unsafe.Add(a, uint32(A)))
						B = ai - 1
						*(*int32)(unsafe.Add(a, uint32(A))) = B
						if B != 0 {
						} else {
							aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
							C = aj - 4
							if C == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, C)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25837860
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
			if ak&4 == 0 {
			} else {
				al = *(*int32)(unsafe.Add(a, uint32(d)+96))
				D = al - 4
				am = *(*int32)(unsafe.Add(a, uint32(D)))
				E = am - 1
				*(*int32)(unsafe.Add(a, uint32(D))) = E
				if E != 0 {
				} else {
					an = *(*int32)(unsafe.Add(a, uint32(d)+96))
					F = an - 4
					if F == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, F)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
		}
	}
	m.G0 = d + 144
	m.StepsLeft = b
	return
}
func Fn10177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, J, l, K, n, L, N, o, e, O, g, f, P, p int32
	var q, r, Q, R, s, S, t, T, u, U, v, c, V, W, w, x int32
	var X, Y, j, h, Z, aa, ab, y, i, ac, ad, k, ae, af, z, ag int32
	var ah, A, ai, B, aj, C, ak, al, D, am, E, an, F int32
	var G int64
	_ = Q
	H = m.G0
	d = H - 144
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < I {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		if J != 0 {
		} else {
			l = 25896500
			*(*int32)(unsafe.Add(a, uint32(d)+96)) = l
			K = 168
			*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(K)
			n = 25837860
			*(*int32)(unsafe.Add(a, uint32(d)+80)) = n
			*(*int32)(unsafe.Add(a, uint32(d)+92)) = 6
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
			L = 2
			*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(L)
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
			N = *(*int32)(unsafe.Add(a, uint32(l0)+168))
			o = 0
			m.StepsLeft = b - 1
			e = Fn8750(m, d+16, N+964, o)
			a = m.M
			b = m.StepsLeft
			O = *(*int32)(unsafe.Add(a, uint32(e)+8))
			g = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
			if g < o {
				f = O
			} else {
				f = g >> 5
			}
			if f != 0 {
				P = *(*int32)(unsafe.Add(a, uint32(e)+16))
				if g&2 != 0 {
					p = e + 6
				} else {
					p = P
				}
				q = 0
				if q < f {
					r = f
				} else {
					r = q
				}
				m.StepsLeft = b - 1
				Q = Fn8749(m, d+80, p, f>>31&f, r)
				a = m.M
				b = m.StepsLeft
				R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
				s = R
			} else {
				s = g
			}
			*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
			if s&4 == 0 {
			} else {
				S = *(*int32)(unsafe.Add(a, uint32(e)+16))
				t = S - 4
				T = *(*int32)(unsafe.Add(a, uint32(t)))
				u = T - 1
				*(*int32)(unsafe.Add(a, uint32(t))) = u
				if u != 0 {
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(e)+16))
					v = U - 4
					if v == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, v)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			m.StepsLeft = b - 1
			c = Fn1061(m, 96)
			a = m.M
			b = m.StepsLeft
			if c == 0 {
				V = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 0 < V {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = 7
				}
			} else {
				W = 2
				*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(W)
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = 10
				G = 0
				*(*int64)(unsafe.Add(a, uint32(c))) = G
				w = 0
				m.StepsLeft = b - 1
				x = Fn8750(m, c+16, d+80, w)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
				*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0
				*(*int64)(unsafe.Add(a, uint32(c)+80)) = G
				X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
				if 32 <= uint32(X) {
					m.StepsLeft = b - 1
					Fn10215(m, c, x, l1)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				Y = *(*int32)(unsafe.Add(a, uint32(l1)))
				if Y <= 0 {
					*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(c)+80))
					h = *(*int32)(unsafe.Add(a, uint32(c)+84))
					if j != h {
						if h != 0 {
							Z = *(*int32)(unsafe.Add(a, uint32(h)))
							aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
							m.StepsLeft = b - 1
							m.T0[aa].(func(*base.Module, int32))(m, h)
							a = m.M
							b = m.StepsLeft
							ab = *(*int32)(unsafe.Add(a, uint32(c)+80))
							y = ab
						} else {
							y = j
						}
						*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
						i = y
					} else {
						i = j
					}
					if i != 0 {
						ac = *(*int32)(unsafe.Add(a, uint32(i)))
						ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
						m.StepsLeft = b - 1
						m.T0[ad].(func(*base.Module, int32))(m, i)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
					k = *(*int32)(unsafe.Add(a, uint32(c)+92))
					if k != 0 {
						ae = *(*int32)(unsafe.Add(a, uint32(k)))
						af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
						m.StepsLeft = b - 1
						m.T0[af].(func(*base.Module, int32))(m, k)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(x))) = 25837860
					z = 0
					*(*int32)(unsafe.Add(a, uint32(c)+92)) = z
					ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
					if ag&4 == z {
					} else {
						ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
						A = ah - 4
						ai = *(*int32)(unsafe.Add(a, uint32(A)))
						B = ai - 1
						*(*int32)(unsafe.Add(a, uint32(A))) = B
						if B != 0 {
						} else {
							aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
							C = aj - 4
							if C == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, C)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25837860
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
			if ak&4 == 0 {
			} else {
				al = *(*int32)(unsafe.Add(a, uint32(d)+96))
				D = al - 4
				am = *(*int32)(unsafe.Add(a, uint32(D)))
				E = am - 1
				*(*int32)(unsafe.Add(a, uint32(D))) = E
				if E != 0 {
				} else {
					an = *(*int32)(unsafe.Add(a, uint32(d)+96))
					F = an - 4
					if F == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, F)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
		}
	}
	m.G0 = d + 144
	m.StepsLeft = b
	return
}
func Fn10613(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, ae, s, af, ag, ah, ai, d, aj, t, u, v, ak, e, f int32
	var w, al, x, y, z, A, B, am, g, h, C, an, D, E, F, G int32
	var H, ao, i, j, I, ap, J, K, L, N, O, aq, k, l, P, ar int32
	var Q, R, S, T, U, as, n, o, V, at, W, X, Y, Z, au, p int32
	var q, aa, av, ab, ac, ad, aw int32
	c = 0
	r = 1
	m.StepsLeft = b - 1
	ae = Fn10614(m, l0+188, r, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = ae
	s = 2
	m.StepsLeft = b - 1
	af = Fn10614(m, l0+252, s, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+812)) = af
	m.StepsLeft = b - 1
	ag = Fn10614(m, l0+316, r, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = ag
	m.StepsLeft = b - 1
	ah = Fn10614(m, l0+380, s, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = ah
	m.StepsLeft = b - 1
	ai = Fn10614(m, l0+444, c, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = ai
	m.StepsLeft = b - 1
	d = Fn10614(m, l0+508, c, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+828)) = d
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < aj {
		goto b
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+832)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v <= t {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e = ak
	f = c
	w = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if x != 0 {
		goto i
	}
	if f != 0 {
		goto c
	}
	y = 0
j:
	z = w - 1
	if z != 0 {
		e = e + 4
		f = y
		w = z
		goto h
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B <= 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g = am
	h = 0
	C = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if D != 0 {
		goto l
	}
	if h != 0 {
		goto d
	}
	E = 0
m:
	F = C - 1
	if F != 0 {
		g = g + 4
		h = E
		C = F
		goto k
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H <= 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = ao
	j = 0
	I = H
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if J != 0 {
		goto o
	}
	if j != 0 {
		goto e
	}
	K = 0
p:
	L = I - 1
	if L != 0 {
		i = i + 4
		j = K
		I = L
		goto n
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O <= 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = aq
	l = 0
	P = O
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if Q != 0 {
		goto r
	}
	if l != 0 {
		goto f
	}
	R = 0
s:
	S = P - 1
	if S != 0 {
		k = k + 4
		l = R
		P = S
		goto q
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U <= 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(T)+12))
	n = as
	o = 0
	V = U
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if W != 0 {
		goto u
	}
	if o != 0 {
		goto g
	}
	X = 0
v:
	Y = V - 1
	if Y != 0 {
		n = n + 4
		o = X
		V = Y
		goto t
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z <= 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = au
	q = 0
	aa = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if ab != 0 {
		goto x
	}
	if q != 0 {
		goto b
	}
	ac = 0
y:
	ad = aa - 1
	if ad != 0 {
		p = p + 4
		q = ac
		aa = ad
		goto w
	}
b:
	m.StepsLeft = b
	return
a:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+832)) = uint8(aw)
	m.StepsLeft = b
	return
i:
	if f != 0 {
		goto a
	}
	y = base.B2i32(x == 1)
	goto j
l:
	if h != 0 {
		goto a
	}
	E = base.B2i32(D == 1)
	goto m
o:
	if j != 0 {
		goto a
	}
	K = base.B2i32(J == 1)
	goto p
r:
	if l != 0 {
		goto a
	}
	R = base.B2i32(Q == 1)
	goto s
u:
	if o != 0 {
		goto a
	}
	X = base.B2i32(W == 1)
	goto v
x:
	if q != 0 {
		goto a
	}
	ac = base.B2i32(ab == 1)
	goto y
}
func Fn10824(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, t, u, n, J, o, K, v, p, L, q, N, e, w int32
	var O, P, x, y, z, A, Q, R, S, f, g, h, T, B, U, k int32
	var V, l, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, r, s, al, am, C, an, D, ao, ap, aq, ar, as, d, at, i int32
	var au, av, aw, E, ax, F, ay, G int32
	var j int64
	_, _, _, _, _, _, _, _, _, _, _ = Q, T, X, aa, ac, ag, aj, al, ap, as, au
	H = m.G0
	c = H + -64
	m.G0 = c
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	t = 31
	u = l0 >> (uint(t) % 32)
	n = l0 ^ u - u
	J = base.I32_div_u_s(n, int32(3600000))
	o = J & 255
	K = base.I32_div_u_s(n, int32(60000))
	v = 60
	p = base.I32_rem_u_s(K&65535, v)
	L = base.I32_div_u_s(n, int32(1000))
	q = base.I32_rem_u_s(L, v)
	N = m.G0
	e = N - 16
	m.G0 = e
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if w&1 != 0 {
		O = 2
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(O)
		z = 0
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(c)+8))
		x = base.I32_extend16_s(w)
		if x < 0 {
			y = P
		} else {
			y = x >> 5
		}
		z = y
	}
	A = 0
	m.StepsLeft = b - 1
	Q = Fn8759(m, c, 0, z, 25910228, A, -1)
	a = m.M
	b = m.StepsLeft
	if o|p == A {
	} else {
		if int32(uint32(l0)>>(uint(t)%32)) != 0 {
			R = 45
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(R)
		} else {
			S = 43
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(S)
		}
		f = e + 14
		g = 0
		h = 1
		m.StepsLeft = b - 1
		T = Fn8749(m, c, f, g, h)
		a = m.M
		b = m.StepsLeft
		B = 100
		U = base.I32_rem_u_s(o, B)
		k = 10
		V = base.I32_div_u_s(U, k)
		l = 48
		W = V | l
		*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(W)
		m.StepsLeft = b - 1
		X = Fn8749(m, c, f, g, h)
		a = m.M
		b = m.StepsLeft
		Y = base.I32_rem_u_s(o, k)
		Z = Y | l
		*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(Z)
		m.StepsLeft = b - 1
		aa = Fn8749(m, c, f, g, h)
		a = m.M
		b = m.StepsLeft
		ab = 58
		*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ab)
		m.StepsLeft = b - 1
		ac = Fn8749(m, c, f, g, h)
		a = m.M
		b = m.StepsLeft
		ad = base.I32_rem_u_s(p, B)
		ae = base.I32_div_u_s(ad, k)
		af = ae | l
		*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(af)
		m.StepsLeft = b - 1
		ag = Fn8749(m, c, f, g, h)
		a = m.M
		b = m.StepsLeft
		ah = base.I32_rem_u_s(p, k)
		ai = ah | l
		*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ai)
		m.StepsLeft = b - 1
		aj = Fn8749(m, c, f, g, h)
		a = m.M
		b = m.StepsLeft
		if q == g {
		} else {
			ak = 58
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ak)
			r = 0
			s = 1
			m.StepsLeft = b - 1
			al = Fn8749(m, c, f, r, s)
			a = m.M
			b = m.StepsLeft
			am = base.I32_rem_u_s(q, int32(100))
			C = 10
			an = base.I32_div_u_s(am, C)
			D = 48
			ao = an | D
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ao)
			m.StepsLeft = b - 1
			ap = Fn8749(m, c, f, r, s)
			a = m.M
			b = m.StepsLeft
			aq = base.I32_rem_u_s(q, C)
			ar = aq | D
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ar)
			m.StepsLeft = b - 1
			as = Fn8749(m, c, f, r, s)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = e + 16
	m.StepsLeft = b - 1
	d = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		at = 2
		*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(at)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(d))) = 25906288
		i = 0
		m.StepsLeft = b - 1
		au = Fn8750(m, d+4, c, i)
		a = m.M
		b = m.StepsLeft
		j = 0
		*(*int64)(unsafe.Add(a, uint32(d)+88)) = j
		*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(i)
		*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(d))) = 25903012
		*(*int64)(unsafe.Add(a, uint32(d)+72)) = j
		*(*int64)(unsafe.Add(a, uint32(d)+79)) = j
		*(*int64)(unsafe.Add(a, uint32(d)+120)) = j
		*(*uint8)(unsafe.Add(a, uint32(d)+116)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(d)+112)) = 3600000
		*(*int64)(unsafe.Add(a, uint32(d)+104)) = 4294967297
		*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(d)+96)) = l0
		*(*int64)(unsafe.Add(a, uint32(d)+128)) = j
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&4 == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
		E = aw - 4
		ax = *(*int32)(unsafe.Add(a, uint32(E)))
		F = ax - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
			G = ay - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return d
}
func Fn11099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, aA, f, j, aB, aC, ae, aD, aE, aF, r, aG, aH, aI, aJ, aK int32
	var aL, d, aM, af, B, aN, aO, aP, aQ, aR, aS, ag, s, K, aT, aU int32
	var L, aV, N, aW, ah, aX, aY, aZ, a0, a1, O, ai, aj, a2, a3, a4 int32
	var a5, a6, C, D, a7, k, a8, a9, E, t, ba, bb, P, bc, bd, ak int32
	var be, al, F, Q, bf, bg, am, bh, bi, bj, an, bk, c, bl, bm, bn int32
	var bo, bp, bq, br, bs, ao, bt, ap, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, g, q, R, u, aq, S, bG, v, T, bH, w, e int32
	var ar, x, U, bI, as, h, y, V, bJ, at, G, W, z, bK, au, bL int32
	var bM, av, i, H, X, A, bN, aw, bO, bP, ax, Y, o, l, bQ, Z int32
	var bR, I, aa, bS, bT, bU int32
	var bV, J, ab, ay, bW, bX, az, ac, bY, n, p int64
	_, _, _ = aE, aH, bS
	ad = l5
	aA = m.G0
	f = aA - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	if j != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l2 + 16
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(base.B2i32(bV == -506806140923))
	aL = m.G0
	d = aL - 32
	m.G0 = d
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	af = aM - 8
	J = *(*int64)(unsafe.Add(a, uint32(af)))
	ab = J & -4294967296
	if ab != -498216206336 {
		goto q
	}
	B = base.I32_wrap_i64(J)
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 25380952 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[97])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+32))
	ag = aS | 4
	s = B
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if aT&16 == 0 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aU&8 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if N == 0 {
		O = L
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if aW == 0 {
		O = L
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ah == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	aZ = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, aY, ag, s)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	O = a1
i:
	ai = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ai != 0 {
		s = ai
		goto r
	}
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+1836))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	C = d + 24
	D = 0
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(D)
	m.StepsLeft = b - 1
	a8 = Fn6859(m, l0, B, a6, k+12, k)
	a = m.M
	b = m.StepsLeft
	if a8 == D {
		F = D
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a9 == 0 {
		goto t
	}
	ay = *(*int64)(unsafe.Add(a, uint32(k)))
	E = base.I32_wrap_i64(ay)
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch base.I32_wrap_i64(int64(uint64(ay)>>32))&255 - 3 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if E&24 != 0 {
		F = D
		goto e
	}
	P = int32(uint32(E) >> 8)
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ak = int32(uint32(bd)>>6) & 31
	if uint32(P) < uint32(ak) {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = be + (P-ak)<<3
x:
	bX = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(C))) = bX
j:
	F = 1
e:
	m.G0 = k + 16
	if F == 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if az&-4294967296 != -498216206336 {
		goto a
	}
	Q = base.I32_wrap_i64(az)
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	am = *(*int32)(unsafe.Add(a, uint32(bg)))
	if base.B2i32(am != 25515568)&base.B2i32(am != 25515592) != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bh&96 != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if bi != 1021 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B+16)))
	q = bj
k:
	R = 0
	if q == R {
		I = R
		goto f
	}
	u = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if aq&16 == u {
		goto y
	}
	v = q
	T = aq
z:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if T&64 != 0 {
		goto A
	}
	w = bH
B:
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = l4 & base.B2i32(e != 0)
	if T&1024 != 0 {
		goto C
	}
	if ar == 0 {
		i = u
		goto g
	}
	G = u
	W = w
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if uint32(z) <= 127 {
		goto E
	}
	if z == 160 {
		goto l
	}
	au = 6
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(au)%32)))+uint32(_consts[6]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z&63|bL<<(uint(au)%32))+uint32(_consts[7]))))
	if bM != 1 {
		i = G
		goto g
	}
l:
	av = G + 1
	if e != av {
		G = av
		W = W + 2
		goto D
	}
	i = e
g:
	if base.B2i32(l3 == 0)|base.B2i32(uint32(e) <= uint32(i)) != 0 {
		o = e
		l = i
		goto c
	}
	H = e
	X = e<<1 + w - 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32(A) <= 127 {
		goto G
	}
	if A == 160 {
		goto m
	}
	aw = 6
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(aw)%32)))+uint32(_consts[6]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(A&63|bO<<(uint(aw)%32))+uint32(_consts[7]))))
	if bP != 1 {
		o = H
		l = i
		goto c
	}
m:
	ax = H - 1
	if uint32(i) < uint32(ax) {
		H = ax
		X = X - 2
		goto F
	}
	Y = i
H:
	o = Y
	l = Y
c:
	m.StepsLeft = b - 1
	bQ = Fn5972(m, l0, v, l, o-l, 0)
	a = m.M
	b = m.StepsLeft
	Z = bQ
I:
	if Z == 0 {
		I = R
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(bR-16))) = base.I64_extend_i32_u(Z) | -489626271744
	I = 1
f:
	m.G0 = d + 32
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aa != 0 {
		goto J
	}
K:
	m.G0 = f + 16
	m.StepsLeft = b
	return I
o:
	aB = 8506935
	aC = f + 12
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aD) <= uint32(ae) {
		goto L
	}
M:
	aE = 4
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	r = aF + ae*40
	aG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+4)), uint32(ad))
	aH = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(aC))
	aI = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+32)), uint32(aI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+24)), uint32(aG))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aK = aJ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aK))
	goto p
L:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto M
a:
	bk = m.G0
	c = bk - 16
	m.G0 = c
	ac = *(*int64)(unsafe.Add(a, uint32(af)))
	if ac&-4294967296 == -498216206336 {
		goto N
	}
	n = ac
O:
	p = n & -4294967296
	if p != -541165879296 {
		goto P
	}
	m.StepsLeft = b - 1
	bp = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	b = m.StepsLeft
	g = bp
b:
	m.G0 = c + 16
	q = g
	goto k
Q:
	if J&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = 8494651
	if ab == -532575944704 {
		goto R
	}
	an = 8529440
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d, 1)
	a = m.M
	b = m.StepsLeft
	I = 0
	goto f
q:
	if ab != -489626271744 {
		goto Q
	}
	q = base.I32_wrap_i64(J)
	goto k
T:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aj)
	m.StepsLeft = b - 1
	a2 = Fn6859(m, l0, s, ag, d+20, d+24)
	a = m.M
	b = m.StepsLeft
	if a2 == aj {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if a3 != 0 {
		goto a
	}
	goto s
d:
	goto T
t:
	*(*int64)(unsafe.Add(a, uint32(C))) = -523986010112
	goto j
v:
	m.StepsLeft = b - 1
	bb = Fn6155(m, t, E, C)
	a = m.M
	b = m.StepsLeft
	F = bb
	goto e
u:
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bW = *(*int64)(unsafe.Add(a, uint32(ba+E<<3)))
	*(*int64)(unsafe.Add(a, uint32(C))) = bW
	goto j
w:
	al = t + P<<3 + 16
	goto x
R:
	an = 8480040
	goto S
U:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+1300))
	g = bF
	goto b
V:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	g = 0
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	m.StepsLeft = b - 1
	bm = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto V
	}
	bY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	n = bY
	goto O
W:
	if uint64(n) <= 18446743528248705023 {
		goto X
	}
	if p <= -493921239041 {
		goto Y
	}
	if p != -493921239040 {
		goto Z
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	m.StepsLeft = b - 1
	bv = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	g = bv
	goto b
P:
	if p != -489626271744 {
		goto W
	}
	g = base.I32_wrap_i64(n)
	goto b
X:
	m.StepsLeft = b - 1
	bq = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	b = m.StepsLeft
	g = bq
	goto b
n:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[4])))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+2112))
	g = bA
	goto b
Y:
	if p == -532575944704 {
		goto U
	}
	if p != -515396075520 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	if base.I32_wrap_i64(n) != 0 {
		goto aa
	}
	ao = 544
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+ao)))
	g = bt
	goto b
aa:
	ao = 1876
	goto ab
Z:
	if p != -485331304448 {
		goto n
	}
	ap = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ap)
	a = m.M
	b = m.StepsLeft
	g = ap
	goto b
y:
	m.StepsLeft = b - 1
	S = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(S)))
		v = S
		T = bG
		goto z
	}
	Z = 0
	goto I
A:
	w = v + 8
	goto B
C:
	if ar == 0 {
		h = u
		goto h
	}
	x = u
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(x+w))))
	if 0 <= U {
		goto ad
	}
	if U != -96 {
		h = x
		goto h
	}
ae:
	as = x + 1
	if e != as {
		x = as
		goto ac
	}
	h = e
h:
	if base.B2i32(l3 == 0)|base.B2i32(uint32(e) <= uint32(h)) != 0 {
		o = e
		l = h
		goto c
	}
	y = e
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(w-1+y))))
	if 0 <= V {
		goto ag
	}
	if V != -96 {
		o = y
		l = h
		goto c
	}
ah:
	at = y - 1
	if uint32(h) < uint32(at) {
		y = at
		goto af
	}
	Y = h
	goto H
ad:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[98]))))
	if bI != 0 {
		goto ae
	}
	h = x
	goto h
ag:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[98]))))
	if bJ != 0 {
		goto ah
	}
	o = y
	l = h
	goto c
E:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[98]))))
	if bK != 0 {
		goto l
	}
	i = G
	goto g
G:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[98]))))
	if bN != 0 {
		goto m
	}
	o = H
	l = i
	goto c
J:
	bS = 8
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	bU = bT - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa)+8)), uint32(bU))
	goto K
}
